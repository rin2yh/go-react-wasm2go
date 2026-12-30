package p45

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p44"
	"unsafe"
)

func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cw, b, cx, cy, c, ao, ap, Z, z, cz, cA, cB, cC, h, cD, A int32
	var aq, ar, cE, as, cF, at, au, cG, i, av, aw, B, cH, cI, ax, cJ int32
	var cK, cL, ay, C, cM, D, aa, cN, az, aA, aB, cO, aC, aD, aE, aF int32
	var aG, ab, E, cP, cQ, cR, cS, r, cT, aH, F, aI, aJ, cU, s, cV int32
	var G, ac, cW, aK, aL, aM, aN, cX, aO, H, cY, I, ad, cZ, aP, aQ int32
	var aR, c0, aS, c1, c2, aT, c3, c4, c5, c6, c7, aU, c8, aV, c9, da int32
	var db, dc, dd, de, df, dg, aW, aX, aY, ae, J, dh, di, dj, n, K int32
	var aZ, dk, dl, a0, L, dm, a1, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var a2, a3, a4, af, N, dw, dx, dy, t, u, a5, dz, dA, dB, dC, a6 int32
	var e, a7, dD, dE, dF, a8, f, a9, dG, dH, ba, bb, bc, ag, O, dI int32
	var dJ, dK, v, P, bd, dL, dM, be, g, bf, dN, dO, dP, bg, Q, dQ int32
	var R, ah, dR, bh, bi, bj, dS, bk, S, bl, dT, dU, dV, dW, dX, bm int32
	var dY, bn, dZ, d0, bo, w, d1, T, ai, d2, bp, bq, br, bs, d3, d4 int32
	var d5 int32
	var d, bt, bu, x, o, bv, aj, bw, ak, d6, d7, al, d8, d9, ea, bx int64
	var U, eb, ec, ed, ee, by, ef, eg, eh, ei, bz, p, ej, ek, el, em int64
	var en, bA, eo, ep, eq, bB, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, V, eC, eD, eE, eF, eG, eH, eI, eJ, bC, eK, eL, am, eM, eN int64
	var eO, k, eP, eQ, eR, eS, bD, eT, eU, bE, bF, bG, bH, eV, eW, eX int64
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, bI, bJ, bK, bL, e7, e8, e9 int64
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, bM int64
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, bN, bO, fz, fA, bP, fB int64
	var fC, fD, bQ, bR, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bS, fO int64
	var fP, fQ, bT, fR, fS, bU, bV, bW, bX, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, bY, bZ, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, b0 int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, b1, b2, b3, b4, gm, gn, gp int64
	var gq, gr, gs, gt, gu, gv, gw, b5, gx, gy, gz, gA, gB, gC, gD, gE int64
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int64
	var b6, gV, gW, gX, gY, gZ, b7, g0, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, b8, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int64
	var b9, ho, hp, hq, ca, j, cb, hr, hs, ht, hu, hv, hw, hx, hy, hz int64
	var hA, hB, hC, cc, hD, hE, hF, hG, hH, hI, cd int64
	var ce, y, W, cf, hJ, cg, ch, X, ci, cj, ck, q, hK, hL, cl, hM float64
	var hN, hO, cm, hP, hQ, cn, an, co, cp, hR, cq, cr, l, cs, ct, hS float64
	var cu, cv, hT, hU, Y, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5 float64
	var h6, h7, h8, h9 float64
	cw = m.G0
	b = cw - 6208
	m.G0 = b
	if 33030144 <= uint32(b+1984) {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(cx-(b+1984)) < 131073 {
		goto f
	}
	Fn1427(m, b+1984)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
f:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[2]))))
	Z = ao * 12
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	cz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	if uint32(cz) <= uint32(z) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3]))) = z + ap
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	cB = 37
	*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(z)>>4)))) = uint8(cB)
	h = z
z:
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cD+h))) = l1
	A = h + 32
	aq = 0
A:
	ar = 0
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	as = cE + A
	*(*uint8)(unsafe.Add(a, uint32(as+-16))) = uint8(ar)
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(as+-24))) = bt
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	at = cF + A
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(at+-8))) = bt
	au = aq + 2
	if 4 != au {
		A = A + 32
		aq = au
		goto A
	}
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cG+h)+4)) = 4
	i = c + h
	ce = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = ce
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(bu)
	av = base.I32_wrap_i64(bu)
	if uint32(av) < 3 {
		goto B
	}
	Fn3723(m, h)
	a = m.M
B:
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = y
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(x)
	aw = base.I32_wrap_i64(x)
	if uint32(aw) < 3 {
		goto C
	}
	Fn3723(m, h)
	a = m.M
C:
	W = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = W
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+64)) = uint8(o)
	B = base.I32_wrap_i64(o)
	if uint32(B) < 3 {
		goto D
	}
	Fn3723(m, h)
	a = m.M
	bv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bv
E:
	ak = 7
	cf = float64(0)
	if base.B2i32(o != ak)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 1 {
		p = ak
		q = cf
		goto b
	}
	if B == 2 {
		p = ak
		q = cf
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d7
	Fn3806(m, b+4160, b+1528, 141392, 1428272)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = al
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = hJ
	if 1 < uint64(al+-1) {
		goto F
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+1944))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) != 1 {
		goto c
	}
g:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ea
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bx
	X = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	U = bx & 4294967295
	if U == 7 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 4607182418800017408
H:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ec
	Fn3806(m, b+1912, b+1496, 141408, 1428344)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ee
I:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	if 1 < uint64(by+-1) {
		goto J
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1928))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		p = U
		q = X
		goto b
	}
K:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cL == 0 {
		goto L
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ei
d:
	m.G0 = b + 6208
	return
a:
	return
y:
	cC = Fn3696(m, ap, 37)
	a = m.M
	h = cC
	goto z
M:
	Fn3694(m, 42, 85048)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = 0
	hK = *(*float64)(unsafe.Add(a, uint32(l3)))
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ej == 7 {
		goto N
	}
	C = ay
O:
	if C == 0 {
		D = ay
		goto P
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cM
P:
	if D == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[9])))
	if int32(uint32(aa)>>16) != D {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	az = c + cN
	aA = aa & 65535
	aB = aA << 3
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	bA = ek
	aC = az + aB + aa&65528 + 8
Q:
	if base.I32_wrap_i64(bA) == 7 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 0
i:
	aO = 0
	hO = *(*float64)(unsafe.Add(a, uint32(l3)))
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ex == 7 {
		goto S
	}
	H = aO
T:
	if H == 0 {
		I = aO
		goto U
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = cY
U:
	if I == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[10])))
	if int32(uint32(ad)>>16) != I {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	aP = c + cZ
	aQ = ad & 65535
	aR = aQ << 3
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	V = ey
	aS = aP + aR + ad&65528 + 8
V:
	cm = *(*float64)(unsafe.Add(a, uint32(aS)))
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = V
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = V
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eI
	Fn1078(m, b+1736, c1, b+1400, b+1384, b+1368, b+1352)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	if eJ != 1 {
		goto k
	}
	hP = *(*float64)(unsafe.Add(a, uint32(b)+1736))
	if base.F64_ne(hP, float64(-1)) != 0 {
		goto k
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bC)
	hQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = hQ
	if uint32(base.I32_wrap_i64(bC)) < 3 {
		goto W
	}
	Fn3723(m, h)
	a = m.M
W:
	if base.B2i32(o == 0) == 0 {
		goto X
	}
	an = float64(0)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = an
	co = *(*float64)(unsafe.Add(a, uint32(b)+1944))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto Y
	}
Z:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = am
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eM
	if 1 < uint64(am+-1) {
		goto aa
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1944))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto m
	}
	k = x
	l = y
e:
	if base.I32_wrap_i64(p) != 7 {
		goto ab
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		Y = float64(0)
		goto ac
	}
ab:
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eQ
	Fn3806(m, b+1944, b+1288, 135336, 1429208)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+1952))
	if da != 6 {
		goto ad
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eS
	Fn1927(m, b+1720, b+1160)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	if 1 < uint64(bD+-1) {
		goto ae
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1720))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto n
	}
o:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aX = 72
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[2]))))
	ae = aW * 12
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	dh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	if uint32(dh) <= uint32(J) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3]))) = J + aY
	di = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(J)>>4)))) = uint8(aX)
	n = J
ag:
	K = c + n
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n + 16
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	fj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fk
	Fn3768(m, n, aZ, b+1016)
	a = m.M
	fl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fm
	Fn3768(m, n, 1, b+1000)
	a = m.M
	fn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fo
	Fn3768(m, n, 2, b+984)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 3
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1704)) = base.F64_convert_i32_u(n)
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fr
	Fn1776(m, b+4160, b+968, b+952, b+936)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fv
ah:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fx
ai:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fy
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bO
	Fn3806(m, b+1896, b+920, 135304, 1429352)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fA
	a0 = 2
	Fn1511(m, b+1848, a0)
	a = m.M
	hS = *(*float64)(unsafe.Add(a, uint32(b)+1848))
	L = c + base.I32_trunc_sat_f64_u(hS)
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = 4607182418800017408
	dm = 1
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(dm)
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if a1 != 0 {
		goto aj
	}
	dn = Fn3774(m, 196896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1688)) = base.F64_convert_i32_u(dn)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bP
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fD
	Fn2020(m, b+4160, b+904, 1076480, b+888)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
ak:
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bQ
	bR = 4684100403988529152
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bR
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bQ
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fL
	Fn3633(m, b+4160, b+872, b+856, b+840, b+824, b+808)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fN
	Fn3806(m, b+4160, b+792, 135336, 1429424)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bS
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fO
	if base.I32_wrap_i64(bS) != 6 {
		goto al
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fQ
	Fn1927(m, b+1656, b+680)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	if 1 < uint64(bT+-1) {
		goto am
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1656))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto p
	}
q:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	a3 = 72
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[2]))))
	af = a2 * 12
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	dw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(dw) <= uint32(N) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = N + a4
	dx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dx+int32(uint32(N)>>4)))) = uint8(a3)
	t = N
ao:
	u = c + t
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = -536561674213232
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gc
	Fn3768(m, t, a5, b+552)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1624)) = base.F64_convert_i32_u(t)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b0
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gh
	Fn1776(m, b+4160, b+536, b+520, b+504)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
ap:
	hT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gi
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = hT
aq:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gj
	hU = *(*float64)(unsafe.Add(a, uint32(b)+1816))
	Y = hU
ac:
	gk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gl
	Fn542(m, b+1968, b+488)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if base.I32_wrap_i64(V) != 72 {
		goto ar
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cm))+12))
	if dB == 0 {
		goto as
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	Fn3806(m, b+4160, b+376, 88560, 1429568)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = b3
	gm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = l
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	a6 = 5
	Fn1511(m, b+1800, a6)
	a = m.M
	hV = *(*float64)(unsafe.Add(a, uint32(b)+1800))
	e = c + base.I32_trunc_sat_f64_u(hV)
	hW = *(*float64)(unsafe.Add(a, uint32(b)+1864))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = hW
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(gu)
	hX = *(*float64)(unsafe.Add(a, uint32(b)+1848))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = hX
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(gv)
	hY = *(*float64)(unsafe.Add(a, uint32(b)+1832))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = hY
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(gw)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(gt)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = l
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = Y
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if a7 != 0 {
		goto at
	}
	dD = Fn3774(m, 196936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1592)) = base.F64_convert_i32_u(dD)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gz
	Fn2020(m, b+4160, b+360, 1076552, b+344)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
au:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gF
	Fn2464(m, b+4160, b+328, b+312, b+296)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gH
r:
	bg = 0
	h5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	hj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hj == 7 {
		goto av
	}
	Q = bg
aw:
	if Q == 0 {
		R = bg
		goto ax
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = dQ
ax:
	if R == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[15])))
	if int32(uint32(ah)>>16) != R {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bh = c + dR
	bi = ah & 65535
	bj = bi << 3
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	bk = bh + bj + ah&65528 + 8
	b9 = hk
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 37
	h6 = *(*float64)(unsafe.Add(a, uint32(bk)))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = base.F64_convert_i32_u(S)
	bl = c + S
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[16]))))
	h7 = *(*float64)(unsafe.Add(a, uint32(bl)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = l
	if 33030144 <= uint32(b+4160) {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(dT-(b+4160)) < 131073 {
		goto t
	}
	Fn1427(m, b+4160)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
t:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hq
	Fn3806(m, b+4144, b+184, 146088, 1307456)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[18]))
	bm = Fn3674(m, dW, 6)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = bm + dY
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bn))) = dX + 220
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_u(bm)
	ca = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ca
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = j
	cb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hB
	Fn529(m, b+4064, b+168, S, b+152, b+136, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
k:
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d0 == 0 {
		goto M
	}
	bo = 0
	h8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hC == 7 {
		goto az
	}
	w = bo
aA:
	if w == 0 {
		T = bo
		goto aB
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	T = d1
aB:
	if T == 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[27])))
	if int32(uint32(ai)>>16) != T {
		goto u
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	d2 = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bp = c + d2
	bq = ai & 65535
	br = 3
	bs = bq << (uint(br) % 32)
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+1880))
	*(*float64)(unsafe.Add(a, uint32(bp+bs+ai&65528)+8)) = h9
	*(*uint8)(unsafe.Add(a, uint32(bp+bq+bs&524224))) = uint8(cc)
	if uint32(base.I32_wrap_i64(cc)) < uint32(br) {
		goto v
	}
	Fn3723(m, w)
	a = m.M
v:
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d4 == 0 {
		goto aC
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hI
	goto d
D:
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aj
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aj
	if base.B2i32(o == bw) == 0 {
		goto E
	}
	p = aj
	q = float64(0)
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 0
	goto g
F:
	if al == 0 {
		goto c
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d9
	cI = Fn3680(m, b+1512)
	a = m.M
	if cI != 0 {
		goto g
	}
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 2
	ax = base.I32_trunc_sat_f64_u(X)
	if ax != 0 {
		goto aD
	}
	ci = float64(0)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = ci
	if ax == 0 {
		goto I
	}
	goto H
aD:
	ci = float64(1)
	goto aE
J:
	if by == 0 {
		p = U
		q = X
		goto b
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eg
	cK = Fn3680(m, b+1480)
	a = m.M
	if cK == 0 {
		p = U
		q = X
		goto b
	}
	goto K
L:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto d
N:
	C = base.I32_trunc_sat_f64_u(hK)
	goto O
h:
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = em
	Fn1554(m, b+4160, b+1464, 149208, 1428416)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	en = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))))
	bA = en
	aC = b + 4160
	goto Q
aF:
	Fn3694(m, 42, 85048)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	hL = *(*float64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 2
	aD = base.I32_trunc_sat_f64_u(hL)
	if aD != 0 {
		goto aG
	}
	cl = float64(1)
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = cl
	if aD != 0 {
		goto i
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ep
	aE = 0
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[2]))))
	ab = aF * 12
	E = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	if uint32(cP) <= uint32(E) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3]))) = E + aG
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = 72
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(E)>>4)))) = uint8(cR)
	r = E
aJ:
	cT = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aH + r
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	aI = r + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	base.MemoryFill(m, aH+aI, int32(0), int32(32))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c+r))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = base.F64_convert_i32_u(r)
	cU = *(*int32)(unsafe.Add(a, uint32(b)+1936))
	if cU == aJ {
		goto aF
	}
	hM = *(*float64)(unsafe.Add(a, uint32(l3)))
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eq == 7 {
		goto aK
	}
	s = 0
aL:
	if s == 0 {
		G = aE
		goto aM
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	G = cV
aM:
	if G == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[29])))
	if int32(uint32(ac)>>16) != G {
		goto w
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	cW = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aK = c + cW
	aL = ac & 65535
	aM = 3
	aN = aL << (uint(aM) % 32)
	hN = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	*(*float64)(unsafe.Add(a, uint32(aK+aN+ac&65528)+8)) = hN
	*(*uint8)(unsafe.Add(a, uint32(aK+aL+aN&524224))) = uint8(bB)
	if uint32(base.I32_wrap_i64(bB)) < uint32(aM) {
		goto x
	}
	Fn3723(m, s)
	a = m.M
x:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ew
	goto i
aG:
	cl = float64(0)
	goto aH
aI:
	cS = Fn3696(m, aG, 72)
	a = m.M
	r = cS
	goto aJ
aK:
	s = base.I32_trunc_sat_f64_u(hM)
	goto aL
w:
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eu
	Fn1559(m, b+4160, b+1448, 149208, b+1432, 1428488, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto x
S:
	H = base.I32_trunc_sat_f64_u(hO)
	goto T
j:
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eA
	Fn1554(m, b+4160, b+1416, 149208, 1428560)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	V = eB
	aS = b + 4160
	goto V
X:
	aT = base.B2i32(o != 7) | base.B2i32(base.I32_trunc_sat_f64_u(W) != 0)
	if aT != 1 {
		an = base.F64_convert_i32_u(aT)
		goto l
	}
	if B != 2 {
		goto aN
	}
	cn = float64(0)
aO:
	an = cn
	goto l
aN:
	cn = float64(1)
	goto aO
Y:
	eK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eL
	Fn3806(m, b+1928, b+1320, 149256, 1428920)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 2
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+1936))
	hR = *(*float64)(unsafe.Add(a, uint32(b)+1928))
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = base.F64_convert_i32_u(base.B2i32(c4 == 2) & base.B2i32(base.I32_trunc_sat_f64_u(hR) == 1))
	goto Z
m:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[18]))
	aU = Fn3674(m, c6, 6)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = aU + c8
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aV))) = c7 + 1345
	k = 6
	l = base.F64_convert_i32_u(aU)
	goto e
aa:
	if base.B2i32(am == 0) != 0 {
		k = x
		l = y
		goto e
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eO
	c5 = Fn3680(m, b+1304)
	a = m.M
	if c5 == 0 {
		k = x
		l = y
		goto e
	}
	goto m
ad:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bI
	Fn3806(m, b+1832, b+1272, 86128, 1691504)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bL
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bK
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fg
	Fn2507(m, b+4160, b+1256, b+1240, b+1224, b+1208, b+1192, b+1176)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fi
	goto ai
n:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bE
	Fn3806(m, b+1864, b+1128, 86128, 1429280)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bH
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bG
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e4
	Fn2507(m, b+4160, b+1112, b+1096, b+1080, b+1064, b+1048, b+1032)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e6
	goto ah
ae:
	if bD == 0 {
		goto o
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eU
	db = Fn3680(m, b+1144)
	a = m.M
	if db == 0 {
		goto o
	}
	goto n
af:
	dj = Fn3696(m, aY, aX)
	a = m.M
	n = dj
	goto ag
aj:
	*(*uint16)(unsafe.Add(a, uint32(L)+6)) = uint16(a1)
	goto ak
al:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f2
	Fn3806(m, b+1768, b+776, 86128, 1691576)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bY
	bZ = 4684100403988529152
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bY
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ga
	Fn3633(m, b+1816, b+760, b+744, b+728, b+712, b+696)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aq
p:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bU
	Fn3806(m, b+1784, b+648, 86128, 1429496)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bW = 4684100403988529152
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bX
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f0
	Fn3633(m, b+4160, b+632, b+616, b+600, b+584, b+568)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto ap
am:
	if bT == 0 {
		goto q
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fS
	dr = Fn3680(m, b+664)
	a = m.M
	if dr == 0 {
		goto q
	}
	goto p
an:
	dy = Fn3696(m, a4, a3)
	a = m.M
	t = dy
	goto ao
ar:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g6
	Fn3806(m, b+4160, b+472, 88560, 1691648)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	be = 5
	Fn1511(m, b+1752, be)
	a = m.M
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+1752))
	g = c + base.I32_trunc_sat_f64_u(h4)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(g9)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = y
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ce
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = W
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = l
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = Y
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(be)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if bf != 0 {
		goto aP
	}
	dN = Fn3774(m, 229488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = base.F64_convert_i32_u(dN)
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b8
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hc
	Fn2020(m, b+4160, b+456, 1429640, b+440)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
aQ:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hi
	Fn2464(m, b+4160, b+424, b+408, b+392)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto r
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1864)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1848)) = Y
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gO
	a8 = 5
	Fn1511(m, b+4160, a8)
	a = m.M
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gQ
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+1832))
	f = c + base.I32_trunc_sat_f64_u(hZ)
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+1928))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = h0
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(gR)
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = h1
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(gS)
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+1896))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = h2
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = l
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(gT)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(k)
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+1848))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = h3
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(gU)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if a9 != 0 {
		goto aR
	}
	dG = Fn3774(m, 196992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1576)) = base.F64_convert_i32_u(dG)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gX
	Fn2020(m, b+4160, b+280, 1076624, b+264)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
aS:
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bb = 72
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[2]))))
	ag = ba * 12
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	dI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	if uint32(dI) <= uint32(O) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3]))) = O + bc
	dJ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(O)>>4)))) = uint8(bb)
	v = O
aU:
	P = c + v
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = v + 16
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = bd
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gZ
	Fn3768(m, v, bd, b+248)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1560)) = base.F64_convert_i32_u(v)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b7
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g2
	Fn1774(m, b+4160, b+232, b+216)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g4
	goto r
at:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(a7)
	goto au
aR:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(a9)
	goto aS
aT:
	dK = Fn3696(m, bc, bb)
	a = m.M
	v = dK
	goto aU
aP:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bf)
	goto aQ
av:
	Q = base.I32_trunc_sat_f64_u(h5)
	goto aw
s:
	hl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hm
	Fn1554(m, b+4160, b+200, 172672, 1429712)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	bk = b + 4160
	b9 = hn
	goto ay
az:
	w = base.I32_trunc_sat_f64_u(h8)
	goto aA
u:
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hG
	Fn1559(m, b+4160, b+24, 149208, b+8, 1429856, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto v
aC:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	goto d
}
func Fn96(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c5, b, c6, c7, n, c, y, c8, O, c9, da, db, P, dc, dd, at int32
	var au, de, z, df, dg, dh, di, dj, dk, dl, dm, Q, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, av, aw, dx, dy, dz, ax, t, ay, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, az, aA, aB, R, A, dL, dM int32
	var dN, p, B, aC, dO, aD, aE, S, C, dP, dQ, dR, dS, u, dT, aF int32
	var D, aG, dU, dV, dW, aH, aI, aJ, dX, aK, dY, aL, aM, dZ, aN, aO int32
	var E, d0, d1, aP, d2, d3, d4, d5, d6, aQ, d7, T, aR, aS, d8, aT int32
	var d9, U, aU, aV, ea, aW, eb, V, aX, aY, ec, aZ, ed, W, a0, a1 int32
	var ee, ef, eg, a2, eh, X, a3, a4, ei, a5, ej, Y, a6, a7, ek, a8 int32
	var el, Z, a9, ba, em, bb, en, aa, bc, bd, eo, ep, be, bf, bg, ab int32
	var F, eq, er, es, o, G, bh, et, eu int32
	var d, ac, ev, ew, H, ex, ey, ez, eA, I, eB, eC, eD, eE, bi, bj int64
	var eF, eG, eH, eI, ad, eJ, eK, eL, eM, eN, bk, bl, bm, bn, eO, eP int64
	var eQ, eR, g, bo, bp, eS, eT, J, eU, eV, eW, eX, eY, eZ, K, e0 int64
	var e1, bq, L, e2, e3, e4, e5, e6, br, e7, e8, e9, fa, bs, bt, bu int64
	var bv, bw, bx, fb, fc, by, bz, fd, fe, ff, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, w, fr, bA, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, bB, fB, fC, bC, fD, fE, bD, bE, ae, af, bF, bG, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, bH, bI, bJ, bK, bL, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, h, bM, bN, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var bO, bP, bQ, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, bR, gh int64
	var gi, gj, bS, gk, gl, bT, gm, gn, gp, bU, gq, gr, gs, bV, gt, gu int64
	var gv, gw, gx, gy, bW, gz, gA, gB, gC, gD, bX, gE, gF, bY, gG, gH int64
	var gI, gJ, bZ, b0, b1, b2, ag, b3, b4, b5, b6, b7, ah, b8, b9, ca int64
	var cb, ai, cc, cd, ce, cf, cg, aj, gK, gL, gM, gN, gO, gP, gQ, gR int64
	var ch, ci, cj, ck, ak, cl, cm, cn, co, cp, al, cq, cr, cs, ct, am int64
	var cu, cv, cw, cx, cy, an, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, cz, cA, cB, g8, g9, ha, hb, cC, cD, hc int64
	var hd, he, hf, hg, hh int64
	var e, ao, x, cE, hi, hj, cF, cG, cH, cI, cJ, cK, hk, cL, cM, hl float64
	var cN, cO, hm, cP, hn, q, cQ, ap, cR, N, cS, f, ho, hp, hq, cT float64
	var cU, hr, v, cV, aq, cW, cX, cY, hs, r, cZ, ar, c0, ht, s, c1 float64
	var as, c2, hu, hv, c3, c4, i, j, k, l, hw float64
	c5 = m.G0
	b = c5 - 4560
	m.G0 = b
	if 33030144 <= uint32(b+2496) {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(c6-(b+2496)) < 131073 {
		goto o
	}
	Fn1427(m, b+2496)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
o:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	e = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = e
	ac = base.I64_extend_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ac
	Fn1334(m, b+2464, l1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	ao = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(O) & 255
	x = base.F64_convert_i32_u(l1)
	if 1 < uint32((O+-1)&255) {
		goto M
	}
	cE = float64(0)
	if base.F64_gt(ao, cE)|base.F64_lt(ao, cE) == 1 {
		goto p
	}
q:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = J
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = J
	Fn2475(m, b+4544, b+1344, b+1328)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eX
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	hk = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(Q) & 255
	if 1 < uint32((Q+-1)&255) {
		goto N
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) != 1 {
		goto d
	}
b:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	if dv != 7 {
		goto O
	}
	hm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if base.I32_trunc_sat_f64_u(hm) == 0 {
		goto P
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = x
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	cP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bz
	if bz == 1 {
		q = cP
		goto Q
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fe
	Fn1523(m, b+4544, b+1104)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	hn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	q = hn
Q:
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 2
	if aw&127 != 0 {
		goto T
	}
	N = float64(0)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = N
	cS = float64(0)
	if base.F64_gt(N, cS)|base.F64_lt(N, cS) != 0 {
		goto c
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fk
	Fn1341(m, b+4544, l1, b+1088, b+1072, b+1056)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
c:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	if dy == 0 {
		goto V
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fo
	Fn1559(m, b+4544, b+1040, 149152, b+1024, 1400696, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fq
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ax = 2
	Fn1511(m, b+2432, ax)
	a = m.M
	ho = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	t = n + base.I32_trunc_sat_f64_u(ho)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(w)
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(fr)
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = f
	hp = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = hp
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	if ay != 0 {
		goto W
	}
	dA = Fn3774(m, 189088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(dA)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bA
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fu
	Fn2020(m, b+4544, b+1008, 1073096, b+992)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
X:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fA
	Fn1559(m, b+4544, b+976, 158256, b+960, 1400768, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bB
	hq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = hq
	if bB != 6 {
		goto Y
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fC
	Fn1927(m, b+1968, b+832)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(bC+-1) {
		goto Z
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) == 1 {
		goto r
	}
s:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aA = 72
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[2]))))
	R = az * 12
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	dL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if uint32(dL) <= uint32(A) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = A + aB
	dM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dM+int32(uint32(A)>>4)))) = uint8(aA)
	p = A
ab:
	B = n + p
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p + 16
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f1
	Fn3768(m, p, aC, b+688)
	a = m.M
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f3
	Fn3768(m, p, 1, b+672)
	a = m.M
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f5
	Fn3768(m, p, 2, b+656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 3
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(p)
	bP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bP
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bO
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f8
	Fn1776(m, b+4544, b+640, b+624, b+608)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ga
ac:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gc
ad:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ge
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[2]))))
	S = aD * 12
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	if uint32(dP) <= uint32(C) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))) = C + aE
	dQ = *(*int32)(unsafe.Add(a, _consts[5]))
	dR = 72
	*(*uint8)(unsafe.Add(a, uint32(dQ+int32(uint32(C)>>4)))) = uint8(dR)
	u = C
af:
	dT = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aF + u
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 4
	aG = u + 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	base.MemoryFill(m, aF+aG, int32(0), int32(32))
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gg
	Fn3768(m, u, 0, b+592)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(u)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gj
	Fn97(m, b+4544, l1, b+576, b+560)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if y == 0 {
		goto ag
	}
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bS
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gl
	bT = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	Fn1777(m, b+2336, b+544, b+528, -1554927784)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if gm == 1 {
		aH = b + 2336
		goto ah
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gp
	Fn1523(m, b+1856, b+512)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aH = b + 1856
ah:
	v = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_s(aJ | 2048)
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bU
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gs
	Fn1559(m, b+4544, b+496, 48512, b+480, 1401056, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bV
	cX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = x
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	cY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(aK) & 255
	if bV == 1 {
		r = cX
		goto ak
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gu
	Fn1523(m, b+4544, b+464)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	r = hs
ak:
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
am:
	if aK&255 == 1 {
		s = cY
		goto an
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gw
	Fn1523(m, b+1856, b+448)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	s = ht
an:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_s(aO | aM)
	Fn1511(m, b+4544, 2)
	a = m.M
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gy
	hu = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	E = n + base.I32_trunc_sat_f64_u(hu)
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(d0)
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = 0
	d1 = 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(d1)
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	if aP != 0 {
		goto aq
	}
	d2 = Fn3774(m, 189152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(d2)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gB
	Fn2020(m, b+4544, b+432, 1073168, b+416)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
ar:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gD
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	hv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bX
	if bX != 6 {
		goto as
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gF
	Fn1927(m, b+1824, b+336)
	a = m.M
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bY+-1) {
		goto at
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto t
	}
u:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	bf = 72
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[2]))))
	ab = be * 12
	F = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	eq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	if uint32(eq) <= uint32(F) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3]))) = F + bg
	er = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(er+int32(uint32(F)>>4)))) = uint8(bf)
	o = F
av:
	G = n + o
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o + 16
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g1
	Fn3768(m, o, bh, b+240)
	a = m.M
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g3
	Fn3768(m, o, 1, b+224)
	a = m.M
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g5
	Fn3768(m, o, 2, b+208)
	a = m.M
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g7
	Fn3768(m, o, 3, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 4
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cz
	*(*float64)(unsafe.Add(a, uint32(b)+1736)) = base.F64_convert_i32_u(o)
	cA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cA
	cB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cz
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ha
	Fn1776(m, b+4544, b+176, b+160, b+144)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
aw:
	hw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hb
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = hw
ax:
	cC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cC
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cD
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	Fn1340(m, b+4544, l1, b+128, b+112, b+96, b+80)
	a = m.M
	eu = m.ExcPending
	if eu == 0 {
		m.G0 = b + 4560
		return
	}
a:
	return
V:
	Fn3694(m, 42, 85048)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = h
	bM = 4685732354122055680
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1509(m, b+2064, b+64, b+48, b+32, b+16)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b))) = fZ
	Fn3692(m, b)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	da = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if da != 0 {
		goto ay
	}
	hi = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(hi) == 0 {
		goto az
	}
ay:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = H
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = H
	Fn2475(m, l0, b+1632, b+1616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	hj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(P) & 255
	if 1 < uint32((P+-1)&255) {
		goto aA
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) != 1 {
		goto e
	}
v:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ad
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eJ
	if 1 < uint64(ad+-1) {
		goto aB
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) != 1 {
		goto f
	}
	goto c
M:
	if O&255 == 0 {
		goto q
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ew
	c9 = Fn3680(m, b+1648)
	a = m.M
	if c9 == 0 {
		goto q
	}
	goto p
az:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g
	bo = 4685723283151126528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g
	Fn1509(m, b+2272, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eT
	Fn3692(m, b+1360)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = I
	eB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = I
	Fn2475(m, b+2176, b+1584, b+1568)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l0)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bj != 1 {
		goto aC
	}
	z = base.B2i32(bi == 1) & base.F64_eq(cH, cI)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_s(z)
	goto v
aA:
	if P&255 == 0 {
		goto e
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eA
	dc = Fn3680(m, b+1600)
	a = m.M
	if dc != 0 {
		goto v
	}
	goto e
aC:
	at = base.I32_wrap_i64(bi)
	au = base.I32_wrap_i64(bj)
	if au&-129 != 67 {
		goto aD
	}
	if at&-129 == 67 {
		eF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eF
		eG = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eG
		eH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
		*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eH
		eI = *(*int64)(unsafe.Add(a, uint32(b)+2184))
		*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eI
		de = Fn3787(m, b+1552, b+1536)
		a = m.M
		z = de
		goto g
	}
aD:
	if au != at {
		z = 0
		goto g
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(cH) == base.I32_trunc_sat_f64_u(cI))
	goto g
f:
	eM = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eM
	eN = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eN
	Fn3806(m, b+2400, b+1504, 84560, 1399904)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bk
	Fn3806(m, b+2368, b+1488, 84576, 1399976)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bm
	bn = 4685727131441823744
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bm
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eR
	Fn2464(m, b+4544, b+1472, b+1456, b+1440)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = x
	dj = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = uint8(dj)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = 4607182418800017408
	goto c
aB:
	if ad == 0 {
		goto f
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eL
	df = Fn3680(m, b+1520)
	a = m.M
	if df != 0 {
		goto c
	}
	goto f
d:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = K
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = K
	Fn2475(m, l4, b+1296, b+1280)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = x
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	hl = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = hl
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = L
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e6
	Fn2469(m, b+2384, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(br+-1) {
		goto aE
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) != 1 {
		goto h
	}
	goto b
N:
	if Q&255 == 0 {
		goto d
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eZ
	dn = Fn3680(m, b+1312)
	a = m.M
	if dn != 0 {
		goto b
	}
	goto d
h:
	e9 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e9
	fa = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fa
	Fn3806(m, b+4544, b+1184, 84560, 1400048)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bs
	Fn3806(m, b+2352, b+1168, 84576, 1400120)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bu = 4685729880220893184
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bu
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bw
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fc
	Fn2464(m, b+4544, b+1152, b+1136, b+1120)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = uint8(du)
	by = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = by
	goto b
aE:
	if br == 0 {
		goto h
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e8
	dq = Fn3680(m, b+1200)
	a = m.M
	if dq != 0 {
		goto b
	}
	goto h
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		av = 0
		goto aF
	}
	cQ = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cQ)), q)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto aG
	}
	cR = ap
aH:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
aF:
	aw = av
	goto S
aG:
	cR = base.F64_add(ap, cQ)
	goto aH
T:
	N = float64(1)
	goto U
W:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ay)
	goto X
Y:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bH
	Fn3806(m, b+4544, b+944, 86128, 1689632)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = hr
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bJ
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bK
	bL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bJ
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fV
	Fn2507(m, b+4544, b+928, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fX
	goto ad
r:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bD
	Fn3806(m, b+4544, b+800, 86128, 1400984)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = af
	bF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bF
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fM
	Fn2507(m, b+2416, b+784, b+768, b+752, b+736, b+720, b+704)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto ac
Z:
	if bC == 0 {
		goto s
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fE
	dD = Fn3680(m, b+816)
	a = m.M
	if dD == 0 {
		goto s
	}
	goto r
aa:
	dN = Fn3696(m, aB, aA)
	a = m.M
	p = dN
	goto ab
ae:
	dS = Fn3696(m, aE, 72)
	a = m.M
	u = dS
	goto af
ag:
	Fn3694(m, 42, 85048)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aI = 0
		goto aI
	}
	cV = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cV)), v)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto aJ
	}
	cW = aq
aK:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cW))
aI:
	aJ = aI
	goto aj
aJ:
	cW = base.F64_add(aq, cV)
	goto aK
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aL = 0
		goto aL
	}
	cZ = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cZ)), r)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto aM
	}
	c0 = ar
aN:
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c0))
aL:
	aM = aL
	goto am
aM:
	c0 = base.F64_add(ar, cZ)
	goto aN
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aN = 0
		goto aO
	}
	c1 = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), c1)), s)
	if base.F64_lt(as, float64(0)) != 0 {
		goto aP
	}
	c2 = as
aQ:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c2))
aO:
	aO = aN
	goto ap
aP:
	c2 = base.F64_add(as, c1)
	goto aQ
aq:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(aP)
	goto ar
as:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gR
	Fn3806(m, b+2288, b+400, 86128, 1689704)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = -2190227162529792
	switch y + -1 {
	case 0:
		goto aR
	default:
	case 3:
		goto aS
	}
aT:
	ak = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ak
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cm = cl + -1
	if 3 < uint64(cm) {
		goto i
	}
	switch base.I32_wrap_i64(cm) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aU
	}
	cn = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cn) {
		goto aV
	}
	co = cn
aW:
	al = co
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = al
	cq = w + -1
	if 3 < uint64(cq) {
		goto j
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aX
	}
	cr = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cr) {
		goto aY
	}
	cs = cr
aZ:
	am = cs
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = am
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cv = cu + -1
	if 3 < uint64(cv) {
		goto k
	}
	switch base.I32_wrap_i64(cv) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto a0
	}
	cw = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cw) {
		goto a1
	}
	cx = cw
a2:
	an = cx
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = an
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gX
	Fn2513(m, b+4544, b+384, b+368, b+352, 5, b+1680)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gZ
	goto ax
t:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gJ
	Fn3806(m, b+2304, b+304, 86128, 1401272)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = -2190227162529792
	switch y + -1 {
	case 0:
		goto a3
	default:
	case 3:
		goto a4
	}
a5:
	ag = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ag
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	b4 = b3 + -1
	if 3 < uint64(b4) {
		goto l
	}
	switch base.I32_wrap_i64(b4) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto a6
	}
	b5 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(b5) {
		goto a7
	}
	b6 = b5
a8:
	ah = b6
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ah
	b8 = w + -1
	if 3 < uint64(b8) {
		goto m
	}
	switch base.I32_wrap_i64(b8) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a9
	}
	b9 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(b9) {
		goto ba
	}
	ca = b9
bb:
	ai = ca
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ai
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cd = cc + -1
	if 3 < uint64(cd) {
		goto n
	}
	switch base.I32_wrap_i64(cd) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bc
	}
	ce = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ce) {
		goto bd
	}
	cf = ce
be:
	aj = cf
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aj
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gP
	Fn2513(m, b+4544, b+288, b+272, b+256, 5, b+1768)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto aw
at:
	if bY == 0 {
		goto u
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gH
	d4 = Fn3680(m, b+320)
	a = m.M
	if d4 == 0 {
		goto u
	}
	goto t
a4:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto a5
	}
bf:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	aS = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
bg:
	ag = base.I64_extend_i32_u(aS) | -2212217395085312
	goto A
a3:
	b0 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(b0) {
		goto bh
	}
	b1 = b0
bi:
	ag = b1
	goto A
bh:
	b1 = 9221120237041090560
	goto bi
E:
	d6 = 0
	aQ = Fn3674(m, d6, 4)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, _consts[0]))
	T = aQ + d7
	b2 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(T))) = base.F64_lt(e, float64(0))
	if uint64(b2) < 4294967296 {
		goto bj
	}
	aR = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aR
	aS = aQ
	goto bg
bj:
	aR = 1
	goto bk
l:
	ah = b3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto B
a6:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bl
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto l
	}
bl:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	aV = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bm:
	ah = base.I64_extend_i32_u(aV) | -2212217395085312
	goto B
a7:
	b6 = 9221120237041090560
	goto a8
F:
	d8 = 0
	aT = Fn3674(m, d8, 4)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = aT + d9
	b7 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(i, float64(0))
	if uint64(b7) < 4294967296 {
		goto bn
	}
	aU = 2
bo:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aU
	aV = aT
	goto bm
bn:
	aU = 1
	goto bo
m:
	ai = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto C
a9:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bp
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto m
	}
bp:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	aY = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bq:
	ai = base.I64_extend_i32_u(aY) | -2212217395085312
	goto C
ba:
	ca = 9221120237041090560
	goto bb
G:
	ea = 0
	aW = Fn3674(m, ea, 4)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	V = aW + eb
	cb = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(f, float64(0))
	if uint64(cb) < 4294967296 {
		goto br
	}
	aX = 2
bs:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aX
	aY = aW
	goto bq
br:
	aX = 1
	goto bs
n:
	aj = cc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto D
bc:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bt
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto n
	}
bt:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	a1 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bu:
	aj = base.I64_extend_i32_u(a1) | -2212217395085312
	goto D
bd:
	cf = 9221120237041090560
	goto be
H:
	ec = 0
	aZ = Fn3674(m, ec, 4)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aZ + ed
	cg = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(W))) = base.F64_lt(j, float64(0))
	if uint64(cg) < 4294967296 {
		goto bv
	}
	a0 = 2
bw:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a0
	a1 = aZ
	goto bu
bv:
	a0 = 1
	goto bw
aS:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto aT
	}
bx:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	a4 = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
by:
	ak = base.I64_extend_i32_u(a4) | -2212217395085312
	goto w
aR:
	ci = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ci) {
		goto bz
	}
	cj = ci
bA:
	ak = cj
	goto w
bz:
	cj = 9221120237041090560
	goto bA
I:
	eg = 0
	a2 = Fn3674(m, eg, 4)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	X = a2 + eh
	ck = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(e, float64(0))
	if uint64(ck) < 4294967296 {
		goto bB
	}
	a3 = 2
bC:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a3
	a4 = a2
	goto by
bB:
	a3 = 1
	goto bC
i:
	al = cl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto x
aU:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bD
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto i
	}
bD:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	a7 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bE:
	al = base.I64_extend_i32_u(a7) | -2212217395085312
	goto x
aV:
	co = 9221120237041090560
	goto aW
J:
	ei = 0
	a5 = Fn3674(m, ei, 4)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = a5 + ej
	cp = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(k, float64(0))
	if uint64(cp) < 4294967296 {
		goto bF
	}
	a6 = 2
bG:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a6
	a7 = a5
	goto bE
bF:
	a6 = 1
	goto bG
j:
	am = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto y
aX:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
bH:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	ba = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bI:
	am = base.I64_extend_i32_u(ba) | -2212217395085312
	goto y
aY:
	cs = 9221120237041090560
	goto aZ
K:
	ek = 0
	a8 = Fn3674(m, ek, 4)
	a = m.M
	el = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = a8 + el
	ct = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(f, float64(0))
	if uint64(ct) < 4294967296 {
		goto bJ
	}
	a9 = 2
bK:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a9
	ba = a8
	goto bI
bJ:
	a9 = 1
	goto bK
k:
	an = cu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto z
a0:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bL
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto k
	}
bL:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bM:
	an = base.I64_extend_i32_u(bd) | -2212217395085312
	goto z
a1:
	cx = 9221120237041090560
	goto a2
L:
	em = 0
	bb = Fn3674(m, em, 4)
	a = m.M
	en = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = bb + en
	cy = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(l, float64(0))
	if uint64(cy) < 4294967296 {
		goto bN
	}
	bc = 2
bO:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bc
	bd = bb
	goto bM
bN:
	bc = 1
	goto bO
au:
	es = Fn3696(m, bg, bf)
	a = m.M
	o = es
	goto av
}
func Fn100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, bB, b, an, ao, f, d, k, p, R, S, T, ap, bC, bD, r int32
	var n, s, bE, bF, bG, bH, bI, bJ, bK, U, bL, bM, bN, aq, bO, V int32
	var bP, ar, as, bQ, bR, at, W, X, I, au, bS, bT, av, bU, aw, bV int32
	var ax, ay, x, y, u, F, az, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var Y, h, i, c, e, b5, b6, b7, b8, aA, aB, aC, b9, aD, ca, cb int32
	var cc, aE, Z, aF, l, cd, aG, ce, aa, o, aH, cf, ab, aI, q, K int32
	var cg, ch, aJ, ci, cj, ck, cl, cm, cn, co, aK, aL, aM, ac, L, cp int32
	var cq, cr, G, N, aN, cs, ct, z, A, B, cu, aO, aP, ad, O, cv int32
	var cw, cx, cy, C, aQ, cz, P, cA, aR, aS, ae, aT, aU, cB, af, cC int32
	var cD, cE, cF, cG, cH, cI, cJ int32
	var ag, cK, t, cL, cM, aV, cN, aW, ah, w, cO, cP, g, cQ, cR, J float64
	var Q, aX, aY, cS, H, aZ, ai, a0, a1, a2, cT, D, a3, aj, a4, cU float64
	var E, a5, ak, a6, cV, cW, a7, a8, cX float64
	var j, a9, cY, cZ, c0, c1, c2, ba, bb, c3, c4, c5, c6, c7, bc, c8 int64
	var c9, da, db, dc, bd, be, bf, bg, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, dp, dq, dr, ds, bh, dt, du, dv, bi, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, bj, dF, dG, al, dH, dI, am, dJ, dK, dL int64
	var dM, dN, bk, bl, bm, dO, dP, dQ, dR, dS, bn, dT, dU, dV, bo, dW int64
	var dX, dY, dZ, bp, d0, d1, d2, bq, d3, d4, br, d5, d6, d7, d8, bs int64
	var bt, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bu, bv, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, bw, bx, by, ev, ew, ex, ey int64
	var ez, bz, bA, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int64
	_, _, _, _, _, _ = bP, bR, bS, bX, b0, b9
	v = 0
	bB = m.G0
	b = bB - 5888
	m.G0 = b
	an = 33030144
	ao = -1
	f = v
	d = v
	k = v
	p = v
	R = v
	S = v
	T = v
	ag = float64(0)
	ap = v
n:
	if ao == 1 {
		x = p
		y = R
		u = S
		F = T
		w = ag
		az = ap
		goto f
	}
	if uint32(an) <= uint32(b+1696) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bC-(b+1696)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ag
	Fn1427(m, b+1696)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = j
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	n = r + l1
	cK = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	s = b + 1688
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c0
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c2
	Fn1255(m, b+1664, l1, b+952, b+936, b+920)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ba
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ba
	Fn2471(m, b+1408, b+904, b+888)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(l3))) = c6
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c7
	cL = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = cL
	if uint32(an) <= uint32(b+3776) {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bG-(b+3776)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	Fn1427(m, b+3776)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	Fn914(m, b+3760, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[65]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bc
	cM = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = cM
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bc
	db = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dc
	Fn1255(m, b+1376, l1, b+872, b+856, b+840)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = be
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bf
	Fn2471(m, l2, b+824, b+808)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U != 33 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = de
	Fn1896(m, b+1344, b+792)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	df = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dg
	bL = Fn3786(m, b+776, 26712, 6)
	a = m.M
	aV = base.F64_convert_i32_s(bL)
p:
	if base.F64_eq(aV, float64(0)) != 0 {
		Y = p
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bM != 7 {
		goto q
	}
	cN = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cN) == 0 {
		Y = p
		goto c
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = di
	Fn3806(m, b+1680, b+760, 47120, 1418336)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if aq != 33 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dk
	Fn1896(m, b+1328, b+744)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dm
	bO = Fn3786(m, b+728, 26696, 8)
	a = m.M
	ah = base.F64_convert_i32_s(bO)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = ah
	V = b + 1672
	if base.F64_eq(ah, float64(0)) != 0 {
		Y = V
		goto c
	}
	bP = 0
	ar = *(*int32)(unsafe.Add(a, _consts[67]))
	as = ar + 1
	*(*int32)(unsafe.Add(a, _consts[67])) = as
	bQ = *(*int32)(unsafe.Add(a, _consts[68]))
	if ar < bQ {
		aw = as
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = t
	bR = 0
	at = *(*int32)(unsafe.Add(a, _consts[67]))
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	if at <= W {
		au = W
		goto t
	}
	X = W
u:
	if X != 0 {
		goto v
	}
	I = 8
w:
	if I < at {
		X = I
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = I
	au = I
t:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[69]))
	av = Fn1423(m, bT, au*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[69])) = av
	if av != 0 {
		goto x
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
	m.G0 = b + 5888
	return
a:
	cA = int32(m.ExcTag)
	eM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cA == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	Fn914(m, b+1264, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dE
	Fn3806(m, b+1248, b+632, 158256, 1418408)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bj
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bj
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dF
	Fn3806(m, b+1232, b+616, 158104, 1418480)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dG
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dI
	Fn3806(m, b+1216, b+600, 149152, 1418552)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = am
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = al
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if al != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 2
	aA = base.B2i32(am != 1) | base.F64_ne(J, Q)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(aA)
	if aA != 0 {
		goto b
	}
	z = f
	A = d
	B = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	cu = 3
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[2]))))
	ad = aO * 12
	O = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	if uint32(cv) <= uint32(O) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3]))) = O + aP
	cw = *(*int32)(unsafe.Add(a, _consts[5]))
	cx = 72
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(O)>>4)))) = uint8(cx)
	C = O
D:
	aQ = 0
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	P = cz + C
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eH
	Fn3768(m, C, 0, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eJ
	Fn3768(m, C, 1, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eL
	Fn3768(m, C, 2, b+8)
	a = m.M
	goto y
c:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dA
	h = Y
	i = s
	c = n
	e = r
	g = t
	goto j
f:
	if az != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = w
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = do
	Fn1068(m, b+1312, l1, b+648)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = bY + -1
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dq
	h = x
	i = y
	c = u
	e = F
	g = w
	goto j
o:
	aV = base.F64_convert_i32_u(base.B2i32(2 < uint32(U&-5)) & base.B2i32(U&-129 != 67))
	goto p
r:
	if aq == 6 {
		goto F
	}
	aW = float64(0)
G:
	ah = aW
	goto s
F:
	aW = float64(1)
	goto G
i:
	bV = *(*int32)(unsafe.Add(a, _consts[69]))
	ax = bV + aw*164 + -164
	ay = b + 972
	if ay == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	x = V
	y = s
	u = n
	F = r
	w = t
	az = 0
	goto f
x:
	bU = *(*int32)(unsafe.Add(a, _consts[67]))
	aw = bU
	goto i
v:
	I = X << 1
	goto w
H:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bZ = 0
	dr = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dr
	b0 = 8
	ds = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ds
	*(*int64)(unsafe.Add(a, uint32(y))) = 37
	b1 = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = b1 + -1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = y
	cO = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cO
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[75]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = F
	dt = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	b2 = Fn3804(m, b+712, b+696)
	a = m.M
	if b2 == bZ {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = u
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bi
	cP = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bi
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dw
	Fn3692(m, b+680)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = w
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dy
	Fn3692(m, b+664)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto d
b:
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bk
	cS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cS
	if bk != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	Fn3694(m, 42, 85048)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
B:
	aB = base.I32_wrap_i64(am)
	aC = base.I32_wrap_i64(al)
	if aC&-129 != 67 {
		goto K
	}
	if aB&-129 == 67 {
		goto L
	}
K:
	if aC == aB {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = 4607182418800017408
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dN
	aD = Fn3787(m, b+584, b+568)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 2
	if aD != 0 {
		goto N
	}
	aY = float64(1)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = aY
	if aD != 0 {
		z = f
		A = d
		B = k
		goto e
	}
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 2
	b9 = base.B2i32(base.I32_trunc_sat_f64_u(J) != base.I32_trunc_sat_f64_u(Q))
	if base.I32_trunc_sat_f64_u(J) != base.I32_trunc_sat_f64_u(Q) {
		goto P
	}
	aX = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = aX
	if base.I32_trunc_sat_f64_u(J) != base.I32_trunc_sat_f64_u(Q) {
		goto b
	}
	z = f
	A = d
	B = k
	goto e
P:
	aX = float64(1)
	goto Q
N:
	aY = float64(0)
	goto O
J:
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bl
	bm = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	Fn1777(m, b+1568, b+552, b+536, -1554927784)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if dQ != 1 {
		goto R
	}
	aE = b + 1568
S:
	H = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
	l = k
U:
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_s(aF | 2048)
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	Fn1559(m, b+1184, b+504, 48512, b+488, 1418624, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = g
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bo
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = a1
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = a2
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = base.I64_extend_i32_u(aG) & 255
	if bo == 1 {
		D = a1
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dX
	Fn1523(m, b+1136, b+472)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	D = cT
V:
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	o = f
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
X:
	if aG&255 == 1 {
		E = a2
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dZ
	Fn1523(m, b+1120, b+456)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	E = cU
Y:
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
	q = d
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_s(aI | aH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	Fn1511(m, b+1504, 2)
	a = m.M
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	K = e + base.I32_trunc_sat_f64_u(cV)
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = 0
	ch = 1
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(ch)
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	if aJ != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	ci = Fn3774(m, 193216)
	a = m.M
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(ci)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bp
	Fn2020(m, b+1088, b+440, 1075400, b+424)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
ac:
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bq
	cW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cW
	if bq != 6 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d4
	Fn1927(m, b+1072, b+312)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(br+-1) {
		goto ae
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aL = 72
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[2]))))
	ac = aK * 12
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	cp = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	if uint32(cp) <= uint32(L) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3]))) = L + aM
	cq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(L)>>4)))) = uint8(aL)
	G = L
ag:
	N = e + G
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = G + 16
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = aN
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	er = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = es
	Fn3768(m, G, aN, b+184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	et = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eu
	Fn3768(m, G, 1, b+168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = 2
	bw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bw
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bx
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(G)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	Fn1776(m, b+1456, b+152, b+136, b+120)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
ah:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ez
ai:
	bz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bz
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	Fn1340(m, b+976, l1, b+104, b+88, b+72, b+56)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	z = o
	A = q
	B = l
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dS
	Fn1523(m, b+1152, b+520)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aE = b + 1152
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		Z = 0
		goto aj
	}
	aZ = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), aZ)), H)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto ak
	}
	a0 = ai
al:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
aj:
	aF = Z
	l = Z
	goto U
ak:
	a0 = base.F64_add(ai, aZ)
	goto al
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		aa = 0
		goto am
	}
	a3 = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), a3)), D)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto an
	}
	a4 = aj
ao:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
am:
	o = aa
	aH = aa
	goto X
an:
	a4 = base.F64_add(aj, a3)
	goto ao
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		ab = 0
		goto ap
	}
	a5 = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), a5)), E)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto aq
	}
	a6 = ak
ar:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a6))
ap:
	aI = ab
	q = ab
	goto aa
aq:
	a6 = base.F64_add(ak, a5)
	goto ar
ab:
	*(*uint16)(unsafe.Add(a, uint32(K)+6)) = uint16(aJ)
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ei
	Fn3806(m, b+1424, b+408, 86128, 1691000)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bu
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	ep = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eq
	Fn3633(m, b+1472, b+392, b+376, b+360, b+344, b+328)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto ai
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d8
	Fn3806(m, b+1440, b+280, 86128, 1418768)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bs
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eg
	Fn3633(m, b+1456, b+264, b+248, b+232, b+216, b+200)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto ah
ae:
	if br == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d6
	ck = Fn3680(m, b+296)
	a = m.M
	if ck == 0 {
		goto l
	}
	goto k
af:
	cr = Fn3696(m, aM, aL)
	a = m.M
	G = cr
	goto ag
C:
	cy = Fn3696(m, aP, 72)
	a = m.M
	C = cy
	goto D
z:
	aR = int32(eM)
	m.G0 = b
	aS = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = b + 972
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aU == 0 {
		goto m
	}
	if aT == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cB == aT {
		goto as
	}
	af = 0
at:
	if af != 0 {
		cX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
		cC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
		cD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
		cE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
		cF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
		cG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
		cH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		cI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
		ao = af
		f = cH
		d = cI
		k = cG
		p = cF
		R = cE
		S = cD
		T = cC
		ag = cX
		ap = aS
		goto n
	}
	Fn21(m, ae, aS)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	af = aU
	goto at
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var cy, a, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, ac, ad, ae, af int32
	var ag, cJ, cK, cL, ah, ai, aj, ak, al, cM, cN, cO, am, an, ao, ap int32
	var aq, cP, cQ, cR, cS, cT, cU, ar, as, at, au, av, aw, t, ax, C int32
	var cV, cW, ay, az, aA, aB, cX, aC, u, cY, cZ, aD, c0, aE, v, c1 int32
	var c2, w, aF, f, aG, D, c3, c4, c5, aH, c6, c7, c8, c9, E, da int32
	var aI, x, db, dc, y, z, dd, de, df, dg, dh, aJ, g, di, dj, dk int32
	var aK, dl, dm, dn, do, aL, dp, dq, aM, aN, aO, dr, ds, aP, aQ, dt int32
	var aR, du, dv, dw, dx, dy, aS, aT, aU, dz, aV, aW, dA, aX, aY, dB int32
	var aZ, a0, dC, dD int32
	var d, dE, dF, dG, dH, dI, dJ, dK, dL, a1, a2, dM, dN, dO, dP, a3 int64
	var a4, dQ, dR, dS, dT, a5, a6, dU, dV, dW, dX, a7, a8, dY, dZ, d0 int64
	var d1, d2, a9, d3, d4, d5, d6, d7, ba, bb, d8, d9, bc, ea, eb, ec int64
	var bd, ed, ee, ef, eg, eh, be, bf, ei, ej, bg, ek, el, em, bh, en int64
	var eo, ep, eq, er, bi, bj, es, et, eu, ev, ew, ex, bk, bl, ey, ez int64
	var bm, bn, eA, eB, bo, bp, eC, bq, eD, eE, br, A, bs, eF, eG, eH int64
	var eI, eJ, F, G, bt, bu, eK, eL, eM, eN, eO, eP, bv, bw, eQ, eR int64
	var eS, eT, bx, eU, H, I, by, bz, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var bA, bB, e3, e4, e5, e6, e7, e8, h, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, bC, bD, fr, bE, fs int64
	var ft, fu, fv, fw, fx, bF, bG, J, K, bH, bI, fy, fz, fA, fB, fC int64
	var fD, fE, fF, bJ, bK, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, i, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, gd, bL, bM, ge, bN, gf, gg, gh, bO int64
	var bP, bQ, gi, gj, bR, gk, gl, gm, bS, gn, gp, gq, gr, gs, gt, bT int64
	var bU, gu, gv, gw, gx, gy, gz, L, gA, gB, gC, gD, gE, gF, bV, N int64
	var gG, gH, gI, bW, bX, gJ, gK, bY, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, bZ, gW, gX, gY, b0 int64
	var l, b1, O, b2, B, b3, P, b4, n, b5, Q, b6, b7, R, b8, o float64
	var b9, S, ca, cb, T, cc, p, cd, U, ce, cf, V, cg, gZ, g0, c float64
	var ch, W, ci, g1, g2, g3, g4, g5, e, g6, g7, g8, cj, q, ck, X float64
	var cl, g9, ha, hb, cm, cn, hc, co, cp, hd, he, r, cq, Y, cr, hf float64
	var j, cs, Z, ct, hg, k, cu, aa, cv, s, cw, ab, cx float64
	_ = dd
	cy = m.G0
	a = cy - 4176
	m.G0 = a
	if 33030144 <= uint32(a+2128) {
		goto l
	}
	cz = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(cz-(a+2128)) < 131073 {
		goto l
	}
	Fn1427(m, a+2128)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = d
	dE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dF
	Fn3806(m, a+2096, a+1440, 141608, 1475720)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = l4
	cC = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cC == 0 {
		goto E
	}
	dI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dL
	Fn1559(m, a+2080, a+1424, 141608, a+1408, 1475792, 1)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = a1
	a2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = a2
	dM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	dN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a2
	Fn1559(m, a+1952, a+1392, 148288, a+1376, 1475864, 1)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dP
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = a4
	dQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = a4
	Fn1559(m, a+1952, a+1360, 148312, a+1344, 1475936, 1)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dT
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = a6
	dU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = a6
	Fn1559(m, a+1952, a+1328, 148328, a+1312, 1476008, 1)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dX
	a7 = 4684340647279198208
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = a8
	dY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = a8
	Fn1777(m, a+2016, a+1296, a+1280, 917785176)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if d0 == 1 {
		ac = a + 2016
		goto F
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = d2
	Fn1523(m, a+1856, a+1264)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ac = a + 1856
F:
	l = *(*float64)(unsafe.Add(b, uint32(ac)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
H:
	B = base.F64_abs(l4)
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
J:
	a9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = a9
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_s(ag & ae)
	d3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = a9
	Fn1559(m, a+1952, a+1248, 148448, a+1232, 1476080, 1)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = d7
	ba = 4684730973907058688
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ba
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bb
	d8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bb
	Fn1777(m, a+1952, a+1216, a+1200, -30831259)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bc
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ea
	if bc == 1 {
		ah = a + 2016
		goto K
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ec
	Fn1523(m, a+1856, a+1184)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ah = a + 1856
K:
	n = *(*float64)(unsafe.Add(b, uint32(ah)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
M:
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
O:
	bd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bd
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_s(al & aj)
	ed = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bd
	Fn1559(m, a+1952, a+1168, 159808, a+1152, 1476152, 1)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eh
	be = 4684588862029168640
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = be
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bf
	ei = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bf
	Fn1777(m, a+1952, a+1136, a+1120, 118560404)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bg
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ek
	if bg == 1 {
		am = a + 2016
		goto P
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = em
	Fn1523(m, a+1856, a+1104)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	am = a + 1856
P:
	o = *(*float64)(unsafe.Add(b, uint32(am)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
R:
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
T:
	bh = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bh
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_s(aq & ao)
	en = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bh
	Fn1559(m, a+1952, a+1088, 155672, a+1072, 1476224, 1)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = er
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bi
	bj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bj
	es = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = et
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bj
	Fn1559(m, a+1952, a+1056, 184432, a+1040, 1476296, 1)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ex
	Fn3806(m, a+1952, a+1024, 159832, 1476368)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bk
	ey = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ez
	Fn3806(m, a+1952, a+1008, 148360, 1476440)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bm
	eA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eB
	Fn3806(m, a+1952, a+992, 148264, 1476512)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bp
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eC
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bq
	if bq == 1 {
		ar = a + 2096
		goto U
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = eE
	Fn1523(m, a+1952, a+976)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ar = a + 1952
U:
	p = *(*float64)(unsafe.Add(b, uint32(ar)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
W:
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
Y:
	aw = at & (av ^ -1)
	if aw < 1 {
		goto m
	}
	t = *(*int32)(unsafe.Add(b, _consts[0]))
	ax = t + l1
	C = aw
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(l1)
	br = int64(*(*uint8)(unsafe.Add(b, uint32(ax)+1088)))
	gZ = *(*float64)(unsafe.Add(b, uint32(ax)+1080))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = gZ
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_u(C)
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = br
	bs = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bs
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eG
	Fn2464(m, a+2000, a+960, a+944, a+928)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if eH == 1 {
		ay = a + 2000
		goto aa
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eJ
	Fn1523(m, a+1952, a+912)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ay = a + 1952
aa:
	g0 = *(*float64)(unsafe.Add(b, uint32(ay)))
	c = base.F64_sub(float64(31), g0)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = c
	aB = *(*int32)(unsafe.Add(b, uint32(a)+2072))
	if aB == 72 {
		goto ad
	}
	if aB != 0 {
		goto ae
	}
	Fn3694(m, 42, 85048)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
E:
	Fn3694(m, 42, 85048)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ad = 0
		goto af
	}
	b1 = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), b1)), l)
	if base.F64_lt(O, float64(0)) != 0 {
		goto ag
	}
	b2 = O
ah:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
af:
	ae = ad
	goto H
ag:
	b2 = base.F64_add(O, b1)
	goto ah
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		af = 0
		goto ai
	}
	b3 = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), b3)), l4)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aj
	}
	b4 = P
ak:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b4))
ai:
	ag = af
	goto J
aj:
	b4 = base.F64_add(P, b3)
	goto ak
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ai = 0
		goto al
	}
	b5 = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), b5)), n)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto am
	}
	b6 = Q
an:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b6))
al:
	aj = ai
	goto M
am:
	b6 = base.F64_add(Q, b5)
	goto an
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		ak = 0
		goto ao
	}
	b7 = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), b7)), l4)
	if base.F64_lt(R, float64(0)) != 0 {
		goto ap
	}
	b8 = R
aq:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b8))
ao:
	al = ak
	goto O
ap:
	b8 = base.F64_add(R, b7)
	goto aq
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		an = 0
		goto ar
	}
	b9 = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), b9)), o)
	if base.F64_lt(S, float64(0)) != 0 {
		goto as
	}
	ca = S
at:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ca))
ar:
	ao = an
	goto R
as:
	ca = base.F64_add(S, b9)
	goto at
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		ap = 0
		goto au
	}
	cb = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), cb)), l4)
	if base.F64_lt(T, float64(0)) != 0 {
		goto av
	}
	cc = T
aw:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
au:
	aq = ap
	goto T
av:
	cc = base.F64_add(T, cb)
	goto aw
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		as = 0
		goto ax
	}
	cd = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cd)), p)
	if base.F64_lt(U, float64(0)) != 0 {
		goto ay
	}
	ce = U
az:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
ax:
	at = as
	goto W
ay:
	ce = base.F64_add(U, cd)
	goto az
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		au = 0
		goto aA
	}
	cf = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), cf)), l4)
	if base.F64_lt(V, float64(0)) != 0 {
		goto aB
	}
	cg = V
aC:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
aA:
	av = au
	goto Y
aB:
	cg = base.F64_add(V, cf)
	goto aC
m:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	gt = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	g9 = *(*float64)(unsafe.Add(b, uint32(l5)))
	aQ = base.B2i32(gt != 1) | base.F64_ne(g9, float64(0))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(aQ)
	if aQ != 1 {
		goto aD
	}
	bT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bT
	bU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bU
	gu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bT
	Fn651(m, a+1952, l1, a+208, a+192, a+176)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
aD:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	gy = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	ha = *(*float64)(unsafe.Add(b, uint32(l7)))
	aR = base.B2i32(gy != 1) | base.F64_ne(ha, float64(0))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(aR)
	if aR != 1 {
		goto aE
	}
	gz = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	hb = *(*float64)(unsafe.Add(b, uint32(l6)))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(base.B2i32(gz == 1) & base.F64_eq(hb, float64(0)))
aE:
	L = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = L
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = gA
	if 1 < uint64(L+-1) {
		goto aF
	}
	cm = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto n
	}
b:
	N = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = N
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = gG
	if 1 < uint64(N+-1) {
		goto aG
	}
	co = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto o
	}
c:
	b0 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b0
	*(*int64)(unsafe.Add(b, uint32(l0))) = b0
	m.G0 = a + 4176
	return
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		az = 0
		goto aH
	}
	ch = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ch)), c)
	if base.F64_lt(W, float64(0)) != 0 {
		goto aI
	}
	ci = W
aJ:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ci))
aH:
	aA = az
	goto ac
aI:
	ci = base.F64_add(W, ch)
	goto aJ
d:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bx
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = c
	aD = base.I32_wrap_i64(bx)
	if aD == 72 {
		goto aK
	}
	if aD != 0 {
		goto aL
	}
	Fn3694(m, 42, 85048)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bv
	bw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bw
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bw
	Fn1764(m, a+1952, a+832, a+816, a+800)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto d
ad:
	g1 = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto p
	}
	u = base.I32_trunc_sat_f64_u(c)
aM:
	if 2147483646 < uint32(u) {
		goto q
	}
	if base.F64_ne(c, base.F64_convert_i32_u(u)) != 0 {
		goto q
	}
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = F
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = F
	Fn3771(m, base.I32_trunc_sat_f64_u(g1), u, a+848)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = G
	goto d
p:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aN
	}
	aC = 0
aO:
	u = aC
	goto aM
aN:
	aC = -1
	goto aO
q:
	bt = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bt
	bu = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bu
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bu
	Fn1764(m, a+1952, a+896, a+880, a+864)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = eP
	goto d
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = c
	w = *(*int32)(unsafe.Add(b, uint32(a)+2040))
	if w != 72 {
		goto aP
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto s
	}
	f = base.I32_trunc_sat_f64_u(c)
aQ:
	if 2147483646 < uint32(f) {
		goto t
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto t
	}
	g3 = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	aG = base.I32_trunc_sat_f64_u(g3)
	D = t + aG
	c3 = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(c3) <= uint32(f) {
		goto e
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(c4) <= uint32(f) {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(D)+4))
	h = *(*int64)(unsafe.Add(b, uint32(t+c5+f<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto aR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = h
f:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bD
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fr
	if base.I32_wrap_i64(bD) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(aG)
	bE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bE
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fs
	Fn2157(m, a+1952, a+576, f)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fu
aS:
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fw
g:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fx
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bF
	g4 = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	E = base.I32_trunc_sat_f64_u(g4)
	bG = bF & 4294967295
	if bG != 7 {
		goto aT
	}
	if E == 0 {
		goto h
	}
aT:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = c
	if w == 72 {
		goto aU
	}
	if w != 0 {
		goto aV
	}
	Fn3694(m, 42, 85048)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bA = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bA
	bB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bB
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bB
	Fn1764(m, a+1952, a+720, a+704, a+688)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = e8
	goto r
aK:
	g2 = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto u
	}
	v = base.I32_trunc_sat_f64_u(c)
aW:
	if 2147483646 < uint32(v) {
		goto v
	}
	if base.F64_ne(c, base.F64_convert_i32_u(v)) != 0 {
		goto v
	}
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = H
	I = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = H
	Fn3771(m, base.I32_trunc_sat_f64_u(g2), v, a+736)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = I
aX:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = e2
	goto r
u:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aY
	}
	aE = 0
aZ:
	v = aE
	goto aW
aY:
	aE = -1
	goto aZ
v:
	by = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = by
	bz = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bz
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bz
	Fn1764(m, a+1952, a+784, a+768, a+752)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = e0
	goto aX
e:
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bC
	goto f
aP:
	if w&-129 != 67 {
		goto a0
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = fi
	Fn1679(m, a+1952, a+640, a+624)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fk
	goto g
s:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a1
	}
	aF = 0
a2:
	f = aF
	goto aQ
a1:
	aF = -1
	goto a2
t:
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fc
	Fn2471(m, a+1952, a+608, a+592)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fe
	goto g
aR:
	if h&4398046511104 != 0 {
		aH = a + 1952
		*(*int64)(unsafe.Add(b, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
a0:
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fo
	Fn2471(m, a+1952, a+672, a+656)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fq
	goto g
h:
	aP = C & int32(int64(int32(1)<<(uint(aA)%32))^int64(int32(-1)))
	if 0 < aP {
		C = aP
		goto Z
	}
	goto m
w:
	y = t + E
	z = base.I32_wrap_i64(bG)
	e = float64(0)
a3:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = e
	dd = base.B2i32(z != 72)
	if z != 72 {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	de = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(de)
a5:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if fQ != 1 {
		goto x
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if fR != 1 {
		goto x
	}
	g6 = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	g7 = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.F64_lt(g6, g7) != 0 {
		goto y
	}
	goto h
aV:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bJ
	bK = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bK
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bK
	Fn1764(m, a+1952, a+496, a+480, a+464)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fL
	goto w
aU:
	g5 = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto z
	}
	x = base.I32_trunc_sat_f64_u(c)
a6:
	if 2147483646 < uint32(x) {
		goto A
	}
	if base.F64_ne(c, base.F64_convert_i32_u(x)) != 0 {
		goto A
	}
	J = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = J
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = J
	Fn3771(m, base.I32_trunc_sat_f64_u(g5), x, a+512)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = K
a7:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fF
	goto w
z:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a8
	}
	aI = 0
a9:
	x = aI
	goto a6
a8:
	aI = -1
	goto a9
A:
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bH
	bI = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bI
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bI
	Fn1764(m, a+1952, a+560, a+544, a+528)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fD
	goto a7
ba:
	Fn3694(m, 42, 85048)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fN
	Fn2465(m, a+1952, a+448)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fP
	goto a5
y:
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = e
	if z != 72 {
		goto bb
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto B
	}
	g = base.I32_trunc_sat_f64_u(e)
bc:
	if 2147483646 < uint32(g) {
		goto C
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(b, uint32(y)))
	if uint32(di) <= uint32(g) {
		goto i
	}
	dj = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(dj) <= uint32(g) {
		goto i
	}
	dk = *(*int32)(unsafe.Add(b, uint32(y)+4))
	i = *(*int64)(unsafe.Add(b, uint32(t+dk+g<<3)))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto bd
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = i
j:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bM
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ge
	if base.I32_wrap_i64(bM) != 0 {
		goto be
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(E)
	bN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bN
	gf = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gf
	Fn2157(m, a+1968, a+304, g)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
be:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = gh
k:
	bO = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2008)))
	if bO != 7 {
		goto bf
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 2
	g8 = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	aL = base.I32_trunc_sat_f64_u(g8)
	if aL != 0 {
		goto bg
	}
	cj = float64(0)
bh:
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = cj
	if aL != 0 {
		goto D
	}
bi:
	e = base.F64_add(e, float64(1))
	goto a3
x:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fV
	dg = Fn3800(m, a+432, a+416)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != -1 {
		goto h
	}
	goto y
i:
	bL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bL
	goto j
bb:
	if z&-129 != 67 {
		goto bj
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f5
	Fn1679(m, a+1952, a+368, a+352)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = f7
	goto k
B:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bk
	}
	aJ = 0
bl:
	g = aJ
	goto bc
bk:
	aJ = -1
	goto bl
C:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fZ
	Fn2471(m, a+1952, a+336, a+320)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = f1
	goto k
bd:
	if i&4398046511104 != 0 {
		aK = a + 1952
		*(*int64)(unsafe.Add(b, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
bj:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gb
	Fn2471(m, a+1952, a+400, a+384)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = gd
	goto k
D:
	bP = 4684291444133855232
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bQ
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bQ
	Fn1777(m, a+1952, a+288, a+272, 203438902)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bR
	gk = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gk
	if bR == 1 {
		aM = a + 1968
		goto bm
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gm
	Fn1523(m, a+1856, a+256)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aM = a + 1856
bm:
	q = *(*float64)(unsafe.Add(b, uint32(aM)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bo:
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_s(aO & -536870913)
	bS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bS
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bS
	gq = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gq
	Fn1559(m, a+1952, a+240, 147016, a+224, 1476584, 1)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = gs
	goto bi
bf:
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 4607182418800017408
	if bO == 0 {
		goto ba
	}
	goto D
bg:
	cj = float64(1)
	goto bh
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aN = 0
		goto bp
	}
	ck = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ck)), q)
	if base.F64_lt(X, float64(0)) != 0 {
		goto bq
	}
	cl = X
br:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
bp:
	aO = aN
	goto bo
bq:
	cl = base.F64_add(X, ck)
	goto br
n:
	gD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gE
	Fn3806(m, a+1952, a+144, 86328, 1476656)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = gF
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 2
	hc = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(base.B2i32(bV != 1) | base.F64_ne(hc, float64(0)))
	goto b
aF:
	if L == 0 {
		goto b
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gC
	du = Fn3680(m, a+160)
	b = m.M
	if du == 0 {
		goto b
	}
	goto n
o:
	bW = 4684335149721059328
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bW
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bX
	gJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bX
	Fn1777(m, a+1952, a+112, a+96, -1053101416)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bY
	gL = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	hd = *(*float64)(unsafe.Add(b, uint32(l7)))
	he = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if bY == 1 {
		aS = a + 1968
		goto bs
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gP
	Fn1523(m, a+1856, a+80)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aS = a + 1856
bs:
	r = *(*float64)(unsafe.Add(b, uint32(aS)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bt
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bu:
	if gM == 1 {
		j = hd
		goto bv
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gR
	Fn1523(m, a+1488, a+64)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hf = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	j = hf
bv:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto bw
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bx:
	if gN == 1 {
		k = he
		goto by
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gT
	Fn1523(m, a+1472, a+48)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hg = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	k = hg
by:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto bz
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
bA:
	gU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gV
	Fn1523(m, a+1456, a+32)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bB
	}
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bC:
	bZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bZ
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_s((a0|(aY^-1))&aW | aU)
	gW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a))) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bZ
	Fn1559(m, a+1952, a+16, 148288, a, 1476728, 1)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto c
aG:
	if N == 0 {
		goto c
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gI
	dw = Fn3680(m, a+128)
	b = m.M
	if dw == 0 {
		goto c
	}
	goto o
bt:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aT = 0
		goto bD
	}
	cq = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cq)), r)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto bE
	}
	cr = Y
bF:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cr))
bD:
	aU = aT
	goto bu
bE:
	cr = base.F64_add(Y, cq)
	goto bF
bw:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aV = 0
		goto bG
	}
	cs = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cs)), j)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto bH
	}
	ct = Z
bI:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ct))
bG:
	aW = aV
	goto bx
bH:
	ct = base.F64_add(Z, cs)
	goto bI
bz:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aX = 0
		goto bJ
	}
	cu = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cu)), k)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto bK
	}
	cv = aa
bL:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cv))
bJ:
	aY = aX
	goto bA
bK:
	cv = base.F64_add(aa, cu)
	goto bL
bB:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aZ = 0
		goto bM
	}
	cw = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cw)), s)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bN
	}
	cx = ab
bO:
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
bM:
	a0 = aZ
	goto bC
bN:
	cx = base.F64_add(ab, cw)
	goto bO
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bJ, b, bK, bL, bM, bN, bO, x, bP, bQ, y, bR, bS, bT, z, A int32
	var bU, bV, B, bW, bX, C, bY, bZ, b0, e, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, D, cp, cq, E, cr, cs, ct, f, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, g, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, h, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, i, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, ab, dD, j, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, k, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, F, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, ac, en, G, ad, eo, ep, l, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var ae, eJ, af, eK, eL, ag, eM, eN, eO, ah, ai, d, aj, eP, eQ, eR int32
	var ak, eS, al, eT, eU, eV, eW int32
	var c, am, p, s, eX, eY, eZ, e0, an, e1, e2, ao, e3, e4, ap, aq int64
	var e5, e6, ar, e7, e8, as, e9, fa, at, fb, fc, au, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, q, av, fq, fr, fs, ft, fu int64
	var fv, aw, fw, fx, ax, fy, fz, ay, az, fA, fB, aA, fC, aB, aC, fD int64
	var fE, fF, fG, fH, fI, aD, aE, fJ, fK, H, fL, aF, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, I, J, fZ, f0, f1, aG, aH int64
	var f2, f3, K, f4, f5, f6, f7, f8, aI, aJ, L, f9, ga, gb, gc, gd int64
	var aK, aL, aM, aN, ge, gf, gg, gh, gi, gj, aO, aP, gk, gl, aQ, gm int64
	var aR, gn, gp, aS, gq, gr, aT, gs, gt, aU, aV, aW, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, N, gF, n, aX, gG, gH, gI, gJ, aY int64
	var gK, aZ, a0, a1, a2, gL, gM, gN, gO, gP, a3, gQ, gR, gS, gT, gU int64
	var a4, gV, gW, gX, t, a5, r, gY, gZ, g0, g1, O, P, a6, a7, Q int64
	var a8, a9, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, R int64
	var hf, hg, hh, ba, bb, hi, hj, bc, bd, hk, hl, S, hm, hn, ho, hp int64
	var hq, be, u, bf, hr, T, U, bg, bh, hs, ht, hu, hv, hw, hx, hy int64
	var hz, hA, hB, hC, hD, hE, hF, hG, bi, hH, hI, hJ, hK, hL, hM, hN int64
	var hO, hP, hQ, hR, bj, hS, V, W, X, Y, hT, hU, hV, hW, hX, hY int64
	var bk int64
	var hZ, bl, bm, bn, bo, h0, h1, h2, h3, h4, h5, h6, bp, bq, br, bs float64
	var bt, bu, bv, bw, h7, h8, h9, ia, bx, ib, o, by, ic, bz, bA, Z float64
	var aa, v, bB, bC, id, ie, bD, bE, w, ig, bF, ih, bG, ii, bH, ij float64
	var bI, ik, il float64
	_ = bM
	bJ = m.G0
	b = bJ - 6144
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bK-(b+2048)) < 131073 {
		goto r
	}
	Fn1427(m, b+2048)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
r:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	hZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = am & 4294967167
	bM = base.B2i32(p == 67)
	if p == 67 {
		goto L
	}
	s = 2
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = s
	if p == 67 {
		goto N
	}
	bl = float64(0)
O:
	if p == 67 {
		goto P
	}
	bm = bl
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bm
	if 1 < uint64(s+-1) {
		goto R
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) != 1 {
		goto d
	}
s:
	h2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	z = base.I32_trunc_sat_f64_u(h2)
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	av = q & 4294967295
	if av != 0 {
		goto S
	}
	if z == 0 {
		goto t
	}
S:
	A = base.I32_wrap_i64(q)
	if A != 33 {
		goto T
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fr
	Fn1896(m, b+1760, b+1312)
	a = m.M
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ft
	bU = Fn3786(m, b+1296, 26712, 6)
	a = m.M
	if bU == 0 {
		goto e
	}
t:
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = J
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fZ
	if 1 < uint64(J+-1) {
		goto U
	}
	bq = *(*float64)(unsafe.Add(a, uint32(l5)))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto u
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = K
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f4
	if 1 < uint64(K+-1) {
		goto V
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto v
	}
g:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = L
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f9
	if 1 < uint64(L+-1) {
		goto W
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto w
	}
b:
	ib = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	o = ib
	n = gF
X:
	aX = n & -129
	if aX != 67 {
		goto Y
	}
	g = base.I32_trunc_sat_f64_u(o)
	cK = *(*int32)(unsafe.Add(a, _consts[81]))
	if cK != g {
		goto Z
	}
	cL = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = cL
Z:
	cM = *(*int32)(unsafe.Add(a, _consts[83]))
	if cM != g {
		goto aa
	}
	cN = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = cN
aa:
	cO = *(*int32)(unsafe.Add(a, _consts[85]))
	if cO != g {
		goto ab
	}
	cP = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = cP
ab:
	cQ = *(*int32)(unsafe.Add(a, _consts[87]))
	if cQ != g {
		goto ac
	}
	cR = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = cR
ac:
	cS = *(*int32)(unsafe.Add(a, _consts[89]))
	if cS != g {
		goto ad
	}
	cT = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = cT
ad:
	cU = *(*int32)(unsafe.Add(a, _consts[91]))
	if cU != g {
		goto ae
	}
	cV = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = cV
ae:
	cW = *(*int32)(unsafe.Add(a, _consts[93]))
	if cW != g {
		goto af
	}
	cX = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = cX
af:
	cY = *(*int32)(unsafe.Add(a, _consts[95]))
	if cY != g {
		goto ag
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = cZ
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = o
ah:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gH
	c0 = Fn3680(m, b+736)
	a = m.M
	if c0 == 0 {
		goto h
	}
ai:
	gI = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gI
	gJ = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gJ
	Fn3806(m, b+4096, b+720, 84560, 1133792)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ic = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = ic
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aY
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gK
	Fn3806(m, b+4096, b+704, 84576, 1133864)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aZ
	if aX != 67 {
		goto x
	}
	h = base.I32_trunc_sat_f64_u(o)
	c3 = *(*int32)(unsafe.Add(a, _consts[81]))
	if c3 != h {
		goto aj
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = c4
aj:
	c5 = *(*int32)(unsafe.Add(a, _consts[83]))
	if c5 != h {
		goto ak
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = c6
ak:
	c7 = *(*int32)(unsafe.Add(a, _consts[85]))
	if c7 != h {
		goto al
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = c8
al:
	c9 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c9 != h {
		goto am
	}
	da = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = da
am:
	db = *(*int32)(unsafe.Add(a, _consts[89]))
	if db != h {
		goto an
	}
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = dc
an:
	dd = *(*int32)(unsafe.Add(a, _consts[91]))
	if dd != h {
		goto ao
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = de
ao:
	df = *(*int32)(unsafe.Add(a, _consts[93]))
	if df != h {
		goto ap
	}
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = dg
ap:
	dh = *(*int32)(unsafe.Add(a, _consts[95]))
	if dh != h {
		goto x
	}
	di = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = di
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = n
	a1 = 4681591318453944320
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a2
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gP
	Fn2469(m, b+4096, b+688, b+672, b+656, b+640)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
y:
	if p != 67 {
		goto c
	}
	F = base.I32_wrap_i64(q)
	if F != 33 {
		goto aq
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ha
	Fn1896(m, b+1568, b+432)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hc
	ee = Fn3786(m, b+416, 26712, 6)
	a = m.M
	bC = base.F64_convert_i32_s(ee)
ar:
	if base.F64_eq(bC, float64(0)) != 0 {
		goto as
	}
	if av != 7 {
		goto at
	}
	if z == 0 {
		goto z
	}
at:
	hd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = he
	Fn3806(m, b+4096, b+400, 99024, 1134224)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = R
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hf
	if R == 0 {
		goto A
	}
	if R != 7 {
		goto au
	}
	id = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(id) == 0 {
		goto A
	}
au:
	hg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hh
	Fn3806(m, b+4096, b+384, 99024, 1134296)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ba
	eh = Fn3786(m, b+368, 99048, 6)
	a = m.M
	if eh == 0 {
		goto c
	}
A:
	hi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hj
	Fn3806(m, b+4096, b+352, 99024, 1134368)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bc
	hk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hl
	Fn3806(m, b+4096, b+336, 97600, 1134440)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = S
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hm
	ie = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if 33030144 <= uint32(b+4096) {
		goto B
	}
	ek = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ek-(b+4096)) < 131073 {
		goto B
	}
	Fn1427(m, b+4096)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
B:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ho
	bD = float64(0)
	em = Fn3786(m, b+320, 99424, 4)
	a = m.M
	if em == 0 {
		goto av
	}
	w = bD
	u = 195
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(l1)
	en = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = G + l1
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+96)))
	ig = *(*float64)(unsafe.Add(a, uint32(ad)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hr
	Fn3806(m, b+4096, b+288, 96520, 1134512)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	Fn3806(m, b+4096, b+272, 96424, 1134584)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bg
	if u&-129 != 67 {
		goto D
	}
	l = base.I32_trunc_sat_f64_u(w)
	eq = *(*int32)(unsafe.Add(a, _consts[81]))
	if eq != l {
		goto aw
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = er
aw:
	es = *(*int32)(unsafe.Add(a, _consts[83]))
	if es != l {
		goto ax
	}
	et = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = et
ax:
	eu = *(*int32)(unsafe.Add(a, _consts[85]))
	if eu != l {
		goto ay
	}
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = ev
ay:
	ew = *(*int32)(unsafe.Add(a, _consts[87]))
	if ew != l {
		goto az
	}
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = ex
az:
	ey = *(*int32)(unsafe.Add(a, _consts[89]))
	if ey != l {
		goto aA
	}
	ez = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = ez
aA:
	eA = *(*int32)(unsafe.Add(a, _consts[91]))
	if eA != l {
		goto aB
	}
	eB = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = eB
aB:
	eC = *(*int32)(unsafe.Add(a, _consts[93]))
	if eC != l {
		goto aC
	}
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = eD
aC:
	eE = *(*int32)(unsafe.Add(a, _consts[95]))
	if eE != l {
		goto D
	}
	eF = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = eF
D:
	hs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ht
	Fn3806(m, b+4096, b+256, 99432, 1134656)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bF = float64(0)
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if hu&4294967167 != 67 {
		ae = en
		bG = bF
		goto aD
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hw
	Fn3806(m, b+4096, b+240, 99432, 1134728)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))))
	ih = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	ae = eI
	bG = ih
aD:
	hx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hy
	Fn3806(m, b+4096, b+224, 99528, 1134800)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	af = 0
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if hz&4294967167 != 67 {
		bH = bF
		ag = af
		goto aE
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hB
	Fn3806(m, b+4096, b+208, 99528, 1134872)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))))
	ii = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	bH = ii
	ag = eL
aE:
	hC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hD
	Fn3806(m, b+4096, b+192, 99448, 1134944)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if hE&4294967167 != 67 {
		ah = af
		bI = float64(0)
		goto aF
	}
	hF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hG
	Fn3806(m, b+4096, b+176, 99448, 1135016)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))))
	ij = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	ah = eO
	bI = ij
aF:
	ai = 4
	Fn1511(m, b+1840, ai)
	a = m.M
	ik = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	d = G + base.I32_trunc_sat_f64_u(ik)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bG
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bH
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bI
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97])))
	if aj != 0 {
		goto aG
	}
	eP = Fn3774(m, 100248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(eP)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hJ
	Fn2020(m, b+4096, b+160, 1058840, b+144)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
aH:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hP = *(*int64)(unsafe.Add(a, uint32(l4)))
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hO
	Fn2469(m, b+4096, b+128, b+112, b+96, b+80)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
c:
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eW == 0 {
		goto aI
	}
	hX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hY
aJ:
	m.G0 = b + 6144
	return
a:
	return
L:
	s = am
	goto M
N:
	bl = float64(1)
	goto O
P:
	bm = hZ
	goto Q
d:
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e0
	Fn804(m, b+2000, b+1520)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if x < 6 {
		goto i
	}
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h0) == 0) != 0 {
		goto i
	}
	if x|128 == 195 {
		goto i
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = an
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e2
	ao = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = an
	Fn1765(m, b+1984, b+1504, b+1488)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
aK:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ap
	aq = 4681581972605108224
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ap
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e6
	Fn1710(m, b+1968, b+1472, b+1456)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if y < 6 {
		goto j
	}
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h1) == 0) != 0 {
		goto j
	}
	if y|128 == 195 {
		goto j
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ar
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e8
	as = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ar
	Fn1765(m, b+1952, b+1440, b+1424)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
aL:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = at
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fc
	au = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = at
	Fn1710(m, b+1936, b+1408, b+1392)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if fd&4294967167 != 67 {
		goto aM
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fh
	Fn3780(m, b+1920, b+1344, b+1328)
	a = m.M
aN:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fp
	goto s
R:
	if s == 0 {
		goto d
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eY
	bN = Fn3680(m, b+1536)
	a = m.M
	if bN != 0 {
		goto s
	}
	goto d
i:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e4
	goto aK
j:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fa
	goto aL
aM:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fl
	Fn1593(m, b+4096, b+1376, b+1360)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fn
	goto aN
e:
	fu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fv
	Fn804(m, b+2016, b+1280)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if B < 6 {
		goto k
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.B2i32(B == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h3) == 0) != 0 {
		goto k
	}
	if B|128 == 195 {
		goto k
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aw
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fx
	ax = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aw
	Fn1765(m, b+2000, b+1264, b+1248)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
aO:
	ay = 4681585271139991552
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = az
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fB
	Fn1710(m, b+4096, b+1232, b+1216)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aA
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fC
	C = base.I32_wrap_i64(aA)
	if C < 6 {
		goto l
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h4) == 0) != 0 {
		goto l
	}
	if C|128 == 195 {
		goto l
	}
	aB = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aC
	Fn1765(m, b+4096, b+1200, b+1184)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fG
aP:
	aD = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aE
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aE
	Fn1710(m, b+4096, b+1168, b+1152)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = H
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fL
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if aF&4294967167 != 67 {
		goto aQ
	}
	if H&4294967167 != 67 {
		goto m
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fP
	Fn3780(m, b+4096, b+1104, b+1088)
	a = m.M
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fR
E:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fY
	I = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = I
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if I&-129 != 67 {
		o = bp
		n = I
		goto X
	}
	e = base.I32_trunc_sat_f64_u(bp)
	b1 = *(*int32)(unsafe.Add(a, _consts[81]))
	if b1 != e {
		goto aR
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = b2
aR:
	b3 = *(*int32)(unsafe.Add(a, _consts[83]))
	if b3 != e {
		goto aS
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = b4
aS:
	b5 = *(*int32)(unsafe.Add(a, _consts[85]))
	if b5 != e {
		goto aT
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = b6
aT:
	b7 = *(*int32)(unsafe.Add(a, _consts[87]))
	if b7 != e {
		goto aU
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = b8
aU:
	b9 = *(*int32)(unsafe.Add(a, _consts[89]))
	if b9 != e {
		goto aV
	}
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = ca
aV:
	cb = *(*int32)(unsafe.Add(a, _consts[91]))
	if cb != e {
		goto aW
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = cc
aW:
	cd = *(*int32)(unsafe.Add(a, _consts[93]))
	if cd != e {
		goto aX
	}
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = ce
aX:
	cf = *(*int32)(unsafe.Add(a, _consts[95]))
	if cf != e {
		goto aY
	}
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = cg
aY:
	goto b
T:
	if uint32(A&-5) < 3 {
		goto e
	}
	if A&-129 != 67 {
		goto t
	}
	goto e
k:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fz
	goto aO
l:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fI
	goto aP
m:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fV
	Fn1593(m, b+4096, b+1136, b+1120)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fX
	goto E
aQ:
	if aF != 1 {
		goto m
	}
	if H != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_add(h5, h6)
	goto E
u:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aG
	aH = 4681541290674880512
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aH
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	Fn1878(m, b+2016, b+1056, b+1040)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto f
U:
	if J == 0 {
		goto f
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f1
	ch = Fn3680(m, b+1072)
	a = m.M
	if ch == 0 {
		goto f
	}
	goto u
v:
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f8
	Fn3806(m, b+4096, b+1008, 99024, 1133648)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aI
	cl = Fn3786(m, b+992, 99048, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 2
	if cl != 0 {
		goto aZ
	}
	bu = float64(1)
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bu
	goto g
V:
	if K == 0 {
		goto g
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f6
	cj = Fn3680(m, b+1024)
	a = m.M
	if cj == 0 {
		goto g
	}
	goto v
aZ:
	bu = float64(0)
	goto a0
w:
	gc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gd
	Fn3806(m, b+4096, b+960, 99024, 1133720)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aK
	Fn805(m, b+1952, b+944)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if D < 6 {
		goto n
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h7) == 0) != 0 {
		goto n
	}
	if D|128 == 195 {
		goto n
	}
	aM = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aN
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aN
	Fn1765(m, b+4096, b+928, b+912)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gh
a1:
	aO = 4681588569674874880
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aP
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gl
	Fn1710(m, b+4096, b+896, b+880)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aQ
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gm
	E = base.I32_wrap_i64(aQ)
	if E < 6 {
		goto o
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h8) == 0) != 0 {
		goto o
	}
	if E|128 == 195 {
		goto o
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aR
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gp
	aS = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aR
	Fn1765(m, b+1904, b+864, b+848)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
a2:
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aT
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gt
	aU = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aT
	Fn1710(m, b+1888, b+832, b+816)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if aW&4294967167 != 67 {
		goto a3
	}
	if aV&4294967167 != 67 {
		goto p
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gx
	Fn3780(m, b+1872, b+768, b+752)
	a = m.M
F:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gE
	N = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = N
	bx = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if N&-129 != 67 {
		goto G
	}
	f = base.I32_trunc_sat_f64_u(bx)
	cu = *(*int32)(unsafe.Add(a, _consts[81]))
	if cu != f {
		goto a4
	}
	cv = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = cv
a4:
	cw = *(*int32)(unsafe.Add(a, _consts[83]))
	if cw != f {
		goto a5
	}
	cx = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = cx
a5:
	cy = *(*int32)(unsafe.Add(a, _consts[85]))
	if cy != f {
		goto a6
	}
	cz = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = cz
a6:
	cA = *(*int32)(unsafe.Add(a, _consts[87]))
	if cA != f {
		goto a7
	}
	cB = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = cB
a7:
	cC = *(*int32)(unsafe.Add(a, _consts[89]))
	if cC != f {
		goto a8
	}
	cD = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = cD
a8:
	cE = *(*int32)(unsafe.Add(a, _consts[91]))
	if cE != f {
		goto a9
	}
	cF = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = cF
a9:
	cG = *(*int32)(unsafe.Add(a, _consts[93]))
	if cG != f {
		goto ba
	}
	cH = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = cH
ba:
	cI = *(*int32)(unsafe.Add(a, _consts[95]))
	if cI != f {
		goto G
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = cJ
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = bx
	goto b
W:
	if L == 0 {
		goto b
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gb
	cm = Fn3680(m, b+976)
	a = m.M
	if cm == 0 {
		goto b
	}
	goto w
n:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gj
	goto a1
o:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gr
	goto a2
p:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gB
	Fn1593(m, b+4096, b+800, b+784)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gD
	goto F
a3:
	if aW != 1 {
		goto p
	}
	if aV != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	ia = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_add(h9, ia)
	goto F
h:
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(a3+-1) {
		goto bb
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l5)))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto H
	}
q:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4681542939942322176
	aa = float64(99048)
	a5 = a4
bc:
	i = base.I32_trunc_sat_f64_u(aa)
	dn = *(*int32)(unsafe.Add(a, _consts[81]))
	if dn != i {
		goto bd
	}
	do = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = do
bd:
	dp = *(*int32)(unsafe.Add(a, _consts[83]))
	if dp != i {
		goto be
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = dq
be:
	dr = *(*int32)(unsafe.Add(a, _consts[85]))
	if dr != i {
		goto bf
	}
	ds = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = ds
bf:
	dt = *(*int32)(unsafe.Add(a, _consts[87]))
	if dt != i {
		goto bg
	}
	du = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = du
bg:
	dv = *(*int32)(unsafe.Add(a, _consts[89]))
	if dv != i {
		goto bh
	}
	dw = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = dw
bh:
	dx = *(*int32)(unsafe.Add(a, _consts[91]))
	if dx != i {
		goto bi
	}
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = dy
bi:
	dz = *(*int32)(unsafe.Add(a, _consts[93]))
	if dz != i {
		goto bj
	}
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = dA
bj:
	dB = *(*int32)(unsafe.Add(a, _consts[95]))
	if dB != i {
		goto bk
	}
	dC = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = dC
bk:
	v = aa
	r = a5
	ab = 1
bl:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gY
	dD = Fn3786(m, b+576, 99048, 6)
	a = m.M
	if dD != 0 {
		goto y
	}
	if ab == 0 {
		goto I
	}
	j = base.I32_trunc_sat_f64_u(v)
	dE = *(*int32)(unsafe.Add(a, _consts[81]))
	if dE != j {
		goto bm
	}
	dF = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = dF
bm:
	dG = *(*int32)(unsafe.Add(a, _consts[83]))
	if dG != j {
		goto bn
	}
	dH = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = dH
bn:
	dI = *(*int32)(unsafe.Add(a, _consts[85]))
	if dI != j {
		goto bo
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = dJ
bo:
	dK = *(*int32)(unsafe.Add(a, _consts[87]))
	if dK != j {
		goto bp
	}
	dL = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = dL
bp:
	dM = *(*int32)(unsafe.Add(a, _consts[89]))
	if dM != j {
		goto bq
	}
	dN = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = dN
bq:
	dO = *(*int32)(unsafe.Add(a, _consts[91]))
	if dO != j {
		goto br
	}
	dP = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = dP
br:
	dQ = *(*int32)(unsafe.Add(a, _consts[93]))
	if dQ != j {
		goto bs
	}
	dR = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = dR
bs:
	dS = *(*int32)(unsafe.Add(a, _consts[95]))
	if dS != j {
		goto I
	}
	dT = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = dT
I:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gZ
	Fn805(m, b+2032, b+560)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g0
	g1 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g1
	Fn3806(m, b+4096, b+544, 84560, 1134080)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	Fn3806(m, b+4096, b+528, 84576, 1134152)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a6
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if Q&-129 != 67 {
		goto J
	}
	k = base.I32_trunc_sat_f64_u(bB)
	dX = *(*int32)(unsafe.Add(a, _consts[81]))
	if dX != k {
		goto bt
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = dY
bt:
	dZ = *(*int32)(unsafe.Add(a, _consts[83]))
	if dZ != k {
		goto bu
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = d0
bu:
	d1 = *(*int32)(unsafe.Add(a, _consts[85]))
	if d1 != k {
		goto bv
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = d2
bv:
	d3 = *(*int32)(unsafe.Add(a, _consts[87]))
	if d3 != k {
		goto bw
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = d4
bw:
	d5 = *(*int32)(unsafe.Add(a, _consts[89]))
	if d5 != k {
		goto bx
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = d6
bx:
	d7 = *(*int32)(unsafe.Add(a, _consts[91]))
	if d7 != k {
		goto by
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = d8
by:
	d9 = *(*int32)(unsafe.Add(a, _consts[93]))
	if d9 != k {
		goto bz
	}
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = ea
bz:
	eb = *(*int32)(unsafe.Add(a, _consts[95]))
	if eb != k {
		goto J
	}
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = ec
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Q
	a8 = 4681601763814408192
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g8
	Fn3633(m, b+4096, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto y
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = n
	if 1 < uint64(n+-1) {
		goto bA
	}
	by = float64(0)
	if base.F64_gt(o, by)|base.F64_lt(o, by) == 1 {
		goto ai
	}
	goto h
bA:
	if n == 0 {
		goto h
	}
	goto ah
bB:
	gV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gW
	Fn3806(m, b+4096, b+592, 99024, 1134008)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gX
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = t
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = Z
	if t&-129 != 67 {
		v = Z
		r = t
		ab = 0
		goto bl
	}
	aa = Z
	a5 = t
	goto bc
H:
	gS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gT
	Fn3806(m, b+4096, b+608, 99024, 1133936)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if gU&4294967167 == 67 {
		goto bB
	}
	goto q
bb:
	if a3 == 0 {
		goto q
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gR
	dk = Fn3680(m, b+624)
	a = m.M
	if dk == 0 {
		goto q
	}
	goto H
aq:
	bC = base.F64_convert_i32_u(base.B2i32(2 < uint32(F&-5)) & base.B2i32(F&-129 != 67))
	goto ar
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(l1)
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	al = eS + l1
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(al)+96)))
	il = *(*float64)(unsafe.Add(a, uint32(al)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hS
	Fn3806(m, b+4096, b+64, 96520, 1135088)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn3806(m, b+4096, b+48, 96424, 1135160)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = X
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	hV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hW
	Fn2464(m, b+4096, b+32, b+16, b)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 2
	ak = base.B2i32(q == 7) & base.B2i32(z == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(ak)
	if ak != 1 {
		goto c
	}
	goto K
as:
	if q != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4607182418800017408
	goto K
av:
	if S&4294967167 != 67 {
		w = bD
		u = 0
		goto C
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hq
	ac = Fn3786(m, b+304, 97920, 15)
	a = m.M
	if ac != 0 {
		goto bC
	}
	bE = float64(0)
bD:
	if ac != 0 {
		goto bE
	}
	be = 195
bF:
	w = bE
	u = be
	goto C
bC:
	bE = ie
	goto bD
bE:
	be = S
	goto bF
aG:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aj)
	goto aH
aI:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto aJ
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cI, b, cJ, cK, e, d, cL, cM, cN, cO, ad, cP, cQ, cR, cS, cT int32
	var cU, cV, ae, af, ag, O, t, cW, cX, cY, n, u, ah, cZ, c0, c1 int32
	var c2, ai, c3, aj, ak, al, c4, am, an, ao, c5, ap, c6, c7, c8, c9 int32
	var aq, ar, as, P, v, da, db, dc, o, w, at, dd, de, df, dg, au int32
	var dh, di, dj, dk, dl, dm, dn, av, aw, ax, Q, x, do, dp, dq, p int32
	var y, ay, dr, ds, dt, du, az, dv, aA, aB, aC, dw, aD, aE, aF, dx int32
	var aG, dy, dz, dA, dB, aH, aI, aJ, R, z, dC, dD, dE, q, A, aK int32
	var dF, dG, dH, dI, aL, dJ, dK, dL, dM, dN, dO, dP, aM, aN, aO, S int32
	var B, dQ, dR, dS, r, C, aP, dT, dU, dV, dW, aQ, dX, aR, aS, aT int32
	var dY, aU, aV, aW, dZ, aX, d0, d1, d2, d3, aY, aZ, a0, T, D, d4 int32
	var d5, d6, s, E, a1, a2, d7, d8, d9, ea int32
	var c, eb, ec, ed, ee, ef, eg, eh, a3, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, a4, a5, a6, a7, a8, eu, ev, ew, ex, ey, ez int64
	var a9, eA, eB, eC, eD, ba, bb, bc, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, bd, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, be, bf, bg int64
	var bh, bi, bj, bk, eY, eZ, e0, e1, e2, e3, bl, e4, e5, e6, e7, e8 int64
	var e9, bm, bn, bo, fa, fb, fc, fd, fe, ff, bp, fg, fh, bq, fi, fj int64
	var fk, fl, fm, fn, fo, br, bs, bt, bu, bv, bw, bx, fp, fq, fr, fs int64
	var ft, fu, by, fv, fw, fx, fy, bz, bA, bB, fz, fA, fB, fC, fD, fE int64
	var fF, fG, fH, bC, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bD int64
	var bE, bF, bG, bH, bI, bJ, fT, fU, fV, fW, fX, fY, bK, fZ, f0, f1 int64
	var f2, f3, f4, bL, bM, bN, f5, f6, f7, f8, f9, ga, bO, gb, gc, bP int64
	var gd, ge, gf, gg, gh, gi, gj, bQ, bR, bS, bT, bU, bV, gk, gl, gm int64
	var gn, gp, gq, gr, bW, gs, gt, gu, gv, bX, bY, bZ, b0, gw, gx, gy int64
	var gz, gA, gB, gC, gD, b1, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, b2, b3, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, b4, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, b5 int64
	var hg, b6, b7, b8, U, hh, F, f, b9, ca, hi, hj, cb, j, cc, V float64
	var cd, hk, g, ce, W, cf, cg, X, G, ch, ci, hl, hm, hn, cj, ck float64
	var H, ho, I, cl, cm, hp, hq, cn, k, co, Y, cp, hr, h, cq, Z float64
	var cr, cs, aa, J, ct, cu, hs, ht, hu, cv, cw, K, hv, L, cx, cy float64
	var hw, hx, cz, l, cA, ab, cB, hy, i, cC, ac, cD, cE, cF, N, cG float64
	var cH float64
	cI = m.G0
	b = cI - 4368
	m.G0 = b
	if 33030144 <= uint32(b+2320) {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(cJ-(b+2320)) < 131073 {
		goto d
	}
	Fn1427(m, b+2320)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
d:
	c = 0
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	hg = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eb
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = hg
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ed
	Fn3806(m, b+2288, b+1632, 86568, 1150928)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eh
	Fn2483(m, b+2272, b+1616, b+1600)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(a3+-1) {
		goto e
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) != 1 {
		goto c
	}
b:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ea == 0 {
		goto f
	}
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hf
g:
	m.G0 = b + 4368
	return
a:
	return
c:
	ek = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = el
	Fn3806(m, b+2256, b+1568, 141880, 1151000)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if ad != 33 {
		goto h
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = en
	Fn1896(m, b+1856, b+1552)
	a = m.M
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ep
	cP = Fn3786(m, b+1536, 26696, 8)
	a = m.M
	U = base.F64_convert_i32_s(cP)
i:
	if base.F64_eq(U, float64(0)) != 0 {
		F = U
		goto j
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = er
	Fn3806(m, b+2240, b+1520, 141880, 1151072)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = et
	Fn3806(m, b+2224, b+1504, 141904, 1151144)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	hh = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	F = base.F64_convert_i32_u(base.B2i32(cS != 2) | base.B2i32(base.I32_trunc_sat_f64_u(hh) != 1))
j:
	f = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = F
	b9 = float64(0)
	if base.F64_gt(F, b9)|base.F64_lt(F, b9) != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = f
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a4
	ca = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ca
	if a4 != 72 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ca))+12))
	if cT == 0 {
		goto m
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a5
	Fn3806(m, b+2160, b+1424, 88560, 1151216)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a7
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ex
	Fn2464(m, b+1840, b+1408, b+1392, b+1376)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
n:
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eD
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = hi
o:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eK
k:
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eM
	Fn3806(m, b+1840, b+1312, 123240, 1151288)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bd
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = f
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3344)))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(ai) & 255
	if bd == 1 {
		aj = b + 2224
		goto p
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eP
	Fn1523(m, b+1840, b+1296)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aj = b + 1840
p:
	j = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
r:
	if ai&255 == 1 {
		g = cb
		goto s
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eR
	Fn1523(m, b+1808, b+1280)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	hk = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	g = hk
s:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
u:
	ao = an & al
	if ao != 0 {
		goto v
	}
	bf = 1
	G = base.F64_convert_i32_u(ao)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = G
	ch = float64(0)
	if base.F64_gt(G, ch)|base.F64_lt(G, ch) != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = f
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bg
	ci = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = ci
	if bg != 72 {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ci))+12))
	if c7 == 0 {
		goto z
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bh
	Fn3806(m, b+2096, b+1152, 88560, 1151432)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bk
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e1
	Fn2464(m, b+2128, b+1136, b+1120, b+1104)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
A:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	hl = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bp = e9
	cj = hl
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cj
x:
	fg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fh
	Fn3806(m, b+1840, b+1040, 141968, 1151504)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bq
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fi
	au = base.I32_wrap_i64(bq)
	if au != 33 {
		goto C
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fk
	Fn1896(m, b+1760, b+1024)
	a = m.M
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fm
	dh = Fn3786(m, b+1008, 26696, 8)
	a = m.M
	H = base.F64_convert_i32_s(dh)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = H
	if base.F64_eq(H, float64(0)) != 0 {
		I = H
		goto E
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fo
	Fn3806(m, b+1840, b+992, 141968, 1151576)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = br
	Fn3806(m, b+2112, b+976, 141904, 1151648)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	ho = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	I = base.F64_convert_i32_u(base.B2i32(dk != 2) | base.B2i32(base.I32_trunc_sat_f64_u(ho) != 1))
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = I
	cl = float64(0)
	if base.F64_gt(I, cl)|base.F64_lt(I, cl) != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = f
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bt
	cm = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = cm
	if bt != 72 {
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cm))+12))
	if dl == 0 {
		goto H
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bu
	Fn3806(m, b+2048, b+896, 88560, 1151720)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bw
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fs
	Fn2464(m, b+1840, b+880, b+864, b+848)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
I:
	hp = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fy
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = hp
J:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fF
F:
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fH
	Fn3806(m, b+1840, b+784, 123240, 1151792)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bC
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = f
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3344)))
	cn = *(*float64)(unsafe.Add(a, uint32(d)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = base.I64_extend_i32_u(az) & 255
	if bC == 1 {
		aA = b + 2112
		goto K
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fK
	Fn1523(m, b+1840, b+768)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aA = b + 1840
K:
	k = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
M:
	if az&255 == 1 {
		h = cn
		goto N
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fM
	Fn1523(m, b+1808, b+752)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	hr = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	h = hr
N:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
P:
	aF = aE & aC
	if aF != 0 {
		goto Q
	}
	bE = 1
	J = base.F64_convert_i32_u(aF)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = J
	ct = float64(0)
	if base.F64_gt(J, ct)|base.F64_lt(J, ct) != 1 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = f
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bF
	cu = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = cu
	if bF != 72 {
		goto T
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cu))+12))
	if dz == 0 {
		goto U
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bG
	Fn3806(m, b+1984, b+624, 88560, 1151936)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bJ
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fW
	Fn2464(m, b+2016, b+608, b+592, b+576)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
V:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	hs = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bO = f4
	cv = hs
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = cv
S:
	gb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gc
	Fn3806(m, b+1840, b+512, 142040, 1152008)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bP
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gd
	aL = base.I32_wrap_i64(bP)
	if aL != 33 {
		goto X
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gf
	Fn1896(m, b+1696, b+496)
	a = m.M
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gh
	dJ = Fn3786(m, b+480, 26696, 8)
	a = m.M
	K = base.F64_convert_i32_s(dJ)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = K
	if base.F64_eq(K, float64(0)) != 0 {
		L = K
		goto Z
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gj
	Fn3806(m, b+1840, b+464, 142040, 1152080)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	Fn3806(m, b+2000, b+448, 141904, 1152152)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	hv = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	L = base.F64_convert_i32_u(base.B2i32(dM != 2) | base.B2i32(base.I32_trunc_sat_f64_u(hv) != 1))
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = L
	cx = float64(0)
	if base.F64_gt(L, cx)|base.F64_lt(L, cx) != 1 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = f
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bS
	cy = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = cy
	if bS != 72 {
		goto ab
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cy))+12))
	if dN == 0 {
		goto ac
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bT
	Fn3806(m, b+1840, b+368, 88560, 1152224)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = hw
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gp
	Fn2464(m, b+1840, b+352, b+336, b+320)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
ad:
	hx = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gv
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = hx
ae:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gB
aa:
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gD
	Fn3806(m, b+1840, b+256, 123240, 1152296)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b1
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = f
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3344)))
	cz = *(*float64)(unsafe.Add(a, uint32(d)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(aQ) & 255
	if b1 == 1 {
		aR = b + 2000
		goto af
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gG
	Fn1523(m, b+1840, b+240)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aR = b + 1840
af:
	l = *(*float64)(unsafe.Add(a, uint32(aR)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ag
	}
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ah:
	if aQ&255 == 1 {
		i = cz
		goto ai
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gI
	Fn1523(m, b+1808, b+224)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hy = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	i = hy
ai:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
ak:
	aW = aV & aT
	if aW != 0 {
		goto al
	}
	N = base.F64_convert_i32_u(aW)
	b2 = 1
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = N
	cG = float64(0)
	if base.F64_gt(N, cG)|base.F64_lt(N, cG) != 1 {
		goto b
	}
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[110]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b3
	cH = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = cH
	if b3 != 72 {
		goto an
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cH))+12))
	if d1 == 0 {
		goto ao
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gQ
	Fn3806(m, b+1888, b+96, 88560, 1152440)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gW
	Fn2464(m, b+1904, b+80, b+64, b+48)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
ap:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = g3
	goto b
e:
	if a3 == 0 {
		goto c
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ej
	cN = Fn3680(m, b+1584)
	a = m.M
	if cN != 0 {
		goto b
	}
	goto c
h:
	if ad == 6 {
		goto aq
	}
	b8 = float64(0)
ar:
	U = b8
	goto i
aq:
	b8 = float64(1)
	goto ar
l:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ba
	Fn3806(m, b+1840, b+1488, 88560, 1672064)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = hj
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bc
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eI
	Fn2464(m, b+2192, b+1472, b+1456, b+1440)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto o
m:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	af = 72
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[2]))))
	O = ae * 12
	t = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3])))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	if uint32(cW) <= uint32(t) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3]))) = t + ag
	cX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(t)>>4)))) = uint8(af)
	n = t
at:
	u = e + n
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n + 16
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ez
	Fn3768(m, n, ah, b+1360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(n)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a9
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eC
	Fn1774(m, b+1840, b+1344, b+1328)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto n
as:
	cY = Fn3696(m, ag, af)
	a = m.M
	n = cY
	goto at
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ak = 0
		goto au
	}
	cc = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cc)), j)
	if base.F64_lt(V, float64(0)) != 0 {
		goto av
	}
	cd = V
aw:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cd))
au:
	al = ak
	goto r
av:
	cd = base.F64_add(V, cc)
	goto aw
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		am = 0
		goto ax
	}
	ce = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ce)), g)
	if base.F64_lt(W, float64(0)) != 0 {
		goto ay
	}
	cf = W
az:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cf))
ax:
	an = am
	goto u
ay:
	cf = base.F64_add(W, ce)
	goto az
v:
	eS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eT
	Fn3806(m, b+2176, b+1264, 141936, 1151360)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if ap != 33 {
		goto aA
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eV
	Fn1896(m, b+1792, b+1248)
	a = m.M
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eX
	c6 = Fn3786(m, b+1232, 26696, 8)
	a = m.M
	X = base.F64_convert_i32_s(c6)
aB:
	be = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = X
	bf = be
	G = X
	goto w
aA:
	if ap == 6 {
		goto aC
	}
	cg = float64(0)
aD:
	X = cg
	goto aB
aC:
	cg = float64(1)
	goto aD
y:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bm
	Fn3806(m, b+1840, b+1216, 88560, 1672136)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	hm = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = hm
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bo
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fe
	Fn2464(m, b+1840, b+1200, b+1184, b+1168)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	hn = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	bp = ff
	cj = hn
	goto B
z:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ar = 72
	as = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[2]))))
	P = aq * 12
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	da = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(da) <= uint32(v) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = v + as
	db = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(v)>>4)))) = uint8(ar)
	o = v
aF:
	w = e + o
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e3
	Fn3768(m, o, at, b+1088)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(o)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bl
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e6
	Fn1774(m, b+1840, b+1072, b+1056)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e8
	goto A
aE:
	dc = Fn3696(m, as, ar)
	a = m.M
	o = dc
	goto aF
C:
	if au == 6 {
		goto aG
	}
	ck = float64(0)
aH:
	H = ck
	goto D
aG:
	ck = float64(1)
	goto aH
G:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bz
	Fn3806(m, b+1840, b+960, 88560, 1672208)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hq = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = hq
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bB
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fD
	Fn2464(m, b+2080, b+944, b+928, b+912)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto J
H:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aw = 72
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[2]))))
	Q = av * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if uint32(do) <= uint32(x) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = x + ax
	dp = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(x)>>4)))) = uint8(aw)
	p = x
aJ:
	y = e + p
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p + 16
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fu
	Fn3768(m, p, ay, b+832)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(p)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = by
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fx
	Fn1774(m, b+1840, b+816, b+800)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto I
aI:
	dq = Fn3696(m, ax, aw)
	a = m.M
	p = dq
	goto aJ
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aB = 0
		goto aK
	}
	co = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), co)), k)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aL
	}
	cp = Y
aM:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
aK:
	aC = aB
	goto M
aL:
	cp = base.F64_add(Y, co)
	goto aM
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aD = 0
		goto aN
	}
	cq = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), cq)), h)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto aO
	}
	cr = Z
aP:
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cr))
aN:
	aE = aD
	goto P
aO:
	cr = base.F64_add(Z, cq)
	goto aP
Q:
	fN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fO
	Fn3806(m, b+2064, b+736, 142000, 1151864)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if aG != 33 {
		goto aQ
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fQ
	Fn1896(m, b+1728, b+720)
	a = m.M
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fS
	dy = Fn3786(m, b+704, 26696, 8)
	a = m.M
	aa = base.F64_convert_i32_s(dy)
aR:
	bD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = aa
	bE = bD
	J = aa
	goto R
aQ:
	if aG == 6 {
		goto aS
	}
	cs = float64(0)
aT:
	aa = cs
	goto aR
aS:
	cs = float64(1)
	goto aT
T:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bL
	Fn3806(m, b+1840, b+688, 88560, 1672280)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = ht
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bN
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f9
	Fn2464(m, b+1840, b+672, b+656, b+640)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	hu = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	bO = ga
	cv = hu
	goto W
U:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aI = 72
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[2]))))
	R = aH * 12
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	dC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if uint32(dC) <= uint32(z) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = z + aJ
	dD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dD+int32(uint32(z)>>4)))) = uint8(aI)
	q = z
aV:
	A = e + q
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q + 16
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	fX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fY
	Fn3768(m, q, aK, b+560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(q)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bK
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f1
	Fn1774(m, b+1840, b+544, b+528)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f3
	goto V
aU:
	dE = Fn3696(m, aJ, aI)
	a = m.M
	q = dE
	goto aV
X:
	if aL == 6 {
		goto aW
	}
	cw = float64(0)
aX:
	K = cw
	goto Y
aW:
	cw = float64(1)
	goto aX
ab:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bX
	Fn3806(m, b+1920, b+432, 88560, 1672352)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b0
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gz
	Fn2464(m, b+1968, b+416, b+400, b+384)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto ae
ac:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aN = 72
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[2]))))
	S = aM * 12
	B = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	if uint32(dQ) <= uint32(B) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))) = B + aO
	dR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(B)>>4)))) = uint8(aN)
	r = B
aZ:
	C = e + r
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = r + 16
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	gq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gr
	Fn3768(m, r, aP, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(r)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bW
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gu
	Fn1774(m, b+1840, b+288, b+272)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto ad
aY:
	dS = Fn3696(m, aO, aN)
	a = m.M
	r = dS
	goto aZ
ag:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aS = 0
		goto a0
	}
	cA = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cA)), l)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto a1
	}
	cB = ab
a2:
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cB))
a0:
	aT = aS
	goto ah
a1:
	cB = base.F64_add(ab, cA)
	goto a2
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aU = 0
		goto a3
	}
	cC = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cC)), i)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto a4
	}
	cD = ac
a5:
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
a3:
	aV = aU
	goto ak
a4:
	cD = base.F64_add(ac, cC)
	goto a5
al:
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gK
	Fn3806(m, b+1952, b+208, 142064, 1152368)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if aX != 33 {
		goto a6
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gM
	Fn1896(m, b+1664, b+192)
	a = m.M
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gO
	d0 = Fn3786(m, b+176, 26696, 8)
	a = m.M
	cF = base.F64_convert_i32_s(d0)
a7:
	N = cF
	b2 = 2
	goto am
a6:
	if aX == 6 {
		goto a8
	}
	cE = float64(0)
a9:
	cF = cE
	goto a7
a8:
	cE = float64(1)
	goto a9
an:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g5
	Fn3806(m, b+1872, b+160, 88560, 1672424)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hb
	Fn2464(m, b+1840, b+144, b+128, b+112)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hd
	goto b
ao:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aZ = 72
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[2]))))
	T = aY * 12
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	d4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if uint32(d4) <= uint32(D) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3]))) = D + a0
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(D)>>4)))) = uint8(aZ)
	s = D
bb:
	E = e + s
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	a1 = 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s + a1
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	gX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gY
	Fn3768(m, s, a2, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(s)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b))) = g1
	Fn1774(m, b+1904, b+a1, b)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto ap
ba:
	d6 = Fn3696(m, a0, aZ)
	a = m.M
	s = d6
	goto bb
f:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	goto g
}
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var cj, a, ck, cl, A, d, B, cm, cn, co, cp, cq, X, cr, cs, ct int32
	var cu, cv, cw, cx, cy, Y, Z, aa, ab, cz, cA, cB, ac, cC, cD, C int32
	var cE, cF, cG, D, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, ad, ae, af, cW, cX, cY, ag, ah, ai, cZ, aj, c0, c1 int32
	var c2, ak, al, am, c3, E, an, c4, ao, F, c5, c6, c7, c8, c9, da int32
	var ap, aq, ar, db, dc, dd, as, at, au, de, av, aw, df, ax, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, ay, az, dp, aA, aB, dq, aC, aD, dr int32
	var aE, aF, ds, dt, aG, du, dv, dw, dx, dy, dz, dA, aH, dB, aI, aJ int32
	var dC, aK, aL, dD, dE, dF, dG int32
	var c, dH, dI, dJ, dK, dL, dM, dN, dO, G, aM, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, aN, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, aO, er, es, et, aP, eu, ev, ew, ex, ey, aQ, ez, eA, eB int64
	var eC, eD, eE, r, s, t, eF, eG, eH, eI, eJ, eK, eL, eM, aR, aS int64
	var aT, aU, eN, eO, aV, eP, eQ, eR, eS, eT, eU, aW, aX, eV, aY, eW int64
	var eX, aZ, eY, eZ, e0, a0, e1, e2, e3, e4, e5, a1, a2, e6, e7, a3 int64
	var e8, e9, fa, a4, fb, fc, fd, fe, ff, a5, fg, fh, a6, u, fi, fj int64
	var fk, fl, fm, fn, fo, fp, v, fq, e, a7, a8, a9, ba, fr, fs, ft int64
	var fu, fv, bb, fw, fx, fy, fz, fA, fB, fC, bc, bd, fD, fE, fF, be int64
	var fG, bf, bg, fH, fI, bh, bi, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, bj, fV, fW, fX, fY, fZ, f0, f1, f2, H, bk, bl, f3 int64
	var f4, f5, f6, f7, f8, w, bm, f9, ga, gb, gc, gd, ge, bn, bo, x int64
	var bp, gf, gg, gh, gi, gj, gk, bq, gl, br, gm, gn, gp, gq, gr, gs int64
	var gt, gu, gv, bs, bt, gw, gx, gy, gz, gA, bu, bv, bw, gB, gC, bx int64
	var by, gD, gE, bz, bA, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, bB int64
	var I, bC, J, gP, bD, bE, j, bF, K, bG, k, gQ, gR, bH, bI, L float64
	var gS, y, bJ, bK, bL, l, bM, N, bN, n, bO, O, bP, bQ, bR, bS float64
	var gT, gU, o, bT, P, bU, gV, gW, p, bV, Q, bW, q, bX, R, bY float64
	var gX, f, bZ, S, b0, b1, gY, b2, b3, b4, b5, b6, b7, gZ, g, b8 float64
	var T, b9, g0, h, ca, U, cb, g1, i, cc, V, cd, g2, g3, ce, g4 float64
	var g5, g6, cf, g7, cg, ch, z, W, ci float64
	_, _ = cD, cH
	cj = m.G0
	a = cj - 6320
	m.G0 = a
	if 33030144 <= uint32(a+2160) {
		goto j
	}
	ck = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(ck-(a+2160)) < 131073 {
		goto j
	}
	Fn1427(m, a+2160)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	A = *(*int32)(unsafe.Add(b, _consts[0]))
	d = A + l1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[112]))))
	I = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[113])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = I
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = base.I64_extend_i32_u(B) & 255
	if 1 < uint32((B+-1)&255) {
		goto H
	}
	bC = float64(0)
	if base.F64_gt(I, bC)|base.F64_lt(I, bC) == 1 {
		goto k
	}
c:
	dG = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dG == 0 {
		goto I
	}
	gN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gO
J:
	m.G0 = a + 6320
	return
a:
	return
k:
	dJ = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = dK
	if 33030144 <= uint32(a+4272) {
		goto l
	}
	cn = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(cn-(a+4272)) < 131073 {
		goto l
	}
	Fn1427(m, a+4272)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
l:
	dL = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dM
	Fn373(m, a+4256, a+1616)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dO
	Fn394(m, a+2144, l1, a+1600)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	X = base.I32_trunc_sat_f64_u(J)
	G = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2152)))
	if G != 7 {
		goto m
	}
	if X != 0 {
		goto m
	}
	aM = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[118]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aM
	gP = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[119])))
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = gP
	dP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aM
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dX
	Fn547(m, a+4272, l1, a+96, a+80, a+64, a+48, a+32)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d1
	Fn1145(m, a+4272, l1, a+16, a)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto c
H:
	if B&255 == 0 {
		goto c
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dI
	cm = Fn3680(m, a+1632)
	b = m.M
	if cm == 0 {
		goto c
	}
	goto k
m:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eb
	Fn1081(m, a+1856, l1, a+1584, a+1568, a+1552, a+1536, a+1520)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	if 1 < uint64(aN+-1) {
		goto K
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto n
	}
o:
	ek = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = el
	em = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = em
	en = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = en
	Fn1145(m, a+4272, l1, a+1440, a+1424)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if eo == 1 {
		Y = l5
		goto L
	}
	ep = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = eq
	Fn1523(m, a+4272, a+1408)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Y = a + 4272
L:
	j = *(*float64)(unsafe.Add(b, uint32(Y)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
N:
	k = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 1
	ab = aa & 4
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(ab)
	if ab == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = k
	aO = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[120]))))
	gQ = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = gQ
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aO
	er = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = er
	es = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = et
	Fn2472(m, a+1840, a+1392, a+1376)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = -4616189618054758400
	aP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = aP
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if eu != aP {
		goto P
	}
	gR = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	ac = base.F64_gt(gR, float64(-1))
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(ac)
O:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	if 1 < uint64(aQ+-1) {
		goto R
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto p
	}
q:
	bz = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bz
	bA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bA
	gF = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	gK = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bA
	gL = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gM
	Fn547(m, a+4272, l1, a+176, a+160, a+144, a+128, a+112)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto c
n:
	ee = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ef
	Fn3806(m, a+2128, a+1488, 135672, 1228472)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ej
	Fn2475(m, a+4272, a+1472, a+1456)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto c
K:
	if aN == 0 {
		goto o
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ed
	cu = Fn3680(m, a+1504)
	b = m.M
	if cu == 0 {
		goto o
	}
	goto n
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Z = 0
		goto S
	}
	bF = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bF)), j)
	if base.F64_lt(K, float64(0)) != 0 {
		goto T
	}
	bG = K
U:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bG))
S:
	aa = Z
	goto N
T:
	bG = base.F64_add(K, bF)
	goto U
P:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ey
	cA = Fn3800(m, a+1360, a+1344)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ac = base.B2i32(cA == -1)
	goto Q
p:
	if G != 7 {
		goto V
	}
	if X == 0 {
		W = J
		goto r
	}
V:
	cD = base.B2i32(33030144 <= uint32(a+4272))
	L = J
	C = base.B2i32(G == 7)
s:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eC
	Fn612(m, a+2080, l1, a+1312)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	if cF != 7 {
		goto W
	}
	gS = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(gS) == 0 {
		goto b
	}
W:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eE
	Fn3806(m, a+2112, a+1296, 86328, 1228544)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	r = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if r != 1 {
		goto X
	}
	if base.F64_eq(y, float64(3)) != 0 {
		goto t
	}
	if base.F64_eq(y, float64(31)) != 0 {
		goto d
	}
	if base.F64_eq(y, float64(13)) != 0 {
		goto d
	}
b:
	gf = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = gg
	if 33030144 <= uint32(a+4272) {
		goto u
	}
	dx = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(dx-(a+4272)) < 131073 {
		goto u
	}
	Fn1427(m, a+4272)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
u:
	gh = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gi
	Fn373(m, a+4256, a+368)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gk
	Fn394(m, a+4240, l1, a+352)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bq
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = gl
	if base.I32_wrap_i64(bq) == 7 {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 0
v:
	cg = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	ch = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if bt != 1 {
		goto Z
	}
	if bs != 1 {
		goto e
	}
	if base.F64_eq(cg, ch) != 0 {
		goto g
	}
e:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = gA
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bu
	bv = bu & 4294967295
	bw = 7
	aK = base.B2i32(bv == bw)
	z = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	if bv != bw {
		L = z
		C = aK
		goto s
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		L = z
		C = aK
		goto s
	}
	W = z
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 2
	aL = base.I32_trunc_sat_f64_u(W)
	if aL != 0 {
		goto aa
	}
	ci = float64(0)
ab:
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = ci
	if aL == 0 {
		goto c
	}
ac:
	gB = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gC
	Fn3806(m, a+4272, a+224, 135672, 1229192)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bx
	gD = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gE
	Fn2475(m, a+4272, a+208, a+192)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto c
R:
	if aQ == 0 {
		goto q
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eA
	cC = Fn3680(m, a+1328)
	b = m.M
	if cC == 0 {
		goto q
	}
	goto p
ad:
	if C&1 != 0 {
		W = L
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 4607182418800017408
	goto ac
h:
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f2
	Fn302(m, a+4272, l1, a+528)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	H = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = k
	bk = int64(*(*uint8)(unsafe.Add(b, uint32(d)+4064)))
	b5 = *(*float64)(unsafe.Add(b, uint32(d)+4056))
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = b5
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bk
	b6 = *(*float64)(unsafe.Add(b, uint32(d)+4072))
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = b6
	b7 = *(*float64)(unsafe.Add(b, uint32(d)+4088))
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = b7
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4080)))
	bl = 255
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = base.I64_extend_i32_u(ay) & bl
	az = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = base.I64_extend_i32_u(az) & bl
	if bk == 1 {
		g = b5
		goto ae
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = f4
	Fn1523(m, a+4272, a+512)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	g = gZ
ae:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
ag:
	if ay&255 == 1 {
		h = b6
		goto ah
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = f6
	Fn1523(m, a+4256, a+496)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	h = g0
ah:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aj:
	if az&255 == 1 {
		i = b7
		goto ak
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = f8
	Fn1523(m, a+4240, a+480)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	g1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[123])))
	i = g1
ak:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
am:
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[22]))))
	if ds != 1 {
		goto b
	}
	g2 = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[24])))
	if base.F64_ne(g2, base.F64_convert_i32_s((aF|aD)&aB)) != 0 {
		goto b
	}
	g3 = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[124])))
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = g3
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = w
	bm = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[125]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = w
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = f9
	Fn2475(m, a+1888, a+464, a+448)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[126])))
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = ce
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[127]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = base.I64_extend_i32_u(aG) & 255
	ga = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	if ga != 1 {
		goto w
	}
	if aG&255 != 1 {
		goto w
	}
	g4 = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	du = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[128]))) = uint8(du)
	*(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[129]))) = base.F64_add(ce, g4)
x:
	bo = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bo
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = x
	bp = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bp
	Fn227(m, a+4272, l1, a+400, a+384)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
y:
	Fn526(m, a+4272, l1)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = 4611686018427387904
	if 33030144 <= uint32(a+4272) {
		goto z
	}
	di = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(di-(a+4272)) < 131073 {
		goto z
	}
	Fn1427(m, a+4272)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
z:
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fS
	Fn1181(m, a+4256, a+1152, a+1136)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fU
	Fn3806(m, a+4256, a+1120, 147936, 1228040)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	if 1 < uint64(bj+-1) {
		goto an
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto A
	}
	goto b
B:
	bh = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bh
	bi = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bi
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bi
	Fn300(m, a+4272, l1, a+1200, a+1184, a+1168)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fO
	goto y
ao:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	gY = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	ax = base.I32_trunc_sat_f64_u(gY)
	if ax != 0 {
		goto ap
	}
	b2 = float64(0)
aq:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = b2
	if ax == 0 {
		goto y
	}
	goto B
t:
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eM
	Fn3806(m, a+2096, a+1056, 147208, 1228616)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aR
	Fn3806(m, a+4272, a+1040, 91560, 1228688)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aT
	Fn3806(m, a+2064, a+1024, 149152, 1228760)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = eO
	Fn3806(m, a+2048, a+1008, 155504, 1228832)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if 1 < uint64(aV+-1) {
		goto ar
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto C
	}
	goto b
d:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 4611686018427387904
	if 33030144 <= uint32(a+4272) {
		goto D
	}
	cI = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(cI-(a+4272)) < 131073 {
		goto D
	}
	Fn1427(m, a+4272)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
D:
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = s
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = s
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = s
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eI
	Fn1101(m, a+4224, l1, a+1280, a+1264, a+1248, a+1232)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eK
	Fn492(m, a+2000, l1, a+1216)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(b, uint32(a)+2008))
	if cM == 7 {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 4607182418800017408
	goto B
X:
	D = base.I32_trunc_sat_f64_u(y)
	cH = base.B2i32(base.I32_wrap_i64(r) != 1)
	if base.I32_wrap_i64(r) != 1 {
		goto as
	}
	if D == 3 {
		goto t
	}
as:
	if base.I32_wrap_i64(r) != 1 {
		goto at
	}
	if D == 31 {
		goto d
	}
at:
	if base.I32_wrap_i64(r) != 1 {
		goto b
	}
	if D != 13 {
		goto b
	}
	goto d
C:
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = eS
	Fn3806(m, a+2016, a+976, 141608, 1228904)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eU
	Fn1093(m, a+2032, a+960)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	if aW != 1 {
		goto au
	}
	if base.F64_eq(bL, float64(0)) != 0 {
		goto b
	}
au:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aX
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = eV
	if base.I32_wrap_i64(aX) == 0 {
		goto av
	}
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aY
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = eX
	aZ = 4684105626668761088
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aY
	Fn1777(m, a+1984, a+944, a+928, 639743193)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if eY == 1 {
		ad = a + 1984
		goto aw
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = e0
	Fn1523(m, a+4256, a+912)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ad = a + 4256
aw:
	l = *(*float64)(unsafe.Add(b, uint32(ad)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ay:
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_s(af | 2)
	a0 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = a0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = e2
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = a0
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = e3
	Fn1559(m, a+4272, a+896, 141608, a+880, 1228976, 1)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = e5
	a1 = 4684730973907058688
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a2
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e7
	Fn1777(m, a+4272, a+864, a+848, -30831259)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a3
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = e8
	if a3 == 1 {
		ag = a + 1984
		goto az
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fa
	Fn1523(m, a+4256, a+832)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ag = a + 4256
az:
	n = *(*float64)(unsafe.Add(b, uint32(ag)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aB:
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_s(ai | 2)
	a4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = a4
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = a4
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fd
	Fn1559(m, a+4272, a+816, 159808, a+800, 1229048, 1)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ff
	bQ = bL
	aj = base.B2i32(aW == 1)
aC:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	if 1 < uint64(a5+-1) {
		goto aD
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto E
	}
	goto h
ar:
	if aV == 0 {
		goto b
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eQ
	cR = Fn3680(m, a+992)
	b = m.M
	if cR == 0 {
		goto b
	}
	goto C
av:
	Fn3694(m, 42, 85048)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ae = 0
		goto aE
	}
	bM = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bM)), l)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aF
	}
	bN = N
aG:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
aE:
	af = ae
	goto ay
aF:
	bN = base.F64_add(N, bM)
	goto aG
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ah = 0
		goto aH
	}
	bO = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bO)), n)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aI
	}
	bP = O
aJ:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bP))
aH:
	ai = ah
	goto aB
aI:
	bP = base.F64_add(O, bO)
	goto aJ
E:
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = k
	a6 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1088)))
	gT = *(*float64)(unsafe.Add(b, uint32(d)+1080))
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = gT
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = u
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fk
	Fn2464(m, a+1968, a+768, a+752, a+736)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	if fl == 1 {
		ak = a + 1968
		goto aK
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fn
	Fn1523(m, a+4272, a+720)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ak = a + 4272
aK:
	gU = *(*float64)(unsafe.Add(b, uint32(ak)))
	o = base.F64_sub(float64(31), gU)
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aL
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aM:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fp
	Fn3806(m, a+4272, a+704, 159832, 1229120)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = v
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fq
	E = int32(1) << (uint(am) % 32)
	an = base.I32_wrap_i64(v)
	if an == 72 {
		goto aN
	}
	if an != 0 {
		goto aO
	}
	Fn3694(m, 42, 85048)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if a5 == 0 {
		goto h
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fh
	c0 = Fn3680(m, a+784)
	b = m.M
	if c0 == 0 {
		goto h
	}
	goto E
aL:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		al = 0
		goto aP
	}
	bT = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bT)), o)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aQ
	}
	bU = P
aR:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
aP:
	am = al
	goto aM
aQ:
	bU = base.F64_add(P, bT)
	goto aR
F:
	if aj&1 != 0 {
		f = bQ
		goto aS
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fI
	Fn1523(m, a+4272, a+544)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	f = gX
aS:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aT
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aU:
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 1
	b1 = base.F64_convert_i32_s(aw & int32(int64(E)^int64(int32(-1))))
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = b1
	bQ = b1
	aj = 1
	goto aC
f:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bd
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fD
	if bd == 1 {
		as = a + 1952
		goto aV
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fF
	Fn1523(m, a+4272, a+688)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	as = a + 4272
aV:
	q = *(*float64)(unsafe.Add(b, uint32(as)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aW
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aX:
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_s(int32(int64(au) | int64(E)))
	be = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = be
	fG = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fG
	Fn3771(m, ao, 1, a+672)
	b = m.M
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bf
	goto F
i:
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = bc
	goto f
aO:
	if v == 0 {
		goto G
	}
	if v != 7 {
		goto aY
	}
	gW = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	if base.I32_trunc_sat_f64_u(gW) == 0 {
		goto G
	}
aY:
	a7 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a8
	Fn1539(m, a+4272, a+656)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ba
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a9
	Fn1759(m, a+1952, a+640, a+624)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if ft == 1 {
		ap = a + 1952
		goto aZ
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fv
	Fn1523(m, a+4256, a+608)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ap = a + 4256
aZ:
	p = *(*float64)(unsafe.Add(b, uint32(ap)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
a1:
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_s(int32(int64(ar) | int64(E)))
	bb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bb
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fz
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bb
	fA = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fA
	Fn1764(m, a+4272, a+592, a+576, a+560)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fC
	goto F
aN:
	gV = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	ao = base.I32_trunc_sat_f64_u(gV)
	F = A + ao
	c5 = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(c5) < 2 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(c6) <= 1 {
		goto i
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(F)+4))
	e = *(*int64)(unsafe.Add(b, uint32(A+c7)+8))
	if e == 0 {
		goto i
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = e
		goto f
	}
	if e&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
G:
	Fn3694(m, 42, 160744)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aq = 0
		goto a2
	}
	bV = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bV)), p)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto a3
	}
	bW = Q
a4:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
a2:
	ar = aq
	goto a1
a3:
	bW = base.F64_add(Q, bV)
	goto a4
aW:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		at = 0
		goto a5
	}
	bX = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bX)), q)
	if base.F64_lt(R, float64(0)) != 0 {
		goto a6
	}
	bY = R
a7:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bY))
a5:
	au = at
	goto aX
a6:
	bY = base.F64_add(R, bX)
	goto a7
aT:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		av = 0
		goto a8
	}
	bZ = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bZ)), f)
	if base.F64_lt(S, float64(0)) != 0 {
		goto a9
	}
	b0 = S
ba:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b0))
a8:
	aw = av
	goto aU
a9:
	b0 = base.F64_add(S, bZ)
	goto ba
ap:
	b2 = float64(1)
	goto aq
A:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = f0
	Fn1181(m, a+4240, a+1088, a+1072)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto b
an:
	if bj == 0 {
		goto b
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fW
	dm = Fn3680(m, a+1104)
	b = m.M
	if dm == 0 {
		goto b
	}
	goto A
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aA = 0
		goto bb
	}
	b8 = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), b8)), g)
	if base.F64_lt(T, float64(0)) != 0 {
		goto bc
	}
	b9 = T
bd:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b9))
bb:
	aB = aA
	goto ag
bc:
	b9 = base.F64_add(T, b8)
	goto bd
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aC = 0
		goto be
	}
	ca = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ca)), h)
	if base.F64_lt(U, float64(0)) != 0 {
		goto bf
	}
	cb = U
bg:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
be:
	aD = aC
	goto aj
bf:
	cb = base.F64_add(U, ca)
	goto bg
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aE = 0
		goto bh
	}
	cc = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cc)), i)
	if base.F64_lt(V, float64(0)) != 0 {
		goto bi
	}
	cd = V
bj:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cd))
bh:
	aF = aE
	goto am
bi:
	cd = base.F64_add(V, cc)
	goto bj
w:
	gb = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ge
	Fn1974(m, a+4272, a+432, a+416)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	g5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[128]))) = uint8(bn)
	*(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[129]))) = g5
	if uint32(base.I32_wrap_i64(bn)) < 3 {
		goto x
	}
	Fn3723(m, l1)
	b = m.M
	goto x
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 2
	g6 = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	aH = base.I32_trunc_sat_f64_u(g6)
	if aH != 0 {
		goto bk
	}
	cf = float64(1)
bl:
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = cf
	if aH != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = k
	br = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[118]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = br
	g7 = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[119])))
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = g7
	gm = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = br
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gv
	Fn547(m, a+4272, l1, a+336, a+320, a+304, a+288, a+272)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto v
bk:
	cf = float64(0)
	goto bl
g:
	goto ad
Z:
	aI = base.I32_wrap_i64(bs)
	aJ = base.I32_wrap_i64(bt)
	if aJ&-129 != 67 {
		goto bm
	}
	if aI&-129 == 67 {
		goto bn
	}
bm:
	if aJ != aI {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cg) != base.I32_trunc_sat_f64_u(ch) {
		goto e
	}
	goto g
bn:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gz
	dC = Fn3787(m, a+256, a+240)
	b = m.M
	if dC != 0 {
		goto g
	}
	goto e
aa:
	ci = float64(1)
	goto ab
I:
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bB
	*(*int64)(unsafe.Add(b, uint32(l0))) = bB
	goto J
}
func Fn1388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bm, b, bn, bo, j, V, W, bp, bq, br, bs, X, Y, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, Z, bC, bD, o, p, q, bE, bF, bG, bH int32
	var e, d, r, aa, k, ab, bI, ac, s, ad, l, ae, bJ, af, ag, ah int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ai, bU, t, aj, bV, u int32
	var v, w, ak, al, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, am, ce, an, ao, cf, x, y, z, cg, ch int32
	var ci, ap, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aq, ct, ar, as int32
	var cu, A, B, C, cv, at, au, cw, cx, cy, cz, cA, cB, cC, av, cD int32
	var cE, D, E, F, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, G, H int32
	var I, cP, cQ, cR, cS, cT, aw, ax, cU, cV, J, K, L, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, ay, c7, az, aA, c8, N, O, P int32
	var c9 int32
	var c, aB, aC, da, db, aD, aE, dc, dd, de, df, aF, aG, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, aH, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, Q, dX, dY, dZ, d0, d1, aI int64
	var aJ, d2, d3, d4, d5, aK, aL, d6, d7, d8, d9, ea, eb, ec, aM, ed int64
	var ee, ef, eg, g, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, aN, aO, n, ez, eA, eB, aP, eC, eD, eE int64
	var eF, aQ, eG, eH, eI, eJ, eK, eL, aR, aS, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, aT, fe, ff, fg, aU, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, aV, fr, fs, ft, fu, fv, fw, fx, fy, fz, aW int64
	var fA, fB, fC, fD, h, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, aX, aY, aZ, fY, fZ, f0, f1 int64
	var f2, f3, f4, i, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, a0, a1, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, a2, a3, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, a4, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, a5, ht int64
	var hu, hv, a6, hw, hx, hy, hz, hA, hB, hC, hD int64
	var a7, a8, a9, hE, hF, ba, hG, bb, R, f, bc, S, T, bd, be, hH float64
	var hI, hJ, hK, bf, bg, bh, bi, hL, hM, hN, bj, bk, hO, hP, hQ, hR float64
	var bl, U, hS, hT, hU, hV, hW, hX float64
	bm = m.G0
	b = bm - 4592
	m.G0 = b
	if 33030144 <= uint32(b+2528) {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bn-(b+2528)) < 131073 {
		goto l
	}
	Fn1427(m, b+2528)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
l:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aC = aB & 4294967295
	j = base.I32_wrap_i64(aB)
	V = j & -129
	if V != 67 {
		goto w
	}
	da = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = db
	W = 0
	bp = Fn3786(m, b+1952, W, W)
	a = m.M
	if bp != 0 {
		goto c
	}
	a7 = base.F64_convert_i32_u(l2)
	if (base.I32_wrap_i64(aC)|128)&255 == 195 {
		a8 = a7
		goto m
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aD
	aE = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aE
	dc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	Fn1765(m, b+2512, b+288, b+272)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	a9 = a7
x:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dh
	Fn1710(m, b+2496, b+256, b+240)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dj
	Fn3806(m, b+2480, b+224, 123240, 1386224)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = X + base.I32_trunc_sat_f64_u(a9)
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dp
	Fn1380(m, l6, bt, b+208, b+192, b+176)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bv == 0 {
		goto y
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dt
	Fn1559(m, b+2464, b+160, 5712, b+144, 1386296, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dx
	Fn1559(m, b+2448, b+128, 145496, b+112, 1386368, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dB
	Fn3806(m, b+2416, b+96, 88496, 1386440)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+2440))
	if bz == 0 {
		goto z
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	Fn1559(m, b+2400, b+80, 88496, b+64, 1386512, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = X + bB
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[134]))))
	hE = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[135])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aH
	dG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	Fn1559(m, b+4576, b+48, 88368, b+32, 1386584, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD == 0 {
		goto A
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dM
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto n
	}
	if p&2147483519 == 67 {
		goto n
	}
	hF = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hF) != 0) != 0 {
		q = o
		goto B
	}
n:
	q = b
B:
	dN = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dO
b:
	m.G0 = b + 4592
	return
a:
	return
C:
	Fn3694(m, 42, 85048)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if base.F64_eq(ba, float64(0)) != 0 {
		goto d
	}
	if aC != 7 {
		goto D
	}
	hG = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(hG) == 0 {
		goto d
	}
D:
	dV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dW
	Fn3806(m, b+2512, b+1936, 86176, 1386656)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l2
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = Q
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dX
	aa = e + r
	R = *(*float64)(unsafe.Add(a, uint32(aa)+1672))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = R
	f = base.F64_convert_i32_u(l2)
	bc = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if Q != 1 {
		goto E
	}
	if k != 1 {
		goto e
	}
	if base.F64_eq(bc, R) != 0 {
		goto f
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	s = ac
	S = base.F64_convert_i32_u(ac)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = S
	aI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aI
	ad = e + s
	T = *(*float64)(unsafe.Add(a, uint32(ad)+376))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = T
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if aJ != 1 {
		goto G
	}
	if l != 1 {
		goto g
	}
	if base.F64_eq(bd, T) != 0 {
		goto h
	}
g:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = af
	be = base.F64_convert_i32_u(af)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = be
	aK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aK
	ah = e + ag
	hH = *(*float64)(unsafe.Add(a, uint32(ah)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hH
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aL
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aL
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d8
	bK = Fn3804(m, b+1472, b+1456)
	a = m.M
	if bK == 0 {
		goto I
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ea
	Fn3806(m, b+2480, b+1440, 88368, 1387232)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ec
	Fn1382(m, b+4576, bM, b+1424)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	hI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	ed = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ee
	Fn1286(m, b+4576, bO, b+1408)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eg
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[18]))
	bS = Fn3674(m, bQ, 6)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bS + bT
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR + 553
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = g
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eo
	Fn1388(m, b+4576, b+1392, l2, b+1376, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = eq
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(t)
	aj = e + t
	*(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[135]))) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[134]))) = uint8(aM)
	if uint32(base.I32_wrap_i64(aM)) < 3 {
		goto J
	}
	Fn3723(m, t)
	a = m.M
J:
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bV == 0 {
		goto K
	}
	er = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eu
	u = b + 1296
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto p
	}
	if v&2147483519 == 67 {
		goto p
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hJ) != 0) != 0 {
		w = u
		goto L
	}
p:
	w = b + 1280
L:
	ev = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ew
	goto b
M:
	dR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dS
	Fn1896(m, b+2240, b+1984)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dU
	bG = Fn3786(m, b+1968, 26712, 6)
	a = m.M
	ba = base.F64_convert_i32_s(bG)
	goto o
z:
	Fn3694(m, 42, 85048)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn3694(m, 42, 85048)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = base.F64_convert_i32_u(base.B2i32(2 < uint32(j&-5)) & base.B2i32(V != 67))
	goto o
N:
	if j == 33 {
		goto M
	}
	goto c
m:
	de = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = df
	a9 = a8
	goto x
w:
	switch j + -1 {
	case 0, 3:
	case 1, 2:
		goto c
	default:
		goto N
	}
	a8 = base.F64_convert_i32_u(l2)
	goto m
A:
	dP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dQ
	goto b
f:
	g7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ha
	Fn3806(m, b+2464, b+1888, 123240, 1386728)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	hb = *(*int64)(unsafe.Add(a, uint32(l6)))
	hc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hb
	he = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hg
	Fn1282(m, b+4576, cY, b+1872, b+1856, b+1840)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = hh
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = a4
	hi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hk
	Fn1383(m, b+4576, b+1824, b+1808)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if c1 == 0 {
		goto C
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ho
	Fn1559(m, b+2448, b+1792, 5712, b+1776, 1386800, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = f
	hp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hq
	Fn3806(m, b+2416, b+1760, 88368, 1386872)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hs
	Fn1382(m, l5, c4, b+1744)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = f
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = e + c6
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[134]))))
	hV = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[135])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a5
	ht = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	hu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a5
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ht
	Fn1559(m, b+2352, b+1728, 88368, b+1712, 1386944, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = e + az
	hW = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[135]))) = hW
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[134]))) = uint8(a6)
	if uint32(base.I32_wrap_i64(a6)) < 3 {
		goto O
	}
	Fn3723(m, az)
	a = m.M
O:
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c8 == 0 {
		goto P
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hz
	N = b + 1696
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O < 6 {
		goto q
	}
	if O&2147483519 == 67 {
		goto q
	}
	hX = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.B2i32(O != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hX) != 0) != 0 {
		P = N
		goto Q
	}
q:
	P = b + 1680
Q:
	hA = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hB
	goto b
h:
	gG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gJ
	Fn3806(m, b+2464, b+1632, 123240, 1387016)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	gK = *(*int64)(unsafe.Add(a, uint32(l6)))
	gL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gK
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gP
	Fn1156(m, b+4576, cQ, b+1616, b+1600, b+1584)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = gR
	cS = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if cS == 0 {
		goto R
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gV
	Fn1559(m, b+2448, b+1568, 5712, b+1552, 1387088, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a2
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(aw)
	ax = e + aw
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[134]))))
	hT = *(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[135])))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a3
	gW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	gX = *(*int64)(unsafe.Add(a, uint32(l6)))
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gW
	Fn1559(m, b+2384, b+1536, 88368, b+1520, 1387160, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cV == 0 {
		goto S
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g2
	J = b + 1504
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K < 6 {
		goto r
	}
	if K&2147483519 == 67 {
		goto r
	}
	hU = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hU) != 0) != 0 {
		L = J
		goto T
	}
r:
	L = b + 1488
T:
	g3 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g4
	goto b
d:
	if j != 33 {
		goto U
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gr
	Fn1896(m, b+2016, b+416)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gt
	cH = Fn3786(m, b+400, 26696, 8)
	a = m.M
	U = base.F64_convert_i32_s(cH)
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = U
	if base.F64_eq(U, float64(0)) != 0 {
		goto W
	}
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+l2)))
	gu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gx
	Fn821(m, b+4576, cJ, b+384, b+368)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
W:
	if j != 5 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(l2)
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+l2)))
	gy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gB
	Fn822(m, b+4576, cM, b+352, b+336)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
X:
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cO == 0 {
		goto Y
	}
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gD
	G = b + 320
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H < 6 {
		goto s
	}
	if H&2147483519 == 67 {
		goto s
	}
	hS = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hS) != 0) != 0 {
		I = G
		goto Z
	}
s:
	I = b + 304
Z:
	gE = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gF
	goto b
E:
	ab = base.I32_wrap_i64(Q)
	if ab&-129 != 67 {
		goto aa
	}
	if k&127 == 67 {
		goto ab
	}
aa:
	if ab != k {
		s = r
		S = bb
		goto F
	}
	if base.I32_trunc_sat_f64_u(bc) != base.I32_trunc_sat_f64_u(R) {
		goto e
	}
	goto f
ab:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d1
	bI = Fn3787(m, b+1920, b+1904)
	a = m.M
	if bI != 0 {
		goto f
	}
	goto e
G:
	ae = base.I32_wrap_i64(aJ)
	if ae&-129 != 67 {
		goto ac
	}
	if l&127 == 67 {
		goto ad
	}
ac:
	if ae != l {
		ag = s
		be = S
		goto H
	}
	if base.I32_trunc_sat_f64_u(bd) != base.I32_trunc_sat_f64_u(T) {
		goto g
	}
	goto h
ad:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d5
	bJ = Fn3787(m, b+1664, b+1648)
	a = m.M
	if bJ != 0 {
		goto h
	}
	goto g
I:
	aN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aN
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(ak)
	al = e + ak
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	hK = *(*float64)(unsafe.Add(a, uint32(al)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = hK
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = n
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eB
	Fn2464(m, b+2176, b+1264, b+1248, b+1232)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(aP+-1) {
		goto ae
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	eI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eL
	Fn3806(m, b+2432, b+1168, 123240, 1387304)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aR
	aS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aS
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	eM = *(*int64)(unsafe.Add(a, uint32(l6)))
	eN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eM
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	eR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eQ
	Fn1379(m, b+4576, b2, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = eT
	b4 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if b4 == 0 {
		goto af
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eX
	Fn1559(m, b+2416, b+1088, 5712, b+1072, 1387376, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e1
	Fn1559(m, b+2400, b+1056, 145496, b+1040, 1387448, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e5
	Fn3806(m, b+2368, b+1024, 88496, 1387520)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	if b8 == 0 {
		goto ag
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e9
	Fn1559(m, b+2352, b+1008, 88496, b+992, 1387592, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fb
	Fn3806(m, b+2320, b+976, 88368, 1387664)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fd
	Fn1382(m, l5, cb, b+960)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	am = e + cd
	hL = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[135])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = hL
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[134]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aT
	fe = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aT
	Fn1559(m, b+4576, b+944, 88368, b+928, 1387736, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = e + an
	hM = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[135]))) = hM
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[134]))) = uint8(aU)
	if uint32(base.I32_wrap_i64(aU)) < 3 {
		goto ah
	}
	Fn3723(m, an)
	a = m.M
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf == 0 {
		goto ai
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fk
	x = b + 912
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto t
	}
	if y&2147483519 == 67 {
		goto t
	}
	hN = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hN) != 0) != 0 {
		z = x
		goto aj
	}
t:
	z = b + 896
aj:
	fl = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	goto b
K:
	ex = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ey
	goto b
k:
	fp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fq
	Fn3806(m, b+4576, b+880, 47120, 1387808)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aV
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fr
	ap = base.I32_wrap_i64(aV)
	if ap != 33 {
		goto ak
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ft
	Fn1896(m, b+2112, b+864)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fv
	cj = Fn3786(m, b+848, 26696, 8)
	a = m.M
	bk = base.F64_convert_i32_s(cj)
al:
	if base.F64_eq(bk, float64(0)) != 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = f
	fw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fx
	Fn3806(m, b+2464, b+592, 88368, 1387880)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fz
	Fn1382(m, b+4576, cl, b+576)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	hO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	fA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = f
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	fC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fD
	Fn1064(m, b+2416, cn, b+560)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[18]))
	cr = Fn3674(m, cp, 6)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = cr + cs
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aq))) = cq + 553
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fL
	Fn1388(m, b+4576, b+544, l2, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = e + ar
	*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[134]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[135]))) = hO
	if uint32(base.I32_wrap_i64(aW)) < 3 {
		goto an
	}
	Fn3723(m, ar)
	a = m.M
an:
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cu == 0 {
		goto ao
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fR
	A = b + 448
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B < 6 {
		goto u
	}
	if B&2147483519 == 67 {
		goto u
	}
	hP = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hP) != 0) != 0 {
		C = A
		goto ap
	}
u:
	C = b + 432
ap:
	fS = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fT
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	eE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eF
	Fn399(m, b+2144, bY, b+1200)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(aQ+-1) {
		goto aq
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto j
	}
	goto k
ae:
	if aP == 0 {
		goto i
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eD
	bX = Fn3680(m, b+1216)
	a = m.M
	if bX != 0 {
		goto j
	}
	goto i
aq:
	if aQ == 0 {
		goto k
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eH
	b0 = Fn3680(m, b+1184)
	a = m.M
	if b0 == 0 {
		goto k
	}
	goto j
ag:
	Fn3694(m, 42, 85048)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn3694(m, 42, 85048)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	goto b
ak:
	if ap == 6 {
		goto ar
	}
	bj = float64(0)
as:
	bk = bj
	goto al
ar:
	bj = float64(1)
	goto as
am:
	fW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fX
	Fn3806(m, b+4576, b+832, 86176, 1387952)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aY
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(at)
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	au = e + at
	hQ = *(*float64)(unsafe.Add(a, uint32(au)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = hQ
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(au)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aZ
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fY
	cw = Fn3804(m, b+816, b+800)
	a = m.M
	if cw == 0 {
		goto at
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = f
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f4
	Fn1381(m, b+2432, cx, b+784, b+768)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[18]))
	cB = Fn3674(m, cz, 6)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	av = cB + cC
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(av))) = cA + 553
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f7
	gb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gc
	Fn1388(m, b+2416, b+752, l2, b+736, b+720, b+704, b+688, b+672)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cE == 0 {
		goto au
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gg
	D = b + 656
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto v
	}
	if E&2147483519 == 67 {
		goto v
	}
	hR = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hR) != 0) != 0 {
		F = D
		goto av
	}
v:
	F = b + 640
av:
	gh = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gi
	goto b
ao:
	fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fV
	goto b
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	gl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gp
	Fn820(m, b+4576, cF, b+624, b+608)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto d
au:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gk
	goto b
U:
	if j == 6 {
		goto aw
	}
	bl = float64(0)
ax:
	U = bl
	goto V
aw:
	bl = float64(1)
	goto ax
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
R:
	Fn3694(m, 42, 85048)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	g5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g6
	goto b
P:
	hC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hD
	goto b
}
func Fn2169(m *base.Module, l0 int32) int32 {
	a := m.M
	var bQ, fl, b, d, aA, bR, W, bS, aB, fm, aC, A, fn, bT, bU, aD int32
	var aE, fo, aF, bV, aG, bW, aH, bX, aI, bY, X, aJ, aK, bZ, aL, b0 int32
	var aM, b1, aN, aO, b2, b3, e, b4, fp, c, b5, b6, b7, b8, fq, aP int32
	var aQ, b9, aR, ca, cb, cc, aS, aT, cd, ce, cf, cg, fr, fs, ch, aU int32
	var ft, ci, f, fu, cj, Y, aV, o, fv, fw, fx, fy, fz, fA, fB, B int32
	var ck, aW, fC, fD, cl, cm, fE, fF, fG, cn, co, cp, cq, cr, cs, fH int32
	var fI, aX, ct, cu, C, fJ, D, fK, aY, aZ, fL, cv, cw, cx, cy, cz int32
	var Z, cA, a0, aa, E, fM, fN, cB, fO, fP, fQ, cC, cD, cE, cF, fR int32
	var fS, cG, F, p, cH, fT, fU, fV, cI, cJ, cK, cL, fW, fX, cM, a1 int32
	var ab, fY, a2, fZ, a3, ac, a4, cN, cO, cP, f0, f1, cQ, a5, f2, cR int32
	var g, f3, cS, ad, a6, q, f4, f5, f6, f7, f8, f9, ga, G, cT, a7 int32
	var gb, gc, cU, cV, gd, ge, gf, cW, cX, cY, cZ, c0, gg, gh, c1, c2 int32
	var a8, a9, c3, c4, gi, gj, c5, ba, gk, c6, h, gl, c7, ae, bb, r int32
	var gm, gn, gp, gq, gr, gs, gt, H, c8, bc, gu, gv, c9, da, gw, gx int32
	var gy, db, dc, dd, de, gz, gA, df, I, bd, af, be, dg, dh, di, gB int32
	var gC, dj, bf, gD, dk, i, gE, dl, ag, bg, s, gF, gG, gH, gI, gJ int32
	var gK, gL, J, dm, bh, gM, gN, dn, do, gO, gP, gQ, dp, dq, dr, ds int32
	var dt, gR, gS, du, dv, bi, bj, dw, dx, gT, gU, dy, bk, gV, dz, j int32
	var gW, dA, ah, bl, t, gX, gY, gZ, g0, g1, g2, g3, K, dB, bm, g4 int32
	var g5, dC, dD, g6, g7, g8, dE, dF, dG, dH, g9, ha, dI, k, dJ, dK int32
	var bn, bo, dL, dM, dN, dO, dP, dQ, dR, bp, ai, aj, hb, bq, hc, hd int32
	var dS, br, he, dT, l, hf, dU, ak, bs, u, hg, hh, hi, hj, hk, hl int32
	var hm, L, dV, bt, hn, ho, dW, dX, hp, hq, hr, dY, dZ, d0, d1, hs int32
	var ht, d2, al, d3, d4, v, d5, d6, bu, bv, d7, d8, d9, ea, eb, ec int32
	var ed, bw, am, an, hu, bx, hv, hw, ee, by, hx, ef, n, hy, eg, ao int32
	var bz, w, hz, hA, hB, hC, hD, hE, hF, N, eh, bA, hG, hH, ei, ej int32
	var hI, hJ, hK, ek, el, em, en, hL, hM, eo, ap, ep, eq, aq, ar, er int32
	var es, et, bB, hN, bC, bD, eu, x, bE, ev, hO, ew, O, ex, ey, ez int32
	var eA, eB, eC, eD, hP, eE, eF, bF, eG, eH, eI, eJ, eK, bG, hQ, as int32
	var at, eL, au, y, eM, bH, bI, eN, eO, eP, hR, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, av, eY, bJ, eZ int32
	var P, e0, hS, hT, hU, hV, hW, hX, bK, Q, e1, e2, bL, R, e3, e4 float64
	var e5, bM, S, e6, e7, bN, T, e8, e9, aw, bO, U, fa, fb, ax, z float64
	var bP, V, fc, fd, ay, az, hY, hZ float64
	var fe, ff, fg, fh, fi, fj, fk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fp, fr, fE, fF, fH, fK, fL, fP, fR, fT, fW, f0, gd, ge, gg, gi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, gx, gz, gB, gO, gP, gR, gT, g6, g7, g9, hc, hp, hq, hs, hv
	_, _, _, _, _ = hI, hJ, hL, hN, hQ
	bQ = 0
	fl = m.G0
	b = fl - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[137])) = bQ
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 < 1 {
		aF = bQ
		goto k
	}
	aA = d + 38452
	if l0 == 1 {
		bU = 0
		goto E
	}
	bR = 0
	W = bR
	bS = bR
l:
	aB = W + 1
	fm = int32(*(*int8)(unsafe.Add(a, uint32(aA+W))))
	if fm < 0 {
		W = aB
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = aB
	aC = aB
F:
	A = aC + 1
	fn = int32(*(*int8)(unsafe.Add(a, uint32(aA+aC))))
	if fn < 0 {
		aC = A
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = A
	bT = bS + 2
	if bT != l0&2147483646 {
		W = A
		bS = bT
		goto l
	}
	if l0&1 == 0 {
		aF = A
		goto k
	}
	bU = A
E:
	aD = bU
G:
	aE = aD + 1
	fo = int32(*(*int8)(unsafe.Add(a, uint32(aA+aD))))
	if fo < 0 {
		aD = aE
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = aE
	aF = aE
k:
	bV = 0
	aG = bV
	bW = bV
	aH = aF + d + 38452
H:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	aI = int32(int64(bX&127<<(uint(aG)%32)) | int64(bW))
	if bX < 0 {
		aG = aG + 7
		bW = aI
		aH = aH + 1
		goto H
	}
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = aI
	X = d + 38564
	aJ = aI
	aK = bY
	bZ = bY
I:
	aL = aJ + 1
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(X+aJ))))
	aM = int32(int64(b0&127<<(uint(aK)%32)) | int64(bZ))
	if b0 < 0 {
		aJ = aL
		aK = aK + 7
		bZ = aM
		goto I
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = aL
	aN = aL
	aO = b1
	b2 = b1
J:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(X+aN))))
	e = int32(int64(b3&127<<(uint(aO)%32)) | int64(b2))
	b4 = aN + 1
	if b3 < 0 {
		aN = b4
		aO = aO + 7
		b2 = e
		goto J
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = b4
	c = *(*int32)(unsafe.Add(a, _consts[138]))
	if e < 1 {
		C = c
		goto K
	}
	b5 = 0
	b6 = b5
	b7 = b5
L:
	b8 = 0
	fq = *(*int32)(unsafe.Add(a, _consts[137]))
	aP = fq
	aQ = b8
	b9 = b8
M:
	aR = aP + 1
	ca = int32(*(*int8)(unsafe.Add(a, uint32(X+aP))))
	cb = int32(int64(ca&127<<(uint(aQ)%32)) | int64(b9))
	if ca < 0 {
		aP = aR
		aQ = aQ + 7
		b9 = cb
		goto M
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = aR
	aS = aR
	aT = cc
	cd = cc
N:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(X+aS))))
	cf = int32(int64(ce&127<<(uint(aT)%32)) | int64(cd))
	cg = aS + 1
	if ce < 0 {
		aS = cg
		aT = aT + 7
		cd = cf
		goto N
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = cg
	fs = *(*int32)(unsafe.Add(a, _consts[138]))
	ch = (fs + 1) << 3
	aU = *(*int32)(unsafe.Add(a, _consts[139]))
	if ch <= aU {
		goto O
	}
	if aU != 0 {
		goto P
	}
	P = float64(4096)
Q:
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ci = base.I32_trunc_sat_f64_s(P)
R:
	f = ci
S:
	if f < ch {
		f = f << 1
		goto S
	}
	if uint32(f) < 8193 {
		goto T
	}
	fu = Fn3696(m, f, 0)
	a = m.M
	B = fu
a:
	ck = 2147483647
	if uint32(B) < uint32(ck) {
		goto U
	}
	aW = ck
V:
	e0 = *(*float64)(unsafe.Add(a, _consts[140]))
	if base.F64_eq(e0, float64(0)) != 0 {
		goto n
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[138]))
	cl = fD << 3
	if cl == fC {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cm+aW, cm+base.I32_trunc_sat_f64_u(e0), cl)
n:
	*(*int64)(unsafe.Add(a, _consts[141])) = 195
	fE = 0
	*(*float64)(unsafe.Add(a, _consts[140])) = base.F64_convert_i32_u(aW)
	*(*int32)(unsafe.Add(a, _consts[139])) = f
O:
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	*(*int64)(unsafe.Add(a, uint32(b))) = fe
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[138]))
	hS = *(*float64)(unsafe.Add(a, _consts[140]))
	cn = fG<<3 + base.I32_trunc_sat_f64_u(hS)
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto W
	}
	cp = co
X:
	cq = d + cp
	cr = cb + b7
	cs = cf + cr
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[138]))
	aX = 1
	ct = fI + aX
	*(*int32)(unsafe.Add(a, _consts[138])) = ct
	cu = b6 + aX
	if cu != e {
		b6 = cu
		b7 = cs + aX
		goto L
	}
	C = ct
K:
	if aM == 0 {
		eZ = e
		goto Y
	}
	fJ = m.G0
	D = fJ - 16
	m.G0 = D
	hT = *(*float64)(unsafe.Add(a, _consts[142]))
	if base.F64_ne(hT, float64(0)) != 0 {
		goto Z
	}
	Fn1615(m, D)
	a = m.M
Z:
	fK = 0
	aY = *(*int32)(unsafe.Add(a, _consts[138]))
	aZ = *(*int32)(unsafe.Add(a, _consts[143]))
	if aZ < 1 {
		a1 = aY
		goto o
	}
	fL = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	hU = *(*float64)(unsafe.Add(a, _consts[142]))
	cw = base.I32_trunc_sat_f64_u(hU)
	cx = 2147483647
	if uint32(cw) < uint32(cx) {
		goto aa
	}
	cy = cx
ab:
	cz = cv + cy
	Z = aY
	cA = aZ
	a0 = cz + aZ<<2
	aa = cz
	E = -1
ac:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if int32(uint32(aM)>>(uint(fM)%32))&1 == 0 {
		goto ad
	}
	if E == -1 {
		goto ae
	}
	F = Z
	p = E
b:
	cH = cA + -1
	if cH != 0 {
		Z = F
		cA = cH
		a0 = a0 + 1
		aa = aa + 4
		E = p
		goto ac
	}
	if p == -1 {
		a1 = F
		goto o
	}
	Fn1609(m, D, 1)
	a = m.M
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	fV = *(*int32)(unsafe.Add(a, _consts[138]))
	hW = *(*float64)(unsafe.Add(a, _consts[140]))
	cI = fV<<3 + base.I32_trunc_sat_f64_u(hW)
	cJ = 2147483647
	if uint32(cI) < uint32(cJ) {
		goto af
	}
	cK = cJ
ag:
	cL = fU + cK
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(cL))) = p
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[138]))
	cM = fX + 1
	*(*int32)(unsafe.Add(a, _consts[138])) = cM
	a1 = cM
o:
	m.G0 = D + 16
	ab = a1 - aY
	fY = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[138]))
	if e < 1 {
		c4 = fY
		goto ah
	}
	fZ = 0
	hX = *(*float64)(unsafe.Add(a, _consts[140]))
	a3 = fZ
	ac = d + c<<3
	a4 = c + 1
	cN = a2
	bK = hX
ai:
	cO = base.I32_trunc_sat_f64_u(bK)
	cP = *(*int32)(unsafe.Add(a, uint32(ac+cO)))
	if cP <= a3 {
		c2 = cO
		a8 = cN
		bL = bK
		goto aj
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[138]))
	cQ = (f1 + 1) << 3
	a5 = *(*int32)(unsafe.Add(a, _consts[139]))
	if cQ <= a5 {
		goto ak
	}
	if a5 != 0 {
		goto al
	}
	Q = float64(4096)
am:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto p
	}
	cR = base.I32_trunc_sat_f64_s(Q)
an:
	g = cR
ao:
	if g < cQ {
		g = g << 1
		goto ao
	}
	if uint32(g) < 8193 {
		goto ap
	}
	f3 = Fn3696(m, g, 0)
	a = m.M
	G = f3
c:
	cT = 2147483647
	if uint32(G) < uint32(cT) {
		goto aq
	}
	a7 = cT
ar:
	e1 = *(*float64)(unsafe.Add(a, _consts[140]))
	if base.F64_eq(e1, float64(0)) != 0 {
		goto q
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[138]))
	cU = gc << 3
	if cU == gb {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cV+a7, cV+base.I32_trunc_sat_f64_u(e1), cU)
q:
	*(*int64)(unsafe.Add(a, _consts[141])) = 195
	gd = 0
	*(*float64)(unsafe.Add(a, _consts[140])) = base.F64_convert_i32_u(a7)
	*(*int32)(unsafe.Add(a, _consts[139])) = g
ak:
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(b))) = ff
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[138]))
	e2 = *(*float64)(unsafe.Add(a, _consts[140]))
	cW = base.I32_trunc_sat_f64_u(e2)
	cX = gf<<3 + cW
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto as
	}
	cZ = cY
at:
	c0 = d + cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = a3
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[138]))
	c1 = gh + 1
	*(*int32)(unsafe.Add(a, _consts[138])) = c1
	c2 = cW
	a8 = c1
	bL = e2
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(ac+c2+4)))
	c3 = a9 + 1
	if 1114110 < a9 {
		goto au
	}
	if a4 < c+e {
		a3 = c3
		ac = ac + 8
		a4 = a4 + 1
		cN = a8
		bK = bL
		goto ai
	}
au:
	if 1114110 < a9 {
		I = a8
		e5 = bL
		goto av
	}
	c4 = c3
ah:
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[138]))
	c5 = (gj + 1) << 3
	ba = *(*int32)(unsafe.Add(a, _consts[139]))
	if c5 <= ba {
		goto aw
	}
	if ba != 0 {
		goto ax
	}
	R = float64(4096)
ay:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto r
	}
	c6 = base.I32_trunc_sat_f64_s(R)
az:
	h = c6
aA:
	if h < c5 {
		h = h << 1
		goto aA
	}
	if uint32(h) < 8193 {
		goto aB
	}
	gl = Fn3696(m, h, 0)
	a = m.M
	H = gl
d:
	c8 = 2147483647
	if uint32(H) < uint32(c8) {
		goto aC
	}
	bc = c8
aD:
	e3 = *(*float64)(unsafe.Add(a, _consts[140]))
	if base.F64_eq(e3, float64(0)) != 0 {
		goto s
	}
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[138]))
	c9 = gv << 3
	if c9 == gu {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, da+bc, da+base.I32_trunc_sat_f64_u(e3), c9)
s:
	*(*int64)(unsafe.Add(a, _consts[141])) = 195
	gw = 0
	*(*float64)(unsafe.Add(a, _consts[140])) = base.F64_convert_i32_u(bc)
	*(*int32)(unsafe.Add(a, _consts[139])) = h
aw:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[138]))
	e4 = *(*float64)(unsafe.Add(a, _consts[140]))
	db = gy<<3 + base.I32_trunc_sat_f64_u(e4)
	dc = 2147483647
	if uint32(db) < uint32(dc) {
		goto aE
	}
	dd = dc
aF:
	de = d + dd
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(de))) = c4
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[138]))
	df = gA + 1
	*(*int32)(unsafe.Add(a, _consts[138])) = df
	I = df
	e5 = e4
av:
	if ab < 1 {
		dx = 0
		goto aG
	}
	bd = 0
	af = d + C<<3
	be = C + 1
	bM = e5
	dg = I
aH:
	dh = base.I32_trunc_sat_f64_u(bM)
	di = *(*int32)(unsafe.Add(a, uint32(af+dh)))
	if di <= bd {
		dv = dh
		bN = bM
		bi = dg
		goto aI
	}
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[138]))
	dj = (gC + 1) << 3
	bf = *(*int32)(unsafe.Add(a, _consts[139]))
	if dj <= bf {
		goto aJ
	}
	if bf != 0 {
		goto aK
	}
	S = float64(4096)
aL:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto t
	}
	dk = base.I32_trunc_sat_f64_s(S)
aM:
	i = dk
aN:
	if i < dj {
		i = i << 1
		goto aN
	}
	if uint32(i) < 8193 {
		goto aO
	}
	gE = Fn3696(m, i, 0)
	a = m.M
	J = gE
e:
	dm = 2147483647
	if uint32(J) < uint32(dm) {
		goto aP
	}
	bh = dm
aQ:
	e6 = *(*float64)(unsafe.Add(a, _consts[140]))
	if base.F64_eq(e6, float64(0)) != 0 {
		goto u
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[138]))
	dn = gN << 3
	if dn == gM {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, do+bh, do+base.I32_trunc_sat_f64_u(e6), dn)
u:
	*(*int64)(unsafe.Add(a, _consts[141])) = 195
	gO = 0
	*(*float64)(unsafe.Add(a, _consts[140])) = base.F64_convert_i32_u(bh)
	*(*int32)(unsafe.Add(a, _consts[139])) = i
aJ:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[138]))
	e7 = *(*float64)(unsafe.Add(a, _consts[140]))
	dp = base.I32_trunc_sat_f64_u(e7)
	dq = gQ<<3 + dp
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto aR
	}
	ds = dr
aS:
	dt = d + ds
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = di + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = bd
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[138]))
	du = gS + 1
	*(*int32)(unsafe.Add(a, _consts[138])) = du
	dv = dp
	bN = e7
	bi = du
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(af+dv+4)))
	dw = bj + 1
	if 1114110 < bj {
		goto aT
	}
	if be < ab+C {
		bd = dw
		af = af + 8
		be = be + 1
		bM = bN
		dg = bi
		goto aH
	}
aT:
	if 1114110 < bj {
		aw = bN
		k = bi
		goto aU
	}
	dx = dw
aG:
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[138]))
	dy = (gU + 1) << 3
	bk = *(*int32)(unsafe.Add(a, _consts[139]))
	if dy <= bk {
		goto aV
	}
	if bk != 0 {
		goto aW
	}
	T = float64(4096)
aX:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto v
	}
	dz = base.I32_trunc_sat_f64_s(T)
aY:
	j = dz
aZ:
	if j < dy {
		j = j << 1
		goto aZ
	}
	if uint32(j) < 8193 {
		goto a0
	}
	gW = Fn3696(m, j, 0)
	a = m.M
	K = gW
f:
	dB = 2147483647
	if uint32(K) < uint32(dB) {
		goto a1
	}
	bm = dB
a2:
	e8 = *(*float64)(unsafe.Add(a, _consts[140]))
	if base.F64_eq(e8, float64(0)) != 0 {
		goto w
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[138]))
	dC = g5 << 3
	if dC == g4 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dD+bm, dD+base.I32_trunc_sat_f64_u(e8), dC)
w:
	*(*int64)(unsafe.Add(a, _consts[141])) = 195
	g6 = 0
	*(*float64)(unsafe.Add(a, _consts[140])) = base.F64_convert_i32_u(bm)
	*(*int32)(unsafe.Add(a, _consts[139])) = j
aV:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(b))) = fi
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[138]))
	e9 = *(*float64)(unsafe.Add(a, _consts[140]))
	dE = g8<<3 + base.I32_trunc_sat_f64_u(e9)
	dF = 2147483647
	if uint32(dE) < uint32(dF) {
		goto a3
	}
	dG = dF
a4:
	dH = d + dG
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(dH))) = dx
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[138]))
	dI = ha + 1
	*(*int32)(unsafe.Add(a, _consts[138])) = dI
	aw = e9
	k = dI
aU:
	if 1 <= ab {
		goto a5
	}
	z = aw
	v = k
g:
	if e < 1 {
		az = z
		aq = v
		goto h
	}
	d5 = k - I
	if d5 < 1 {
		az = z
		aq = v
		goto h
	}
	d6 = 0
	bu = d6
	bv = d6
	bP = z
	d7 = v
a6:
	d8 = d + base.I32_trunc_sat_f64_u(bP)
	d9 = 3
	ea = d8 + (bu+c)<<(uint(d9)%32)
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = d8 + (bv+I)<<(uint(d9)%32)
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ed < eb {
		goto a7
	}
	bw = ed
a8:
	am = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	hu = base.B2i32(am < an)
	if am < an {
		goto a9
	}
	bx = an
ba:
	if bx < bw {
		ay = bP
		ap = d7
		goto bb
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[138]))
	ee = (hw + 1) << 3
	by = *(*int32)(unsafe.Add(a, _consts[139]))
	if ee <= by {
		goto bc
	}
	if by != 0 {
		goto bd
	}
	V = float64(4096)
be:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto x
	}
	ef = base.I32_trunc_sat_f64_s(V)
bf:
	n = ef
bg:
	if n < ee {
		n = n << 1
		goto bg
	}
	if uint32(n) < 8193 {
		goto bh
	}
	hy = Fn3696(m, n, 0)
	a = m.M
	N = hy
i:
	eh = 2147483647
	if uint32(N) < uint32(eh) {
		goto bi
	}
	bA = eh
bj:
	fc = *(*float64)(unsafe.Add(a, _consts[140]))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto y
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[138]))
	ei = hH << 3
	if ei == hG {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ej+bA, ej+base.I32_trunc_sat_f64_u(fc), ei)
y:
	*(*int64)(unsafe.Add(a, _consts[141])) = 195
	hI = 0
	*(*float64)(unsafe.Add(a, _consts[140])) = base.F64_convert_i32_u(bA)
	*(*int32)(unsafe.Add(a, _consts[139])) = n
bc:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[138]))
	fd = *(*float64)(unsafe.Add(a, _consts[140]))
	ek = hK<<3 + base.I32_trunc_sat_f64_u(fd)
	el = 2147483647
	if uint32(ek) < uint32(el) {
		goto bk
	}
	em = el
bl:
	en = d + em
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(en))) = bw
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[138]))
	eo = hM + 1
	*(*int32)(unsafe.Add(a, _consts[138])) = eo
	ay = fd
	ap = eo
bb:
	ep = bu + hu
	if e <= ep {
		az = ay
		aq = ap
		goto h
	}
	eq = bv + base.B2i32(an <= am)
	if eq < d5 {
		bu = ep
		bv = eq
		bP = ay
		d7 = ap
		goto a6
	}
	az = ay
	aq = ap
h:
	ar = aq - k
	er = ar << 3
	if er == 0 {
		goto bm
	}
	es = d + base.I32_trunc_sat_f64_u(az)
	et = 3
	base.MemoryCopy(m, es+c<<(uint(et)%32), es+k<<(uint(et)%32), er)
bm:
	bB = ar + c
	*(*int32)(unsafe.Add(a, _consts[138])) = bB
	if ar < 2 {
		goto bn
	}
	hN = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	hY = *(*float64)(unsafe.Add(a, _consts[140]))
	bD = base.I32_trunc_sat_f64_u(hY)
	eu = bC + bD
	x = c + 1
bo:
	bE = x << 3
	ev = eu + bE
	hO = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if x <= c {
		bF = bE
		goto z
	}
	O = bE
	ex = x + -1
bp:
	ey = eu + O
	ez = *(*int32)(unsafe.Add(a, uint32(ey+-8)))
	if ez <= ew {
		bF = O
		goto z
	}
	eA = bD + O
	eB = 2147483647
	if uint32(eA) < uint32(eB) {
		goto bq
	}
	eC = eB
br:
	eD = bC + eC
	hP = *(*int32)(unsafe.Add(a, uint32(ey+-4)))
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(eD))) = ez
	eE = O + -8
	eF = ex + -1
	if c <= eF {
		O = eE
		ex = eF
		goto bp
	}
	bF = eE
z:
	eG = bF + bD
	eH = 2147483647
	if uint32(eG) < uint32(eH) {
		goto bs
	}
	eI = eH
bt:
	eJ = bC + eI
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = hO
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ew
	eK = x + 1
	if eK < x {
		goto bu
	}
	bG = eK
bv:
	if bG < bB {
		x = bG
		goto bo
	}
bn:
	if ar < 1 {
		bJ = c
		goto bw
	}
	hQ = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	hZ = *(*float64)(unsafe.Add(a, _consts[140]))
	at = base.I32_trunc_sat_f64_u(hZ)
	eL = as + at
	au = as + (at + c<<3)
	y = c
	eM = c
bx:
	bH = y << 3
	bI = *(*int32)(unsafe.Add(a, uint32(au+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(au)))
	if y <= c {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eL+bH+-4)))
	if eO+1 < eN {
		goto A
	}
	if bI <= eO {
		av = y
		goto B
	}
	eP = bH + -8
	hR = *(*int32)(unsafe.Add(a, uint32(eL+eP)))
	eQ = eP + at
	eR = 2147483647
	if uint32(eQ) < uint32(eR) {
		goto by
	}
	eS = eR
bz:
	eT = as + eS
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(eT))) = hR
	av = y
B:
	eY = eM + 1
	if eY < bB {
		au = au + 8
		y = av
		eM = eY
		goto bx
	}
	bJ = av
bw:
	*(*int32)(unsafe.Add(a, _consts[138])) = bJ
	eZ = bJ - c
Y:
	m.G0 = b + 16
	return eZ
m:
	ft = Fn3683(m, P)
	a = m.M
	ci = ft
	goto R
P:
	P = base.F64_convert_i32_s(aU)
	goto Q
T:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[144]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[2]))))
	aV = cj * 12
	o = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	fv = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	if uint32(fv) <= uint32(o) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3]))) = o + Y
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[5]))
	fy = 254
	*(*uint8)(unsafe.Add(a, uint32(fx+int32(uint32(o)>>4)))) = uint8(fy)
	if Y == fw {
		B = o
		goto a
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fA+o, fz, Y)
	B = o
	goto a
bA:
	fB = Fn3696(m, Y, 0)
	a = m.M
	B = fB
	goto a
U:
	aW = B
	goto V
W:
	cp = cn
	goto X
aa:
	cy = cw
	goto ab
ad:
	cB = -1
	if E == cB {
		F = Z
		p = cB
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn1609(m, D, 1)
	a = m.M
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[138]))
	hV = *(*float64)(unsafe.Add(a, _consts[140]))
	cC = fQ<<3 + base.I32_trunc_sat_f64_u(hV)
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bB
	}
	cE = cD
bC:
	cF = cv + cE
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = fO + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = E
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[138]))
	cG = fS + 1
	*(*int32)(unsafe.Add(a, _consts[138])) = cG
	F = cG
	p = -1
	goto b
ae:
	fN = *(*int32)(unsafe.Add(a, uint32(aa)))
	F = Z
	p = fN
	goto b
bB:
	cE = cC
	goto bC
af:
	cK = cI
	goto ag
p:
	f2 = Fn3683(m, Q)
	a = m.M
	cR = f2
	goto an
al:
	Q = base.F64_convert_i32_s(a5)
	goto am
ap:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[144]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[2]))))
	a6 = cS * 12
	q = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	if uint32(f4) <= uint32(q) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3]))) = q + ad
	f5 = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[5]))
	f7 = 254
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(q)>>4)))) = uint8(f7)
	if ad == f5 {
		G = q
		goto c
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, f9+q, f8, ad)
	G = q
	goto c
bD:
	ga = Fn3696(m, ad, 0)
	a = m.M
	G = ga
	goto c
aq:
	a7 = G
	goto ar
as:
	cZ = cX
	goto at
r:
	gk = Fn3683(m, R)
	a = m.M
	c6 = gk
	goto az
ax:
	R = base.F64_convert_i32_s(ba)
	goto ay
aB:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[144]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[2]))))
	bb = c7 * 12
	r = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	gm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	if uint32(gm) <= uint32(r) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3]))) = r + ae
	gn = 0
	gp = *(*int32)(unsafe.Add(a, _consts[5]))
	gq = 254
	*(*uint8)(unsafe.Add(a, uint32(gp+int32(uint32(r)>>4)))) = uint8(gq)
	if ae == gn {
		H = r
		goto d
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gs+r, gr, ae)
	H = r
	goto d
bE:
	gt = Fn3696(m, ae, 0)
	a = m.M
	H = gt
	goto d
aC:
	bc = H
	goto aD
aE:
	dd = db
	goto aF
t:
	gD = Fn3683(m, S)
	a = m.M
	dk = gD
	goto aM
aK:
	S = base.F64_convert_i32_s(bf)
	goto aL
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[144]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(dl<<1)+uint32(_consts[2]))))
	bg = dl * 12
	s = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	gF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	if uint32(gF) <= uint32(s) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3]))) = s + ag
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[5]))
	gI = 254
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(s)>>4)))) = uint8(gI)
	if ag == gG {
		J = s
		goto e
	}
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gK+s, gJ, ag)
	J = s
	goto e
bF:
	gL = Fn3696(m, ag, 0)
	a = m.M
	J = gL
	goto e
aP:
	bh = J
	goto aQ
aR:
	ds = dq
	goto aS
v:
	gV = Fn3683(m, T)
	a = m.M
	dz = gV
	goto aY
aW:
	T = base.F64_convert_i32_s(bk)
	goto aX
a0:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[144]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1)+uint32(_consts[2]))))
	bl = dA * 12
	t = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3])))
	gX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if uint32(gX) <= uint32(t) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3]))) = t + ah
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[5]))
	g0 = 254
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(t)>>4)))) = uint8(g0)
	if ah == gY {
		K = t
		goto f
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g2+t, g1, ah)
	K = t
	goto f
bG:
	g3 = Fn3696(m, ah, 0)
	a = m.M
	K = g3
	goto f
a1:
	bm = K
	goto a2
a3:
	dG = dE
	goto a4
a5:
	dJ = I - a2
	if !(1 <= dJ) {
		z = aw
		v = k
		goto g
	}
	dK = 0
	bn = dK
	bo = dK
	bO = aw
	dL = k
bH:
	dM = d + base.I32_trunc_sat_f64_u(bO)
	dN = 3
	dO = dM + (bn+C)<<(uint(dN)%32)
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = dM + (bo+a2)<<(uint(dN)%32)
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if dR < dP {
		goto bI
	}
	bp = dR
bJ:
	ai = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	hb = base.B2i32(ai < aj)
	if ai < aj {
		goto bK
	}
	bq = aj
bL:
	if bq < bp {
		ax = bO
		al = dL
		goto bM
	}
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[138]))
	dS = (hd + 1) << 3
	br = *(*int32)(unsafe.Add(a, _consts[139]))
	if dS <= br {
		goto bN
	}
	if br != 0 {
		goto bO
	}
	U = float64(4096)
bP:
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto C
	}
	dT = base.I32_trunc_sat_f64_s(U)
bQ:
	l = dT
bR:
	if l < dS {
		l = l << 1
		goto bR
	}
	if uint32(l) < 8193 {
		goto bS
	}
	hf = Fn3696(m, l, 0)
	a = m.M
	L = hf
j:
	dV = 2147483647
	if uint32(L) < uint32(dV) {
		goto bT
	}
	bt = dV
bU:
	fa = *(*float64)(unsafe.Add(a, _consts[140]))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto D
	}
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[138]))
	dW = ho << 3
	if dW == hn {
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dX+bt, dX+base.I32_trunc_sat_f64_u(fa), dW)
D:
	*(*int64)(unsafe.Add(a, _consts[141])) = 195
	hp = 0
	*(*float64)(unsafe.Add(a, _consts[140])) = base.F64_convert_i32_u(bt)
	*(*int32)(unsafe.Add(a, _consts[139])) = l
bN:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(b))) = fj
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[138]))
	fb = *(*float64)(unsafe.Add(a, _consts[140]))
	dY = hr<<3 + base.I32_trunc_sat_f64_u(fb)
	dZ = 2147483647
	if uint32(dY) < uint32(dZ) {
		goto bV
	}
	d0 = dZ
bW:
	d1 = d + d0
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(d1))) = bp
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[138]))
	d2 = ht + 1
	*(*int32)(unsafe.Add(a, _consts[138])) = d2
	ax = fb
	al = d2
bM:
	d3 = bn + hb
	if ab <= d3 {
		z = ax
		v = al
		goto g
	}
	d4 = bo + base.B2i32(aj <= ai)
	if d4 < dJ {
		bn = d3
		bo = d4
		bO = ax
		dL = al
		goto bH
	}
	z = ax
	v = al
	goto g
bI:
	bp = dP
	goto bJ
bK:
	bq = ai
	goto bL
C:
	he = Fn3683(m, U)
	a = m.M
	dT = he
	goto bQ
bO:
	U = base.F64_convert_i32_s(br)
	goto bP
bS:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[144]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[2]))))
	bs = dU * 12
	u = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3])))
	hg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	if uint32(hg) <= uint32(u) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3]))) = u + ak
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[5]))
	hj = 254
	*(*uint8)(unsafe.Add(a, uint32(hi+int32(uint32(u)>>4)))) = uint8(hj)
	if ak == hh {
		L = u
		goto j
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hl+u, hk, ak)
	L = u
	goto j
bX:
	hm = Fn3696(m, ak, 0)
	a = m.M
	L = hm
	goto j
bT:
	bt = L
	goto bU
bV:
	d0 = dY
	goto bW
a7:
	bw = eb
	goto a8
a9:
	bx = am
	goto ba
x:
	hx = Fn3683(m, V)
	a = m.M
	ef = hx
	goto bf
bd:
	V = base.F64_convert_i32_s(by)
	goto be
bh:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[144]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(eg<<1)+uint32(_consts[2]))))
	bz = eg * 12
	w = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3])))
	hz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4])))
	if uint32(hz) <= uint32(w) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3]))) = w + ao
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[5]))
	hC = 254
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(w)>>4)))) = uint8(hC)
	if ao == hA {
		N = w
		goto i
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hE+w, hD, ao)
	N = w
	goto i
bY:
	hF = Fn3696(m, ao, 0)
	a = m.M
	N = hF
	goto i
bi:
	bA = N
	goto bj
bk:
	em = ek
	goto bl
bq:
	eC = eA
	goto br
bs:
	eI = eG
	goto bt
bu:
	bG = 2147483647
	goto bv
A:
	eU = bH + at
	eV = 2147483647
	if uint32(eU) < uint32(eV) {
		goto bZ
	}
	eW = eV
b0:
	eX = as + eW
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(eX))) = eN
	av = y + 1
	goto B
by:
	eS = eQ
	goto bz
bZ:
	eW = eU
	goto b0
}

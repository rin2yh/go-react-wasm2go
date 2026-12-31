package p17

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p16"
	"math"
	"unsafe"
)

func Fn82(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, f, I, J, K, e, L, o, p, q, g, N, h int32
	var i, O, P, c, Q, r, R, S, T, U int32
	var d, V, s, W, X, j, Y, Z, k, aa, ab, t, ac, ad, ae, af int64
	var u, l, ag, v, ah, w, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, x int64
	var y, z, A, B, n, C, at, D, E, au, av float64
	F = m.G0
	b = F - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+208)) < 131073 {
		goto d
	}
	Fn465(m, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if V&4294967167 != 67 {
		goto g
	}
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(s+-1) {
		goto h
	}
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
i:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Q + l1
	au = *(*float64)(unsafe.Add(a, uint32(r)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = au
	v = int64(*(*uint8)(unsafe.Add(a, uint32(r)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn2092(m, b+144, b+80, 76336, 1080792)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = av
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	Fn2092(m, b+160, b+64, 76208, 1080864)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1298(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto j
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
k:
	m.G0 = b + 2256
	return
a:
	return
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	Fn2092(m, b+144, b+112, 76752, 1080720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l5))) = C
	if k&4294967167 == 67 {
		goto l
	}
	l = 0
	E = float64(0)
m:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	goto i
h:
	if s == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	f = b + 128
	j = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if j != 1 {
		goto n
	}
	A = *(*float64)(unsafe.Add(a, uint32(f)))
	B = float64(0)
	e = base.F64_gt(A, B) | base.F64_lt(A, B)
c:
	if e == 0 {
		goto f
	}
	goto e
n:
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	if j&-129 == 67 {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(n))))
		e = base.B2i32(K != I)
		goto c
	}
	if j == 4 {
		e = base.F64_ne(n, float64(0))
		goto c
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(n) != 0)
	goto c
l:
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	o = b + 96
	p = 76768
	q = 15
	t = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if t&-129 == 67 {
		goto o
	}
	c = 0
b:
	if c != 0 {
		goto p
	}
	D = float64(0)
q:
	if c != 0 {
		goto r
	}
	u = 195
s:
	l = u
	E = D
	goto m
o:
	at = *(*float64)(unsafe.Add(a, uint32(o)))
	g = base.I32_trunc_sat_f64_u(at)
	if p == g {
		c = 1
		goto b
	}
	N = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + g
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != q {
		goto t
	}
	if t == 195 {
		goto u
	}
	P = Fn2073(m, p, g, q)
	a = m.M
	c = P
	goto b
t:
	c = N
	goto b
u:
	ac = *(*int64)(unsafe.Add(a, uint32(i+4)))
	ad = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	ae = *(*int64)(unsafe.Add(a, uint32(i+11)))
	af = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	c = base.B2i32(ac == ad) & base.B2i32(ae == af)
	goto b
p:
	D = C
	goto q
r:
	u = k
	goto s
j:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto k
}
func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bL, b, bM, bN, q, bO, bP, bQ, bR, Y, Z, F, G, bS, bT, bU int32
	var u, bV, bW, bX, bY, bZ, H, b0, b1, b2, v, aa, ab, ac, I, w int32
	var b3, b4, b5, s, x, ad, b6, ae, b7, J, af, ag, b8, b9, ah, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, f, ai, j, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, aj, ak, cA, cB int32
	var cC, cD, k, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, al, cY, am, an, cZ, c0, c1, c2, c3 int32
	var ao, d, c4, c5, ap, l, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, aq, dn, do, dp, dq, dr, ar, K, ds int32
	var dt, du, dv, L, dw, dx, dy, n, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var as, dX, at, au, dY, dZ, d0, o, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, N, av, ei, ej, ek, el, em int32
	var en, eo, aw, ep, ax, ay, eq, er int32
	var c, az, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, O, eD, eE int64
	var eF, eG, eH, eI, eJ, eK, aA, eL, eM, P, aB, aC, aD, aE, aF, aG int64
	var aH, y, aI, p, aJ, aK, aL, eN, aM, aN, e, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, aO, aP, eY, eZ, e0, e1, aQ, aR, e2, e3, e4 int64
	var e5, e6, e7, e8, e9, aS, fa, fb, fc, fd, Q, aT, aU, z, aV, aW int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, aX, aY, g, aZ, a0, a1, a2 int64
	var fn, fo, a3, fp, fq, fr, fs, a4, a5, ft, fu, fv, fw, a6, fx, fy int64
	var a7, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, a8, a9, ba int64
	var f1, f2, f3, bb, A, bc, f4, f5, f6, f7, f8, f9, ga, B, bd, be int64
	var bf, gb, gc, gd, R, ge, gf, gg, gh, gi, gj, gk, gl, gm, bg, gn int64
	var gp, gq, gr, gs, bh, C, gt, gu, gv, gw, gx, bi, gy, gz, gA, gB int64
	var gC, bj, bk, bl, bm, h, bn, bo, S, gD, gE, bp, gF, gG, D, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int64
	var he, hf, hg, bq, hh, hi, br int64
	var hj, T, bs, bt, bu, U, bv, bw, bx, by, V, i, bz, E, bA, bB float64
	var bC, hk, bD, hl, t, bE, W, hm, hn, bF, r, ho, hp, bG, bH, hq float64
	var hr, bI, bJ, hs, ht, X, hu, bK, hv, hw float64
	_ = dt
	bL = m.G0
	b = bL - 4336
	m.G0 = b
	if 33030144 <= uint32(b+2256) {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bM-(b+2256)) < 131073 {
		goto m
	}
	Fn465(m, b+2256)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
m:
	c = 0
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
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	q = base.I32_wrap_i64(az)
	switch q + -13 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if q == 81 {
		goto F
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ex
	Fn2092(m, b+4320, b+1520, 88160, 1091160)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
c:
	hj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if eA != 1 {
		goto n
	}
	if base.F64_ne(hj, float64(0)) != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = Y + l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+96)))
	T = *(*float64)(unsafe.Add(a, uint32(Z)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.I64_extend_i32_u(F) & 255
	if 1 < uint32((F+-1)&255) {
		goto G
	}
	bs = float64(0)
	if base.F64_gt(T, bs)|base.F64_lt(T, bs) == 1 {
		goto o
	}
b:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 4336
	return
a:
	return
E:
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ev
	Fn1044(m, b+4320, b+1552)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto c
D:
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = et
	Fn1061(m, b+4320, b+1536)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
F:
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ez
	Fn727(m, b+4320, b+1568)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto c
n:
	switch q + -13 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if q == 81 {
		goto J
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eV
	Fn2092(m, b+4320, b+1200, 88160, 1091376)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
d:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 4656722014701092864
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bz
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aO
	if aO != aP {
		goto K
	}
	if base.F64_gt(bz, float64(2048)) != 0 {
		goto p
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = t
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	d = ao + l1
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a6
	bE = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bE
	if a6 != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(bE))))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(c4)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = t
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	a7 = base.I64_extend_i32_u(ap)
	W = *(*float64)(unsafe.Add(a, uint32(d)+120))
	if a7&127 != 67 {
		goto q
	}
	l = base.I32_trunc_sat_f64_u(W)
	c6 = *(*int32)(unsafe.Add(a, _consts[8]))
	if c6 != l {
		goto O
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = c7
O:
	c8 = *(*int32)(unsafe.Add(a, _consts[10]))
	if c8 != l {
		goto P
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = c9
P:
	da = *(*int32)(unsafe.Add(a, _consts[12]))
	if da != l {
		goto Q
	}
	db = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = db
Q:
	dc = *(*int32)(unsafe.Add(a, _consts[14]))
	if dc != l {
		goto R
	}
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dd
R:
	de = *(*int32)(unsafe.Add(a, _consts[16]))
	if de != l {
		goto S
	}
	df = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = df
S:
	dg = *(*int32)(unsafe.Add(a, _consts[18]))
	if dg != l {
		goto T
	}
	dh = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = dh
T:
	di = *(*int32)(unsafe.Add(a, _consts[20]))
	if di != l {
		goto U
	}
	dj = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dj
U:
	dk = *(*int32)(unsafe.Add(a, _consts[22]))
	if dk != l {
		goto q
	}
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dl
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a7 & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = W
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if fz == 1 {
		aq = b + 2208
		goto V
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fB
	Fn773(m, b+4320, b+1136)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aq = b + 4320
V:
	hm = *(*float64)(unsafe.Add(a, uint32(aq)))
	if ap&255 == 1 {
		bF = W
		goto W
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fD
	Fn773(m, b+4304, b+1120)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	hn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	bF = hn
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	r = base.F64_sub(hm, bF)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = r
	switch q + -13 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	if q == 81 {
		goto Z
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fL
	Fn2092(m, b+4320, b+1056, 88160, 1091664)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fN
e:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if fS != 1 {
		goto r
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if fT != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 2
	ho = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	hp = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	ar = base.F64_lt(ho, hp)
	if ar != 0 {
		goto aa
	}
	bG = float64(0)
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = bG
	if ar == 0 {
		goto s
	}
ac:
	if base.F64_ne(r, float64(0)) != 0 {
		goto ad
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f0
	Fn2092(m, b+2160, b+656, 88192, 1091736)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a9
	hr = *(*float64)(unsafe.Add(a, uint32(d)+136))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hr
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f3
	Fn1291(m, b+2192, b+640, b+624, b+608)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
ae:
	bl = 4678818899884507136
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bl
	bm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bm
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = h
	bn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bn
	bo = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bo
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	Fn1130(m, b+4320, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gE
	ht = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = ht
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(bp)
	if uint32(base.I32_wrap_i64(bp)) < 3 {
		goto f
	}
	dW = 0
	as = *(*int32)(unsafe.Add(a, _consts[24]))
	if as == dW {
		goto f
	}
	if uint32(l1) < uint32(as) {
		goto af
	}
	dX = *(*int32)(unsafe.Add(a, _consts[25]))
	at = int32(uint32(l1) >> 5)
	au = dX + at&134217472 + at&224
	gF = *(*int64)(unsafe.Add(a, uint32(au)))
	gG = *(*int64)(unsafe.Add(a, uint32(au)+16))
	if gF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gG^-1) == 0 {
		goto f
	}
af:
	dY = *(*int32)(unsafe.Add(a, _consts[26]))
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(dY+int32(uint32(l1)>>9)))) = uint8(dZ)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = t
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(d0)
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = 0
	X = float64(0)
	D = S
ag:
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gH
	hu = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = t
	if D&127 != 67 {
		goto t
	}
	o = base.I32_trunc_sat_f64_u(X)
	d1 = *(*int32)(unsafe.Add(a, _consts[8]))
	if d1 != o {
		goto ah
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = d2
ah:
	d3 = *(*int32)(unsafe.Add(a, _consts[10]))
	if d3 != o {
		goto ai
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = d4
ai:
	d5 = *(*int32)(unsafe.Add(a, _consts[12]))
	if d5 != o {
		goto aj
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = d6
aj:
	d7 = *(*int32)(unsafe.Add(a, _consts[14]))
	if d7 != o {
		goto ak
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = d8
ak:
	d9 = *(*int32)(unsafe.Add(a, _consts[16]))
	if d9 != o {
		goto al
	}
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ea
al:
	eb = *(*int32)(unsafe.Add(a, _consts[18]))
	if eb != o {
		goto am
	}
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = ec
am:
	ed = *(*int32)(unsafe.Add(a, _consts[20]))
	if ed != o {
		goto an
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ee
an:
	ef = *(*int32)(unsafe.Add(a, _consts[22]))
	if ef != o {
		goto t
	}
	eg = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = eg
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = X
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gL = *(*int64)(unsafe.Add(a, uint32(l3)))
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gK
	Fn1296(m, b+4320, b+512, b+496, b+480)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	bK = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = base.I64_extend_i32_u(N) & 255
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch av + -13 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	if av == 81 {
		goto aq
	}
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gW
	Fn2092(m, b+4320, b+416, 88160, 1091880)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gY
g:
	if N&127 != 67 {
		goto ar
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if g3&4294967167 != 67 {
		goto h
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g7
	Fn2068(m, b+4320, b+368, b+352)
	a = m.M
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g9
u:
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = hw
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(bq)
	if uint32(base.I32_wrap_i64(bq)) < 3 {
		goto b
	}
	eo = 0
	aw = *(*int32)(unsafe.Add(a, _consts[24]))
	if aw == eo {
		goto v
	}
	if uint32(l1) < uint32(aw) {
		goto as
	}
	ep = *(*int32)(unsafe.Add(a, _consts[25]))
	ax = int32(uint32(l1) >> 5)
	ay = ep + ax&134217472 + ax&224
	hh = *(*int64)(unsafe.Add(a, uint32(ay)))
	hi = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	if hh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(hi^-1) == 0 {
		goto v
	}
as:
	eq = *(*int32)(unsafe.Add(a, _consts[26]))
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(l1)>>9)))) = uint8(er)
v:
	goto b
o:
	if q != 81 {
		goto at
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eE
	Fn726(m, b+2240, b+1472)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
au:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if bX != 13 {
		goto av
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eI
	Fn1062(m, b+2224, b+1440)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
aw:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(aA+-1) {
		goto ax
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto w
	}
	goto b
G:
	if F&255 == 0 {
		goto b
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eC
	G = b + 1504
	O = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if O != 1 {
		goto ay
	}
	bt = *(*float64)(unsafe.Add(a, uint32(G)))
	bu = float64(0)
	u = base.F64_gt(bt, bu) | base.F64_lt(bt, bu)
i:
	if u == 0 {
		goto b
	}
	goto o
ay:
	U = *(*float64)(unsafe.Add(a, uint32(G)))
	if O&-129 == 67 {
		bS = 0
		bT = *(*int32)(unsafe.Add(a, _consts[0]))
		bU = *(*int32)(unsafe.Add(a, uint32(bT+base.I32_trunc_sat_f64_u(U))))
		u = base.B2i32(bU != bS)
		goto i
	}
	if O == 4 {
		u = base.F64_ne(U, float64(0))
		goto i
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(U) != 0)
	goto i
at:
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eG
	Fn2092(m, b+2240, b+1488, 88176, 1091232)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto au
av:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eK
	Fn2092(m, b+2224, b+1456, 77840, 1091304)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto aw
w:
	aa = 72
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[28]))))
	I = ab * 12
	w = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29])))
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30])))
	if uint32(b3) <= uint32(w) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29]))) = w + ac
	b4 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(w)>>4)))) = uint8(aa)
	s = w
aA:
	x = Y + s
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aB = 4648594424748572672
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aB
	ad = b + 1408
	i = *(*float64)(unsafe.Add(a, uint32(ad)))
	aD = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto j
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aB
	}
	aF = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aF) {
		goto aC
	}
	aG = aF
aD:
	y = aG
x:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = b9 + s
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	if y == 0 {
		goto aE
	}
	aI = y
aF:
	*(*int64)(unsafe.Add(a, uint32(ah+b8)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = p
	aJ = 4648594424748572672
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(s)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aL
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eN
	Fn232(m, b+4320, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aN
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	Fn742(m, b+1888, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eP
	Fn1981(m, b+1264)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if aA == 0 {
		goto b
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eM
	H = b + 1424
	P = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if P != 1 {
		goto aG
	}
	bx = *(*float64)(unsafe.Add(a, uint32(H)))
	by = float64(0)
	v = base.F64_gt(bx, by) | base.F64_lt(bx, by)
k:
	if v == 0 {
		goto b
	}
	goto w
aG:
	V = *(*float64)(unsafe.Add(a, uint32(H)))
	if P&-129 == 67 {
		b0 = 0
		b1 = *(*int32)(unsafe.Add(a, _consts[0]))
		b2 = *(*int32)(unsafe.Add(a, uint32(b1+base.I32_trunc_sat_f64_u(V))))
		v = base.B2i32(b2 != b0)
		goto k
	}
	if P == 4 {
		v = base.F64_ne(V, float64(0))
		goto k
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(V) != 0)
	goto k
az:
	b5 = Fn1985(m, ac, aa)
	a = m.M
	s = b5
	goto aA
j:
	y = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto x
aB:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aH
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
aH:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	ag = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aI:
	y = base.I64_extend_i32_u(ag) | -2212217395085312
	goto x
aC:
	aG = 9221120237041090560
	goto aD
y:
	b6 = 0
	ae = Fn1963(m, b6, 4)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	J = ae + b7
	aH = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(i, float64(0))
	if uint64(aH) < 4294967296 {
		goto aJ
	}
	af = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = af
	ag = ae
	goto aI
aJ:
	af = 1
	goto aK
aE:
	aI = -2243003720663040
	goto aF
I:
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eT
	Fn1044(m, b+4320, b+1232)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto d
H:
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eR
	Fn1061(m, b+4320, b+1216)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto d
J:
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eX
	Fn727(m, b+4320, b+1248)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto d
p:
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	f = cj + l1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	aQ = base.I64_extend_i32_u(ai)
	aR = aQ & 255
	E = *(*float64)(unsafe.Add(a, uint32(f)+120))
	if aQ&127 != 67 {
		goto aL
	}
	j = base.I32_trunc_sat_f64_u(E)
	ck = *(*int32)(unsafe.Add(a, _consts[8]))
	if ck != j {
		goto aM
	}
	cl = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = cl
aM:
	cm = *(*int32)(unsafe.Add(a, _consts[10]))
	if cm != j {
		goto aN
	}
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = cn
aN:
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	if co != j {
		goto aO
	}
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = cp
aO:
	cq = *(*int32)(unsafe.Add(a, _consts[14]))
	if cq != j {
		goto aP
	}
	cr = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = cr
aP:
	cs = *(*int32)(unsafe.Add(a, _consts[16]))
	if cs != j {
		goto aQ
	}
	ct = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ct
aQ:
	cu = *(*int32)(unsafe.Add(a, _consts[18]))
	if cu != j {
		goto aR
	}
	cv = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = cv
aR:
	cw = *(*int32)(unsafe.Add(a, _consts[20]))
	if cw != j {
		goto aS
	}
	cx = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = cx
aS:
	cy = *(*int32)(unsafe.Add(a, _consts[22]))
	if cy != j {
		goto aT
	}
	cz = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cz
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = E
aU:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e5
	ak = Fn2087(m, b+336, b+320)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 2
	if ak == -1 {
		goto aV
	}
	bC = float64(0)
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bC
	if ak != -1 {
		goto z
	}
aX:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e9
	Fn2092(m, b+2192, b+304, 88192, 1091448)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aS
	hk = *(*float64)(unsafe.Add(a, uint32(f)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = hk
	if aS != 81 {
		goto aY
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fb
	Fn726(m, b+2128, b+272)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
aZ:
	bD = *(*float64)(unsafe.Add(a, uint32(f)+120))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	if Q&127 != 67 {
		goto A
	}
	k = base.I32_trunc_sat_f64_u(bD)
	cE = *(*int32)(unsafe.Add(a, _consts[8]))
	if cE != k {
		goto a0
	}
	cF = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = cF
a0:
	cG = *(*int32)(unsafe.Add(a, _consts[10]))
	if cG != k {
		goto a1
	}
	cH = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = cH
a1:
	cI = *(*int32)(unsafe.Add(a, _consts[12]))
	if cI != k {
		goto a2
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = cJ
a2:
	cK = *(*int32)(unsafe.Add(a, _consts[14]))
	if cK != k {
		goto a3
	}
	cL = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = cL
a3:
	cM = *(*int32)(unsafe.Add(a, _consts[16]))
	if cM != k {
		goto a4
	}
	cN = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = cN
a4:
	cO = *(*int32)(unsafe.Add(a, _consts[18]))
	if cO != k {
		goto a5
	}
	cP = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = cP
a5:
	cQ = *(*int32)(unsafe.Add(a, _consts[20]))
	if cQ != k {
		goto a6
	}
	cR = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = cR
a6:
	cS = *(*int32)(unsafe.Add(a, _consts[22]))
	if cS != k {
		goto A
	}
	cT = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cT
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = bD
	aT = 4678818899884507136
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aT
	aU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aU
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = z
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = z
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fg
	Fn1130(m, b+2080, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fj
	Fn1291(m, b+4320, b+176, b+160, b+144)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aX = 4678818899884507136
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aX
	aY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aY
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = g
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aZ
	a0 = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	Fn1130(m, b+4320, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	hl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(f)+136)) = hl
	if uint32(base.I32_wrap_i64(a2)) < 3 {
		goto l
	}
	cX = 0
	al = *(*int32)(unsafe.Add(a, _consts[24]))
	if al == cX {
		goto l
	}
	if uint32(l1) < uint32(al) {
		goto a7
	}
	cY = *(*int32)(unsafe.Add(a, _consts[25]))
	am = int32(uint32(l1) >> 5)
	an = cY + am&134217472 + am&224
	fn = *(*int64)(unsafe.Add(a, uint32(an)))
	fo = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if fn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fo^-1) == 0 {
		goto l
	}
a7:
	cZ = *(*int32)(unsafe.Add(a, _consts[26]))
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(l1)>>9)))) = uint8(c0)
l:
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+128)) = uint8(c1)
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+120)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = a3
z:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fs
	Fn2092(m, b+4320, b+48, 88192, 1091592)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fw
	Fn1291(m, b+4320, b+32, b+16, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
K:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e1
	ch = Fn2087(m, b+1184, b+1168)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != -1 {
		goto L
	}
	goto p
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = E
	if ai&255 != 1 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 2
	bA = float64(0)
	aj = base.F64_gt(E, bA)
	if aj != 0 {
		goto a8
	}
	bB = bA
a9:
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bB
	if aj == 0 {
		goto z
	}
	goto aX
a8:
	bB = float64(1)
	goto a9
aV:
	bC = float64(1)
	goto aW
aY:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fd
	Fn2092(m, b+2128, b+288, 88176, 1091520)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aZ
M:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fy
	Fn1299(m, b+2208, b+1152)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto N
Y:
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fH
	Fn1044(m, b+4320, b+1088)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fJ
	goto e
X:
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fF
	Fn1061(m, b+2224, b+1072)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto e
Z:
	fO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fP
	Fn727(m, b+4320, b+1104)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fR
	goto e
aq:
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g0
	Fn727(m, b+4320, b+464)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g2
	goto g
B:
	Fn1983(m, 42, 73624)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	hq = *(*float64)(unsafe.Add(a, uint32(d)+120))
	X = hq
	D = fY
	goto ag
r:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fX
	K = Fn2087(m, b+1040, b+1024)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 2
	dt = base.B2i32(K == -1)
	if K == -1 {
		goto ba
	}
	bH = float64(0)
bb:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = bH
	if K == -1 {
		goto ac
	}
	goto s
aa:
	bG = float64(1)
	goto ab
ba:
	bH = float64(1)
	goto bb
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = t
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	bI = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(L)
	if L == 0 {
		goto B
	}
	if L != 7 {
		goto bc
	}
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto B
	}
bc:
	bb = az & 4294967295
	if bb != 81 {
		goto bd
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = r
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = A
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = A
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	Fn734(m, b+2144, b+928, b+912, b+896)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
be:
	bJ = *(*float64)(unsafe.Add(a, uint32(d)+120))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if R&127 != 67 {
		goto C
	}
	n = base.I32_trunc_sat_f64_u(bJ)
	dz = *(*int32)(unsafe.Add(a, _consts[8]))
	if dz != n {
		goto bf
	}
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = dA
bf:
	dB = *(*int32)(unsafe.Add(a, _consts[10]))
	if dB != n {
		goto bg
	}
	dC = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dC
bg:
	dD = *(*int32)(unsafe.Add(a, _consts[12]))
	if dD != n {
		goto bh
	}
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dE
bh:
	dF = *(*int32)(unsafe.Add(a, _consts[14]))
	if dF != n {
		goto bi
	}
	dG = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dG
bi:
	dH = *(*int32)(unsafe.Add(a, _consts[16]))
	if dH != n {
		goto bj
	}
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = dI
bj:
	dJ = *(*int32)(unsafe.Add(a, _consts[18]))
	if dJ != n {
		goto bk
	}
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = dK
bk:
	dL = *(*int32)(unsafe.Add(a, _consts[20]))
	if dL != n {
		goto bl
	}
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dM
bl:
	dN = *(*int32)(unsafe.Add(a, _consts[22]))
	if dN != n {
		goto C
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dO
C:
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = R
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = R
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gi
	Fn1296(m, b+4320, b+880, b+864, b+848)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gm
	Fn2092(m, b+2080, b+832, 88192, 1091808)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hs = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = hs
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bg
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gq
	Fn1291(m, b+4320, b+816, b+800, b+784)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if bb != 81 {
		goto bm
	}
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = r
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = C
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	Fn734(m, b+2032, b+704, b+688, b+672)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
bn:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bj
	goto ae
bd:
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ga
	Fn2092(m, b+2096, b+1008, 108440, 1253016)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = r
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = B
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = B
	be = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bf
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = B
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gb
	Fn1298(m, b+2144, b+992, b+976, b+960, b+944)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto be
bm:
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gx
	Fn2092(m, b+2000, b+768, 108440, 1253088)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = r
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bi
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gA
	Fn1291(m, b+2032, b+752, b+736, b+720)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto bn
ap:
	gR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gS
	Fn1044(m, b+4320, b+448)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gU
	goto g
ao:
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gO
	Fn1061(m, b+4320, b+432)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gQ
	goto g
h:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = he
	Fn847(m, b+4320, b+400, b+384)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hg
	goto u
ar:
	if N&255 != 1 {
		goto h
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if ha != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 1
	hv = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_add(bK, hv)
	goto u
}
func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dd, b, de, df, dg, aQ, aR, aS, aT, ad, F, dh, di, dj, x, G int32
	var aU, dk, aV, dl, ae, aW, aX, dm, dn, aY, do, dp, dq, dr, d, aZ int32
	var y, a0, H, ds, dt, du, dv, dw, dx, I, dy, dz, dA, dB, dC, dD int32
	var dE, a1, af, J, ag, dF, a2, a3, ah, ai, aj, j, k, ak, al, dG int32
	var dH, dI, a4, dJ, dK, dL, dM, dN, am, dO, dP, dQ, K, an, dR, dS int32
	var dT, L, dU, dV, dW, dX, dY, ao, dZ, d0, d1, N, d2, d3, d4, d5 int32
	var s, d6, e, a5, a6, d7, ap, d8, a7, a8, a9, o, d9, ea, eb, ba int32
	var ec, ed, ee, ef, bb, bc, bd, aq, eg, ar, as, eh, ei, z, be, bf int32
	var bg, at, ej, bh, bi, ek, el, au, av, aw, bj, bk, bl, bm, ax, O int32
	var em, bn, en, bo, bp, bq, br, ay, P, eo, ep, eq, A, Q, bs, er int32
	var bt, es, az, bu, bv, et, eu, bw, ev, ew, bx, ex, ey, ez, eA, t int32
	var eB, eC, eD, eE, eF, by, bz, bA, aA, R, eG, eH, eI, B, S, bB int32
	var eJ, bC, eK, aB, bD, bE, eL, eM, bF, eN, eO, eP, eQ, bG, bH, bI int32
	var aC, T, eR, eS, eT, C, U, bJ, eU, bK, eV, aD, bL, bM, eW, eX int32
	var bN, eY, eZ, e0, e1, e2, e3 int32
	var c, V, e4, bO, bP, e5, e6, bQ, bR, bS, bT, bU, W, bV, bW, e7 int64
	var e8, e9, fa, fb, fc, fd, bX, bY, fe, ff, fg, fh, fi, fj, aE, bZ int64
	var fk, b0, b1, fl, fm, fn, fo, fp, u, p, b2, b3, fq, fr, fs, ft int64
	var fu, fv, b4, fw, fx, aF, b5, aG, fy, fz, b6, fA, fB, aH, b7, b8 int64
	var b9, fC, fD, fE, fF, fG, fH, fI, ca, cb, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, cc, cd, fR, fS, fT, fU, fV, ce, cf, fW, fX, aI, fY, fZ int64
	var D, cg, f0, f1, f2, f3, q, f4, aJ, ch, f5, f6, aK, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, X, E int64
	var gp, gq, ci, gr, gs, gt, gu, gv, gw, cj, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, r, l, gH, gI, gJ, ck, cl, cm, cn, co, Y, cp int64
	var cq, gK, gL, gM, gN, gO, gP, gQ, cr, cs, ct, gR, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, cu, cv, Z, g0, cw, cx, g1, g2, g3, g4, g5, g6 int64
	var cy, cz, g7, g8, cA, cB, g9, ha, hb, hc, hd, cC, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, cD, cE, cF, cG, cH, aa, cI, cJ, hn, ho, hp int64
	var hq, hr, hs, ht, cK, hu, hv, hw, hx, hy, hz, hA, ab, hB, cL, cM int64
	var hC, hD, cN, cO, cP, cQ, cR, ac, cS, cT, hE, hF, hG, hH, hI, cU int64
	var hJ, hK, hL, hM, hN int64
	var hO, f, hP, hQ, cV, hR, cW, v, hS, cX, cY, cZ, c0, aL, hT, w float64
	var c1, c2, c3, c4, aM, hU, hV, c5, c6, c7, c8, aN, hW, c9, hX, hY float64
	var hZ, da, h0, aO, h1, aP, h2, h3, n, db, h4, g, h5, dc, h6, h7 float64
	var h8, h9, ia, h, ib, ic, i, id float64
	_, _ = du, dB
	dd = m.G0
	b = dd - 5776
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(de-(b+1632)) < 131073 {
		goto u
	}
	Fn465(m, b+1632)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
u:
	c = 0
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
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = V
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e4
	if V == c {
		goto v
	}
	if V != 7 {
		goto P
	}
	hO = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(hO) == 0 {
		goto v
	}
P:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bO
	bP = 4680024514384363520
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bO
	Fn226(m, b+1600, l1, b+1232)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if base.I32_wrap_i64(V) != 72 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	aS = 72
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[28]))))
	ad = aR * 12
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[29])))
	dh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[30])))
	if uint32(dh) <= uint32(F) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[29]))) = F + aT
	di = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(F)>>4)))) = uint8(aS)
	x = F
S:
	G = aQ + x
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e6
	aU = b + 1152
	f = *(*float64)(unsafe.Add(a, uint32(aU)))
	bQ = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	bR = bQ + -1
	if 3 < uint64(bR) {
		goto i
	}
	switch base.I32_wrap_i64(bR) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto T
	}
	bS = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bS) {
		goto U
	}
	bT = bS
V:
	W = bT
w:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = dn + x
	*(*int32)(unsafe.Add(a, uint32(aY))) = 1
	if W == 0 {
		goto W
	}
	bV = W
X:
	*(*int64)(unsafe.Add(a, uint32(aY+dm)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(x)
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e7
	Fn660(m, b+1584, b+1136, b+1120)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	d = aQ
Y:
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aE
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bZ
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fk
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b0
	aZ = 0
	b1 = b0 & 4294967295
	if b1 != aE {
		I = aZ
		goto j
	}
	hP = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	y = base.I32_trunc_sat_f64_u(hP)
	a0 = d + y
	H = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+6)))
	if H == 0 {
		I = y
		goto j
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fm
	ds = Fn706(m, b+1104)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds != 0 {
		I = y
		goto j
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = *(*int32)(unsafe.Add(a, _consts[32]))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dv+dw+H*24)+22)))
	if dx == 0 {
		goto Z
	}
	I = y
j:
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fo
	Fn848(m, b+1600, b+1088)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	dz = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hQ))))
	a1 = aZ
	af = I
	J = 65536
	ag = dz
aa:
	dF = *(*int32)(unsafe.Add(a, _consts[33]))
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if ag == 0 {
		db = cV
		goto ab
	}
	a2 = d + l1
	a3 = d + af
	hR = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = base.I32_trunc_sat_f64_u(hR)
	ai = d + ah
	cW = base.F64_convert_i32_u(l1)
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = a1 + d + 9
	k = 0
	u = fp
	v = cV
	ak = d
ac:
	if J != 65536 {
		goto ad
	}
	hS = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	al = d + base.I32_trunc_sat_f64_u(hS)
	dG = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(dG) <= uint32(k) {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(dH) <= uint32(k) {
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	p = *(*int64)(unsafe.Add(a, uint32(ak+dI)))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = p
l:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fr
af:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+6)))
	if J == dL {
		goto e
	}
	if b1 != 7 {
		goto ag
	}
	dM = *(*int32)(unsafe.Add(a, _consts[33]))
	if dM == dF {
		goto e
	}
ag:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fv
	Fn623(m, b+1376, b+1072, b+1056)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(b4+-1) {
		goto ah
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto e
	}
	l = u
	n = v
c:
	bn = k + 1
	if ag != bn {
		j = j + 12
		k = bn
		u = l
		v = n
		ak = ak + 8
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = l
	db = n
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = db
	en = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if en != 72 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(l1)
	bo = d + l1
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gH
	h4 = *(*float64)(unsafe.Add(a, uint32(bo)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = h4
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	bq = 72
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[28]))))
	ay = bp * 12
	P = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[29])))
	eo = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[30])))
	if uint32(eo) <= uint32(P) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[29]))) = P + br
	ep = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*uint8)(unsafe.Add(a, uint32(ep+int32(uint32(P)>>4)))) = uint8(bq)
	A = P
ak:
	Q = d + A
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gJ
	bs = b + 496
	g = *(*float64)(unsafe.Add(a, uint32(bs)))
	ck = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	cl = ck + -1
	if 3 < uint64(cl) {
		goto m
	}
	switch base.I32_wrap_i64(cl) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto al
	}
	cm = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cm) {
		goto am
	}
	cn = cm
an:
	Y = cn
x:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = eu + A
	*(*int32)(unsafe.Add(a, uint32(bw))) = 1
	if Y == 0 {
		goto ao
	}
	cp = Y
ap:
	*(*int64)(unsafe.Add(a, uint32(bw+et)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(A)
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gK
	Fn660(m, b+1616, b+480, b+464)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
aq:
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gZ
	Fn224(m, b+3728, l1, b+448, b+432, b+416)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 2
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	cv = cu & 4294967167
	if cv == 67 {
		goto ar
	}
	dc = float64(0)
as:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = dc
	if cv != 67 {
		goto y
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Z
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g0
	if Z == 0 {
		goto z
	}
	if Z != 7 {
		goto at
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(h6) == 0 {
		goto z
	}
at:
	if (base.I32_wrap_i64(cu)|128)&255 == 195 {
		goto au
	}
	cw = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cw
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cx
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cx
	Fn651(m, b+3728, b+400, b+384)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = g4
av:
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cy
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g8
	Fn888(m, b+1536, b+368, b+352)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(l1)
	t = d + l1
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(t)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cA
	h7 = *(*float64)(unsafe.Add(a, uint32(t)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = h7
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(t)+336)))
	h8 = *(*float64)(unsafe.Add(a, uint32(t)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cB
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hc
	Fn1303(m, b+3728, b+336, b+320, b+304)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = hd
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = h9
	if 33030144 <= uint32(b+3728) {
		goto A
	}
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(eC-(b+3728)) < 131073 {
		goto A
	}
	Fn465(m, b+3728)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
A:
	ia = *(*float64)(unsafe.Add(a, uint32(t)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = ia
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(t)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	he = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = he
	Fn2092(m, b+3696, b+288, 86240, 1089504)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hk
	Fn1291(m, b+1472, b+272, b+256, b+240)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if base.I32_wrap_i64(Z) != 72 {
		goto aw
	}
	by = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	bz = 72
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[28]))))
	aA = by * 12
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29])))
	eG = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[30])))
	if uint32(eG) <= uint32(R) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29]))) = R + bA
	eH = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*uint8)(unsafe.Add(a, uint32(eH+int32(uint32(R)>>4)))) = uint8(bz)
	B = R
ay:
	S = d + B
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hm
	bB = b + 160
	h = *(*float64)(unsafe.Add(a, uint32(bB)))
	cD = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	cE = cD + -1
	if 3 < uint64(cE) {
		goto n
	}
	switch base.I32_wrap_i64(cE) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto az
	}
	cF = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cF) {
		goto aA
	}
	cG = cF
aB:
	aa = cG
B:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = eM + B
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	if aa == 0 {
		goto aC
	}
	cI = aa
aD:
	*(*int64)(unsafe.Add(a, uint32(bF+eL)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(B)
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hn
	Fn660(m, b+3728, b+144, b+128)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hr
y:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ab
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hB
	if ab == 0 {
		goto C
	}
	if ab != 7 {
		goto aE
	}
	ic = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(ic) == 0 {
		goto C
	}
aE:
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cL
	cM = 4680024514384363520
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cL
	Fn227(m, b+1600, l1, b+112)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if base.I32_wrap_i64(ab) != 72 {
		goto aF
	}
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	bH = 72
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<1)+uint32(_consts[28]))))
	aC = bG * 12
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[29])))
	eR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[30])))
	if uint32(eR) <= uint32(T) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[29]))) = T + bI
	eS = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*uint8)(unsafe.Add(a, uint32(eS+int32(uint32(T)>>4)))) = uint8(bH)
	C = T
aH:
	U = d + C
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hD
	bJ = b + 32
	i = *(*float64)(unsafe.Add(a, uint32(bJ)))
	cN = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	cO = cN + -1
	if 3 < uint64(cO) {
		goto o
	}
	switch base.I32_wrap_i64(cO) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto aI
	}
	cP = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cP) {
		goto aJ
	}
	cQ = cP
aK:
	ac = cQ
D:
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = eX + C
	*(*int32)(unsafe.Add(a, uint32(bN))) = 1
	if ac == 0 {
		goto aL
	}
	cS = ac
aM:
	*(*int64)(unsafe.Add(a, uint32(bN+eW)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(C)
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hE
	Fn660(m, b+3728, b+16, b)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
aN:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 5776
	return
a:
	return
v:
	Fn1983(m, 42, 73624)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fd
	Fn2092(m, b+1520, b+1216, 108416, 1255464)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bX
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fe
	Fn1291(m, b+3728, b+1200, b+1184, b+1168)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fj
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	d = dr
	goto Y
R:
	dj = Fn1985(m, aT, aS)
	a = m.M
	x = dj
	goto S
i:
	W = bQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto w
T:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aO
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto i
	}
aO:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	aX = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aP:
	W = base.I64_extend_i32_u(aX) | -2212217395085312
	goto w
U:
	bT = 9221120237041090560
	goto V
E:
	dk = 0
	aV = Fn1963(m, dk, 4)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = aV + dl
	bU = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(ae))) = base.F64_lt(f, float64(0))
	if uint64(bU) < 4294967296 {
		goto aQ
	}
	aW = 2
aR:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aW
	aX = aV
	goto aP
aQ:
	aW = 1
	goto aR
W:
	bV = -2243003720663040
	goto X
Z:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = *(*int32)(unsafe.Add(a, _consts[32]))
	dE = *(*int32)(unsafe.Add(a, uint32(dC+dD+H*24)+8))
	a1 = dE + 8
	af = y
	J = H
	ag = dA
	goto aa
k:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = b3
	goto l
ad:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if dJ&4 == 0 {
		l = u
		n = v
		goto c
	}
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b2 == 5 {
		l = u
		n = v
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b2
	dK = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(dK)
	goto af
ae:
	if p&4398046511104 != 0 {
		a4 = b + 3728
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto l
e:
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(a2)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b5
	hT = *(*float64)(unsafe.Add(a, uint32(a2)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = hT
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	w = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if b5 != 6 {
		goto aS
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fz
	Fn572(m, b+1360, b+944)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(b6+-1) {
		goto aT
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto F
	}
G:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cc
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fR
	Fn1291(m, b+3728, b+832, b+816, b+800)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
aU:
	hV = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fV
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = hV
aV:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(ce+-1) {
		goto aW
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto H
	}
	r = 37
d:
	l = r
	n = cW
	goto c
ah:
	if b4 == 0 {
		l = u
		n = v
		goto c
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fx
	am = b + 1040
	aF = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if aF != 1 {
		goto aX
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(am)))
	c0 = float64(0)
	K = base.F64_gt(cZ, c0) | base.F64_lt(cZ, c0)
p:
	if K == 0 {
		l = u
		n = v
		goto c
	}
	goto e
aX:
	aL = *(*float64)(unsafe.Add(a, uint32(am)))
	if aF&-129 == 67 {
		dO = 0
		dP = *(*int32)(unsafe.Add(a, _consts[0]))
		dQ = *(*int32)(unsafe.Add(a, uint32(dP+base.I32_trunc_sat_f64_u(aL))))
		K = base.B2i32(dQ != dO)
		goto p
	}
	if aF == 4 {
		K = base.F64_ne(aL, float64(0))
		goto p
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(aL) != 0)
	goto p
aS:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ca
	Fn2092(m, b+1440, b+1024, 72288, 1255536)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fO = *(*int64)(unsafe.Add(a, uint32(l3)))
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fN
	Fn1298(m, b+1504, b+1008, b+992, b+976, b+960)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto aV
F:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b7
	Fn2092(m, b+3728, b+912, 72288, 1133064)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	hU = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = hU
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b9
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fI
	Fn1298(m, b+3728, b+896, b+880, b+864, b+848)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto aU
aT:
	if b6 == 0 {
		goto G
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fB
	an = b + 928
	aH = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if aH != 1 {
		goto aY
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(an)))
	c4 = float64(0)
	L = base.F64_gt(c3, c4) | base.F64_lt(c3, c4)
q:
	if L == 0 {
		goto G
	}
	goto F
aY:
	aM = *(*float64)(unsafe.Add(a, uint32(an)))
	if aH&-129 == 67 {
		dR = 0
		dS = *(*int32)(unsafe.Add(a, _consts[0]))
		dT = *(*int32)(unsafe.Add(a, uint32(dS+base.I32_trunc_sat_f64_u(aM))))
		L = base.B2i32(dT != dR)
		goto q
	}
	if aH == 4 {
		L = base.F64_ne(aM, float64(0))
		goto q
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(aM) != 0)
	goto q
H:
	if aj == 72 {
		goto aZ
	}
	if aj != 7 {
		goto a0
	}
	if af != ah {
		goto b
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+6)))
	if J != d2 {
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	if d3 != base.I32_trunc_sat_f64_u(w) {
		goto b
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.I32_wrap_i64(aG) != d4 {
		goto b
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if d5&1 != 0 {
		goto b
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fZ
	s = b + 3728
	d6 = m.G0
	e = d6 - 48
	m.G0 = e
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	hW = *(*float64)(unsafe.Add(a, uint32(b+720)))
	a6 = a5 + base.I32_trunc_sat_f64_u(hW)
	d7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ap = a5 + d7
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+6)))
	if d8 != 0 {
		goto a1
	}
	a7 = ap + k*20
	c9 = *(*float64)(unsafe.Add(a, uint32(a7)+8))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+17)))
	if D != 58 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = D
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = c9
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = D
	cg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cg
	*(*int64)(unsafe.Add(a, uint32(e))) = cg
	Fn2072(m, e+32, e)
	a = m.M
	f0 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(s))) = f1
I:
	m.G0 = e + 48
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	hY = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	X = f3
	aP = hY
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = X
	E = 37
	if X == 0 {
		r = E
		goto d
	}
	if X != 7 {
		goto a4
	}
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		r = E
		goto d
	}
a4:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gq
	bb = b + 640
	bc = 74728
	bd = 8
	ci = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	if ci&-129 == 67 {
		goto a5
	}
	z = 0
f:
	if z != 0 {
		goto a6
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gw
	be = b + 624
	bf = 86264
	bg = 23
	cj = *(*int64)(unsafe.Add(a, uint32(be)+8))
	if cj&-129 == 67 {
		goto a7
	}
	O = 0
r:
	if O == 0 {
		goto a8
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gy
	r = E
	goto d
aW:
	cf = 37
	if ce == 0 {
		r = cf
		goto d
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fX
	ao = b + 784
	aI = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if aI != 1 {
		goto a9
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(ao)))
	c8 = float64(0)
	N = base.F64_gt(c7, c8) | base.F64_lt(c7, c8)
s:
	if N == 0 {
		l = cf
		n = cW
		goto c
	}
	goto H
a9:
	aN = *(*float64)(unsafe.Add(a, uint32(ao)))
	if aI&-129 == 67 {
		dZ = 0
		d0 = *(*int32)(unsafe.Add(a, _consts[0]))
		d1 = *(*int32)(unsafe.Add(a, uint32(d0+base.I32_trunc_sat_f64_u(aN))))
		N = base.B2i32(d1 != dZ)
		goto s
	}
	if aI == 4 {
		N = base.F64_ne(aN, float64(0))
		goto s
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(aN) != 0)
	goto s
g:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	X = gn
	aP = h1
	goto a3
b:
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gk
	Fn1292(m, b+3728, b+704, b+688)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gm
	goto g
a0:
	if aj&-129 != 67 {
		goto b
	}
	if aG != 1 {
		goto b
	}
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ge
	Fn688(m, b+3728, b+672, b+656)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gg
	goto g
aZ:
	if aG != 1 {
		goto b
	}
	if base.F64_gt(w, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto J
	}
	o = base.I32_trunc_sat_f64_u(w)
ba:
	if 2147483646 < uint32(o) {
		goto K
	}
	if base.F64_ne(w, base.F64_convert_i32_u(o)) != 0 {
		goto K
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(d9) <= uint32(o) {
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(ea) <= uint32(o) {
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+eb+o<<3)))
	if q == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(q) {
		goto bb
	}
	aK = 1
	aO = base.F64_reinterpret_i64(q)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = aO
	goto g
a1:
	a8 = k << 3
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+k+a8&-64))))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = f2
	hX = *(*float64)(unsafe.Add(a, uint32(ap+a8+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(s))) = hX
	goto I
a2:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(s))) = c9
	goto I
J:
	if base.F64_gt(w, float64(0)) != 0 {
		goto bc
	}
	a9 = 0
bd:
	o = a9
	goto ba
bc:
	a9 = -1
	goto bd
K:
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ga
	Fn1292(m, b+1488, b+768, b+752)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto g
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(ah)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ch
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f5
	Fn1086(m, b+3728, b+736, o)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	aK = f6
	aO = h0
	goto L
bb:
	if q&4398046511104 == 0 {
		goto be
	}
	ba = b + 3728
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	aJ = f4
	da = hZ
bf:
	if base.I32_wrap_i64(aJ) != 0 {
		aK = aJ
		aO = da
		goto L
	}
	goto h
be:
	aJ = int64(uint64(q)>>43) & 255
	da = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto bf
a6:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gG
	r = E
	goto d
a5:
	h2 = *(*float64)(unsafe.Add(a, uint32(bb)))
	aq = base.I32_trunc_sat_f64_u(h2)
	if bc == aq {
		z = 1
		goto f
	}
	eg = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = ar + aq
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	if eh != bd {
		goto bg
	}
	if ci == 195 {
		goto bh
	}
	ei = Fn2073(m, bc, aq, bd)
	a = m.M
	z = ei
	goto f
bg:
	z = eg
	goto f
bh:
	gr = *(*int64)(unsafe.Add(a, uint32(as+4)))
	gs = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[34])))
	gt = *(*int64)(unsafe.Add(a, uint32(as+4)))
	gu = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[34])))
	z = base.B2i32(gr == gs) & base.B2i32(gt == gu)
	goto f
a8:
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gE
	Fn223(m, b+3728, l1, b+608, b+592, b+576)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	r = E
	goto d
a7:
	h3 = *(*float64)(unsafe.Add(a, uint32(be)))
	at = base.I32_trunc_sat_f64_u(h3)
	if bf == at {
		O = 1
		goto r
	}
	ej = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = bh + at
	ek = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ek != bg {
		ax = ej
		goto t
	}
	if cj == 195 {
		goto bi
	}
	el = Fn2073(m, bf, at, bg)
	a = m.M
	O = el
	goto r
t:
	O = ax
	goto r
bi:
	au = bi + 4
	av = bh + 86268
	aw = 22
bj:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bl = base.B2i32(bj == bk)
	if bj != bk {
		ax = bl
		goto t
	}
	bm = 1
	if aw != 0 {
		au = au + bm
		av = av + bm
		aw = aw + -1
		goto bj
	}
	ax = bl
	goto t
ai:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gQ
	Fn2092(m, b+3728, b+560, 108416, 1255608)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cs
	bx = d + l1
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(bx)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ct
	h5 = *(*float64)(unsafe.Add(a, uint32(bx)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gR
	Fn1291(m, b+1616, b+544, b+528, b+512)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto aq
aj:
	eq = Fn1985(m, br, bq)
	a = m.M
	A = eq
	goto ak
m:
	Y = ck<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto x
al:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
bk:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	bv = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bl:
	Y = base.I64_extend_i32_u(bv) | -2212217395085312
	goto x
am:
	cn = 9221120237041090560
	goto an
M:
	er = 0
	bt = Fn1963(m, er, 4)
	a = m.M
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bt + es
	co = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(g, float64(0))
	if uint64(co) < 4294967296 {
		goto bm
	}
	bu = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bu
	bv = bt
	goto bl
bm:
	bu = 1
	goto bn
ao:
	cp = -2243003720663040
	goto ap
ar:
	dc = float64(1)
	goto as
C:
	Fn1983(m, 42, 73624)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1983(m, 42, 73624)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = g6
	goto av
aw:
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ht
	Fn2092(m, b+3728, b+224, 108416, 1255752)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ib
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cK
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hv
	Fn1291(m, b+3728, b+208, b+192, b+176)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hA
	goto y
ax:
	eI = Fn1985(m, bA, bz)
	a = m.M
	B = eI
	goto ay
n:
	aa = cD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto B
az:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto n
	}
bo:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	bE = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bp:
	aa = base.I64_extend_i32_u(bE) | -2212217395085312
	goto B
aA:
	cG = 9221120237041090560
	goto aB
N:
	eJ = 0
	bC = Fn1963(m, eJ, 4)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = bC + eK
	cH = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(h, float64(0))
	if uint64(cH) < 4294967296 {
		goto bq
	}
	bD = 2
br:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bD
	bE = bC
	goto bp
bq:
	bD = 1
	goto br
aC:
	cI = -2243003720663040
	goto aD
aF:
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hI
	Fn2092(m, b+3728, b+96, 108416, 1255824)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	id = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = id
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hK
	Fn1291(m, b+3728, b+80, b+64, b+48)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto aN
aG:
	eT = Fn1985(m, bI, bH)
	a = m.M
	C = eT
	goto aH
o:
	ac = cN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto D
aI:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bs
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto o
	}
bs:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	bM = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bt:
	ac = base.I64_extend_i32_u(bM) | -2212217395085312
	goto D
aJ:
	cQ = 9221120237041090560
	goto aK
O:
	eU = 0
	bK = Fn1963(m, eU, 4)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = bK + eV
	cR = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(i, float64(0))
	if uint64(cR) < 4294967296 {
		goto bu
	}
	bL = 2
bv:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bL
	bM = bK
	goto bt
bu:
	bL = 1
	goto bv
aL:
	cS = -2243003720663040
	goto aM
}
func Fn288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var eu, b, ev, ew, ex, ey, bz, bA, bB, d, f, e, c, ez, eA, eB int32
	var bC, eC, eD, bD, eE, eF, eG, eH, eI, bE, eJ, eK, eL, eM, bF, bG int32
	var aE, N, eN, eO, eP, eQ, O, eR, eS, P, bH, bI, bJ, t, eT, bK int32
	var eU, eV, i, eW, C, aF, bL, aG, eX, eY, eZ, aH, aI, aJ, e0, e1 int32
	var bM, bN, e2, e3, e4, bO, e5, e6, e7, e8, bP, bQ, aK, Q, e9, fa int32
	var fb, fc, R, fd, fe, S, bR, bS, bT, u, ff, bU, fg, fh, j, fi int32
	var D, aL, bV, aM, fj, fk, fl, aN, aO, aP, fm, fn, bW, bX, fo, fp int32
	var fq, bY, fr, fs, ft, E, A, fu, k, bZ, b0, fv, T, fw, fx, fy int32
	var b1, fz, fA, fB, fC, b2, b3, aQ, U, fD, fE, fF, fG, V, fH, fI int32
	var W, b4, b5, b6, v, fJ, b7, fK, fL, l, fM, F, aR, b8, aS, fN int32
	var fO, fP, aT, aU, aV, fQ, fR, b9, ca, fS, fT, fU, cb, fV, fW, fX int32
	var fY, fZ, f0, f1, cc, f2, f3, f4, f5, cd, ce, aW, X, f6, f7, f8 int32
	var f9, Y, ga, gb, Z, cf, cg, ch, w, gc, ci, gd, ge, n, gf, G int32
	var aX, cj, aY, gg, gh, gi, aZ, a0, a1, gj, gk, ck, cl, gl, gm, gn int32
	var gp, gq, cm, cn, a2, aa, gr, gs, gt, gu, ab, gv, gw, ac, co, cp int32
	var cq, g, gx, gy, gz, cr, gA, gB, o, gC, H, a3, cs, a4, gD, gE int32
	var gF, a5, a6, a7, gG, gH, ct, cu, gI, gJ, gK, gL, gM, cv, cw, a8 int32
	var ad, gN, gO, gP, gQ, ae, gR, gS, af, cx, cy, cz, x, gT, cA, gU int32
	var gV, p, gW, I, a9, cB, ba, gX, gY, gZ, bb, bc, bd, g0, g1, cC int32
	var cD, g2, g3, g4, g5, cE, cF, be, ag, g6, g7, g8, g9, ah, ha, hb int32
	var ai, cG, cH, cI, y, hc, cJ, hd, he, q, hf, J, bf, cK, bg, hg int32
	var hh, hi, bh, bi, bj, hj, hk, cL, cM, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, cN, hB, cO, cP, bk, aj, hC int32
	var hD, hE, hF, ak, hG, hH, al, cQ, cR, cS, cT, z, hI, cU, hJ, hK int32
	var r, hL, K, bl, cV, bm, hM, hN, hO, bn, bo, bp, hP, hQ, cW, cX int32
	var hR, hS, hT, hU, hV, hW, hX, hY, cY, hZ, cZ, c0, bq, am, h0, h1 int32
	var h2, h3, an, h4, h5, ao, c1, c2, c3, c4, h, h6, h7, c5, h8, h9 int32
	var s, ia, L, br, c6, bs, ib, ic, id, bt, bu, bv, ie, ig, c7, c8 int32
	var ih, ii int32
	var ij, ik, il, c9, im, in, da, db, io, ip, iq, ir, bw, is, it, iu int64
	var dc, dd, iv, iw, de, df, dg, ix, dh, iy, iz, iA, di, dj, iB, iC int64
	var dk, dl, dm, iD, dn, iE, iF, iG, do, dp, iH, iI, dq, dr, iJ, iK int64
	var iL, iM, ds, dt, du, bx, dv, iN, iO, iP, iQ, iR, ap, aq, ar, dw int64
	var iS, dx, dy, iT, iU, dz, dA, dB, iV, dC, iW, iX, iY, dD, dE, iZ int64
	var i0, dF, dG, i1, i2, dH, dI, i3, i4, dJ, dK, i5, i6, as, at, au int64
	var dL, i7, dM, dN, i8, i9, dO, dP, dQ, ja, dR, jb, jc, jd, je, jf int64
	var jg, dS, dT, jh, dU, ji, jj, jk, dV, dW, jl, jm, dX, dY, dZ, jn int64
	var d0, jo, jp, jq, d1, d2, d3, jr, d4, js, jt, ju, d5, d6, jv, jw int64
	var av, aw, ax, d7, jx, jy, jz, d8, jA, d9, jB, jC, jD, jE, ay, az int64
	var aA, ea, jF, eb, ec, jG, jH, jI, jJ, ed, jK, ee, jL, jM, jN, jO int64
	var jP, jQ, ef, jR, jS, jT, jU, jV, eg, eh, ei, jW, ej, jX, jY, jZ int64
	var j0, j1, j2, j3, j4, j5, ek, j6, j7, j8, j9, ka, kb, el, em, kc int64
	var en, kd, ke, kf, kg, kh, eo, ki, kj, aB, aC, aD, ep, kk int64
	var B, eq, by, er, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw float64
	var kx, ky, kz, kA, kB, kC, kD, es, kE, kF, kG, kH, kI, et float64
	eu = m.G0
	b = eu - 6128
	m.G0 = b
	if 33030144 <= uint32(b+2000) {
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ev-(b+2000)) < 131073 {
		goto g
	}
	Fn465(m, b+2000)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
g:
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ik
	Fn2092(m, b+1984, b+1376, 101816, 1155816)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = il
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c9
	if c9 == 1 {
		bz = b + 1968
		goto w
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = in
	Fn773(m, b+4080, b+1360)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bz = b + 4080
w:
	B = *(*float64)(unsafe.Add(a, uint32(bz)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
y:
	d = bB & -25
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	kl = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = e + base.I32_trunc_sat_f64_u(kl)
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ez + -2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	default:
	case 11:
		goto G
	}
b:
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jJ
	Fn2092(m, b+4080, b+208, 90312, 1156248)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ed
	jK = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 4618441417868443648
	ee = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ee
	if ed != ee {
		goto H
	}
	kA = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.F64_ge(kA, float64(6)) == 0 {
		goto h
	}
e:
	if 33030144 <= uint32(b+4080) {
		goto i
	}
	hz = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(hz-(b+4080)) < 131073 {
		goto i
	}
	Fn465(m, b+4080)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
i:
	cN = b + 1392
	hB = 4
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO<<1)+uint32(_consts[28]))))
	bk = cO * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[29])))
	hC = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[30])))
	if uint32(hC) <= uint32(aj) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[29]))) = aj + cP
	hD = *(*int32)(unsafe.Add(a, _consts[31]))
	hE = 7
	*(*uint8)(unsafe.Add(a, uint32(hD+int32(uint32(aj)>>4)))) = uint8(hE)
	ak = aj
J:
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cN))) = base.F64_convert_i32_u(ak)
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	al = hH + ak
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(hB)
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(hG)
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = 65536
	cQ = ak + 16
	cR = 2147483647
	if uint32(cQ) < uint32(cR) {
		goto K
	}
	cS = cR
L:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cS
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	kC = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	z = cT + base.I32_trunc_sat_f64_u(kC)
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 117507841
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = eg
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 4611686018427387904
	*(*float64)(unsafe.Add(a, uint32(z)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = eg
	hI = 4
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(hI)
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[36])))
	if cU != 0 {
		goto M
	}
	hJ = 0
	hK = m.G0
	r = hK - 32
	m.G0 = r
	hL = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[37])))
	bl = Fn2053(m, K, K)
	a = m.M
	cV = K << 3
	if cV == hJ {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	hM = *(*int32)(unsafe.Add(a, uint32(bm+bl)+4))
	base.MemoryCopy(m, bm+hM, bm+102072, cV)
N:
	if K < 1 {
		goto O
	}
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = 102072
	bo = hN
	bp = hO
P:
	eh = *(*int64)(unsafe.Add(a, uint32(bp+bn)))
	if eh&-8796093022208 != -1618481116086272 {
		cW = bp
		goto Q
	}
	hP = Fn2062(m, base.I32_wrap_i64(eh))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_convert_i32_u(hP)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ei
	jW = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = jW
	Fn2059(m, bl, bo, r)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cW = hQ
Q:
	cX = bo + 1
	if K != cX {
		bn = bn + 8
		bo = cX
		bp = cW
		goto P
	}
O:
	m.G0 = r + 32
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(bl)
	ej = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ej
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b))) = jZ
	Fn994(m, b+4048, b+16, 1058328, b)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
R:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j1
S:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kj
c:
	m.G0 = b + 6128
	return
a:
	return
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		bA = 0
		goto T
	}
	eq = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), eq)), B)
	if base.F64_lt(by, float64(0)) != 0 {
		goto U
	}
	er = by
V:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(er))
T:
	bB = bA
	goto y
U:
	er = base.F64_add(by, eq)
	goto V
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(d | 1)
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aB
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aC
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aD
	ep = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kk
	Fn286(m, l0, b+272, b+256, b+240, b+224)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto c
X:
	eb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eb
	ec = 4681734254965555200
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ec
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eb
	hs = Fn2075(m, b+304, b+288)
	a = m.M
	if hs != 0 {
		goto W
	}
	goto b
Y:
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jz
	Fn2092(m, b+4080, b+960, 90312, 1156104)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d8
	jA = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 4611686018427387904
	d9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = d9
	if d8 != d9 {
		goto Z
	}
	kz = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.F64_lt(kz, float64(2)) != 0 {
		goto j
	}
	goto b
aa:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(ci)
	goto c
ab:
	d5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d5
	d6 = 4681735354477182976
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d6
	jv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d5
	hm = Fn2075(m, b+400, b+384)
	a = m.M
	if hm == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_s(d)
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aw
	ax = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ax
	d7 = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jx
	Fn286(m, l0, b+368, b+352, b+336, b+320)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto c
ac:
	if 33030144 <= uint32(b+4080) {
		goto k
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g3-(b+4080)) < 131073 {
		goto k
	}
	Fn465(m, b+4080)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
k:
	g5 = 4
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[28]))))
	be = cE * 12
	ag = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[29])))
	g6 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[30])))
	if uint32(g6) <= uint32(ag) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[29]))) = ag + cF
	g7 = *(*int32)(unsafe.Add(a, _consts[31]))
	g8 = 7
	*(*uint8)(unsafe.Add(a, uint32(g7+int32(uint32(ag)>>4)))) = uint8(g8)
	ah = ag
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ah)
	ha = 0
	hb = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = hb + ah
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(g5)
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(ha)
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = 65536
	cG = ah + 16
	cH = 2147483647
	if uint32(cG) < uint32(cH) {
		goto af
	}
	cI = cH
ag:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cI
	ky = *(*float64)(unsafe.Add(a, uint32(l0)))
	y = e + base.I32_trunc_sat_f64_u(ky)
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 117507841
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = d1
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 4618441417868443648
	*(*float64)(unsafe.Add(a, uint32(y)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = d1
	hc = 4
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(hc)
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if cJ != 0 {
		goto ah
	}
	hd = 0
	he = m.G0
	q = he - 32
	m.G0 = q
	hf = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[37])))
	bf = Fn2053(m, J, J)
	a = m.M
	cK = J << 3
	if cK == hd {
		goto ai
	}
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	hg = *(*int32)(unsafe.Add(a, uint32(bg+bf)+4))
	base.MemoryCopy(m, bg+hg, bg+102072, cK)
ai:
	if J < 1 {
		goto aj
	}
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = 102072
	bi = hh
	bj = hi
ak:
	d2 = *(*int64)(unsafe.Add(a, uint32(bj+bh)))
	if d2&-8796093022208 != -1618481116086272 {
		cL = bj
		goto al
	}
	hj = Fn2062(m, base.I32_wrap_i64(d2))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_convert_i32_u(hj)
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = d3
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = d3
	jr = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = jr
	Fn2059(m, bf, bi, q)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = hk
al:
	cM = bi + 1
	if J != cM {
		bh = bh + 8
		bi = cM
		bj = cL
		goto ak
	}
aj:
	m.G0 = q + 32
	d4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d4
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(bf)
	js = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d4
	Fn994(m, b+4048, b+1248, 1058328, b+1232)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto c
am:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(b7)
	goto c
an:
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dV
	dW = 4681739202767880192
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dW
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dV
	gJ = Fn2075(m, b+704, b+688)
	a = m.M
	if gJ == 0 {
		goto b
	}
	if 33030144 <= uint32(b+4080) {
		goto l
	}
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(gK-(b+4080)) < 131073 {
		goto l
	}
	Fn465(m, b+4080)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
l:
	gM = 4
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[28]))))
	a8 = cv * 12
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[29])))
	gN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[30])))
	if uint32(gN) <= uint32(ad) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[29]))) = ad + cw
	gO = *(*int32)(unsafe.Add(a, _consts[31]))
	gP = 7
	*(*uint8)(unsafe.Add(a, uint32(gO+int32(uint32(ad)>>4)))) = uint8(gP)
	ae = ad
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ae)
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	af = gS + ae
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(gM)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(gR)
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 65536
	cx = ae + 16
	cy = 2147483647
	if uint32(cx) < uint32(cy) {
		goto aq
	}
	cz = cy
ar:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cz
	kx = *(*float64)(unsafe.Add(a, uint32(l0)))
	x = e + base.I32_trunc_sat_f64_u(kx)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 117507841
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = dX
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4617315517961601024
	*(*float64)(unsafe.Add(a, uint32(x)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = dX
	gT = 4
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(gT)
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if cA != 0 {
		goto as
	}
	gU = 0
	gV = m.G0
	p = gV - 32
	m.G0 = p
	gW = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[37])))
	a9 = Fn2053(m, I, I)
	a = m.M
	cB = I << 3
	if cB == gU {
		goto at
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	gX = *(*int32)(unsafe.Add(a, uint32(ba+a9)+4))
	base.MemoryCopy(m, ba+gX, ba+102072, cB)
at:
	if I < 1 {
		goto au
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = 102072
	bc = gY
	bd = gZ
av:
	dY = *(*int64)(unsafe.Add(a, uint32(bd+bb)))
	if dY&-8796093022208 != -1618481116086272 {
		cC = bd
		goto aw
	}
	g0 = Fn2062(m, base.I32_wrap_i64(dY))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_convert_i32_u(g0)
	dZ = 72
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dZ
	jn = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = jn
	Fn2059(m, a9, bc, p)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = g1
aw:
	cD = bc + 1
	if I != cD {
		bb = bb + 8
		bc = cD
		bd = cC
		goto av
	}
au:
	m.G0 = p + 32
	d0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d0
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(a9)
	jo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d0
	Fn994(m, b+4048, b+672, 1058328, b+656)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto c
ax:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(bU)
	goto c
ay:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(bK)
	goto c
m:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	kv = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	if 33030144 <= uint32(b+4080) {
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(gn-(b+4080)) < 131073 {
		goto n
	}
	Fn465(m, b+4080)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
n:
	gq = 4
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1)+uint32(_consts[28]))))
	a2 = cm * 12
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[29])))
	gr = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[30])))
	if uint32(gr) <= uint32(aa) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[29]))) = aa + cn
	gs = *(*int32)(unsafe.Add(a, _consts[31]))
	gt = 7
	*(*uint8)(unsafe.Add(a, uint32(gs+int32(uint32(aa)>>4)))) = uint8(gt)
	ab = aa
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ab)
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = gw + ab
	*(*uint16)(unsafe.Add(a, uint32(ac)+2)) = uint16(gq)
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(gv)
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = 65536
	co = ab + 16
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto aB
	}
	cq = cp
aC:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cq
	kw = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = e + base.I32_trunc_sat_f64_u(kw)
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(gx)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(jg)
	gy = 1793
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(gy)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = kv
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4611686018427387904
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	gz = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(gz)
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if cr != 0 {
		goto aD
	}
	gA = 0
	gB = m.G0
	o = gB - 32
	m.G0 = o
	gC = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[37])))
	a3 = Fn2053(m, H, H)
	a = m.M
	cs = H << 3
	if cs == gA {
		goto aE
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	gD = *(*int32)(unsafe.Add(a, uint32(a4+a3)+4))
	base.MemoryCopy(m, a4+gD, a4+102072, cs)
aE:
	if H < 1 {
		goto aF
	}
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = 102072
	a6 = gE
	a7 = gF
aG:
	dS = *(*int64)(unsafe.Add(a, uint32(a7+a5)))
	if dS&-8796093022208 != -1618481116086272 {
		ct = a7
		goto aH
	}
	gG = Fn2062(m, base.I32_wrap_i64(dS))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(gG)
	dT = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dT
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dT
	jh = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = jh
	Fn2059(m, a3, a6, o)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	ct = gH
aH:
	cu = a6 + 1
	if H != cu {
		a5 = a5 + 8
		a6 = cu
		a7 = ct
		goto aG
	}
aF:
	m.G0 = o + 32
	dU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = dU
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(a3)
	ji = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dU
	Fn994(m, b+4048, b+432, 1058328, b+416)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto c
o:
	je = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jf
	Fn2092(m, b+4080, b+448, 87016, 1156032)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto m
z:
	if f != 195 {
		goto aI
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cc = f0
aJ:
	if cc != 116 {
		goto b
	}
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dM
	dN = 4681745799837646848
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dN
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dM
	f2 = Fn2075(m, b+1344, b+1328)
	a = m.M
	if f2 == 0 {
		goto b
	}
	if 33030144 <= uint32(b+4080) {
		goto p
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f3-(b+4080)) < 131073 {
		goto p
	}
	Fn465(m, b+4080)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
p:
	f5 = 4
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<1)+uint32(_consts[28]))))
	aW = cd * 12
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[29])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[30])))
	if uint32(f6) <= uint32(X) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[29]))) = X + ce
	f7 = *(*int32)(unsafe.Add(a, _consts[31]))
	f8 = 7
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(X)>>4)))) = uint8(f8)
	Y = X
aL:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Y)
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = gb + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(f5)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ga)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	cf = Y + 16
	cg = 2147483647
	if uint32(cf) < uint32(cg) {
		goto aM
	}
	ch = cg
aN:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ch
	ku = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = e + base.I32_trunc_sat_f64_u(ku)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 117507841
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = dO
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4620693217682128896
	*(*float64)(unsafe.Add(a, uint32(w)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = dO
	gc = 4
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(gc)
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if ci != 0 {
		goto aa
	}
	gd = 0
	ge = m.G0
	n = ge - 32
	m.G0 = n
	gf = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[37])))
	aX = Fn2053(m, G, G)
	a = m.M
	cj = G << 3
	if cj == gd {
		goto aO
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	gg = *(*int32)(unsafe.Add(a, uint32(aY+aX)+4))
	base.MemoryCopy(m, aY+gg, aY+102072, cj)
aO:
	if G < 1 {
		goto aP
	}
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = 102072
	a0 = gh
	a1 = gi
aQ:
	dP = *(*int64)(unsafe.Add(a, uint32(a1+aZ)))
	if dP&-8796093022208 != -1618481116086272 {
		ck = a1
		goto aR
	}
	gj = Fn2062(m, base.I32_wrap_i64(dP))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(gj)
	dQ = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dQ
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dQ
	ja = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = ja
	Fn2059(m, aX, a0, n)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = gk
aR:
	cl = a0 + 1
	if G != cl {
		aZ = aZ + 8
		a0 = cl
		a1 = ck
		goto aQ
	}
aP:
	m.G0 = n + 32
	dR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = dR
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(aX)
	jb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dR
	Fn994(m, b+4048, b+1312, 1058328, b+1296)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto c
C:
	if f != 195 {
		goto aS
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cb = fT
aT:
	if cb != 116 {
		goto b
	}
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dD
	dE = 4681741401791135744
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dE
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dD
	fV = Fn2075(m, b+1280, b+1264)
	a = m.M
	if fV != 0 {
		goto ac
	}
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dF
	dG = 4681742501302763520
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dG
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dF
	fW = Fn2075(m, b+1216, b+1200)
	a = m.M
	if fW != 0 {
		goto q
	}
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dH
	dI = 4681743600814391296
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dI
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dH
	fX = Fn2075(m, b+1184, b+1168)
	a = m.M
	if fX != 0 {
		goto q
	}
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dJ
	dK = 4681744700326019072
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dK
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dJ
	fY = Fn2075(m, b+1152, b+1136)
	a = m.M
	if fY == 0 {
		goto b
	}
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(d)
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = as
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = at
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = au
	dL = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = au
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i7
	Fn286(m, l0, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto c
G:
	if f != 195 {
		goto aU
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	b1 = fx
aV:
	if b1 != 102 {
		goto b
	}
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dx
	dy = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dy
	iT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dx
	fz = Fn2075(m, b+1056, b+1040)
	a = m.M
	if fz == 0 {
		goto b
	}
	if 33030144 <= uint32(b+4080) {
		goto r
	}
	fA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(fA-(b+4080)) < 131073 {
		goto r
	}
	Fn465(m, b+4080)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
r:
	fC = 4
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[28]))))
	aQ = b2 * 12
	U = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[29])))
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[30])))
	if uint32(fD) <= uint32(U) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[29]))) = U + b3
	fE = *(*int32)(unsafe.Add(a, _consts[31]))
	fF = 7
	*(*uint8)(unsafe.Add(a, uint32(fE+int32(uint32(U)>>4)))) = uint8(fF)
	V = U
aX:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(V)
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	W = fI + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(fC)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(fH)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	b4 = V + 16
	b5 = 2147483647
	if uint32(b4) < uint32(b5) {
		goto aY
	}
	b6 = b5
aZ:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b6
	kt = *(*float64)(unsafe.Add(a, uint32(l0)))
	v = e + base.I32_trunc_sat_f64_u(kt)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 117507841
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = dz
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4611686018427387904
	*(*float64)(unsafe.Add(a, uint32(v)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = dz
	fJ = 4
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(fJ)
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if b7 != 0 {
		goto am
	}
	fK = 0
	fL = m.G0
	l = fL - 32
	m.G0 = l
	fM = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[37])))
	aR = Fn2053(m, F, F)
	a = m.M
	b8 = F << 3
	if b8 == fK {
		goto a0
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	fN = *(*int32)(unsafe.Add(a, uint32(aS+aR)+4))
	base.MemoryCopy(m, aS+fN, aS+102072, b8)
a0:
	if F < 1 {
		goto a1
	}
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = 102072
	aU = fO
	aV = fP
a2:
	dA = *(*int64)(unsafe.Add(a, uint32(aV+aT)))
	if dA&-8796093022208 != -1618481116086272 {
		b9 = aV
		goto a3
	}
	fQ = Fn2062(m, base.I32_wrap_i64(dA))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(fQ)
	dB = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dB
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dB
	iV = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = iV
	Fn2059(m, aR, aU, l)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = fR
a3:
	ca = aU + 1
	if F != ca {
		aT = aT + 8
		aU = ca
		aV = b9
		goto a2
	}
a1:
	m.G0 = l + 32
	dC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = dC
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(aR)
	iW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dC
	Fn994(m, b+4048, b+1024, 1058328, b+1008)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto c
B:
	if f != 195 {
		goto a4
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bY = fp
a5:
	switch bY&65535 + -104 {
	case 0:
		goto a6
	default:
		goto b
	case 5:
		goto an
	}
E:
	if f != 195 {
		goto a7
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bO = e3
a8:
	if bO != 112 {
		goto b
	}
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = di
	dj = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dj
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = di
	e5 = Fn2075(m, b+640, b+624)
	a = m.M
	if e5 == 0 {
		goto b
	}
	if 33030144 <= uint32(b+4080) {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e6-(b+4080)) < 131073 {
		goto s
	}
	Fn465(m, b+4080)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
s:
	e8 = 4
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(bP<<1)+uint32(_consts[28]))))
	aK = bP * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[29])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[30])))
	if uint32(e9) <= uint32(Q) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[29]))) = Q + bQ
	fa = *(*int32)(unsafe.Add(a, _consts[31]))
	fb = 7
	*(*uint8)(unsafe.Add(a, uint32(fa+int32(uint32(Q)>>4)))) = uint8(fb)
	R = Q
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R)
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	S = fe + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(e8)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(fd)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	bR = R + 16
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto bb
	}
	bT = bS
bc:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bT
	ko = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = e + base.I32_trunc_sat_f64_u(ko)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 117507841
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = dk
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4611686018427387904
	*(*float64)(unsafe.Add(a, uint32(u)+40)) = base.F64_convert_i32_s(d | 2)
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = dk
	ff = 4
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ff)
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if bU != 0 {
		goto ax
	}
	fg = 0
	fh = m.G0
	j = fh - 32
	m.G0 = j
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[37])))
	aL = Fn2053(m, D, D)
	a = m.M
	bV = D << 3
	if bV == fg {
		goto bd
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	fj = *(*int32)(unsafe.Add(a, uint32(aM+aL)+4))
	base.MemoryCopy(m, aM+fj, aM+102072, bV)
bd:
	if D < 1 {
		goto be
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = 102072
	aO = fk
	aP = fl
bf:
	dl = *(*int64)(unsafe.Add(a, uint32(aP+aN)))
	if dl&-8796093022208 != -1618481116086272 {
		bW = aP
		goto bg
	}
	fm = Fn2062(m, base.I32_wrap_i64(dl))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(fm)
	dm = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dm
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dm
	iD = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = iD
	Fn2059(m, aL, aO, j)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = fn
bg:
	bX = aO + 1
	if D != bX {
		aN = aN + 8
		aO = bX
		aP = bW
		goto bf
	}
be:
	m.G0 = j + 32
	dn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = dn
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(aL)
	iE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dn
	Fn994(m, b+4048, b+608, 1058328, b+592)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto c
A:
	if f != 195 {
		goto bh
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bE = eH
bi:
	if bE != 115 {
		goto b
	}
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dc
	dd = 4681737553500438528
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dd
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dc
	eJ = Fn2075(m, b+576, b+560)
	a = m.M
	if eJ == 0 {
		goto b
	}
	if 33030144 <= uint32(b+4080) {
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(eK-(b+4080)) < 131073 {
		goto t
	}
	Fn465(m, b+4080)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
t:
	eM = 4
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[28]))))
	aE = bF * 12
	N = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[29])))
	eN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30])))
	if uint32(eN) <= uint32(N) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[29]))) = N + bG
	eO = *(*int32)(unsafe.Add(a, _consts[31]))
	eP = 7
	*(*uint8)(unsafe.Add(a, uint32(eO+int32(uint32(N)>>4)))) = uint8(eP)
	O = N
bk:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(O)
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	P = eS + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(eM)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(eR)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	bH = O + 16
	bI = 2147483647
	if uint32(bH) < uint32(bI) {
		goto bl
	}
	bJ = bI
bm:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bJ
	kn = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = e + base.I32_trunc_sat_f64_u(kn)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 117507841
	de = 0
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = de
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4616189618054758400
	*(*float64)(unsafe.Add(a, uint32(t)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = de
	eT = 4
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(eT)
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if bK != 0 {
		goto ay
	}
	eU = 0
	eV = m.G0
	i = eV - 32
	m.G0 = i
	eW = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[37])))
	aF = Fn2053(m, C, C)
	a = m.M
	bL = C << 3
	if bL == eU {
		goto bn
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	eX = *(*int32)(unsafe.Add(a, uint32(aG+aF)+4))
	base.MemoryCopy(m, aG+eX, aG+102072, bL)
bn:
	if C < 1 {
		goto bo
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = 102072
	aI = eY
	aJ = eZ
bp:
	df = *(*int64)(unsafe.Add(a, uint32(aJ+aH)))
	if df&-8796093022208 != -1618481116086272 {
		bM = aJ
		goto bq
	}
	e0 = Fn2062(m, base.I32_wrap_i64(df))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(e0)
	dg = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dg
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dg
	ix = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = ix
	Fn2059(m, aF, aI, i)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = e1
bq:
	bN = aI + 1
	if C != bN {
		aH = aH + 8
		aI = bN
		aJ = bM
		goto bp
	}
bo:
	m.G0 = i + 32
	dh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(aF)
	iy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dh
	Fn994(m, b+4048, b+544, 1058328, b+528)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto c
D:
	if f != 195 {
		goto br
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bD = eC
bs:
	if bD != 115 {
		goto b
	}
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = da
	db = 4681736453988810752
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = db
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = da
	eE = Fn2075(m, b+512, b+496)
	a = m.M
	if eE == 0 {
		goto b
	}
	iq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ir
	Fn2092(m, b+4080, b+480, 4392, 1155888)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bw
	is = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = is
	if bw == 0 {
		goto o
	}
	if bw != 7 {
		goto bt
	}
	km = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(km) == 0 {
		goto o
	}
bt:
	it = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iu
	Fn2092(m, b+4080, b+464, 4392, 1155960)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto m
F:
	if f != 195 {
		goto bu
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bC = eA
bv:
	switch bC&65535 + -99 {
	case 0:
		goto ab
	default:
		goto b
	case 11:
		goto X
	}
bu:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bC = eB
	goto bv
br:
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bD = eD
	goto bs
bh:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bE = eI
	goto bi
bj:
	eQ = Fn1985(m, bG, 7)
	a = m.M
	O = eQ
	goto bk
bl:
	bJ = bH
	goto bm
a7:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bO = e4
	goto a8
a9:
	fc = Fn1985(m, bQ, 7)
	a = m.M
	R = fc
	goto ba
bb:
	bT = bR
	goto bc
a4:
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bY = fq
	goto a5
a6:
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = do
	dp = 4680798020814503936
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dp
	iH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = do
	fr = Fn2075(m, b+992, b+976)
	a = m.M
	if fr != 0 {
		goto Y
	}
	dq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dq
	dr = 4680971193895878656
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dr
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dq
	fs = Fn2075(m, b+848, b+832)
	a = m.M
	if fs == 0 {
		goto b
	}
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iM
	Fn2092(m, b+4080, b+816, 90312, 1156176)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dt
	du = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = du
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ds
	E = b + 800
	A = b + 784
	fu = m.G0
	k = fu - 32
	m.G0 = k
	dv = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if dv != bx {
		goto bw
	}
	iN = *(*int64)(unsafe.Add(a, uint32(A)+8))
	kp = *(*float64)(unsafe.Add(a, uint32(E)))
	kq = *(*float64)(unsafe.Add(a, uint32(A)))
	T = base.B2i32(iN == 1) & base.F64_eq(kp, kq)
f:
	m.G0 = k + 32
	if T == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_s(d)
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aq
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ar
	dw = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ar
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iS
	Fn286(m, l0, b+768, b+752, b+736, b+720)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto c
bw:
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b0 = base.I32_wrap_i64(dv)
	if b0&-129 != 67 {
		goto bx
	}
	if bZ&-129 == 67 {
		iO = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = iO
		iP = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = iP
		iQ = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(k))) = iQ
		iR = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = iR
		fv = Fn2075(m, k+16, k)
		a = m.M
		T = fv
		goto f
	}
bx:
	if b0 != bZ {
		T = 0
		goto f
	}
	kr = *(*float64)(unsafe.Add(a, uint32(E)))
	ks = *(*float64)(unsafe.Add(a, uint32(A)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(kr) == base.I32_trunc_sat_f64_u(ks))
	goto f
aU:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	b1 = fy
	goto aV
aW:
	fG = Fn1985(m, b3, 7)
	a = m.M
	V = fG
	goto aX
aY:
	b6 = b4
	goto aZ
aS:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cb = fU
	goto aT
aI:
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	cc = f1
	goto aJ
aK:
	f9 = Fn1985(m, ce, 7)
	a = m.M
	Y = f9
	goto aL
aM:
	ch = cf
	goto aN
az:
	gu = Fn1985(m, cn, 7)
	a = m.M
	ab = gu
	goto aA
aB:
	cq = co
	goto aC
aD:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(cr)
	goto c
ao:
	gQ = Fn1985(m, cw, 7)
	a = m.M
	ae = gQ
	goto ap
aq:
	cz = cx
	goto ar
as:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(cA)
	goto c
ad:
	g9 = Fn1985(m, cF, 7)
	a = m.M
	ah = g9
	goto ae
af:
	cI = cG
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(cJ)
	goto c
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_s(d)
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ay
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = az
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aA
	ea = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aA
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jF
	Fn286(m, l0, b+912, b+896, b+880, b+864)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto c
Z:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jE
	hp = Fn2087(m, b+944, b+928)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if hp != 1 {
		goto b
	}
	goto j
u:
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j3
	Fn2092(m, b+4080, b+112, 102032, 1156392)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+4088))
	if hT != 7 {
		goto d
	}
	kD = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	if base.I32_trunc_sat_f64_u(kD) != 0 {
		goto d
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j5
	Fn2092(m, b+4080, b+96, 101816, 1156464)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	if ek != 1 {
		goto by
	}
	if base.F64_ne(es, base.F64_convert_i32_s(d)) != 0 {
		goto d
	}
bz:
	kh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kI = *(*float64)(unsafe.Add(a, uint32(l2)))
	eo = kh
	et = kI
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eo
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = et
	goto S
h:
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jQ
	Fn2092(m, b+1968, b+160, 90312, 1156320)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 4611686018427387904
	ef = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ef
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if jR != ef {
		goto bB
	}
	kB = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_lt(kB, float64(2)) != 0 {
		goto e
	}
	goto u
H:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jO
	hu = Fn2087(m, b+192, b+176)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu < 1 {
		goto e
	}
	goto h
bB:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jV
	hx = Fn2087(m, b+144, b+128)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx != 1 {
		goto u
	}
	goto e
I:
	hF = Fn1985(m, cP, 7)
	a = m.M
	ak = hF
	goto J
K:
	cS = cQ
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(cU)
	goto R
d:
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j7
	Fn2092(m, b+4080, b+80, 90312, 1156536)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	kE = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ka
	Fn2092(m, b+4080, b+64, 102008, 1156608)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	kF = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	if 33030144 <= uint32(b+4080) {
		goto v
	}
	hX = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(hX-(b+4080)) < 131073 {
		goto v
	}
	Fn465(m, b+4080)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
v:
	cY = b + 1392
	hZ = 4
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ<<1)+uint32(_consts[28]))))
	bq = cZ * 12
	am = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[29])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[30])))
	if uint32(h0) <= uint32(am) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[29]))) = am + c0
	h1 = *(*int32)(unsafe.Add(a, _consts[31]))
	h2 = 7
	*(*uint8)(unsafe.Add(a, uint32(h1+int32(uint32(am)>>4)))) = uint8(h2)
	an = am
bD:
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cY))) = base.F64_convert_i32_u(an)
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = h5 + an
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(hZ)
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(h4)
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = 65536
	c1 = an + 16
	c2 = 2147483647
	if uint32(c1) < uint32(c2) {
		goto bE
	}
	c3 = c2
bF:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = c3
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	kG = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	h = c4 + base.I32_trunc_sat_f64_u(kG)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(j8)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(kb)
	h6 = 1793
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(h6)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = kF
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = kE
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	h7 = 4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(h7)
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[36])))
	if c5 != 0 {
		goto bG
	}
	h8 = 0
	h9 = m.G0
	s = h9 - 32
	m.G0 = s
	ia = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[37])))
	br = Fn2053(m, L, L)
	a = m.M
	c6 = L << 3
	if c6 == h8 {
		goto bH
	}
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	ib = *(*int32)(unsafe.Add(a, uint32(bs+br)+4))
	base.MemoryCopy(m, bs+ib, bs+102072, c6)
bH:
	if L < 1 {
		goto bI
	}
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = 102072
	bu = ic
	bv = id
bJ:
	el = *(*int64)(unsafe.Add(a, uint32(bv+bt)))
	if el&-8796093022208 != -1618481116086272 {
		c7 = bv
		goto bK
	}
	ie = Fn2062(m, base.I32_wrap_i64(el))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(ie)
	em = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = em
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = em
	kc = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = kc
	Fn2059(m, br, bu, s)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = ig
bK:
	c8 = bu + 1
	if L != c8 {
		bt = bt + 8
		bu = c8
		bv = c7
		goto bJ
	}
bI:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(br)
	en = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = en
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kf
	Fn994(m, b+4048, b+48, 1058328, b+32)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
bL:
	kH = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	eo = kg
	et = kH
	goto bA
by:
	if base.I32_wrap_i64(ek) != 1 {
		goto d
	}
	if d == base.I32_trunc_sat_f64_u(es) {
		goto bz
	}
	goto d
bC:
	h3 = Fn1985(m, c0, 7)
	a = m.M
	an = h3
	goto bD
bE:
	c3 = c1
	goto bF
bG:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(c5)
	goto bL
}
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var de, b, n, df, dg, dh, di, a0, dj, dk, dl, dm, dn, ai, a1, d int32
	var t, O, do, aj, B, a2, a3, a4, a5, P, a6, dp, dq, a7, a8, C int32
	var ak, dr, a9, ds, ba, bb, dt, bc, Q, du, al, am, R, bd, be, dv int32
	var S, an, T, dw, bf, D, bg, bh, dx, bi, bj, dy, bk, ao, dz, dA int32
	var bl, ap, bm, bn, E, bo, dB, dC, aq, ar, as, dD, bp, dE, u, dF int32
	var bq, dG, dH, dI, U, at, dJ, dK, br, bs, bt, bu, bv, V, dL, au int32
	var av, dM, bw, bx, dN, W, by, dO, bz, bA, dP, bB, bC, aw, bD, dQ int32
	var dR, dS, dT, bE, dU, dV, dW, dX, bF, dY, dZ, d0, d1, bG, d2, d3 int32
	var d4, c, F, o, d5, ax, ay, d6, d7, d8, bH, v, f, bI, az, d9 int32
	var ea, eb, ec, ed, ee, ef, bJ, bK, aA, eg, eh, ei, ej, ek, el, aB int32
	var g, X, aC, aD, w, bL, bM, bN, bO, Y, bP, em, en, bQ, bR, G int32
	var aE, eo, bS, ep, bT, aF, aG, Z, bU, bV, bW, aa, aH, ab, eq, bX int32
	var H, bY, bZ, er, b0, b1, es, b2, aI, et, eu, b3, aJ, b4, b5, I int32
	var b6, ev, ew, aK, aL, aM, ex, b7, ey, x, ez, b8, eA, eB, eC, ac int32
	var aN, eD, eE, b9, ca, cb, cc, cd, ad, eF, aO, aP, eG, ce, cf, eH int32
	var ae, cg, eI, ch, ci, eJ, cj, ck, aQ, cl, eK, eL, eM, cm, eN, eO int32
	var cn, eP, eQ, eR, co, h, e, p, af, cp, cq, cr, aR, eS, eT, eU int32
	var eV, eW, eX, cs, ct, cu, eY, eZ, cv, cw int32
	var J, e0, K, i, e1, L, y, e2, e3, e4, cx, e5, q, aS, cy, cz float64
	var cA, cB, e6, cC, j, r, z, e7, e8, e9, cD, aT, fa, cE, fb float64
	var ag, fc, fd, fe, ff, fg, fh, fi, cF, cG, fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, A, fu, fv, fw, fx, ah, k, cH, fy, fz, fA int64
	var fB, cI, cJ, fC, fD, cK, fE, fF, cL, fG, fH, fI, fJ, fK, cM, fL int64
	var fM, cN, cO, fN, fO, fP, fQ, fR, fS, fT, aU, fU, fV, cP, fW, fX int64
	var fY, fZ, f0, f1, aV, f2, f3, f4, cQ, s, cR, cS, f5, f6, f7, f8 int64
	var f9, cT, cU, ga, gb, cV, aW, gc, cW, cX, gd, ge, cY, cZ, gf, gg int64
	var c0, gh, gi, c1, c2, c3, gj, gk, aX, gl, c4, l, c5, gm, gn, c6 int64
	var gp, gq, c7, gr, gs, c8, gt, gu, gv, gw, gx, c9, gy, gz, aY, gA int64
	var gB, gC, aZ, gD, gE, gF, gG, gH, gI, da, db, gJ, gK, dc, gL, gM int64
	var gN, gO, N, dd, gP, gQ, gR int64
	de = m.G0
	b = de - 928
	m.G0 = b
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = base.I32_wrap_i64(ag)
	switch n {
	case 0:
		goto O
	default:
	case 7:
		goto P
	case 9:
		goto Q
	case 33:
		goto R
	}
	if 4294967283 < uint32(n+-92) {
		goto k
	}
	switch n + -67 {
	case 0, 5:
		goto k
	case 1, 2, 3, 4:
		goto q
	default:
	}
	if n == 195 {
		goto k
	}
	if n != 36 {
		goto q
	}
k:
	fl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fo
	Fn647(m, l0, b+704, b+688)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
d:
	m.G0 = b + 928
	return
r:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fx
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = A
	ai = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(A) != 7 {
		goto b
	}
	a1 = base.I32_trunc_sat_f64_u(K)
	if a1 == 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+824))
	i = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	t = d + a1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if O != 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = K
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = do * 20
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a2 = aj + B
	if base.I32_wrap_i64(k) != 5 {
		goto T
	}
	if aj < 1 {
		goto b
	}
	a3 = base.I32_trunc_sat_f64_u(i)
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto U
	}
	a5 = a4
V:
	P = B
W:
	a6 = d + P
	dp = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if dp != a5 {
		goto X
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(a6+18))))
	if dq&255 == 5 {
		u = P
		goto g
	}
X:
	a7 = P + 20
	if a7 < a2 {
		P = a7
		goto W
	}
b:
	if ai != 7 {
		goto Y
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cL
	fG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fG
	bD = base.I32_wrap_i64(cL)
	if bD == 7 {
		goto s
	}
	if bD != 33 {
		goto Z
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fI
	Fn655(m, b+896, b+496)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
t:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cN
	if base.I32_wrap_i64(cN) != 0 {
		goto l
	}
	dV = Fn966(m)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(dV)
l:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if base.I32_wrap_i64(cP) != 33 {
		goto aa
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f1
	Fn652(m, l0, b+32, b+16, b)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto d
u:
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ft = *(*int64)(unsafe.Add(a, uint32(b)+904))
	K = e0
	A = ft
	goto r
ab:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fs
	Fn572(m, b+896, b+672)
	a = m.M
	goto u
m:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fq
	Fn653(m, b+896, b+656)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto u
n:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = J
	goto m
Q:
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = di + base.I32_trunc_sat_f64_u(J)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+20)))
	if dj != 0 {
		goto n
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fi&4294967167 != 67 {
		goto n
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cF
	cG = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cG
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	dk = Fn2075(m, b+784, b+768)
	a = m.M
	if dk == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	dl = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dl)
	goto d
O:
	Fn1983(m, 42, 256)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if base.I32_trunc_sat_f64_u(J) != 0 {
		K = J
		A = ag
		goto r
	}
	Fn1983(m, 42, 256)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fh
	Fn652(m, l0, b+752, b+736, b+720)
	a = m.M
	df = m.ExcPending
	if df == 0 {
		goto d
	}
a:
	return
q:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = J
	if uint32(n+-38) < 11 {
		goto m
	}
	switch n + -6 {
	case 0, 3:
		goto m
	default:
		goto ab
	}
e:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gK
	p = h + -1
	fa = *(*float64)(unsafe.Add(a, uint32(b)+848))
	af = e + base.I32_trunc_sat_f64_u(fa)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(af)+6)))
	if cp != 0 {
		goto ac
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cr = p * 20
	aR = e + cq + cr
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+16))))
	if eS&1 == 0 {
		goto ad
	}
	cs = cr + 8
	ct = cq
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 6
	cu = *(*int32)(unsafe.Add(a, uint32(e+cs+ct)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cu)
	if cu != 0 {
		goto af
	}
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(l0))) = dc
	goto d
ag:
	h = at + 1
	e = d
	goto e
v:
	if aw != 0 {
		h = aw
		e = d
		goto e
	}
	goto b
w:
	if base.F64_lt(y, float64(0)) != 0 {
		goto ah
	}
	bB = 2147483647
ai:
	if base.F64_ne(y, y) != 0 {
		goto aj
	}
	bC = bB
ak:
	aw = bC
	goto v
S:
	if base.I32_wrap_i64(k) != 5 {
		goto al
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bq == 0 {
		goto b
	}
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[32]))
	dI = *(*int32)(unsafe.Add(a, uint32(d+dH+O*24)+8))
	U = dI + d + 17
	at = dG
am:
	dJ = *(*int32)(unsafe.Add(a, uint32(U+-5)))
	if dJ != base.I32_trunc_sat_f64_u(i) {
		goto an
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dK&255 == 5 {
		goto ag
	}
an:
	br = at + 1
	if bq != br {
		U = U + 12
		at = br
		goto am
	}
	goto b
g:
	if u == 0 {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(u-dF), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aw = base.I32_trunc_sat_f64_s(y)
	goto v
T:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a8&8 != 0 {
		goto ao
	}
	if aj < 1 {
		goto b
	}
	C = B
ap:
	ak = d + C
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if dr != l3 {
		goto aq
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if a9 == base.I32_trunc_sat_f64_u(i) {
		u = C
		goto g
	}
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(ak+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(a9)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cH
	fy = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fz
	ds = Fn2075(m, b+560, b+544)
	a = m.M
	if ds != 0 {
		u = C
		goto g
	}
aq:
	ba = C + 20
	if ba < a2 {
		C = ba
		goto ap
	}
	goto b
U:
	a5 = a3
	goto V
ao:
	if a8&32 == 0 {
		goto ar
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fB
	bb = b + 912
	dt = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	e1 = *(*float64)(unsafe.Add(a, uint32(b+608)))
	Q = bc + base.I32_trunc_sat_f64_u(e1)
	du = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	al = bc + du
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+19)))
	R = am & 31
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	be = int32(1) << (uint(am) % 32)
	if be < 16 {
		S = dt
		goto x
	}
	if 15 < uint32(R) {
		goto as
	}
	L = base.F64_convert_i32_u(int32(5) << (uint(R) % 32))
at:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto y
	}
	S = base.I32_trunc_sat_f64_s(L)
x:
	an = int32(int64(al) + int64(int32(20)<<(uint(am)%32)))
	if S == 0 {
		goto au
	}
	base.MemoryFill(m, an, int32(0), S)
au:
	if bd < 1 {
		goto av
	}
	T = 0
aw:
	dw = *(*int32)(unsafe.Add(a, uint32(al+T*20)))
	bf = dw
ax:
	D = bf & int32(int64(int32(2)<<(uint(R)%32))+int64(int32(-1)))
	if be < 32769 {
		goto ay
	}
	bg = 2
	bh = an + int32(uint32(D)>>(uint(bg)%32))*20 + D<<(uint(bg)%32)&12
	dx = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dx != 0 {
		goto z
	}
	bi = T + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	ao = bi
az:
	if ao != bd {
		T = ao
		goto aw
	}
av:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(bb))) = cI
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = cI
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	dA = dz & 223
	*(*uint8)(unsafe.Add(a, uint32(Q)+4)) = uint8(dA)
ar:
	bl = d + B
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+19)))
	bm = int32(int64(bl) + int64(int32(20)<<(uint(ap)%32)))
	bn = l3
aA:
	E = bn & int32(int64(int32(2)<<(uint(ap)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ap)%32) < 32769 {
		goto aB
	}
	bo = 2
	dB = *(*int32)(unsafe.Add(a, uint32(bm+int32(uint32(E)>>(uint(bo)%32))*20+E<<(uint(bo)%32)&12)))
	aq = dB
aC:
	if aq == 0 {
		goto b
	}
	ar = B + -20 + aq*20
	as = d + ar
	dD = *(*int32)(unsafe.Add(a, uint32(as)))
	if dD != l3 {
		goto aD
	}
	bp = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bp == base.I32_trunc_sat_f64_u(i) {
		u = ar
		goto g
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(as)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cJ
	fC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fD
	dE = Fn2075(m, b+592, b+576)
	a = m.M
	if dE != 0 {
		u = ar
		goto g
	}
aD:
	bn = E + 1
	goto aA
y:
	dv = Fn1972(m, L)
	a = m.M
	S = dv
	goto x
as:
	L = base.F64_convert_i32_s(int32(10) << (uint(R) % 32))
	goto at
aE:
	bk = T + 1
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(bk)
	ao = bk
	goto az
z:
	bf = D + 1
	goto ax
ay:
	bj = an + D>>3*20 + D<<1&14
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if dy == 0 {
		goto aE
	}
	goto z
aB:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bm+E>>3*20+E<<1&14))))
	aq = dC
	goto aC
al:
	if O == 1 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, _consts[32]))
	bt = O * 24
	bu = bs + bt
	bv = d + bu
	V = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+6)))
	if 11 < uint32(V) {
		goto aF
	}
	if V == 0 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	au = d + dL + 8
	av = 0
aG:
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if dM == l3 {
		goto aH
	}
	bw = av + 1
	if V != bw {
		au = au + 12
		av = bw
		goto aG
	}
	goto b
A:
	dO = *(*int32)(unsafe.Add(a, uint32(d+by+bt)+8))
	bz = d + dO + W*12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA == base.I32_trunc_sat_f64_u(i) {
		h = W
		e = d
		goto e
	}
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(bz+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bA)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cK
	fE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fF
	dP = Fn2075(m, b+640, b+624)
	a = m.M
	if dP == 0 {
		goto b
	}
	h = W
	e = d
	goto e
aH:
	W = av + 1
	by = bs
	goto A
aF:
	bx = Fn1179(m, bu, V, l3)
	a = m.M
	if bx == 0 {
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, _consts[32]))
	W = bx
	by = dN
	goto A
ah:
	bB = -2147483648
	goto ai
aj:
	bC = 0
	goto ak
Y:
	if A == 0 {
		goto aI
	}
	if A != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(K) != 0 {
		goto B
	}
aI:
	Fn1030(m, b+864, ai)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto l
s:
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bE = dT + base.I32_trunc_sat_f64_u(e2)
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(bE)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fL
	dU = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(dU)
	goto t
Z:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fK
	Fn653(m, b+912, b+480)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dS == 7 {
		goto s
	}
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	goto t
B:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cO
	fN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fN
	bF = base.I32_wrap_i64(cO)
	if bF == 7 {
		goto C
	}
	if bF != 33 {
		goto aJ
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fP
	Fn655(m, b+896, b+528)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	cx = e3
	aU = fQ
aK:
	if base.I32_wrap_i64(aU) == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cx
aL:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fV
	goto l
D:
	Fn1030(m, b+912, ai)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aL
C:
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bG = d1 + base.I32_trunc_sat_f64_u(e4)
	fT = int64(*(*uint8)(unsafe.Add(a, uint32(bG)+5)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	cx = base.F64_convert_i32_s(d2)
	aU = fT
	goto aK
aJ:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fS
	Fn653(m, b+912, b+512)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if d0 != 7 {
		goto D
	}
	goto C
aa:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	q = e5
	aV = cP
aM:
	F = base.I32_wrap_i64(aV)
	if F == 7 {
		c4 = aV
		cC = q
		goto E
	}
	if F == 36 {
		goto aN
	}
	if F != 72 {
		goto f
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f3
	o = Fn793(m, b+352)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if o == -1 {
		goto aO
	}
	ax = base.I32_trunc_sat_f64_u(q)
	ay = c + ax
	d6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(d6) <= uint32(o) {
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(d7) <= uint32(o) {
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	f4 = *(*int64)(unsafe.Add(a, uint32(c+d8+o<<3)))
	if f4 == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ax)
	aS = base.F64_convert_i32_s(o)
	if -1 < o {
		v = o
		goto aP
	}
	if base.F64_gt(aS, float64(0)) != 0 {
		goto aQ
	}
	bH = 0
aR:
	v = bH
aP:
	if 2147483646 < uint32(v) {
		goto F
	}
	if base.F64_ne(aS, base.F64_convert_i32_u(v)) != 0 {
		goto F
	}
	f = b + 832
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bI + ax
	d9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(d9) <= uint32(v) {
		goto aS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(v) < uint32(ea) {
		goto aT
	}
aS:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cQ
	*(*int64)(unsafe.Add(a, uint32(f))) = cQ
h:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	goto d
aU:
	h = aN + 1
	e = c
	goto e
o:
	db = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto d
E:
	aB = base.I32_trunc_sat_f64_u(cC)
	if c4 != 7 {
		goto aV
	}
	if aB == 0 {
		goto o
	}
aV:
	if aB == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+824))
	j = *(*float64)(unsafe.Add(a, uint32(b)+816))
	g = c + aB
	X = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if X != 0 {
		goto aW
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = aC * 20
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = aD + w
	if base.I32_wrap_i64(l) != 5 {
		goto aX
	}
	if aD < 1 {
		goto c
	}
	bM = base.I32_trunc_sat_f64_u(j)
	bN = 2147483647
	if uint32(bM) < uint32(bN) {
		goto aY
	}
	bO = bN
aZ:
	Y = w
a0:
	bP = c + Y
	em = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	if em != bO {
		goto a1
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bP+18))))
	if en&255 == 5 {
		x = Y
		goto i
	}
a1:
	bQ = Y + 20
	if bQ < bL {
		Y = bQ
		goto a0
	}
c:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c8
	gt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gt
	cl = base.I32_wrap_i64(c8)
	if cl == 7 {
		goto G
	}
	if cl != 33 {
		goto a2
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gv
	Fn655(m, b+896, b+112)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
H:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gz
	aY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aY
	if base.I32_wrap_i64(aY) != 0 {
		aZ = aY
		goto a3
	}
	Fn1030(m, b+912, F)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gB
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cn = base.I32_trunc_sat_f64_u(q)
	if base.I32_trunc_sat_f64_u(e8) == cn {
		goto a4
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	aZ = gC
a3:
	if base.I32_wrap_i64(aZ) == 33 {
		goto a5
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	co = base.I32_trunc_sat_f64_u(q)
	aT = e9
	da = aZ
a6:
	if co != base.I32_trunc_sat_f64_u(aT) {
		q = aT
		aV = da
		goto aM
	}
	goto o
f:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gk
	Fn653(m, b+912, b+272)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aX
	gl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gl
	if aX == 0 {
		goto o
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	c4 = aX
	cC = e6
	goto E
aN:
	cz = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 0
	bJ = base.I32_trunc_sat_f64_u(q)
	bK = *(*int32)(unsafe.Add(a, uint32(c+bJ)))
	gc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	aA = Fn793(m, b+464)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if aA == -1 {
		goto a7
	}
	if bK <= aA {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bJ)
	cA = base.F64_convert_i32_s(aA)
	if F != 195 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cA
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cW
	cX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cX
	gd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cX
	ge = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ge
	Fn688(m, b+896, b+416, b+400)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
p:
	cB = *(*float64)(unsafe.Add(a, uint32(b)+896))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(c3) != 0 {
		goto a9
	}
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto f
	}
a9:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*float64)(unsafe.Add(a, uint32(l0))) = cB
	goto d
aO:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if base.I32_wrap_i64(cT) != 195 {
		goto f
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cy
	ed = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cy))))
	if ed != 6 {
		goto f
	}
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cU
	ga = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gb
	cV = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cU
	ee = Fn2075(m, b+304, b+288)
	a = m.M
	if ee == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	ef = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(q))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ef)
	goto d
aQ:
	bH = -1
	goto aR
F:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aS
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cS
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cS
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f7
	Fn647(m, b+832, b+336, b+320)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto h
aT:
	eb = *(*int32)(unsafe.Add(a, uint32(az)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bI+eb+v<<3)))
	if s == 0 {
		cR = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = cR
		*(*int64)(unsafe.Add(a, uint32(f))) = cR
		goto h
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = s
		goto h
	}
	if s&4398046511104 != 0 {
		Fn1964(m, f, s)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto h
j:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c2
	goto p
a7:
	if base.I32_wrap_i64(aW) != 195 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cz
	ej = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cz))))
	if ej != 6 {
		goto j
	}
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c0
	gh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gi
	c1 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c0
	ek = Fn2075(m, b+384, b+368)
	a = m.M
	if ek == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(bK)
	goto p
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cA
	cY = 67
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cY
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cZ
	gf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cZ
	gg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gg
	Fn688(m, b+896, b+448, b+432)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto p
I:
	if aQ != 0 {
		h = aQ
		e = c
		goto e
	}
	goto c
J:
	if base.F64_lt(z, float64(0)) != 0 {
		goto ba
	}
	cj = 2147483647
bb:
	if base.F64_ne(z, z) != 0 {
		goto bc
	}
	ck = cj
bd:
	aQ = ck
	goto I
aW:
	if base.I32_wrap_i64(l) != 5 {
		goto be
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b8 == 0 {
		goto c
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[32]))
	eC = *(*int32)(unsafe.Add(a, uint32(c+eB+X*24)+8))
	ac = c + 17 + eC
	aN = eA
bf:
	eD = *(*int32)(unsafe.Add(a, uint32(ac+-5)))
	if eD != base.I32_trunc_sat_f64_u(j) {
		goto bg
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if eE&255 == 5 {
		goto aU
	}
bg:
	b9 = aN + 1
	if b8 != b9 {
		ac = ac + 12
		aN = b9
		goto bf
	}
	goto c
i:
	if x == 0 {
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-ez), float64(20)), float64(1))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aQ = base.I32_trunc_sat_f64_s(z)
	goto I
aX:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bR&8 != 0 {
		goto bh
	}
	if aD < 1 {
		goto c
	}
	G = w
bi:
	aE = c + G
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if eo != l3 {
		goto bj
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if bS == base.I32_trunc_sat_f64_u(j) {
		x = G
		goto i
	}
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(aE+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bS)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c5
	gm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gn
	ep = Fn2075(m, b+192, b+176)
	a = m.M
	if ep != 0 {
		x = G
		goto i
	}
bj:
	bT = G + 20
	if bT < bL {
		G = bT
		goto bi
	}
	goto c
aY:
	bO = bM
	goto aZ
bh:
	if bR&32 == 0 {
		goto bk
	}
	aF = c + w
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+19)))
	Z = aG & 31
	bU = int32(1) << (uint(aG) % 32)
	if bU < 16 {
		aa = 0
		goto K
	}
	if 15 < uint32(Z) {
		goto bl
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(Z) % 32))
bm:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aa = base.I32_trunc_sat_f64_s(r)
K:
	aH = int32(int64(aF) + int64(int32(20)<<(uint(aG)%32)))
	if aa == 0 {
		goto bn
	}
	base.MemoryFill(m, aH, int32(0), aa)
bn:
	if aC < 1 {
		goto bo
	}
	ab = 0
bp:
	eq = *(*int32)(unsafe.Add(a, uint32(aF+ab*20)))
	bX = eq
bq:
	H = bX & int32(int64(int32(2)<<(uint(Z)%32))+int64(int32(-1)))
	if bU < 32769 {
		goto br
	}
	bY = 2
	bZ = aH + int32(uint32(H)>>(uint(bY)%32))*20 + H<<(uint(bY)%32)&12
	er = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if er != 0 {
		goto M
	}
	b0 = ab + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	aI = b0
bs:
	if aI != aC {
		ab = aI
		goto bp
	}
bo:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	eu = et & 223
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(eu)
bk:
	b3 = c + w
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+19)))
	b4 = int32(int64(b3) + int64(int32(20)<<(uint(aJ)%32)))
	b5 = l3
bt:
	I = b5 & int32(int64(int32(2)<<(uint(aJ)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aJ)%32) < 32769 {
		goto bu
	}
	b6 = 2
	ev = *(*int32)(unsafe.Add(a, uint32(b4+int32(uint32(I)>>(uint(b6)%32))*20+I<<(uint(b6)%32)&12)))
	aK = ev
bv:
	if aK == 0 {
		goto c
	}
	aL = w + -20 + aK*20
	aM = c + aL
	ex = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ex != l3 {
		goto bw
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if b7 == base.I32_trunc_sat_f64_u(j) {
		x = aL
		goto i
	}
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(b7)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c6
	gp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gq
	ey = Fn2075(m, b+224, b+208)
	a = m.M
	if ey != 0 {
		x = aL
		goto i
	}
bw:
	b5 = I + 1
	goto bt
L:
	if base.F64_lt(r, float64(0)) != 0 {
		goto bx
	}
	bV = 2147483647
by:
	if base.F64_ne(r, r) != 0 {
		goto bz
	}
	bW = bV
bA:
	aa = bW
	goto K
bl:
	r = base.F64_convert_i32_s(int32(10) << (uint(Z) % 32))
	goto bm
bx:
	bV = -2147483648
	goto by
bz:
	bW = 0
	goto bA
bB:
	b2 = ab + 1
	*(*uint16)(unsafe.Add(a, uint32(b1))) = uint16(b2)
	aI = b2
	goto bs
M:
	bX = H + 1
	goto bq
br:
	b1 = aH + H>>3*20 + H<<1&14
	es = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if es == 0 {
		goto bB
	}
	goto M
bu:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(b4+I>>3*20+I<<1&14))))
	aK = ew
	goto bv
be:
	if X == 1 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, _consts[32]))
	cb = X * 24
	cc = ca + cb
	cd = c + cc
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+6)))
	if 11 < uint32(ad) {
		goto bC
	}
	if ad == 0 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	aO = c + eF + 8
	aP = 0
bD:
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if eG == l3 {
		goto bE
	}
	ce = aP + 1
	if ad != ce {
		aO = aO + 12
		aP = ce
		goto bD
	}
	goto c
N:
	eI = *(*int32)(unsafe.Add(a, uint32(c+cg+cb)+8))
	ch = c + eI + ae*12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci == base.I32_trunc_sat_f64_u(j) {
		h = ae
		e = c
		goto e
	}
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(ch+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(ci)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c7
	gr = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gs
	eJ = Fn2075(m, b+256, b+240)
	a = m.M
	if eJ == 0 {
		goto c
	}
	h = ae
	e = c
	goto e
bE:
	ae = aP + 1
	cg = ca
	goto N
bC:
	cf = Fn1179(m, cc, ad, l3)
	a = m.M
	if cf == 0 {
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, _consts[32]))
	ae = cf
	cg = eH
	goto N
ba:
	cj = -2147483648
	goto bb
bc:
	ck = 0
	goto bd
G:
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cm = c + base.I32_trunc_sat_f64_u(e7)
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(cm)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gy
	eN = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(eN)
	goto H
a2:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gx
	Fn653(m, b+912, b+96)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if eM == 7 {
		goto G
	}
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c9
	goto H
a4:
	eQ = Fn966(m)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	cD = base.F64_convert_i32_u(eQ)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cD
	co = cn
	aT = cD
	da = 7
	goto a6
a5:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gI
	Fn652(m, l0, b+80, b+64, b+48)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto d
bF:
	eZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cv = e + eZ
	cw = p << 3
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(cv+p+cw&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gR
	fb = *(*float64)(unsafe.Add(a, uint32(cv+cw+p&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = fb
	goto d
ad:
	cE = *(*float64)(unsafe.Add(a, uint32(aR)+8))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+17)))
	if N != 58 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = N
	dd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dd
	Fn2072(m, b+912, b+128)
	a = m.M
	gP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gQ
	goto d
ac:
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[32]))
	eV = *(*int32)(unsafe.Add(a, uint32(e+eU+cp*24)+8))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(e+eV+p*12+16))))
	if eW&1 == eT {
		goto bF
	}
	eX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cs = p<<3 + p&-8 + 8
	ct = eX
	goto ae
af:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gO
	Fn1302(m, l0, b+160, b+144)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto d
bG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(l0))) = cE
	goto d
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, cs, r, J, ak, h, al, ct, cu, am, an, cv, cw, K, ao int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, ap, v, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, aq, ar, as, cV, cW, at int64
	var cX, cY, cZ, au, av, aw, ax, c0, c1, ay, az, c2, c3, aA, aB, c4 int64
	var c5, aC, aD, c6, c7, c8, c9, aE, aF, da, db, aG, aH, dc, dd, de int64
	var df, dg, dh, aI, aJ, di, dj, aK, aL, aM, aN, dk, dl, aO, aP, dm int64
	var dn, aQ, do, dp, aR, aS, dq, dr, aT, aU, ds, dt, aV, du, dv, aW int64
	var aX, dw, dx, aY, aZ, a0, a1, dy, dz, dA, dB, a2, a3, dC, dD, L int64
	var dE, dF, dG, N, a4, a5, a6, dH, dI, dJ, dK, dL, a7, a8, dM, dN int64
	var O, dO, dP, dQ, P, a9, ba, bb, dR, dS, dT, dU, dV, bc, bd, dW int64
	var dX, Q, dY, dZ, d0, R, be, bf, bg, d1, d2, d3, d4, d5, bh, d6 int64
	var d7, bi, bj, d8, d9, S, bk, ea, eb, bl, bm, ec, ed, T, bn, bo int64
	var ee, ef, bp, bq, br, bs, bt, eg, eh, ei, ej, ek, bu, bv, el, em int64
	var en, eo, bw, bx, ep, eq, by, bz, er, es, bA, et, eu, ev, ew, ex int64
	var bB, bC, ey, ez, bD, eA, eB, eC, eD, eE, eF, eG int64
	var eH, b, w, i, eI, eJ, eK, bE, eL, eM, eN, bF, eO, eP, eQ, x int32
	var eR, eS, bG, eT, eU, eV, eW, eX, eY, eZ, e0, bH, bI, bJ, U, y int32
	var e1, e2, e3, z, V, bK, bL, bM, e4, bN, bO, bP, e5, bQ, bR, bS int32
	var bT, e6, bU, bV, bW, e7, bX, bY, bZ, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, W, fo, fp, fq, A, X, fr int32
	var fs, Y, ft, fu, fv, B, Z, fw, fx, aa, fy, fz, fA, C, ab, fB int32
	var fC, fD, fE, ac, fF, fG, fH, D, fI, fJ, ad, fK, fL, fM, E, fN int32
	var s, j, fO, d, b0, b1, fP, F, fQ, fR, t, k, fS, e, b2, b3 int32
	var fT, G, u, l, fU, f, b4, b5, fV, H, fW, fX, fY, fZ, f0 int32
	var f1, f2, I, ae, b6, f3, f4, f5, f6, b7, n, o, p, q, f7, f8 float64
	var b8, b9, ca, cb, af, cc, cd, ce, cf, ag, cg, ch, ci, cj, ah, f9 float64
	var ga, ck, cl, cm, cn, ai, co, cp, cq, cr, aj, gb, gc, gd, ge, gf float64
	var gg, gh, gi, gj, gk, gl, gm float64
	c = 0
	eH = m.G0
	b = eH - 2080
	m.G0 = b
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = w + base.I32_trunc_sat_f64_u(f1)
	eI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(eI) < 2 {
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(eJ) < 2 {
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = *(*int64)(unsafe.Add(a, uint32(w+eK)+8))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	ae = base.F64_reinterpret_i64(g)
	J = 1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = ae
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if eL == 0 {
		goto F
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eM != 0 {
		goto G
	}
F:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ak
d:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cu
	am = 4675768854629056512
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = an
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = an
	Fn1182(m, b+2064, b+1312, b+1296)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	K = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	ao = K & 4294967295
	if ao != 0 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(b6) != 0 {
		goto t
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	Fn664(m, l0, b+16, b)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
e:
	m.G0 = b + 2080
	return
H:
	Fn1983(m, 42, 52632)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1983(m, 42, 52528)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1983(m, 42, 52320)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn1983(m, 42, 52256)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn1983(m, 42, 52160)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	bI = 7
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<1)+uint32(_consts[28]))))
	U = bH * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[29])))
	e1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[30])))
	if uint32(e1) <= uint32(y) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[29]))) = y + bJ
	e2 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*uint8)(unsafe.Add(a, uint32(e2+int32(uint32(y)>>4)))) = uint8(bI)
	z = y
N:
	V = w + z
	*(*int64)(unsafe.Add(a, uint32(V))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	bK = z + 16
	bL = 2147483647
	if uint32(bK) < uint32(bL) {
		goto O
	}
	bM = bL
P:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bM
	av = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = av
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aw
	b7 = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = b7
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ax
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = av
	Fn604(m, b+2064, b+1152, b+1136)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto u
	}
	bP = base.I32_trunc_sat_f64_s(n)
Q:
	ay = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = az
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = az
	Fn604(m, b+1872, b+1120, b+1104)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto v
	}
	bS = base.I32_trunc_sat_f64_s(o)
R:
	bT = bS | bP
	if bT == 0 {
		goto S
	}
	aA = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aB
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aB
	Fn604(m, b+2064, b+1088, b+1072)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto w
	}
	bW = base.I32_trunc_sat_f64_s(p)
T:
	aC = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aD
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aD
	Fn604(m, b+1872, b+1056, b+1040)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bZ = base.I32_trunc_sat_f64_s(q)
U:
	if bZ|bW != 0 {
		goto L
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c9
	aE = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aF
	da = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aF
	Fn662(m, b+1984, b+1024, b+1008, -1892672149)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aG
	aH = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aG
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = df
	Fn665(m, b+2064, b+992, b+976, b+960, -1892672149)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dh
	aI = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aJ
	di = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dj
	Fn662(m, b+2064, b+944, b+928, 1512546099)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aL
	aM = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aN
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aK
	Fn665(m, b+2064, b+912, b+896, b+880, 1512546099)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aO = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aP
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dn
	Fn662(m, b+1744, b+864, b+848, -1892672149)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if fd != 0 {
		goto V
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.I32_trunc_sat_f64_u(f7) == 0 {
		goto W
	}
V:
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aQ
	do = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dp
	aR = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aQ
	Fn662(m, b+1712, b+832, b+816, -1892672149)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if ff != 6 {
		goto K
	}
W:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aS
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dr
	aT = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aS
	Fn662(m, b+1680, b+800, b+784, 1512546099)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if fh != 0 {
		goto X
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(f8) == 0 {
		goto g
	}
X:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aU
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dt
	aV = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aU
	Fn662(m, b+1648, b+768, b+752, 1512546099)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if fj == 6 {
		goto g
	}
	Fn1983(m, 42, 52288)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn1983(m, 42, 52072)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn1983(m, 42, 51992)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1983(m, 42, 51912)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1983(m, 42, 7248)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if g&4398046511104 == 0 {
		goto aa
	}
	bE = b + 2064
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	I = f2
	r = cs
ab:
	if r == 0 {
		goto c
	}
	if r != 7 {
		ae = I
		J = r
		goto s
	}
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
	ae = I
	J = r
	goto s
aa:
	I = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	r = int64(uint64(g)>>43) & 255
	goto ab
G:
	eN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = *(*int64)(unsafe.Add(a, uint32(w+eN)))
	if h == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = al
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = al
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		bF = b + 2064
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
a:
	return
t:
	if ao != 6 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = K
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cH
	Fn1298(m, b+2000, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cI
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ap
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	x = base.I32_trunc_sat_f64_u(f3)
	v = ap & 4294967295
	if v != 0 {
		goto y
	}
	if x != 0 {
		goto y
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cM
	Fn664(m, b+2064, b+1184, b+1168)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cO
	if x != 0 {
		goto f
	}
ad:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if eU != 0 {
		goto z
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(f4) != 0 {
		goto z
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto e
y:
	bG = base.I32_wrap_i64(v)
	if bG&-129 == 67 {
		goto h
	}
	if bG < 6 {
		goto h
	}
	if base.B2i32(v == 7)&base.B2i32(x == 0) != 0 {
		goto h
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cS
	Fn664(m, b+2064, b+1216, b+1200)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cU
	if v != 0 {
		goto f
	}
	if x != 0 {
		goto f
	}
	goto ad
ac:
	Fn1983(m, 42, 51840)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ar = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = as
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn662(m, b+2064, b+64, b+48, 378559351)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = at
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cX
	if base.I32_wrap_i64(at) != 2 {
		goto ae
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.I32_trunc_sat_f64_u(f5) == 0 {
		goto Z
	}
ae:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cZ
	Fn779(m, b+2064, b+32)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_eq(f6, float64(0)) != 0 {
		goto Y
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
M:
	e3 = Fn1985(m, bJ, bI)
	a = m.M
	z = e3
	goto N
O:
	bM = bK
	goto P
u:
	if base.F64_lt(n, float64(0)) != 0 {
		goto af
	}
	bN = 2147483647
ag:
	if base.F64_ne(n, n) != 0 {
		goto ah
	}
	bO = bN
ai:
	bP = bO
	goto Q
af:
	bN = -2147483648
	goto ag
ah:
	bO = 0
	goto ai
v:
	if base.F64_lt(o, float64(0)) != 0 {
		goto aj
	}
	bQ = 2147483647
ak:
	if base.F64_ne(o, o) != 0 {
		goto al
	}
	bR = bQ
am:
	bS = bR
	goto R
aj:
	bQ = -2147483648
	goto ak
al:
	bR = 0
	goto am
g:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dL
	a7 = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a8
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a8
	Fn662(m, b+2064, b+560, b+544, -2091850227)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = O
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dO
	if 1 < uint64(O+-1) {
		goto an
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	cd = float64(0)
	Z = base.F64_gt(cc, cd) | base.F64_lt(cc, cd)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(Z)
	a9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a9
	ba = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bb
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dT
	Fn665(m, b+2064, b+512, b+496, b+480, -2091850227)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dV
	bc = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dX
	Fn662(m, b+2064, b+464, b+448, 378559351)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = Q
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dY
	if 1 < uint64(Q+-1) {
		goto ao
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	ch = float64(0)
	ab = base.F64_gt(cg, ch) | base.F64_lt(cg, ch)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(ab)
	be = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = be
	bf = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bg
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d3
	Fn665(m, b+2064, b+416, b+400, b+384, 378559351)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d5
	Fn779(m, b+2064, b+368)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if fD != 0 {
		goto C
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(f9) != 0 {
		goto C
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_eq(ga, float64(0)) != 0 {
		goto J
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bh
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d7
	bi = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	Fn662(m, b+1488, b+112, b+96, 378559351)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(bj+-1) {
		goto ap
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) != 1 {
		goto i
	}
b:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eG
	goto e
S:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dv
	aW = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aX
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aX
	Fn662(m, b+2064, b+736, b+720, 344506837)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aZ
	a0 = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a1
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	Fn665(m, b+2064, b+704, b+688, b+672, 344506837)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dB
	a2 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a3
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dD
	Fn662(m, b+2064, b+656, b+640, 1217607948)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = L
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dE
	if 1 < uint64(L+-1) {
		goto aq
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	b9 = float64(0)
	X = base.F64_gt(b8, b9) | base.F64_lt(b8, b9)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(X)
	a4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a4
	a5 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a6
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dJ
	Fn665(m, b+2064, b+608, b+592, b+576, 1217607948)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto g
w:
	if base.F64_lt(p, float64(0)) != 0 {
		goto ar
	}
	bU = 2147483647
as:
	if base.F64_ne(p, p) != 0 {
		goto at
	}
	bV = bU
au:
	bW = bV
	goto T
ar:
	bU = -2147483648
	goto as
at:
	bV = 0
	goto au
x:
	if base.F64_lt(q, float64(0)) != 0 {
		goto av
	}
	bX = 2147483647
aw:
	if base.F64_ne(q, q) != 0 {
		goto ax
	}
	bY = bX
ay:
	bZ = bY
	goto U
av:
	bX = -2147483648
	goto aw
ax:
	bY = 0
	goto ay
aq:
	if base.B2i32(L == 0) != 0 {
		X = 0
		goto D
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dG
	W = b + 624
	N = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if N != 1 {
		goto az
	}
	ca = *(*float64)(unsafe.Add(a, uint32(W)))
	cb = float64(0)
	A = base.F64_gt(ca, cb) | base.F64_lt(ca, cb)
j:
	X = A
	goto D
az:
	af = *(*float64)(unsafe.Add(a, uint32(W)))
	if N&-129 == 67 {
		fo = 0
		fp = *(*int32)(unsafe.Add(a, _consts[0]))
		fq = *(*int32)(unsafe.Add(a, uint32(fp+base.I32_trunc_sat_f64_u(af))))
		A = base.B2i32(fq != fo)
		goto j
	}
	if N == 4 {
		A = base.F64_ne(af, float64(0))
		goto j
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(af) != 0)
	goto j
an:
	if base.B2i32(O == 0) != 0 {
		Z = 0
		goto A
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dQ
	Y = b + 528
	P = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if P != 1 {
		goto aA
	}
	ce = *(*float64)(unsafe.Add(a, uint32(Y)))
	cf = float64(0)
	B = base.F64_gt(ce, cf) | base.F64_lt(ce, cf)
k:
	Z = B
	goto A
aA:
	ag = *(*float64)(unsafe.Add(a, uint32(Y)))
	if P&-129 == 67 {
		ft = 0
		fu = *(*int32)(unsafe.Add(a, _consts[0]))
		fv = *(*int32)(unsafe.Add(a, uint32(fu+base.I32_trunc_sat_f64_u(ag))))
		B = base.B2i32(fv != ft)
		goto k
	}
	if P == 4 {
		B = base.F64_ne(ag, float64(0))
		goto k
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto k
ao:
	if base.B2i32(Q == 0) != 0 {
		ab = 0
		goto B
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	aa = b + 432
	R = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if R != 1 {
		goto aB
	}
	ci = *(*float64)(unsafe.Add(a, uint32(aa)))
	cj = float64(0)
	C = base.F64_gt(ci, cj) | base.F64_lt(ci, cj)
l:
	ab = C
	goto B
aB:
	ah = *(*float64)(unsafe.Add(a, uint32(aa)))
	if R&-129 == 67 {
		fy = 0
		fz = *(*int32)(unsafe.Add(a, _consts[0]))
		fA = *(*int32)(unsafe.Add(a, uint32(fz+base.I32_trunc_sat_f64_u(ah))))
		C = base.B2i32(fA != fy)
		goto l
	}
	if R == 4 {
		C = base.F64_ne(ah, float64(0))
		goto l
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0)
	goto l
C:
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bk
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eb
	bl = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	Fn662(m, b+1456, b+352, b+336, 378559351)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(bm+-1) {
		goto aC
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) != 1 {
		goto m
	}
	goto b
i:
	Fn1983(m, 42, 52416)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if bj == 0 {
		goto i
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d9
	ac = b + 80
	S = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if S != 1 {
		goto aD
	}
	cm = *(*float64)(unsafe.Add(a, uint32(ac)))
	cn = float64(0)
	D = base.F64_gt(cm, cn) | base.F64_lt(cm, cn)
n:
	if D != 0 {
		goto b
	}
	goto i
aD:
	ai = *(*float64)(unsafe.Add(a, uint32(ac)))
	if S&-129 == 67 {
		fF = 0
		fG = *(*int32)(unsafe.Add(a, _consts[0]))
		fH = *(*int32)(unsafe.Add(a, uint32(fG+base.I32_trunc_sat_f64_u(ai))))
		D = base.B2i32(fH != fF)
		goto n
	}
	if S == 4 {
		D = base.F64_ne(ai, float64(0))
		goto n
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0)
	goto n
m:
	bn = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bo
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	Fn662(m, b+2064, b+304, b+288, 378559351)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bq
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = br
	bs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bp
	s = b + 272
	j = b + 256
	fO = m.G0
	d = fO - 32
	m.G0 = d
	bt = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if bt != 1 {
		goto aE
	}
	eg = *(*int64)(unsafe.Add(a, uint32(j)+8))
	gb = *(*float64)(unsafe.Add(a, uint32(s)))
	gc = *(*float64)(unsafe.Add(a, uint32(j)))
	F = base.B2i32(eg == 1) & base.F64_eq(gb, gc)
o:
	m.G0 = d + 32
	if F == 0 {
		goto I
	}
	bu = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bu
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bv
	el = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	Fn662(m, b+2064, b+240, b+224, 1217607948)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eo
	bw = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eq
	Fn662(m, b+1376, b+208, b+192, 1217607948)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	by = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = by
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	er = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = es
	t = b + 176
	k = b + 160
	fS = m.G0
	e = fS - 32
	m.G0 = e
	bA = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if bA != 1 {
		goto aF
	}
	et = *(*int64)(unsafe.Add(a, uint32(k)+8))
	gf = *(*float64)(unsafe.Add(a, uint32(t)))
	gg = *(*float64)(unsafe.Add(a, uint32(k)))
	G = base.B2i32(et == 1) & base.F64_eq(gf, gg)
p:
	m.G0 = e + 32
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bB
	bC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ez
	u = b + 144
	l = b + 128
	fU = m.G0
	f = fU - 32
	m.G0 = f
	bD = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if bD != 1 {
		goto aG
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	gj = *(*float64)(unsafe.Add(a, uint32(u)))
	gk = *(*float64)(unsafe.Add(a, uint32(l)))
	H = base.B2i32(eA == 1) & base.F64_eq(gj, gk)
q:
	m.G0 = f + 32
	if G == 0 {
		goto b
	}
	if H == 0 {
		goto b
	}
	if bT == 0 {
		goto H
	}
	goto b
aC:
	if bm == 0 {
		goto m
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ed
	ad = b + 320
	T = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if T != 1 {
		goto aH
	}
	cq = *(*float64)(unsafe.Add(a, uint32(ad)))
	cr = float64(0)
	E = base.F64_gt(cq, cr) | base.F64_lt(cq, cr)
r:
	if E != 0 {
		goto b
	}
	goto m
aH:
	aj = *(*float64)(unsafe.Add(a, uint32(ad)))
	if T&-129 == 67 {
		fK = 0
		fL = *(*int32)(unsafe.Add(a, _consts[0]))
		fM = *(*int32)(unsafe.Add(a, uint32(fL+base.I32_trunc_sat_f64_u(aj))))
		E = base.B2i32(fM != fK)
		goto r
	}
	if T == 4 {
		E = base.F64_ne(aj, float64(0))
		goto r
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0)
	goto r
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b1 = base.I32_wrap_i64(bt)
	if b1&-129 != 67 {
		goto aI
	}
	if b0&-129 == 67 {
		eh = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = eh
		ei = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = ei
		ej = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(d))) = ej
		ek = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = ek
		fP = Fn2075(m, d+16, d)
		a = m.M
		F = fP
		goto o
	}
aI:
	if b1 != b0 {
		F = 0
		goto o
	}
	gd = *(*float64)(unsafe.Add(a, uint32(s)))
	ge = *(*float64)(unsafe.Add(a, uint32(j)))
	F = base.B2i32(base.I32_trunc_sat_f64_u(gd) == base.I32_trunc_sat_f64_u(ge))
	goto o
aF:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = base.I32_wrap_i64(bA)
	if b3&-129 != 67 {
		goto aJ
	}
	if b2&-129 == 67 {
		eu = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = eu
		ev = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = ev
		ew = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(e))) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ex
		fT = Fn2075(m, e+16, e)
		a = m.M
		G = fT
		goto p
	}
aJ:
	if b3 != b2 {
		G = 0
		goto p
	}
	gh = *(*float64)(unsafe.Add(a, uint32(t)))
	gi = *(*float64)(unsafe.Add(a, uint32(k)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(gh) == base.I32_trunc_sat_f64_u(gi))
	goto p
aG:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b5 = base.I32_wrap_i64(bD)
	if b5&-129 != 67 {
		goto aK
	}
	if b4&-129 == 67 {
		eB = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f))) = eD
		eE = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = eE
		fV = Fn2075(m, f+16, f)
		a = m.M
		H = fV
		goto q
	}
aK:
	if b5 != b4 {
		H = 0
		goto q
	}
	gl = *(*float64)(unsafe.Add(a, uint32(u)))
	gm = *(*float64)(unsafe.Add(a, uint32(l)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(gl) == base.I32_trunc_sat_f64_u(gm))
	goto q
}
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, dg, bj, dh, di, dj, dk, dl, bk, dm, dn, bl, do, bm, dp, dq int64
	var dr, ds, dt, du, dv, bn, dw, dx, bo, V, dy, dz, dA, bp, W, dB int64
	var dC, dD, dE, dF, dG, bq, dH, dI, dJ, dK, dL, dM, dN, u, br, dO int64
	var dP, dQ, bs, bt, dR, dS, dT, dU, dV, dW, dX, bu, dY, dZ, bv, d0 int64
	var d1, bw, X, d2, d3, d4, bx, Y, d5, d6, d7, d8, by, bz, v, bA int64
	var d9, ea, eb, ec, bB, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, Z, aE, aF, es, et, eu, ev, ew, ex, ey, ez, bC int64
	var eA, eB, bD, eC, bE, bF, aa, eD, eE, bG, bH, ab, eF, eG, eH, eI int64
	var bI, ac, eJ, eK, eL, bJ, ad, eM, eN, eO, bK, bL, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, bM, ae, eX, eY, eZ, bN, af, e0, e1, e2, bO, bP int64
	var e3, e4 int64
	var e5, b, w, g, ag, bQ, e6, ah, ai, bR, bS, H, aG, bT, bU, aH int32
	var bV, bW, bX, I, bY, e, bZ, e7, aj, ak, J, b0, b1, K, aI, b2 int32
	var b3, aJ, b4, b5, b6, j, al, b7, d, e8, e9, am, c, fa, fb, fc int32
	var fd, fe, b8, ff, b9, f, fg, fh, fi, fj, ca, fk, cb, cc, L, an int32
	var cd, fl, ao, ap, N, ce, cf, O, aK, cg, ch, aL, ci, cj, ck, aM int32
	var cl, cm, aN, cn, fm, fn, P, aO, co, Q, fo, fp, fq, fr, cp, fs int32
	var cq, cr, aP, aq, aQ, aR, cs, ar, as, ft, fu, fv, ct, fw, aS, aT int32
	var h, fx, fy, fz, fA, cu, fB, fC, fD, fE, cv, aU, fF, fG, cw, cx int32
	var B, o, cy, aV, fH, fI, fJ, fK, cz, at, cA, cB, cC, fL, cD, au int32
	var fM, av, aw, cE, R, cF, cG, S, aW, fN, aX, aY, fO, cH, cI, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, cJ, i, cK, fY, fZ, aZ, f0, f1 int32
	var a0, a1, f2, f3 int32
	var cL, ax, C, k, f4, ay, D, l, f5, E, cM, a2, x, p, cN, cO float64
	var a3, cP, cQ, a4, a5, cR, q, cS, cT, a6, cU, cV, a7, a8, f6, y float64
	var f7, az, F, n, G, cW, cX, cY, r, cZ, c0, a9, c1, c2, ba, bb float64
	var f8, z, bc, f9, c3, bd, s, c4, be, c5, c6, bf, bg, ga, c7, c8 float64
	var T, U, c9, aA, gb, aB, t, bh, aC, da, db, gc, aD, bi, dc, dd float64
	var de, df float64
	_, _, _, _, _, _ = e8, e9, fa, fg, fo, fx
	A = 0
	e5 = m.G0
	b = e5 - 1168
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = A
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = g + base.I32_trunc_sat_f64_u(cL)
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bQ != -1 {
		I = bQ
		goto r
	}
	ax = float64(0)
	e6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g+(e6-ah)+-4)))
	if ai < 0 {
		k = ax
		goto d
	}
	if 83 <= w {
		goto ar
	}
	H = 1
k:
	aG = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if -1 < aG {
		goto as
	}
	if ai < ah {
		k = ax
		goto d
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ai-ah), base.F64_convert_i32_u(H)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aH = base.I32_trunc_sat_f64_s(C)
at:
	if aH < 0 {
		k = ax
		goto d
	}
	bV = aH
au:
	k = base.F64_convert_i32_u(bV)
d:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto t
	}
	I = base.I32_trunc_sat_f64_s(k)
r:
	f4 = *(*float64)(unsafe.Add(a, uint32(l6)))
	bY = base.I32_trunc_sat_f64_u(f4)
	e = g + bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bZ != -1 {
		j = bZ
		goto u
	}
	ay = float64(0)
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g+(e7-aj)+-4)))
	if ak < 0 {
		l = ay
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 83 <= J {
		goto av
	}
	K = 1
l:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < aI {
		goto aw
	}
	if ak < aj {
		l = ay
		goto e
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(K)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aJ = base.I32_trunc_sat_f64_s(D)
ax:
	if aJ < 0 {
		l = ay
		goto e
	}
	b4 = aJ
ay:
	l = base.F64_convert_i32_u(b4)
e:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto w
	}
	j = base.I32_trunc_sat_f64_s(l)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 0
	if j < 1 {
		goto az
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = g + base.I32_trunc_sat_f64_u(f5)
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	E = base.F64_convert_i32_u(bY)
	cM = base.F64_convert_i32_s(I)
	a2 = base.F64_convert_i32_s(l3)
	dg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	d = base.I32_wrap_i64(dg)
	e8 = base.B2i32(d != 195)
	e9 = base.B2i32(d != 67)
	x = cL
	am = 0
aA:
	c = am
aB:
	fa = base.B2i32(c < 0)
	if c < 0 {
		goto x
	}
	if d != 195 {
		goto x
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if fb <= c {
		goto y
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e+c)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(fc)
aC:
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bk
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dn
	bl = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bk
	b9 = Fn2088(m, b+912, b+896)
	a = m.M
	if b9 != 2 {
		goto aD
	}
	i = c + 1
b:
	if i < j {
		c = i
		goto aB
	}
	a1 = am
aE:
	if a1 != 0 {
		goto aF
	}
az:
	eV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eW
aG:
	m.G0 = b + 1168
	return
ar:
	if !(85 <= uint32(w)) {
		H = 2
		goto k
	}
	if !(87 <= uint32(w)) {
		H = 4
		goto k
	}
	if w == 90 {
		goto aH
	}
	bR = 8
aI:
	if w == 89 {
		goto aJ
	}
	bS = bR
aK:
	H = bS
	goto k
aH:
	bR = 4
	goto aI
aJ:
	bS = 2
	goto aK
s:
	if base.F64_lt(C, float64(0)) != 0 {
		goto aL
	}
	bT = 2147483647
aM:
	if base.F64_ne(C, C) != 0 {
		goto aN
	}
	bU = bT
aO:
	aH = bU
	goto at
as:
	if aG*H+ah <= ai {
		bV = aG
		goto au
	}
	k = ax
	goto d
aL:
	bT = -2147483648
	goto aM
aN:
	bU = 0
	goto aO
t:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aP
	}
	bW = 2147483647
aQ:
	if base.F64_ne(k, k) != 0 {
		goto aR
	}
	bX = bW
aS:
	I = bX
	goto r
aP:
	bW = -2147483648
	goto aQ
aR:
	bX = 0
	goto aS
av:
	if !(85 <= uint32(J)) {
		K = 2
		goto l
	}
	if !(87 <= uint32(J)) {
		K = 4
		goto l
	}
	if J == 90 {
		goto aT
	}
	b0 = 8
aU:
	if J == 89 {
		goto aV
	}
	b1 = b0
aW:
	K = b1
	goto l
aT:
	b0 = 4
	goto aU
aV:
	b1 = 2
	goto aW
v:
	if base.F64_lt(D, float64(0)) != 0 {
		goto aX
	}
	b2 = 2147483647
aY:
	if base.F64_ne(D, D) != 0 {
		goto aZ
	}
	b3 = b2
a0:
	aJ = b3
	goto ax
aw:
	if aI*K+aj <= ak {
		b4 = aI
		goto ay
	}
	l = ay
	goto e
aX:
	b2 = -2147483648
	goto aY
aZ:
	b3 = 0
	goto a0
w:
	if base.F64_lt(l, float64(0)) != 0 {
		goto a1
	}
	b5 = 2147483647
a2:
	if base.F64_ne(l, l) != 0 {
		goto a3
	}
	b6 = b5
a4:
	j = b6
	goto u
a1:
	b5 = -2147483648
	goto a2
a3:
	b6 = 0
	goto a4
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	de = base.F64_convert_i32_s(j)
	df = base.F64_convert_i32_s(a1)
	if d != 195 {
		goto a5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = de
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bM
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eZ
	Fn1145(m, b+1008, b+64, b+48, b+32)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
z:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bP
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e4
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn887(m, l0, b+16, b)
	a = m.M
	goto aG
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	dc = base.F64_convert_i32_s(c)
	dd = base.F64_convert_i32_s(am)
	if d != 195 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dd
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dc
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bI
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ac
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eL
	Fn1145(m, b+1008, b+224, b+208, b+192)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
a7:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bL
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	Fn887(m, b+1072, b+176, b+160)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eU
	Fn887(m, b+1104, b+144, b+128)
	a = m.M
	a0 = aZ + c
	if a0 < j {
		x = bi
		am = a0
		goto aA
	}
	a1 = a0
	goto aE
f:
	bi = aD
	aZ = 2
	goto m
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(x))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	if w != 195 {
		goto a9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = a2
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bF
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aa
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eE
	Fn1145(m, b+1008, b+704, b+688, b+672)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
ba:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eI
	aD = x
	goto f
A:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bD
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eC
	if base.I32_wrap_i64(bD) != 0 {
		goto B
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(gc) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 0
B:
	if cs != 0 {
		goto bb
	}
	cK = 2
bc:
	bi = x
	aZ = cK
	goto m
g:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eB
	goto A
n:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bC
	goto g
C:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ez
	cJ = h - c + 1
	if cJ != 0 {
		bi = x
		aZ = cJ
		goto m
	}
	i = f
	goto b
D:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ex
	goto C
E:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ev
	Fn566(m, b+1136, b+352)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto D
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = db
	goto E
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aF
	if aF&4294967167 != 67 {
		goto E
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = et
	goto D
o:
	if base.I32_trunc_sat_f64_u(aC) != 0 {
		da = aC
		aF = aE
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	goto C
c:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if Z == 1 {
		db = bh
		goto F
	}
	if base.I32_wrap_i64(Z) != 0 {
		da = bh
		aF = Z
		goto G
	}
	aC = bh
	aE = Z
	goto o
H:
	eo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = er
	Fn688(m, b+1152, b+448, b+432)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto c
bd:
	Fn1983(m, 42, 32080)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn1983(m, 42, 32080)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn1983(m, 42, 32080)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dl
	goto aC
y:
	p = base.F64_convert_i32_s(c)
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = base.F64_convert_i32_s(fe)
	if c < 0 {
		goto J
	}
	if base.F64_lt(p, cN) == 0 {
		goto J
	}
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) != 0 {
		a4 = p
		goto K
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		b8 = 0
		goto bg
	}
	cO = float64(4.294967296e+09)
	a3 = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cO)), p)
	if base.F64_lt(a3, float64(0)) != 0 {
		goto bh
	}
	cP = a3
bi:
	b8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
bg:
	a4 = base.F64_convert_i32_s(b8)
K:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(a4, E)))+4)))
	a5 = base.F64_convert_i32_u(ff)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = a5
	goto I
x:
	if d == 195 {
		goto y
	}
	if d != 67 {
		goto bf
	}
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_s(c)
	dh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bj
	Fn567(m, b+1072, b+944, b+928)
	a = m.M
	fd = m.ExcPending
	if fd == 0 {
		goto I
	}
a:
	return
J:
	cQ = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		a5 = cQ
		goto L
	}
	if base.F64_ge(p, cN) != 0 {
		a5 = cQ
		goto L
	}
	a4 = p
	goto K
bh:
	cP = base.F64_add(a3, cO)
	goto bi
aD:
	f = c + 1
	if b9 == 0 {
		i = f
		goto b
	}
	if j <= f {
		i = f
		goto b
	}
	fg = base.B2i32(c < -1)
	if c < -1 {
		goto M
	}
	if d != 195 {
		goto M
	}
	do = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if do <= base.I64_extend_i32_u(f) {
		goto N
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	cR = base.F64_convert_i32_u(fh)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cR
	y = cR
bj:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto O
	}
	L = base.I32_trunc_sat_f64_s(y)
bk:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bn
	switch L + -36 {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	case 3:
		goto bo
	default:
	}
	if L == 96 {
		goto a8
	}
bm:
	P = L + -48
	if 9 < uint32(P) {
		goto bp
	}
	aO = 2
	co = 1
	Q = c + aO
	if Q < j {
		goto bq
	}
	aq = P
	aQ = co
	aR = aO
P:
	cs = aQ | base.B2i32(aq <= b7)
	if cs != 0 {
		goto br
	}
	ar = P
bs:
	if ar == 0 {
		i = f
		goto b
	}
	if b7 < ar {
		i = f
		goto b
	}
	as = ar + -1
	bc = base.F64_convert_i32_u(as)
	if base.F64_ne(bc, bc) != 0 {
		goto bt
	}
	ft = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(ft) <= uint32(as) {
		goto n
	}
	fu = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(fu) <= uint32(as) {
		goto n
	}
	fv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	u = *(*int64)(unsafe.Add(a, uint32(g+fv+as<<3)))
	if u == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(u) {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = u
	goto g
Q:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dv
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	y = f6
	goto bj
N:
	q = base.F64_convert_i32_s(f)
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	cS = base.F64_convert_i32_s(fj)
	if c < -1 {
		goto R
	}
	if base.F64_lt(q, cS) == 0 {
		goto R
	}
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) != 0 {
		a7 = q
		goto S
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		ca = 0
		goto bv
	}
	cT = float64(4.294967296e+09)
	a6 = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cT)), q)
	if base.F64_lt(a6, float64(0)) != 0 {
		goto bw
	}
	cU = a6
bx:
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
bv:
	a7 = base.F64_convert_i32_s(ca)
S:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(a7, E)))+4)))
	a8 = base.F64_convert_i32_u(fk)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = a8
	goto Q
M:
	if d == 195 {
		goto N
	}
	if d != 67 {
		goto be
	}
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(f)
	dp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l6)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dp
	Fn567(m, b+1152, b+880, b+864)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dt
	goto Q
R:
	cV = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -1 {
		a8 = cV
		goto T
	}
	if base.F64_ge(q, cS) != 0 {
		a8 = cV
		goto T
	}
	a7 = q
	goto S
bw:
	cU = base.F64_add(a6, cT)
	goto bx
O:
	if base.F64_lt(y, float64(0)) != 0 {
		goto by
	}
	cb = 2147483647
bz:
	if base.F64_ne(y, y) != 0 {
		goto bA
	}
	cc = cb
bB:
	L = cc
	goto bk
by:
	cb = -2147483648
	goto bz
bA:
	cc = 0
	goto bB
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4674567088419897344
	aD = x
	goto f
bo:
	f7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = g + base.I32_trunc_sat_f64_u(f7)
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	if cd != -1 {
		aM = cd
		goto U
	}
	az = float64(0)
	fl = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g+(fl-ao)+-4)))
	if ap < 0 {
		n = az
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= N {
		goto bC
	}
	O = 1
p:
	aK = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if -1 < aK {
		goto bD
	}
	if ap < ao {
		n = az
		goto h
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ap-ao), base.F64_convert_i32_u(O)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto V
	}
	aL = base.I32_trunc_sat_f64_s(F)
bE:
	if aL < 0 {
		n = az
		goto h
	}
	ci = aL
bF:
	n = base.F64_convert_i32_u(ci)
h:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto W
	}
	aM = base.I32_trunc_sat_f64_s(n)
U:
	G = base.F64_add(a2, base.F64_convert_i32_s(aM))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto X
	}
	aN = base.I32_trunc_sat_f64_s(G)
bG:
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cW))
	if aN < I {
		goto bH
	}
	cn = I
bI:
	cX = base.F64_convert_i32_s(cn)
	if w != 195 {
		goto bJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cM
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bo
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dA
	Fn1145(m, b+1008, b+800, b+784, b+768)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
bK:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dF
	aD = cW
	goto f
bn:
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dx
	aD = x
	goto f
bC:
	if !(85 <= uint32(N)) {
		O = 2
		goto p
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto p
	}
	if N == 90 {
		goto bL
	}
	ce = 8
bM:
	if N == 89 {
		goto bN
	}
	cf = ce
bO:
	O = cf
	goto p
bL:
	ce = 4
	goto bM
bN:
	cf = 2
	goto bO
V:
	if base.F64_lt(F, float64(0)) != 0 {
		goto bP
	}
	cg = 2147483647
bQ:
	if base.F64_ne(F, F) != 0 {
		goto bR
	}
	ch = cg
bS:
	aL = ch
	goto bE
bD:
	if aK*O+ao <= ap {
		ci = aK
		goto bF
	}
	n = az
	goto h
bP:
	cg = -2147483648
	goto bQ
bR:
	ch = 0
	goto bS
W:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bT
	}
	cj = 2147483647
bU:
	if base.F64_ne(n, n) != 0 {
		goto bV
	}
	ck = cj
bW:
	aM = ck
	goto U
bT:
	cj = -2147483648
	goto bU
bV:
	ck = 0
	goto bW
X:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bX
	}
	cl = 2147483647
bY:
	if base.F64_ne(G, G) != 0 {
		goto bZ
	}
	cm = cl
b0:
	aN = cm
	goto bG
bX:
	cl = -2147483648
	goto bY
bZ:
	cm = 0
	goto b0
bH:
	cn = aN
	goto bI
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cM
	bp = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bp
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = W
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dD
	Fn1186(m, b+1008, b+848, b+832, b+816)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto bK
bp:
	if L != 60 {
		i = f
		goto b
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	aS = base.I32_trunc_sat_f64_u(f9)
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if bs != 0 {
		goto b1
	}
	if aS == 0 {
		i = f
		goto b
	}
b1:
	aT = c + 2
	if j <= aT {
		i = f
		goto b
	}
	h = aT
b2:
	fx = base.B2i32(h < 0)
	if h < 0 {
		goto Y
	}
	if d != 195 {
		goto Y
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)))
	c3 = base.F64_convert_i32_s(fy)
	if base.F64_lt(base.F64_convert_i32_u(h), c3) == 0 {
		bd = c3
		goto Z
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(e+h)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(fz)
b3:
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bu
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dZ
	bv = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bu
	fE = Fn2088(m, b+624, b+608)
	a = m.M
	switch fE {
	case 0, 2:
		goto b4
	default:
	}
	if h == -1 {
		i = f
		goto b
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d1
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ga))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	c7 = base.F64_convert_i32_s(h)
	c8 = base.F64_convert_i32_s(aT)
	if d != 195 {
		goto b5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = c7
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bw
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d4
	Fn1145(m, b+1008, b+544, b+528, b+512)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
b6:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d8
	by = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = by
	if base.I32_wrap_i64(by) != 1 {
		goto b7
	}
	cw = base.I32_wrap_i64(bs)
	switch cw + -67 {
	case 0:
		goto H
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto b8
	case 5:
		goto b9
	case 14:
		goto ca
	default:
	}
	if cw == 195 {
		goto H
	}
b8:
	eg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ej
	Fn647(m, b+1152, b+384, b+368)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto c
bq:
	fo = base.B2i32(c < -2)
	if c < -2 {
		goto aa
	}
	if d != 195 {
		goto aa
	}
	dG = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if dG <= base.I64_extend_i32_u(Q) {
		goto ab
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(e+Q)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	cY = base.F64_convert_i32_u(fp)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cY
	z = cY
cb:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	aP = base.I32_trunc_sat_f64_s(z)
cc:
	if 9 < uint32(aP+-48) {
		aq = P
		aQ = co
		aR = aO
		goto P
	}
	aq = P*10 + aP + -48
	aQ = 0
	aR = 3
	goto P
ad:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dN
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	z = f8
	goto cb
ab:
	r = base.F64_convert_i32_s(Q)
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	cZ = base.F64_convert_i32_s(fr)
	if c < -2 {
		goto ae
	}
	if base.F64_lt(r, cZ) == 0 {
		goto ae
	}
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) != 0 {
		ba = r
		goto af
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		cp = 0
		goto cd
	}
	c0 = float64(4.294967296e+09)
	a9 = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), c0)), r)
	if base.F64_lt(a9, float64(0)) != 0 {
		goto ce
	}
	c1 = a9
cf:
	cp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
cd:
	ba = base.F64_convert_i32_s(cp)
af:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(ba, E)))+4)))
	bb = base.F64_convert_i32_u(fs)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bb
	goto ad
aa:
	if d == 195 {
		goto ab
	}
	if d != 67 {
		goto bd
	}
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(Q)
	dH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l6)))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dH
	Fn567(m, b+1152, b+336, b+320)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dL
	goto ad
ae:
	c2 = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -2 {
		bb = c2
		goto ag
	}
	if base.F64_ge(r, cZ) != 0 {
		bb = c2
		goto ag
	}
	ba = r
	goto af
ce:
	c1 = base.F64_add(a9, c0)
	goto cf
ac:
	if base.F64_lt(z, float64(0)) != 0 {
		goto cg
	}
	cq = 2147483647
ch:
	if base.F64_ne(z, z) != 0 {
		goto ci
	}
	cr = cq
cj:
	aP = cr
	goto cc
cg:
	cq = -2147483648
	goto ch
ci:
	cr = 0
	goto cj
br:
	ar = aq
	goto bs
bt:
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bc
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	Fn647(m, b+1088, b+304, b+288)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto A
bu:
	if u&4398046511104 != 0 {
		ct = b + 1152
		*(*int64)(unsafe.Add(a, uint32(ct)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ct))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto g
ah:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dX
	goto b3
ck:
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_s(h)
	dR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(l6)))
	dT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dR
	Fn567(m, b+1152, b+656, b+640)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dV
	goto ah
cl:
	Fn1983(m, 42, 32080)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	s = base.F64_convert_i32_s(h)
	if h < 0 {
		goto ai
	}
	if base.F64_gt(bd, s) == 0 {
		goto ai
	}
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) != 0 {
		bf = s
		goto aj
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		cu = 0
		goto cm
	}
	c4 = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), c4)), s)
	if base.F64_lt(be, float64(0)) != 0 {
		goto cn
	}
	c5 = be
co:
	cu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c5))
cm:
	bf = base.F64_convert_i32_s(cu)
aj:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(bf, E)))+4)))
	bg = base.F64_convert_i32_u(fB)
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bg
	goto ah
Y:
	if d == 67 {
		goto ck
	}
	if d != 195 {
		goto cl
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = base.F64_convert_i32_s(fA)
	goto Z
ai:
	c6 = math.Float64frombits(uint64(0x7ff8000000000000))
	if h < 0 {
		bg = c6
		goto ak
	}
	if base.F64_le(bd, s) != 0 {
		bg = c6
		goto ak
	}
	bf = s
	goto aj
cn:
	c5 = base.F64_add(be, c4)
	goto co
b4:
	cv = h + 1
	if cv < h {
		goto cp
	}
	aU = cv
cq:
	if aU < j {
		h = aU
		goto b2
	}
	i = f
	goto b
cp:
	aU = 2147483647
	goto cq
b5:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = c7
	bx = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bx
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Y
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d7
	Fn1186(m, b+1008, b+592, b+576, b+560)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto b6
b7:
	ek = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = en
	Fn647(m, b+1152, b+496, b+480)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto c
ca:
	U = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_gt(U, float64(-1)) == 0 {
		goto al
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto al
	}
	at = base.I32_trunc_sat_f64_u(U)
cr:
	c9 = float64(0)
	bB = 0
	if base.F64_ne(U, base.F64_convert_i32_u(at)) != 0 {
		aC = c9
		aE = bB
		goto o
	}
	cA = g + aS
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB != -1 {
		cI = cB
		goto cs
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ee
	cC = b + 464
	aA = float64(0)
	fL = 0
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	gb = *(*float64)(unsafe.Add(a, uint32(cC)))
	au = cD + base.I32_trunc_sat_f64_u(gb)
	fM = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(cD+(fM-av)+-4)))
	if aw < fL {
		t = aA
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(au)))
	if -1 < cE {
		aY = cE
		goto am
	}
	ef = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	R = base.I32_wrap_i64(ef)
	if 83 <= R {
		goto ct
	}
	S = 1
q:
	aW = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if -1 < aW {
		goto cu
	}
	if aw < av {
		t = aA
		goto i
	}
	aB = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aw-av), base.F64_convert_i32_u(S)))
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto an
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto an
	}
	aX = base.I32_trunc_sat_f64_s(aB)
cv:
	if aX < 0 {
		t = aA
		goto i
	}
	aY = aX
am:
	t = base.F64_convert_i32_u(aY)
i:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	cH = base.I32_trunc_sat_f64_s(t)
cw:
	cI = cH
cs:
	if uint32(cI) <= uint32(at) {
		aC = c9
		aE = bB
		goto o
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+fP+at)+4)))
	db = base.F64_convert_i32_u(fQ)
	goto F
b9:
	T = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_gt(T, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(T, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	B = base.I32_trunc_sat_f64_u(T)
cx:
	if 2147483646 < uint32(B) {
		goto aq
	}
	if base.F64_ne(T, base.F64_convert_i32_u(B)) != 0 {
		goto aq
	}
	o = b + 1152
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = cy + aS
	fH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(fH) <= uint32(B) {
		goto cy
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(B) < uint32(fI) {
		goto cz
	}
cy:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(o))) = bz
j:
	goto c
ap:
	if base.F64_gt(T, float64(0)) != 0 {
		goto cA
	}
	cx = 0
cB:
	B = cx
	goto cx
cA:
	cx = -1
	goto cB
aq:
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ec
	Fn647(m, b+1152, b+416, b+400)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto c
cz:
	fJ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	v = *(*int64)(unsafe.Add(a, uint32(cy+fJ+B<<3)))
	if v == 0 {
		bA = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bA
		*(*int64)(unsafe.Add(a, uint32(o))) = bA
		goto j
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = v
		goto j
	}
	if v&4398046511104 != 0 {
		Fn1964(m, o, v)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto j
al:
	if base.F64_gt(U, float64(0)) != 0 {
		goto cC
	}
	cz = 0
cD:
	at = cz
	goto cr
cC:
	cz = -1
	goto cD
ct:
	if !(85 <= uint32(R)) {
		S = 2
		goto q
	}
	if !(87 <= uint32(R)) {
		S = 4
		goto q
	}
	if R == 90 {
		goto cE
	}
	cF = 8
cF:
	if R == 89 {
		goto cG
	}
	cG = cF
cH:
	S = cG
	goto q
cE:
	cF = 4
	goto cF
cG:
	cG = 2
	goto cH
an:
	fN = Fn1972(m, aB)
	a = m.M
	aX = fN
	goto cv
cu:
	if aW*S+av <= aw {
		aY = aW
		goto am
	}
	t = aA
	goto i
ao:
	fO = Fn1972(m, t)
	a = m.M
	cH = fO
	goto cw
bb:
	cK = aR
	goto bc
a9:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = a2
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bG
	bH = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bH
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ab
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ab
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eG
	Fn1186(m, b+1008, b+752, b+736, b+720)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto ba
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dd
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dc
	bJ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bJ
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ad
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eO
	Fn1186(m, b+1008, b+272, b+256, b+240)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto a7
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = de
	bN = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bN
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = af
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	Fn1186(m, b+1008, b+112, b+96, b+80)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto z
	goto z
}
func Fn921(m *base.Module) int32 {
	a := m.M
	var bI, bJ, b, f, Q, bK, ai, bL, bM, aj, bN, c, ak, bO, bP, R int32
	var bQ, al, bR, bS, am, S, bT, an, g, bU, ao, x, T, j, bV, bW int32
	var bX, bY, bZ, b0, b1, r, ap, U, b2, b3, aq, ar, b4, b5, b6, as int32
	var at, au, b7, b8, b9, av, V, ca, cb, aw, W, cc, ax, h, cd, ay int32
	var y, X, k, ce, cf, cg, ch, ci, cj, ck, s, az, Y, cl, cm, aA int32
	var aB, cn, aC, co, aD, cp, aE, cq, cr, z, A, cs, ct, Z, B, cu int32
	var cv, aF, cw, aG, aH, aa, C, cx, cy, cz, cA, D, cB, aI, E, aJ int32
	var cC, aK, cD, aL, F, G, cE, aM, cF, cG, ab, aN, l, cH, cI, cJ int32
	var aO, cK, cL, cM, aP, aQ, aR, aS, aT, aU, aV, aW, cN, cO, aX, ac int32
	var cP, aY, i, cQ, aZ, H, ad, n, cR, cS, cT, cU, cV, cW, cX, t int32
	var a0, ae, cY, cZ, a1, a2, c0, c1, c2, a3, a4, a5, a6, c3, c4, c5 int32
	var c6, a7, a8, c7, a9, c8, ba, bb, af, I, c9, da, db, dc, J, dd int32
	var bc, K, bd, be, bf, ag, L, de, df, dg, dh, N, di, bg, O, bh int32
	var dj, bi, dk, dl, dm, dn, bj, do, dp, bk, dq, dr, ds, dt, du, dv int32
	var dw, dx, o, dy int32
	var ah, bl, bm, bn, dz, u, bo, dA, v, bp, dB, bq, dC, dD, P, dE float64
	var e, dF, d, w, br, dG, dH, dI, bs, bt, bu float64
	var bv, bw, p, q, bx, by, bz, bA, bB, bC, dJ, dK, dL, dM, dN, dO int64
	var bD, dP, bE, bF, bG, bH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bI, bK, bM, bR, b4, b5, b7, ca, cn, co, cq, cC, cE, cN, c0, c1
	_, _, _, _, _, _ = c3, c5, c6, dj, dn, ds
	bI = 0
	bJ = m.G0
	b = bJ - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[39])) = 1
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	Q = *(*int32)(unsafe.Add(a, _consts[42]))
	if Q <= f {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, _consts[43]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto w
	}
	bK = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, _consts[44]))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(bl)+f<<1)+4)))
	c = ai
	bn = bl
	ak = bL
x:
	switch ak&65535 + -91 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
v:
	dw = Fn920(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	o = dw
b:
	m.G0 = b + 224
	return o
i:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = 4678617689256624128
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn893(m, b, b+112)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bM = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*float64)(unsafe.Add(a, _consts[44]))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(bm)+f)+4)))
	c = aj
	bn = bm
	ak = bN
	goto x
z:
	z = f + 1
	if Q <= z {
		bk = -1
		goto j
	}
	A = c + base.I32_trunc_sat_f64_u(bn)
	if base.F64_eq(ah, float64(0)) != 0 {
		goto A
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(A+z<<1)+4)))
	Z = cs
B:
	if Z != 113 {
		bk = Z
		goto j
	}
	B = f + 2
	*(*int32)(unsafe.Add(a, _consts[41])) = B
	if Q <= B {
		goto i
	}
	if base.F64_eq(ah, float64(0)) != 0 {
		goto C
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(A+B<<1)+4)))
	aF = cu
D:
	if aF != 123 {
		goto i
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = f + 3
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[28]))))
	aa = aG * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[29])))
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[30])))
	if uint32(cx) <= uint32(C) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[29]))) = C + aH
	cy = *(*int32)(unsafe.Add(a, _consts[31]))
	cz = 72
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(C)>>4)))) = uint8(cz)
	D = C
F:
	cB = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aI + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aJ = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	base.MemoryFill(m, aI+aJ, int32(0), int32(32))
	cC = 0
	aK = *(*int32)(unsafe.Add(a, _consts[41]))
	cD = *(*int32)(unsafe.Add(a, _consts[42]))
	if cD <= aK {
		goto e
	}
	aL = aK
	F = D
G:
	bq = base.F64_convert_i32_u(F)
	G = aL
H:
	cE = 0
	dC = *(*float64)(unsafe.Add(a, _consts[44]))
	aM = c + base.I32_trunc_sat_f64_u(dC)
	dD = *(*float64)(unsafe.Add(a, _consts[43]))
	if base.F64_eq(dD, float64(0)) != 0 {
		goto I
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aM+G<<1)+4)))
	ab = cF
J:
	if ab&65534 != 124 {
		goto K
	}
	aN = 1
	*(*int32)(unsafe.Add(a, _consts[41])) = G + aN
	l = c + F
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if cH != aN {
		goto L
	}
	P = float64(0)
	cI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cI == 0 {
		e = P
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+cJ)))
	if p == 0 {
		e = float64(0)
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto M
	}
	e = base.F64_reinterpret_i64(p)
d:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if cK == 0 {
		d = P
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cL == 0 {
		d = P
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+cM)))
	if q == 0 {
		d = P
		goto c
	}
	if 18444492273895866367 < uint64(q) {
		goto N
	}
	d = base.F64_reinterpret_i64(q)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aS = base.I32_trunc_sat_f64_s(e)
O:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aV = base.I32_trunc_sat_f64_s(d)
P:
	aW = b + 208
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[46]))
	aX = (cO + 1) << 3
	ac = *(*int32)(unsafe.Add(a, _consts[47]))
	if aX <= ac {
		goto Q
	}
	if ac != 0 {
		goto R
	}
	w = float64(4096)
S:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aY = base.I32_trunc_sat_f64_s(w)
T:
	i = aY
U:
	if i < aX {
		i = i << 1
		goto U
	}
	if uint32(i) < 8193 {
		goto V
	}
	cQ = Fn1985(m, i, 0)
	a = m.M
	t = cQ
f:
	a0 = 2147483647
	if uint32(t) < uint32(a0) {
		goto W
	}
	ae = a0
X:
	br = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(br, float64(0)) != 0 {
		goto n
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[46]))
	a1 = cZ << 3
	if a1 == cY {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a2+ae, a2+base.I32_trunc_sat_f64_u(br), a1)
n:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	c0 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(ae)
	*(*int32)(unsafe.Add(a, _consts[47])) = i
Q:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(aW))) = bx
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[46]))
	dG = *(*float64)(unsafe.Add(a, _consts[48]))
	a3 = c2<<3 + base.I32_trunc_sat_f64_u(dG)
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto Y
	}
	a5 = a4
Z:
	a6 = c + a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(a6))) = aS
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = c4 + 1
o:
	if ab != 125 {
		goto aa
	}
	o = -2
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[41])) = f + 1
	bO = Fn922(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, _consts[50]))
	R = c + bO*24 + base.I32_trunc_sat_f64_u(dz)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bQ != 3 {
		goto ab
	}
	al = b + 208
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[46]))
	am = (bS + 1) << 3
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	if am <= S {
		goto ac
	}
	if S != 0 {
		goto ad
	}
	u = float64(4096)
ae:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto p
	}
	an = base.I32_trunc_sat_f64_s(u)
af:
	g = an
ag:
	if g < am {
		g = g << 1
		goto ag
	}
	if uint32(g) < 8193 {
		goto ah
	}
	bU = Fn1985(m, g, 0)
	a = m.M
	r = bU
g:
	ap = 2147483647
	if uint32(r) < uint32(ap) {
		goto ai
	}
	U = ap
aj:
	bo = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(bo, float64(0)) != 0 {
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[46]))
	aq = b3 << 3
	if aq == b2 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ar+U, ar+base.I32_trunc_sat_f64_u(bo), aq)
q:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	b4 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[47])) = g
ac:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(al))) = bv
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[46]))
	dA = *(*float64)(unsafe.Add(a, _consts[48]))
	as = b6<<3 + base.I32_trunc_sat_f64_u(dA)
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto ak
	}
	au = at
al:
	*(*int64)(unsafe.Add(a, uint32(c+au))) = 4785070309113856
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = b8 + 1
	o = -2
	goto b
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	av = b + 208
	V = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[46]))
	aw = (cb + V) << 3
	W = *(*int32)(unsafe.Add(a, _consts[47]))
	if aw <= W {
		goto am
	}
	if W != 0 {
		goto an
	}
	v = float64(4096)
ao:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ax = base.I32_trunc_sat_f64_s(v)
ap:
	h = ax
aq:
	if h < aw {
		h = h << 1
		goto aq
	}
	if uint32(h) < 8193 {
		goto ar
	}
	cd = Fn1985(m, h, 0)
	a = m.M
	s = cd
h:
	az = 2147483647
	if uint32(s) < uint32(az) {
		goto as
	}
	Y = az
at:
	bp = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(bp, float64(0)) != 0 {
		goto s
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[46]))
	aA = cm << 3
	if aA == cl {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aB+Y, aB+base.I32_trunc_sat_f64_u(bp), aA)
s:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	cn = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(Y)
	*(*int32)(unsafe.Add(a, _consts[47])) = h
am:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(av))) = bw
	aC = V << 3
	if aC == 0 {
		goto au
	}
	co = 0
	dB = *(*float64)(unsafe.Add(a, _consts[48]))
	aD = c + base.I32_trunc_sat_f64_u(dB)
	cp = *(*int32)(unsafe.Add(a, _consts[46]))
	aE = 3
	base.MemoryCopy(m, aD+cp<<(uint(aE)%32), aD+b9<<(uint(aE)%32), aC)
au:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = cr + V
	o = -2
	goto b
a:
	return 0
p:
	bT = Fn1972(m, u)
	a = m.M
	an = bT
	goto af
ad:
	u = base.F64_convert_i32_s(S)
	goto ae
ah:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[51]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[28]))))
	T = ao * 12
	j = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30])))
	if uint32(bV) <= uint32(j) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29]))) = j + x
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[31]))
	bY = 254
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(j)>>4)))) = uint8(bY)
	if x == bW {
		r = j
		goto g
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b0+j, bZ, x)
	r = j
	goto g
av:
	b1 = Fn1985(m, x, 0)
	a = m.M
	r = b1
	goto g
ai:
	U = r
	goto aj
ak:
	au = as
	goto al
r:
	cc = Fn1972(m, v)
	a = m.M
	ax = cc
	goto ap
an:
	v = base.F64_convert_i32_s(W)
	goto ao
ar:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[51]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[28]))))
	X = ay * 12
	k = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[30])))
	if uint32(ce) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[29]))) = k + y
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[31]))
	ch = 254
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(k)>>4)))) = uint8(ch)
	if y == cf {
		s = k
		goto h
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cj+k, ci, y)
	s = k
	goto h
aw:
	ck = Fn1985(m, y, 0)
	a = m.M
	s = ck
	goto h
as:
	Y = s
	goto at
j:
	*(*int32)(unsafe.Add(a, _consts[41])) = z
	dq = Fn1100(m, bk)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq <= -1 {
		goto ax
	}
	o = -2
	goto b
A:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(A+z)+4)))
	Z = ct
	goto B
C:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(A+B)+4)))
	aF = cv
	goto D
E:
	cA = Fn1985(m, aH, 72)
	a = m.M
	D = cA
	goto F
e:
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = 4678623186814763008
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn893(m, b, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	goto e
I:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aM+G)+4)))
	ab = cG
	goto J
K:
	dl = Fn920(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(dl)
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	dP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	Fn2067(m, b+208, F, b+96)
	a = m.M
	dn = 0
	bj = *(*int32)(unsafe.Add(a, _consts[41]))
	do = *(*int32)(unsafe.Add(a, _consts[42]))
	if bj < do {
		G = bj
		goto H
	}
	goto ay
L:
	c5 = 0
	by = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	c6 = 8
	bz = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	dH = *(*float64)(unsafe.Add(a, _consts[40]))
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[39])))
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	a7 = Fn2088(m, b+80, b+64)
	a = m.M
	if a7 != 2 {
		a9 = a7
		goto az
	}
	if bA == 2 {
		goto t
	}
	if bA&4294967167 != 67 {
		goto t
	}
	a8 = base.I32_trunc_sat_f64_u(dH)
	if a8 == 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+a8)))
	a9 = base.B2i32(c7 == 0)
az:
	if a9 != 0 {
		goto u
	}
t:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
	Fn1192(m, b+128, b+48, b+32)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(dI, float64(0)) != 0 {
		goto o
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	bs = *(*float64)(unsafe.Add(a, _consts[40]))
	if base.F64_ne(bs, float64(0)) != 0 {
		bu = bs
		goto aA
	}
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[28]))))
	af = ba * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[30])))
	if uint32(c9) <= uint32(I) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[29]))) = I + bb
	da = *(*int32)(unsafe.Add(a, _consts[31]))
	db = 72
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(I)>>4)))) = uint8(db)
	J = I
aC:
	dd = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bc + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	bd = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	base.MemoryFill(m, bc+bd, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[39])) = 72
	bt = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[40])) = bt
	bu = bt
aA:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	Fn2067(m, b+208, base.I32_trunc_sat_f64_u(bu), b+16)
	a = m.M
	goto o
M:
	if p&4398046511104 != 0 {
		aO = b + 208
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		dE = *(*float64)(unsafe.Add(a, uint32(b)+208))
		e = dE
		goto d
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
N:
	if q&4398046511104 != 0 {
		aP = b + 208
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		dF = *(*float64)(unsafe.Add(a, uint32(b)+208))
		d = dF
		goto c
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto c
k:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aD
	}
	aQ = 2147483647
aE:
	if base.F64_ne(e, e) != 0 {
		goto aF
	}
	aR = aQ
aG:
	aS = aR
	goto O
aD:
	aQ = -2147483648
	goto aE
aF:
	aR = 0
	goto aG
l:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aH
	}
	aT = 2147483647
aI:
	if base.F64_ne(d, d) != 0 {
		goto aJ
	}
	aU = aT
aK:
	aV = aU
	goto P
aH:
	aT = -2147483648
	goto aI
aJ:
	aU = 0
	goto aK
m:
	cP = Fn1972(m, w)
	a = m.M
	aY = cP
	goto T
R:
	w = base.F64_convert_i32_s(ac)
	goto S
V:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[51]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[28]))))
	ad = aZ * 12
	n = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[29])))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[30])))
	if uint32(cR) <= uint32(n) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[29]))) = n + H
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[31]))
	cU = 254
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(n)>>4)))) = uint8(cU)
	if H == cS {
		t = n
		goto f
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cW+n, cV, H)
	t = n
	goto f
aL:
	cX = Fn1985(m, H, 0)
	a = m.M
	t = cX
	goto f
W:
	ae = t
	goto X
Y:
	a5 = a3
	goto Z
aB:
	dc = Fn1985(m, bb, 72)
	a = m.M
	J = dc
	goto aC
aa:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[28]))))
	ag = be * 12
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30])))
	if uint32(de) <= uint32(L) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29]))) = L + bf
	df = *(*int32)(unsafe.Add(a, _consts[31]))
	dg = 72
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(L)>>4)))) = uint8(dg)
	N = L
aN:
	di = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	O = bg + N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	bh = N + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, bg+bh, int32(0), int32(32))
	dj = 0
	bi = *(*int32)(unsafe.Add(a, _consts[41]))
	dk = *(*int32)(unsafe.Add(a, _consts[42]))
	if bi < dk {
		aL = bi
		F = N
		goto G
	}
	goto e
aM:
	dh = Fn1985(m, bf, 72)
	a = m.M
	N = dh
	goto aN
ax:
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = dt + -1
	du = Fn919(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	o = du
	goto b
}
func Fn922(m *base.Module) int32 {
	a := m.M
	var gK, gL, b, r, bZ, gM, gN, gO, gP, gQ, gR, b0, b1, b2, s, aJ int32
	var c, gS, gT, gU, gV, gW, gX, b3, b4, S, b5, gY, T, gZ, g0, b6 int32
	var b7, aK, b8, b9, ca, aL, aM, cb, g1, g2, g3, g4, g5, cc, cd, ce int32
	var F, g6, g7, f, h, g8, g9, ha, hb, hc, hd, he, U, aN, hf, hg int32
	var hh, hi, hj, hk, aO, V, k, n, t, hl, u, aP, hm, hn, cf, aQ int32
	var ho, hp, cg, W, hq, hr, ch, ci, hs, aR, aS, cj, v, aT, ck, ht int32
	var cl, G, cm, cn, co, cp, cq, cr, cs, hu, ct, cu, aU, cv, cw, cx int32
	var cy, cz, aV, hv, X, Y, cA, Z, w, cB, aW, aX, cC, cD, cE, hw int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, aa, cN, aY, cO, g, aZ, hx, cP int32
	var hy, hz, cQ, a0, hA, cR, o, hB, cS, ab, a1, x, hC, hD, hE, hF int32
	var hG, hH, hI, H, cT, a2, hJ, hK, cU, cV, hL, hM, hN, cW, cX, cY int32
	var cZ, hO, hP, c0, c1, hQ, c2, hR, hS, a3, c3, hT, a4, a5, c4, y int32
	var a6, c5, hU, c6, I, c7, c8, c9, da, db, dc, dd, hV, de, df, a7 int32
	var dg, dh, di, dj, dk, a8, hW, ac, ad, dl, ae, z, dm, a9, ba, dn int32
	var do, dp, hX, dq, dr, ds, dt, du, dv, dw, dx, af, dy, bb, dz, J int32
	var hY, bc, dA, dB, dC, bd, be, dD, dE, dF, dG, dH, dI, bf, ag, ah int32
	var hZ, bg, h0, h1, dJ, dK, dL, dM, h2, h3, dN, ai, dO, dP, aj, ak int32
	var dQ, dR, h4, bh, bi, dS, al, bj, dT, h5, dU, h6, h7, dV, h8, h9 int32
	var dW, dX, ia, dY, ib, ic, dZ, d0, id, ie, am, l, p, K, ig, an int32
	var d1, ih, ii, d2, bk, ij, ik, d3, d4, d5, il, bl, bm, d6, A, bn int32
	var d7, im, d8, L, d9, ea, eb, ec, ed, ee, ef, in, eg, eh, bo, ei int32
	var ej, ek, el, em, bp, io, ao, ap, en, aq, B, eo, bq, br, ep, eq int32
	var er, ip, es, et, eu, ev, ew, ex, ey, ez, ar, eA, bs, eB, d, bt int32
	var iq, eC, ir, is, eD, bu, it, eE, q, iu, eF, as, bv, C, iv, iw int32
	var ix, iy, iz, iA, iB, N, eG, bw, iC, iD, eH, eI, iE, iF, iG, eJ int32
	var eK, eL, eM, iH, iI, eN, eO, iJ, eP, iK, iL, bx, eQ, iM, by, bz int32
	var eR, D, bA, eS, iN, eT, O, eU, eV, eW, eX, eY, eZ, e0, iO, e1 int32
	var e2, bB, e3, e4, e5, e6, e7, bC, iP, at, au, e8, av, E, e9, bD int32
	var bE, fa, fb, fc, iQ, fd, fe, ff, fg, fh, fi, fj, fk, aw, fl, bF int32
	var fm, iR, ax, bG, iS, ay, iT, fn, az, bH, bI, fo, fp, fq, iU, iV int32
	var fr, fs, ft, fu, fv, iW, iX, fw, aA, fx, fy, bJ, aB, bK, iY, iZ int32
	var i0, fz, fA, fB, fC, i1, i2, fD, fE, fF, P, i3, bL, fG, fH, fI int32
	var bM, bN, fJ, fK, fL, fM, fN, fO, bO, aC, aD, i4, bP, i5, i6, fP int32
	var fQ, fR, fS, i7, i8, fT, aE, fU, fV, aF, aG, fW, fX, i9, bQ, bR int32
	var e, i, j, ja, fY, jb, jc, fZ, jd, f0, f1, je, f2, f3, jf, f4 int32
	var jg, aH, f5, jh, aI, ji, jj, f6, f7, bS, f8, f9, ga, bT, bU, gb int32
	var jk, jl, jm, jn, jo, gc, gd, ge, gf, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG float64
	var jH, jI, jJ, jK, Q, gg, jL, jM, jN, jO, jP, bV, gh, gi, jQ, jR float64
	var jS, jT, jU, jV, jW, jX, R, gj, jY, jZ, j0, j1, j2, bW, gk, gl float64
	var j3, j4, bX, gm, gn, j5, j6, j7, j8, j9, ka, kb, kc, kd float64
	var ke, kf, kg, kh, gp, ki, kj, kk, kl, gq, gr, gs, km, kn, ko, kp int64
	var kq, kr, ks, kt, ku, kv, gt, gu, kw, kx, gv, ky, kz, kA, kB, kC int64
	var kD, kE, kF, gw, gx, gy, gz, gA, kG, kH, bY, kI, kJ, gB, gC, kK int64
	var kL, kM, kN, kO, kP, kQ, kR, gD, kS, kT, gE, gF, kU, kV, kW, kX int64
	var gG, gH, gI, gJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gK, gM, gP, gS, gV, g7, g8, g9, hc, hf, hi, hl, hs, hv, hy, hL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hM, hO, hT, hW, h0, h2, h4, h5, ic, ig, il, io, ir, iE, iF, iH
	_, _, _, _, _, _, _, _, _, _, _ = iM, iP, iU, iW, iY, i1, i5, i7, i9, ja, jc
	gK = 0
	gL = m.G0
	b = gL - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 0
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	bZ = *(*int32)(unsafe.Add(a, _consts[42]))
	if r < bZ {
		goto M
	}
	s = r
	aJ = 0
n:
	c = *(*int32)(unsafe.Add(a, _consts[46]))
	if bZ <= s {
		goto o
	}
	ju = *(*float64)(unsafe.Add(a, _consts[43]))
	if base.F64_eq(ju, float64(0)) != 0 {
		goto N
	}
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[0]))
	jv = *(*float64)(unsafe.Add(a, _consts[44]))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gT+base.I32_trunc_sat_f64_u(jv)+s<<1)+4)))
	b3 = gU
O:
	if b3 != 93 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[39])) = 1
	b4 = 0
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = s + 1
	ke = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kf
	S = Fn898(m, c, b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b5&2 == b4 {
		T = S
		goto p
	}
	if S < 1 {
		T = S
		goto p
	}
	gY = Fn897(m, c, S, base.B2i32(b5&144 == 0))
	a = m.M
	T = gY
p:
	jx = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(jx, float64(0)) != 0 {
		goto P
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = T
	aM = gZ
Q:
	if aL != 1 {
		goto c
	}
	jz = *(*float64)(unsafe.Add(a, _consts[48]))
	cb = aM + base.I32_trunc_sat_f64_u(jz) + c<<3
	g1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if g1 != 0 {
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if g2 < 1114111 {
		goto c
	}
	g3 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	g4 = Fn861(m, 3, g3)
	a = m.M
	ce = g4
R:
	gf = ce
S:
	m.G0 = b + 496
	return gf
M:
	jr = *(*float64)(unsafe.Add(a, _consts[43]))
	if base.F64_eq(jr, float64(0)) != 0 {
		goto T
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	js = *(*float64)(unsafe.Add(a, _consts[44]))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(gN+base.I32_trunc_sat_f64_u(js)+r<<1)+4)))
	b0 = gO
U:
	if b0 != 94 {
		s = r
		aJ = 0
		goto n
	}
	b1 = 1
	b2 = r + b1
	*(*int32)(unsafe.Add(a, _consts[41])) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	s = b2
	aJ = b1
	goto n
T:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[0]))
	jt = *(*float64)(unsafe.Add(a, _consts[44]))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+base.I32_trunc_sat_f64_u(jt)+r)+4)))
	b0 = gR
	goto U
q:
	gI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gI
	gJ = 4673828216606031872
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gI
	Fn893(m, b, b+96)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	gH = 4678651774117085184
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	Fn893(m, b, b+48)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	F = Fn923(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kg
	g7 = 0
	kh = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kh
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	g8 = base.B2i32(h <= f)
	if h <= f {
		U = -1
		goto r
	}
	jB = *(*float64)(unsafe.Add(a, _consts[43]))
	if base.F64_eq(jB, float64(0)) != 0 {
		goto V
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[0]))
	jC = *(*float64)(unsafe.Add(a, _consts[44]))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(ha+base.I32_trunc_sat_f64_u(jC)+f<<1)+4)))
	U = hb
r:
	aN = f + 1
	if h <= aN {
		goto e
	}
	jE = *(*float64)(unsafe.Add(a, _consts[43]))
	if base.F64_eq(jE, float64(0)) != 0 {
		goto W
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	jF = *(*float64)(unsafe.Add(a, _consts[44]))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(hg+base.I32_trunc_sat_f64_u(jF)+aN<<1)+4)))
	aO = hh
X:
	if U != 38 {
		goto s
	}
	if aO != 38 {
		goto s
	}
	if h <= f {
		e = f
		i = F
		j = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	k = f
	n = F
	t = h
Y:
	hl = 0
	jH = *(*float64)(unsafe.Add(a, _consts[44]))
	u = V + base.I32_trunc_sat_f64_u(jH)
	jI = *(*float64)(unsafe.Add(a, _consts[43]))
	aP = base.F64_eq(jI, float64(0))
	if aP != 0 {
		goto Z
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(u+k<<1)+4)))
	cf = hm
aa:
	if cf != 38 {
		e = k
		i = n
		j = t
		goto b
	}
	aQ = k + 1
	if t <= aQ {
		e = k
		i = n
		j = t
		goto b
	}
	if aP != 0 {
		goto ab
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(u+aQ<<1)+4)))
	cg = ho
ac:
	if cg != 38 {
		e = k
		i = n
		j = t
		goto b
	}
	W = k + 2
	*(*int32)(unsafe.Add(a, _consts[41])) = W
	if t <= W {
		goto ad
	}
	if aP != 0 {
		goto ae
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(u+W<<1)+4)))
	ch = hq
af:
	if ch == 38 {
		goto ag
	}
ad:
	ci = n + c
	if n < 2 {
		goto ah
	}
	hs = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	jJ = *(*float64)(unsafe.Add(a, _consts[48]))
	aS = base.I32_trunc_sat_f64_u(jJ)
	cj = aR + aS
	v = c + 1
ai:
	aT = v << 3
	ck = cj + aT
	ht = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if v <= c {
		aU = aT
		goto t
	}
	G = aT
	cm = v + -1
aj:
	cn = cj + G
	co = *(*int32)(unsafe.Add(a, uint32(cn+-8)))
	if co <= cl {
		aU = G
		goto t
	}
	cp = aS + G
	cq = 2147483647
	if uint32(cp) < uint32(cq) {
		goto ak
	}
	cr = cq
al:
	cs = aR + cr
	hu = *(*int32)(unsafe.Add(a, uint32(cn+-4)))
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = hu
	*(*int32)(unsafe.Add(a, uint32(cs))) = co
	ct = G + -8
	cu = cm + -1
	if c <= cu {
		G = ct
		cm = cu
		goto aj
	}
	aU = ct
t:
	cv = aU + aS
	cw = 2147483647
	if uint32(cv) < uint32(cw) {
		goto am
	}
	cx = cw
an:
	cy = aR + cx
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(cy))) = cl
	cz = v + 1
	if cz < v {
		goto ao
	}
	aV = cz
ap:
	if aV < ci {
		v = aV
		goto ai
	}
ah:
	if n < 1 {
		aY = c
		goto aq
	}
	hv = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	jK = *(*float64)(unsafe.Add(a, _consts[48]))
	Y = base.I32_trunc_sat_f64_u(jK)
	cA = X + Y
	Z = X + (Y + c<<3)
	w = c
	cB = c
ar:
	aW = w << 3
	aX = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if w <= c {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cA+aW+-4)))
	if cD+1 < cC {
		goto u
	}
	if aX <= cD {
		aa = w
		goto v
	}
	cE = aW + -8
	hw = *(*int32)(unsafe.Add(a, uint32(cA+cE)))
	cF = cE + Y
	cG = 2147483647
	if uint32(cF) < uint32(cG) {
		goto as
	}
	cH = cG
at:
	cI = X + cH
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cI))) = hw
	aa = w
v:
	cN = cB + 1
	if cN < ci {
		Z = Z + 8
		w = aa
		cB = cN
		goto ar
	}
	aY = aa
aq:
	*(*int32)(unsafe.Add(a, _consts[46])) = aY
	cO = aY - c
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	aZ = Fn921(m)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if aZ < 0 {
		goto au
	}
	cP = b + 480
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[46]))
	cQ = (hz + 1) << 3
	a0 = *(*int32)(unsafe.Add(a, _consts[47]))
	if cQ <= a0 {
		goto av
	}
	if a0 != 0 {
		goto aw
	}
	Q = float64(4096)
ax:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto w
	}
	cR = base.I32_trunc_sat_f64_s(Q)
ay:
	o = cR
az:
	if o < cQ {
		o = o << 1
		goto az
	}
	if uint32(o) < 8193 {
		goto aA
	}
	hB = Fn1985(m, o, 0)
	a = m.M
	H = hB
f:
	cT = 2147483647
	if uint32(H) < uint32(cT) {
		goto aB
	}
	a2 = cT
aC:
	gg = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(gg, float64(0)) != 0 {
		goto x
	}
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[46]))
	cU = hK << 3
	if cU == hJ {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cV+a2, cV+base.I32_trunc_sat_f64_u(gg), cU)
x:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	hL = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, _consts[47])) = o
av:
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(cP))) = gp
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[46]))
	jL = *(*float64)(unsafe.Add(a, _consts[48]))
	cW = hN<<3 + base.I32_trunc_sat_f64_u(jL)
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto aD
	}
	cY = cX
aE:
	cZ = V + cY
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aZ
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = hP + 1
au:
	ki = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ki
	kj = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	kk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kl
	gq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gq
	gr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gq
	jM = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	c0 = Fn2088(m, b+176, b+160)
	a = m.M
	if c0 != 2 {
		c2 = c0
		goto aF
	}
	if gs == 2 {
		goto g
	}
	if gs&4294967167 != 67 {
		goto g
	}
	c1 = base.I32_trunc_sat_f64_u(jM)
	if c1 == 0 {
		goto aG
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(V+c1)))
	c2 = base.B2i32(hQ == 0)
aF:
	if c2 == 0 {
		goto g
	}
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
aH:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kt
	hS = *(*int32)(unsafe.Add(a, _consts[46]))
	a3 = hS - g
	c3 = a3 + g
	if a3 < 2 {
		goto aI
	}
	hT = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	jN = *(*float64)(unsafe.Add(a, _consts[48]))
	a5 = base.I32_trunc_sat_f64_u(jN)
	c4 = a4 + a5
	y = g + 1
aJ:
	a6 = y << 3
	c5 = c4 + a6
	hU = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if y <= g {
		a7 = a6
		goto y
	}
	I = a6
	c7 = y + -1
aK:
	c8 = c4 + I
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+-8)))
	if c9 <= c6 {
		a7 = I
		goto y
	}
	da = a5 + I
	db = 2147483647
	if uint32(da) < uint32(db) {
		goto aL
	}
	dc = db
aM:
	dd = a4 + dc
	hV = *(*int32)(unsafe.Add(a, uint32(c8+-4)))
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(dd))) = c9
	de = I + -8
	df = c7 + -1
	if g <= df {
		I = de
		c7 = df
		goto aK
	}
	a7 = de
y:
	dg = a7 + a5
	dh = 2147483647
	if uint32(dg) < uint32(dh) {
		goto aN
	}
	di = dh
aO:
	dj = a4 + di
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(dj))) = c6
	dk = y + 1
	if dk < y {
		goto aP
	}
	a8 = dk
aQ:
	if a8 < c3 {
		y = a8
		goto aJ
	}
aI:
	if a3 < 1 {
		bb = g
		goto aR
	}
	hW = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	jO = *(*float64)(unsafe.Add(a, _consts[48]))
	ad = base.I32_trunc_sat_f64_u(jO)
	dl = ac + ad
	ae = ac + (ad + g<<3)
	z = g
	dm = g
aS:
	a9 = z << 3
	ba = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if z <= g {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(dl+a9+-4)))
	if do+1 < dn {
		goto z
	}
	if ba <= do {
		af = z
		goto A
	}
	dp = a9 + -8
	hX = *(*int32)(unsafe.Add(a, uint32(dl+dp)))
	dq = dp + ad
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto aT
	}
	ds = dr
aU:
	dt = ac + ds
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(dt))) = hX
	af = z
A:
	dy = dm + 1
	if dy < c3 {
		ae = ae + 8
		z = af
		dm = dy
		goto aS
	}
	bb = af
aR:
	*(*int32)(unsafe.Add(a, _consts[46])) = bb
	dz = bb - g
	J = *(*int32)(unsafe.Add(a, _consts[46]))
	hY = m.G0
	bc = hY - 16
	m.G0 = bc
	if cO < 1 {
		aj = J
		goto h
	}
	if dz < 1 {
		aj = J
		goto h
	}
	dA = 0
	jP = *(*float64)(unsafe.Add(a, _consts[48]))
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = J
	bV = jP
	bd = dA
	be = dA
aV:
	dD = dB + base.I32_trunc_sat_f64_u(bV)
	dE = 3
	dF = dD + (be+c)<<(uint(dE)%32)
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = dD + (bd+g)<<(uint(dE)%32)
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI < dG {
		goto aW
	}
	bf = dI
aX:
	ag = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	hZ = base.B2i32(ag < ah)
	if ag < ah {
		goto aY
	}
	bg = ah
aZ:
	if bg < bf {
		ai = dC
		gi = bV
		goto a0
	}
	Fn863(m, bc, 1)
	a = m.M
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[46]))
	gh = *(*float64)(unsafe.Add(a, _consts[48]))
	dJ = h1<<3 + base.I32_trunc_sat_f64_u(gh)
	dK = 2147483647
	if uint32(dJ) < uint32(dK) {
		goto a1
	}
	dL = dK
a2:
	dM = dB + dL
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(dM))) = bf
	h2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[46]))
	dN = h3 + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = dN
	ai = dN
	gi = gh
a0:
	dO = be + hZ
	if cO <= dO {
		aj = ai
		goto h
	}
	dP = bd + base.B2i32(ah <= ag)
	if dP < dz {
		dC = ai
		bV = gi
		bd = dP
		be = dO
		goto aV
	}
	aj = ai
h:
	m.G0 = bc + 16
	ak = aj - J
	dQ = ak << 3
	if dQ == 0 {
		goto a3
	}
	jQ = *(*float64)(unsafe.Add(a, _consts[48]))
	dR = V + base.I32_trunc_sat_f64_u(jQ)
	base.MemoryCopy(m, dR+c<<3, dR+J<<3, dQ)
a3:
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ak + c
	bh = *(*int32)(unsafe.Add(a, _consts[41]))
	bi = *(*int32)(unsafe.Add(a, _consts[42]))
	if bh < bi {
		k = bh
		n = ak
		t = bi
		goto Y
	}
	e = bh
	i = ak
	j = bi
b:
	if j <= e {
		goto q
	}
	j6 = *(*float64)(unsafe.Add(a, _consts[43]))
	if base.F64_eq(j6, float64(0)) != 0 {
		goto a4
	}
	ja = 0
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	j7 = *(*float64)(unsafe.Add(a, _consts[44]))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(j7)+e<<1)+4)))
	f0 = jb
	f1 = fY
a5:
	if f0 != 93 {
		goto q
	}
	je = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = e + 1
	if aJ == je {
		goto B
	}
	gD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gD
	kS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kT
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gD
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	f2 = Fn2088(m, b+80, b+64)
	a = m.M
	if f2 != 2 {
		f4 = f2
		goto a6
	}
	if gF == 2 {
		goto d
	}
	if gF&4294967167 != 67 {
		goto d
	}
	f3 = base.I32_trunc_sat_f64_u(j9)
	if f3 == 0 {
		goto B
	}
	jf = *(*int32)(unsafe.Add(a, uint32(f1+f3)))
	f4 = base.B2i32(jf == 0)
a6:
	if f4 == 0 {
		goto d
	}
B:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kV
	jg = 0
	aH = Fn898(m, c, i)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, _consts[52]))
	if f5&2 == jg {
		aI = aH
		goto C
	}
	if aH < 1 {
		aI = aH
		goto C
	}
	jh = Fn897(m, c, aH, base.B2i32(f5&144 == 0))
	a = m.M
	aI = jh
C:
	ka = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(ka, float64(0)) != 0 {
		goto a7
	}
	ji = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = aI
	bU = ji
a8:
	if bT != 1 {
		goto i
	}
	kc = *(*float64)(unsafe.Add(a, _consts[48]))
	gb = bU + base.I32_trunc_sat_f64_u(kc) + c<<3
	jk = *(*int32)(unsafe.Add(a, uint32(gb)))
	if jk != 0 {
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if jl < 1114111 {
		goto i
	}
	jm = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	jn = Fn861(m, 3, jm)
	a = m.M
	ge = jn
a9:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, _consts[39])) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, _consts[40])) = kX
	gf = ge
	goto S
N:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[0]))
	jw = *(*float64)(unsafe.Add(a, _consts[44]))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+base.I32_trunc_sat_f64_u(jw)+s)+4)))
	b3 = gX
	goto O
P:
	g0 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = Fn898(m, c, T)
	a = m.M
	aK = Fn900(m, c, b7, 1114111)
	a = m.M
	b8 = aK << 3
	if b8 == g0 {
		goto ba
	}
	jy = *(*float64)(unsafe.Add(a, _consts[48]))
	b9 = b6 + base.I32_trunc_sat_f64_u(jy)
	ca = 3
	base.MemoryCopy(m, b9+c<<(uint(ca)%32), b9+(b7+c)<<(uint(ca)%32), b8)
ba:
	*(*int32)(unsafe.Add(a, _consts[46])) = aK + c
	aL = aK
	aM = b6
	goto Q
c:
	g5 = 0
	cc = Fn861(m, 2, g5)
	a = m.M
	jA = *(*float64)(unsafe.Add(a, _consts[50]))
	cd = aM + cc*24 + base.I32_trunc_sat_f64_u(jA)
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = c
	ce = cc
	goto R
a:
	return 0
V:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[0]))
	jD = *(*float64)(unsafe.Add(a, _consts[44]))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+base.I32_trunc_sat_f64_u(jD)+f)+4)))
	U = he
	goto r
bb:
	if h <= f {
		e = f
		i = F
		j = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	l = f
	p = F
	K = h
bc:
	ig = 0
	jU = *(*float64)(unsafe.Add(a, _consts[44]))
	an = am + base.I32_trunc_sat_f64_u(jU)
	jV = *(*float64)(unsafe.Add(a, _consts[43]))
	d1 = base.F64_eq(jV, float64(0))
	if d1 != 0 {
		goto bd
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(an+l<<1)+4)))
	d2 = ih
be:
	if d2 != 45 {
		e = l
		i = p
		j = K
		goto b
	}
	bk = l + 1
	if K <= bk {
		e = l
		i = p
		j = K
		goto b
	}
	if d1 != 0 {
		goto bf
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(an+bk<<1)+4)))
	d3 = ij
bg:
	if d3 != 45 {
		e = l
		i = p
		j = K
		goto b
	}
	d4 = 2
	*(*int32)(unsafe.Add(a, _consts[41])) = l + d4
	d5 = p + c
	if p < d4 {
		goto bh
	}
	il = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	jW = *(*float64)(unsafe.Add(a, _consts[48]))
	bm = base.I32_trunc_sat_f64_u(jW)
	d6 = bl + bm
	A = c + 1
bi:
	bn = A << 3
	d7 = d6 + bn
	im = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if A <= c {
		bo = bn
		goto D
	}
	L = bn
	d9 = A + -1
bj:
	ea = d6 + L
	eb = *(*int32)(unsafe.Add(a, uint32(ea+-8)))
	if eb <= d8 {
		bo = L
		goto D
	}
	ec = bm + L
	ed = 2147483647
	if uint32(ec) < uint32(ed) {
		goto bk
	}
	ee = ed
bl:
	ef = bl + ee
	in = *(*int32)(unsafe.Add(a, uint32(ea+-4)))
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = in
	*(*int32)(unsafe.Add(a, uint32(ef))) = eb
	eg = L + -8
	eh = d9 + -1
	if c <= eh {
		L = eg
		d9 = eh
		goto bj
	}
	bo = eg
D:
	ei = bo + bm
	ej = 2147483647
	if uint32(ei) < uint32(ej) {
		goto bm
	}
	ek = ej
bn:
	el = bl + ek
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(el))) = d8
	em = A + 1
	if em < A {
		goto bo
	}
	bp = em
bp:
	if bp < d5 {
		A = bp
		goto bi
	}
bh:
	if p < 1 {
		bs = c
		goto bq
	}
	io = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	jX = *(*float64)(unsafe.Add(a, _consts[48]))
	ap = base.I32_trunc_sat_f64_u(jX)
	en = ao + ap
	aq = ao + (ap + c<<3)
	B = c
	eo = c
br:
	bq = B << 3
	br = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ep = *(*int32)(unsafe.Add(a, uint32(aq)))
	if B <= c {
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(en+bq+-4)))
	if eq+1 < ep {
		goto E
	}
	if br <= eq {
		ar = B
		goto F
	}
	er = bq + -8
	ip = *(*int32)(unsafe.Add(a, uint32(en+er)))
	es = er + ap
	et = 2147483647
	if uint32(es) < uint32(et) {
		goto bs
	}
	eu = et
bt:
	ev = ao + eu
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ev))) = ip
	ar = B
F:
	eA = eo + 1
	if eA < d5 {
		aq = aq + 8
		B = ar
		eo = eA
		goto br
	}
	bs = ar
bq:
	*(*int32)(unsafe.Add(a, _consts[46])) = bs
	eB = bs - c
	d = *(*int32)(unsafe.Add(a, _consts[46]))
	bt = Fn921(m)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if bt < 0 {
		goto bu
	}
	eC = b + 480
	ir = 0
	is = *(*int32)(unsafe.Add(a, _consts[46]))
	eD = (is + 1) << 3
	bu = *(*int32)(unsafe.Add(a, _consts[47]))
	if eD <= bu {
		goto bv
	}
	if bu != 0 {
		goto bw
	}
	R = float64(4096)
bx:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto G
	}
	eE = base.I32_trunc_sat_f64_s(R)
by:
	q = eE
bz:
	if q < eD {
		q = q << 1
		goto bz
	}
	if uint32(q) < 8193 {
		goto bA
	}
	iu = Fn1985(m, q, 0)
	a = m.M
	N = iu
j:
	eG = 2147483647
	if uint32(N) < uint32(eG) {
		goto bB
	}
	bw = eG
bC:
	gj = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(gj, float64(0)) != 0 {
		goto H
	}
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[46]))
	eH = iD << 3
	if eH == iC {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eI+bw, eI+base.I32_trunc_sat_f64_u(gj), eH)
H:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	iE = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(bw)
	*(*int32)(unsafe.Add(a, _consts[47])) = q
bv:
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = gA
	*(*int64)(unsafe.Add(a, uint32(eC))) = gA
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[46]))
	jY = *(*float64)(unsafe.Add(a, _consts[48]))
	eJ = iG<<3 + base.I32_trunc_sat_f64_u(jY)
	eK = 2147483647
	if uint32(eJ) < uint32(eK) {
		goto bD
	}
	eL = eK
bE:
	eM = am + eL
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(eM))) = bt
	iH = 0
	iI = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = iI + 1
bu:
	kG = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kG
	kH = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bY
	kI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bY
	gB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	eN = Fn2088(m, b+256, b+240)
	a = m.M
	if eN != 2 {
		eP = eN
		goto bF
	}
	if gC == 2 {
		goto k
	}
	if gC&4294967167 != 67 {
		goto k
	}
	eO = base.I32_trunc_sat_f64_u(jZ)
	if eO == 0 {
		goto bG
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(am+eO)))
	eP = base.B2i32(iJ == 0)
bF:
	if eP == 0 {
		goto k
	}
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
bH:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kR
	iL = *(*int32)(unsafe.Add(a, _consts[46]))
	bx = iL - d
	eQ = bx + d
	if bx < 2 {
		goto bI
	}
	iM = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	j0 = *(*float64)(unsafe.Add(a, _consts[48]))
	bz = base.I32_trunc_sat_f64_u(j0)
	eR = by + bz
	D = d + 1
bJ:
	bA = D << 3
	eS = eR + bA
	iN = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if D <= d {
		bB = bA
		goto I
	}
	O = bA
	eU = D + -1
bK:
	eV = eR + O
	eW = *(*int32)(unsafe.Add(a, uint32(eV+-8)))
	if eW <= eT {
		bB = O
		goto I
	}
	eX = bz + O
	eY = 2147483647
	if uint32(eX) < uint32(eY) {
		goto bL
	}
	eZ = eY
bM:
	e0 = by + eZ
	iO = *(*int32)(unsafe.Add(a, uint32(eV+-4)))
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(e0))) = eW
	e1 = O + -8
	e2 = eU + -1
	if d <= e2 {
		O = e1
		eU = e2
		goto bK
	}
	bB = e1
I:
	e3 = bB + bz
	e4 = 2147483647
	if uint32(e3) < uint32(e4) {
		goto bN
	}
	e5 = e4
bO:
	e6 = by + e5
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = iN
	*(*int32)(unsafe.Add(a, uint32(e6))) = eT
	e7 = D + 1
	if e7 < D {
		goto bP
	}
	bC = e7
bQ:
	if bC < eQ {
		D = bC
		goto bJ
	}
bI:
	if bx < 1 {
		bF = d
		goto bR
	}
	iP = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	j1 = *(*float64)(unsafe.Add(a, _consts[48]))
	au = base.I32_trunc_sat_f64_u(j1)
	e8 = at + au
	av = at + (au + d<<3)
	E = d
	e9 = d
bS:
	bD = E << 3
	bE = *(*int32)(unsafe.Add(a, uint32(av+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(av)))
	if E <= d {
		goto J
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e8+bD+-4)))
	if fb+1 < fa {
		goto J
	}
	if bE <= fb {
		aw = E
		goto K
	}
	fc = bD + -8
	iQ = *(*int32)(unsafe.Add(a, uint32(e8+fc)))
	fd = fc + au
	fe = 2147483647
	if uint32(fd) < uint32(fe) {
		goto bT
	}
	ff = fe
bU:
	fg = at + ff
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(fg))) = iQ
	aw = E
K:
	fl = e9 + 1
	if fl < eQ {
		av = av + 8
		E = aw
		e9 = fl
		goto bS
	}
	bF = aw
bR:
	*(*int32)(unsafe.Add(a, _consts[46])) = bF
	fm = bF - d
	iR = 0
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
	bG = 1114111
	iS = m.G0
	ay = iS - 16
	m.G0 = ay
	if fm < 1 {
		aB = iR
		bK = ax
		goto L
	}
	iT = 0
	fn = *(*int32)(unsafe.Add(a, _consts[0]))
	j2 = *(*float64)(unsafe.Add(a, _consts[48]))
	az = fn + d<<3
	bH = d + 1
	bI = iT
	fo = ax
	bW = j2
bV:
	fp = base.I32_trunc_sat_f64_u(bW)
	fq = *(*int32)(unsafe.Add(a, uint32(az+fp)))
	if fq <= bI {
		aA = fo
		gl = bW
		fx = fp
		goto bW
	}
	Fn863(m, ay, 1)
	a = m.M
	iU = 0
	iV = *(*int32)(unsafe.Add(a, _consts[46]))
	gk = *(*float64)(unsafe.Add(a, _consts[48]))
	fr = base.I32_trunc_sat_f64_u(gk)
	fs = iV<<3 + fr
	ft = 2147483647
	if uint32(fs) < uint32(ft) {
		goto bX
	}
	fu = ft
bY:
	fv = fn + fu
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = fq + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = bI
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[46]))
	fw = iX + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = fw
	aA = fw
	gl = gk
	fx = fr
bW:
	fy = *(*int32)(unsafe.Add(a, uint32(az+fx+4)))
	bJ = fy + 1
	if bG <= fy {
		aB = bJ
		bK = aA
		goto L
	}
	if bH < fm+d {
		az = az + 8
		bH = bH + 1
		bI = bJ
		fo = aA
		bW = gl
		goto bV
	}
	aB = bJ
	bK = aA
L:
	if bG < aB {
		fE = bK
		goto bZ
	}
	Fn863(m, ay, 1)
	a = m.M
	iY = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[0]))
	i0 = *(*int32)(unsafe.Add(a, _consts[46]))
	j3 = *(*float64)(unsafe.Add(a, _consts[48]))
	fz = i0<<3 + base.I32_trunc_sat_f64_u(j3)
	fA = 2147483647
	if uint32(fz) < uint32(fA) {
		goto b0
	}
	fB = fA
b1:
	fC = iZ + fB
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(fC))) = aB
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[46]))
	fD = i2 + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = fD
	fE = fD
bZ:
	m.G0 = ay + 16
	fF = fE - ax
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	i3 = m.G0
	bL = i3 - 16
	m.G0 = bL
	if eB < 1 {
		aF = P
		goto l
	}
	if fF < 1 {
		aF = P
		goto l
	}
	fG = 0
	j4 = *(*float64)(unsafe.Add(a, _consts[48]))
	fH = *(*int32)(unsafe.Add(a, _consts[0]))
	fI = P
	bX = j4
	bM = fG
	bN = fG
b2:
	fJ = fH + base.I32_trunc_sat_f64_u(bX)
	fK = 3
	fL = fJ + (bN+c)<<(uint(fK)%32)
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = fJ + (bM+ax)<<(uint(fK)%32)
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO < fM {
		goto b3
	}
	bO = fO
b4:
	aC = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	i4 = base.B2i32(aC < aD)
	if aC < aD {
		goto b5
	}
	bP = aD
b6:
	if bP < bO {
		aE = fI
		gn = bX
		goto b7
	}
	Fn863(m, bL, 1)
	a = m.M
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[46]))
	gm = *(*float64)(unsafe.Add(a, _consts[48]))
	fP = i6<<3 + base.I32_trunc_sat_f64_u(gm)
	fQ = 2147483647
	if uint32(fP) < uint32(fQ) {
		goto b8
	}
	fR = fQ
b9:
	fS = fH + fR
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(fS))) = bO
	i7 = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[46]))
	fT = i8 + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = fT
	aE = fT
	gn = gm
b7:
	fU = bN + i4
	if eB <= fU {
		aF = aE
		goto l
	}
	fV = bM + base.B2i32(aD <= aC)
	if fV < fF {
		fI = aE
		bX = gn
		bM = fV
		bN = fU
		goto b2
	}
	aF = aE
l:
	m.G0 = bL + 16
	aG = aF - P
	fW = aG << 3
	if fW == 0 {
		goto ca
	}
	j5 = *(*float64)(unsafe.Add(a, _consts[48]))
	fX = am + base.I32_trunc_sat_f64_u(j5)
	base.MemoryCopy(m, fX+c<<3, fX+P<<3, fW)
ca:
	i9 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = aG + c
	bQ = *(*int32)(unsafe.Add(a, _consts[41]))
	bR = *(*int32)(unsafe.Add(a, _consts[42]))
	if bQ < bR {
		l = bQ
		p = aG
		K = bR
		goto bc
	}
	e = bQ
	i = aG
	j = bR
	goto b
ag:
	gy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gy
	gz = 4678647376070574080
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	Fn893(m, b, b+16)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h <= f {
		goto cb
	}
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	al = f
	bj = F
	dT = h
cc:
	h5 = 0
	jR = *(*float64)(unsafe.Add(a, _consts[44]))
	dU = dS + base.I32_trunc_sat_f64_u(jR)
	jS = *(*float64)(unsafe.Add(a, _consts[43]))
	if base.F64_eq(jS, float64(0)) != 0 {
		goto cd
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(dU+al<<1)+4)))
	dV = h6
ce:
	if dV == 93 {
		e = al
		i = bj
		j = dT
		goto b
	}
	h8 = Fn923(m)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ku
	kv = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kv
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gt
	gu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gu
	kw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gt
	jT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	dW = Fn2088(m, b+336, b+320)
	a = m.M
	if dW != 2 {
		dY = dW
		goto cf
	}
	if gv == 2 {
		goto m
	}
	if gv&4294967167 != 67 {
		goto m
	}
	dX = base.I32_trunc_sat_f64_u(jT)
	if dX == 0 {
		goto cg
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dS+dX)))
	dY = base.B2i32(ia == 0)
cf:
	if dY == 0 {
		goto m
	}
cg:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kz
ch:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kF
	ic = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[41]))
	d0 = *(*int32)(unsafe.Add(a, _consts[42]))
	if dZ < d0 {
		al = dZ
		bj = h8 + bj
		dT = d0
		goto cc
	}
cb:
	gw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gw
	gx = 4673828216606031872
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gw
	Fn893(m, b, b+272)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[0]))
	jG = *(*float64)(unsafe.Add(a, _consts[44]))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+base.I32_trunc_sat_f64_u(jG)+aN)+4)))
	aO = hk
	goto X
s:
	if U != 45 {
		goto e
	}
	if aO == 45 {
		goto bb
	}
	goto e
Z:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(u+k)+4)))
	cf = hn
	goto aa
ab:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(u+aQ)+4)))
	cg = hp
	goto ac
ae:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(u+W)+4)))
	ch = hr
	goto af
ak:
	cr = cp
	goto al
am:
	cx = cv
	goto an
ao:
	aV = 2147483647
	goto ap
u:
	cJ = aW + Y
	cK = 2147483647
	if uint32(cJ) < uint32(cK) {
		goto ci
	}
	cL = cK
cj:
	cM = X + cL
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cM))) = cC
	aa = w + 1
	goto v
as:
	cH = cF
	goto at
ci:
	cL = cJ
	goto cj
w:
	hA = Fn1972(m, Q)
	a = m.M
	cR = hA
	goto ay
aw:
	Q = base.F64_convert_i32_s(a0)
	goto ax
aA:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[51]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[28]))))
	a1 = cS * 12
	x = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[29])))
	hC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30])))
	if uint32(hC) <= uint32(x) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[29]))) = x + ab
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[31]))
	hF = 254
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(x)>>4)))) = uint8(hF)
	if ab == hD {
		H = x
		goto f
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hH+x, hG, ab)
	H = x
	goto f
ck:
	hI = Fn1985(m, ab, 0)
	a = m.M
	H = hI
	goto f
aB:
	a2 = H
	goto aC
aD:
	cY = cW
	goto aE
g:
	km = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kr
	Fn867(m, b+480, b+144, b+128, b+112)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto aH
aL:
	dc = da
	goto aM
aN:
	di = dg
	goto aO
aP:
	a8 = 2147483647
	goto aQ
z:
	du = a9 + ad
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto cl
	}
	dw = dv
cm:
	dx = ac + dw
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(dx))) = dn
	af = z + 1
	goto A
aT:
	ds = dq
	goto aU
cl:
	dw = du
	goto cm
aW:
	bf = dG
	goto aX
aY:
	bg = ag
	goto aZ
a1:
	dL = dJ
	goto a2
cd:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dU+al)+4)))
	dV = h7
	goto ce
m:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kD
	Fn866(m, b+480, b+304, b+288)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto ch
bd:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(an+l)+4)))
	d2 = ii
	goto be
bf:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(an+bk)+4)))
	d3 = ik
	goto bg
bk:
	ee = ec
	goto bl
bm:
	ek = ei
	goto bn
bo:
	bp = 2147483647
	goto bp
E:
	ew = bq + ap
	ex = 2147483647
	if uint32(ew) < uint32(ex) {
		goto cn
	}
	ey = ex
co:
	ez = ao + ey
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ez))) = ep
	ar = B + 1
	goto F
bs:
	eu = es
	goto bt
cn:
	ey = ew
	goto co
G:
	it = Fn1972(m, R)
	a = m.M
	eE = it
	goto by
bw:
	R = base.F64_convert_i32_s(bu)
	goto bx
bA:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[51]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(eF<<1)+uint32(_consts[28]))))
	bv = eF * 12
	C = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[29])))
	iv = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[30])))
	if uint32(iv) <= uint32(C) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[29]))) = C + as
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[31]))
	iy = 254
	*(*uint8)(unsafe.Add(a, uint32(ix+int32(uint32(C)>>4)))) = uint8(iy)
	if as == iw {
		N = C
		goto j
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, iA+C, iz, as)
	N = C
	goto j
cp:
	iB = Fn1985(m, as, 0)
	a = m.M
	N = iB
	goto j
bB:
	bw = N
	goto bC
bD:
	eL = eJ
	goto bE
k:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kP
	Fn867(m, b+480, b+224, b+208, b+192)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto bH
bL:
	eZ = eX
	goto bM
bN:
	e5 = e3
	goto bO
bP:
	bC = 2147483647
	goto bQ
J:
	fh = bD + au
	fi = 2147483647
	if uint32(fh) < uint32(fi) {
		goto cq
	}
	fj = fi
cr:
	fk = at + fj
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(fk))) = fa
	aw = E + 1
	goto K
bT:
	ff = fd
	goto bU
cq:
	fj = fh
	goto cr
bX:
	fu = fs
	goto bY
b0:
	fB = fz
	goto b1
b3:
	bO = fM
	goto b4
b5:
	bP = aC
	goto b6
b8:
	fR = fP
	goto b9
a4:
	jc = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[0]))
	j8 = *(*float64)(unsafe.Add(a, _consts[44]))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+base.I32_trunc_sat_f64_u(j8)+e)+4)))
	f0 = jd
	f1 = fZ
	goto a5
a7:
	jj = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	f7 = Fn898(m, c, aI)
	a = m.M
	bS = Fn900(m, c, f7, 1114111)
	a = m.M
	f8 = bS << 3
	if f8 == jj {
		goto cs
	}
	kb = *(*float64)(unsafe.Add(a, _consts[48]))
	f9 = f6 + base.I32_trunc_sat_f64_u(kb)
	ga = 3
	base.MemoryCopy(m, f9+c<<(uint(ga)%32), f9+(f7+c)<<(uint(ga)%32), f8)
cs:
	*(*int32)(unsafe.Add(a, _consts[46])) = bS + c
	bT = bS
	bU = f6
	goto a8
i:
	jo = 0
	gc = Fn861(m, 2, jo)
	a = m.M
	kd = *(*float64)(unsafe.Add(a, _consts[50]))
	gd = bU + gc*24 + base.I32_trunc_sat_f64_u(kd)
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = c
	ge = gc
	goto a9
}
func Fn923(m *base.Module) int32 {
	a := m.M
	var at, b, au, h, av, aw, ax, o, A, ay, az, B, aA, aB, C, aC int32
	var c, D, p, E, F, aD, aE, G, aF, aG, H, s, aH, I, aI, aJ int32
	var J, t, aK, K, d, aL, L, q, u, f, aM, aN, aO, aP, aQ, aR int32
	var aS, i, N, v, aT, aU, O, P, aV, aW, aX, Q, R, S, T, aY int32
	var aZ, U, a0, a1, j, V, a2, a3, W, w, a4, X, e, a5, Y, r int32
	var x, g, a6, a7, a8, a9, ba, bb, bc, k, Z, y, bd, be, aa, ab int32
	var bf, bg, bh, ac, ad, ae, af, bi, bj, ag, z int32
	var ah, ai, aj, ak, l, al, bk, n, am, bl float64
	var an, ao, ap, aq, ar, as int64
	_, _, _, _, _, _, _, _, _, _, _ = ax, az, aB, aI, aV, aW, aY, a2, bf, bg, bi
	at = m.G0
	b = at - 80
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, _consts[46]))
	h = Fn921(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if -1 < h {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[46]))
	z = aw
e:
	m.G0 = b + 80
	return z - au
j:
	ax = 0
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	if o < A {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ay
b:
	V = b + 64
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[46]))
	W = (a3 + 1) << 3
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	if W <= w {
		goto l
	}
	if w != 0 {
		goto m
	}
	n = float64(4096)
n:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto f
	}
	X = base.I32_trunc_sat_f64_s(n)
o:
	e = X
p:
	if e < W {
		e = e << 1
		goto p
	}
	if uint32(e) < 8193 {
		goto q
	}
	a5 = Fn1985(m, e, 0)
	a = m.M
	k = a5
c:
	Z = 2147483647
	if uint32(k) < uint32(Z) {
		goto r
	}
	y = Z
s:
	am = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(am, float64(0)) != 0 {
		goto g
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[46]))
	aa = be << 3
	if aa == bd {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ab+y, ab+base.I32_trunc_sat_f64_u(am), aa)
g:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	bf = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(y)
	*(*int32)(unsafe.Add(a, _consts[47])) = e
l:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(V))) = as
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[46]))
	bl = *(*float64)(unsafe.Add(a, _consts[48]))
	ac = bh<<3 + base.I32_trunc_sat_f64_u(bl)
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto t
	}
	ae = ad
u:
	af = j + ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(af))) = h
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[46]))
	ag = bj + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = ag
	z = ag
	goto e
a:
	return 0
k:
	ah = *(*float64)(unsafe.Add(a, _consts[43]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto v
	}
	az = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, _consts[44]))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(ai)+o<<1)+4)))
	c = B
	ak = ai
	D = aA
w:
	if D != 45 {
		j = c
		goto b
	}
	p = o + 1
	if A <= p {
		goto x
	}
	E = c + base.I32_trunc_sat_f64_u(ak)
	if base.F64_eq(ah, float64(0)) != 0 {
		goto y
	}
	F = E + p<<1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if aD == 93 {
		j = c
		goto b
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	H = aE
z:
	if H == 45 {
		j = c
		goto b
	}
x:
	*(*int32)(unsafe.Add(a, _consts[41])) = p
	s = Fn921(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if s <= -1 {
		goto A
	}
	if uint32(s) < uint32(h) {
		goto B
	}
	I = b + 64
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	J = (aJ + 1) << 3
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	if J <= t {
		goto C
	}
	if t != 0 {
		goto D
	}
	l = float64(4096)
E:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	K = base.I32_trunc_sat_f64_s(l)
F:
	d = K
G:
	if d < J {
		d = d << 1
		goto G
	}
	if uint32(d) < 8193 {
		goto H
	}
	aL = Fn1985(m, d, 0)
	a = m.M
	i = aL
d:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto I
	}
	v = N
J:
	al = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(al, float64(0)) != 0 {
		goto i
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[46]))
	O = aU << 3
	if O == aT {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, P+v, P+base.I32_trunc_sat_f64_u(al), O)
i:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, _consts[47])) = d
C:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(I))) = an
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[46]))
	bk = *(*float64)(unsafe.Add(a, _consts[48]))
	Q = aX<<3 + base.I32_trunc_sat_f64_u(bk)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto K
	}
	S = R
L:
	T = c + S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[46]))
	U = aZ + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = U
	z = U
	goto e
v:
	aB = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, _consts[44]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(aj)+o)+4)))
	c = C
	ak = aj
	D = aC
	goto w
y:
	G = E + p
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aF == 93 {
		j = c
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	H = aG
	goto z
B:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = 4673861201954865152
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn893(m, b, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = 4673850206838587392
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn893(m, b, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = Fn1972(m, l)
	a = m.M
	K = aK
	goto F
D:
	l = base.F64_convert_i32_s(t)
	goto E
H:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[51]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[28]))))
	u = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	if uint32(aM) <= uint32(f) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29]))) = f + q
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[31]))
	aP = 254
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)))) = uint8(aP)
	if q == aN {
		i = f
		goto d
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aR+f, aQ, q)
	i = f
	goto d
M:
	aS = Fn1985(m, q, 0)
	a = m.M
	i = aS
	goto d
I:
	v = i
	goto J
K:
	S = Q
	goto L
f:
	a4 = Fn1972(m, n)
	a = m.M
	X = a4
	goto o
m:
	n = base.F64_convert_i32_s(w)
	goto n
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[51]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[28]))))
	x = Y * 12
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[29])))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	if uint32(a6) <= uint32(g) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[29]))) = g + r
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[31]))
	a9 = 254
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(g)>>4)))) = uint8(a9)
	if r == a7 {
		k = g
		goto c
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bb+g, ba, r)
	k = g
	goto c
N:
	bc = Fn1985(m, r, 0)
	a = m.M
	k = bc
	goto c
r:
	y = k
	goto s
t:
	ae = ac
	goto u
}
func Fn1270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c9 = Fn1265(m, l1)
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
	df = Fn1265(m, l1)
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
	Fn1271(m, b+16, l1, z, ac, c, l3)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = 28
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
	dk = Fn1265(m, l1)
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
	dp = Fn1265(m, l1)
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
	du = Fn1265(m, l1)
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
	dz = Fn1265(m, l1)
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
	dE = Fn1265(m, l1)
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
	dJ = Fn1265(m, l1)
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
	dO = Fn1265(m, l1)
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
	Fn2150(m, aL, base.I64_extend_i32_u(Q), 0, jR+89)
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
	dT = Fn1265(m, l1)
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
	dY = Fn1265(m, l1)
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
	d3 = Fn1265(m, l1)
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
	d8 = Fn1265(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = 28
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
	g3 = Fn1272(m, l1, l3)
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
	ek = Fn1265(m, l1)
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
	ed = Fn1265(m, l1)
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
	ep = Fn1265(m, l1)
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
	ew = Fn1265(m, l1)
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
	eC = Fn1265(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = 28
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
	tq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = tq | 1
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
	eN = Fn1265(m, l1)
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
	Fn2133(m, b+48, ph, pi, pj, pk)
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
	Fn2150(m, aZ, r, 0, k9+49)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = 68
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
	Fn2133(m, b+112, pp, pq, hj, hk)
	a = m.M
	pr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ps = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Fn2133(m, b+96, pr, ps, hj, hk)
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
	Fn2150(m, a0, base.I64_extend_i32_u(ld), g7, 112-le)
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
	Fn2150(m, a1, base.I64_extend_i32_u(aY), 0, 112-lg)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = 68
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
	Fn2133(m, b+160, px, py, hq, hr)
	a = m.M
	pz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	pA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn2133(m, b+144, pz, pA, hq, hr)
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
	Fn2150(m, a2, base.I64_extend_i32_u(lk), hf, 112-ll)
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
	Fn2133(m, b+192, pH, pI, pJ, pK)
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
	Fn2150(m, a3, base.I64_extend_i32_u(lp), hm, 112-lq)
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
	Fn2133(m, b+272, pR, pS, pT, pU)
	a = m.M
	lU = b + 256
	cl = *(*int32)(unsafe.Add(a, uint32((8-J)<<2)+uint32(_consts[55])))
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
	Fn2132(m, b+240, pX, pY, pZ, p0)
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
	Fn2150(m, a4, base.I64_extend_i32_u(lJ), ht, 112-lK)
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
	Fn2150(m, a5, base.I64_extend_i32_u(e5), 0, 112-lM)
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
	Fn2133(m, b+352, p7, p8, p9, qa)
	a = m.M
	mb = b + 336
	cn = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[56])))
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
	Fn2133(m, b+320, qd, qe, qf, qg)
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
	Fn2150(m, a6, base.I64_extend_i32_u(lQ), hB, 112-lR)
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
	Fn2150(m, a7, base.I64_extend_i32_u(e6), 0, 112-lT)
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
	Fn2150(m, a8, base.I64_extend_i32_u(lX), hJ, 112-lY)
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
	Fn2150(m, a9, base.I64_extend_i32_u(l7), hO, 112-l8)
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
	Fn2150(m, ba, base.I64_extend_i32_u(cm), 0, 112-ma)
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
	Fn2150(m, bb, base.I64_extend_i32_u(me), hW, 112-mf)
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
	fb = *(*int32)(unsafe.Add(a, uint32((8-fa)<<2)+uint32(_consts[55])))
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
	Fn2133(m, b+848, qn, qm, 0, 4619810130798575616)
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
	Fn2135(m, bk, qq, qr, qs, qt)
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
	Fn2133(m, b+800, qx, qw, 0, 4619810130798575616)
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
	Fn2135(m, bm, qA, qB, qC, qD)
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
	Fn2133(m, b+752, qH, qG, ie, 4619810130798575616)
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
	Fn2135(m, bo, qK, qL, qM, qN)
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
	Fn2133(m, b+704, qS, qT, qU, qV)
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
	Fn2135(m, bz, L, N, rf, rg)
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
	Fn2127(m, bG, D, E, 0, 4611404543450677248)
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
	Fn2135(m, bH, D, E, 0, 4611404543450677248)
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
		at = 33739456
		goto f
	}
	if base.B2i32(i|aa|(0|c3) == 0) == 0 {
		goto eR
	}
	at = 33739464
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
	Fn2135(m, bI, iu, it, G, p)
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
	Fn2135(m, bJ, rR, rS, iv, iw^int64(-9223372036854775807-1))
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
	Fn2133(m, b+416, y, ca, h, 4611123068473966592)
	a = m.M
	c4 = p & 9223372036854775807
	iL = 9223090561878065152
	if c4 == iL {
		goto e2
	}
	oj = base.B2i32(uint64(iL) < uint64(c4))
e3:
	if oj != 0 {
		au = 33739456
		goto g
	}
	if base.B2i32(h|G|(0|c4) == 0) == 0 {
		goto e4
	}
	au = 33739464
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
		av = 33739456
		goto h
	}
	if base.B2i32(ab|y|(4643211215818981376|c5) == 0) == 0 {
		goto e9
	}
	av = 33739464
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
	*(*int32)(unsafe.Add(a, _consts[53])) = 68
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
	Fn2133(m, g+32, ay, ax, 0, 9222809086901354496)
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
	Fn2133(m, g, az, aA, 0, base.I64_extend_i32_u(bL+16383)<<48)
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
	Fn2150(m, bi, base.I64_extend_i32_u(ar), 0, 112-m5)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bi)))
	h3 = ql
	h4 = base.I64_extend_i32_u(m5)<<48 + (qk ^ 281474976710656) + 4611404543450677248
	goto et
ev:
	na = base.I32_clz(ft) ^ 31
	Fn2150(m, bj, base.I64_extend_i32_u(ft), 0, 112-na)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	qp = *(*int64)(unsafe.Add(a, uint32(bj)))
	h6 = qp
	h7 = base.I64_extend_i32_u(na)<<48 + (qo ^ 281474976710656) + 4611404543450677248
	goto ew
ey:
	ng = base.I32_clz(fv) ^ 31
	Fn2150(m, bl, base.I64_extend_i32_u(fv), 0, 112-ng)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	qz = *(*int64)(unsafe.Add(a, uint32(bl)))
	h9 = qz
	ia = base.I64_extend_i32_u(ng)<<48 + (qy ^ 281474976710656) + 4611404543450677248
	goto ez
eB:
	nm = base.I32_clz(fw) ^ 31
	Fn2150(m, bn, base.I64_extend_i32_u(fw), 0, 112-nm)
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
	Fn2150(m, bp, base.I64_extend_i32_u(ns), ih, 112-nt)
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
	Fn2127(m, bv, c1, bX, q0, q1)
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
	Fn2135(m, bw, c1, bX, ip, iq^int64(-9223372036854775807-1))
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
	Fn2135(m, bx, ir, is, q7, q8)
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
	Fn2150(m, bs, s, 0, nC+49)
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
	Fn2150(m, bu, t, 0, nI+49)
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
	Fn2135(m, bB, L, N, rn, ro)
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
	Fn2150(m, by, u, 0, nR+49)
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
	Fn2135(m, bD, L, N, rv, rw)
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
	Fn2150(m, bA, v, 0, nV+49)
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
	Fn2135(m, bF, L, N, rD, rE)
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
	Fn2150(m, bC, w, 0, nZ+49)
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
	Fn2150(m, bE, x, 0, n3+49)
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
	at = 33739472
	goto f
fZ:
	if aa^i|(F^i) == 0 {
		goto f0
	}
	oe = 33739480
f1:
	at = oe
	goto f
fY:
	if aa^i|(F^i) == 0 {
		goto f2
	}
	od = 33739480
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
	at = 33739472
	goto f
fW:
	ob = base.B2i32(uint64(aa) < uint64(i))
	goto fX
f4:
	oc = base.B2i32(uint64(i) < uint64(aa))
	goto f5
f2:
	od = 33739464
	goto f3
f0:
	oe = 33739464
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
	au = 33739472
	goto g
ga:
	if G^h|(p^h) == 0 {
		goto gb
	}
	on = 33739480
gc:
	au = on
	goto g
f9:
	if G^h|(p^h) == 0 {
		goto gd
	}
	om = 33739480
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
	au = 33739472
	goto g
f7:
	ok = base.B2i32(uint64(G) < uint64(h))
	goto f8
gf:
	ol = base.B2i32(uint64(h) < uint64(G))
	goto gg
gd:
	om = 33739464
	goto ge
gb:
	on = 33739464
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
	av = 33739472
	goto h
gl:
	if y^ab|(H^O) == 0 {
		goto gm
	}
	ot = 33739480
gn:
	av = ot
	goto h
gk:
	if y^ab|(H^O) == 0 {
		goto gp
	}
	os = 33739480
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
	av = 33739472
	goto h
gi:
	oq = base.B2i32(uint64(y) < uint64(ab))
	goto gj
gr:
	or = base.B2i32(uint64(ab) < uint64(y))
	goto gs
gp:
	os = 33739464
	goto gq
gm:
	ot = 33739464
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
	Fn2133(m, g+64, ay, ax, 0, 32088147345014784)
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
	Fn2133(m, g+16, iR, iQ, 0, 9222809086901354496)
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
	Fn2133(m, g+48, iT, iS, 0, 32088147345014784)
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
func Fn1287(m *base.Module, l0 int32) {
	a := m.M
	var v, w, e, i, x, f, n, y, b, z, c, A, B, C, D, E int32
	var F, G, H, o, j, p, I, k, l, q, r, J, g, s, K, L int32
	var N, h, O, t, d, P, u int64
	var Q, R, S, T, U, V, W, X float64
	if l0 == 0 {
		goto b
	}
	if 1 <= l0 {
		goto d
	}
	n = 0
e:
	if n == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	b = y + l0
	z = m.G0
	c = z - 16
	m.G0 = c
	Q = *(*float64)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1995(m, Q, A)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1995(m, R, B)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(b)+32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1995(m, S, C)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1995(m, T, D)
	a = m.M
	U = *(*float64)(unsafe.Add(a, uint32(b)+64))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1995(m, U, E)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1995(m, V, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G != 1 {
		goto f
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+96))
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1995(m, W, H)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(o) < 2 {
		goto g
	}
	Fn1995(m, base.F64_convert_i32_u(o), 72)
	a = m.M
g:
	j = b + 168
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p < 1 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	k = j + I
	l = p
	q = 0
i:
	d = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(d) < 18444492273895866368 {
		g = l
		goto c
	}
	if d&4398046511104 == 0 {
		goto j
	}
	Fn1964(m, c, d)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = P
k:
	r = base.I32_wrap_i64(u)
	if uint32(r) < 3 {
		g = l
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	Fn1995(m, X, r)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = J
c:
	s = q + 1
	if s < g {
		k = k + 8
		l = g
		q = s
		goto i
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K != 2 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn2049(m, j, j+L)
	a = m.M
l:
	m.G0 = c + 16
b:
	return
d:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[25]))
	e = w + int32(uint32(l0)>>5)&67108832
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	h = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if N&h == 0 {
		f = v
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[57]))
	if x == i {
		goto m
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if O&h == 0 {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
m:
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if t&h != 0 {
		f = i
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t | h
	f = 1
a:
	n = f
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	u = int64(uint64(d)>>43) & 255
	goto k
}
func Fn1288(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, c, r, s, t, u, v, w, x, y, i, f, j, z int32
	var g, h, k, l, A, e, n, B, C int32
	var D, E, F, G, H, I, J, K float64
	var d, L, o int64
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	b = p + l0
	q = m.G0
	c = q - 16
	m.G0 = c
	D = *(*float64)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1995(m, D, r)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1995(m, E, s)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(b)+32))
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1995(m, F, t)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(b)+48))
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1995(m, G, u)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(b)+64))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1995(m, H, v)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1995(m, I, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x != 1 {
	} else {
		J = *(*float64)(unsafe.Add(a, uint32(b)+96))
		y = *(*int32)(unsafe.Add(a, uint32(b)+104))
		Fn1995(m, J, y)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(i) < 2 {
	} else {
		Fn1995(m, base.F64_convert_i32_u(i), 72)
		a = m.M
	}
	f = b + 168
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j < 1 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(b)+128))
		g = f + z
		h = j
		k = 0
		for {
			d = *(*int64)(unsafe.Add(a, uint32(g)))
			if uint64(d) < 18444492273895866368 {
				e = h
			} else {
				if d&4398046511104 == 0 {
					*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
					o = int64(uint64(d)>>43) & 255
				} else {
					Fn1964(m, c, d)
					a = m.M
					L = *(*int64)(unsafe.Add(a, uint32(c)+8))
					o = L
				}
				l = base.I32_wrap_i64(o)
				if uint32(l) < 3 {
					e = h
				} else {
					K = *(*float64)(unsafe.Add(a, uint32(c)))
					Fn1995(m, K, l)
					a = m.M
					A = *(*int32)(unsafe.Add(a, uint32(b)+132))
					e = A
				}
			}
			n = k + 1
			if n < e {
				g = g + 8
				h = e
				k = n
				continue
			}
			break
			break
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B != 2 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(b)+128))
		Fn2049(m, f, f+C)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a3, b, a4, a5, Z, a6, a7, a8, D, a9, ba, bb, n, bc, bd, be int32
	var bf, aa, ab, bg, bh, E, bi, bj, bk, o, bl, bm, bn, bo, ac, ad int32
	var bp, bq, br, F, bs, bt, bu, p, bv, bw, bx, by, ae, af, bz, bA int32
	var G, bB, bC, bD, q, bE, bF, bG, bH, ag, ah, bI, bJ, bK, bL, H int32
	var bM, bN, bO, r, bP, bQ, bR, bS, ai, aj, bT, bU, I, bV, bW, bX int32
	var s, bY, bZ, b0, b1, ak, al, b2, b3, b4, b5, b6, b7, am, b8, b9 int32
	var ca, cb, an, ao, cc, cd, ce, J, cf, cg, ch, t, ci, cj, ck, cl int32
	var ap, aq, cm, cn, co, cp, cq, cr, ar, as, cs, ct, cu, u, cv, cw int32
	var cx, v, cy, cz, cA, w, cB, cC, cD, x, cE, cF, cG, y, cH, cI int32
	var cJ, z, cK, cL, cM, A, cN, cO, cP, B, cQ, cR, cS, C, cT, cU int32
	var cV, at, cW, cX, cY, cZ, c0, c1 int32
	var c, c2, c3, c4, c5, c6, c7, c8, c9, da, db, au, dc, dd, K, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, d, do, dp, dq, dr, ds, dt int64
	var du, dv, av, dw, dx, L, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var e, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, aw, dS, dT, N, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, f, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ax, ea, eb, O, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, g, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, ay, eA, eB int64
	var P, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, h, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, az, eU, eV, Q, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, i, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, j, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, fD, aA, fE, fF, R, fG, fH, fI, fJ, fK, fL int64
	var fM, fN, k, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, f5, l, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var aB, aC, aD, aE, S, gL, aF, aG, aH, aI, T, gM, aJ, aK, aL, aM float64
	var U, gN, aN, aO, aP, aQ, V, gO, aR, aS, aT, aU, W, gP, aV, aW float64
	var aX, aY, X, gQ, gR, gS, gT, aZ, a0, a1, a2, Y, gU, gV float64
	_, _, _, _, _, _, _, _, _ = cw, cz, cC, cF, cI, cL, cO, cR, cU
	a3 = m.G0
	b = a3 - 4144
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a4-(b+2048)) < 131073 {
		goto q
	}
	Fn465(m, b+2048)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch Z + -1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2, 3, 6, 7, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 32, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 67, 68, 69, 70, 72, 73, 74, 75, 76, 77, 78, 79:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 8:
		goto L
	case 9:
		goto M
	case 10:
		goto N
	case 11:
		goto O
	case 27:
		goto P
	case 30:
		goto Q
	case 31:
		goto R
	case 33:
		goto S
	case 34:
		goto T
	case 39:
		goto U
	case 66:
		goto V
	case 71:
		goto W
	case 80:
		goto X
	default:
	}
	if Z == 195 {
		goto Y
	}
I:
	fU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fX
	Fn2092(m, b+1984, b+128, 2424, 1271880)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fZ
	cp = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if cp == 6 {
		goto Z
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f5
	Fn1290(m, b+1936, b+112, b+96, b+80)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
r:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gb
b:
	m.G0 = b + 4144
	return
a:
	return
s:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gK
	goto b
c:
	gH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gI
	Fn667(m, b+2032, b+208)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto s
t:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gG
	goto b
d:
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gE
	Fn930(m, b+2032, b+400)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto t
u:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gC
	goto b
e:
	gz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gA
	Fn1110(m, b+2000, b+608)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto u
v:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gy
	goto b
f:
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gw
	Fn1156(m, b+2032, b+800)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto v
w:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gu
	goto b
g:
	gr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gs
	Fn1004(m, b+2032, b+1040)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto w
x:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gq
	goto b
h:
	gk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gn
	Fn1023(m, b+2032, b+1248, b+1232)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto x
Y:
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gh
	at = b + 1632
	gi = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gj
	goto b
y:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gf
	goto b
i:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gd
	Fn1113(m, b+2000, b+1648)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto y
aa:
	cS = m.G0
	C = cS - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(C))) = 33561770
	cT = *(*int32)(unsafe.Add(a, _consts[59]))
	cU = Fn1957(m, cT, 33561788, C)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cP = m.G0
	B = cP - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(B))) = 33561770
	cQ = *(*int32)(unsafe.Add(a, _consts[59]))
	cR = Fn1957(m, cQ, 33561788, B)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cM = m.G0
	A = cM - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(A))) = 33561770
	cN = *(*int32)(unsafe.Add(a, _consts[59]))
	cO = Fn1957(m, cN, 33561788, A)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cJ = m.G0
	z = cJ - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(z))) = 33561770
	cK = *(*int32)(unsafe.Add(a, _consts[59]))
	cL = Fn1957(m, cK, 33561788, z)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cG = m.G0
	y = cG - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(y))) = 33561770
	cH = *(*int32)(unsafe.Add(a, _consts[59]))
	cI = Fn1957(m, cH, 33561788, y)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cD = m.G0
	x = cD - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(x))) = 33561770
	cE = *(*int32)(unsafe.Add(a, _consts[59]))
	cF = Fn1957(m, cE, 33561788, x)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cA = m.G0
	w = cA - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(w))) = 33561770
	cB = *(*int32)(unsafe.Add(a, _consts[59]))
	cC = Fn1957(m, cB, 33561788, w)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cx = m.G0
	v = cx - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(v))) = 33561770
	cy = *(*int32)(unsafe.Add(a, _consts[59]))
	cz = Fn1957(m, cy, 33561788, v)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cu = m.G0
	u = cu - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(u))) = 33561770
	cv = *(*int32)(unsafe.Add(a, _consts[59]))
	cw = Fn1957(m, cv, 33561788, u)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fD
	Fn572(m, b+1840, b+1824)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(aA+-1) {
		goto aj
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto z
	}
	goto i
W:
	b7 = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	gS = *(*float64)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(gS))+12))
	if b8 == b7 {
		goto ak
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fj
	Fn2092(m, b+2016, b+1616, 2424, 1270296)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fl
	ca = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if ca == 6 {
		goto al
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fr
	Fn1290(m, b+1936, b+1600, b+1584, b+1568)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
am:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fx
an:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fB
	goto b
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b5 != 36 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 67
	gR = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gR))
ap:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fh
	goto b
U:
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fd
	Fn776(m, l0, b+1440)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
T:
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eT
	Fn572(m, b+1856, b+1424)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(az+-1) {
		goto aq
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto A
	}
	goto h
S:
	ey = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ez
	Fn572(m, b+1872, b+1216)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(ay+-1) {
		goto ar
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto B
	}
	goto g
R:
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ex
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674778194652430336
	goto b
Q:
	eu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ev
	Fn1114(m, l0, b+1008)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
P:
	es = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = et
	Fn1049(m, l0, b+992)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
O:
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d9
	Fn572(m, b+1888, b+976)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(ax+-1) {
		goto as
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto C
	}
	goto f
N:
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dR
	Fn572(m, b+1904, b+784)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(aw+-1) {
		goto at
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto D
	}
	goto e
M:
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dP
	Fn587(m, l0, b+592)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
L:
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dv
	Fn572(m, b+1920, b+576)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(av+-1) {
		goto au
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto E
	}
	goto d
K:
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = db
	Fn572(m, b+1952, b+384)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(au+-1) {
		goto av
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto F
	}
	goto c
J:
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	Fn932(m, l0, b+192)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
H:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c7
	Fn1004(m, l0, b+176)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
G:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c5
	Fn1023(m, l0, b+160, b+144)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
F:
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = df
	Fn2092(m, b+2016, b+352, 2424, 1269936)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dh
	bd = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if bd == 6 {
		goto aw
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dn
	Fn1290(m, b+1936, b+336, b+320, b+304)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
ax:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dt
	goto s
av:
	if au == 0 {
		goto c
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dd
	D = b + 368
	K = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if K != 1 {
		goto ay
	}
	aD = *(*float64)(unsafe.Add(a, uint32(D)))
	aE = float64(0)
	n = base.F64_gt(aD, aE) | base.F64_lt(aD, aE)
j:
	if n == 0 {
		goto c
	}
	goto F
ay:
	S = *(*float64)(unsafe.Add(a, uint32(D)))
	if K&-129 == 67 {
		a9 = 0
		ba = *(*int32)(unsafe.Add(a, _consts[0]))
		bb = *(*int32)(unsafe.Add(a, uint32(ba+base.I32_trunc_sat_f64_u(S))))
		n = base.B2i32(bb != a9)
		goto j
	}
	if K == 4 {
		n = base.F64_ne(S, float64(0))
		goto j
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(S) != 0)
	goto j
aw:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	gL = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	aa = base.I32_trunc_sat_f64_u(gL)
	ab = *(*int32)(unsafe.Add(a, uint32(bf+aa)))
	if 1422 <= uint32(ab) {
		goto ai
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = d
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	bg = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[66])))
	m.T0[bg].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1936, base.I64_extend_i32_u(aa)|4294967296, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto ax
E:
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dz
	Fn2092(m, b+2016, b+544, 2424, 1270008)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dB
	bm = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if bm == 6 {
		goto az
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dH
	Fn1290(m, b+1936, b+528, b+512, b+496)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
aA:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dN
	goto t
au:
	if av == 0 {
		goto d
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dx
	E = b + 560
	L = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if L != 1 {
		goto aB
	}
	aH = *(*float64)(unsafe.Add(a, uint32(E)))
	aI = float64(0)
	o = base.F64_gt(aH, aI) | base.F64_lt(aH, aI)
k:
	if o == 0 {
		goto d
	}
	goto E
aB:
	T = *(*float64)(unsafe.Add(a, uint32(E)))
	if L&-129 == 67 {
		bi = 0
		bj = *(*int32)(unsafe.Add(a, _consts[0]))
		bk = *(*int32)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(T))))
		o = base.B2i32(bk != bi)
		goto k
	}
	if L == 4 {
		o = base.F64_ne(T, float64(0))
		goto k
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(T) != 0)
	goto k
az:
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	gM = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	ac = base.I32_trunc_sat_f64_u(gM)
	ad = *(*int32)(unsafe.Add(a, uint32(bo+ac)))
	if 1422 <= uint32(ad) {
		goto ah
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	bp = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[66])))
	m.T0[bp].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1936, base.I64_extend_i32_u(ac)|4294967296, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto aA
D:
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dV
	Fn2092(m, b+1968, b+752, 2424, 1271736)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if bw == 6 {
		goto aC
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d1
	Fn1290(m, b+1936, b+736, b+720, b+704)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
aD:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d7
	goto u
at:
	if aw == 0 {
		goto e
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dT
	F = b + 768
	N = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if N != 1 {
		goto aE
	}
	aL = *(*float64)(unsafe.Add(a, uint32(F)))
	aM = float64(0)
	p = base.F64_gt(aL, aM) | base.F64_lt(aL, aM)
l:
	if p == 0 {
		goto e
	}
	goto D
aE:
	U = *(*float64)(unsafe.Add(a, uint32(F)))
	if N&-129 == 67 {
		bs = 0
		bt = *(*int32)(unsafe.Add(a, _consts[0]))
		bu = *(*int32)(unsafe.Add(a, uint32(bt+base.I32_trunc_sat_f64_u(U))))
		p = base.B2i32(bu != bs)
		goto l
	}
	if N == 4 {
		p = base.F64_ne(U, float64(0))
		goto l
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(U) != 0)
	goto l
aC:
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ae = base.I32_trunc_sat_f64_u(gN)
	af = *(*int32)(unsafe.Add(a, uint32(by+ae)))
	if 1422 <= uint32(af) {
		goto ag
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = f
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	bz = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[66])))
	m.T0[bz].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1936, base.I64_extend_i32_u(ae)|4294967296, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto aD
C:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ed
	Fn2092(m, b+2016, b+944, 2424, 1270080)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ef
	bF = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if bF == 6 {
		goto aF
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = el
	Fn1290(m, b+1936, b+928, b+912, b+896)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
aG:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = er
	goto v
as:
	if ax == 0 {
		goto f
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eb
	G = b + 960
	O = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if O != 1 {
		goto aH
	}
	aP = *(*float64)(unsafe.Add(a, uint32(G)))
	aQ = float64(0)
	q = base.F64_gt(aP, aQ) | base.F64_lt(aP, aQ)
m:
	if q == 0 {
		goto f
	}
	goto C
aH:
	V = *(*float64)(unsafe.Add(a, uint32(G)))
	if O&-129 == 67 {
		bB = 0
		bC = *(*int32)(unsafe.Add(a, _consts[0]))
		bD = *(*int32)(unsafe.Add(a, uint32(bC+base.I32_trunc_sat_f64_u(V))))
		q = base.B2i32(bD != bB)
		goto m
	}
	if O == 4 {
		q = base.F64_ne(V, float64(0))
		goto m
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(V) != 0)
	goto m
aF:
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	gO = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	ag = base.I32_trunc_sat_f64_u(gO)
	ah = *(*int32)(unsafe.Add(a, uint32(bH+ag)))
	if 1422 <= uint32(ah) {
		goto af
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = g
	em = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	bI = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[66])))
	m.T0[bI].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1936, base.I64_extend_i32_u(ag)|4294967296, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto aG
B:
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eD
	Fn2092(m, b+2016, b+1184, 2424, 1270152)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eF
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if bQ == 6 {
		goto aI
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eL
	Fn1290(m, b+1936, b+1168, b+1152, b+1136)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
aJ:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eR
	goto w
ar:
	if ay == 0 {
		goto g
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eB
	H = b + 1200
	P = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if P != 1 {
		goto aK
	}
	aT = *(*float64)(unsafe.Add(a, uint32(H)))
	aU = float64(0)
	r = base.F64_gt(aT, aU) | base.F64_lt(aT, aU)
n:
	if r == 0 {
		goto g
	}
	goto B
aK:
	W = *(*float64)(unsafe.Add(a, uint32(H)))
	if P&-129 == 67 {
		bM = 0
		bN = *(*int32)(unsafe.Add(a, _consts[0]))
		bO = *(*int32)(unsafe.Add(a, uint32(bN+base.I32_trunc_sat_f64_u(W))))
		r = base.B2i32(bO != bM)
		goto n
	}
	if P == 4 {
		r = base.F64_ne(W, float64(0))
		goto n
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(W) != 0)
	goto n
aI:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	gP = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	ai = base.I32_trunc_sat_f64_u(gP)
	aj = *(*int32)(unsafe.Add(a, uint32(bS+ai)))
	if 1422 <= uint32(aj) {
		goto ae
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = h
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	bT = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[66])))
	m.T0[bT].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1936, base.I64_extend_i32_u(ai)|4294967296, b+1120, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto aJ
A:
	eW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eX
	Fn2092(m, b+2016, b+1392, 2424, 1270224)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eZ
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if bZ == 6 {
		goto aL
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e5
	Fn1290(m, b+1936, b+1376, b+1360, b+1344)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
aM:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fb
	goto x
aq:
	if az == 0 {
		goto h
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eV
	I = b + 1408
	Q = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if Q != 1 {
		goto aN
	}
	aX = *(*float64)(unsafe.Add(a, uint32(I)))
	aY = float64(0)
	s = base.F64_gt(aX, aY) | base.F64_lt(aX, aY)
o:
	if s == 0 {
		goto h
	}
	goto A
aN:
	X = *(*float64)(unsafe.Add(a, uint32(I)))
	if Q&-129 == 67 {
		bV = 0
		bW = *(*int32)(unsafe.Add(a, _consts[0]))
		bX = *(*int32)(unsafe.Add(a, uint32(bW+base.I32_trunc_sat_f64_u(X))))
		s = base.B2i32(bX != bV)
		goto o
	}
	if Q == 4 {
		s = base.F64_ne(X, float64(0))
		goto o
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(X) != 0)
	goto o
aL:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	ak = base.I32_trunc_sat_f64_u(gQ)
	al = *(*int32)(unsafe.Add(a, uint32(b1+ak)))
	if 1422 <= uint32(al) {
		goto ad
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = i
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i
	b2 = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[66])))
	m.T0[b2].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1936, base.I64_extend_i32_u(ak)|4294967296, b+1328, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto aM
ao:
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ff
	Fn1047(m, b+4128, b+1456)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ap
ak:
	fy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fz
	Fn582(m, b+2032, b+1472)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto an
al:
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	an = base.I32_trunc_sat_f64_u(gT)
	ao = *(*int32)(unsafe.Add(a, uint32(am+an)))
	if 1422 <= uint32(ao) {
		goto ac
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = j
	fs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = j
	cc = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[66])))
	m.T0[cc].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1936, base.I64_extend_i32_u(an)|4294967296, b+1552, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto am
z:
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fH
	Fn2092(m, b+1968, b+1792, 2424, 1271808)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cj == 6 {
		goto aO
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fN
	Fn1290(m, b+1936, b+1776, b+1760, b+1744)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
aP:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fT
	goto y
aj:
	if aA == 0 {
		goto i
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fF
	J = b + 1808
	R = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if R != 1 {
		goto aQ
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(J)))
	a2 = float64(0)
	t = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
p:
	if t == 0 {
		goto i
	}
	goto z
aQ:
	Y = *(*float64)(unsafe.Add(a, uint32(J)))
	if R&-129 == 67 {
		cf = 0
		cg = *(*int32)(unsafe.Add(a, _consts[0]))
		ch = *(*int32)(unsafe.Add(a, uint32(cg+base.I32_trunc_sat_f64_u(Y))))
		t = base.B2i32(ch != cf)
		goto p
	}
	if R == 4 {
		t = base.F64_ne(Y, float64(0))
		goto p
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0)
	goto p
aO:
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	gU = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ap = base.I32_trunc_sat_f64_u(gU)
	aq = *(*int32)(unsafe.Add(a, uint32(cl+ap)))
	if 1422 <= uint32(aq) {
		goto ab
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	fO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	cm = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[66])))
	m.T0[cm].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1936, base.I64_extend_i32_u(ap)|4294967296, b+1728, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto aP
Z:
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	ar = base.I32_trunc_sat_f64_u(gV)
	as = *(*int32)(unsafe.Add(a, uint32(cr+ar)))
	if 1422 <= uint32(as) {
		goto aa
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = l
	f6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	cs = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[66])))
	m.T0[cs].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1936, base.I64_extend_i32_u(ar)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var do, c, dp, bZ, b0, aD, dq, aE, dr, ds, aF, aG, t, dt, du, dv int32
	var aH, dw, aI, b1, aJ, b2, aK, b3, i, dx, J, b4, dy, aL, aM, u int32
	var dz, dA, dB, aN, dC, b5, b6, b7, b8, j, b9, dD, K, ca, dE, aO int32
	var aP, v, dF, dG, dH, aQ, dI, cb, L, N, dJ, dK, h, b, dL, O int32
	var dM, dN, cc, dO, dP, dQ, aR, dR, dS, dT, aS, dU, dV, cd, dW, dX int32
	var dY, dZ, ce, d0, d1, aT, d2, d3, d4, d5, d6, cf, k, cg, d7, d8 int32
	var P, ch, d, ci, d9, Q, R, cj, aU, aV, ck, cl, aW, cm, cn, aX int32
	var co, aY, aZ, S, ea, eb, cp, cq, cr, cs, ct, cu, cv, T, cw, ec int32
	var a0, cx, cy, ed, cz, ee, a1, w, ef, cA, cB, cC, cD, cE, cF, cG int32
	var U, eg, V, eh, ei, ej, l, ek, W, cH, el, a2, a3, x, em, en int32
	var eo, a4, ep, e, a5, cI, eq, X, cJ, a6, er, cK, es, a7, cL, a8 int32
	var et, cM, eu, cN, cO, ev, ew, ex, cP, a9, ey, ba, ez, eA, bb, bc int32
	var y, eB, eC, eD, bd, eE, eF, be, bf, cQ, cR, bg, eG, bh, eH, eI int32
	var bi, bj, z, eJ, eK, eL, bk, bl, eM, bm, eN, eO, bn, bo, A, eP int32
	var eQ, eR, bp, eS, Y, eT, eU, eV, eW, bq, br, f, g, cS, Z, eX int32
	var bs, eY, bt, eZ, bu, cT, e0, e1, aa, cU, e2, e3, e4, e5, e6, bv int32
	var e7, e8, e9, bw, fa, fb, cV, fc, fd, fe, ff, fg, n, fh, fi, fj int32
	var bx, fk, fl, fm, by, fn, fo, cW, fp, fq, fr, fs, ft, ab, cX, fu int32
	var fv, fw, fx, fy, bz, fz, fA, fB, bA, fC, fD, cY, fE, fF, fG, fH int32
	var fI, o, fJ, fK, fL, bB, fM, fN, fO, bC, fP, fQ, cZ, fR, fS, fT int32
	var fU, fV, ac, fW, fX, fY, c0, ad, fZ, bD, f0, bE, f1, bF, c1, f2 int32
	var B, f3, ae, c2, f4, bG, bH, C, f5, f6, f7, bI, f8, D, f9, af int32
	var c3, ga, bJ, bK, E, gb, gc, gd, bL, ge, gf, gg, bM, gh, ag, c4 int32
	var gi, bN, bO, F, gj, gk, gl, bP, gm, c5, ah, gn, ai, gp, gq, gr int32
	var c6, c7, bQ, gs, bR, gt, gu, bS, bT, G, gv, gw, gx, bU, gy, gz int32
	var c8, c9, gA, bV, gB, aj, gC, gD, gE, gF, da, db, gG, bW, gH, ak int32
	var gI, gJ int32
	var al, gK, am, gL, an, gM, dc, gN, ao, gO, gP, gQ, ap, gR, aq, gS float64
	var ar, gT, gU, p, gV, gW, q, gX, as, gY, at, gZ float64
	var g0, au, g1, dd, g2, g3, av, g4, de, H, g5, df, I, g6, dg, g7 int64
	var aw, g8, dh, g9, ax, ha, di, hb, ay, hc, dj, hd, az, he, dk, r int64
	var hf, bX, s, hg, bY, hh, aA, hi, dl, hj, aB, hk, dm, hl, aC, hm int64
	var dn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ds, dy, dE, ec, el, eA, eI, eO, eV, fY, f4, ga, ge, gi, gu
	do = m.G0
	c = do - 16
	m.G0 = c
	switch l1 + -5 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	case 4:
		goto V
	case 6, 7:
		goto W
	case 10:
		goto X
	case 23:
		goto Y
	case 24:
		goto Z
	case 25, 26:
		goto aa
	case 27:
		goto ab
	case 32:
		goto ac
	case 33, 34:
		goto ad
	case 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45:
		goto ae
	case 53:
		goto af
	case 67:
		goto ag
	case 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto ah
	}
a:
	m.G0 = c + 16
	return
w:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	da = gF + l0
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if db == gE {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(da)+8))
	bW = db - gG + -4
	if bW < 1 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, _consts[25]))
	ak = gH + int32(uint32(bW)>>5)&67108832
	hl = *(*int64)(unsafe.Add(a, uint32(ak)))
	aC = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bW)>>4))) % 64)
	if hl&aC == 0 {
		goto a
	}
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[57]))
	if gJ == gI {
		goto ai
	}
	hm = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if hm&aC == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
ai:
	dn = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if dn&aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = dn | aC
	goto a
X:
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = gz + l0
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if c9 == gy {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	bV = c9 - gA + -4
	if 1 <= bV {
		goto aj
	}
ak:
	goto a
V:
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[0]))
	gg = *(*int32)(unsafe.Add(a, uint32(gf+l0)))
	as = base.F64_convert_i32_u(gg)
	bM = 195
	gh = *(*int32)(unsafe.Add(a, _consts[67]))
	if gh != 0 {
		goto al
	}
	Fn1998(m, as, bM)
	a = m.M
x:
	gm = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(c5+l0)+12))
	if ah == gm {
		c6 = c5
		goto am
	}
	if 1 <= ah {
		goto an
	}
ao:
	gr = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = gr
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+l0)+16))
	if c7 == 0 {
		goto a
	}
	at = base.F64_convert_i32_s(c7)
	bQ = 72
	gs = *(*int32)(unsafe.Add(a, _consts[67]))
	if gs != 0 {
		goto ap
	}
	Fn1998(m, at, bQ)
	a = m.M
y:
	goto a
ae:
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int64)(unsafe.Add(a, uint32(f8+l0)))
	if 18444492273895866367 < uint64(s) {
		goto aq
	}
	bY = 1
	q = base.F64_reinterpret_i64(s)
z:
	D = base.I32_wrap_i64(bY)
	f9 = *(*int32)(unsafe.Add(a, _consts[67]))
	if f9 != 0 {
		goto ar
	}
	Fn1998(m, q, D)
	a = m.M
A:
	goto a
S:
	f2 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int64)(unsafe.Add(a, uint32(f2+l0)))
	if 18444492273895866367 < uint64(r) {
		goto as
	}
	bX = 1
	p = base.F64_reinterpret_i64(r)
B:
	B = base.I32_wrap_i64(bX)
	f3 = *(*int32)(unsafe.Add(a, _consts[67]))
	if f3 != 0 {
		goto at
	}
	Fn1998(m, p, B)
	a = m.M
C:
	goto a
Z:
	Fn2032(m, l0)
	a = m.M
	goto a
Y:
	fY = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[73]))
	ad = *(*int32)(unsafe.Add(a, _consts[74]))
	fZ = *(*int32)(unsafe.Add(a, _consts[75]))
	if ad != fZ {
		bF = ad
		c1 = c0
		goto au
	}
	if ad != 0 {
		goto av
	}
	bD = 64
aw:
	*(*int32)(unsafe.Add(a, _consts[75])) = bD
	f0 = 0
	bE = Fn461(m, c0, bD<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[73])) = bE
	if bE == f0 {
		goto w
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[74]))
	bF = f1
	c1 = bE
au:
	*(*int32)(unsafe.Add(a, _consts[74])) = bF + 1
	*(*int32)(unsafe.Add(a, uint32(c1+bF<<2))) = l0
	goto a
aa:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = eW + l0
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	f = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	cS = *(*int32)(unsafe.Add(a, _consts[76]))
	Z = *(*int32)(unsafe.Add(a, _consts[77]))
	eX = *(*int32)(unsafe.Add(a, _consts[78]))
	if Z != eX {
		bu = Z
		cT = cS
		goto ax
	}
	if Z != 0 {
		goto ay
	}
	bs = 64
az:
	*(*int32)(unsafe.Add(a, _consts[78])) = bs
	eY = 0
	bt = Fn461(m, cS, bs<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[76])) = bt
	if bt == eY {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[77]))
	bu = eZ
	cT = bt
ax:
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(cT+bu<<2))) = l0
	if g == e0 {
		goto b
	}
	if g < 1 {
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = e1 + int32(uint32(g)>>5)&67108832
	g9 = *(*int64)(unsafe.Add(a, uint32(aa)))
	cU = int32(uint32(g) >> 4)
	ax = int64(1) << (uint(base.I64_extend_i32_u(cU)) % 64)
	if g9&ax == 0 {
		goto j
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[57]))
	if e3 == e2 {
		goto aA
	}
	ha = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if ha&ax == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
aA:
	di = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if di&ax != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = di | ax
j:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e5 == e4 {
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[79]))
	bv = int32(uint32(g) >> 13)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+bv))))
	switch e7 + -1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
d:
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(fg+g)+4))
	if n == g+16 {
		goto b
	}
	if n < 1 {
		goto b
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[24]))
	if fi == fh {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, _consts[79]))
	bx = int32(uint32(n) >> 13)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj+bx))))
	switch fk + -1 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
b:
	if f == 0 {
		goto c
	}
	if f < 1 {
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, _consts[25]))
	ab = ft + int32(uint32(f)>>5)&67108832
	hb = *(*int64)(unsafe.Add(a, uint32(ab)))
	cX = int32(uint32(f) >> 4)
	ay = int64(1) << (uint(base.I64_extend_i32_u(cX)) % 64)
	if hb&ay == 0 {
		goto k
	}
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[57]))
	if fv == fu {
		goto aF
	}
	hc = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if hc&ay == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
aF:
	dj = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if dj&ay != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = dj | ay
k:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[24]))
	if fx == fw {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, _consts[79]))
	bz = int32(uint32(f) >> 13)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy+bz))))
	switch fz + -1 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
e:
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(fI+f)+4))
	if o == f+16 {
		goto c
	}
	if o < 1 {
		goto c
	}
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, _consts[24]))
	if fK == fJ {
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, _consts[79]))
	bB = int32(uint32(o) >> 13)
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+bB))))
	switch fM + -1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
c:
	if br < 1 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, _consts[25]))
	ac = fV + int32(uint32(br)>>5)&67108832
	hd = *(*int64)(unsafe.Add(a, uint32(ac)))
	az = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(br)>>4))) % 64)
	if hd&az == 0 {
		goto a
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[57]))
	if fX == fW {
		goto aK
	}
	he = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if he&az == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
aK:
	dk = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if dk&az != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = dk | az
	goto a
W:
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[0]))
	be = eF + l0
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(be)))
	if cR == eE {
		goto l
	}
	aq = base.F64_convert_i32_s(cR)
	bg = 72
	eG = *(*int32)(unsafe.Add(a, _consts[67]))
	if eG != 0 {
		goto aL
	}
	Fn1998(m, aq, bg)
	a = m.M
l:
	if cQ == 0 {
		goto m
	}
	ar = base.F64_convert_i32_s(cQ)
	bl = 72
	eM = *(*int32)(unsafe.Add(a, _consts[67]))
	if eM != 0 {
		goto aM
	}
	Fn1998(m, ar, bl)
	a = m.M
m:
	if bf < 1 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, _consts[25]))
	Y = eS + int32(uint32(bf)>>5)&67108832
	g7 = *(*int64)(unsafe.Add(a, uint32(Y)))
	aw = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bf)>>4))) % 64)
	if g7&aw == 0 {
		goto a
	}
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[57]))
	if eU == eT {
		goto aN
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if g8&aw == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
aN:
	dh = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if dh&aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dh | aw
	goto a
T:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = *(*int32)(unsafe.Add(a, uint32(ex+l0)+4))
	if cP == ew {
		goto a
	}
	ap = base.F64_convert_i32_s(cP)
	a9 = 37
	ey = *(*int32)(unsafe.Add(a, _consts[67]))
	if ey != 0 {
		goto aO
	}
	Fn1998(m, ap, a9)
	a = m.M
D:
	goto a
ad:
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn2101(m, ev+l0)
	a = m.M
	goto a
ab:
	ep = m.G0
	e = ep - 16
	m.G0 = e
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int64)(unsafe.Add(a, uint32(a5+l0)))
	if uint64(H) < 18444492273895866368 {
		X = a5
		goto E
	}
	if H&4398046511104 == 0 {
		goto aP
	}
	Fn1964(m, e, H)
	a = m.M
	g5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	df = g5
aQ:
	cI = base.I32_wrap_i64(df)
	if uint32(cI) < 3 {
		X = a5
		goto E
	}
	gP = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn1995(m, gP, cI)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	X = eq
E:
	cJ = *(*int32)(unsafe.Add(a, uint32(X+l0)+8))
	if cJ == 0 {
		a7 = X
		goto aR
	}
	a6 = cJ
aS:
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*int32)(unsafe.Add(a, uint32(er+a6)+24))
	Fn2024(m, a6)
	a = m.M
	if cK != 0 {
		a6 = cK
		goto aS
	}
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = es
aR:
	cL = *(*int32)(unsafe.Add(a, uint32(a7+l0)+16))
	if cL == 0 {
		cN = a7
		goto aT
	}
	a8 = cL
aU:
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*int32)(unsafe.Add(a, uint32(et+a8)+24))
	Fn2024(m, a8)
	a = m.M
	if cM != 0 {
		a8 = cM
		goto aU
	}
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	cN = eu
aT:
	I = *(*int64)(unsafe.Add(a, uint32(cN+l0)+24))
	if uint64(I) < 18444492273895866368 {
		goto F
	}
	if I&4398046511104 == 0 {
		goto aV
	}
	Fn1964(m, e, I)
	a = m.M
	g6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dg = g6
aW:
	cO = base.I32_wrap_i64(dg)
	if uint32(cO) < 3 {
		goto F
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn1995(m, gQ, cO)
	a = m.M
F:
	m.G0 = e + 16
	goto a
af:
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = cE + l0
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	U = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if U < 1 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, _consts[25]))
	V = eg + int32(uint32(U)>>5)&67108832
	g3 = *(*int64)(unsafe.Add(a, uint32(V)))
	av = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(U)>>4))) % 64)
	if g3&av == 0 {
		goto g
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[57]))
	if ei == eh {
		goto aX
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if g4&av == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
aX:
	de = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if de&av != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = de | av
g:
	if cG == 0 {
		goto a
	}
	ao = base.F64_convert_i32_u(cG)
	ej = *(*int32)(unsafe.Add(a, uint32(cE+U)+8))
	if ej != 0 {
		goto aY
	}
	l = 195
aZ:
	ek = *(*int32)(unsafe.Add(a, _consts[67]))
	if ek != 0 {
		goto a0
	}
	Fn1998(m, ao, l)
	a = m.M
G:
	goto a
ag:
	Fn2022(m, l0)
	a = m.M
	goto a
U:
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = b7 + l0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+5)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if b9 != 0 {
		goto a1
	}
	if j == 0 {
		cb = b7
		goto a2
	}
a1:
	an = base.F64_convert_i32_s(b9)
	dD = *(*int32)(unsafe.Add(a, _consts[67]))
	if dD != 0 {
		goto a3
	}
	Fn1998(m, an, j)
	a = m.M
H:
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = dI
a2:
	L = cb + l0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if N == 0 {
		goto a4
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	h = dJ
a5:
	b = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b == 0 {
		d = h
		goto h
	}
	if b == l0+16 {
		d = h
		goto h
	}
	if 1 <= b {
		goto a6
	}
a7:
	if N != 0 {
		goto a8
	}
	cc = 249
a9:
	if b < 1 {
		goto f
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[24]))
	if dP == dO {
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[79]))
	aR = int32(uint32(b) >> 13)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aR))))
	switch dR + -1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
f:
	if b < 1 {
		d = h
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[25]))
	ce = int32(uint32(b) >> 5)
	g2 = *(*int64)(unsafe.Add(a, uint32(dZ+ce&67108608+ce&224)))
	if int64(uint64(g2)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		d = h
		goto h
	}
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[79]))
	aT = int32(uint32(b) >> 13)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1+aT))))
	switch d2 + -1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
		cf = d0
	}
be:
	k = cf
bf:
	if N == 0 {
		goto bg
	}
	if 71 < uint32(k) {
		goto bh
	}
	if uint32(k) < 8 {
		goto bi
	}
	cg = int32(uint32(k+-8) >> 3)
bj:
	P = cg
I:
	if uint32(h) < uint32(P) {
		goto bk
	}
	ch = P
bl:
	d = ch
h:
	if N == 0 {
		goto bm
	}
	ci = 0
	if uint32(d) <= uint32(ci) {
		goto bn
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[24]))
	Q = ci
bo:
	R = Q & 7
	cj = Q & -8
	aU = cj + 8
	if uint32(d) < uint32(aU) {
		goto bp
	}
	aV = aU
bq:
	ck = aV - cj
	if uint32(ck) <= uint32(R) {
		goto br
	}
	cl = 3
	aW = int32(uint32(Q)>>(uint(cl)%32)) * 72
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = R << (uint(cl) % 32)
	aX = cm + b + R
	co = R
	aY = cm + (b + 8) + cn
	aZ = b + cn
bs:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aX+aW))))
	if uint32(S) < 3 {
		goto i
	}
	if S != 255 {
		goto bt
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = eb + aW + aZ
	cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	cr = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if cr == ea {
		goto bu
	}
	Fn1995(m, base.F64_convert_i32_u(cr), 6)
	a = m.M
bu:
	if cq == 0 {
		goto i
	}
	Fn1995(m, base.F64_convert_i32_u(cq), 6)
	a = m.M
i:
	cs = 1
	ct = 8
	cu = co + cs
	if uint32(cu) < uint32(ck) {
		aX = aX + cs
		co = cu
		aY = aY + ct
		aZ = aZ + ct
		goto bs
	}
br:
	if uint32(aU) < uint32(d) {
		Q = aV
		goto bo
	}
bn:
	goto a
ac:
	dp = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+l0)))
	if b0 == dp {
		aI = bZ
		goto bv
	}
	al = base.F64_convert_i32_u(b0)
	aD = 37
	dq = *(*int32)(unsafe.Add(a, _consts[67]))
	if dq != 0 {
		goto bw
	}
	Fn1998(m, al, aD)
	a = m.M
J:
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = dw
bv:
	b1 = *(*int32)(unsafe.Add(a, uint32(aI+l0)+4))
	if b1 == 0 {
		goto a
	}
	aJ = l0 + 16
	b2 = b1
	aK = aI
bx:
	b3 = aK + aJ
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32(i) < 3 {
		b5 = aK
		goto by
	}
	am = *(*float64)(unsafe.Add(a, uint32(b3+-8)))
	dx = *(*int32)(unsafe.Add(a, _consts[67]))
	if dx != 0 {
		goto bz
	}
	Fn1998(m, am, i)
	a = m.M
K:
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = dC
by:
	b6 = b2 + -1
	if b6 != 0 {
		aJ = aJ + 16
		b2 = b6
		aK = b5
		goto bx
	}
	goto a
bw:
	aE = base.I32_trunc_sat_f64_s(al)
	if aE != 0 {
		goto bA
	}
bB:
	goto J
bA:
	dr = *(*int32)(unsafe.Add(a, _consts[24]))
	if aE < 1 {
		goto bC
	}
	if !(uint32(aE) < uint32(dr)) {
	}
bC:
	ds = 0
	aF = *(*int32)(unsafe.Add(a, _consts[68]))
	aG = *(*int32)(unsafe.Add(a, _consts[69]))
	if aG == 16 {
		t = aF << 4
		dt = 0
		*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70]))) = dt
		du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
		*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71]))) = aD
		gK = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
		*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[72]))) = al
		*(*int32)(unsafe.Add(a, _consts[68])) = (aF + 1) & 15
		Fn1998(m, gK, du)
		a = m.M
		goto J
	}
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = aG + 1
	aH = (aF + aG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[70]))) = dv
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[71]))) = aD
	*(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[72]))) = al
	goto bB
bz:
	J = base.I32_trunc_sat_f64_s(am)
	if J != 0 {
		goto bD
	}
	if i != 4 {
		goto n
	}
bD:
	b4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if i&-129 != 67 {
		goto bE
	}
	if uint32(J) < uint32(b4) {
		goto n
	}
bE:
	if J < 1 {
		goto bF
	}
	if !(uint32(J) < uint32(b4)) {
	}
bF:
	dy = 0
	aL = *(*int32)(unsafe.Add(a, _consts[68]))
	aM = *(*int32)(unsafe.Add(a, _consts[69]))
	if aM != 16 {
		goto bG
	}
	u = aL << 4
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70]))) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71]))) = i
	gL = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[72]))) = am
	*(*int32)(unsafe.Add(a, _consts[68])) = (aL + 1) & 15
	Fn1998(m, gL, dA)
	a = m.M
	goto K
n:
	goto K
bG:
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = aM + 1
	aN = (aL + aM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[70]))) = dB
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[71]))) = i
	*(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[72]))) = am
	goto n
a3:
	K = base.I32_trunc_sat_f64_s(an)
	if K != 0 {
		goto bH
	}
	if j != 4 {
		goto o
	}
bH:
	ca = *(*int32)(unsafe.Add(a, _consts[24]))
	if j&-129 != 67 {
		goto bI
	}
	if uint32(K) < uint32(ca) {
		goto o
	}
bI:
	if K < 1 {
		goto bJ
	}
	if !(uint32(K) < uint32(ca)) {
	}
bJ:
	dE = 0
	aO = *(*int32)(unsafe.Add(a, _consts[68]))
	aP = *(*int32)(unsafe.Add(a, _consts[69]))
	if aP != 16 {
		goto bK
	}
	v = aO << 4
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70]))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71]))) = j
	gM = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[72]))) = an
	*(*int32)(unsafe.Add(a, _consts[68])) = (aO + 1) & 15
	Fn1998(m, gM, dG)
	a = m.M
	goto H
o:
	goto H
bK:
	dH = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = aP + 1
	aQ = (aO + aP) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[70]))) = dH
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[71]))) = j
	*(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[72]))) = an
	goto o
a4:
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	h = dK
	goto a5
a6:
	dL = *(*int32)(unsafe.Add(a, _consts[25]))
	O = dL + int32(uint32(b)>>5)&67108832
	g0 = *(*int64)(unsafe.Add(a, uint32(O)))
	au = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if g0&au == 0 {
		goto p
	}
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[57]))
	if dN == dM {
		goto bL
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if g1&au == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
bL:
	dd = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if dd&au != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = dd | au
p:
	goto a7
a8:
	cc = 245
	goto a9
L:
	dY = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*uint8)(unsafe.Add(a, uint32(dY+int32(uint32(b)>>4)))) = uint8(cc)
	goto f
bb:
	if b&8191 != 0 {
		goto f
	}
	goto L
ba:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[80]))
	aS = dT + aR*12
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+2)))
	if dU&8 == dS {
		cd = aR
		goto bM
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	cd = dV
bM:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	dX = base.I32_rem_u_s(b-cd<<13, dW)
	if dX == 0 {
		goto L
	}
	goto f
bd:
	d5 = *(*int32)(unsafe.Add(a, _consts[80]))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+aT*12)+8))
	cf = d6 << 13
	goto be
bc:
	d3 = *(*int32)(unsafe.Add(a, _consts[80]))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d3+aT*12))))
	k = d4
	goto bf
bg:
	d8 = base.I32_div_u_s(k, int32(20))
	P = d8
	goto I
bh:
	d7 = base.I32_div_u_s(k, int32(72))
	P = d7 << 3
	goto I
bi:
	cg = 0
	goto bj
bk:
	ch = h
	goto bl
bm:
	cv = 0
	if uint32(d) <= uint32(cv) {
		goto bN
	}
	T = b + 0
	cw = d - cv
bO:
	ec = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = a0 + T
	cy = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	ed = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(cy) < uint32(ed) {
		a1 = a0
		goto M
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cx+18))))
	if uint32(cz) < 3 {
		a1 = a0
		goto M
	}
	Fn1995(m, base.F64_convert_i32_u(cy), cz)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = ee
M:
	w = a1 + T
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if ef&1 == 0 {
		goto bP
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w+12)))
	cB = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cB == 0 {
		goto bQ
	}
	Fn1995(m, base.F64_convert_i32_u(cB), 6)
	a = m.M
bQ:
	if cA == 0 {
		goto q
	}
	Fn1995(m, base.F64_convert_i32_u(cA), 6)
	a = m.M
q:
	cD = cw + -1
	if cD != 0 {
		T = T + 20
		cw = cD
		goto bO
	}
bN:
	goto a
bp:
	aV = d
	goto bq
bt:
	dc = *(*float64)(unsafe.Add(a, uint32(aY+aW)))
	if S&127 != 67 {
		goto bR
	}
	if uint32(base.I32_trunc_sat_f64_u(dc)) < uint32(d9) {
		goto i
	}
bR:
	Fn1995(m, dc, S)
	a = m.M
	goto i
bP:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(w+17))))
	if uint32(cC) < 3 {
		goto q
	}
	gN = *(*float64)(unsafe.Add(a, uint32(w+8)))
	Fn1995(m, gN, cC)
	a = m.M
	goto q
aY:
	l = 67
	goto aZ
a0:
	W = base.I32_trunc_sat_f64_s(ao)
	if W != 0 {
		goto bS
	}
	if l != 4 {
		goto r
	}
bS:
	cH = *(*int32)(unsafe.Add(a, _consts[24]))
	if l&-129 != 67 {
		goto bT
	}
	if uint32(W) < uint32(cH) {
		goto r
	}
bT:
	if W < 1 {
		goto bU
	}
	if !(uint32(W) < uint32(cH)) {
	}
bU:
	el = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	a3 = *(*int32)(unsafe.Add(a, _consts[69]))
	if a3 != 16 {
		goto bV
	}
	x = a2 << 4
	em = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70]))) = em
	en = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71]))) = l
	gO = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[72]))) = ao
	*(*int32)(unsafe.Add(a, _consts[68])) = (a2 + 1) & 15
	Fn1998(m, gO, en)
	a = m.M
	goto G
r:
	goto G
bV:
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = a3 + 1
	a4 = (a2 + a3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[70]))) = eo
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[71]))) = l
	*(*float64)(unsafe.Add(a, uint32(a4)+uint32(_consts[72]))) = ao
	goto r
aP:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	df = int64(uint64(H)>>43) & 255
	goto aQ
aV:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	dg = int64(uint64(I)>>43) & 255
	goto aW
aO:
	ba = base.I32_trunc_sat_f64_s(ap)
	if ba != 0 {
		goto bW
	}
bX:
	goto D
bW:
	ez = *(*int32)(unsafe.Add(a, _consts[24]))
	if ba < 1 {
		goto bY
	}
	if !(uint32(ba) < uint32(ez)) {
	}
bY:
	eA = 0
	bb = *(*int32)(unsafe.Add(a, _consts[68]))
	bc = *(*int32)(unsafe.Add(a, _consts[69]))
	if bc == 16 {
		y = bb << 4
		eB = 0
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70]))) = eB
		eC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71]))) = a9
		gR = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
		*(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[72]))) = ap
		*(*int32)(unsafe.Add(a, _consts[68])) = (bb + 1) & 15
		Fn1998(m, gR, eC)
		a = m.M
		goto D
	}
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bc + 1
	bd = (bb + bc) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[70]))) = eD
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[71]))) = a9
	*(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[72]))) = ap
	goto bX
aL:
	bh = base.I32_trunc_sat_f64_s(aq)
	if bh != 0 {
		goto bZ
	}
b0:
	goto l
bZ:
	eH = *(*int32)(unsafe.Add(a, _consts[24]))
	if bh < 1 {
		goto b1
	}
	if !(uint32(bh) < uint32(eH)) {
	}
b1:
	eI = 0
	bi = *(*int32)(unsafe.Add(a, _consts[68]))
	bj = *(*int32)(unsafe.Add(a, _consts[69]))
	if bj == 16 {
		z = bi << 4
		eJ = 0
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70]))) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71])))
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71]))) = bg
		gS = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
		*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[72]))) = aq
		*(*int32)(unsafe.Add(a, _consts[68])) = (bi + 1) & 15
		Fn1998(m, gS, eK)
		a = m.M
		goto l
	}
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bj + 1
	bk = (bi + bj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[70]))) = eL
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[71]))) = bg
	*(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[72]))) = aq
	goto b0
aM:
	bm = base.I32_trunc_sat_f64_s(ar)
	if bm != 0 {
		goto b2
	}
b3:
	goto m
b2:
	eN = *(*int32)(unsafe.Add(a, _consts[24]))
	if bm < 1 {
		goto b4
	}
	if !(uint32(bm) < uint32(eN)) {
	}
b4:
	eO = 0
	bn = *(*int32)(unsafe.Add(a, _consts[68]))
	bo = *(*int32)(unsafe.Add(a, _consts[69]))
	if bo == 16 {
		A = bn << 4
		eP = 0
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70]))) = eP
		eQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71]))) = bl
		gT = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
		*(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[72]))) = ar
		*(*int32)(unsafe.Add(a, _consts[68])) = (bn + 1) & 15
		Fn1998(m, gT, eQ)
		a = m.M
		goto m
	}
	eR = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bo + 1
	bp = (bn + bo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[70]))) = eR
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[71]))) = bl
	*(*float64)(unsafe.Add(a, uint32(bp)+uint32(_consts[72]))) = ar
	goto b3
ay:
	bs = Z << 1
	goto az
N:
	fe = *(*int32)(unsafe.Add(a, _consts[31]))
	ff = 246
	*(*uint8)(unsafe.Add(a, uint32(fe+cU))) = uint8(ff)
	goto d
aC:
	if g&8191 != 0 {
		goto d
	}
	goto N
aB:
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[80]))
	bw = e9 + bv*12
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+2)))
	if fa&8 == e8 {
		cV = bv
		goto b5
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	cV = fb
b5:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	fd = base.I32_rem_u_s(g-cV<<13, fc)
	if fd == 0 {
		goto N
	}
	goto d
O:
	fr = *(*int32)(unsafe.Add(a, _consts[31]))
	fs = 246
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(n)>>4)))) = uint8(fs)
	goto b
aE:
	if n&8191 != 0 {
		goto b
	}
	goto O
aD:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[80]))
	by = fm + bx*12
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(by)+2)))
	if fn&8 == fl {
		cW = bx
		goto b6
	}
	fo = *(*int32)(unsafe.Add(a, uint32(by)+8))
	cW = fo
b6:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	fq = base.I32_rem_u_s(n-cW<<13, fp)
	if fq == 0 {
		goto O
	}
	goto b
P:
	fG = *(*int32)(unsafe.Add(a, _consts[31]))
	fH = 246
	*(*uint8)(unsafe.Add(a, uint32(fG+cX))) = uint8(fH)
	goto e
aH:
	if f&8191 != 0 {
		goto e
	}
	goto P
aG:
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[80]))
	bA = fB + bz*12
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+2)))
	if fC&8 == fA {
		cY = bz
		goto b7
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	cY = fD
b7:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	fF = base.I32_rem_u_s(f-cY<<13, fE)
	if fF == 0 {
		goto P
	}
	goto e
Q:
	fT = *(*int32)(unsafe.Add(a, _consts[31]))
	fU = 246
	*(*uint8)(unsafe.Add(a, uint32(fT+int32(uint32(o)>>4)))) = uint8(fU)
	goto c
aJ:
	if o&8191 != 0 {
		goto c
	}
	goto Q
aI:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[80]))
	bC = fO + bB*12
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+2)))
	if fP&8 == fN {
		cZ = bB
		goto b8
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	cZ = fQ
b8:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	fS = base.I32_rem_u_s(o-cZ<<13, fR)
	if fS == 0 {
		goto Q
	}
	goto c
av:
	bD = ad << 1
	goto aw
as:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		hf = *(*int64)(unsafe.Add(a, uint32(c)+8))
		gU = *(*float64)(unsafe.Add(a, uint32(c)))
		bX = hf
		p = gU
		goto B
	}
	bX = int64(uint64(r)>>43) & 255
	p = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto B
at:
	ae = base.I32_trunc_sat_f64_s(p)
	if ae != 0 {
		goto b9
	}
	if B != 4 {
		goto s
	}
b9:
	c2 = *(*int32)(unsafe.Add(a, _consts[24]))
	if B&-129 != 67 {
		goto ca
	}
	if uint32(ae) < uint32(c2) {
		goto s
	}
ca:
	if ae < 1 {
		goto cb
	}
	if !(uint32(ae) < uint32(c2)) {
	}
cb:
	f4 = 0
	bG = *(*int32)(unsafe.Add(a, _consts[68]))
	bH = *(*int32)(unsafe.Add(a, _consts[69]))
	if bH != 16 {
		goto cc
	}
	C = bG << 4
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70]))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71]))) = B
	gV = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[72]))) = p
	*(*int32)(unsafe.Add(a, _consts[68])) = (bG + 1) & 15
	Fn1998(m, gV, f6)
	a = m.M
	goto C
s:
	goto C
cc:
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bH + 1
	bI = (bG + bH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[70]))) = f7
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[71]))) = B
	*(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[72]))) = p
	goto s
aq:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		hg = *(*int64)(unsafe.Add(a, uint32(c)+8))
		gW = *(*float64)(unsafe.Add(a, uint32(c)))
		bY = hg
		q = gW
		goto z
	}
	bY = int64(uint64(s)>>43) & 255
	q = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto z
ar:
	af = base.I32_trunc_sat_f64_s(q)
	if af != 0 {
		goto cd
	}
	if D != 4 {
		goto t
	}
cd:
	c3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if D&-129 != 67 {
		goto ce
	}
	if uint32(af) < uint32(c3) {
		goto t
	}
ce:
	if af < 1 {
		goto cf
	}
	if !(uint32(af) < uint32(c3)) {
	}
cf:
	ga = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[68]))
	bK = *(*int32)(unsafe.Add(a, _consts[69]))
	if bK != 16 {
		goto cg
	}
	E = bJ << 4
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70]))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71]))) = D
	gX = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, _consts[68])) = (bJ + 1) & 15
	Fn1998(m, gX, gc)
	a = m.M
	goto A
t:
	goto A
cg:
	gd = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bK + 1
	bL = (bJ + bK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[70]))) = gd
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[71]))) = D
	*(*float64)(unsafe.Add(a, uint32(bL)+uint32(_consts[72]))) = q
	goto t
al:
	ag = base.I32_trunc_sat_f64_s(as)
	if ag != 0 {
		goto ch
	}
R:
	goto x
ch:
	c4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(ag) < uint32(c4) {
		goto R
	}
	if ag < 1 {
		goto ci
	}
	if !(uint32(ag) < uint32(c4)) {
	}
ci:
	gi = 0
	bN = *(*int32)(unsafe.Add(a, _consts[68]))
	bO = *(*int32)(unsafe.Add(a, _consts[69]))
	if bO == 16 {
		F = bN << 4
		gj = 0
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[70]))) = gj
		gk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71]))) = bM
		gY = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
		*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[72]))) = as
		*(*int32)(unsafe.Add(a, _consts[68])) = (bN + 1) & 15
		Fn1998(m, gY, gk)
		a = m.M
		goto x
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bO + 1
	bP = (bN + bO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[70]))) = gl
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[71]))) = bM
	*(*float64)(unsafe.Add(a, uint32(bP)+uint32(_consts[72]))) = as
	goto R
an:
	gn = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = gn + int32(uint32(ah)>>5)&67108832
	hh = *(*int64)(unsafe.Add(a, uint32(ai)))
	aA = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(ah)>>4))) % 64)
	if hh&aA == 0 {
		goto u
	}
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[57]))
	if gq == gp {
		goto cj
	}
	hi = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if hi&aA == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
cj:
	dl = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if dl&aA != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = dl | aA
u:
	goto ao
ap:
	bR = base.I32_trunc_sat_f64_s(at)
	if bR != 0 {
		goto ck
	}
cl:
	goto y
ck:
	gt = *(*int32)(unsafe.Add(a, _consts[24]))
	if bR < 1 {
		goto cm
	}
	if !(uint32(bR) < uint32(gt)) {
	}
cm:
	gu = 0
	bS = *(*int32)(unsafe.Add(a, _consts[68]))
	bT = *(*int32)(unsafe.Add(a, _consts[69]))
	if bT == 16 {
		G = bS << 4
		gv = 0
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[70]))) = gv
		gw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[71])))
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[71]))) = bQ
		gZ = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
		*(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[72]))) = at
		*(*int32)(unsafe.Add(a, _consts[68])) = (bS + 1) & 15
		Fn1998(m, gZ, gw)
		a = m.M
		goto y
	}
	gx = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bT + 1
	bU = (bS + bT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[70]))) = gx
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[71]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[72]))) = at
	goto cl
aj:
	gB = *(*int32)(unsafe.Add(a, _consts[25]))
	aj = gB + int32(uint32(bV)>>5)&67108832
	hj = *(*int64)(unsafe.Add(a, uint32(aj)))
	aB = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bV)>>4))) % 64)
	if hj&aB == 0 {
		goto v
	}
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[57]))
	if gD == gC {
		goto cn
	}
	hk = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	if hk&aB == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
cn:
	dm = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if dm&aB != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = dm | aB
v:
	goto ak
}
func Fn2024(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, c, k, l, n, o, p, q, r, e, s, t, u, f int32
	var v, w, i, x, y, z, A int32
	var B, b, C, D, j int64
	if l0 < 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[25]))
	h = int32(uint32(l0) >> 5)
	B = *(*int64)(unsafe.Add(a, uint32(g+h&67108608+h&224)))
	d = int32(uint32(l0) >> 4)
	b = int64(1) << (uint(base.I64_extend_i32_u(d)) % 64)
	if B&b == 0 {
		goto b
	}
	c = g + int32(uint32(l0)>>8)&8388604<<3
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	if C&b == 0 {
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[57]))
	if l == k {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if D&b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
e:
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j&b != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j | b
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	if q == p {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[79]))
	e = int32(uint32(l0) >> 13)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+e))))
	switch s + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
a:
	Fn2025(m, l0)
	a = m.M
b:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	if o == 248 {
		goto b
	}
	goto f
d:
	z = *(*int32)(unsafe.Add(a, _consts[31]))
	A = 248
	*(*uint8)(unsafe.Add(a, uint32(z+d))) = uint8(A)
	goto a
h:
	if l0&8191 != 0 {
		goto a
	}
	goto d
g:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[80]))
	f = u + e*12
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if v&8 == t {
		i = e
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = w
i:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	y = base.I32_rem_u_s(l0-i<<13, x)
	if y == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn2025(m *base.Module, l0 int32) {
	a := m.M
	var X, b, Y, O, Z, y, aa, ab, c, ac, q, P, ad, z, A, h int32
	var ae, af, ag, B, C, d, ah, r, Q, ai, D, E, i, aj, ak, al int32
	var F, am, j, e, an, s, R, ao, G, H, k, ap, aq, ar, I, as int32
	var J, f, at, t, S, au, K, L, l, av, aw, ax, N int32
	var g, ay, T, n, az, U, o, aA, V, p, aB, W int64
	var u, aC, v, aD, w, aE, x, aF float64
	_, _, _, _ = ad, ai, ao, au
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	O = Y + l0
	g = *(*int64)(unsafe.Add(a, uint32(O)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(O)+32)))
	if Z != 11 {
		goto l
	}
	y = base.I32_wrap_i64(g)
	if y == 0 {
		goto a
	}
	aa = Fn2017(m, y)
	a = m.M
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn2101(m, ab+y)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int64)(unsafe.Add(a, uint32(C+l0)+8))
	if uint64(n) < 18444492273895866368 {
		j = C
		goto g
	}
	if n&4398046511104 == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	U = az
n:
	d = base.I32_wrap_i64(U)
	if uint32(d) < 3 {
		j = C
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, _consts[67]))
	if ah != 0 {
		goto o
	}
	Fn1998(m, v, d)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	j = am
g:
	o = *(*int64)(unsafe.Add(a, uint32(j+l0)+16))
	if uint64(o) < 18444492273895866368 {
		J = j
		goto i
	}
	if o&4398046511104 == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = aA
q:
	e = base.I32_wrap_i64(V)
	if uint32(e) < 3 {
		J = j
		goto i
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, _consts[67]))
	if an != 0 {
		goto r
	}
	Fn1998(m, w, e)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	J = as
i:
	p = *(*int64)(unsafe.Add(a, uint32(J+l0)+40))
	if uint64(p) < 18444492273895866368 {
		goto b
	}
	if p&4398046511104 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	W = aB
t:
	f = base.I32_wrap_i64(W)
	if uint32(f) < 3 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, _consts[67]))
	if at != 0 {
		goto u
	}
	Fn1998(m, x, f)
	a = m.M
b:
	m.G0 = b + 16
	return
l:
	if uint64(g) < 18444492273895866368 {
		goto a
	}
	if g&4398046511104 == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	T = ay
w:
	c = base.I32_wrap_i64(T)
	if uint32(c) < 3 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, _consts[67]))
	if ac != 0 {
		goto x
	}
	Fn1998(m, u, c)
	a = m.M
k:
	goto a
v:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	T = int64(uint64(g)>>43) & 255
	goto w
x:
	q = base.I32_trunc_sat_f64_s(u)
	if q != 0 {
		goto y
	}
	if c != 4 {
		goto c
	}
y:
	P = *(*int32)(unsafe.Add(a, _consts[24]))
	if c&-129 != 67 {
		goto z
	}
	if uint32(q) < uint32(P) {
		goto c
	}
z:
	if q < 1 {
		goto A
	}
	if !(uint32(q) < uint32(P)) {
	}
A:
	ad = 0
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if A != 16 {
		goto B
	}
	h = z << 4
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))) = c
	aC = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))) = u
	*(*int32)(unsafe.Add(a, _consts[68])) = (z + 1) & 15
	Fn1998(m, aC, af)
	a = m.M
	goto k
c:
	goto k
B:
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70]))) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71]))) = c
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[72]))) = u
	goto c
m:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	U = int64(uint64(n)>>43) & 255
	goto n
o:
	r = base.I32_trunc_sat_f64_s(v)
	if r != 0 {
		goto C
	}
	if d != 4 {
		goto d
	}
C:
	Q = *(*int32)(unsafe.Add(a, _consts[24]))
	if d&-129 != 67 {
		goto D
	}
	if uint32(r) < uint32(Q) {
		goto d
	}
D:
	if r < 1 {
		goto E
	}
	if !(uint32(r) < uint32(Q)) {
	}
E:
	ai = 0
	D = *(*int32)(unsafe.Add(a, _consts[68]))
	E = *(*int32)(unsafe.Add(a, _consts[69]))
	if E != 16 {
		goto F
	}
	i = D << 4
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71]))) = d
	aD = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))) = v
	*(*int32)(unsafe.Add(a, _consts[68])) = (D + 1) & 15
	Fn1998(m, aD, ak)
	a = m.M
	goto h
d:
	goto h
F:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = E + 1
	F = (D + E) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[70]))) = al
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[72]))) = v
	goto d
p:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	V = int64(uint64(o)>>43) & 255
	goto q
r:
	s = base.I32_trunc_sat_f64_s(w)
	if s != 0 {
		goto G
	}
	if e != 4 {
		goto e
	}
G:
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	if e&-129 != 67 {
		goto H
	}
	if uint32(s) < uint32(R) {
		goto e
	}
H:
	if s < 1 {
		goto I
	}
	if !(uint32(s) < uint32(R)) {
	}
I:
	ao = 0
	G = *(*int32)(unsafe.Add(a, _consts[68]))
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	if H != 16 {
		goto J
	}
	k = G << 4
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71]))) = e
	aE = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[72]))) = w
	*(*int32)(unsafe.Add(a, _consts[68])) = (G + 1) & 15
	Fn1998(m, aE, aq)
	a = m.M
	goto j
e:
	goto j
J:
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = H + 1
	I = (G + H) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70]))) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71]))) = e
	*(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[72]))) = w
	goto e
s:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	W = int64(uint64(p)>>43) & 255
	goto t
u:
	t = base.I32_trunc_sat_f64_s(x)
	if t != 0 {
		goto K
	}
	if f != 4 {
		goto f
	}
K:
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	if f&-129 != 67 {
		goto L
	}
	if uint32(t) < uint32(S) {
		goto f
	}
L:
	if t < 1 {
		goto M
	}
	if !(uint32(t) < uint32(S)) {
	}
M:
	au = 0
	K = *(*int32)(unsafe.Add(a, _consts[68]))
	L = *(*int32)(unsafe.Add(a, _consts[69]))
	if L != 16 {
		goto N
	}
	l = K << 4
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71]))) = f
	aF = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[72]))) = x
	*(*int32)(unsafe.Add(a, _consts[68])) = (K + 1) & 15
	Fn1998(m, aF, aw)
	a = m.M
	goto b
f:
	goto b
N:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = L + 1
	N = (K + L) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[70]))) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71]))) = f
	*(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[72]))) = x
	goto f
}
func Fn2027(m *base.Module, l0 int32) {
	a := m.M
	var aa, b, u, e, ab, n, I, ac, v, w, g, ad, ae, af, x, ag int32
	var o, J, c, ah, K, L, N, y, p, ai, aj, ak, al, am, an, ao int32
	var z, ap, aq, ar, A, as, at, O, au, av, aw, ax, ay, B, P, d int32
	var az, Q, R, S, C, q, aA, aB, aC, aD, aE, aF, aG, D, aH, aI int32
	var aJ, E, aK, aL, T, aM, aN, aO, aP, aQ, U, f, aR, r, V, aS int32
	var F, G, h, aT, aU, aV, H int32
	var i, aW, W, aX, j, aY, aZ, X, a0, k, a1, a2, Y, l, a3, Z int64
	var s, a4, t, a5 float64
	_, _ = ac, aS
	aa = m.G0
	b = aa - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int64)(unsafe.Add(a, uint32(u+l0)))
	if uint64(i) < 18444492273895866368 {
		o = u
		goto j
	}
	if i&4398046511104 == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	W = aW
o:
	e = base.I32_wrap_i64(W)
	if uint32(e) < 3 {
		o = u
		goto j
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, _consts[67]))
	if ab != 0 {
		goto p
	}
	Fn1998(m, s, e)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ag
j:
	J = *(*int32)(unsafe.Add(a, uint32(o+l0)+8))
	if J == 0 {
		B = o
		goto q
	}
	c = J
r:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(ah+c)+24))
	if c < 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[25]))
	N = int32(uint32(c) >> 5)
	aX = *(*int64)(unsafe.Add(a, uint32(L+N&67108608+N&224)))
	y = int32(uint32(c) >> 4)
	j = int64(1) << (uint(base.I64_extend_i32_u(y)) % 64)
	if aX&j == 0 {
		goto d
	}
	p = L + int32(uint32(c)>>8)&8388604<<3
	aY = *(*int64)(unsafe.Add(a, uint32(p)))
	if aY&j == 0 {
		goto e
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[57]))
	if aj == ai {
		goto s
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if aZ&j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
s:
	X = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if X&j != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = X | j
t:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[24]))
	if an == am {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[79]))
	z = int32(uint32(c) >> 13)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+z))))
	switch ap + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
a:
	Fn2025(m, c)
	a = m.M
d:
	if K != 0 {
		c = K
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ay
q:
	P = *(*int32)(unsafe.Add(a, uint32(B+l0)+16))
	if P == 0 {
		U = B
		goto w
	}
	d = P
x:
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(az+d)+24))
	if d < 1 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[25]))
	S = int32(uint32(d) >> 5)
	a0 = *(*int64)(unsafe.Add(a, uint32(R+S&67108608+S&224)))
	C = int32(uint32(d) >> 4)
	k = int64(1) << (uint(base.I64_extend_i32_u(C)) % 64)
	if a0&k == 0 {
		goto f
	}
	q = R + int32(uint32(d)>>8)&8388604<<3
	a1 = *(*int64)(unsafe.Add(a, uint32(q)))
	if a1&k == 0 {
		goto g
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[57]))
	if aB == aA {
		goto y
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if a2&k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
y:
	Y = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if Y&k != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Y | k
z:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[24]))
	if aF == aE {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[79]))
	D = int32(uint32(d) >> 13)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+D))))
	switch aH + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
b:
	Fn2025(m, d)
	a = m.M
f:
	if Q != 0 {
		d = Q
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	U = aQ
w:
	l = *(*int64)(unsafe.Add(a, uint32(U+l0)+24))
	if uint64(l) < 18444492273895866368 {
		goto c
	}
	if l&4398046511104 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Z = a3
D:
	f = base.I32_wrap_i64(Z)
	if uint32(f) < 3 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, _consts[67]))
	if aR != 0 {
		goto E
	}
	Fn1998(m, t, f)
	a = m.M
c:
	m.G0 = b + 16
	return
n:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	W = int64(uint64(i)>>43) & 255
	goto o
p:
	n = base.I32_trunc_sat_f64_s(s)
	if n != 0 {
		goto F
	}
	if e != 4 {
		goto h
	}
F:
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	if e&-129 != 67 {
		goto G
	}
	if uint32(n) < uint32(I) {
		goto h
	}
G:
	if n < 1 {
		goto H
	}
	if !(uint32(n) < uint32(I)) {
	}
H:
	ac = 0
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	if w != 16 {
		goto I
	}
	g = v << 4
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = e
	a4 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, _consts[68])) = (v + 1) & 15
	Fn1998(m, a4, ae)
	a = m.M
	goto k
h:
	goto k
I:
	af = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = w + 1
	x = (v + w) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70]))) = af
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71]))) = e
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[72]))) = s
	goto h
e:
	ak = *(*int32)(unsafe.Add(a, _consts[31]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+y))))
	if al == 248 {
		goto d
	}
	goto t
l:
	aw = *(*int32)(unsafe.Add(a, _consts[31]))
	ax = 248
	*(*uint8)(unsafe.Add(a, uint32(aw+y))) = uint8(ax)
	goto a
v:
	if c&8191 != 0 {
		goto a
	}
	goto l
u:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[80]))
	A = ar + z*12
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if as&8 == aq {
		O = z
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+8))
	O = at
J:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	av = base.I32_rem_u_s(c-O<<13, au)
	if av == 0 {
		goto l
	}
	goto a
g:
	aC = *(*int32)(unsafe.Add(a, _consts[31]))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+C))))
	if aD == 248 {
		goto f
	}
	goto z
m:
	aO = *(*int32)(unsafe.Add(a, _consts[31]))
	aP = 248
	*(*uint8)(unsafe.Add(a, uint32(aO+C))) = uint8(aP)
	goto b
B:
	if d&8191 != 0 {
		goto b
	}
	goto m
A:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	E = aJ + D*12
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if aK&8 == aI {
		T = D
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	T = aL
K:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aN = base.I32_rem_u_s(d-T<<13, aM)
	if aN == 0 {
		goto m
	}
	goto b
C:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	Z = int64(uint64(l)>>43) & 255
	goto D
E:
	r = base.I32_trunc_sat_f64_s(t)
	if r != 0 {
		goto L
	}
	if f != 4 {
		goto i
	}
L:
	V = *(*int32)(unsafe.Add(a, _consts[24]))
	if f&-129 != 67 {
		goto M
	}
	if uint32(r) < uint32(V) {
		goto i
	}
M:
	if r < 1 {
		goto N
	}
	if !(uint32(r) < uint32(V)) {
	}
N:
	aS = 0
	F = *(*int32)(unsafe.Add(a, _consts[68]))
	G = *(*int32)(unsafe.Add(a, _consts[69]))
	if G != 16 {
		goto O
	}
	h = F << 4
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))) = f
	a5 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))) = t
	*(*int32)(unsafe.Add(a, _consts[68])) = (F + 1) & 15
	Fn1998(m, a5, aU)
	a = m.M
	goto c
i:
	goto c
O:
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70]))) = aV
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71]))) = f
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[72]))) = t
	goto i
}
func Fn2039(m *base.Module, l0 int32) {
	a := m.M
	var aP, Z, aa, aQ, w, aR, aS, x, aT, aU, aV, aW, aX, y, ab, ac int32
	var j, ad, aY, z, ae, af, aZ, ag, a0, A, e, a1, ah, ai, aj, ak int32
	var al, a2, B, a3, a4, a5, a6, a7, f, a8, b, am, a9, k, l, an int32
	var C, D, ao, ap, E, aq, ar, F, as, G, H, n, ba, bb, at, au int32
	var av, aw, ax, ay, bc, I, bd, be, bf, bg, bh, az, aA, bi, bj, bk int32
	var J, aB, aC, c, o, K, bl, L, bm, bn, N, O, g, bo, bp, bq int32
	var P, br, p, aD, bs, Q, R, h, bt, bu, bv, S, aE, bw, bx, aF int32
	var T, by, U, bz, bA, V, W, i, bB, bC, bD, X, d, bE, aG, bF int32
	var bG, bH, aH, bI, bJ, aI, aJ, Y, bK, q, bL, bM, aK, bN, aL, aM int32
	var bO int32
	var bP, r, bQ, bR, s, bS, aN int64
	var bT, aO, t, bU, u, bV, v, bW float64
	_, _, _, _, _, _ = aY, bi, bn, bs, bA, bF
	if l0 < 1 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[25]))
	Z = int32(uint32(l0) >> 5)
	bP = *(*int64)(unsafe.Add(a, uint32(aP+Z&67108608+Z&224)))
	aa = int32(uint32(l0) >> 4)
	if int64(uint64(bP)>>(uint(base.I64_extend_i32_u(aa))%64))&1 == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[31]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aa))))
	switch w + -245 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto a
	case 8:
		goto u
	}
	if 194 < uint32((w+-1)&255) {
		goto a
	}
	Fn1997(m, l0, w)
	a = m.M
a:
	return
p:
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn2101(m, bO+l0)
	a = m.M
	return
q:
	Fn2025(m, l0)
	a = m.M
	return
u:
	if l0 < 1 {
		goto h
	}
	d = l0
v:
	bE = *(*int32)(unsafe.Add(a, _consts[25]))
	aG = int32(uint32(d) >> 5)
	bQ = *(*int64)(unsafe.Add(a, uint32(bE+aG&67108608+aG&224)))
	if int64(uint64(bQ)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto h
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+d)+4))
	aH = 195
	Fn1995(m, base.F64_convert_i32_u(bH), aH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+d)+8))
	Fn1995(m, base.F64_convert_i32_u(bJ), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = aI + d
	Y = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if Y < 1 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, _consts[25]))
	q = bK + int32(uint32(Y)>>5)&67108832
	bR = *(*int64)(unsafe.Add(a, uint32(q)))
	s = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(Y)>>4))) % 64)
	if bR&s == 0 {
		goto c
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[57]))
	if bM == bL {
		goto w
	}
	bS = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if bS&s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
w:
	aN = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if aN&s != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN | s
c:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if aK == 0 {
		aL = aI
		goto x
	}
	Fn1995(m, base.F64_convert_i32_s(aK), 72)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = bN
x:
	aM = *(*int32)(unsafe.Add(a, uint32(aL+d)))
	if 0 < aM {
		d = aM
		goto v
	}
h:
	return
t:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(bx+l0)+4))
	if aF == bw {
		goto a
	}
	v = base.F64_convert_i32_s(aF)
	T = 37
	by = *(*int32)(unsafe.Add(a, _consts[67]))
	if by != 0 {
		goto y
	}
	Fn1998(m, v, T)
	a = m.M
i:
	return
s:
	bc = *(*int32)(unsafe.Add(a, _consts[79]))
	I = int32(uint32(l0) >> 13)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+I))))
	switch bd + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		goto a
	}
o:
	al = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[79]))
	B = int32(uint32(l0) >> 13)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+B))))
	switch a3 + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		b = al
	}
e:
	am = 0
	if uint32(b) <= uint32(am) {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	k = am
E:
	l = k & 7
	an = k & -8
	C = an + 8
	if uint32(b) < uint32(C) {
		goto F
	}
	D = C
G:
	ao = D - an
	if uint32(ao) <= uint32(l) {
		goto H
	}
	ap = 3
	E = int32(uint32(k)>>(uint(ap)%32)) * 72
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = l << (uint(ap) % 32)
	F = aq + l0 + l
	as = l
	G = aq + (l0 + 8) + ar
	H = l0 + ar
I:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	if uint32(n) < 3 {
		goto d
	}
	if n != 255 {
		goto J
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bb + E + H
	au = *(*int32)(unsafe.Add(a, uint32(at+12)))
	av = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if av == ba {
		goto K
	}
	Fn1995(m, base.F64_convert_i32_u(av), 6)
	a = m.M
K:
	if au == 0 {
		goto d
	}
	Fn1995(m, base.F64_convert_i32_u(au), 6)
	a = m.M
d:
	aw = 1
	ax = 8
	ay = as + aw
	if uint32(ay) < uint32(ao) {
		F = F + aw
		as = ay
		G = G + ax
		H = H + ax
		goto I
	}
H:
	if uint32(C) < uint32(b) {
		k = D
		goto E
	}
D:
	return
r:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[79]))
	x = int32(uint32(l0) >> 13)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+x))))
	switch aT + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		y = aR
	}
j:
	ab = 0
	ac = base.I32_div_u_s(y, int32(20))
	if uint32(ac) <= uint32(ab) {
		goto N
	}
	j = l0 + 0
	ad = ac - ab
O:
	aY = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = z + j
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aZ = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(af) < uint32(aZ) {
		A = z
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae+18))))
	if uint32(ag) < 3 {
		A = z
		goto k
	}
	Fn1995(m, base.F64_convert_i32_u(af), ag)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	A = a0
k:
	e = A + j
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if a1&1 == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ai == 0 {
		goto Q
	}
	Fn1995(m, base.F64_convert_i32_u(ai), 6)
	a = m.M
Q:
	if ah == 0 {
		goto f
	}
	Fn1995(m, base.F64_convert_i32_u(ah), 6)
	a = m.M
f:
	ak = ad + -1
	if ak != 0 {
		j = j + 20
		ad = ak
		goto O
	}
N:
	return
M:
	aW = *(*int32)(unsafe.Add(a, _consts[80]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+x*12)+8))
	y = aX << 13
	goto j
L:
	aU = *(*int32)(unsafe.Add(a, _consts[80]))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+x*12))))
	y = aV
	goto j
P:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if uint32(aj) < 3 {
		goto f
	}
	bT = *(*float64)(unsafe.Add(a, uint32(e+8)))
	Fn1995(m, bT, aj)
	a = m.M
	goto f
l:
	if 71 < uint32(f) {
		goto R
	}
	if uint32(f) <= 7 {
		b = al
		goto e
	}
	b = int32(uint32(f+-8) >> 3)
	goto e
C:
	a6 = *(*int32)(unsafe.Add(a, _consts[80]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+B*12)+8))
	f = a7 << 13
	goto l
B:
	a4 = *(*int32)(unsafe.Add(a, _consts[80]))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+B*12))))
	f = a5
	goto l
R:
	a8 = base.I32_div_u_s(f, int32(72))
	b = a8 << 3
	goto e
F:
	D = b
	goto G
J:
	aO = *(*float64)(unsafe.Add(a, uint32(G+E)))
	if n&127 != 67 {
		goto S
	}
	if uint32(base.I32_trunc_sat_f64_u(aO)) < uint32(a9) {
		goto d
	}
S:
	Fn1995(m, aO, n)
	a = m.M
	goto d
m:
	aA = int32(uint32(az) >> 3)
	if aA == 0 {
		goto a
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*int32)(unsafe.Add(a, _consts[24]))
	J = bj + l0
	aB = aA
T:
	r = *(*int64)(unsafe.Add(a, uint32(J)))
	if uint64(r) < 18444492273895866368 {
		goto b
	}
	aC = base.I32_wrap_i64(int64(uint64(r) >> 43))
	c = aC & 255
	if uint32(c) < 3 {
		goto b
	}
	o = base.I32_wrap_i64(r)
	if c != 4 {
		goto U
	}
	if r&4398046511104 == 0 {
		goto b
	}
	t = base.F64_add(base.F64_convert_i32_u(o), float64(2.251799813685248e+15))
	K = 4
	bl = *(*int32)(unsafe.Add(a, _consts[67]))
	if bl != 0 {
		goto V
	}
	Fn1998(m, t, K)
	a = m.M
b:
	aE = aB + -1
	if aE != 0 {
		J = J + 8
		aB = aE
		goto T
	}
	goto a
A:
	bg = *(*int32)(unsafe.Add(a, _consts[80]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+I*12)+8))
	az = bh << 13
	goto m
z:
	be = *(*int32)(unsafe.Add(a, _consts[80]))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be+I*12))))
	az = bf
	goto m
U:
	if o == 0 {
		goto b
	}
	if uint32(bk) <= uint32(o) {
		goto W
	}
	if aC&127 == 67 {
		goto b
	}
W:
	u = base.F64_convert_i32_u(o)
	br = *(*int32)(unsafe.Add(a, _consts[67]))
	if br != 0 {
		goto X
	}
	Fn1998(m, u, c)
	a = m.M
n:
	goto b
V:
	L = base.I32_trunc_sat_f64_s(t)
	if L == 0 {
	}
	bm = *(*int32)(unsafe.Add(a, _consts[24]))
	if L < 1 {
		goto Y
	}
	if !(uint32(L) < uint32(bm)) {
	}
Y:
	bn = 0
	N = *(*int32)(unsafe.Add(a, _consts[68]))
	O = *(*int32)(unsafe.Add(a, _consts[69]))
	if O == 16 {
		g = N << 4
		bo = 0
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))) = bo
		bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = K
		bU = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
		*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))) = t
		*(*int32)(unsafe.Add(a, _consts[68])) = (N + 1) & 15
		Fn1998(m, bU, bp)
		a = m.M
		goto b
	}
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = O + 1
	P = (N + O) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[70]))) = bq
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[71]))) = K
	*(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[72]))) = t
	goto b
X:
	p = base.I32_trunc_sat_f64_s(u)
	if p != 0 {
		goto Z
	}
	if c != 4 {
		goto g
	}
Z:
	aD = *(*int32)(unsafe.Add(a, _consts[24]))
	if c&-129 != 67 {
		goto aa
	}
	if uint32(p) < uint32(aD) {
		goto g
	}
aa:
	if p < 1 {
		goto ab
	}
	if !(uint32(p) < uint32(aD)) {
	}
ab:
	bs = 0
	Q = *(*int32)(unsafe.Add(a, _consts[68]))
	R = *(*int32)(unsafe.Add(a, _consts[69]))
	if R != 16 {
		goto ac
	}
	h = Q << 4
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70]))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))) = c
	bV = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))) = u
	*(*int32)(unsafe.Add(a, _consts[68])) = (Q + 1) & 15
	Fn1998(m, bV, bu)
	a = m.M
	goto n
g:
	goto n
ac:
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = R + 1
	S = (Q + R) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[70]))) = bv
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[71]))) = c
	*(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[72]))) = u
	goto g
y:
	U = base.I32_trunc_sat_f64_s(v)
	if U != 0 {
		goto ad
	}
ae:
	goto i
ad:
	bz = *(*int32)(unsafe.Add(a, _consts[24]))
	if U < 1 {
		goto af
	}
	if !(uint32(U) < uint32(bz)) {
	}
af:
	bA = 0
	V = *(*int32)(unsafe.Add(a, _consts[68]))
	W = *(*int32)(unsafe.Add(a, _consts[69]))
	if W == 16 {
		i = V << 4
		bB = 0
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70]))) = bB
		bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71]))) = T
		bW = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
		*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))) = v
		*(*int32)(unsafe.Add(a, _consts[68])) = (V + 1) & 15
		Fn1998(m, bW, bC)
		a = m.M
		goto i
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = W + 1
	X = (V + W) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[70]))) = bD
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[71]))) = T
	*(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[72]))) = v
	goto ae
}
func Fn2047(m *base.Module, l0 float64) {
	a := m.M
	var l, b, n, o, d, p, q, r, f, s, t, u, j, v, w, x int32
	var g, y, c, z, A, e, B, C, D, h, E, F, G, k, H, I int32
	var J, i int32
	if base.F64_gt(l0, float64(0)) == 0 {
		goto a
	}
	if base.F64_lt(l0, float64(4.294967296e+09)) == 0 {
		goto a
	}
	if base.F64_ne(l0, base.F64_trunc(l0)) != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[24]))
	b = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l0))
	if uint32(b) < uint32(l) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(n) <= uint32(b) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	d = int32(uint32(b) >> 13)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	switch p + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
a:
	if base.F64_ge(l0, float64(2.251799813685248e+15)) == 0 {
		goto b
	}
	if base.F64_lt(l0, float64(2.251804108652544e+15)) == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[24]))
	c = base.I32_trunc_sat_f64_u(base.F64_add(l0, float64(-2.251799813685248e+15)))
	if uint32(c) < uint32(y) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(z) <= uint32(c) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[79]))
	e = int32(uint32(c) >> 13)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+e))))
	switch B + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
b:
	return
c:
	Fn2048(m, g)
	a = m.M
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[80]))
	x = *(*int32)(unsafe.Add(a, uint32(w+d*12)+8))
	g = x << 13
	goto c
f:
	g = b & -8192
	goto c
e:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[80]))
	f = r + d*12
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if t&8 == q {
		j = d
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = u
k:
	v = base.I32_rem_u_s(b-j<<13, s)
	g = b - v
	goto c
d:
	Fn2048(m, i)
	a = m.M
	goto b
j:
	I = *(*int32)(unsafe.Add(a, _consts[80]))
	J = *(*int32)(unsafe.Add(a, uint32(I+e*12)+8))
	i = J << 13
	goto d
i:
	i = c & -8192
	goto d
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[80]))
	h = D + e*12
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if F&8 == C {
		k = e
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = G
l:
	H = base.I32_rem_u_s(c-k<<13, E)
	i = c - H
	goto d
}
func Fn2048(m *base.Module, l0 int32) {
	a := m.M
	var ar, k, R, as, at, au, av, aw, ax, ay, S, l, az, z, A, aA int32
	var aB, B, T, U, aC, V, W, aD, C, aE, aF, aG, aH, aI, X, aJ int32
	var Y, aK, D, Z, aa, ab, b, aL, ac, aM, aN, E, aO, aP, aQ, aR int32
	var aS, ad, ae, af, n, aT, ag, o, aU, F, G, aV, aW, H, ah, ai int32
	var aX, I, aY, aZ, a0, a1, a2, g, a3, a4, a5, a6, p, h, i, j int32
	var d, a7, q, a8, a9, ba, J, bb, bc, bd, aj, be, bf, bg, K, bh int32
	var bi, bj, bk, r, s, t, u, bl, bm, bn, e, bo, bp, v, bq, br int32
	var bs, L, bt, bu, bv, ak, bw, bx, by, N, bz, f, bA, bB, w, bC int32
	var bD, bE, O, bF, bG, bH, al, bI, bJ, bK, P int32
	var bL, x, bM, am, bN, y, an, bO, ao, ap, aq, Q int64
	var c float64
	_, _, _, _, _, _ = ay, aA, aL, aT, aV, bh
	if l0 < 1 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	k = ar + int32(uint32(l0)>>5)&67108832
	bL = *(*int64)(unsafe.Add(a, uint32(k)))
	R = int32(uint32(l0) >> 4)
	x = int64(1) << (uint(base.I64_extend_i32_u(R)) % 64)
	if bL&x == 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[57]))
	if at == as {
		goto o
	}
	bM = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if bM&x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
o:
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if am&x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = am | x
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[31]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+R))))
	if aw == au {
		goto p
	}
	Fn2039(m, l0)
	a = m.M
	return
a:
	return
p:
	ax = Fn2014(m, l0)
	a = m.M
	if ax == 0 {
		goto q
	}
	ay = 0
	S = *(*int32)(unsafe.Add(a, _consts[82]))
	l = *(*int32)(unsafe.Add(a, _consts[83]))
	az = *(*int32)(unsafe.Add(a, _consts[84]))
	if l != az {
		B = l
		T = S
		goto r
	}
	if l != 0 {
		goto s
	}
	z = 4096
t:
	A = Fn461(m, S, z<<3)
	a = m.M
	if A == 0 {
		goto i
	}
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = z
	*(*int32)(unsafe.Add(a, _consts[82])) = A
	aB = *(*int32)(unsafe.Add(a, _consts[83]))
	B = aB
	T = A
r:
	*(*int32)(unsafe.Add(a, _consts[83])) = B + 1
	U = T + B<<3
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(U))) = l0
	return
u:
	if uint32(g) < 8 {
		goto a
	}
	u = 0
v:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*float64)(unsafe.Add(a, uint32(bm+l0+u)))
	if base.F64_gt(c, float64(0)) == bl {
		goto b
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto b
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[24]))
	e = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
	if uint32(e) < uint32(bn) {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(bo) <= uint32(e) {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, _consts[79]))
	v = int32(uint32(e) >> 13)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+v))))
	switch bq + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
b:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, _consts[24]))
	f = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
	if uint32(f) < uint32(bz) {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(bA) <= uint32(f) {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, _consts[79]))
	w = int32(uint32(f) >> 13)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+w))))
	switch bC + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
c:
	if uint32(u+16) <= uint32(g) {
		u = u + 8
		goto v
	}
	goto a
i:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if 1 <= l0 {
		goto C
	}
	n = 0
d:
	if n == 0 {
		goto D
	}
	aT = 0
	ag = *(*int32)(unsafe.Add(a, _consts[82]))
	o = *(*int32)(unsafe.Add(a, _consts[83]))
	aU = *(*int32)(unsafe.Add(a, _consts[84]))
	if o != aU {
		H = o
		ah = ag
		goto E
	}
	if o != 0 {
		goto F
	}
	F = 4096
G:
	G = Fn461(m, ag, F<<3)
	a = m.M
	if G == 0 {
		goto i
	}
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = F
	*(*int32)(unsafe.Add(a, _consts[82])) = G
	aW = *(*int32)(unsafe.Add(a, _consts[83]))
	H = aW
	ah = G
E:
	*(*int32)(unsafe.Add(a, _consts[83])) = H + 1
	ai = ah + H<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 72
	*(*int32)(unsafe.Add(a, uint32(ai))) = l0
	return
s:
	z = l << 1
	goto t
D:
	aX = *(*int32)(unsafe.Add(a, _consts[79]))
	I = int32(uint32(l0) >> 13)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+I))))
	switch aY + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		goto a
	}
C:
	aC = 0
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	W = int32(uint32(l0) >> 5)
	bN = *(*int64)(unsafe.Add(a, uint32(V+W&67108608+W&224)))
	if int64(uint64(bN)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, _consts[79]))
	C = int32(uint32(l0) >> 13)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+C))))
	switch aE + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		X = aC
	}
M:
	y = base.I64_extend_i32_u(X)
j:
	if 16 <= y {
		goto N
	}
	n = 0
	goto d
k:
	n = af
	goto d
J:
	aJ = 0
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(Y) <= uint32(l0) {
		af = aJ
		goto k
	}
	y = base.I64_extend_i32_u(Y) - base.I64_extend_i32_u(l0)
	goto j
L:
	aH = *(*int32)(unsafe.Add(a, _consts[80]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+C*12)+8))
	X = aI << 13
	goto M
K:
	aF = *(*int32)(unsafe.Add(a, _consts[80]))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+C*12))))
	y = base.I64_extend_i32_u(aG)
	goto j
N:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aK + l0
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(Z) < uint32(aa) {
		goto O
	}
	ab = aa
P:
	an = base.I64_extend_i32_u(ab) << 3
	b = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if b != l0+16 {
		goto Q
	}
	n = base.B2i32(uint64(an+16) <= uint64(y))
	goto d
O:
	ab = Z
	goto P
Q:
	aL = base.B2i32(b < 1)
	if b < 1 {
		goto l
	}
	ac = int32(uint32(b) >> 5)
	bO = *(*int64)(unsafe.Add(a, uint32(V+ac&67108608+ac&224)))
	if int64(uint64(bO)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto l
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[79]))
	E = int32(uint32(b) >> 13)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+E))))
	switch aO + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		ad = aM
	}
T:
	Q = base.I64_extend_i32_u(ad)
m:
	af = base.B2i32(an <= Q)
	goto k
l:
	ao = -1
	ae = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(ae) <= uint32(b) {
		goto U
	}
	ap = base.I64_extend_i32_u(ae) - base.I64_extend_i32_s(b)
V:
	if b < 1 {
		goto W
	}
	aq = ap
X:
	Q = aq
	goto m
S:
	aR = *(*int32)(unsafe.Add(a, _consts[80]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+E*12)+8))
	ad = aS << 13
	goto T
R:
	aP = *(*int32)(unsafe.Add(a, _consts[80]))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+E*12))))
	Q = base.I64_extend_i32_u(aQ)
	goto m
U:
	ap = ao
	goto V
W:
	aq = ao
	goto X
F:
	F = o << 1
	goto G
n:
	if uint32(g) < 4 {
		goto a
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[81]))
	a5 = *(*int32)(unsafe.Add(a, _consts[24]))
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	p = a3
	h = a4
	i = a5
	j = a6
Y:
	d = *(*int32)(unsafe.Add(a, uint32(j+l0+p)))
	if uint32(d) < uint32(i) {
		r = h
		s = i
		t = j
		goto e
	}
	if uint32(h) <= uint32(d) {
		r = h
		s = i
		t = j
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[79]))
	q = int32(uint32(d) >> 13)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+q))))
	switch a8 + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		r = h
		s = i
		t = j
	}
e:
	if uint32(g) < uint32(p+8) {
		goto u
	}
	p = p + 4
	h = r
	i = s
	j = t
	goto Y
I:
	a1 = *(*int32)(unsafe.Add(a, _consts[80]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+I*12)+8))
	g = a2 << 13
	goto n
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[80]))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+I*12))))
	g = a0
	goto n
f:
	Fn2048(m, K)
	a = m.M
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[81]))
	bj = *(*int32)(unsafe.Add(a, _consts[24]))
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bi
	s = bj
	t = bk
	goto e
ab:
	bf = *(*int32)(unsafe.Add(a, _consts[80]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+q*12)+8))
	K = bg << 13
	goto f
aa:
	K = d & -8192
	goto f
Z:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[80]))
	J = ba + q*12
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if bc&8 == a9 {
		aj = q
		goto ac
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aj = bd
ac:
	be = base.I32_rem_u_s(d-aj<<13, bb)
	K = d - be
	goto f
g:
	Fn2048(m, N)
	a = m.M
	goto b
y:
	bx = *(*int32)(unsafe.Add(a, _consts[80]))
	by = *(*int32)(unsafe.Add(a, uint32(bx+v*12)+8))
	N = by << 13
	goto g
x:
	N = e & -8192
	goto g
w:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[80]))
	L = bs + v*12
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if bu&8 == br {
		ak = v
		goto ad
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ak = bv
ad:
	bw = base.I32_rem_u_s(e-ak<<13, bt)
	N = e - bw
	goto g
h:
	Fn2048(m, P)
	a = m.M
	goto c
B:
	bJ = *(*int32)(unsafe.Add(a, _consts[80]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+w*12)+8))
	P = bK << 13
	goto h
A:
	P = f & -8192
	goto h
z:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[80]))
	O = bE + w*12
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if bG&8 == bD {
		al = w
		goto ae
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	al = bH
ae:
	bI = base.I32_rem_u_s(f-al<<13, bF)
	P = f - bI
	goto h
}
func Fn2049(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, K, i, j, c, L, k, N, O, P, t, Q, R, S, D, T int32
	var U, V, u, W, X, Y, l, n, d, Z, o, aa, ab, ac, v, ad int32
	var ae, af, E, ag, ah, ai, w, aj, e, ak, al, p, am, an, ao, x int32
	var ap, aq, ar, F, as, at, au, y, av, f, aw, ax, q, ay, az, aA int32
	var z, aB, aC, aD, G, aE, aF, aG, A, aH, g, aI, aJ, r, aK, aL int32
	var aM, B, aN, aO, aP, H, aQ, aR, aS, C, I int32
	var s, aT, J int64
	var b float64
	_, _ = K, W
	if uint32(l1) <= uint32(l0) {
		goto k
	}
	h = l0
l:
	s = *(*int64)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto a
	}
	K = 0
	i = *(*int32)(unsafe.Add(a, _consts[81]))
	j = *(*int32)(unsafe.Add(a, _consts[24]))
	c = base.I32_wrap_i64(s)
	if uint32(c) < uint32(j) {
		l = i
		n = j
		goto d
	}
	if uint32(i) <= uint32(c) {
		l = i
		n = j
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	k = int32(uint32(c) >> 13)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+k))))
	switch N + -1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		l = i
		n = j
	}
d:
	d = base.I32_wrap_i64(int64(uint64(s) >> 32))
	if uint32(d) < uint32(n) {
		goto e
	}
	if uint32(l) <= uint32(d) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[79]))
	o = int32(uint32(d) >> 13)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+o))))
	switch aa + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
e:
	aT = int64(*(*uint32)(unsafe.Add(a, _consts[0])))
	J = s - aT
	if 4294967295 < uint64(J) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[24]))
	e = base.I32_wrap_i64(J)
	if uint32(e) < uint32(aj) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(ak) <= uint32(e) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[79]))
	p = int32(uint32(e) >> 13)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+p))))
	switch am + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
c:
	b = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_gt(b, float64(0)) == 0 {
		goto b
	}
	if base.F64_lt(b, float64(4.294967296e+09)) == 0 {
		goto b
	}
	if base.F64_ne(b, base.F64_trunc(b)) != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[24]))
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b))
	if uint32(f) < uint32(av) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(aw) <= uint32(f) {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[79]))
	q = int32(uint32(f) >> 13)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+q))))
	switch ay + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
b:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto a
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[24]))
	g = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
	if uint32(g) < uint32(aH) {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(aI) <= uint32(g) {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[79]))
	r = int32(uint32(g) >> 13)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+r))))
	switch aK + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
a:
	I = h + 8
	if uint32(I) < uint32(l1) {
		h = I
		goto l
	}
k:
	return
f:
	Fn2048(m, u)
	a = m.M
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[81]))
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	l = X
	n = Y
	goto d
o:
	U = *(*int32)(unsafe.Add(a, _consts[80]))
	V = *(*int32)(unsafe.Add(a, uint32(U+k*12)+8))
	u = V << 13
	goto f
n:
	u = c & -8192
	goto f
m:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[80]))
	t = P + k*12
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if R&8 == O {
		D = k
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	D = S
B:
	T = base.I32_rem_u_s(c-D<<13, Q)
	u = c - T
	goto f
g:
	Fn2048(m, w)
	a = m.M
	goto e
r:
	ah = *(*int32)(unsafe.Add(a, _consts[80]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+o*12)+8))
	w = ai << 13
	goto g
q:
	w = d & -8192
	goto g
p:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[80]))
	v = ac + o*12
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if ae&8 == ab {
		E = o
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+8))
	E = af
C:
	ag = base.I32_rem_u_s(d-E<<13, ad)
	w = d - ag
	goto g
h:
	Fn2048(m, y)
	a = m.M
	goto c
u:
	at = *(*int32)(unsafe.Add(a, _consts[80]))
	au = *(*int32)(unsafe.Add(a, uint32(at+p*12)+8))
	y = au << 13
	goto h
t:
	y = e & -8192
	goto h
s:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[80]))
	x = ao + p*12
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if aq&8 == an {
		F = p
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)+8))
	F = ar
D:
	as = base.I32_rem_u_s(e-F<<13, ap)
	y = e - as
	goto h
i:
	Fn2048(m, A)
	a = m.M
	goto b
x:
	aF = *(*int32)(unsafe.Add(a, _consts[80]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+q*12)+8))
	A = aG << 13
	goto i
w:
	A = f & -8192
	goto i
v:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[80]))
	z = aA + q*12
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if aC&8 == az {
		G = q
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	G = aD
E:
	aE = base.I32_rem_u_s(f-G<<13, aB)
	A = f - aE
	goto i
j:
	Fn2048(m, C)
	a = m.M
	goto a
A:
	aR = *(*int32)(unsafe.Add(a, _consts[80]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+r*12)+8))
	C = aS << 13
	goto j
z:
	C = g & -8192
	goto j
y:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[80]))
	B = aM + r*12
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if aO&8 == aL {
		H = r
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	H = aP
F:
	aQ = base.I32_rem_u_s(g-H<<13, aN)
	C = g - aQ
	goto j
}
func Fn2101(m *base.Module, l0 int32) {
	a := m.M
	var aH, b, d, aI, v, au, aJ, O, P, e, aK, aL, aM, Q, f, aN int32
	var w, av, aO, R, S, g, aP, aQ, aR, T, h, aS, x, aw, aT, U int32
	var V, i, aU, aV, aW, W, j, aX, y, ax, aY, X, Y, k, aZ, a0 int32
	var a1, Z, l, a2, z, ay, a3, aa, ab, n, a4, a5, a6, ac, o, a7 int32
	var A, az, a8, ad, ae, p, a9, ba, bb, af, bc, q, bd, B, aA, be int32
	var ag, ah, r, bf, bg, bh, ai, aB, aj, bi, ak, bj, bk, al, am, s int32
	var bl, bm, bn, an, ao, aC, bo, ap, aq, aD, c, bp, C, aE, bq, ar int32
	var as, t, br, bs, bt, at, bu, D, aF, bv, bw int32
	var E, bx, F, by, G, bz, H, bA, I, bB, J, bC, K, bD, L, bE float64
	var N, bF float64
	var u, bG, aG int64
	_, _, _, _, _, _, _, _, _ = aJ, aO, aT, aY, a3, a8, be, bk, bq
	aH = m.G0
	b = aH - 16
	m.G0 = b
	E = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, _consts[67]))
	if aI != 0 {
		goto s
	}
	Fn1998(m, E, d)
	a = m.M
k:
	F = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = *(*int32)(unsafe.Add(a, _consts[67]))
	if aN != 0 {
		goto t
	}
	Fn1998(m, F, f)
	a = m.M
l:
	G = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, _consts[67]))
	if aS != 0 {
		goto u
	}
	Fn1998(m, G, h)
	a = m.M
m:
	H = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, _consts[67]))
	if aX != 0 {
		goto v
	}
	Fn1998(m, H, j)
	a = m.M
n:
	I = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a2 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a2 != 0 {
		goto w
	}
	Fn1998(m, I, l)
	a = m.M
o:
	J = *(*float64)(unsafe.Add(a, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a7 != 0 {
		goto x
	}
	Fn1998(m, J, o)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bc != 1 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bd = *(*int32)(unsafe.Add(a, _consts[67]))
	if bd != 0 {
		goto y
	}
	Fn1998(m, K, q)
	a = m.M
a:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(aB) < 2 {
		goto b
	}
	L = base.F64_convert_i32_u(aB)
	aj = 72
	bi = *(*int32)(unsafe.Add(a, _consts[67]))
	if bi != 0 {
		goto z
	}
	Fn1998(m, L, aj)
	a = m.M
b:
	ao = l0 + 168
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aC < 1 {
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ap = ao + bo
	aq = aC
	aD = 0
B:
	u = *(*int64)(unsafe.Add(a, uint32(ap)))
	if uint64(u) < 18444492273895866368 {
		D = aq
		goto q
	}
	if u&4398046511104 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aG = bG
D:
	c = base.I32_wrap_i64(aG)
	if uint32(c) < 3 {
		D = aq
		goto q
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	bp = *(*int32)(unsafe.Add(a, _consts[67]))
	if bp != 0 {
		goto E
	}
	Fn1998(m, N, c)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	D = bu
q:
	aF = aD + 1
	if aF < D {
		ap = ap + 8
		aq = D
		aD = aF
		goto B
	}
A:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bv != 2 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn2049(m, ao, ao+bw)
	a = m.M
F:
	m.G0 = b + 16
	return
s:
	v = base.I32_trunc_sat_f64_s(E)
	if v != 0 {
		goto G
	}
	if d != 4 {
		goto c
	}
G:
	au = *(*int32)(unsafe.Add(a, _consts[24]))
	if d&-129 != 67 {
		goto H
	}
	if uint32(v) < uint32(au) {
		goto c
	}
H:
	if v < 1 {
		goto I
	}
	if !(uint32(v) < uint32(au)) {
	}
I:
	aJ = 0
	O = *(*int32)(unsafe.Add(a, _consts[68]))
	P = *(*int32)(unsafe.Add(a, _consts[69]))
	if P != 16 {
		goto J
	}
	e = O << 4
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = d
	bx = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = E
	*(*int32)(unsafe.Add(a, _consts[68])) = (O + 1) & 15
	Fn1998(m, bx, aL)
	a = m.M
	goto k
c:
	goto k
J:
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = P + 1
	Q = (O + P) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[70]))) = aM
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[72]))) = E
	goto c
t:
	w = base.I32_trunc_sat_f64_s(F)
	if w != 0 {
		goto K
	}
	if f != 4 {
		goto d
	}
K:
	av = *(*int32)(unsafe.Add(a, _consts[24]))
	if f&-129 != 67 {
		goto L
	}
	if uint32(w) < uint32(av) {
		goto d
	}
L:
	if w < 1 {
		goto M
	}
	if !(uint32(w) < uint32(av)) {
	}
M:
	aO = 0
	R = *(*int32)(unsafe.Add(a, _consts[68]))
	S = *(*int32)(unsafe.Add(a, _consts[69]))
	if S != 16 {
		goto N
	}
	g = R << 4
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = f
	by = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))) = F
	*(*int32)(unsafe.Add(a, _consts[68])) = (R + 1) & 15
	Fn1998(m, by, aQ)
	a = m.M
	goto l
d:
	goto l
N:
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = S + 1
	T = (R + S) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[70]))) = aR
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[71]))) = f
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[72]))) = F
	goto d
u:
	x = base.I32_trunc_sat_f64_s(G)
	if x != 0 {
		goto O
	}
	if h != 4 {
		goto e
	}
O:
	aw = *(*int32)(unsafe.Add(a, _consts[24]))
	if h&-129 != 67 {
		goto P
	}
	if uint32(x) < uint32(aw) {
		goto e
	}
P:
	if x < 1 {
		goto Q
	}
	if !(uint32(x) < uint32(aw)) {
	}
Q:
	aT = 0
	U = *(*int32)(unsafe.Add(a, _consts[68]))
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	if V != 16 {
		goto R
	}
	i = U << 4
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71]))) = h
	bz = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))) = G
	*(*int32)(unsafe.Add(a, _consts[68])) = (U + 1) & 15
	Fn1998(m, bz, aV)
	a = m.M
	goto m
e:
	goto m
R:
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = V + 1
	W = (U + V) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[70]))) = aW
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[71]))) = h
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[72]))) = G
	goto e
v:
	y = base.I32_trunc_sat_f64_s(H)
	if y != 0 {
		goto S
	}
	if j != 4 {
		goto f
	}
S:
	ax = *(*int32)(unsafe.Add(a, _consts[24]))
	if j&-129 != 67 {
		goto T
	}
	if uint32(y) < uint32(ax) {
		goto f
	}
T:
	if y < 1 {
		goto U
	}
	if !(uint32(y) < uint32(ax)) {
	}
U:
	aY = 0
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	if Y != 16 {
		goto V
	}
	k = X << 4
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71]))) = j
	bA = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[72]))) = H
	*(*int32)(unsafe.Add(a, _consts[68])) = (X + 1) & 15
	Fn1998(m, bA, a0)
	a = m.M
	goto n
f:
	goto n
V:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = Y + 1
	Z = (X + Y) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[70]))) = a1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[71]))) = j
	*(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[72]))) = H
	goto f
w:
	z = base.I32_trunc_sat_f64_s(I)
	if z != 0 {
		goto W
	}
	if l != 4 {
		goto g
	}
W:
	ay = *(*int32)(unsafe.Add(a, _consts[24]))
	if l&-129 != 67 {
		goto X
	}
	if uint32(z) < uint32(ay) {
		goto g
	}
X:
	if z < 1 {
		goto Y
	}
	if !(uint32(z) < uint32(ay)) {
	}
Y:
	a3 = 0
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
	ab = *(*int32)(unsafe.Add(a, _consts[69]))
	if ab != 16 {
		goto Z
	}
	n = aa << 4
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71]))) = l
	bB = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[72]))) = I
	*(*int32)(unsafe.Add(a, _consts[68])) = (aa + 1) & 15
	Fn1998(m, bB, a5)
	a = m.M
	goto o
g:
	goto o
Z:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = ab + 1
	ac = (aa + ab) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[70]))) = a6
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[71]))) = l
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[72]))) = I
	goto g
x:
	A = base.I32_trunc_sat_f64_s(J)
	if A != 0 {
		goto aa
	}
	if o != 4 {
		goto h
	}
aa:
	az = *(*int32)(unsafe.Add(a, _consts[24]))
	if o&-129 != 67 {
		goto ab
	}
	if uint32(A) < uint32(az) {
		goto h
	}
ab:
	if A < 1 {
		goto ac
	}
	if !(uint32(A) < uint32(az)) {
	}
ac:
	a8 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[68]))
	ae = *(*int32)(unsafe.Add(a, _consts[69]))
	if ae != 16 {
		goto ad
	}
	p = ad << 4
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71]))) = o
	bC = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))) = J
	*(*int32)(unsafe.Add(a, _consts[68])) = (ad + 1) & 15
	Fn1998(m, bC, ba)
	a = m.M
	goto p
h:
	goto p
ad:
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = ae + 1
	af = (ad + ae) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[70]))) = bb
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[71]))) = o
	*(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[72]))) = J
	goto h
y:
	B = base.I32_trunc_sat_f64_s(K)
	if B != 0 {
		goto ae
	}
	if q != 4 {
		goto i
	}
ae:
	aA = *(*int32)(unsafe.Add(a, _consts[24]))
	if q&-129 != 67 {
		goto af
	}
	if uint32(B) < uint32(aA) {
		goto i
	}
af:
	if B < 1 {
		goto ag
	}
	if !(uint32(B) < uint32(aA)) {
	}
ag:
	be = 0
	ag = *(*int32)(unsafe.Add(a, _consts[68]))
	ah = *(*int32)(unsafe.Add(a, _consts[69]))
	if ah != 16 {
		goto ah
	}
	r = ag << 4
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71]))) = q
	bD = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[72]))) = K
	*(*int32)(unsafe.Add(a, _consts[68])) = (ag + 1) & 15
	Fn1998(m, bD, bg)
	a = m.M
	goto a
i:
	goto a
ah:
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = ah + 1
	ai = (ag + ah) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[70]))) = bh
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[71]))) = q
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[72]))) = K
	goto i
z:
	ak = base.I32_trunc_sat_f64_s(L)
	if ak != 0 {
		goto ai
	}
aj:
	goto b
ai:
	bj = *(*int32)(unsafe.Add(a, _consts[24]))
	if ak < 1 {
		goto ak
	}
	if !(uint32(ak) < uint32(bj)) {
	}
ak:
	bk = 0
	al = *(*int32)(unsafe.Add(a, _consts[68]))
	am = *(*int32)(unsafe.Add(a, _consts[69]))
	if am == 16 {
		s = al << 4
		bl = 0
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70]))) = bl
		bm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71])))
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71]))) = aj
		bE = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
		*(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[72]))) = L
		*(*int32)(unsafe.Add(a, _consts[68])) = (al + 1) & 15
		Fn1998(m, bE, bm)
		a = m.M
		goto b
	}
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = am + 1
	an = (al + am) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[70]))) = bn
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[71]))) = aj
	*(*float64)(unsafe.Add(a, uint32(an)+uint32(_consts[72]))) = L
	goto aj
C:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	aG = int64(uint64(u)>>43) & 255
	goto D
E:
	C = base.I32_trunc_sat_f64_s(N)
	if C != 0 {
		goto al
	}
	if c != 4 {
		goto j
	}
al:
	aE = *(*int32)(unsafe.Add(a, _consts[24]))
	if c&-129 != 67 {
		goto am
	}
	if uint32(C) < uint32(aE) {
		goto j
	}
am:
	if C < 1 {
		goto an
	}
	if !(uint32(C) < uint32(aE)) {
	}
an:
	bq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[68]))
	as = *(*int32)(unsafe.Add(a, _consts[69]))
	if as != 16 {
		goto ao
	}
	t = ar << 4
	br = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70]))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71]))) = c
	bF = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[72]))) = N
	*(*int32)(unsafe.Add(a, _consts[68])) = (ar + 1) & 15
	Fn1998(m, bF, bs)
	a = m.M
	goto r
j:
	goto r
ao:
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = as + 1
	at = (ar + as) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70]))) = bt
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[71]))) = c
	*(*float64)(unsafe.Add(a, uint32(at)+uint32(_consts[72]))) = N
	goto j
}

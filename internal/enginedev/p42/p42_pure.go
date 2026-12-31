package p42

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p41"
	"math"
	"unsafe"
)

func Fn82(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cg, b, ch, ci, g, cj, c, e, ck, cl, cm, l, cn, co, cp, cq int32
	var cr, cs, k, ct, cu, cv, n, cw, cx, cy, cz, cA, o, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, p, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, q, cV, cW, cX, cY, cZ, c0, c1, r, c2, c3, c4, s, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, t, dg, dh, di, dj, dk int32
	var dl, f, dm, dn, do, dp, dq, dr, ds, dt, u, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, v, dG, dH, dI, h, dJ, dK, dL, dM int32
	var dN, dO, dP, w, dQ, dR, x, dS, dT, dU, dV, y, dW, dX, dY, dZ int32
	var z, d0, d1, d2, A, d3, d4, d5, B, d, C int32
	var i, D, E, d6, d7, F, G, d8, d9, H, I, ea, eb, J, K, ec int64
	var ed, L, N, ee, ef, O, P, eg, eh, Q, R, ei, ej, S, T, ek int64
	var el, U, V, em, en, W, X, eo, ep, Y, Z, eq, er, aa, ab, es int64
	var et, ac, ad, eu, ev, ae, af, ew, ex, ag, ah, ey, ez, ai, aj, eA int64
	var eB, ak, al, eC, eD, am, an, eE, eF, ao, ap, eG, eH, aq, ar, eI int64
	var eJ, as, at, eK, eL, au, av, eM, eN, aw, ax, eO, eP, ay, az, eQ int64
	var eR, aA, aB, eS, eT, aC, aD, eU, eV, aE, aF, eW, eX, aG, aH, eY int64
	var eZ, aI, aJ, e0, e1, aK, aL, e2, e3, aM, aN, e4, e5, aO, aP, e6 int64
	var e7, aQ, aR, e8, e9, aS, aT, fa, fb, aU, aV, fc, fd, aW, aX, fe int64
	var ff, aY, aZ, fg, fh, a0, a1, fi, fj, a2, a3, fk, fl, a4, a5, fm int64
	var fn, a6, a7, fo, fp, a8, a9, fq, fr, ba, bb, fs, ft, bc, bd, fu int64
	var fv, be, bf, fw, fx, bg, bh, fy, fz, bi, bj, fA, fB, j, bk, fC int64
	var bl, fD, fE, fF, bm, fG, fH, fI, bn, fJ, fK, fL, bo, fM, fN, fO int64
	var bp, fP, fQ, fR, fS, bq, br, fT, fU, bs, bt, fV, fW, bu, bv, fX int64
	var fY, bw, bx, fZ, f0, by, bz, f1, f2, bA, bB, f3, f4, bC, bD, f5 int64
	var f6, bE, bF, f7, f8, bG, bH, f9, ga, bI, bJ, gb, gc, bK, bL, gd int64
	var ge, bM, bN, gf, gg, bO, bP, gh, gi, bQ, bR, gj, gk, bS, bT, gl int64
	var gm, bU, bV, gn, gp, bW, bX, gq, gr, bY, bZ, gs, gt, gu, b0, b1 int64
	var gv, gw, b2, b3, gx, gy, b4, b5, gz, gA, b6, b7, gB, gC, b8, b9 int64
	var gD, gE, ca, cb, gF, gG, cc, cd, gH, gI, gJ, gK, gL, gM, ce, cf int64
	var gN, gO, gP, gQ int64
	var gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 float64
	cg = m.G0
	b = cg - 5872
	m.G0 = b
	if 33030144 <= uint32(b+3824) {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ch-(b+3824)) < 131073 {
		goto h
	}
	Fn1428(m, b+3824)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto i
	}
h:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = i
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g|128 == 195 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	d = cj
a:
	C = d + l1
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(C)+1168)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gQ
	g5 = *(*float64)(unsafe.Add(a, uint32(C)+1160))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g5
d:
	m.G0 = b + 5872
	return
i:
	return
m:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gR = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = c + base.I32_trunc_sat_f64_u(gR)
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ck + -3 {
	case 0:
		goto n
	case 1:
		goto o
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
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	default:
		d = c
		goto a
	}
b:
	B = c + l1
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(B)+1136)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gP
	g4 = *(*float64)(unsafe.Add(a, uint32(B)+1128))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g4
	goto d
C:
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ce
	cf = 4684515744505921536
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cf
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ce
	d5 = Fn3789(m, b+208, b+192)
	a = m.M
	if d5 == 0 {
		d = c
		goto a
	}
	goto b
D:
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1168)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gM
	g3 = *(*float64)(unsafe.Add(a, uint32(f)+1160))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g3
	goto d
j:
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1168)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	g2 = *(*float64)(unsafe.Add(a, uint32(f)+1160))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g2
	goto d
E:
	gK = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1152)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	g1 = *(*float64)(unsafe.Add(a, uint32(f)+1144))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g1
	goto d
F:
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1136)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gJ
	g0 = *(*float64)(unsafe.Add(a, uint32(f)+1128))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g0
	goto d
G:
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cc
	cd = 4684514095238479872
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = cd
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	d4 = Fn3789(m, b+240, b+224)
	a = m.M
	if d4 == 0 {
		goto C
	}
	goto b
B:
	if g != 195 {
		goto H
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	A = d1
I:
	if A != 99 {
		d = c
		goto a
	}
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ca
	cb = 4684545431319871488
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cb
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ca
	d3 = Fn3789(m, b+2512, b+2496)
	a = m.M
	if d3 == 0 {
		d = c
		goto a
	}
	goto b
y:
	if g != 195 {
		goto J
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	z = dY
K:
	if z != 99 {
		d = c
		goto a
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b8
	b9 = 4684544606686150656
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = b9
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = b8
	d0 = Fn3789(m, b+2480, b+2464)
	a = m.M
	if d0 == 0 {
		d = c
		goto a
	}
	goto b
A:
	if g != 195 {
		goto L
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	y = dU
M:
	switch y&65535 + -99 {
	case 0:
		goto N
	default:
		d = c
		goto a
	case 3:
		goto O
	}
z:
	if g != 195 {
		goto P
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	x = dQ
Q:
	switch x&65535 + -102 {
	case 0:
		goto R
	default:
		d = c
		goto a
	case 13:
		goto S
	}
c:
	w = c + l1
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1152)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gu
	gZ = *(*float64)(unsafe.Add(a, uint32(w)+1144))
	*(*float64)(unsafe.Add(a, uint32(l0))) = gZ
	goto d
u:
	if g != 195 {
		goto T
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	h = dH
U:
	switch base.I32_rotl(h+-98, int32(31)) {
	case 0:
		goto k
	default:
	case 3:
		goto f
	case 7:
		goto e
	case 8:
		goto V
	case 9:
		goto W
	}
l:
	if h != 109 {
		d = c
		goto a
	}
g:
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bW
	bX = 4684540208639639552
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bX
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bW
	dO = Fn3789(m, b+2160, b+2144)
	a = m.M
	if dO != 0 {
		goto c
	}
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bY
	bZ = 4684540758395453440
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bZ
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bY
	dP = Fn3789(m, b+2128, b+2112)
	a = m.M
	if dP == 0 {
		d = c
		goto a
	}
	goto c
x:
	if g != 195 {
		goto X
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	v = dE
Y:
	if v != 112 {
		d = c
		goto a
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bK
	bL = 4684536635226849280
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bL
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bK
	dG = Fn3789(m, b+2096, b+2080)
	a = m.M
	if dG == 0 {
		d = c
		goto a
	}
	goto b
t:
	if g != 195 {
		goto Z
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	u = ds
aa:
	switch u&65535 + -97 {
	case 0:
		goto ab
	default:
		d = c
		goto a
	case 3:
		goto ac
	case 12:
		goto ad
	case 15:
		goto ae
	case 19:
		goto af
	}
r:
	if g != 195 {
		goto ag
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	t = de
ah:
	switch t&65535 + -100 {
	case 0:
		goto ai
	default:
		d = c
		goto a
	case 2:
		goto aj
	case 5:
		goto ak
	case 7:
		goto al
	case 9:
		goto am
	}
s:
	if g != 195 {
		goto an
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	s = c3
ao:
	switch s&65535 + -97 {
	case 0:
		goto ap
	default:
		d = c
		goto a
	case 3:
		goto aq
	case 5:
		goto ar
	case 10:
		goto as
	case 12:
		goto at
	case 15:
		goto au
	case 19:
		goto av
	}
n:
	if g != 195 {
		goto aw
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	r = c0
ax:
	if r != 99 {
		d = c
		goto a
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aO
	aP = 4684525365232664576
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aP
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aO
	c2 = Fn3789(m, b+1072, b+1056)
	a = m.M
	if c2 == 0 {
		d = c
		goto a
	}
	goto b
o:
	if g != 195 {
		goto ay
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	q = cT
az:
	switch q&65535 + -98 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
		d = c
		goto a
	case 14:
		goto aD
	}
v:
	if g != 195 {
		goto aE
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	p = cK
aF:
	switch p&65535 + -98 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
		d = c
		goto a
	case 14:
		goto aI
	case 17:
		goto aJ
	case 18:
		goto aK
	}
p:
	if g != 195 {
		goto aL
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	o = cz
aM:
	switch o&65535 + -99 {
	case 0:
		goto aN
	default:
		d = c
		goto a
	case 3:
		goto aO
	case 6:
		goto aP
	case 8:
		goto aQ
	case 13:
		goto aR
	case 15:
		goto aS
	case 20:
		goto aT
	}
q:
	if g != 195 {
		goto aU
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	k = cr
aV:
	switch k + -99 {
	case 0:
		goto G
	default:
		n = 0
	case 16:
		goto aW
	case 17:
		goto aX
	}
aY:
	if k != 114 {
		goto aZ
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = S
	T = 4684516294261735424
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = T
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	cw = Fn3789(m, b+176, b+160)
	a = m.M
	if cw != 0 {
		goto c
	}
aZ:
	if n == 0 {
		d = c
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = U
	V = 4684516844017549312
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = V
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	cx = Fn3789(m, b+144, b+128)
	a = m.M
	if cx == 0 {
		d = c
		goto a
	}
	goto c
w:
	if g != 195 {
		goto a0
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	l = cl
a1:
	switch l&65535 + -98 {
	case 0:
		goto a2
	default:
		d = c
		goto a
	case 14:
		goto a3
	case 20:
		goto a4
	}
a0:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	l = cm
	goto a1
a3:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = H
	I = 4684512995726852096
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = I
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	cp = Fn3789(m, b+112, b+96)
	a = m.M
	if cp != 0 {
		goto c
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = J
	K = 4684513545482665984
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = K
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	cq = Fn3789(m, b+80, b+64)
	a = m.M
	if cq == 0 {
		d = c
		goto a
	}
	goto c
a4:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = F
	G = 4684512445971038208
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = G
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	co = Fn3789(m, b+48, b+32)
	a = m.M
	if co == 0 {
		d = c
		goto a
	}
	goto b
a2:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = D
	E = 4684511896215224320
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = E
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	cn = Fn3789(m, b+16, b)
	a = m.M
	if cn == 0 {
		d = c
		goto a
	}
	goto b
aU:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	k = cs
	goto aV
aX:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = W
	X = 4684515194750107648
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = X
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	cy = Fn3789(m, b+368, b+352)
	a = m.M
	if cy == 0 {
		d = c
		goto a
	}
	goto b
aW:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = L
	N = 4684514644994293760
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = N
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	ct = Fn3789(m, b+336, b+320)
	a = m.M
	if ct != 0 {
		goto b
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = O
	P = 4681661687198121984
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = P
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	cu = Fn3789(m, b+304, b+288)
	a = m.M
	if cu != 0 {
		goto b
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = Q
	R = 4684358789221056512
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = R
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	cv = Fn3789(m, b+272, b+256)
	a = m.M
	if cv != 0 {
		goto b
	}
	n = 1
	goto aY
aL:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	o = cA
	goto aM
aT:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ao
	ap = 4684520142552432640
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ap
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	cJ = Fn3789(m, b+656, b+640)
	a = m.M
	if cJ == 0 {
		d = c
		goto a
	}
	goto c
aO:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = am
	an = 4684519592796618752
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = an
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = am
	cI = Fn3789(m, b+624, b+608)
	a = m.M
	if cI == 0 {
		d = c
		goto a
	}
	goto b
aS:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ak
	al = 4681660587686494208
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = al
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	cH = Fn3789(m, b+592, b+576)
	a = m.M
	if cH == 0 {
		d = c
		goto a
	}
	goto b
aR:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ag
	ah = 4684518493284990976
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ah
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	cF = Fn3789(m, b+560, b+544)
	a = m.M
	if cF != 0 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ai
	aj = 4684519043040804864
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aj
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ai
	cG = Fn3789(m, b+528, b+512)
	a = m.M
	if cG == 0 {
		d = c
		goto a
	}
	goto b
aQ:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ae
	af = 4683945922604826624
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = af
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	cE = Fn3789(m, b+496, b+480)
	a = m.M
	if cE == 0 {
		d = c
		goto a
	}
	goto b
aP:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ac
	ad = 4676659459047555072
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ad
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	cD = Fn3789(m, b+464, b+448)
	a = m.M
	if cD == 0 {
		d = c
		goto a
	}
	goto b
aN:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = Y
	Z = 4684517393773363200
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = Z
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	cB = Fn3789(m, b+432, b+416)
	a = m.M
	if cB != 0 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aa
	ab = 4684517943529177088
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ab
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	cC = Fn3789(m, b+400, b+384)
	a = m.M
	if cC == 0 {
		d = c
		goto a
	}
	goto b
aE:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	p = cL
	goto aF
aI:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ay
	az = 4684520692308246528
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = az
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	cQ = Fn3789(m, b+784, b+768)
	a = m.M
	if cQ != 0 {
		goto b
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aA
	aB = 4684522891331502080
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = aB
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	cR = Fn3789(m, b+752, b+736)
	a = m.M
	if cR != 0 {
		goto c
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aC
	aD = 4684523441087315968
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aD
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aC
	cS = Fn3789(m, b+720, b+704)
	a = m.M
	if cS == 0 {
		d = c
		goto a
	}
	goto c
aJ:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aw
	ax = 4684522341575688192
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ax
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aw
	cP = Fn3789(m, b+880, b+864)
	a = m.M
	if cP == 0 {
		d = c
		goto a
	}
	goto b
aG:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = au
	av = 4684521791819874304
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = av
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = au
	cO = Fn3789(m, b+848, b+832)
	a = m.M
	if cO == 0 {
		d = c
		goto a
	}
	goto b
aK:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = as
	at = 4684521242064060416
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = at
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = as
	cN = Fn3789(m, b+816, b+800)
	a = m.M
	if cN == 0 {
		d = c
		goto a
	}
	goto b
aH:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aq
	ar = 4683264225395605504
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ar
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aq
	cM = Fn3789(m, b+688, b+672)
	a = m.M
	if cM == 0 {
		d = c
		goto a
	}
	goto b
ay:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	q = cU
	goto az
aC:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aK
	aL = 4684524265721036800
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aL
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aK
	cY = Fn3789(m, b+976, b+960)
	a = m.M
	if cY != 0 {
		goto b
	}
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aM
	aN = 4684525090354757632
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aN
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aM
	cZ = Fn3789(m, b+944, b+928)
	a = m.M
	if cZ == 0 {
		d = c
		goto a
	}
	goto c
aA:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aI
	aJ = 4684524815476850688
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aJ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aI
	cX = Fn3789(m, b+1040, b+1024)
	a = m.M
	if cX == 0 {
		d = c
		goto a
	}
	goto b
aD:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aG
	aH = 4684524540598943744
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aH
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aG
	cW = Fn3789(m, b+1008, b+992)
	a = m.M
	if cW == 0 {
		d = c
		goto a
	}
	goto b
aB:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aE
	aF = 4684523990843129856
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aF
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aE
	cV = Fn3789(m, b+912, b+896)
	a = m.M
	if cV == 0 {
		d = c
		goto a
	}
	goto b
aw:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	r = c1
	goto ax
an:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	s = c4
	goto ao
at:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a6
	a7 = 4684528938645454848
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = a7
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a6
	dd = Fn3789(m, b+1360, b+1344)
	a = m.M
	if dd == 0 {
		d = c
		goto a
	}
	goto c
aq:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a0
	a1 = 4684526189866385408
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a1
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a0
	da = Fn3789(m, b+1200, b+1184)
	a = m.M
	if da != 0 {
		goto b
	}
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = a2
	a3 = 4684527839133827072
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = a3
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a2
	db = Fn3789(m, b+1168, b+1152)
	a = m.M
	if db != 0 {
		goto c
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = a4
	a5 = 4684528388889640960
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = a5
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a4
	dc = Fn3789(m, b+1136, b+1120)
	a = m.M
	if dc == 0 {
		d = c
		goto a
	}
	goto c
au:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aY
	aZ = 4684302439250132992
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aZ
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aY
	c9 = Fn3789(m, b+1328, b+1312)
	a = m.M
	if c9 == 0 {
		d = c
		goto a
	}
	goto b
av:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aW
	aX = 4684527289378013184
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aX
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aW
	c8 = Fn3789(m, b+1296, b+1280)
	a = m.M
	if c8 == 0 {
		d = c
		goto a
	}
	goto b
as:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aU
	aV = 4683943723581571072
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aV
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aU
	c7 = Fn3789(m, b+1264, b+1248)
	a = m.M
	if c7 == 0 {
		d = c
		goto a
	}
	goto b
ar:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aS
	aT = 4684526739622199296
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aT
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aS
	c6 = Fn3789(m, b+1232, b+1216)
	a = m.M
	if c6 == 0 {
		d = c
		goto a
	}
	goto b
ap:
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aQ
	aR = 4684525640110571520
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aR
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aQ
	c5 = Fn3789(m, b+1104, b+1088)
	a = m.M
	if c5 == 0 {
		d = c
		goto a
	}
	goto b
ag:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	t = df
	goto ah
am:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bg
	bh = 4684531137668710400
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bh
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bg
	dk = Fn3789(m, b+1744, b+1728)
	a = m.M
	if dk != 0 {
		goto b
	}
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bi
	bj = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bj
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bi
	dl = Fn3789(m, b+1712, b+1696)
	a = m.M
	if dl == 0 {
		d = c
		goto a
	}
	f = c + l1
	gS = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = gS
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = j
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = j
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fC
	Fn2476(m, b+3808, b+1680, b+1664)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto i
	}
	gT = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = gT
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bl
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bl
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fF
	dn = Fn3806(m, b+1648, b+1632)
	a = m.M
	if dn != 0 {
		goto F
	}
	gU = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = gU
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bm
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bm
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fI
	do = Fn3806(m, b+1616, b+1600)
	a = m.M
	if do != 0 {
		goto E
	}
	gV = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = gV
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bn
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bn
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fL
	dp = Fn3806(m, b+1584, b+1568)
	a = m.M
	if dp != 0 {
		goto j
	}
	gW = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = gW
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bo
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bo
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fO
	dq = Fn3806(m, b+1552, b+1536)
	a = m.M
	if dq != 0 {
		goto j
	}
	gX = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = gX
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bp
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bp
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fR
	dr = Fn3806(m, b+1520, b+1504)
	a = m.M
	if dr == 0 {
		goto D
	}
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1184)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fS
	gY = *(*float64)(unsafe.Add(a, uint32(f)+1176))
	*(*float64)(unsafe.Add(a, uint32(l0))) = gY
	goto d
al:
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = be
	bf = 4683945372849012736
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bf
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = be
	dj = Fn3789(m, b+1488, b+1472)
	a = m.M
	if dj == 0 {
		d = c
		goto a
	}
	goto b
ak:
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bc
	bd = 4684530587912896512
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bd
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bc
	di = Fn3789(m, b+1456, b+1440)
	a = m.M
	if di == 0 {
		d = c
		goto a
	}
	goto b
aj:
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ba
	bb = 4684530038157082624
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bb
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ba
	dh = Fn3789(m, b+1424, b+1408)
	a = m.M
	if dh == 0 {
		d = c
		goto a
	}
	goto b
ai:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = a8
	a9 = 4684529488401268736
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = a9
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a8
	dg = Fn3789(m, b+1392, b+1376)
	a = m.M
	if dg == 0 {
		d = c
		goto a
	}
	goto b
Z:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	u = dt
	goto aa
af:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bG
	bH = 4684533336691965952
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bH
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bG
	dC = Fn3789(m, b+2032, b+2016)
	a = m.M
	if dC != 0 {
		goto b
	}
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bI
	bJ = 4684536085471035392
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bJ
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bI
	dD = Fn3789(m, b+2000, b+1984)
	a = m.M
	if dD == 0 {
		d = c
		goto a
	}
	goto c
ad:
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bA
	bB = 4684532237180338176
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bB
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bA
	dz = Fn3789(m, b+1936, b+1920)
	a = m.M
	if dz != 0 {
		goto b
	}
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bC
	bD = 4683876928250183680
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bD
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bC
	dA = Fn3789(m, b+1904, b+1888)
	a = m.M
	if dA != 0 {
		goto c
	}
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bE
	bF = 4684535535715221504
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bF
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bE
	dB = Fn3789(m, b+1872, b+1856)
	a = m.M
	if dB == 0 {
		d = c
		goto a
	}
	goto c
ac:
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bu
	bv = 4684531687424524288
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bv
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bu
	dw = Fn3789(m, b+1840, b+1824)
	a = m.M
	if dw != 0 {
		goto b
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bw
	bx = 4684534436203593728
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bx
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bw
	dx = Fn3789(m, b+1808, b+1792)
	a = m.M
	if dx != 0 {
		goto c
	}
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = by
	bz = 4684534985959407616
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bz
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = by
	dy = Fn3789(m, b+1776, b+1760)
	a = m.M
	if dy == 0 {
		d = c
		goto a
	}
	goto c
ab:
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bs
	bt = 4684533886447779840
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bt
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bs
	dv = Fn3789(m, b+2064, b+2048)
	a = m.M
	if dv == 0 {
		d = c
		goto a
	}
	goto b
ae:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bq
	br = 4684532786936152064
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = br
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bq
	du = Fn3789(m, b+1968, b+1952)
	a = m.M
	if du == 0 {
		d = c
		goto a
	}
	goto b
X:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	v = dF
	goto Y
T:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	h = dI
	goto U
e:
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bU
	bV = 4684539658883825664
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bV
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bU
	dN = Fn3789(m, b+2224, b+2208)
	a = m.M
	if dN != 0 {
		goto c
	}
	goto l
f:
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bS
	bT = 4684539109128011776
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bT
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bS
	dM = Fn3789(m, b+2256, b+2240)
	a = m.M
	if dM != 0 {
		goto b
	}
	switch h + -109 {
	case 0:
		goto g
	default:
		d = c
		goto a
	case 3:
		goto e
	}
k:
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bQ
	bR = 4684538559372197888
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bR
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bQ
	dL = Fn3789(m, b+2288, b+2272)
	a = m.M
	if dL != 0 {
		goto b
	}
	switch h + -104 {
	case 0:
		goto f
	default:
		d = c
		goto a
	case 5:
		goto g
	case 8:
		goto e
	}
W:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bO
	bP = 4684538009616384000
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bP
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bO
	dK = Fn3789(m, b+2320, b+2304)
	a = m.M
	if dK != 0 {
		goto b
	}
	switch h + -98 {
	case 0:
		goto k
	default:
		d = c
		goto a
	case 6:
		goto f
	case 11:
		goto g
	case 14:
		goto e
	}
V:
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bM
	bN = 4684537459860570112
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bN
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bM
	dJ = Fn3789(m, b+2192, b+2176)
	a = m.M
	if dJ == 0 {
		goto l
	}
	goto b
P:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	x = dR
	goto Q
R:
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b2
	b3 = 4684542132784988160
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = b3
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b2
	dT = Fn3789(m, b+2384, b+2368)
	a = m.M
	if dT == 0 {
		d = c
		goto a
	}
	goto b
S:
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = b0
	b1 = 4684541308151267328
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = b1
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b0
	dS = Fn3789(m, b+2352, b+2336)
	a = m.M
	if dS == 0 {
		d = c
		goto a
	}
	goto b
L:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	y = dV
	goto M
O:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b6
	b7 = 4684543782052429824
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = b7
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b6
	dX = Fn3789(m, b+2448, b+2432)
	a = m.M
	if dX == 0 {
		d = c
		goto a
	}
	goto b
N:
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b4
	b5 = 4684542957418708992
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = b5
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b4
	dW = Fn3789(m, b+2416, b+2400)
	a = m.M
	if dW == 0 {
		d = c
		goto a
	}
	goto b
J:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	z = dZ
	goto K
H:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	A = d2
	goto I
}
func Fn402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bP, b, bQ, bR, e, aa, ab, y, v, bS, bT, bU, bV, f, bW, ac int32
	var bX, ad, bY, d, bZ, u, z, b0, A, b1, b2, b3, b4, b5, ae, b6 int32
	var af, B, b7, ag, b8, ah, b9, ai, ca, cb, cc, cd, ce, aj, cf, ak int32
	var cg, ch, al, am, C, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, D, cu, an, cv, cw, ao, ap, E, cx, cy, cz, cA, aq, ar, as int32
	var F, cB, cC, cD, cE, cF, cG, cH, at, cI, cJ, cK, cL, au, cM, av int32
	var cN, cO, cP, aw, cQ, cR, ax, cS, ay, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, az, c2, c3, c4, c5, aA, c6, aB, c7, c8, c9, aC, da, db int32
	var aD, dc, aE, dd, de, df, aF, G, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, aG, aH, H, ds, dt, aI, du, aJ, dv, aK, aL, aM int32
	var I, dw, aN, dx, dy, dz, aO, aP, aQ, J, dA, aR, dB, dC int32
	var c, aS, aT, w, s, dD, dE, dF, dG, aU, r, K, dH, dI, aV, dJ int64
	var dK, dL, dM, aW, dN, aX, dO, dP, dQ, dR, dS, dT, aY, aZ, dU, dV int64
	var a0, a1, dW, dX, dY, dZ, j, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, k, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, L, ey, ez, eA, eB, eC int64
	var N, eD, eE, eF, eG, eH, eI, eJ, a2, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, O, P, l, e9, fa, Q, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, a3, a4, fo, fp, a5, fq, fr, fs, g, a6, a7 int64
	var ft, fu, R, fv, fw, S, fx, fy, fz, fA, fB, fC, fD, fE, fF, n int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, o, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, a8, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, a9, ba, bb, gh, gi, gj, gk, gl, gm int64
	var gn, gp, T, gq, gr, U, gs, gt, gu, gv, gw, gx, gy, gz, gA, p int64
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int64
	var q, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int64
	var g6, bc, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, bd, hi, hj int64
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, be, bf, bg, hv, hw int64
	var hx, hy, hz, hA, bh, bi, hB, hC, hD, bj, hE, hF, bk, hG, hH, hI int64
	var bl, hJ, hK, bm, hL, hM, hN int64
	var hO, hP, bn, V, h, bo, bp, hQ, hR, hS, bq, br, bs, bt, hT, bu float64
	var bv, hU, W, X, i, bw, bx, Y, by, hV, bz, hW, bA, bB, hX, x float64
	var bC, bD, hY, bE, hZ, t, bF, bG, h0, bH, Z, bI, h1, h2, h3, h4 float64
	var bJ, bK, h5, h6, bL, bM, h7, bN, bO float64
	bP = m.G0
	b = bP - 4480
	m.G0 = b
	if 33030144 <= uint32(b+2400) {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bQ-(b+2400)) < 131073 {
		goto o
	}
	Fn1428(m, b+2400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[15]))))
	y = aa * 12
	v = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	if uint32(bS) <= uint32(v) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16]))) = v + ab
	bT = *(*int32)(unsafe.Add(a, _consts[18]))
	bU = 37
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(v)>>4)))) = uint8(bU)
	f = v
H:
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bW+f))) = l1
	ac = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = bX + f + ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+16)) = uint8(ac)
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bY+f)+4)) = 1
	d = e + f
	hO = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = hO
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aS)
	if uint32(base.I32_wrap_i64(aS)) < 3 {
		goto I
	}
	Fn3725(m, f)
	a = m.M
I:
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aT == 0 {
		goto p
	}
	if aT != 7 {
		goto J
	}
	hP = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(hP) == 0 {
		goto p
	}
J:
	w = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = s
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dG
	bZ = 0
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	z = u + 534
	Fn2486(m, b+2320, b+1792)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2376)))
	if aU != 7 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		l = s
		i = float64(0)
		goto c
	}
K:
	r = 0
	K = aU
	A = bZ
	V = bn
	h = float64(0)
q:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dI
	Fn3808(m, b+2304, b+1776, 5512, 1384640)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(aV+-1) {
		goto L
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto f
	}
	l = r
	i = h
c:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fa
	Fn3808(m, b+4464, b+1232, 5512, 1385144)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = Q
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fb
	if 1 < uint64(Q+-1) {
		goto M
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto r
	}
s:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if cH != 7 {
		goto t
	}
	hX = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(hX) != 0 {
		goto t
	}
	R = l
	at = 0
	x = i
N:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fw
	Fn3808(m, b+4464, b+480, 5512, 1385216)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = S
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fx
	if 1 < uint64(S+-1) {
		goto O
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto g
	}
P:
	bl = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bl
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(e+aO)))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(aP)
	aQ = e + aP
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+3600)))
	h7 = *(*float64)(unsafe.Add(a, uint32(aQ)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(J) & 255
	if 1 < uint32((J+-1)&255) {
		goto Q
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto h
	}
b:
	m.G0 = b + 4480
	return
a:
	return
G:
	bV = Fn3698(m, ab, 37)
	a = m.M
	f = bV
	goto H
p:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g
	a6 = 4685636146854625280
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1510(m, b+2064, b+64, b+48, b+32, b+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b))) = fu
	Fn3694(m, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	l = O
	i = W
	goto c
f:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dM
	Fn3808(m, b+4464, b+1744, 46744, 1384712)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aW
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = h
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aX
	if aW != aX {
		goto S
	}
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(hQ, h) != 0 {
		goto u
	}
T:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dV
	Fn3808(m, b+2272, b+1696, 148128, 1384784)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a0
	af = base.B2i32(base.I32_wrap_i64(K) == 7)
	B = base.B2i32(base.I32_trunc_sat_f64_u(V) == 0)
U:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dZ
	Fn3808(m, b+2288, b+1680, 3152, 1384856)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ag = A & 1
	if ag != 0 {
		goto V
	}
	b8 = 0
	ah = Fn3676(m, b8, 6)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = ah + b9
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ai))) = u + 532
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(ah)
V:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = j
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d9
	Fn1380(m, b+2256, b+1664, ca, b+1648, b+1632, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if cc != 7 {
		goto v
	}
	hR = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.I32_trunc_sat_f64_u(hR) != 0 {
		goto v
	}
	if af != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 0
	l = r
	i = h
	goto c
L:
	if aV == 0 {
		goto f
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dK
	b2 = Fn3682(m, b+1760)
	a = m.M
	if b2 != 0 {
		l = r
		i = h
		goto c
	}
	goto f
u:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dT
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aY
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aZ
	ae = 1
	af = ae
	B = ae
	goto U
S:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dR
	b4 = Fn3802(m, b+1728, b+1712)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 1 {
		goto T
	}
	goto u
v:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ef
	Fn3808(m, b+4464, b+1552, 3152, 1384928)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eh
	if ag != 0 {
		goto X
	}
	ce = 0
	aj = Fn3676(m, ce, 6)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = aj + cf
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(aj)
X:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = k
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = k
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = er
	Fn1284(m, b+4464, b+1536, cg, b+1520, b+1504, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 37
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(al)
	am = e + al
	C = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	hS = *(*float64)(unsafe.Add(a, uint32(am)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = base.I64_extend_i32_u(C) & 255
	if 1 < uint32((C+-1)&255) {
		goto Y
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto w
	}
i:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = L
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ey
	if 1 < uint64(L+-1) {
		goto Z
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto x
	}
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = N
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eD
	if 1 < uint64(N+-1) {
		goto aa
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto y
	}
k:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = h
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eM
	Fn400(m, b+4464, cp, b+1328, b+1312, b+1296)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eQ
	cr = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	switch cr {
	case 0:
		goto ab
	default:
	case 7:
		goto ac
	}
ad:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eW
	Fn1560(m, b+4464, b+1280, 148128, b+1264, 1385072, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eY
	D = b + 2288
ae:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e6
	Fn2486(m, b+4464, b+1248)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e8
	W = base.F64_add(h, float64(1))
	X = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	an = 1
	O = 6
	P = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2376)))
	if P != 7 {
		r = O
		K = P
		A = an
		V = X
		h = W
		goto q
	}
	if base.I32_trunc_sat_f64_u(X) != 0 {
		r = O
		K = P
		A = an
		V = X
		h = W
		goto q
	}
	goto R
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(B)
	if B == 0 {
		l = r
		i = h
		goto c
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eb
	l = r
	i = h
	goto c
w:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ex
	goto i
Y:
	if C&255 == 0 {
		goto i
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ev
	ci = Fn3682(m, b+1424)
	a = m.M
	if ci == 0 {
		goto i
	}
	goto w
x:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eC
	Fn3808(m, b+2208, b+1392, 146928, 1385000)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 2
	cl = *(*int32)(unsafe.Add(a, uint32(b)+2216))
	hT = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(base.B2i32(cl == 7) & base.B2i32(base.I32_trunc_sat_f64_u(hT) == 0))
	goto j
Z:
	if L == 0 {
		goto j
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eA
	cj = Fn3682(m, b+1408)
	a = m.M
	if cj == 0 {
		goto j
	}
	goto x
y:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eJ
	Fn398(m, b+4464, cn, b+1360, b+1344)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto k
aa:
	if N == 0 {
		goto k
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eF
	cm = Fn3682(m, b+1376)
	a = m.M
	if cm == 0 {
		goto k
	}
	goto y
ab:
	Fn3696(m, 42, 84208)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	hU = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(hU) != 0 {
		goto ad
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eS
	D = b + 2256
	goto ae
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ff
	ap = e + ao
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	Y = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.I64_extend_i32_u(E) & 255
	if 1 < uint32((E+-1)&255) {
		goto af
	}
	by = float64(0)
	if base.F64_gt(Y, by)|base.F64_lt(Y, by) == 1 {
		goto z
	}
d:
	a4 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a4
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(e+aq)))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(ar)
	as = e + ar
	F = int32(*(*uint8)(unsafe.Add(a, uint32(as)+3600)))
	hW = *(*float64)(unsafe.Add(a, uint32(as)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(F) & 255
	if 1 < uint32((F+-1)&255) {
		goto ag
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto A
	}
	goto b
M:
	if Q == 0 {
		goto s
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fd
	cw = Fn3682(m, b+1216)
	a = m.M
	if cw == 0 {
		goto s
	}
	goto r
z:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if cy != 7 {
		goto l
	}
	hV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if base.I32_trunc_sat_f64_u(hV) == 0 {
		goto d
	}
l:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fl
	Fn398(m, b+4464, ao, b+1184, b+1168)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fn
	Fn3808(m, b+4464, b+1152, 148128, 1366064)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a3
	bz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bz
	if base.I32_wrap_i64(a3) != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(bz) != 0 {
		goto l
	}
	goto d
af:
	if E&255 == 0 {
		goto d
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fh
	cx = Fn3682(m, b+1200)
	a = m.M
	if cx == 0 {
		goto d
	}
	goto z
A:
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = i
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	cD = *(*int32)(unsafe.Add(a, uint32(e+cC)))
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fq
	Fn385(m, b+2208, cD, b+1120, b+1104)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
ag:
	if F&255 == 0 {
		goto b
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fp
	cB = Fn3682(m, b+1136)
	a = m.M
	if cB == 0 {
		goto b
	}
	goto A
t:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gm
	Fn399(m, b+4464, b+1088)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gp
	T = l
	az = 0
	t = i
ah:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gr
	Fn3808(m, b+4464, b+1072, 5512, 1385504)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = U
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gs
	if 1 < uint64(U+-1) {
		goto ai
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto m
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 37
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(aG)
	aH = e + aG
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	h4 = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = base.I64_extend_i32_u(H) & 255
	if 1 < uint32((H+-1)&255) {
		goto ak
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto B
	}
n:
	bj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bj
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(e+aK)))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(aL)
	aM = e + aL
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+3600)))
	h6 = *(*float64)(unsafe.Add(a, uint32(aM)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(I) & 255
	if 1 < uint32((I+-1)&255) {
		goto al
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto C
	}
	goto b
g:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fD
	Fn3808(m, b+4464, b+400, 3152, 1385288)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fF
	if at&1 != 0 {
		goto am
	}
	cL = 0
	au = Fn3676(m, cL, 6)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	av = au + cM
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(av))) = u + 531
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(au)
am:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = n
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fN
	Fn1379(m, b+2368, b+384, cN, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if cP == 7 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4607182418800017408
ao:
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fR
	Fn3808(m, b+2176, b+288, 3152, 1385360)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if R == 6 {
		goto ap
	}
	cR = 0
	ax = Fn3676(m, cR, 6)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = ax + cS
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(ax)
ap:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = o
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f1
	Fn1284(m, b+4464, b+272, cT, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = f3
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = x
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a8
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f6
	Fn400(m, b+4464, cV, b+160, b+144, b+128)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ga
	cX = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	switch cX {
	case 0:
		goto aq
	default:
	case 7:
		goto ar
	}
as:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gg
	Fn1560(m, b+4464, b+112, 148128, b+96, 1385432, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
at:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a9
	bb = 6
au:
	gh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gi
	Fn2486(m, b+4464, b+80)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gk
	R = bb
	at = 1
	x = base.F64_add(x, float64(1))
	goto N
O:
	if S == 0 {
		goto g
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fz
	cJ = Fn3682(m, b+464)
	a = m.M
	if cJ != 0 {
		goto P
	}
	goto g
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 2
	hY = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aw = base.I32_trunc_sat_f64_u(hY)
	if aw != 0 {
		goto av
	}
	bE = float64(0)
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = bE
	if aw == 0 {
		bb = R
		goto au
	}
	goto ao
av:
	bE = float64(1)
	goto aw
aq:
	Fn3696(m, 42, 84208)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(hZ) != 0 {
		goto as
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gc
	goto at
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = t
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gy
	Fn3808(m, b+4464, b+944, 3152, 1385576)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gA
	if az&1 != 0 {
		goto ax
	}
	c5 = 0
	aA = Fn3676(m, c5, 6)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = aA + c6
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aB))) = u + 533
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(aA)
ax:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = p
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gM
	Fn1381(m, b+2352, b+928, c7, b+912, b+896, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if c9 == 7 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4607182418800017408
az:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gQ
	Fn3808(m, b+2144, b+800, 3152, 1385648)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if T == 6 {
		goto aA
	}
	db = 0
	aD = Fn3676(m, db, 6)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = aD + dc
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aE))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(aD)
aA:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = q
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g0
	Fn1284(m, b+4464, b+784, dd, b+768, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = g2
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = e + df
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	Z = *(*float64)(unsafe.Add(a, uint32(aF)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.I64_extend_i32_u(G) & 255
	if 1 < uint32((G+-1)&255) {
		goto aB
	}
	bI = float64(0)
	if base.F64_gt(Z, bI)|base.F64_lt(Z, bI) == 1 {
		goto D
	}
e:
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = t
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hk
	Fn400(m, b+4464, dm, b+576, b+560, b+544)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ho
	do = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	switch do {
	case 0:
		goto aC
	default:
	case 7:
		goto aD
	}
aE:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hu
	Fn1560(m, b+4464, b+528, 148128, b+512, 1385936, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
aF:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = be
	bg = 6
aG:
	hv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hw
	Fn2486(m, b+4464, b+496)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hy
	T = bg
	az = 1
	t = base.F64_add(t, float64(1))
	goto ah
ai:
	if U == 0 {
		goto m
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gu
	c3 = Fn3682(m, b+1056)
	a = m.M
	if c3 != 0 {
		goto aj
	}
	goto m
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 2
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	aC = base.I32_trunc_sat_f64_u(h0)
	if aC != 0 {
		goto aH
	}
	bH = float64(0)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = bH
	if aC == 0 {
		bg = T
		goto aG
	}
	goto az
aH:
	bH = float64(1)
	goto aI
D:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g6
	Fn3808(m, b+2112, b+656, 146928, 1385720)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bc
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = g7
	if base.I32_wrap_i64(bc) != 7 {
		goto aJ
	}
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.I32_trunc_sat_f64_u(h1) == 0 {
		goto e
	}
aJ:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g9
	Fn3808(m, b+4464, b+640, 88760, 1385792)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if dj != 7 {
		goto E
	}
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if base.I32_trunc_sat_f64_u(h2) != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = t
aK:
	he = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hh
	Fn2499(m, b+4464, b+608, b+592)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto e
aB:
	if G&255 == 0 {
		goto e
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g4
	dg = Fn3682(m, b+672)
	a = m.M
	if dg == 0 {
		goto e
	}
	goto D
E:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hb
	Fn3808(m, b+2080, b+624, 88760, 1385864)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hd
	goto aK
aC:
	Fn3696(m, 42, 84208)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(h3) != 0 {
		goto aE
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hq
	goto aF
F:
	Fn3696(m, 42, 88960)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if bh == 0 {
		goto F
	}
	if bh != 7 {
		goto aL
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(h5) == 0 {
		goto F
	}
aL:
	dt = 0
	aI = Fn3676(m, dt, 6)
	a = m.M
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = aI + du
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aJ))) = u + 539
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(aI)
	bi = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bi
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hD
	Fn2492(m, b+4464, b+1024, b+1008)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto n
ak:
	if H&255 == 0 {
		goto n
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hA
	ds = Fn3682(m, b+1040)
	a = m.M
	if ds == 0 {
		goto n
	}
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = t
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bk
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(aN)
	dx = *(*int32)(unsafe.Add(a, uint32(e+aN)))
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bk
	Fn385(m, b+4464, dx, b+976, b+960)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
al:
	if I&255 == 0 {
		goto b
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hF
	dw = Fn3682(m, b+992)
	a = m.M
	if dw == 0 {
		goto b
	}
	goto C
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = x
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bm
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(aR)
	dB = *(*int32)(unsafe.Add(a, uint32(e+aR)))
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	Fn385(m, b+4464, dB, b+432, b+416)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
Q:
	if J&255 == 0 {
		goto b
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hK
	dA = Fn3682(m, b+448)
	a = m.M
	if dA == 0 {
		goto b
	}
	goto h
	goto h
}
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, cz, b, aR, K, L, N, O, P, Q, R, S, T, U, aS, cA int32
	var cB, cC, aT, aU, cD, cE, aV, aj, ak, af, aW, cF, cG, aX, cH, aY int32
	var cI, aZ, a0, a1, cJ, cK, cL, cM, cN, cO, r, g, e, k, n, p int32
	var s, t, x, J, V, cP, cQ, a2, al, c, a3, a4, cR, a5, am, a6 int32
	var d, a7, a8, an, f, a9, cS, ao, ba, h, cT, cU, cV, bb, ap, i int32
	var bc, cW, aq, bd, l, cX, be, bf, cY, ar, ag, cZ, c0, bg, c1, bh int32
	var as, o, bi, c2, at, q, bj, c3, bk, c4, bl, au, ah, bm, c5, av int32
	var bn, bo, v, w, c6, bp, c7, c8, aw, c9, da, db, ax, dc, dd, de int32
	var df, bq, br, dg, bs, dh, y, z, A, B, C, D, E, F, di, bt int32
	var bu, dj, dk, dl, dm, dn, do, dp, dq, bv, bw, ay, bx, by, dr, az int32
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var j, dD, dE, bz, dF, dG, dH, dI, dJ, bA, dK, dL, dM, aA, aB, dN int64
	var dO, bB, dP, dQ, dR, bC, dS, dT, bD, bE, dU, dV, u, bF, dW, dX int64
	var dY, dZ, d0, bG, d1, d2, bH, aC, d3, d4, d5, d6, bI, d7, d8, bJ int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, bK, el, em, en int64
	var eo, ep, eq, bL, bM, bN, bO, bP, bQ, er, es, et, eu, bR, bS, ev int64
	var ew, ex, ey, ez, eA, bT, bU, eB, eC, eD, eE, bV, bW, eF, eG, eH int64
	var bX, bY, eI, eJ, eK, eL, eM, eN, bZ, b0, eO, eP, eQ, aD, eR, eS int64
	var eT, b1, G, eU, eV, eW, eX, eY, eZ, e0, e1, e2, ai, b2, b3, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, b4, b5, fb, fc, fd, fe, ff, b6 int64
	var fg, fh, W, ab, b7, aE, b8, ac, b9, aF, ca, H, cb, cc, aG, cd float64
	var fi, X, ce, aH, cf, fj, fk, cg, ch, aI, ci, fl, Y, cj, aJ, ck float64
	var fm, fn, cl, ad, cm, aK, cn, fo, Z, co, aL, cp, cq, ae, cr, aM float64
	var cs, fp, aa, ct, aN, cu, aO, cv, cw, aP, fq, fr, fs, ft, aQ, cx float64
	var cy float64
	_, _, _, _, _, _ = cC, cE, cF, cM, dk, dm
	I = 0
	cz = m.G0
	b = cz - 3808
	m.G0 = b
	aR = -1
	K = I
	L = I
	N = I
	O = I
	P = I
	Q = I
	R = I
	S = I
	T = I
	U = I
	aS = I
n:
	if aR == 1 {
		a1 = aS
		goto h
	}
	if 33030144 <= uint32(b+1712) {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cA-(b+1712)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = U
	Fn1428(m, b+1712)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = j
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
	cC = 0
	aT = *(*int32)(unsafe.Add(a, _consts[24]))
	aU = aT + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j
	cD = *(*int32)(unsafe.Add(a, _consts[25]))
	if aT < cD {
		aY = aU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = U
	cE = 0
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	aj = *(*int32)(unsafe.Add(a, _consts[25]))
	if aV <= aj {
		aW = aj
		goto o
	}
	ak = aj
p:
	if ak != 0 {
		goto q
	}
	af = 8
r:
	if af < aV {
		ak = af
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = af
	aW = af
o:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[26]))
	aX = Fn1424(m, cG, aW*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = aX
	if aX != 0 {
		goto s
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	m.G0 = b + 3808
	return
k:
	goto t
a:
	dq = int32(m.ExcTag)
	ff = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dq == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
h:
	if a1 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = U
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dE
	Fn3808(m, b+1680, b+824, 146216, 1249352)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bz
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dF
	if base.I32_wrap_i64(bz) != 7 {
		goto x
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.I32_trunc_sat_f64_u(fg) == 0 {
		goto y
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = U
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dH
	Fn3808(m, b+1648, b+808, 161136, 1249424)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dJ
z:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bA
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dK
	if base.I32_wrap_i64(bA) != 7 {
		goto A
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(fh) == 0 {
		goto d
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = U
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dM
	Fn3808(m, b+1440, b+792, 5336, 1249496)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aA
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[19]))
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	r = cO + l1
	W = base.F64_convert_i32_u(l1)
	g = K
	e = L
	k = N
	n = O
	p = P
	s = Q
	t = R
	x = S
	J = T
	V = U
b:
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = V
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dO
	Fn3808(m, b+1424, b+776, 87488, 1249568)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bB
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dP
	if bB != 1 {
		goto B
	}
	a2 = b + 1680
C:
	ab = *(*float64)(unsafe.Add(a, uint32(a2)))
	if base.F64_lt(base.F64_abs(ab), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	c = V
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
E:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 1 {
		a5 = l2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	a4 = b + 1392
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dT
	Fn1524(m, a4, b+744)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a5 = a4
F:
	ac = *(*float64)(unsafe.Add(a, uint32(a5)))
	if base.F64_lt(base.F64_abs(ac), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
	d = J
H:
	if bC != 1 {
		y = g
		z = e
		A = k
		B = n
		C = p
		D = s
		E = t
		F = x
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(H, base.F64_convert_i32_s(a6&a3)) != 0 {
		y = g
		z = e
		A = k
		B = n
		C = p
		D = s
		E = t
		F = x
		goto c
	}
	bD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bD
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = W
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))))
	cb = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = base.I64_extend_i32_u(a7) & 255
	a8 = base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18))
	if a8 == 0 {
		goto I
	}
	f = x
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
J:
	if a7&255 == 1 {
		X = cb
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dV
	Fn1524(m, b+1376, b+728)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	X = fi
K:
	if base.F64_lt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
	h = t
M:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[29]))))
	if cT != 1 {
		goto N
	}
	fj = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	if base.F64_eq(fj, base.F64_convert_i32_s(ba&a9)) != 0 {
		goto O
	}
N:
	cU = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[31]))) = uint8(cU)
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[32]))) = 4607182418800017408
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = W
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bF
	fk = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bF
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	Fn467(m, b+1664, l1, b+712, b+696, b+680, b+664, b+648, b+632, b+616)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = W
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))))
	cg = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = base.I64_extend_i32_u(bb) & 255
	if a8 == 0 {
		goto P
	}
	i = s
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
Q:
	if bb&255 == 1 {
		Y = cg
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d2
	Fn1524(m, b+1296, b+600)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	Y = fl
R:
	if base.F64_lt(base.F64_abs(Y), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
	l = p
T:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 2
	be = 1
	fm = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	bf = base.B2i32(cX != be) | base.F64_ne(fm, base.F64_convert_i32_s(bd&bc))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(bf)
	if bf != be {
		goto U
	}
	cY = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[31]))) = uint8(cY)
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[32]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bH
U:
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ar = base.I32_trunc_sat_f64_u(fn)
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1672)))
	if aC != 0 {
		goto V
	}
	if ar == 0 {
		y = g
		z = e
		A = k
		B = n
		C = l
		D = i
		E = h
		F = f
		goto c
	}
V:
	ag = base.I32_wrap_i64(aC)
	if ag == 6 {
		y = g
		z = e
		A = k
		B = n
		C = l
		D = i
		E = h
		F = f
		goto c
	}
	if ag != 33 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d4
	Fn1897(m, b+1280, b+584)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d6
	cZ = Fn3788(m, b+568, 26696, 8)
	a = m.M
	if cZ != 0 {
		y = g
		z = e
		A = k
		B = n
		C = l
		D = i
		E = h
		F = f
		goto c
	}
W:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d8
	Fn3808(m, b+1264, b+552, 87488, 1249640)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bJ
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d9
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	cl = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cl
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(bg) & 255
	if bJ != 1 {
		goto X
	}
	bh = b + 1648
Y:
	ad = *(*float64)(unsafe.Add(a, uint32(bh)))
	if base.F64_lt(base.F64_abs(ad), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	o = n
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
aa:
	if bg&255 == 1 {
		Z = cl
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ed
	Fn1524(m, b+1232, b+520)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	Z = fo
ab:
	if base.F64_lt(base.F64_abs(Z), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	q = k
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
ad:
	if bj&bi != 0 {
		v = g
		w = e
		cv = float64(94816)
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ef
	Fn3808(m, b+1584, b+504, 87488, 1249712)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = W
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))))
	cq = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = base.I64_extend_i32_u(bk) & 255
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if eg != 1 {
		goto af
	}
	bl = b + 1584
ag:
	ae = *(*float64)(unsafe.Add(a, uint32(bl)))
	if base.F64_lt(base.F64_abs(ae), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	ah = g
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
ai:
	if bk&255 == 1 {
		aa = cq
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ek
	Fn1524(m, b+1200, b+472)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aa = fp
aj:
	if base.F64_lt(base.F64_abs(aa), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	bn = e
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
al:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 195
	if bo&bm != 0 {
		goto am
	}
	aO = float64(94496)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = aO
	v = ah
	w = bn
	cv = aO
ae:
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cv
	if aC != 7 {
		goto ao
	}
	if ar == 0 {
		aD = bK
		aQ = float64(162376)
		goto l
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	el = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = em
	Fn3808(m, b+1616, b+456, 47120, 1249784)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if bp != 33 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	en = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eo
	Fn1897(m, b+1184, b+440)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	c7 = Fn3788(m, b+424, 26696, 8)
	a = m.M
	aP = base.F64_convert_i32_s(c7)
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = aP
	if base.F64_eq(aP, float64(0)) != 0 {
		goto ar
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bN
	bO = 4684822508250071040
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	Fn1711(m, b+1568, b+344, b+328)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if aw < 6 {
		goto e
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.B2i32(aw == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fq) == 0) != 0 {
		goto e
	}
	if aw|128 == 195 {
		goto e
	}
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bP
	bQ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	er = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	Fn1766(m, b+1552, b+312, b+296)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
as:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bR
	bS = 4684823607761698816
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	Fn1711(m, b+1536, b+280, b+264)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eA
	Fn1975(m, b+1520, b+248, b+232)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if ax < 6 {
		goto f
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.B2i32(ax == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fr) == 0) != 0 {
		goto f
	}
	if ax|128 == 195 {
		goto f
	}
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bT
	bU = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	Fn1766(m, b+1504, b+216, b+200)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
at:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bV
	bW = 4684828005808209920
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	Fn1711(m, b+1104, b+184, b+168)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aD = eH
	aQ = fs
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eS
	bq = 0
	br = Fn3676(m, bq, 6)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = br + dg
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(bs))) = cN + 731
	b1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b1
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(br)
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn467(m, b+960, l1, b+152, b+136, b+120, b+104, b+88, b+72, b+56)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	y = v
	z = w
	A = q
	B = o
	C = l
	D = i
	E = h
	F = f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e2
	Fn3808(m, b+944, b+40, 5336, 1250000)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ai
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ai
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if ai != 1 {
		goto au
	}
	if b3 != 1 {
		g = y
		e = z
		k = A
		n = B
		p = C
		s = D
		t = E
		x = F
		J = d
		V = c
		goto b
	}
	if base.F64_ne(cy, cx) != 0 {
		g = y
		e = z
		k = A
		n = B
		p = C
		s = D
		t = E
		x = F
		J = d
		V = c
		goto b
	}
d:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = dl + -1
	goto k
j:
	cI = *(*int32)(unsafe.Add(a, _consts[26]))
	aZ = cI + aY*164 + -164
	a0 = b + 908
	if a0 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	a1 = 0
	goto h
s:
	cH = *(*int32)(unsafe.Add(a, _consts[24]))
	aY = cH
	goto j
q:
	af = ak << 1
	goto r
av:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = dn + -1
	e7 = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e7
	e8 = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = U
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fa
	Fn3808(m, b+928, b+888, 5712, 1250072)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = U
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b4
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fe
	Fn1394(m, b+912, l1, b+872, b+856, b+840)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto k
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 0
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = V
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dR
	Fn1524(m, b+1408, b+760)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	a2 = b + 1408
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = V
	if 9218868437227405311 < base.I64_reinterpret_f64(ab)&9223372036854775807 {
		al = 0
		goto aw
	}
	b7 = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(ab, base.F64_mul(base.F64_trunc(base.F64_mul(ab, float64(2.3283064365386963e-10))), b7)), ab)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto ax
	}
	b8 = aE
ay:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b8))
aw:
	c = al
	a3 = al
	goto E
ax:
	b8 = base.F64_add(aE, b7)
	goto ay
G:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(ac)&9223372036854775807 {
		am = 0
		goto az
	}
	b9 = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(ac, base.F64_mul(base.F64_trunc(base.F64_mul(ac, float64(2.3283064365386963e-10))), b9)), ac)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto aA
	}
	ca = aF
aB:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ca))
az:
	a6 = am
	d = am
	goto H
aA:
	ca = base.F64_add(aF, b9)
	goto aB
I:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		an = 0
		goto aC
	}
	cc = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), cc)), H)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto aD
	}
	cd = aG
aE:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cd))
aC:
	f = an
	a9 = an
	goto J
aD:
	cd = base.F64_add(aG, cc)
	goto aE
L:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(X)&9223372036854775807 {
		ao = 0
		goto aF
	}
	ce = float64(4.294967296e+09)
	aH = base.F64_copysign(base.F64_sub(X, base.F64_mul(base.F64_trunc(base.F64_mul(X, float64(2.3283064365386963e-10))), ce)), X)
	if base.F64_lt(aH, float64(0)) != 0 {
		goto aG
	}
	cf = aH
aH:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cf))
aF:
	ba = ao
	h = ao
	goto M
aG:
	cf = base.F64_add(aH, ce)
	goto aH
P:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		ap = 0
		goto aI
	}
	ch = float64(4.294967296e+09)
	aI = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), ch)), H)
	if base.F64_lt(aI, float64(0)) != 0 {
		goto aJ
	}
	ci = aI
aK:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ci))
aI:
	i = ap
	bc = ap
	goto Q
aJ:
	ci = base.F64_add(aI, ch)
	goto aK
S:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(Y)&9223372036854775807 {
		aq = 0
		goto aL
	}
	cj = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(Y, base.F64_mul(base.F64_trunc(base.F64_mul(Y, float64(2.3283064365386963e-10))), cj)), Y)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto aM
	}
	ck = aJ
aN:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ck))
aL:
	bd = aq
	l = aq
	goto T
aM:
	ck = base.F64_add(aJ, cj)
	goto aN
X:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eb
	Fn1524(m, b+1248, b+536)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bh = b + 1248
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(ad)&9223372036854775807 {
		as = 0
		goto aO
	}
	cm = float64(4.294967296e+09)
	aK = base.F64_copysign(base.F64_sub(ad, base.F64_mul(base.F64_trunc(base.F64_mul(ad, float64(2.3283064365386963e-10))), cm)), ad)
	if base.F64_lt(aK, float64(0)) != 0 {
		goto aP
	}
	cn = aK
aQ:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
aO:
	o = as
	bi = as
	goto aa
aP:
	cn = base.F64_add(aK, cm)
	goto aQ
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(Z)&9223372036854775807 {
		at = 0
		goto aR
	}
	co = float64(4.294967296e+09)
	aL = base.F64_copysign(base.F64_sub(Z, base.F64_mul(base.F64_trunc(base.F64_mul(Z, float64(2.3283064365386963e-10))), co)), Z)
	if base.F64_lt(aL, float64(0)) != 0 {
		goto aS
	}
	cp = aL
aT:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
aR:
	q = at
	bj = at
	goto ad
aS:
	cp = base.F64_add(aL, co)
	goto aT
af:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ei
	Fn1524(m, b+1216, b+488)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bl = b + 1216
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(ae)&9223372036854775807 {
		au = 0
		goto aU
	}
	cr = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(ae, base.F64_mul(base.F64_trunc(base.F64_mul(ae, float64(2.3283064365386963e-10))), cr)), ae)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto aV
	}
	cs = aM
aW:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cs))
aU:
	ah = au
	bm = au
	goto ai
aV:
	cs = base.F64_add(aM, cr)
	goto aW
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(aa)&9223372036854775807 {
		av = 0
		goto aX
	}
	ct = float64(4.294967296e+09)
	aN = base.F64_copysign(base.F64_sub(aa, base.F64_mul(base.F64_trunc(base.F64_mul(aa, float64(2.3283064365386963e-10))), ct)), aa)
	if base.F64_lt(aN, float64(0)) != 0 {
		goto aY
	}
	cu = aN
aZ:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cu))
aX:
	bn = av
	bo = av
	goto al
aY:
	cu = base.F64_add(aN, ct)
	goto aZ
am:
	aO = float64(94680)
	goto an
ap:
	if bp == 6 {
		goto a0
	}
	cw = float64(0)
a1:
	aP = cw
	goto aq
a0:
	cw = float64(1)
	goto a1
ar:
	if ag < 6 {
		goto g
	}
	if base.B2i32(ag == 7)&base.B2i32(ar == 0) != 0 {
		goto g
	}
	if ag|128 == 195 {
		goto g
	}
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bX
	bY = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	Fn1766(m, b+1072, b+408, b+392)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eL
a2:
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bZ
	b0 = 4684838451168673792
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eP
	Fn1711(m, b+1040, b+376, b+360)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aD = eQ
	aQ = ft
	goto l
e:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eu
	goto as
f:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eE
	goto at
g:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eN
	goto a2
au:
	bt = base.I32_wrap_i64(b3)
	bu = base.I32_wrap_i64(ai)
	if bu&-129 != 67 {
		goto a3
	}
	if bt&-129 == 67 {
		goto a4
	}
a3:
	if bu != bt {
		g = y
		e = z
		k = A
		n = B
		p = C
		s = D
		t = E
		x = F
		J = d
		V = c
		goto b
	}
	if base.I32_trunc_sat_f64_u(cy) != base.I32_trunc_sat_f64_u(cx) {
		g = y
		e = z
		k = A
		n = B
		p = C
		s = D
		t = E
		x = F
		J = d
		V = c
		goto b
	}
	goto d
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3784)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3788)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3792)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3796)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3804)) = c
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e6
	dj = Fn3789(m, b+24, b+8)
	a = m.M
	if dj == 0 {
		g = y
		e = z
		k = A
		n = B
		p = C
		s = D
		t = E
		x = F
		J = d
		V = c
		goto b
	}
	goto d
u:
	bv = int32(ff)
	m.G0 = b
	bw = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = b + 908
	by = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if by == 0 {
		goto m
	}
	if bx == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dr == bx {
		goto a5
	}
	az = 0
a6:
	if az != 0 {
		ds = *(*int32)(unsafe.Add(a, uint32(b)+3804))
		dt = *(*int32)(unsafe.Add(a, uint32(b)+3800))
		du = *(*int32)(unsafe.Add(a, uint32(b)+3796))
		dv = *(*int32)(unsafe.Add(a, uint32(b)+3792))
		dw = *(*int32)(unsafe.Add(a, uint32(b)+3788))
		dx = *(*int32)(unsafe.Add(a, uint32(b)+3784))
		dy = *(*int32)(unsafe.Add(a, uint32(b)+3780))
		dz = *(*int32)(unsafe.Add(a, uint32(b)+3776))
		dA = *(*int32)(unsafe.Add(a, uint32(b)+3772))
		dB = *(*int32)(unsafe.Add(a, uint32(b)+3768))
		aR = az
		K = dA
		L = dB
		N = dz
		O = dy
		P = dx
		Q = dw
		R = dv
		S = du
		T = dt
		U = ds
		aS = bw
		goto n
	}
	Fn21(m, ay, bw)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	az = by
	goto a6
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cC, b, aK, aL, cD, cE, cF, t, u, v, h, cG, cH, cI, cJ, aM int32
	var k, aN, cK, cL, w, x, y, cM, c, l, aO, cN, n, aP, cO, cP int32
	var cQ, cR, cS, cT, cU, z, A, B, cV, C, D, E, cW, F, G, H int32
	var cX, I, J, K, cY, L, N, O, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, aQ, aR, df, dg, aS, P, Q, i int32
	var aT, dh, di, aU, dj, aV, dk, aW, aX, aY, dl, dm, dn, do, aZ, dp int32
	var a0, dq, dr, R, S, T, ds, dt, du, U, V, W, dv, dw, dx, X int32
	var Y, Z, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, a1, dI, aa, dJ int32
	var dK, ab, dL, dM, dN, ac, ad, ae, dO, dP, dQ, dR, dS, dT, dU, a2 int32
	var dV, a3, dW, dX, j, dY, af, ag, ah, dZ, d0, d1, d2, d3, ai, aj int32
	var ak, al, d4, d5, d6, am, an, ao, d7, ap, aq, ar, d8, as, at, au int32
	var d9, ea, eb, ec, ed, av, aw, ax, ee, a4, a5, ay, a6, a7, ef, az int32
	var eg int32
	var d, aA, a8, a9, eh, ei, ej, ek, el, em, en, eo, ep, eq, aB, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, ba, eD, eE, eF, eG int64
	var bb, eH, eI, eJ, eK, bc, eL, eM, eN, bd, eO, eP, eQ, be, eR, eS int64
	var eT, bf, eU, eV, eW, bg, eX, eY, eZ, bh, bi, e0, e1, e2, e3, bj int64
	var bk, e4, e5, e6, e7, bl, bm, e8, e9, fa, fb, bn, bo, fc, fd, fe int64
	var ff, bp, bq, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, br int64
	var bs, bt, bu, bv, bw, fs, ft, fu, fv, bx, by, bz, fw, bA, fx, fy int64
	var fz, bB, fA, fB, fC, bC, fD, fE, fF, bD, fG, fH, fI, bE, fJ, fK int64
	var fL, fM, fN, bF, bG, fO, fP, bH, bI, fQ, fR, o, fS, fT, fU, fV int64
	var fW, fX, bJ, f, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, bK, bL int64
	var f8, f9, ga, gb, gc, gd, aC, ge, gf, gg, gh, gi, gj, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, p, bM, gu, gv, gw, gx, gy, gz, gA, gB int64
	var q, bN, gC, gD, gE, gF, r, bO, gG, gH, gI, gJ, gK, gL, aD, gM int64
	var gN, gO, gP, gQ, gR, gS, bP, bQ, gT, gU, gV, gW, bR, bS, gX, gY int64
	var bT, bU, gZ, g0, g1, g2, bV, bW, g3, g4, g5, g6, g7, g8, g9, ha int64
	var hb, hc, hd, he, hf, hg, s, bX, hh, hi, bY, bZ, hj, hk, hl, hm int64
	var b0, g, hn, ho, hp, hq, b1, hr, hs, ht, hu, hv, hw, hx, hy, hz int64
	var hA, hB, hC, hD, hE, b2, b3, hF, hG, hH, hI, b4, b5, hJ, hK, hL int64
	var hM, b6, b7, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, b8, b9, hX int64
	var hY, hZ, h0, ca, cb, h1, h2, h3, h4, h5, h6, aE, h7, h8, h9, ia int64
	var ib, ic, id, aF, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int64
	var ir, is int64
	var it, iu, cc, cd, aG, aH, iv, aI, ce, aJ, cf, iw, e, ix, iy, iz float64
	var iA, iB, iC, iD, iE, iF, cg, ch, iG, iH, iI, iJ, iK, iL, ci, iM float64
	var iN, cj, ck, iO, cl, cm, cn, co, cp, cq, cr, cs, iP, iQ, iR, ct float64
	var cu, cv, cw, cx, iS, iT, iU, iV, iW, iX, cy, cz, cA, cB, iY float64
	_, _, _, _, _, _, _ = cG, de, dg, dh, ds, dZ, d1
	cC = m.G0
	b = cC - 5008
	m.G0 = b
	aK = -1
	aL = 0
ac:
	if aK == 1 {
		aY = aL
		goto u
	}
	if 33030144 <= uint32(b+2896) {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cD-(b+2896)) < 131073 {
		goto v
	}
	Fn1428(m, b+2896)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
v:
	d = 0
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
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aA == d {
		goto ad
	}
	if aA != 7 {
		goto w
	}
	it = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(it) != 0 {
		goto w
	}
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cF == 0 {
		goto ae
	}
	a8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a8
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ei
	t = b + 192
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto x
	}
	if u&2147483519 == 67 {
		goto x
	}
	iu = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iu) != 0) != 0 {
		v = t
		goto af
	}
x:
	v = b + 176
af:
	ej = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
a:
	m.G0 = b + 5008
	return
ag:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = is
	goto a
b:
	ee = int32(m.ExcTag)
	iq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ee == 0 {
		goto ah
	}
	m.ExcPending = 1
ai:
	return
y:
	ed = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ed == 0 {
		goto ag
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = in
	av = b + 224
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if aw < 6 {
		goto z
	}
	if aw&2147483519 == 67 {
		goto z
	}
	iY = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.B2i32(aw != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iY) != 0) != 0 {
		ax = av
		goto aj
	}
z:
	ax = b + 208
aj:
	io = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ip
	goto a
c:
	h5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h6
	Fn3808(m, b+2864, b+288, 85752, 1464488)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aE
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = h7
	if 1 < uint64(aE+-1) {
		goto ak
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto g
	}
A:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aF
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ie
	if 1 < uint64(aF+-1) {
		goto al
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) != 1 {
		goto h
	}
B:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ij
	goto y
i:
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d8 == 0 {
		goto am
	}
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ca
	cb = 4680740296454045696
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cb
	h1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h2
	as = b + 1872
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if at < 6 {
		goto C
	}
	if at&2147483519 == 67 {
		goto C
	}
	iX = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.B2i32(at != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iX) != 0) != 0 {
		au = as
		goto an
	}
C:
	au = b + 1856
an:
	h3 = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h4
	goto a
j:
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d7 == 0 {
		goto ao
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = b8
	b9 = 4680741395965673472
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b9
	hX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hY
	ap = b + 1808
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq < 6 {
		goto D
	}
	if aq&2147483519 == 67 {
		goto D
	}
	iW = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(aq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iW) != 0) != 0 {
		ar = ap
		goto ap
	}
D:
	ar = b + 1792
ap:
	hZ = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h0
	goto a
E:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b6
	b7 = 4680760637419159552
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b7
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b6
	Fn1711(m, b+2800, b+1040, b+1024)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d6 == 0 {
		goto aq
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hS
	am = b + 1008
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if an < 6 {
		goto F
	}
	if an&2147483519 == 67 {
		goto F
	}
	iV = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.B2i32(an != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iV) != 0) != 0 {
		ao = am
		goto ar
	}
F:
	ao = b + 992
ar:
	hT = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hU
	goto a
d:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hM
	goto E
G:
	al = *(*int32)(unsafe.Add(a, uint32(b)+2840))
	if al < 6 {
		goto d
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.B2i32(al == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iU) == 0) != 0 {
		goto d
	}
	if al|128 == 195 {
		goto d
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b4
	b5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b5
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b4
	Fn1766(m, b+2816, b+1072, b+1056)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
	goto E
k:
	d3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d3 == 0 {
		goto as
	}
	b2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b2
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	hF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hG
	ai = b + 160
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj < 6 {
		goto H
	}
	if aj&2147483519 == 67 {
		goto H
	}
	iT = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(aj != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iT) != 0) != 0 {
		ak = ai
		goto at
	}
H:
	ak = b + 144
at:
	hH = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hI
	goto a
au:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = d2 + -1
	goto k
av:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hE
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = d0 + -1
	goto a
aw:
	hf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hg
	Fn3808(m, b+2128, b+624, 85752, 1465424)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = s
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = s
	if 1 < uint64(s+-1) {
		goto ax
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) != 1 {
		goto l
	}
I:
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bY
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hk
	dQ = Fn3806(m, b+592, b+576)
	a = m.M
	if dQ != 0 {
		goto ay
	}
	j = b + 2848
m:
	ht = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hu
	dY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dY == 0 {
		goto az
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hy
	af = b + 464
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ag < 6 {
		goto J
	}
	if ag&2147483519 == 67 {
		goto J
	}
	iS = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.B2i32(ag != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iS) != 0) != 0 {
		ah = af
		goto aA
	}
J:
	ah = b + 448
aA:
	hz = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hA
	goto a
aB:
	gw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gx
	Fn3808(m, b+2864, b+944, 87680, 1465136)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gB
	Fn3808(m, b+2224, b+928, 85752, 1465208)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = q
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bN
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l5))) = bN
	if 1 < uint64(q+-1) {
		goto aC
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) != 1 {
		goto n
	}
K:
	dN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dN == 0 {
		goto aD
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ha
	ac = b + 688
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad < 6 {
		goto L
	}
	if ad&2147483519 == 67 {
		goto L
	}
	iR = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(ad != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iR) != 0) != 0 {
		ae = ac
		goto aE
	}
L:
	ae = b + 672
aE:
	hb = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hc
	goto a
aF:
	gq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gr
	Fn3808(m, b+2864, b+1120, 87648, 1464992)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gt
	Fn3808(m, b+2272, b+1104, 85752, 1465064)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = p
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = p
	if 1 < uint64(p+-1) {
		goto aG
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) != 1 {
		goto o
	}
	goto G
aH:
	gc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gd
	Fn3808(m, b+2864, b+1216, 85752, 1464920)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aC
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ge
	if 1 < uint64(aC+-1) {
		goto aI
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto p
	}
M:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dx == 0 {
		goto aJ
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gk
	X = b + 1184
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y < 6 {
		goto N
	}
	if Y&2147483519 == 67 {
		goto N
	}
	iO = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iO) != 0) != 0 {
		Z = X
		goto aK
	}
N:
	Z = b + 1168
aK:
	gl = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gm
	goto a
aL:
	du = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if du == 0 {
		goto aM
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bK
	bL = 4680757338884276224
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bL
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f9
	U = b + 1280
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if V < 6 {
		goto O
	}
	if V&2147483519 == 67 {
		goto O
	}
	iN = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.B2i32(V != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iN) != 0) != 0 {
		W = U
		goto aN
	}
O:
	W = b + 1264
aN:
	ga = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gb
	goto a
u:
	if aY != 0 {
		goto au
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fR
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = o
	fS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fV
	Fn2465(m, b+2032, b+128, b+112, b+96)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fX
	dm = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	if dm == 6 {
		goto aO
	}
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[19]))
	aZ = Fn3676(m, dn, 6)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = aZ + dp
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(a0))) = do + 1370
	ci = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = ci
	bJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bJ
aO:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f1
	Fn715(m, b+2832, b+80, l2, b+64, b+48, b+32)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dr == 0 {
		goto av
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f5
	R = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S < 6 {
		goto P
	}
	if S&2147483519 == 67 {
		goto P
	}
	iM = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.B2i32(S != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iM) != 0) != 0 {
		T = R
		goto aP
	}
P:
	T = b
aP:
	f6 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f7
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = dt + -1
	goto a
w:
	h = base.I32_wrap_i64(aA)
	cG = base.B2i32(h != 33)
	if h != 33 {
		goto aQ
	}
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = em
	Fn1897(m, b+2688, b+1936)
	a = m.M
	en = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eo
	cH = Fn3788(m, b+1920, 26696, 8)
	a = m.M
	cd = base.F64_convert_i32_s(cH)
aR:
	if base.F64_eq(cd, float64(0)) != 0 {
		goto aS
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eq
	Fn3808(m, b+2672, b+336, 87336, 1464416)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = cJ + l2
	aH = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aH
	if aB != 1 {
		goto aT
	}
	if k != 1 {
		goto c
	}
	if base.F64_ne(aG, aH) != 0 {
		goto c
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 0
	goto y
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aQ:
	if h == 6 {
		goto aU
	}
	cc = float64(0)
aV:
	cd = cc
	goto aR
aU:
	cc = float64(1)
	goto aV
aS:
	if h&-129 != 67 {
		goto aW
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL == 0 {
		goto aX
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ey
	w = b + 368
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x < 6 {
		goto R
	}
	if x&2147483519 == 67 {
		goto R
	}
	iv = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iv) != 0) != 0 {
		y = w
		goto aY
	}
R:
	y = b + 352
aY:
	ez = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eA
	goto a
aT:
	aN = base.I32_wrap_i64(aB)
	if aN&-129 != 67 {
		goto aZ
	}
	if k&127 == 67 {
		goto a0
	}
aZ:
	if aN != k {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aG) == base.I32_trunc_sat_f64_u(aH) {
		goto Q
	}
	goto c
a0:
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eu
	cK = Fn3789(m, b+320, b+304)
	a = m.M
	if cK == 0 {
		goto c
	}
	goto Q
aW:
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	c = cM + l2
	aI = *(*float64)(unsafe.Add(a, uint32(c)+24))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aI
	ce = *(*float64)(unsafe.Add(a, uint32(l5)))
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ba != 1 {
		goto a1
	}
	if l != 1 {
		goto e
	}
	if base.F64_eq(ce, aI) != 0 {
		goto i
	}
e:
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aJ
	cf = *(*float64)(unsafe.Add(a, uint32(l5)))
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bb != 1 {
		goto a2
	}
	if n != 1 {
		goto f
	}
	if base.F64_eq(cf, aJ) != 0 {
		goto j
	}
f:
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bc
	iw = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = iw
	eL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bc
	cP = Fn3806(m, b+1776, b+1760)
	a = m.M
	if cP != 0 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	e = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = e
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bd
	ix = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ix
	eO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bd
	cQ = Fn3806(m, b+1712, b+1696)
	a = m.M
	if cQ != 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = e
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = be
	iy = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = iy
	eR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = be
	cR = Fn3806(m, b+1648, b+1632)
	a = m.M
	if cR != 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bf
	iz = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = iz
	eU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bf
	cS = Fn3806(m, b+1584, b+1568)
	a = m.M
	if cS != 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bg
	iA = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iA
	eX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bg
	cT = Fn3806(m, b+1520, b+1504)
	a = m.M
	if cT == 0 {
		goto a7
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cU == 0 {
		goto a8
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bh
	bi = 4680746893523812352
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bi
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e1
	z = b + 1488
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A < 6 {
		goto S
	}
	if A&2147483519 == 67 {
		goto S
	}
	iB = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iB) != 0) != 0 {
		B = z
		goto a9
	}
S:
	B = b + 1472
a9:
	e2 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
	goto a
aX:
	eB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eC
	goto a
a1:
	aO = base.I32_wrap_i64(ba)
	if aO&-129 != 67 {
		goto ba
	}
	if l&127 == 67 {
		goto bb
	}
ba:
	if aO != l {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ce) != base.I32_trunc_sat_f64_u(aI) {
		goto e
	}
	goto i
bb:
	eD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eG
	cN = Fn3789(m, b+1904, b+1888)
	a = m.M
	if cN != 0 {
		goto i
	}
	goto e
a2:
	aP = base.I32_wrap_i64(bb)
	if aP&-129 != 67 {
		goto bc
	}
	if n&127 == 67 {
		goto bd
	}
bc:
	if aP != n {
		goto f
	}
	if base.I32_trunc_sat_f64_u(cf) != base.I32_trunc_sat_f64_u(aJ) {
		goto f
	}
	goto j
bd:
	eH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eK
	cO = Fn3789(m, b+1840, b+1824)
	a = m.M
	if cO != 0 {
		goto j
	}
	goto f
a7:
	if h != 33 {
		goto be
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fl
	Fn1897(m, b+2464, b+1456)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fn
	cZ = Fn3788(m, b+1440, 26712, 6)
	a = m.M
	ch = base.F64_convert_i32_s(cZ)
bf:
	if base.F64_eq(ch, float64(0)) != 0 {
		goto k
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fp
	Fn3808(m, b+2448, b+1424, 87488, 1464632)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if c1 != 1 {
		goto bg
	}
	fq = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fq
	fr = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fr
	Fn3808(m, b+2880, b+1408, 84800, 1464704)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bs
	Fn3808(m, b+2848, b+1392, 84816, 1464776)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bu
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bv
	bw = 4680749092547067904
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bu
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bv
	Fn2465(m, b+2432, b+1376, b+1360, b+1344)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
bg:
	fu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fv
	Fn3808(m, b+2400, b+1328, 87336, 1464848)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = e
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bz
	iG = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = by
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bz
	c6 = Fn3806(m, b+1312, b+1296)
	a = m.M
	if c6 != 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bA
	iH = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = iH
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bA
	c7 = Fn3806(m, b+1248, b+1232)
	a = m.M
	if c7 != 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bB
	iI = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = iI
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bB
	c8 = Fn3806(m, b+1152, b+1136)
	a = m.M
	if c8 != 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = e
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bC
	iJ = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = iJ
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bC
	c9 = Fn3806(m, b+976, b+960)
	a = m.M
	if c9 != 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = e
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bD
	iK = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = iK
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bD
	da = Fn3806(m, b+656, b+640)
	a = m.M
	if da != 0 {
		goto aw
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bE
	iL = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = iL
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bE
	db = Fn3806(m, b+432, b+416)
	a = m.M
	if db == 0 {
		goto k
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fN
	Fn3808(m, b+2064, b+400, 87744, 1465568)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bF
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fP
	Fn3808(m, b+2048, b+384, 87760, 1465640)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bI
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(l5))) = bI
	de = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aR
	df = *(*int32)(unsafe.Add(a, _consts[25]))
	if aQ < df {
		aV = aR
		goto T
	}
	dg = 0
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	if aS <= P {
		aT = P
		goto bh
	}
	Q = P
bi:
	if Q != 0 {
		goto bj
	}
	i = 8
bk:
	if i < aS {
		Q = i
		goto bi
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = i
	aT = i
bh:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[26]))
	aU = Fn1424(m, di, aT*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = aU
	if aU != 0 {
		goto bl
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680746893523812352
	goto a
a6:
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cY == 0 {
		goto bm
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bp
	bq = 4680745794012184576
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bq
	fg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fh
	L = b + 1552
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N < 6 {
		goto U
	}
	if N&2147483519 == 67 {
		goto U
	}
	iF = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.B2i32(N != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iF) != 0) != 0 {
		O = L
		goto bn
	}
U:
	O = b + 1536
bn:
	fi = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fj
	goto a
a5:
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cX == 0 {
		goto bo
	}
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bn
	bo = 4680744694500556800
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bo
	fc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fd
	I = b + 1616
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J < 6 {
		goto V
	}
	if J&2147483519 == 67 {
		goto V
	}
	iE = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iE) != 0) != 0 {
		K = I
		goto bp
	}
V:
	K = b + 1600
bp:
	fe = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
	goto a
a4:
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cW == 0 {
		goto bq
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bl
	bm = 4680743594988929024
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bm
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e9
	F = b + 1680
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if G < 6 {
		goto W
	}
	if G&2147483519 == 67 {
		goto W
	}
	iD = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iD) != 0) != 0 {
		H = F
		goto br
	}
W:
	H = b + 1664
br:
	fa = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fb
	goto a
a3:
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cV == 0 {
		goto bs
	}
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bj
	bk = 4680742495477301248
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bk
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e5
	C = b + 1744
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto X
	}
	if D&2147483519 == 67 {
		goto X
	}
	iC = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iC) != 0) != 0 {
		E = C
		goto bt
	}
X:
	E = b + 1728
bt:
	e6 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e7
	goto a
bs:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680742495477301248
	goto a
bq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680743594988929024
	goto a
bo:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680744694500556800
	goto a
bm:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680745794012184576
	goto a
be:
	if 2 < uint32(h&-5) {
		goto bu
	}
	cg = float64(0)
bv:
	ch = cg
	goto bf
bu:
	cg = float64(1)
	goto bv
T:
	dk = *(*int32)(unsafe.Add(a, _consts[26]))
	aW = dk + aV*164 + -164
	aX = b + 1956
	if aX == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	aY = 0
	goto u
bl:
	dj = *(*int32)(unsafe.Add(a, _consts[24]))
	aV = dj
	goto T
bj:
	i = Q << 1
	goto bk
bw:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680757338884276224
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 4680758438395904000
	goto M
aI:
	if aC == 0 {
		goto p
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gg
	dw = Fn3682(m, b+1200)
	a = m.M
	if dw != 0 {
		goto M
	}
	goto p
aJ:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gp
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 4680758438395904000
	goto d
aG:
	if p == 0 {
		goto o
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gv
	dA = Fn3682(m, b+1088)
	a = m.M
	if dA != 0 {
		goto G
	}
	goto o
n:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gF
	Fn3808(m, b+2208, b+896, 85752, 1465280)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = r
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = r
	if 1 < uint64(r+-1) {
		goto bx
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto q
	}
Y:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aD
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gM
	if 1 < uint64(aD+-1) {
		goto by
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) != 1 {
		goto r
	}
Z:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gS
	a1 = 0
	dI = Fn3788(m, b+832, a1, a1)
	a = m.M
	if dI != 0 {
		goto bz
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aa < 6 {
		goto s
	}
	iP = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(aa == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iP) == 0) != 0 {
		goto s
	}
	if aa|128 == 195 {
		goto s
	}
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bP
	bQ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bQ
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bP
	Fn1766(m, b+2784, b+816, b+800)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
bA:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bR
	bS = 4680762836442415104
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bS
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gY
	Fn1711(m, b+2752, b+784, b+768)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	if ab < 6 {
		goto t
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iQ) == 0) != 0 {
		goto t
	}
	if ab|128 == 195 {
		goto t
	}
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bT
	bU = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bU
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	Fn1766(m, b+2736, b+752, b+736)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
bB:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bV
	bW = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bW
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bV
	Fn1711(m, b+2800, b+720, b+704)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
bC:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(l5))) = g6
	goto K
aC:
	if q == 0 {
		goto n
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gD
	dD = Fn3682(m, b+912)
	a = m.M
	if dD != 0 {
		goto K
	}
	goto n
q:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gJ
	Fn3808(m, b+2816, b+864, 368, 1465352)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gL
	goto Y
bx:
	if r == 0 {
		goto q
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gH
	dF = Fn3682(m, b+880)
	a = m.M
	if dF != 0 {
		goto Y
	}
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	goto Z
by:
	if aD == 0 {
		goto r
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gO
	dH = Fn3682(m, b+848)
	a = m.M
	if dH != 0 {
		goto Z
	}
	goto r
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4680763935954042880
	goto bC
s:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gW
	goto bA
t:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = g2
	goto bB
aD:
	hd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = he
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 0
	goto I
ax:
	if s == 0 {
		goto l
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hi
	dP = Fn3682(m, b+608)
	a = m.M
	if dP != 0 {
		goto I
	}
	goto l
ay:
	hl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hm
	Fn3808(m, b+2816, b+560, 87728, 1465496)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	if dS == 6 {
		goto bD
	}
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[19]))
	a2 = Fn3676(m, dT, 6)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = a2 + dV
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(a3))) = dU + 1370
	cv = base.F64_convert_i32_u(a2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cv
	b0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b0
bD:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hq
	Fn715(m, b+2800, b+544, l2, b+528, b+512, b+496)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(b1+-1) {
		goto bE
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		j = b + 2800
		goto m
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4680765585221484544
	j = b + 2800
	goto m
bE:
	if b1 == 0 {
		goto aa
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hs
	dX = Fn3682(m, b+480)
	a = m.M
	if dX == 0 {
		goto aa
	}
	j = b + 2800
	goto m
az:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hC
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aq:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hW
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680741395965673472
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680740296454045696
	goto a
g:
	ia = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ib
	Fn3808(m, b+2832, b+256, 368, 1464560)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = id
	goto A
ak:
	if aE == 0 {
		goto g
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h9
	ea = Fn3682(m, b+272)
	a = m.M
	if ea != 0 {
		goto A
	}
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	goto B
al:
	if aF == 0 {
		goto h
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ih
	ec = Fn3682(m, b+240)
	a = m.M
	if ec != 0 {
		goto B
	}
	goto h
ah:
	a4 = int32(iq)
	m.G0 = b
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = b + 1956
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if a7 == 0 {
		goto ab
	}
	if a6 == 0 {
		goto ab
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ef == a6 {
		goto bF
	}
	az = 0
bG:
	if az != 0 {
		goto bH
	}
	Fn21(m, ay, a5)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	aK = az
	aL = a5
	goto ac
ab:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	az = a7
	goto bG
}
func Fn1059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, f, s, t, n, j, aq, ar, as, at, c, au, k int32
	var u, v, av, w, aw, x, o, ax, ay, y, az, d, aA, aB, aC, aD int32
	var aE, aF, aG, z, aH, A, aI, aJ, B, aK, aL, aM, aN, i, C, aO int32
	var D, aP, E, aQ, F, G, g, aR, aS, H, aT, aU, aV, aW, l, aX int32
	var I, aY, aZ, a0, a1, J, a2, K, a3, L, a4, N, a5, O, a6, P int32
	var Q, h, a7, a8, R, a9, ba int32
	var e, S, T, U, V, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, W int64
	var bl, bm, bn, bo, bp, p, bq, br, bs, bt, bu, bv, X, bw, bx, by int64
	var bz, bA, bB, bC, Y, bD, bE, bF, bG, bH, bI, bJ, q, bK, bL, bM int64
	var r, bN, bO, bP, Z, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, aa, b3, b4, ab, b5, b6, b7, b8, b9, ca, cb, cc, cd, ac int64
	var ce, cf, cg, ch, ci, ad int64
	var cj, ck, cl, cm, ae, af, ag, ah, ai, aj, cn, co, ak, cp, al, cq float64
	var am, cr float64
	an = m.G0
	b = an - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+656)) < 131073 {
		goto c
	}
	Fn1428(m, b+656)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[15]))))
	n = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	if uint32(aq) <= uint32(j) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))) = j + t
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	as = 37
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(j)>>4)))) = uint8(as)
	c = j
e:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(au+c))) = l1
	k = c + 32
	u = 0
f:
	v = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	w = av + k
	*(*uint8)(unsafe.Add(a, uint32(w+-16))) = uint8(v)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(w+-24))) = S
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aw + k
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(x+-8))) = S
	o = u + 2
	if 4 != o {
		k = k + 32
		u = o
		goto f
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ay + c + o<<4
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(ax)
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(az+c)+4)) = 5
	d = f + c
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cj
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto g
	}
	Fn3725(m, c)
	a = m.M
g:
	ck = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = ck
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto h
	}
	Fn3725(m, c)
	a = m.M
h:
	cl = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cl
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto i
	}
	Fn3725(m, c)
	a = m.M
i:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bc
	Fn3808(m, b+624, b+464, 80, 1258352)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	Fn3808(m, b+608, b+448, 376, 1258424)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	Fn1780(m, b+640, b+432, b+416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	Fn3808(m, b+560, b+400, 84000, 1681568)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cm
	W = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	Fn2465(m, b+560, b+384, b+368, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	bq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
	if 1 < uint64(p+-1) {
		goto j
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+624))
	af = float64(0)
	z = base.F64_gt(ae, af) | base.F64_lt(ae, af) ^ 1
k:
	if z == 0 {
		goto b
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+648)))
	if bt == 0 {
		goto b
	}
l:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	Fn3808(m, b+560, b+320, 3120, 1258496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	A = base.I32_wrap_i64(X)
	if A != 33 {
		goto m
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	Fn1897(m, b+544, b+304)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	aI = Fn3788(m, b+288, 26696, 8)
	a = m.M
	ah = base.F64_convert_i32_s(aI)
n:
	if base.F64_eq(ah, float64(0)) != 0 {
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn3808(m, b+560, b+272, 3128, 1258568)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	bD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bD
	B = base.I32_wrap_i64(Y)
	if B != 33 {
		goto o
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	Fn1897(m, b+528, b+256)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	aK = Fn3788(m, b+240, 26696, 8)
	a = m.M
	aj = base.F64_convert_i32_s(aK)
p:
	if base.F64_eq(aj, float64(0)) != 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bJ
	Fn3808(m, b+560, b+224, 3120, 1258640)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	bK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bK
	cn = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = cn
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto q
	}
	Fn3725(m, c)
	a = m.M
q:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	Fn3808(m, b+560, b+208, 3128, 1258712)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bN
	co = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = co
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto r
	}
	Fn3725(m, c)
	a = m.M
r:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	aN = 0
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	C = Fn3676(m, aN, 6)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + aO
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = i + 286
	aP = 0
	E = Fn3676(m, aP, 6)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + aQ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F))) = i + 287
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	ak = base.F64_convert_i32_u(E)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ak
	G = 3
	Fn1512(m, b+576, G)
	a = m.M
	cp = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = f + base.I32_trunc_sat_f64_u(cp)
	aR = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aR)
	aS = 1542
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(aS)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = ak
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	if H != 0 {
		goto s
	}
	aT = Fn3776(m, 168136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aT)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	Fn2021(m, b+560, b+192, 1067768, b+176)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
t:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	Fn1779(m, b+560, b+160, b+144, b+128)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	Fn3808(m, b+560, b+112, 3104, 1258928)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	al = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = al
	Fn1512(m, b+560, 2)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b4
	cq = *(*float64)(unsafe.Add(a, uint32(b)+576))
	l = f + base.I32_trunc_sat_f64_u(cq)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = al
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aX)
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	if I != 0 {
		goto u
	}
	aY = Fn3776(m, 168176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(aY)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	Fn2021(m, b+560, b+96, 1067840, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
v:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	Fn1779(m, b+560, b+64, b+48, b+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 0
	J = Fn3676(m, a1, 6)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + a2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(K))) = i + 288
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	am = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = am
	a3 = 0
	L = Fn3676(m, a3, 6)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + a4
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(N))) = i + 289
	a5 = 0
	O = Fn3676(m, a5, 6)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	P = O + a6
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(P))) = i + 290
	Q = 3
	Fn1512(m, b+592, Q)
	a = m.M
	cr = *(*float64)(unsafe.Add(a, uint32(b)+592))
	h = f + base.I32_trunc_sat_f64_u(cr)
	a7 = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(a7)
	a8 = 1542
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(a8)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = am
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(O)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	if R != 0 {
		goto w
	}
	a9 = Fn3776(m, 168216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(a9)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ce = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	Fn2021(m, b+560, b+16, 1067912, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
x:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
y:
	m.G0 = b + 2704
	return
a:
	return
d:
	at = Fn3698(m, t, 37)
	a = m.M
	c = at
	goto e
b:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto y
j:
	if p != 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aF != 0 {
		goto l
	}
	goto b
z:
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	aG = Fn3682(m, b+336)
	a = m.M
	z = base.B2i32(aG == 0)
	goto k
m:
	if A == 6 {
		goto A
	}
	ag = float64(0)
B:
	ah = ag
	goto n
A:
	ag = float64(1)
	goto B
o:
	if B == 6 {
		goto C
	}
	ai = float64(0)
D:
	aj = ai
	goto p
C:
	ai = float64(1)
	goto D
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(H)
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(I)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(R)
	goto x
}
func Fn1242(m *base.Module, l0 int32) {
	a := m.M
	var fP, b, fQ, fR, fS, e, aO, aP, az, C, fT, fU, fV, fW, c, fX int32
	var D, aQ, aR, fY, aS, fZ, aT, aU, f0, d, A, f1, f2, f3, f4, f int32
	var aV, f5, aW, aX, aY, aZ, f6, a0, E, f7, f8, a1, f9, ga, gb, gc int32
	var a2, a3, aA, F, gd, ge, gf, gg, p, gh, G, a4, a5, gi, a6, gj int32
	var a7, a8, gk, H, a9, k, ba, gl, bb, bc, gm, bd, gn, be, I, gp int32
	var gq, bf, gr, gs, gt, gu, bg, bh, aB, J, gv, gw, gx, gy, q, gz int32
	var K, bi, bj, gA, bk, gB, bl, bm, gC, L, bn, bo, gD, bp, bq, br int32
	var bs, gE, bt, N, gF, gG, bu, gH, gI, gJ, gK, bv, bw, aC, O, gL int32
	var gM, gN, gO, r, gP, P, bx, by, gQ, bz, gR, bA, bB, gS, Q, bC int32
	var bD, gT, bE, bF, gU, bG, gV, bH, R, gW, gX, bI, gY, gZ, g0, g1 int32
	var bJ, bK, aD, S, g2, g3, g4, g5, s, g6, T, bL, bM, g7, bN, g8 int32
	var bO, bP, g9, U, bQ, bR, ha, bS, bT, hb, bU, hc, bV, V, hd, he int32
	var bW, hf, hg, hh, hi, bX, bY, aE, W, hj, hk, hl, hm, t, hn, X int32
	var bZ, b0, ho, b1, hp, b2, b3, hq, Y, b4, b5, hr, b6, b7, hs, b8 int32
	var ht, b9, Z, hu, hv, ca, hw, hx, hy, hz, cb, cc, aF, aa, hA, hB int32
	var hC, hD, u, hE, ab, cd, ce, hF, cf, hG, cg, ch, hH, ac, ci, cj int32
	var hI, ck, cl, hJ, cm, hK, cn, ad, hL, hM, co, hN, hO, hP, hQ, cp int32
	var cq, aG, ae, hR, hS, hT, hU, v, hV, af, cr, cs, hW, ct, hX, cu int32
	var cv, hY, ag, cw, cx, hZ, cy, cz, h0, cA, h1, cB, ah, h2, h3, cC int32
	var h4, h5, h6, h7, cD, cE, aH, ai, h8, h9, ia, ib, w, ic, aj, cF int32
	var cG, id, cH, ie, cI, cJ, ig, ak, cK, cL, ih, cM, ii, cN, ij, cO int32
	var al, ik, il, cP, im, in, io, ip, cQ, cR, aI, am, iq, ir, is, it int32
	var x, iu, an, cS, cT, iv, cU, iw, cV, cW, ix, ao, cX, cY, iy, cZ int32
	var c0, iz, c1, iA, c2, ap, iB, iC, c3, iD, iE, iF, iG, c4, c5, aJ int32
	var aq, iH, iI, iJ, iK, y, iL, ar, c6, c7, iM, c8, iN, c9, da, iO int32
	var as, db, dc, iP, dd, iQ, iR, iS, iT, iU, iV, de, df, iW, dg, iX int32
	var iY, iZ, i0, B, aK, i1, i, dh, i2, di, aL, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, dj, dk, jb, jc, jd, je, dl, dm, jf, dn, jg, do, dp int32
	var jh, dq, ji, dr, jj, ds, jk, dt, du, jl, dv, jm, dw, jn, jo, jp int32
	var dx, dy, aM, at, jq, jr, js, jt, g, dz, ju, au, dA, dB, jv, dC int32
	var dD, dE, jw, dF, jx, dG, jy, dH, jz, dI, jA, dJ, jB, jC, jD, jE int32
	var jF, jG, jH, dK, jI, dL, dM, dN, jJ, dO, dP, dQ, jK, dR, dS, dT int32
	var jL, dU, jM, dV, jN, dW, jO, dX, jP, dY, jQ, dZ, jR, d0, jS, jT int32
	var jU, jV, d1, jW, d2, jX, d3, jY, d4, jZ, j0, j1, j2 int32
	var h, d5, d6, j3, d7, d8, j4, j5, j6, d9, ea, j7, j8, eb, j9, ka int64
	var kb, ec, ed, kc, kd, ee, ke, kf, kg, ef, eg, kh, ki, eh, kj, kk int64
	var kl, ei, ej, km, kn, ek, ko, kp, kq, el, em, kr, ks, en, kt, ku int64
	var kv, eo, ep, kw, kx, eq, ky, kz, kA, er, es, kB, kC, et, kD, kE int64
	var kF, eu, ev, kG, kH, ew, kI, kJ, kK, ex, ey, kL, kM, ez, kN, kO int64
	var kP, eA, eB, av, kQ, kR, l, kS, kT, eC, aw, kU, kV, eD, eE, n int64
	var eF, ax, kW, kX, eG, eH, o, eI, eJ, kY, kZ, k0, k1, k2, eK, k3 int64
	var eL, k4, k5, eM, eN, k6, k7, k8, k9, eO, z, eP, eQ, eR, eS, la int64
	var lb, lc, ld, le, lf, eT, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int64
	var eU, eV, lq, lr, ls, lt, eW, eX, eY, lu, lv, lw, eZ, e0, e1, lx int64
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, e2, lI, e3, lJ, e4, lK int64
	var e5, lL, lM, lN, e6, e7, lO, lP, e8, e9, lQ, lR, fa, fb, lS, lT int64
	var lU, lV, lW, lX, lY, lZ, l1, l2, l3, l4, fc, l5, ay, fd, l6, fe int64
	var l7, ff, l8, fg, l9, fh, ma, fi, mb, j, mc, md, me, mf, mg, mh int64
	var aN, mi, mj, mk, fj, ml, mm, mn, mo, mp, fk, mq, fl int64
	var mr, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA float64
	var fB, fC, fD, fE, fF, fG, ms, mt, mu, fH, fI, fJ, mv, mw, fK, fL float64
	var fM, fN, fO, mx, my, mz float64
	fP = m.G0
	b = fP - 6432
	m.G0 = b
	if 33030144 <= uint32(b+2336) {
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(fQ-(b+2336)) < 131073 {
		goto e
	}
	Fn1428(m, b+2336)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = h
	fS = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[15]))))
	az = aO * 12
	C = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[16])))
	fT = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[17])))
	if uint32(fT) <= uint32(C) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[16]))) = C + aP
	fU = *(*int32)(unsafe.Add(a, _consts[18]))
	fV = 37
	*(*uint8)(unsafe.Add(a, uint32(fU+int32(uint32(C)>>4)))) = uint8(fV)
	c = C
w:
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fX+c))) = fS
	D = c + 32
	aQ = 0
x:
	aR = 0
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = fY + D
	*(*uint8)(unsafe.Add(a, uint32(aS+-16))) = uint8(aR)
	d5 = 0
	*(*int64)(unsafe.Add(a, uint32(aS+-24))) = d5
	fZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = fZ + D
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(aT+-8))) = d5
	aU = aQ + 2
	if 22 != aU {
		D = D + 32
		aQ = aU
		goto x
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f0+c)+4)) = 22
	d = e + c
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4679893122744844288
	Fn3725(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4679894222256472064
	Fn3725(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4679895871523913728
	Fn3725(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4679896421279727616
	Fn3725(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4679896971035541504
	Fn3725(m, c)
	a = m.M
	f1 = Fn1831(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(f1)
	d6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d6
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j3
	Fn3808(m, b+4384, b+1456, 84000, 1052216)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	mr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(d7)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = mr
	if uint32(base.I32_wrap_i64(d7)) < 3 {
		goto y
	}
	Fn3725(m, c)
	a = m.M
y:
	f4 = 0
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	aV = Fn3676(m, f4, 6)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = aV + f5
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aW))) = f + 4
	aX = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(aV)
	Fn3725(m, c)
	a = m.M
	aY = 0
	aZ = Fn3676(m, aY, aX)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = aZ + f6
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a0))) = f + 7
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	fm = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fm
	Fn1512(m, b+2304, 2)
	a = m.M
	fn = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	E = e + base.I32_trunc_sat_f64_u(fn)
	f7 = 6
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(f7)
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = fm
	f8 = 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(f8)
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	if a1 != 0 {
		goto z
	}
	f9 = Fn3776(m, 85336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(f9)
	d8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d8
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = j6
	Fn2021(m, b+4384, b+1440, 1052864, b+1424)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
A:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 33030144 <= uint32(b+4384) {
		goto f
	}
	gb = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(gb-(b+4384)) < 131073 {
		goto f
	}
	Fn1428(m, b+4384)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
f:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[15]))))
	aA = a2 * 12
	F = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[16])))
	gd = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[17])))
	if uint32(gd) <= uint32(F) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[16]))) = F + a3
	ge = *(*int32)(unsafe.Add(a, _consts[18]))
	gf = 37
	*(*uint8)(unsafe.Add(a, uint32(ge+int32(uint32(F)>>4)))) = uint8(gf)
	p = F
C:
	gh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gh+p))) = c
	G = p + 32
	a4 = 0
D:
	a5 = 0
	gi = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = gi + G
	*(*uint8)(unsafe.Add(a, uint32(a6+-16))) = uint8(a5)
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(a6+-24))) = ea
	gj = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = gj + G
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(a7+-8))) = ea
	a8 = a4 + 2
	if 2 != a8 {
		G = G + 32
		a4 = a8
		goto D
	}
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gk+p)+4)) = 2
	H = e + p
	*(*uint8)(unsafe.Add(a, uint32(H)+32)) = uint8(d9)
	*(*float64)(unsafe.Add(a, uint32(H)+24)) = fn
	if uint32(base.I32_wrap_i64(d9)) < 3 {
		goto E
	}
	Fn3725(m, p)
	a = m.M
E:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	k = f + 3
	ba = Fn3676(m, a9, 6)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = ba + gl
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(bb))) = k
	bc = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(bc)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(ba)
	Fn3725(m, c)
	a = m.M
	gm = 0
	bd = Fn3676(m, gm, bc)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	be = bd + gn
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(be))) = f + 33
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	fo = base.F64_convert_i32_u(bd)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fo
	Fn1512(m, b+4384, 2)
	a = m.M
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = j8
	fp = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	I = e + base.I32_trunc_sat_f64_u(fp)
	gp = 6
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(gp)
	*(*float64)(unsafe.Add(a, uint32(I)+24)) = fo
	gq = 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(gq)
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	if bf != 0 {
		goto F
	}
	gr = Fn3776(m, 85400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(gr)
	eb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eb
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = kb
	Fn2021(m, b+4384, b+1408, 1052936, b+1392)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
G:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 33030144 <= uint32(b+4384) {
		goto g
	}
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(gt-(b+4384)) < 131073 {
		goto g
	}
	Fn1428(m, b+4384)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
g:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[15]))))
	aB = bg * 12
	J = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[16])))
	gv = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[17])))
	if uint32(gv) <= uint32(J) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[16]))) = J + bh
	gw = *(*int32)(unsafe.Add(a, _consts[18]))
	gx = 37
	*(*uint8)(unsafe.Add(a, uint32(gw+int32(uint32(J)>>4)))) = uint8(gx)
	q = J
I:
	gz = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gz+q))) = c
	K = q + 32
	bi = 0
J:
	bj = 0
	gA = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = gA + K
	*(*uint8)(unsafe.Add(a, uint32(bk+-16))) = uint8(bj)
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(bk+-24))) = ed
	gB = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = gB + K
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(bl+-8))) = ed
	bm = bi + 2
	if 2 != bm {
		K = K + 32
		bi = bm
		goto J
	}
	gC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gC+q)+4)) = 2
	L = e + q
	*(*uint8)(unsafe.Add(a, uint32(L)+32)) = uint8(ec)
	*(*float64)(unsafe.Add(a, uint32(L)+24)) = fp
	if uint32(base.I32_wrap_i64(ec)) < 3 {
		goto K
	}
	Fn3725(m, q)
	a = m.M
K:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	bo = Fn3676(m, bn, 6)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = bo + gD
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bp))) = k
	bq = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(bq)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = base.F64_convert_i32_u(bo)
	Fn3725(m, c)
	a = m.M
	br = 0
	bs = Fn3676(m, br, bq)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = bs + gE
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bt))) = f + 34
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	fq = base.F64_convert_i32_u(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fq
	Fn1512(m, b+4384, 2)
	a = m.M
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kd
	fr = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	N = e + base.I32_trunc_sat_f64_u(fr)
	gF = 6
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(gF)
	*(*float64)(unsafe.Add(a, uint32(N)+24)) = fq
	gG = 1
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(gG)
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	if bu != 0 {
		goto L
	}
	gH = Fn3776(m, 95168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(gH)
	ee = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ee
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kg
	Fn2021(m, b+4384, b+1376, 1057040, b+1360)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
M:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 33030144 <= uint32(b+4384) {
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(gJ-(b+4384)) < 131073 {
		goto h
	}
	Fn1428(m, b+4384)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
h:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[15]))))
	aC = bv * 12
	O = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[16])))
	gL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[17])))
	if uint32(gL) <= uint32(O) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[16]))) = O + bw
	gM = *(*int32)(unsafe.Add(a, _consts[18]))
	gN = 37
	*(*uint8)(unsafe.Add(a, uint32(gM+int32(uint32(O)>>4)))) = uint8(gN)
	r = O
O:
	gP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gP+r))) = c
	P = r + 32
	bx = 0
P:
	by = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = gQ + P
	*(*uint8)(unsafe.Add(a, uint32(bz+-16))) = uint8(by)
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(bz+-24))) = eg
	gR = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = gR + P
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(by)
	*(*int64)(unsafe.Add(a, uint32(bA+-8))) = eg
	bB = bx + 2
	if 2 != bB {
		P = P + 32
		bx = bB
		goto P
	}
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gS+r)+4)) = 2
	Q = e + r
	*(*uint8)(unsafe.Add(a, uint32(Q)+32)) = uint8(ef)
	*(*float64)(unsafe.Add(a, uint32(Q)+24)) = fr
	if uint32(base.I32_wrap_i64(ef)) < 3 {
		goto Q
	}
	Fn3725(m, r)
	a = m.M
Q:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	bD = Fn3676(m, bC, 6)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = bD + gT
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(bE))) = k
	bF = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(bF)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = base.F64_convert_i32_u(bD)
	Fn3725(m, c)
	a = m.M
	gU = 0
	bG = Fn3676(m, gU, bF)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = bG + gV
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bH))) = f + 146
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	fs = base.F64_convert_i32_u(bG)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fs
	Fn1512(m, b+4384, 2)
	a = m.M
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ki
	ft = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	R = e + base.I32_trunc_sat_f64_u(ft)
	gW = 6
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(gW)
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = fs
	gX = 1
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(gX)
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	if bI != 0 {
		goto R
	}
	gY = Fn3776(m, 95224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(gY)
	eh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eh
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kl
	Fn2021(m, b+4384, b+1344, 1057112, b+1328)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
S:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 33030144 <= uint32(b+4384) {
		goto i
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g0-(b+4384)) < 131073 {
		goto i
	}
	Fn1428(m, b+4384)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
i:
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[15]))))
	aD = bJ * 12
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[16])))
	g2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[17])))
	if uint32(g2) <= uint32(S) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[16]))) = S + bK
	g3 = *(*int32)(unsafe.Add(a, _consts[18]))
	g4 = 37
	*(*uint8)(unsafe.Add(a, uint32(g3+int32(uint32(S)>>4)))) = uint8(g4)
	s = S
U:
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g6+s))) = c
	T = s + 32
	bL = 0
V:
	bM = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = g7 + T
	*(*uint8)(unsafe.Add(a, uint32(bN+-16))) = uint8(bM)
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(bN+-24))) = ej
	g8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = g8 + T
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(bM)
	*(*int64)(unsafe.Add(a, uint32(bO+-8))) = ej
	bP = bL + 2
	if 2 != bP {
		T = T + 32
		bL = bP
		goto V
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g9+s)+4)) = 2
	U = e + s
	*(*uint8)(unsafe.Add(a, uint32(U)+32)) = uint8(ei)
	*(*float64)(unsafe.Add(a, uint32(U)+24)) = ft
	if uint32(base.I32_wrap_i64(ei)) < 3 {
		goto W
	}
	Fn3725(m, s)
	a = m.M
W:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(bQ)
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 0
	bR = Fn3676(m, bQ, 6)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = bR + ha
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(bS))) = k
	bT = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(bT)
	fu = base.F64_convert_i32_u(bR)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = fu
	Fn3725(m, c)
	a = m.M
	hb = 0
	bU = Fn3676(m, hb, bT)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = bU + hc
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bV))) = f + 147
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	fv = base.F64_convert_i32_u(bU)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fv
	Fn1512(m, b+4384, 2)
	a = m.M
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kn
	fw = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	V = e + base.I32_trunc_sat_f64_u(fw)
	hd = 6
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(hd)
	*(*float64)(unsafe.Add(a, uint32(V)+24)) = fv
	he = 1
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(he)
	bW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	if bW != 0 {
		goto X
	}
	hf = Fn3776(m, 100088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(hf)
	ek = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ek
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kq
	Fn2021(m, b+4384, b+1312, 1057976, b+1296)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
Y:
	el = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 33030144 <= uint32(b+4384) {
		goto j
	}
	hh = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(hh-(b+4384)) < 131073 {
		goto j
	}
	Fn1428(m, b+4384)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
j:
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX<<1)+uint32(_consts[15]))))
	aE = bX * 12
	W = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[16])))
	hj = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[17])))
	if uint32(hj) <= uint32(W) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[16]))) = W + bY
	hk = *(*int32)(unsafe.Add(a, _consts[18]))
	hl = 37
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(W)>>4)))) = uint8(hl)
	t = W
aa:
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hn+t))) = c
	X = t + 32
	bZ = 0
ab:
	b0 = 0
	ho = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = ho + X
	*(*uint8)(unsafe.Add(a, uint32(b1+-16))) = uint8(b0)
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b1+-24))) = em
	hp = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = hp + X
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b0)
	*(*int64)(unsafe.Add(a, uint32(b2+-8))) = em
	b3 = bZ + 2
	if 2 != b3 {
		X = X + 32
		bZ = b3
		goto ab
	}
	hq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hq+t)+4)) = 2
	Y = e + t
	*(*uint8)(unsafe.Add(a, uint32(Y)+32)) = uint8(el)
	*(*float64)(unsafe.Add(a, uint32(Y)+24)) = fw
	if uint32(base.I32_wrap_i64(el)) < 3 {
		goto ac
	}
	Fn3725(m, t)
	a = m.M
ac:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	b5 = Fn3676(m, b4, 6)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = b5 + hr
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b6))) = k
	b7 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(b7)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_convert_i32_u(b5)
	Fn3725(m, c)
	a = m.M
	hs = 0
	b8 = Fn3676(m, hs, b7)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = b8 + ht
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b9))) = f + 170
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	fx = base.F64_convert_i32_u(b8)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fx
	Fn1512(m, b+4384, 2)
	a = m.M
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ks
	fy = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	Z = e + base.I32_trunc_sat_f64_u(fy)
	hu = 6
	*(*uint8)(unsafe.Add(a, uint32(Z)+16)) = uint8(hu)
	*(*float64)(unsafe.Add(a, uint32(Z)+24)) = fx
	hv = 1
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(hv)
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	if ca != 0 {
		goto ad
	}
	hw = Fn3776(m, 100152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(hw)
	en = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = en
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kv
	Fn2021(m, b+4384, b+1280, 1058048, b+1264)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
ae:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 33030144 <= uint32(b+4384) {
		goto k
	}
	hy = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(hy-(b+4384)) < 131073 {
		goto k
	}
	Fn1428(m, b+4384)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
k:
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb<<1)+uint32(_consts[15]))))
	aF = cb * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[16])))
	hA = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[17])))
	if uint32(hA) <= uint32(aa) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[16]))) = aa + cc
	hB = *(*int32)(unsafe.Add(a, _consts[18]))
	hC = 37
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(aa)>>4)))) = uint8(hC)
	u = aa
ag:
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hE+u))) = c
	ab = u + 32
	cd = 0
ah:
	ce = 0
	hF = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = hF + ab
	*(*uint8)(unsafe.Add(a, uint32(cf+-16))) = uint8(ce)
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(cf+-24))) = ep
	hG = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = hG + ab
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(cg+-8))) = ep
	ch = cd + 2
	if 2 != ch {
		ab = ab + 32
		cd = ch
		goto ah
	}
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hH+u)+4)) = 2
	ac = e + u
	*(*uint8)(unsafe.Add(a, uint32(ac)+32)) = uint8(eo)
	*(*float64)(unsafe.Add(a, uint32(ac)+24)) = fy
	if uint32(base.I32_wrap_i64(eo)) < 3 {
		goto ai
	}
	Fn3725(m, u)
	a = m.M
ai:
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+16)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	cj = Fn3676(m, ci, 6)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = cj + hI
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(ck))) = k
	cl = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(cl)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = base.F64_convert_i32_u(cj)
	Fn3725(m, c)
	a = m.M
	hJ = 0
	cm = Fn3676(m, hJ, cl)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = cm + hK
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cn))) = f + 171
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	fz = base.F64_convert_i32_u(cm)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fz
	Fn1512(m, b+4384, 2)
	a = m.M
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kx
	fA = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	ad = e + base.I32_trunc_sat_f64_u(fA)
	hL = 6
	*(*uint8)(unsafe.Add(a, uint32(ad)+16)) = uint8(hL)
	*(*float64)(unsafe.Add(a, uint32(ad)+24)) = fz
	hM = 1
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(hM)
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	if co != 0 {
		goto aj
	}
	hN = Fn3776(m, 204272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(hN)
	eq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eq
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kA
	Fn2021(m, b+4384, b+1248, 1078568, b+1232)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
ak:
	er = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 33030144 <= uint32(b+4384) {
		goto l
	}
	hP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(hP-(b+4384)) < 131073 {
		goto l
	}
	Fn1428(m, b+4384)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
l:
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<1)+uint32(_consts[15]))))
	aG = cp * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[16])))
	hR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	if uint32(hR) <= uint32(ae) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[16]))) = ae + cq
	hS = *(*int32)(unsafe.Add(a, _consts[18]))
	hT = 37
	*(*uint8)(unsafe.Add(a, uint32(hS+int32(uint32(ae)>>4)))) = uint8(hT)
	v = ae
am:
	hV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hV+v))) = c
	af = v + 32
	cr = 0
an:
	cs = 0
	hW = *(*int32)(unsafe.Add(a, _consts[0]))
	ct = hW + af
	*(*uint8)(unsafe.Add(a, uint32(ct+-16))) = uint8(cs)
	es = 0
	*(*int64)(unsafe.Add(a, uint32(ct+-24))) = es
	hX = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = hX + af
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(cs)
	*(*int64)(unsafe.Add(a, uint32(cu+-8))) = es
	cv = cr + 2
	if 2 != cv {
		af = af + 32
		cr = cv
		goto an
	}
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hY+v)+4)) = 2
	ag = e + v
	*(*uint8)(unsafe.Add(a, uint32(ag)+32)) = uint8(er)
	*(*float64)(unsafe.Add(a, uint32(ag)+24)) = fA
	if uint32(base.I32_wrap_i64(er)) < 3 {
		goto ao
	}
	Fn3725(m, v)
	a = m.M
ao:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(ag)+16)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 0
	cx = Fn3676(m, cw, 6)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = cx + hZ
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(cy))) = k
	cz = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(cz)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = base.F64_convert_i32_u(cx)
	Fn3725(m, c)
	a = m.M
	h0 = 0
	cA = Fn3676(m, h0, cz)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, _consts[0]))
	cB = cA + h1
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cB))) = f + 1367
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	fB = base.F64_convert_i32_u(cA)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fB
	Fn1512(m, b+4384, 2)
	a = m.M
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kC
	fC = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	ah = e + base.I32_trunc_sat_f64_u(fC)
	h2 = 6
	*(*uint8)(unsafe.Add(a, uint32(ah)+16)) = uint8(h2)
	*(*float64)(unsafe.Add(a, uint32(ah)+24)) = fB
	h3 = 1
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(h3)
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	if cC != 0 {
		goto ap
	}
	h4 = Fn3776(m, 204336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(h4)
	et = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = et
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kF
	Fn2021(m, b+4384, b+1216, 1078640, b+1200)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
aq:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 33030144 <= uint32(b+4384) {
		goto m
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h6-(b+4384)) < 131073 {
		goto m
	}
	Fn1428(m, b+4384)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
m:
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[15]))))
	aH = cD * 12
	ai = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[16])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	if uint32(h8) <= uint32(ai) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[16]))) = ai + cE
	h9 = *(*int32)(unsafe.Add(a, _consts[18]))
	ia = 37
	*(*uint8)(unsafe.Add(a, uint32(h9+int32(uint32(ai)>>4)))) = uint8(ia)
	w = ai
as:
	ic = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ic+w))) = c
	aj = w + 32
	cF = 0
at:
	cG = 0
	id = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = id + aj
	*(*uint8)(unsafe.Add(a, uint32(cH+-16))) = uint8(cG)
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(cH+-24))) = ev
	ie = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = ie + aj
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(cI+-8))) = ev
	cJ = cF + 2
	if 2 != cJ {
		aj = aj + 32
		cF = cJ
		goto at
	}
	ig = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ig+w)+4)) = 2
	ak = e + w
	*(*uint8)(unsafe.Add(a, uint32(ak)+32)) = uint8(eu)
	*(*float64)(unsafe.Add(a, uint32(ak)+24)) = fC
	if uint32(base.I32_wrap_i64(eu)) < 3 {
		goto au
	}
	Fn3725(m, w)
	a = m.M
au:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(ak)+16)) = uint8(cK)
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	cL = Fn3676(m, cK, 6)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = cL + ih
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(cM))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(cL)
	ii = 0
	cN = Fn3676(m, ii, 6)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = cN + ij
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cO))) = f + 1368
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	fD = base.F64_convert_i32_u(cN)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fD
	Fn1512(m, b+4384, 2)
	a = m.M
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kH
	fE = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	al = e + base.I32_trunc_sat_f64_u(fE)
	ik = 6
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(ik)
	*(*float64)(unsafe.Add(a, uint32(al)+24)) = fD
	il = 1
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(il)
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	if cP != 0 {
		goto av
	}
	im = Fn3776(m, 205272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(im)
	ew = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ew
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kK
	Fn2021(m, b+4384, b+1184, 1079720, b+1168)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
aw:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 33030144 <= uint32(b+4384) {
		goto n
	}
	io = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(io-(b+4384)) < 131073 {
		goto n
	}
	Fn1428(m, b+4384)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
n:
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[15]))))
	aI = cQ * 12
	am = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[16])))
	iq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[17])))
	if uint32(iq) <= uint32(am) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[16]))) = am + cR
	ir = *(*int32)(unsafe.Add(a, _consts[18]))
	is = 37
	*(*uint8)(unsafe.Add(a, uint32(ir+int32(uint32(am)>>4)))) = uint8(is)
	x = am
ay:
	iu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(iu+x))) = c
	an = x + 32
	cS = 0
az:
	cT = 0
	iv = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = iv + an
	*(*uint8)(unsafe.Add(a, uint32(cU+-16))) = uint8(cT)
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(cU+-24))) = ey
	iw = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = iw + an
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(cT)
	*(*int64)(unsafe.Add(a, uint32(cV+-8))) = ey
	cW = cS + 2
	if 2 != cW {
		an = an + 32
		cS = cW
		goto az
	}
	ix = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ix+x)+4)) = 2
	ao = e + x
	*(*uint8)(unsafe.Add(a, uint32(ao)+32)) = uint8(ex)
	*(*float64)(unsafe.Add(a, uint32(ao)+24)) = fE
	if uint32(base.I32_wrap_i64(ex)) < 3 {
		goto aA
	}
	Fn3725(m, x)
	a = m.M
aA:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+16)) = uint8(cX)
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 0
	cY = Fn3676(m, cX, 6)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = cY + iy
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(cZ))) = k
	c0 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(c0)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(cY)
	Fn3725(m, c)
	a = m.M
	iz = 0
	c1 = Fn3676(m, iz, c0)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = c1 + iA
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c2))) = f + 1389
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	fF = base.F64_convert_i32_u(c1)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = fF
	Fn1512(m, b+4384, 2)
	a = m.M
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kM
	fG = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	ap = e + base.I32_trunc_sat_f64_u(fG)
	iB = 6
	*(*uint8)(unsafe.Add(a, uint32(ap)+16)) = uint8(iB)
	*(*float64)(unsafe.Add(a, uint32(ap)+24)) = fF
	iC = 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(iC)
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	if c3 != 0 {
		goto aB
	}
	iD = Fn3776(m, 205336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(iD)
	ez = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ez
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kP
	Fn2021(m, b+4384, b+1152, 1079792, b+1136)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
aC:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 33030144 <= uint32(b+4384) {
		goto o
	}
	iF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(iF-(b+4384)) < 131073 {
		goto o
	}
	Fn1428(m, b+4384)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
o:
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c4<<1)+uint32(_consts[15]))))
	aJ = c4 * 12
	aq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[16])))
	iH = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[17])))
	if uint32(iH) <= uint32(aq) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[16]))) = aq + c5
	iI = *(*int32)(unsafe.Add(a, _consts[18]))
	iJ = 37
	*(*uint8)(unsafe.Add(a, uint32(iI+int32(uint32(aq)>>4)))) = uint8(iJ)
	y = aq
aE:
	iL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(iL+y))) = c
	ar = y + 32
	c6 = 0
aF:
	c7 = 0
	iM = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = iM + ar
	*(*uint8)(unsafe.Add(a, uint32(c8+-16))) = uint8(c7)
	eB = 0
	*(*int64)(unsafe.Add(a, uint32(c8+-24))) = eB
	iN = *(*int32)(unsafe.Add(a, _consts[0]))
	c9 = iN + ar
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(c7)
	*(*int64)(unsafe.Add(a, uint32(c9+-8))) = eB
	da = c6 + 2
	if 2 != da {
		ar = ar + 32
		c6 = da
		goto aF
	}
	iO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(iO+y)+4)) = 2
	as = e + y
	*(*uint8)(unsafe.Add(a, uint32(as)+32)) = uint8(eA)
	*(*float64)(unsafe.Add(a, uint32(as)+24)) = fG
	if uint32(base.I32_wrap_i64(eA)) < 3 {
		goto aG
	}
	Fn3725(m, y)
	a = m.M
aG:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(as)+16)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 0
	dc = Fn3676(m, db, 6)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, _consts[0]))
	dd = dc + iP
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(dd))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(dc)
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kR
	Fn2476(m, b+2320, b+1120, b+1104)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kT
	Fn1243(m, b+4384, c, b+1088, b+1072, b+1056)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	ms = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(eC)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = ms
	if uint32(base.I32_wrap_i64(eC)) < 3 {
		goto aH
	}
	Fn3725(m, c)
	a = m.M
aH:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aw
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aw
	Fn2476(m, b+4384, b+1040, b+1024)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eE
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eD
	Fn1243(m, b+2240, c, b+1008, b+992, b+976)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	mt = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = mt
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(eF)
	if uint32(base.I32_wrap_i64(eF)) < 3 {
		goto aI
	}
	Fn3725(m, c)
	a = m.M
aI:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ax
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ax
	Fn2476(m, b+4384, b+960, b+944)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eH
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eG
	Fn1243(m, b+4384, c, b+928, b+912, b+896)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	mu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(eI)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = mu
	if uint32(base.I32_wrap_i64(eI)) < 3 {
		goto aJ
	}
	Fn3725(m, c)
	a = m.M
aJ:
	de = 0
	df = Fn3676(m, de, 6)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = df + iW
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(dg))) = f + 1410
	fH = base.F64_convert_i32_u(df)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = fH
	eJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eJ
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kY
	Fn3808(m, b+4384, b+880, 376, 1469960)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k2
	Fn3808(m, b+4384, b+864, 90208, 1470032)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eK
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = k3
	if base.I32_wrap_i64(eK) != 7 {
		goto p
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(eL+-1) {
		goto aK
	}
	fI = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	fJ = float64(0)
	if base.F64_gt(fI, fJ)|base.F64_lt(fI, fJ) != 1 {
		goto c
	}
p:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k9
	B = b + 1808
	aK = b + 832
	i1 = m.G0
	i = i1 - 48
	m.G0 = i
	dh = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if dh == 6 {
		goto aL
	}
	if dh != 33 {
		goto aM
	}
	i2 = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	mv = *(*float64)(unsafe.Add(a, uint32(aK)))
	aL = di + base.I32_trunc_sat_f64_u(mv)
	i3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if i3 == i2 {
		goto aN
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if i4 != 0 {
		goto aO
	}
aN:
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = eO
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = eO
b:
	eQ = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eR
	*(*int64)(unsafe.Add(a, uint32(i))) = eR
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eQ
	Fn1892(m, B, i)
	a = m.M
q:
	m.G0 = i + 48
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(eS+-1) {
		goto aP
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	fL = float64(0)
	if base.F64_gt(fK, fL)|base.F64_lt(fK, fL) == 1 {
		goto r
	}
s:
	Fn3696(m, 42, 205456)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
v:
	fW = Fn3698(m, aP, 37)
	a = m.M
	c = fW
	goto w
z:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(a1)
	goto A
B:
	gg = Fn3698(m, a3, 37)
	a = m.M
	p = gg
	goto C
F:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(bf)
	goto G
H:
	gy = Fn3698(m, bh, 37)
	a = m.M
	q = gy
	goto I
L:
	*(*uint16)(unsafe.Add(a, uint32(N)+6)) = uint16(bu)
	goto M
N:
	gO = Fn3698(m, bw, 37)
	a = m.M
	r = gO
	goto O
R:
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(bI)
	goto S
T:
	g5 = Fn3698(m, bK, 37)
	a = m.M
	s = g5
	goto U
X:
	*(*uint16)(unsafe.Add(a, uint32(V)+6)) = uint16(bW)
	goto Y
Z:
	hm = Fn3698(m, bY, 37)
	a = m.M
	t = hm
	goto aa
ad:
	*(*uint16)(unsafe.Add(a, uint32(Z)+6)) = uint16(ca)
	goto ae
af:
	hD = Fn3698(m, cc, 37)
	a = m.M
	u = hD
	goto ag
aj:
	*(*uint16)(unsafe.Add(a, uint32(ad)+6)) = uint16(co)
	goto ak
al:
	hU = Fn3698(m, cq, 37)
	a = m.M
	v = hU
	goto am
ap:
	*(*uint16)(unsafe.Add(a, uint32(ah)+6)) = uint16(cC)
	goto aq
ar:
	ib = Fn3698(m, cE, 37)
	a = m.M
	w = ib
	goto as
av:
	*(*uint16)(unsafe.Add(a, uint32(al)+6)) = uint16(cP)
	goto aw
ax:
	it = Fn3698(m, cR, 37)
	a = m.M
	x = it
	goto ay
aB:
	*(*uint16)(unsafe.Add(a, uint32(ap)+6)) = uint16(c3)
	goto aC
aD:
	iK = Fn3698(m, c5, 37)
	a = m.M
	y = iK
	goto aE
d:
	Fn3696(m, 42, 205512)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eU
	eV = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eV
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eU
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lt
	Fn1532(m, b+4384, b+656, b+640, b+624, 0)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	dl = 0
	dm = Fn3676(m, dl, 6)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, _consts[0]))
	dn = dm + jf
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(dn))) = f + 1390
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(dm)
	eW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eW
	eX = 4685313989947686912
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eX
	eY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eY
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lw
	Fn1873(m, b+4384, b+608, b+592, b+576)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	do = 0
	dp = Fn3676(m, do, 6)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = dp + jh
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(dq))) = f + 1391
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(dp)
	eZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eZ
	e0 = 4680761736930787328
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e0
	e1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e1
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lz
	Fn1873(m, b+4384, b+560, b+544, b+528)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	dr = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(dr)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = fH
	Fn3725(m, c)
	a = m.M
	jj = 0
	ds = Fn3676(m, jj, dr)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = ds + jk
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dt))) = f + 1392
	du = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(du)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = base.F64_convert_i32_u(ds)
	Fn3725(m, c)
	a = m.M
	lA = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = lA
	jl = 0
	lB = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lB
	dv = Fn3676(m, jl, du)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = dv + jm
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dw))) = f + 1393
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(dv)
	jn = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if jn == 0 {
		goto aQ
	}
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lF
	Fn1560(m, b+4384, b+512, 205776, b+496, 1471040, 1)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = lH
	jp = 21
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(dx<<1)+uint32(_consts[15]))))
	aM = dx * 12
	at = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[16])))
	jq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[17])))
	if uint32(jq) <= uint32(at) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[16]))) = at + dy
	jr = *(*int32)(unsafe.Add(a, _consts[18]))
	js = 72
	*(*uint8)(unsafe.Add(a, uint32(jr+int32(uint32(at)>>4)))) = uint8(js)
	g = at
aS:
	dz = 0
	ju = *(*int32)(unsafe.Add(a, _consts[0]))
	au = ju + g
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = jp
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	dA = 0
	dB = Fn3676(m, dA, 6)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = dB + jv
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(dC))) = f + 1394
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(dB)
	e2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e2
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lI
	dD = 0
	Fn3773(m, g, dD, b+480)
	a = m.M
	dE = Fn3676(m, dD, 6)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = dE + jw
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dF))) = f + 1395
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(dE)
	e3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e3
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lJ
	Fn3773(m, g, 1, b+464)
	a = m.M
	jx = 0
	dG = Fn3676(m, jx, 6)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = dG + jy
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dH))) = f + 1397
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(dG)
	e4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e4
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lK
	Fn3773(m, g, 2, b+448)
	a = m.M
	jz = 0
	dI = Fn3676(m, jz, 6)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = dI + jA
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dJ))) = f + 1398
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(dI)
	e5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e5
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lL
	Fn3773(m, g, 3, b+432)
	a = m.M
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lN
	Fn3808(m, b+4384, b+416, 94952, 1471544)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e6
	Fn3773(m, g, 4, b+400)
	a = m.M
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lP
	Fn3808(m, b+4384, b+384, 94496, 1471616)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e8
	Fn3773(m, g, 5, b+368)
	a = m.M
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lR
	Fn3808(m, b+4384, b+352, 94816, 1471688)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fa
	Fn3773(m, g, 6, b+336)
	a = m.M
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lT
	Fn3808(m, b+2176, b+320, 94304, 1471760)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lV
	Fn3773(m, g, 7, b+304)
	a = m.M
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lX
	Fn3808(m, b+2160, b+288, 91760, 1471832)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lZ
	Fn3773(m, g, 8, b+272)
	a = m.M
	l1 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l1
	l2 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l2
	Fn3808(m, b+2144, b+256, 94640, 1471904)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l4
	Fn3773(m, g, 9, b+240)
	a = m.M
	jH = 0
	dK = Fn3676(m, jH, 6)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, _consts[0]))
	dL = dK + jI
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dL))) = f + 1399
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(dK)
	fc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fc
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l5
	Fn3773(m, g, 10, b+224)
	a = m.M
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	Fn3773(m, g, 11, b+208)
	a = m.M
	dM = 0
	dN = Fn3676(m, dM, 6)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, _consts[0]))
	dO = dN + jJ
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(dO))) = f + 1400
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(dN)
	fd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fd
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l6
	Fn3773(m, g, 12, b+192)
	a = m.M
	dP = 0
	dQ = Fn3676(m, dP, 6)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, _consts[0]))
	dR = dQ + jK
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(dR))) = f + 1402
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(dQ)
	fe = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fe
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l7
	Fn3773(m, g, 13, b+176)
	a = m.M
	dS = 0
	dT = Fn3676(m, dS, 6)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = dT + jL
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(dU))) = f + 1403
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(dT)
	ff = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ff
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l8
	Fn3773(m, g, 14, b+160)
	a = m.M
	jM = 0
	dV = Fn3676(m, jM, 6)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, _consts[0]))
	dW = dV + jN
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dW))) = f + 1404
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(dV)
	fg = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fg
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l9
	Fn3773(m, g, 15, b+144)
	a = m.M
	jO = 0
	dX = Fn3676(m, jO, 6)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	dY = dX + jP
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dY))) = f + 1405
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(dX)
	fh = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fh
	ma = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ma
	Fn3773(m, g, 16, b+128)
	a = m.M
	jQ = 0
	dZ = Fn3676(m, jQ, 6)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = dZ + jR
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d0))) = f + 1406
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(dZ)
	fi = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fi
	mb = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mb
	Fn3773(m, g, 17, b+112)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn3773(m, g, 18, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn3773(m, g, 19, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn3773(m, g, 20, b+64)
	a = m.M
	jS = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(jS)
	fO = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = fO
	Fn3725(m, c)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, _consts[47]))
	if jT == 0 {
		goto aT
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = md
	me = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = me
	mf = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mf
	Fn1560(m, b+4384, b+48, 205816, b+32, 1472336, 1)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = mh
	Fn1512(m, b+4384, 2)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aN
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = mi
	mx = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = mx
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto aU
	}
	Fn3725(m, c)
	a = m.M
aU:
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = mk
	jV = 0
	d1 = Fn3676(m, jV, 6)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = d1 + jW
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d2))) = f + 1407
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(d1)
	fj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fj
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ml
	my = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	Fn3773(m, base.I32_trunc_sat_f64_u(my), 11, b+16)
	a = m.M
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = mp
	jX = 0
	d3 = Fn3676(m, jX, 6)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = d3 + jY
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d4))) = f + 1408
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(d3)
	fk = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b))) = mq
	mz = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	Fn3773(m, base.I32_trunc_sat_f64_u(mz), 18, b)
	a = m.M
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	*(*int64)(unsafe.Add(a, uint32(l0))) = fl
	m.G0 = b + 6432
	return
c:
	eM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eM
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eN
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eM
	Fn1787(m, b+4384, b+688, b+672)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto t
aK:
	if eL == 0 {
		goto c
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = k5
	iZ = Fn3682(m, b+848)
	a = m.M
	if iZ != 0 {
		goto p
	}
	goto c
aL:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	i6 = *(*int32)(unsafe.Add(a, _consts[0]))
	mw = *(*float64)(unsafe.Add(a, uint32(aK)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+base.I32_trunc_sat_f64_u(mw))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+uint32(_consts[68]))))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(int32(uint32(i8)>>4) & 1)
	goto q
aM:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	goto q
aO:
	i5 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	z = *(*int64)(unsafe.Add(a, uint32(di+i5)))
	if z == 0 {
		eP = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = eP
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = eP
		goto b
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = z
		goto b
	}
	if z&4398046511104 != 0 {
		Fn3677(m, i+32, z)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto b
r:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ld
	Fn3808(m, b+2208, b+800, 376, 1470104)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lf
	dj = b + 1792
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = 2
	dk = *(*int32)(unsafe.Add(a, uint32(b+784)+8))
	*(*float64)(unsafe.Add(a, uint32(dj))) = base.F64_convert_i32_u(base.B2i32(5 < dk) & base.B2i32(dk&-129 != 67))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(eT+-1) {
		goto aV
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	fN = float64(0)
	if base.F64_gt(fM, fN)|base.F64_lt(fM, fN) == 1 {
		goto u
	}
	goto d
aP:
	if eS == 0 {
		goto s
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lb
	i9 = Fn3682(m, b+816)
	a = m.M
	if i9 == 0 {
		goto s
	}
	goto r
u:
	li = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ll
	Fn1787(m, b+4384, b+752, b+736)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = lp
	Fn1787(m, b+4384, b+720, b+704)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	goto t
aV:
	if eT == 0 {
		goto d
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lh
	jb = Fn3682(m, b+768)
	a = m.M
	if jb == 0 {
		goto d
	}
	goto u
aT:
	Fn3696(m, 42, 84208)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn3696(m, 42, 84208)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	jt = Fn3698(m, dy, 72)
	a = m.M
	g = jt
	goto aS
}
func Fn1584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ad, aS, ec, ed, ee, ef, eg, eh, bC, aT, ei, ej, ek, el, em int64
	var en, eo, ep, eq, bD, er, es, bE, et, eu, bF, bG, ev, ew, bH, ex int64
	var ey, ez, eA, eB, eC, bI, bJ, eD, eE, bK, eF, eG, eH, eI, bL, bM int64
	var eJ, eK, L, eL, eM, eN, eO, eP, N, bN, bO, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, ae, bP, e6, o, bQ int64
	var e7, e8, bR, O, aU, p, bS, e9, fa, fb, fc, q, fd, r, bT, fe int64
	var ff, bU, bV, bW, bX, bY, fg, fh, fi, fj, fk, fl, bZ, b0, fm, fn int64
	var b1, fo, fp, fq, fr, af, fs, ft, fu, fv, fw, aV, fx, b2, fy, fz int64
	var b3, fA, fB, s, b4, fC, fD, fE, b5, fF, fG, fH, fI, b6, fJ, fK int64
	var fL, fM, fN, k, fO, fP, fQ, fR, b7, fS, fT, fU, fV, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, aW, b8, ag, f8, f9, ga, b9 int64
	var ah, gb, gc, gd, ca, cb, cc, aX, aY, ge, cd, ai, P, gf, gg, ce int64
	var aj, gh, gi, gj, cf, ak, gk, gl, gm, cg, ch, gn, gp, aZ, ci, cj int64
	var ck, cl, gq, gr, gs, gt, gu, gv, gw, cm, cn, gx, gy, gz, co, gA int64
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, cp, cq, cr, gL, gM, gN int64
	var gO int64
	var gP, b, a0, a1, gQ, t, d, al, cs, gR, am, an, ct, cu, Q, a2 int32
	var cv, cw, a3, cx, cy, cz, R, gS, ao, cA, gT, gU, gV, cB, ap, gW int32
	var cC, cD, gX, cE, gY, l, gZ, g0, g1, g2, g3, g4, g5, cF, cG, S int32
	var cH, g6, cI, g7, g8, cJ, cK, a4, aq, g9, ha, hb, hc, u, hd, cL int32
	var ar, cM, a5, a6, cN, he, hf, cO, cP, cQ, cR, hg, hh, cS, a7, hi int32
	var hj, hk, cT, hl, as, a8, cU, v, a9, cV, w, hm, hn, ho, cW, hp int32
	var hq, hr, ba, hs, ht, hu, cX, hv, hw, hx, hy, cY, cZ, bb, at, hz int32
	var hA, hB, hC, x, hD, c0, au, c1, av, hE, hF, c2, bc, hG, c3, c4 int32
	var bd, be, aw, c5, ax, ay, c6, hH, c7, c8, bf, az, hI, hJ, hK, hL int32
	var g, c9, da, aA, db, bg, T, dc, y, hM, hN, hO, dd, hP, de, bh int32
	var df, hQ, hR, hS, hT, dg, dh, di, hU, dj, dk, dl, hV, hW, dm, aB int32
	var dn, hX, aC, aD, U, do, dp, V, bi, dq, dr, bj, ds, dt, du, bk int32
	var dv, dw, aE, dx, bl, bm, hY, hZ, n, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, aF, dy, ij, aG, aH int32
	var W, dz, dA, X, bn, dB, dC, bo, dD, dE, dF, bp, ik, dG, il, im int32
	var in, io, dH, aI, ip, Y, dI, dJ, dK, iq, dL, ir, is, dM, dN, it int32
	var iu, iv, dO, dP, iw int32
	var bq, ix, aJ, z, h, iy, iz, iA, iB, dQ, Z, aa, dR, iC, dS, ab float64
	var A, iD, iE, br, dT, bs, bt, bu, iF, B, iG, iH, dU, iI, dV, iJ float64
	var C, D, bv, dW, dX, ac, dY, bw, bx, iK, dZ, e, E, aK, d0, iL float64
	var iM, iN, iO, iP, d1, by, iQ, d2, d3, iR, aL, F, i, G, aM, bz float64
	var iS, d4, d5, iT, iU, bA, iV, iW, aN, H, j, iX, iY, iZ, I, bB float64
	var d6, d7, aO, d8, d9, J, aP, K, i0, i1, aQ, ea, eb, aR, f float64
	c = 0
	gP = m.G0
	b = gP - 1792
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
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
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a0 = base.I32_wrap_i64(ad)
	if a0&-129 == 67 {
		goto k
	}
	if a0 < 6 {
		goto k
	}
	aS = ad & 4294967295
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = base.I32_trunc_sat_f64_u(bq)
	if base.B2i32(aS == 7)&base.B2i32(a1 == 0) != 0 {
		goto k
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ec&4294967167 != 67 {
		goto ad
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ee
ae:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eh
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bC
	t = base.I32_wrap_i64(bC)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ix = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	al = d + base.I32_trunc_sat_f64_u(ix)
	cs = *(*int32)(unsafe.Add(a, uint32(al)))
	if cs != -1 {
		R = cs
		goto v
	}
	aJ = float64(0)
	gR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d+(gR-am)+-4)))
	if an < 0 {
		h = aJ
		goto f
	}
	if 83 <= t {
		goto af
	}
	Q = 1
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if -1 < a2 {
		goto ag
	}
	if an < am {
		h = aJ
		goto f
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(an-am), base.F64_convert_i32_u(Q)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto w
	}
	a3 = base.I32_trunc_sat_f64_s(z)
ah:
	if a3 < 0 {
		h = aJ
		goto f
	}
	cx = a3
ai:
	h = base.F64_convert_i32_u(cx)
f:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto x
	}
	R = base.I32_trunc_sat_f64_s(h)
v:
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aT == 6 {
		goto aj
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ei&4294967167 != 67 {
		goto ak
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ek
al:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eo
aj:
	ao = 0
	if a0 != 9 {
		l = ao
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bq
	if aS != 9 {
		l = ao
		goto c
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eq
	Fn1928(m, b+1776, b+1376)
	a = m.M
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cA = base.I32_trunc_sat_f64_u(iy)
	if cA == 0 {
		goto am
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(d+cA))))
	if gT != 0 {
		l = ao
		goto c
	}
am:
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bD
	er = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = es
	bE = 4676641866861510656
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bD
	Fn1803(m, b+1760, b+1360, b+1344)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cB = base.I32_trunc_sat_f64_u(iz)
	ap = base.B2i32(gV == 6) & base.B2i32(cB == 79640)
	if aT == 6 {
		goto m
	}
	if ap == 0 {
		goto m
	}
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eu
	Fn1687(m, b+1536, b+1328, 36)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bF
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bG
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bF
	iA = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1544)))
	cC = Fn3803(m, b+1312, b+1296)
	a = m.M
	if cC != 2 {
		cE = cC
		goto an
	}
	if bH == 2 {
		goto y
	}
	if bH&4294967167 != 67 {
		goto y
	}
	cD = base.I32_trunc_sat_f64_u(iA)
	if cD == 0 {
		goto ao
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d+cD)))
	cE = base.B2i32(gX == 0)
an:
	if cE == 0 {
		goto m
	}
ao:
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	ey = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ex
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eC
	Fn1611(m, l0, b+32, b+16, b)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
z:
	m.G0 = b + 1792
	return
d:
	cH = base.F64_eq(ab, float64(0))
	if cH != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g6 != 9 {
		goto B
	}
	iD = *(*float64)(unsafe.Add(a, uint32(l1)))
	cI = d + base.I32_trunc_sat_f64_u(iD)
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+20)))
	if g7 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = 0
A:
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[15]))))
	a4 = cJ * 12
	aq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[16])))
	g9 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[17])))
	if uint32(g9) <= uint32(aq) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[16]))) = aq + cK
	ha = *(*int32)(unsafe.Add(a, _consts[18]))
	hb = 72
	*(*uint8)(unsafe.Add(a, uint32(ha+int32(uint32(aq)>>4)))) = uint8(hb)
	u = aq
aq:
	hd = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = cL + u
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = hd
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 4
	cM = u + 16
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	base.MemoryFill(m, cL+cM, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(u)
	a5 = d + a1
g:
	if S == 0 {
		goto ar
	}
	iE = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = d + base.I32_trunc_sat_f64_u(iE)
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+4)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+20)))
	if he == 0 {
		goto as
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eX
	Fn1738(m, b+1776, b+1088, b+1072, 0, cN)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
C:
	br = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cS = base.I32_trunc_sat_f64_u(br)
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	bP = ae & 4294967295
	if bP != 7 {
		goto at
	}
	if cS == 0 {
		goto D
	}
at:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ae
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e6
	Fn3781(m, b+1776, u, b+1024)
	a = m.M
	if cH != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = br
	if bP != 72 {
		goto E
	}
	a7 = d + cS
	hi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if hi == 0 {
		goto E
	}
	hj = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if hj == 0 {
		goto F
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+hk)))
	if o == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(o) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = o
n:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cj
av:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iV
	if cl&4294967167 != 67 {
		goto aw
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gr
ax:
	iW = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	aF = d + base.I32_trunc_sat_f64_u(iW)
	dy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dy != -1 {
		bp = dy
		goto G
	}
	aN = float64(0)
	ij = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d+(ij-aG)+-4)))
	if aH < 0 {
		j = aN
		goto h
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	W = base.I32_wrap_i64(gu)
	if 83 <= W {
		goto ay
	}
	X = 1
o:
	bn = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if -1 < bn {
		goto az
	}
	if aH < aG {
		j = aN
		goto h
	}
	H = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aH-aG), base.F64_convert_i32_u(X)))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bo = base.I32_trunc_sat_f64_s(H)
aA:
	if bo < 0 {
		j = aN
		goto h
	}
	dD = bo
aB:
	j = base.F64_convert_i32_u(dD)
h:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto I
	}
	bp = base.I32_trunc_sat_f64_s(j)
G:
	if bp != 0 {
		goto g
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gw
	ik = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ik != 9 {
		goto J
	}
	iX = *(*float64)(unsafe.Add(a, uint32(l1)))
	dG = d + base.I32_trunc_sat_f64_u(iX)
	il = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+20)))
	if il != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	im = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(im)
aC:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gz
	co = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = co
	if base.I32_wrap_i64(co) != 1 {
		goto aD
	}
	iY = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	I = iY
aE:
	bB = float64(0)
	if base.F64_gt(I, bB)|base.F64_lt(I, bB) != 1 {
		J = bB
		goto i
	}
	if base.F64_eq(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aO = I
		goto aF
	}
	d6 = float64(0)
	d7 = base.F64_trunc(I)
	if base.F64_eq(d7, d6) != 0 {
		J = d6
		goto i
	}
	aO = d7
aF:
	d8 = float64(0)
	if base.F64_le(aO, d8) != 0 {
		J = d8
		goto i
	}
	d9 = float64(9.007199254740991e+15)
	if base.F64_gt(aO, d9) != 0 {
		J = d9
		goto i
	}
	J = aO
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = A
	if base.F64_ne(A, float64(0)) != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_add(J, float64(1))
aH:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gK
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bq
	if aS != 9 {
		goto b
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+20)))
	if iv != 0 {
		goto b
	}
	if cp&4294967295 != 1 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.F64_ne(f, base.F64_trunc(f)) != 0 {
		goto b
	}
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto aI
	}
	if base.F64_lt(base.F64_div(float64(1), f), float64(0)) != 0 {
		goto b
	}
aI:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = base.I32_trunc_sat_f64_s(f)
	goto g
L:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(d+a1)+4)))
	if cG&144 != 0 {
		goto aJ
	}
	dS = float64(0)
aK:
	ab = base.F64_convert_i32_u(cG & 1)
	S = cF
	A = dS
	N = 2
	goto d
k:
	Fn3696(m, 42, 50944)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eg
	Fn1507(m, b+1776, b+1408)
	a = m.M
	gQ = m.ExcPending
	if gQ == 0 {
		goto ae
	}
a:
	return
af:
	if !(85 <= uint32(t)) {
		Q = 2
		goto l
	}
	if !(87 <= uint32(t)) {
		Q = 4
		goto l
	}
	if t == 90 {
		goto aL
	}
	ct = 8
aM:
	if t == 89 {
		goto aN
	}
	cu = ct
aO:
	Q = cu
	goto l
aL:
	ct = 4
	goto aM
aN:
	cu = 2
	goto aO
w:
	if base.F64_lt(z, float64(0)) != 0 {
		goto aP
	}
	cv = 2147483647
aQ:
	if base.F64_ne(z, z) != 0 {
		goto aR
	}
	cw = cv
aS:
	a3 = cw
	goto ah
ag:
	if a2*Q+am <= an {
		cx = a2
		goto ai
	}
	h = aJ
	goto f
aP:
	cv = -2147483648
	goto aQ
aR:
	cw = 0
	goto aS
x:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aT
	}
	cy = 2147483647
aU:
	if base.F64_ne(h, h) != 0 {
		goto aV
	}
	cz = cy
aW:
	R = cz
	goto v
aT:
	cy = -2147483648
	goto aU
aV:
	cz = 0
	goto aW
ak:
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = em
	Fn1507(m, b+1776, b+1392)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto al
c:
	bI = 4676909048187060224
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bJ
	eD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bJ
	Fn1803(m, b+1776, b+1280, b+1264)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iB
	if bK&4294967167 != 67 {
		goto aX
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eG
aY:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bM
	Fn1687(m, b+1776, b+1232, 103)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dQ = float64(0)
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_ne(Z, dQ) != 0 {
		goto aZ
	}
	ab = Z
	S = l
	A = dQ
	N = 2
	goto d
y:
	if cB == 79640 {
		cF = ap
		goto L
	}
	l = ap
	goto c
m:
	if ap == 0 {
		l = ao
		goto c
	}
	cF = 1
	goto L
aX:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eI
	Fn1507(m, b+1760, b+1248)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto aY
aZ:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eK
	Fn1687(m, b+1776, b+1216, 117)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = aa
	if 1 < uint64(L+-1) {
		goto a0
	}
	dR = float64(0)
	if base.F64_gt(aa, dR)|base.F64_lt(aa, dR) == 1 {
		ab = Z
		S = l
		A = aa
		N = L
		goto d
	}
M:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eO
	Fn1687(m, b+1776, b+1184, 118)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iC = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ab = Z
	S = l
	A = iC
	N = eP
	goto d
a0:
	if L == 0 {
		goto M
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eM
	g3 = Fn3682(m, b+1200)
	a = m.M
	if g3 != 0 {
		ab = Z
		S = l
		A = aa
		N = L
		goto d
	}
	goto M
aJ:
	dS = float64(1)
	goto aK
B:
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bN
	bO = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bO
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bN
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eT
	Fn1765(m, b+1760, b+1168, b+1152, b+1136)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto A
ap:
	hc = Fn3698(m, cK, 72)
	a = m.M
	u = hc
	goto aq
ar:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e5
	Fn1567(m, b+1776, b+1120, b+1104)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto C
as:
	if cN&33 != 0 {
		goto a1
	}
	cR = 0
a2:
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e1
	Fn1604(m, b+1776, b+1056, b+1040, 0, cR)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto C
a1:
	cO = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	cP = 0
	if cP < cO {
		goto a3
	}
	cQ = cP
a4:
	cR = cQ
	goto a2
a3:
	cQ = cO
	goto a4
F:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ci
	goto n
D:
	as = d + u
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1 <= a8 {
		goto a5
	}
	bm = 0
	P = 195
	bz = float64(0)
a6:
	if a8 != 0 {
		goto a7
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gg
	goto z
E:
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bQ
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e8
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bQ
	Fn1760(m, b+1728, b+1008, b+992)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto av
au:
	if o&4398046511104 != 0 {
		cT = b + 1760
		*(*int64)(unsafe.Add(a, uint32(cT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
a8:
	Fn3696(m, 42, 65184)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dT = base.F64_convert_i32_s(R)
	cU = 0
	v = cU
	a9 = cU
	O = 195
	bs = float64(0)
a9:
	bt = base.F64_convert_i32_s(v)
	if -1 < v {
		w = v
		goto ba
	}
	if base.F64_gt(bt, float64(0)) != 0 {
		goto bb
	}
	cV = 0
bc:
	w = cV
ba:
	if 2147483646 < uint32(w) {
		goto N
	}
	if base.F64_ne(bt, base.F64_convert_i32_u(w)) != 0 {
		goto N
	}
	bu = float64(0)
	aU = 0
	hm = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(hm) <= uint32(w) {
		q = aU
		B = bu
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(hn) <= uint32(w) {
		q = aU
		B = bu
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(as)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+ho+w<<3)))
	if p == 0 {
		q = aU
		B = bu
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto bd
	}
	q = 1
	B = base.F64_reinterpret_i64(p)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fd
	Fn1761(m, b+1776, b+784)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if hr != 72 {
		goto O
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ba = d + base.I32_trunc_sat_f64_u(iH)
	hs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if hs == 0 {
		goto O
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if ht == 0 {
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+hu)))
	if r == 0 {
		goto P
	}
	if 18444492273895866367 < uint64(r) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = r
p:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bW
bf:
	dU = base.F64_add(iG, float64(-1))
	iI = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iI
	if bY&4294967167 != 67 {
		goto bg
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fh
bh:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fl
	bZ = 4676657260024299520
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b0
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b0
	Fn1760(m, b+1776, b+720, b+704)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dV
	if base.I32_wrap_i64(b1) == 1 {
		C = dV
		goto bi
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fp
	Fn1515(m, b+1776, b+688)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	C = iJ
bi:
	if base.F64_lt(dU, float64(0)) != 0 {
		goto bj
	}
	D = dU
bk:
	bv = float64(0)
	if base.F64_gt(C, bv)|base.F64_lt(C, bv) != 1 {
		ac = bv
		goto q
	}
	if base.F64_ne(base.F64_abs(C), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bl
	}
	ac = C
q:
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<1)+uint32(_consts[15]))))
	bb = cY * 12
	at = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16])))
	hz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[17])))
	if uint32(hz) <= uint32(at) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16]))) = at + cZ
	hA = *(*int32)(unsafe.Add(a, _consts[18]))
	hB = 72
	*(*uint8)(unsafe.Add(a, uint32(hA+int32(uint32(at)>>4)))) = uint8(hB)
	x = at
bn:
	hD = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	au = c0 + x
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 4
	c1 = x + 16
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	base.MemoryFill(m, c0+c1, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(x)
	dY = float64(0)
	if base.F64_lt(ac, dY) != 0 {
		goto bo
	}
	bw = ac
bp:
	if base.F64_ge(D, float64(1)) == 0 {
		goto bq
	}
	av = 1
br:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fr
	Fn2165(m, b+1776, b+672, av)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if base.I32_wrap_i64(af) != 0 {
		goto bs
	}
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		aV = af
		dZ = bx
		goto bt
	}
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = af
	if af&4294967167 != 67 {
		goto bu
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ft
bv:
	iK = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	aV = fw
	dZ = iK
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fx
	Fn3781(m, b+1776, x, b+640)
	a = m.M
	c2 = av + 1
	if c2 < av {
		goto bw
	}
	bc = c2
bx:
	if base.F64_ge(D, base.F64_convert_i32_s(bc)) != 0 {
		av = bc
		goto br
	}
bq:
	if base.F64_gt(bw, dT) != 0 {
		goto by
	}
	e = bw
bz:
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b2
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fz
	b3 = 4676661658070810624
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b2
	Fn1760(m, b+1568, b+624, b+608)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if aT != 6 {
		goto bA
	}
	E = base.F64_add(D, float64(4))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	bd = base.I32_trunc_sat_f64_s(E)
bB:
	be = 0
	if be < bd {
		goto bC
	}
	aw = be
bD:
	c5 = 4
	if c5 < aw {
		goto bE
	}
	ax = c5
bF:
	if 16777217 <= aw {
		goto bG
	}
	ay = ax << 3
	c6 = ay + 16
	if uint32(c6) < 8193 {
		goto bH
	}
	hH = Fn3698(m, c6, 72)
	a = m.M
	g = hH
R:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = da + g
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	db = g + 16
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aA))) = be
	if ay == c9 {
		goto bI
	}
	base.MemoryFill(m, da+db, int32(0), ay)
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(g)
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fB
	Fn3781(m, b+1776, g, b+592)
	a = m.M
	if base.F64_gt(D, float64(0)) == 0 {
		goto bJ
	}
	bg = d + x
	T = 0
	aK = float64(0)
bK:
	if -1 < T {
		y = T
		goto bL
	}
	if base.F64_gt(aK, float64(0)) != 0 {
		goto bM
	}
	dc = 0
bN:
	y = dc
bL:
	if 2147483646 < uint32(y) {
		goto S
	}
	if base.F64_ne(aK, base.F64_convert_i32_u(y)) != 0 {
		goto S
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(hM) <= uint32(y) {
		goto r
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if uint32(hN) <= uint32(y) {
		goto r
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+hO+y<<3)))
	if s == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(s) {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = s
s:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fG
bP:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fI
	Fn3781(m, b+1776, g, b+544)
	a = m.M
	de = T + 1
	if de < T {
		goto bQ
	}
	bh = de
bR:
	d0 = base.F64_convert_i32_s(bh)
	if base.F64_gt(D, d0) != 0 {
		T = bh
		aK = d0
		goto bK
	}
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = e
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b6
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fJ
	df = b + 1776
	Fn3781(m, df, g, b+528)
	a = m.M
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fL
	Fn3781(m, df, g, b+512)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if hQ != 0 {
		goto bS
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(iL) == 0 {
		goto bT
	}
bS:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fN
	Fn3781(m, b+1776, g, b+496)
	a = m.M
bT:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	fO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fR
	Fn3641(m, b+1776, b+480, b+464, b+448, b+432)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iM
	if b7&4294967167 != 67 {
		goto bU
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fT
bV:
	iN = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	aW = fW
	d1 = iN
bW:
	by = base.F64_convert_i32_s(a9)
	if base.F64_ge(e, by) == 0 {
		aE = a9
		ai = O
		aM = bs
		goto T
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto U
	}
	dl = base.I32_trunc_sat_f64_s(e)
bX:
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iQ))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 0
	d2 = base.F64_convert_i32_s(dl)
	if t != 195 {
		goto bY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d2
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b8
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ag
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ga
	Fn2109(m, b+1728, b+272, b+256, b+240)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
bZ:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = O
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	dm = b + 1760
	Fn3782(m, dm, b+224, b+208)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aW
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ge
	Fn3782(m, dm, b+192, b+176)
	a = m.M
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	iR = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aB = d + base.I32_trunc_sat_f64_u(iR)
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dn != -1 {
		bk = dn
		goto V
	}
	aL = float64(0)
	hX = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d+(hX-aC)+-4)))
	if aD < 0 {
		i = aL
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if 83 <= U {
		goto b0
	}
	V = 1
t:
	bi = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if -1 < bi {
		goto b1
	}
	if aD < aC {
		i = aL
		goto j
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aD-aC), base.F64_convert_i32_u(V)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto W
	}
	bj = base.I32_trunc_sat_f64_s(F)
b2:
	if bj < 0 {
		i = aL
		goto j
	}
	ds = bj
b3:
	i = base.F64_convert_i32_u(ds)
j:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto X
	}
	bk = base.I32_trunc_sat_f64_s(i)
V:
	G = base.F64_add(e, base.F64_convert_i32_s(bk))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	aE = base.I32_trunc_sat_f64_s(G)
	ai = cd
	aM = d3
T:
	dx = v + 1
	if dx < v {
		goto b4
	}
	bl = dx
b5:
	if bl < a8 {
		v = bl
		a9 = aE
		O = ai
		bs = aM
		goto a9
	}
	bm = aE
	P = ai
	bz = aM
	goto a6
bb:
	cV = -1
	goto bc
Z:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	q = fc
	B = iF
	goto e
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bt
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bS
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bS
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fb
	Fn1760(m, b+1776, b+816, b+800)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto Z
bd:
	if p&4398046511104 != 0 {
		cW = b + 1776
		*(*int64)(unsafe.Add(a, uint32(cW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto Z
	}
	q = int64(uint64(p)>>43) & 255
	B = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
P:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bV
	goto p
O:
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bT
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ff
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	Fn1760(m, b+1744, b+768, b+752)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto bf
be:
	if r&4398046511104 != 0 {
		cX = b + 1760
		*(*int64)(unsafe.Add(a, uint32(cX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto p
bg:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fj
	Fn1507(m, b+1760, b+736)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto bh
bj:
	D = float64(0)
	goto bk
bl:
	dW = float64(0)
	dX = base.F64_trunc(C)
	if base.F64_eq(dX, dW) != 0 {
		ac = dW
		goto q
	}
	ac = dX
	goto q
bm:
	hC = Fn3698(m, cZ, 72)
	a = m.M
	x = hC
	goto bn
bo:
	bw = dY
	goto bp
bu:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fv
	Fn1507(m, b+1760, b+656)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto bv
bw:
	bc = 2147483647
	goto bx
by:
	e = dT
	goto bz
bA:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if hT != 7 {
		goto b6
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(iO) == 0 {
		goto a8
	}
b6:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	di = base.I32_trunc_sat_f64_s(e)
b7:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f6
	Fn1737(m, b+1776, b+400, b+384, di, b+368, b+352, b+336)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iP = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aW = f7
	d1 = iP
	goto bW
Q:
	if base.F64_lt(E, float64(0)) != 0 {
		goto b8
	}
	c3 = 2147483647
b9:
	if base.F64_ne(E, E) != 0 {
		goto ca
	}
	c4 = c3
cb:
	bd = c4
	goto bB
b8:
	c3 = -2147483648
	goto b9
ca:
	c4 = 0
	goto cb
bC:
	aw = bd
	goto bD
bE:
	ax = aw
	goto bF
bG:
	Fn3766(m, base.I64_extend_i32_u(ax))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+23)>>3))+uint32(_consts[70]))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[15]))))
	bf = c7 * 12
	az = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[16])))
	hI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[17])))
	if !(uint32(hI) <= uint32(az)) {
		*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[16]))) = az + c8
		hJ = *(*int32)(unsafe.Add(a, _consts[18]))
		hK = 72
		*(*uint8)(unsafe.Add(a, uint32(hJ+int32(uint32(az)>>4)))) = uint8(hK)
		g = az
		goto R
	}
	hL = Fn3698(m, c8, 72)
	a = m.M
	g = hL
	goto R
bM:
	dc = -1
	goto bN
r:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b5
	goto s
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aK
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b4
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b4
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fE
	Fn1760(m, b+1664, b+576, b+560)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto bP
bO:
	if s&4398046511104 != 0 {
		dd = b + 1776
		*(*int64)(unsafe.Add(a, uint32(dd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto s
bQ:
	bh = 2147483647
	goto bR
bU:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fV
	Fn1507(m, b+1760, b+416)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto bV
aa:
	if base.F64_lt(e, float64(0)) != 0 {
		goto cc
	}
	dg = 2147483647
cd:
	if base.F64_ne(e, e) != 0 {
		goto ce
	}
	dh = dg
cf:
	di = dh
	goto b7
cc:
	dg = -2147483648
	goto cd
ce:
	dh = 0
	goto cf
U:
	if base.F64_lt(e, float64(0)) != 0 {
		goto cg
	}
	dj = 2147483647
ch:
	if base.F64_ne(e, e) != 0 {
		goto ci
	}
	dk = dj
cj:
	dl = dk
	goto bX
cg:
	dj = -2147483648
	goto ch
ci:
	dk = 0
	goto cj
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d2
	b9 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b9
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ah
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gd
	Fn2166(m, b+1728, b+320, b+304, b+288)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto bZ
b0:
	if !(85 <= uint32(U)) {
		V = 2
		goto t
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto t
	}
	if U == 90 {
		goto ck
	}
	do = 8
cl:
	if U == 89 {
		goto cm
	}
	dp = do
cn:
	V = dp
	goto t
ck:
	do = 4
	goto cl
cm:
	dp = 2
	goto cn
W:
	if base.F64_lt(F, float64(0)) != 0 {
		goto co
	}
	dq = 2147483647
cp:
	if base.F64_ne(F, F) != 0 {
		goto cq
	}
	dr = dq
cr:
	bj = dr
	goto b2
b1:
	if bi*V+aC <= aD {
		ds = bi
		goto b3
	}
	i = aL
	goto j
co:
	dq = -2147483648
	goto cp
cq:
	dr = 0
	goto cr
X:
	if base.F64_lt(i, float64(0)) != 0 {
		goto cs
	}
	dt = 2147483647
ct:
	if base.F64_ne(i, i) != 0 {
		goto cu
	}
	du = dt
cv:
	bk = du
	goto V
cs:
	dt = -2147483648
	goto ct
cu:
	du = 0
	goto cv
Y:
	if base.F64_lt(G, float64(0)) != 0 {
		goto cw
	}
	dv = 2147483647
cx:
	if base.F64_ne(G, G) != 0 {
		goto cy
	}
	dw = dv
cz:
	aE = dw
	ai = cd
	aM = d3
	goto T
cw:
	dv = -2147483648
	goto cx
cy:
	dw = 0
	goto cz
b4:
	bl = 2147483647
	goto b5
a7:
	if R <= bm {
		aZ = P
		bA = bz
		goto cA
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iS))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 0
	d4 = base.F64_convert_i32_s(R)
	d5 = base.F64_convert_i32_s(bm)
	if t != 195 {
		goto cB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d4
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ce
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aj
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gj
	Fn2109(m, b+1728, b+112, b+96, b+80)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
cC:
	iT = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iT
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gn
	Fn3782(m, b+1744, b+64, b+48)
	a = m.M
	iU = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	aZ = gp
	bA = iU
cA:
	if aZ&-129 != 67 {
		goto ab
	}
	n = base.I32_trunc_sat_f64_u(bA)
	h0 = *(*int32)(unsafe.Add(a, _consts[71]))
	if h0 != n {
		goto cD
	}
	h1 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = h1
cD:
	h2 = *(*int32)(unsafe.Add(a, _consts[73]))
	if h2 != n {
		goto cE
	}
	h3 = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = h3
cE:
	h4 = *(*int32)(unsafe.Add(a, _consts[75]))
	if h4 != n {
		goto cF
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = h5
cF:
	h6 = *(*int32)(unsafe.Add(a, _consts[77]))
	if h6 != n {
		goto cG
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = h7
cG:
	h8 = *(*int32)(unsafe.Add(a, _consts[79]))
	if h8 != n {
		goto cH
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = h9
cH:
	ia = *(*int32)(unsafe.Add(a, _consts[81]))
	if ia != n {
		goto cI
	}
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ib
cI:
	ic = *(*int32)(unsafe.Add(a, _consts[83]))
	if ic != n {
		goto cJ
	}
	id = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = id
cJ:
	ie = *(*int32)(unsafe.Add(a, _consts[85]))
	if ie != n {
		goto ab
	}
	ig = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = ig
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*float64)(unsafe.Add(a, uint32(l0))) = bA
	goto z
cB:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d4
	cf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cf
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ak
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gm
	Fn2166(m, b+1728, b+160, b+144, b+128)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto cC
aw:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gt
	Fn1507(m, b+1760, b+976)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto ax
ay:
	if !(85 <= uint32(W)) {
		X = 2
		goto o
	}
	if !(87 <= uint32(W)) {
		X = 4
		goto o
	}
	if W == 90 {
		goto cK
	}
	dz = 8
cL:
	if W == 89 {
		goto cM
	}
	dA = dz
cN:
	X = dA
	goto o
cK:
	dz = 4
	goto cL
cM:
	dA = 2
	goto cN
H:
	if base.F64_lt(H, float64(0)) != 0 {
		goto cO
	}
	dB = 2147483647
cP:
	if base.F64_ne(H, H) != 0 {
		goto cQ
	}
	dC = dB
cR:
	bo = dC
	goto aA
az:
	if bn*X+aG <= aH {
		dD = bn
		goto aB
	}
	j = aN
	goto h
cO:
	dB = -2147483648
	goto cP
cQ:
	dC = 0
	goto cR
I:
	if base.F64_lt(j, float64(0)) != 0 {
		goto cS
	}
	dE = 2147483647
cT:
	if base.F64_ne(j, j) != 0 {
		goto cU
	}
	dF = dE
cV:
	bp = dF
	goto G
cS:
	dE = -2147483648
	goto cT
cU:
	dF = 0
	goto cV
J:
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cm
	cn = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cn
	gx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cm
	Fn1760(m, b+1760, b+960, b+944)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto aC
aD:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gB
	Fn1515(m, b+1776, b+928)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	I = iZ
	goto aE
aG:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gH
	dH = b + 1744
	aI = b + 912
	ip = m.G0
	Y = ip - 16
	m.G0 = Y
	aP = *(*float64)(unsafe.Add(a, uint32(b+896)))
	K = base.F64_add(aP, float64(1))
	i0 = *(*float64)(unsafe.Add(a, uint32(b+880)))
	if base.F64_eq(i0, float64(0)) != 0 {
		aR = K
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	i1 = *(*float64)(unsafe.Add(a, uint32(aI)))
	dJ = base.I32_trunc_sat_f64_u(i1)
	dK = *(*int32)(unsafe.Add(a, uint32(dI+dJ)))
	if dK != -1 {
		dL = dK
		goto cW
	}
	gI = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = gJ
	iq = Fn1659(m, Y)
	a = m.M
	dL = iq
cW:
	if base.F64_ge(K, base.F64_convert_i32_s(dL)) != 0 {
		aR = K
		goto u
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if ir != 67 {
		aR = K
		goto u
	}
	aQ = base.F64_add(base.F64_add(aP, aP), base.F64_convert_i32_u(dJ))
	if base.F64_gt(aQ, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(aQ, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	dM = base.I32_trunc_sat_f64_s(aQ)
cX:
	dN = dI + dM
	it = int32(*(*uint16)(unsafe.Add(a, uint32(dN)+6)))
	if uint32((it+8192)&65535) < 64512 {
		goto cY
	}
	ea = base.F64_add(aP, float64(2))
cZ:
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(dN)+4)))
	if iu&64512 != 55296 {
		goto c0
	}
	eb = ea
c1:
	aR = eb
u:
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(dH))) = aR
	m.G0 = Y + 16
	goto aH
ac:
	is = Fn3685(m, aQ)
	a = m.M
	dM = is
	goto cX
cY:
	ea = K
	goto cZ
c0:
	eb = K
	goto c1
b:
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cq
	cr = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cr
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cq
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gO
	Fn1765(m, b+1760, b+864, b+848, b+832)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto g
K:
	if base.F64_lt(f, float64(0)) != 0 {
		goto c2
	}
	dO = 2147483647
c3:
	if base.F64_ne(f, f) != 0 {
		goto c4
	}
	dP = dO
c5:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dP
	goto g
c2:
	dO = -2147483648
	goto c3
c4:
	dP = 0
	goto c5
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b5, b, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aB, aC, W, G int32
	var cg, ch, ci, cj, E, ck, aD, H, aE, cl, cm, cn, co, d, aF, aG int32
	var X, I, cp, cq, cr, cs, F, ct, aH, J, aI, cu, K, cv, cw, cx int32
	var cy, cz, aJ, n, aK, Y, cA, cB, cC, cD, cE, cF, cG, cH, aL, aM int32
	var Z, cI, cJ, cK, cL, cM, cN, z, cO, cP, cQ, cR, cS, aN, o, aO int32
	var aa, cT, cU, cV, cW, cX, cY, cZ, aP, aQ, ab, c0, c1, c2, c3, c4 int32
	var c5, aR, aS, c6, aT, p, aU, ac, c7, c8, c9, da, db, dc, dd, aV int32
	var aW, ad, de, df, dg, dh, di, dj, aX, dk, dl, dm, dn, do, aY, aZ int32
	var ae, L, dp, dq, dr, ds, A, a0, dt, N, du, dv, dw, dx, a1, a2 int32
	var af, O, dy, dz, dA, dB, B, a3, dC, P, a4, a5, a6, q, a7, ag int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, a8 int32
	var dS, a9, ba, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bb, d3, bc int32
	var Q, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var c, ed, ee, ef, eg, eh, ei, ej, ek, el, em, ah, en, eo, ep, eq int64
	var er, es, et, eu, ev, C, bd, be, bf, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, r, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, bg, ai, eX, bh, eY, eZ, bi, D, R, e0, e1 int64
	var e2, e3, e4, e5, e6, s, e7, aj, bj, e8, e9, ak, bk, bl, fa, fb int64
	var fc, fd, bm, bn, fe, ff, fg, fh, fi, fj, f, fk, fl, fm, al, fn int64
	var fo, fp, fq, fr, t, fs, am, bo, ft, fu, an, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, u, fL, fM, ao, bp int64
	var fN, bq, br, fO, fP, bs, bt, fQ, fR, fS, S, bu, bv, fT, fU, fV int64
	var fW, v, fX, ap, bw, fY, fZ, aq, f0, f1, f2, f3, f4, f5, f6, f7 int64
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, w, gi, ar, bx, gj, by int64
	var bz, gk, gl, bA, bB, gm, gn, gp, T, gq, gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, j, x, gJ, as int64
	var bC, gK, gL, at, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, au, g4, g5, g6, bD, U, g7, g8, g9, ha int64
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var bE, bF, hr, bG, bH, bI, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, k, hD, hE, bJ, hF, hG, hH, hI, hJ, hK, hL, hM, bK, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int64
	var h5, h6, bL, h7, h8, h9, ia, ib, ic, bM, bN, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ip int64
	var bO, bP, i, iq, ir, is, it, iu, iv, h, iw, ix, bQ, iy, av, bR float64
	var e, g, iz, iA, aw, iB, iC, iD, bS, iE, ax, iF, iG, iH, bT, iI float64
	var V, bU, bV, bW, iJ, iK, bX, iL, ay, iM, iN, bY, iO, az, iP, iQ float64
	var bZ, l, iR, iS, b0, iT, aA, b1, iU, iV, iW, b2, b3, iX, y, iY float64
	var iZ, i0, i1, b4 float64
	_, _, _ = cu, cv, cO
	b5 = m.G0
	b = b5 - 6416
	m.G0 = b
	if 33030144 <= uint32(b+2224) {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b6-(b+2224)) < 131073 {
		goto v
	}
	Fn1428(m, b+2224)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eg
	Fn2375(m, b+2208, b+1728, b+1712)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ei
	Fn3808(m, b+2176, b+1696, 401504, 1717352)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = em
	Fn3808(m, b+4368, b+1680, 457720, 1717424)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ah
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = en
	if 1 < uint64(ah+-1) {
		goto aa
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto w
	}
x:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[15]))))
	W = aB * 12
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[16])))
	cg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[17])))
	if uint32(cg) <= uint32(G) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[16]))) = G + aC
	ch = *(*int32)(unsafe.Add(a, _consts[18]))
	ci = 72
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(G)>>4)))) = uint8(ci)
	E = G
ac:
	ck = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aD + E
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aE = E + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(H))) = ce
	base.MemoryFill(m, aD+aE, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(cf+E))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(E)
ad:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ev
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = C
	bd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = C
	be = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = C
	Fn2465(m, l0, b+1616, b+1600, b+1584)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cm == 0 {
		goto ae
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ez
	Fn1560(m, b+4368, b+1568, 457232, b+1552, 1717568, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eB
	co = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[15]))))
	X = aF * 12
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	cp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	if uint32(cp) <= uint32(I) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16]))) = I + aG
	cq = *(*int32)(unsafe.Add(a, _consts[18]))
	cr = 72
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(I)>>4)))) = uint8(cr)
	F = I
ag:
	ct = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aH + F
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 4
	aI = F + 16
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	base.MemoryFill(m, aH+aI, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(d+F))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(F)
	cu = base.B2i32(33030144 <= uint32(b+4368))
	i = float64(0)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = i
	K = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cv = base.B2i32(K != 72)
	if K != 72 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	iq = *(*float64)(unsafe.Add(a, uint32(l4)))
	cw = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iq))))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(cw)
ai:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if eE != 1 {
		goto z
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if eF != 1 {
		goto z
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	is = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_lt(ir, is) != 0 {
		goto A
	}
aj:
	id = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ij
	Fn2339(m, b+4368, b+1488, b+1472)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = il
	ea = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if ea == 0 {
		goto ak
	}
	im = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ip
	Fn1560(m, b+4368, b+1456, 401504, b+1440, 1717648, 1)
	a = m.M
	eb = m.ExcPending
	if eb == 0 {
		m.G0 = b + 6416
		return
	}
a:
	return
w:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = er
	Fn3808(m, b+2128, b+1648, 457720, 1717496)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = et
	Fn2252(m, b+2144, b+1632)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ad
aa:
	if ah == 0 {
		goto x
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ep
	cb = Fn3682(m, b+1664)
	a = m.M
	if cb == 0 {
		goto x
	}
	goto w
ab:
	cj = Fn3698(m, aC, 72)
	a = m.M
	E = cj
	goto ac
ae:
	Fn3696(m, 42, 363600)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cs = Fn3698(m, aG, 72)
	a = m.M
	F = cs
	goto ag
al:
	Fn3696(m, 42, 363600)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eD
	Fn2466(m, b+2144, b+1536)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto ai
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = i
	if K != 72 {
		goto am
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto B
	}
	n = base.I32_trunc_sat_f64_u(i)
an:
	if 2147483646 < uint32(n) {
		goto C
	}
	if base.F64_ne(i, base.F64_convert_i32_u(n)) != 0 {
		goto C
	}
	it = *(*float64)(unsafe.Add(a, uint32(l4)))
	aK = base.I32_trunc_sat_f64_u(it)
	Y = d + aK
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(cA) <= uint32(n) {
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(cB) <= uint32(n) {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+cC+n<<3)))
	if r == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(r) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = r
l:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ai
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eX
	if base.I32_wrap_i64(ai) != 0 {
		bi = ai
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(aK)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bh
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eY
	Fn2158(m, b+2080, b+1328, n)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	bi = eZ
ap:
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	D = bi
	h = iv
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = h
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = R
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = R
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = D
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e6
	Fn2470(m, b+2064, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if aL != 72 {
		goto ar
	}
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aM = base.I32_trunc_sat_f64_u(iw)
	Z = d + aM
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cI == 0 {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if cJ == 0 {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+cK)))
	if s == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(s) {
		goto as
	}
	ak = 1
	av = base.F64_reinterpret_i64(s)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = av
E:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fj
	bR = float64(0)
	e = bR
	g = bR
	f = 7
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = e
	z = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	cO = base.B2i32(z != 72)
	if z != 72 {
		goto au
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cP = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iz))))
	al = 1
	aw = base.F64_convert_i32_u(cP)
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = al
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = aw
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if fn != 1 {
		goto F
	}
	if al != 1 {
		goto F
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if base.F64_lt(iB, aw) != 0 {
		goto G
	}
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 != 72 {
		goto ax
	}
	if D != 1 {
		goto m
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto H
	}
	q = base.I32_trunc_sat_f64_u(h)
ay:
	if 2147483646 < uint32(q) {
		goto I
	}
	if base.F64_ne(h, base.F64_convert_i32_u(q)) != 0 {
		goto I
	}
	iR = *(*float64)(unsafe.Add(a, uint32(l3)))
	a7 = base.I32_trunc_sat_f64_u(iR)
	ag = d + a7
	dD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(dD) <= uint32(q) {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dE) <= uint32(q) {
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+dF+q<<3)))
	if x == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(x) {
		goto az
	}
	at = 1
	aA = base.F64_reinterpret_i64(x)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aA
n:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = au
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g4
	if au&4294967167 == 67 {
		goto aA
	}
	bG = au & 4294967295
aB:
	if base.I32_wrap_i64(bG) != 0 {
		goto o
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.I32_trunc_sat_f64_u(iW) != 0 {
		goto o
	}
	y = g
	k = f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hD
	dX = Fn3682(m, b+768)
	a = m.M
	if dX == 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = y
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2120)))
	if 33030144 <= uint32(b+4368) {
		goto K
	}
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dY-(b+4368)) < 131073 {
		goto K
	}
	Fn1428(m, b+4368)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
K:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = bJ
	if hE != 72 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 1
	d0 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iY))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(d0)
aE:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hM
	Fn2467(m, b+4336, b+736, b+720, b+704)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
aC:
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if base.I32_wrap_i64(D) != 1 {
		goto aF
	}
	bb = base.I32_wrap_i64(bK)
	if bb == 72 {
		goto aG
	}
	if bb != 0 {
		goto aH
	}
	Fn3696(m, 42, 363600)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eJ
	cy = Fn3802(m, b+1520, b+1504)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != -1 {
		goto aj
	}
	goto A
k:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = bg
	goto l
p:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	D = eW
	h = iu
	goto aq
am:
	if K&-129 != 67 {
		goto aI
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eR
	Fn1680(m, b+4368, b+1392, b+1376)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto p
B:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aJ
	}
	aJ = 0
aK:
	n = aJ
	goto an
aJ:
	aJ = -1
	goto aK
C:
	eK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eN
	Fn2472(m, b+4368, b+1360, b+1344)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto p
ao:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto l
aI:
	eS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eV
	Fn2472(m, b+4368, b+1424, b+1408)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto p
ar:
	if aL&-129 != 67 {
		goto aL
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bl
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bl
	Fn1680(m, b+4368, b+1216, b+1200)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fd
	goto E
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aM)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bj
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e8
	Fn2158(m, b+4368, b+1184, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	ak = e9
	av = iy
	goto D
as:
	if s&4398046511104 == 0 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	ix = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	aj = e7
	bQ = ix
aN:
	if base.I32_wrap_i64(aj) != 0 {
		ak = aj
		av = bQ
		goto D
	}
	goto e
aM:
	aj = int64(uint64(s)>>43) & 255
	bQ = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto aN
aL:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bn
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bn
	Fn2472(m, b+4368, b+1248, b+1232)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fh
	goto E
au:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fl
	Fn2466(m, b+4368, b+1168)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	al = fm
	aw = iA
	goto av
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = e
	if z != 72 {
		goto aO
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto L
	}
	o = base.I32_trunc_sat_f64_u(e)
aP:
	if 2147483646 < uint32(o) {
		goto M
	}
	if base.F64_ne(e, base.F64_convert_i32_u(o)) != 0 {
		goto M
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	aO = base.I32_trunc_sat_f64_u(iC)
	aa = d + aO
	cT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(cT) <= uint32(o) {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(cU) <= uint32(o) {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+cV+o<<3)))
	if t == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(t) {
		goto aQ
	}
	an = 1
	ax = base.F64_reinterpret_i64(t)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = ax
q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if aP != 72 {
		goto aR
	}
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aQ = base.I32_trunc_sat_f64_u(iF)
	ab = d + aQ
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c0 == 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if c1 == 0 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+c2)))
	if u == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(u) {
		goto aS
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bv = fL
	bV = base.F64_reinterpret_i64(u)
	bW = iG
aT:
	if bv != 1 {
		l = g
		j = f
		goto b
	}
	if base.F64_eq(bV, bW) != 0 {
		goto r
	}
	l = g
	j = f
b:
	e = base.F64_add(e, float64(1))
	g = l
	f = j
	goto at
F:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fr
	cR = Fn3802(m, b+1152, b+1136)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != -1 {
		goto aw
	}
	goto G
aO:
	if z&-129 != 67 {
		goto aU
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fC
	Fn1680(m, b+4368, b+496, b+480)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fE
	goto q
L:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aV
	}
	aN = 0
aW:
	o = aN
	goto aP
aV:
	aN = -1
	goto aW
M:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fy
	Fn2472(m, b+2032, b+464, b+448)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto q
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(aO)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bo
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ft
	Fn2158(m, b+4368, b+432, o)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	an = fu
	ax = iE
	goto N
aQ:
	if t&4398046511104 == 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	am = fs
	bS = iD
aY:
	if base.I32_wrap_i64(am) != 0 {
		an = am
		ax = bS
		goto N
	}
	goto g
aX:
	am = int64(uint64(t)>>43) & 255
	bS = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto aY
aU:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fI
	Fn2472(m, b+4368, b+528, b+512)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fK
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = e
	if z != 72 {
		goto aZ
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto O
	}
	p = base.I32_trunc_sat_f64_u(e)
a0:
	if 2147483646 < uint32(p) {
		goto P
	}
	if base.F64_ne(e, base.F64_convert_i32_u(p)) != 0 {
		goto P
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	aU = base.I32_trunc_sat_f64_u(iJ)
	ac = d + aU
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(c7) <= uint32(p) {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(c8) <= uint32(p) {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+c9+p<<3)))
	if v == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(v) {
		goto a1
	}
	aq = 1
	ay = base.F64_reinterpret_i64(v)
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = ay
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if aV != 72 {
		goto a2
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aW = base.I32_trunc_sat_f64_u(iM)
	ad = d + aW
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(de) < 2 {
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(df) < 2 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+dg)+8))
	if w == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(w) {
		goto a3
	}
	T = 1
	az = base.F64_reinterpret_i64(w)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gq
	aX = 0
	dk = Fn3788(m, b+112, aX, aX)
	a = m.M
	if dk != 0 {
		goto a4
	}
	if 33030144 <= uint32(b+4368) {
		goto S
	}
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dl-(b+4368)) < 131073 {
		goto S
	}
	Fn1428(m, b+4368)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
S:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gu
	Fn2269(m, b+4352, b+48, b+32)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if gv != 1 {
		goto a5
	}
	iP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	if base.F64_eq(iP, float64(-1)) != 0 {
		l = g
		j = f
		goto b
	}
a5:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gx
	do = 2
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[15]))))
	ae = aY * 12
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[16])))
	dp = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[17])))
	if uint32(dp) <= uint32(L) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[16]))) = L + aZ
	dq = *(*int32)(unsafe.Add(a, _consts[18]))
	dr = 72
	*(*uint8)(unsafe.Add(a, uint32(dq+int32(uint32(L)>>4)))) = uint8(dr)
	A = L
a7:
	a0 = 0
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	N = dt + A
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = a0
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gz
	Fn3770(m, A, 0, b+16)
	a = m.M
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b))) = gB
	Fn3770(m, A, 1, b)
	a = m.M
	bZ = base.F64_convert_i32_u(A)
a8:
	l = bZ
	j = 72
	goto b
a9:
	aR = base.I32_wrap_i64(bu)
	aS = base.I32_wrap_i64(S)
	if aS&-129 != 67 {
		goto ba
	}
	if aR&-129 == 67 {
		goto bb
	}
ba:
	if aS != aR {
		l = g
		j = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(bU) {
		goto r
	}
	l = g
	j = f
	goto b
T:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if S != 1 {
		goto a9
	}
	bv = bu
	bV = V
	bW = bU
	goto aT
t:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	S = fS
	V = iI
	goto T
aR:
	if aP&-129 != 67 {
		goto bc
	}
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bq
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = br
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	Fn1680(m, b+4368, b+384, b+368)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto t
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(aQ)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fN
	Fn2158(m, b+4368, b+352, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto t
aS:
	if u&4398046511104 == 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	ao = fM
	bT = iH
be:
	if base.I32_wrap_i64(ao) != 0 {
		S = ao
		V = bT
		goto T
	}
	goto h
bd:
	ao = int64(uint64(u)>>43) & 255
	bT = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto be
bc:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bt
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	Fn2472(m, b+4368, b+416, b+400)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto t
bb:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fW
	c6 = Fn3789(m, b+336, b+320)
	a = m.M
	if c6 == 0 {
		l = g
		j = f
		goto b
	}
	goto r
aZ:
	if z&-129 != 67 {
		goto bf
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f9
	Fn1680(m, b+4368, b+272, b+256)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gb
	goto s
O:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bg
	}
	aT = 0
bh:
	p = aT
	goto a0
bg:
	aT = -1
	goto bh
P:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f3
	Fn2472(m, b+4368, b+240, b+224)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f5
	goto s
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(aU)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fY
	Fn2158(m, b+4368, b+208, p)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	aq = fZ
	ay = iL
	goto Q
a1:
	if v&4398046511104 == 0 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	ap = fX
	bX = iK
bj:
	if base.I32_wrap_i64(ap) != 0 {
		aq = ap
		ay = bX
		goto Q
	}
	goto i
bi:
	ap = int64(uint64(v)>>43) & 255
	bX = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto bj
bf:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gf
	Fn2472(m, b+4368, b+304, b+288)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gh
	goto s
u:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	T = gp
	az = iO
	goto R
a2:
	if aV&-129 != 67 {
		goto bk
	}
	by = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = by
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bz
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn1680(m, b+4368, b+160, b+144)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto u
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(aW)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gj
	Fn2158(m, b+4368, b+128, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto u
a3:
	if w&4398046511104 == 0 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	ar = gi
	bY = iN
bm:
	if base.I32_wrap_i64(ar) != 0 {
		T = ar
		az = bY
		goto R
	}
	goto j
bl:
	ar = int64(uint64(w)>>43) & 255
	bY = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto bm
bk:
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bA
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bB
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	Fn2472(m, b+4368, b+192, b+176)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto u
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = 4648137027911417856
	if 33030144 <= uint32(b+4368) {
		goto U
	}
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(du-(b+4368)) < 131073 {
		goto U
	}
	Fn1428(m, b+4368)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
U:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gF
	Fn2269(m, b+4352, b+96, b+80)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if gG != 1 {
		goto bn
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	if base.F64_eq(iQ, float64(-1)) != 0 {
		l = g
		j = f
		goto b
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4648137027911417856
	dx = 2
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[15]))))
	af = a1 * 12
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17])))
	if uint32(dy) <= uint32(O) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16]))) = O + a2
	dz = *(*int32)(unsafe.Add(a, _consts[18]))
	dA = 72
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(O)>>4)))) = uint8(dA)
	B = O
bp:
	a3 = 0
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	P = dC + B
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = a3
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gI
	Fn3770(m, B, 0, b+64)
	a = m.M
	a4 = d + B
	*(*int32)(unsafe.Add(a, uint32(a4))) = 2
	*(*int64)(unsafe.Add(a, uint32(a4)+24)) = -536561674354688
	bZ = base.F64_convert_i32_u(B)
	goto a8
a6:
	ds = Fn3698(m, aZ, 72)
	a = m.M
	A = ds
	goto a7
bo:
	dB = Fn3698(m, a2, 72)
	a = m.M
	B = dB
	goto bp
m:
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g1
	Fn2472(m, b+4368, b+1088, b+1072)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g3
	goto n
ax:
	if a5&-129 != 67 {
		goto m
	}
	if D != 1 {
		goto m
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gV
	Fn1680(m, b+4368, b+1120, b+1104)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gX
	goto n
H:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bq
	}
	a6 = 0
br:
	q = a6
	goto ay
bq:
	a6 = -1
	goto br
I:
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gP
	Fn2472(m, b+4368, b+1056, b+1040)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gR
	goto n
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(a7)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bC
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gK
	Fn2158(m, b+4368, b+1024, q)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	at = gL
	aA = iT
	goto J
az:
	if x&4398046511104 == 0 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	iS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	as = gJ
	b0 = iS
bt:
	if base.I32_wrap_i64(as) != 0 {
		at = as
		aA = b0
		goto J
	}
	goto f
bs:
	as = int64(uint64(x)>>43) & 255
	b0 = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto bt
o:
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if bI != 1 {
		goto bu
	}
	if bH != 1 {
		goto d
	}
	if base.F64_ne(b2, b3) != 0 {
		goto d
	}
	y = g
	k = f
	goto c
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4648137027911417856
	goto o
aA:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g6
	Fn2371(m, b+4368, b+1008)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	if base.I32_wrap_i64(bD) != 7 {
		goto bw
	}
	if base.I32_trunc_sat_f64_u(b1) == 0 {
		goto bx
	}
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = b1
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = U
	g7 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g7
	g8 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g8
	Fn2476(m, b+4352, b+992, b+976)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ha
	Fn3808(m, b+4336, b+960, 370960, 1708064)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = he
	Fn2472(m, b+4368, b+944, b+928)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	if dO != 0 {
		goto by
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	if base.I32_trunc_sat_f64_u(iU) == 0 {
		goto V
	}
by:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hi
	Fn2472(m, b+4304, b+912, b+896)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	if dQ != 0 {
		goto bz
	}
	iV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if base.I32_trunc_sat_f64_u(iV) == 0 {
		goto V
	}
bz:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hm
	Fn2472(m, b+4288, b+880, b+864)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ho
V:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hq
bx:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bE
	a8 = 0
	dS = Fn3788(m, b+848, a8, a8)
	a = m.M
	if dS != 0 {
		goto bv
	}
	hr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2008)))
	bG = hr
	goto aB
d:
	if 33030144 <= uint32(b+4368) {
		goto W
	}
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dU-(b+4368)) < 131073 {
		goto W
	}
	Fn1428(m, b+4368)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
W:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hz
	Fn2269(m, b+4352, b+800, b+784)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if hA != 1 {
		goto bA
	}
	iX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	if base.F64_eq(iX, float64(-1)) != 0 {
		y = g
		k = f
		goto c
	}
bA:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hC
	y = float64(0)
	k = 7
	goto c
bu:
	a9 = base.I32_wrap_i64(bH)
	ba = base.I32_wrap_i64(bI)
	if ba&-129 != 67 {
		goto bB
	}
	if a9&-129 == 67 {
		goto bC
	}
bB:
	if ba != a9 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(b2) != base.I32_trunc_sat_f64_u(b3) {
		goto d
	}
	y = g
	k = f
	goto c
bC:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hv
	dT = Fn3789(m, b+832, b+816)
	a = m.M
	if dT != 0 {
		y = g
		k = f
		goto c
	}
	goto d
aD:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hG
	Fn2466(m, b+4352, b+752)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto aE
aF:
	if bK == 0 {
		goto al
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ic
	Fn1765(m, b+4368, b+688, b+672, b+656)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bM
	i = base.F64_add(i, float64(1))
	goto y
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = b4
	i = base.F64_add(i, float64(1))
	goto y
aH:
	h0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h5
	Fn1765(m, b+4368, b+576, b+560, b+544)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	bL = h6
	b4 = i1
	goto X
aG:
	iZ = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	Q = base.I32_trunc_sat_f64_u(h)
bD:
	if 2147483646 < uint32(Q) {
		goto Z
	}
	if base.F64_ne(h, base.F64_convert_i32_u(Q)) != 0 {
		goto Z
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hO
	Fn3773(m, base.I32_trunc_sat_f64_u(iZ), Q, b+592)
	a = m.M
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hQ
bE:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bL = hZ
	b4 = i0
	goto X
Y:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bF
	}
	bc = 0
bG:
	Q = bc
	goto bD
bF:
	bc = -1
	goto bG
Z:
	hR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hW
	Fn1765(m, b+4368, b+640, b+624, b+608)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hY
	goto bE
ak:
	Fn3696(m, 42, 363600)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}

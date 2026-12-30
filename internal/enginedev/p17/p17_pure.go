package p17

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p16"
	"unsafe"
)

func Fn1266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, L, N, O, P, Q, k, R, S, T, U, h int32
	var V, W, X, Y, Z, aa int32
	var c, ab, ac, i, p, ad, ae, af, ag, e, ah, ai, aj, ak, al, l int64
	var f, am, an, q, r, ao, ap, aq, ar, as, at, s, au, av, t, aw int64
	var ax, ay, az, aA, aB, u, aC, aD, aE, n, aF, aG, aH, aI, v, aJ int64
	var w, x, aK, aL, aM, aN, aO, aP, aQ, aR, y, z, A, aS, aT, aU int64
	var B int64
	var C, D, g, E, aV, j, aW, d, F, aX, aY, aZ, o, G, a0, a1 float64
	H = m.G0
	b = H - 2624
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+560)) < 131073 {
		goto e
	}
	Fn1427(m, b+560)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	Fn3806(m, b+544, b+384, 80, 1087208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l2))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	if 1 < uint64(i+-1) {
		goto m
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+544))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto f
	}
g:
	aW = *(*float64)(unsafe.Add(a, uint32(b)+528))
	d = aW
n:
	f = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = d
	if 1 < uint64(f+-1) {
		goto o
	}
	F = float64(0)
	if base.F64_gt(d, F)|base.F64_lt(d, F) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4680545682895929344
c:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
p:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	t = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	Fn1710(m, b+528, b+256, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aw != 1 {
		goto j
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ax != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	aX = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aY = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(aX, aY)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	h = U + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	aZ = *(*float64)(unsafe.Add(a, uint32(h)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn2471(m, b+2608, b+192, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	n = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = o
	if 1 < uint64(n+-1) {
		goto r
	}
	G = float64(0)
	if base.F64_gt(o, G)|base.F64_lt(o, G) != 1 {
		goto b
	}
k:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2624
	return
a:
	return
f:
	af = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	Fn3806(m, b+2608, b+352, 84520, 1087280)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = g
	if 1 < uint64(e+-1) {
		goto s
	}
	E = float64(0)
	if base.F64_gt(g, E)|base.F64_lt(g, E) != 1 {
		goto d
	}
	l = e
	j = g
l:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = j
	d = j
	goto n
m:
	if i == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	L = Fn3680(m, b+368)
	a = m.M
	if L == 0 {
		goto g
	}
	goto f
d:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	Fn3806(m, b+512, b+320, 368, 1087352)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+512))
	l = al
	j = aV
	goto l
s:
	if e == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	O = Fn3680(m, b+336)
	a = m.M
	if O != 0 {
		l = e
		j = g
		goto l
	}
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	k = base.I32_wrap_i64(f)
	if k < 6 {
		goto c
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(d) == 0)&base.B2i32(k == 7) != 0 {
		goto c
	}
	if k|128 == 195 {
		goto c
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	r = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	Fn1765(m, b+2608, b+288, b+272)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	goto p
o:
	if f == 0 {
		goto i
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	Q = Fn3680(m, b+304)
	a = m.M
	if Q == 0 {
		goto i
	}
	goto h
j:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	Fn1974(m, b+496, b+224, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto q
b:
	aH = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn3806(m, b+2608, b+144, 84560, 1087424)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a0
	v = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	Fn3806(m, b+480, b+128, 84576, 1087496)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	x = 4680549531186626560
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	Fn3633(m, b+2608, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(h)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a1
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	A = int64(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn2466(m, b+2608, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto k
r:
	if n == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	W = Fn3680(m, b+160)
	a = m.M
	if W != 0 {
		goto k
	}
	goto b
	goto b
}
func Fn1314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, ip, b, en, eo, g, d, f, h, p, q, r, t, u, v, w int32
	var x, y, z, B, S, T, cz, cI, cJ, cK, c4, c5, c6, ep, iq, ir int32
	var eq, c, cL, cM, i, j, is, er, k, l, n, cA, o, cN, it, c7 int32
	var iu, cB, cO, c8, iv, c9, iw, ix, es, iy, da, iz, iA, iB, iC, iD int32
	var iE, iF, iG, et, eu, iH, ev, iI, db, ew, ex, iJ, ey, iK, dc, ez int32
	var eA, iL, eB, iM, dd, eC, eD, iN, eE, iO, de, eF, eG, iP, eH, iQ int32
	var df, eI, eJ, iR, eK, iS, dg, eL, eM, iT, iU, iV, eN, eO, iW, eP int32
	var iX, dh, eQ, eR, iY, eS, iZ, di, eT, eU, i0, eV, i1, dj, eW, eX int32
	var i2, eY, i3, dk, eZ, e0, i4, e1, i5, dl, e2, e3, i6, e4, i7, dm int32
	var e5, e6, i8, i9, e7, e8, e9, dn, cP, ja, jb, jc, bm, cQ, fa, fb int32
	var jd, fc, je, do, fd, fe, jf, ff, jg, jh, ji, jj, fg, fh, jk, fi int32
	var jl, dp, fj, fk, jm, fl, jn, dq, fm, fn, jo, fo, jp, dr, fp, fq int32
	var jq, fr, jr, ds, fs, ft, js, fu, jt, dt, fv, fw, ju, av, aw, jv int32
	var jw, jx, fx, du, aA, fy, fz, jy, jz, fA, dv, fB, bi, bj, bk, jA int32
	var jB, jC, bp, bq, jD, bB, bC, jE, jF, bD, fC, bI, bJ, jG, dw, fD int32
	var cC, jH, dx, fE, dy, fF, jI, fG, fH, fI, jJ, jK, fJ, dz, dA, cD int32
	var fK, jL, jM, fL, jN, fM, jO, fN, fO, aB, aT, aU, aC, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aV, aW, aD, aE, aX, aF, aP, aY, aZ, a0, ab int32
	var dB, jP, jQ, fP, jR, jS, fQ, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var bK, bL, b9, bl, bM, bN, Z, j2, j3, cR, cS, fR, cE, cT, j4, fS int32
	var j5, fT, fU, dC, fV, fW, j6, dD, j7, j8, j9, ka, kb, kc, kd, ke int32
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int32
	var kv, kw int32
	var cU, s, U, V, dE, dF, dG, e, kx, ac, ky, fX, kz, Y, aa, dH float64
	var fY, dI, fZ, kA, kB, f0, f1, dJ, f2, kC, kD, f3, f4, kE, br, bs float64
	var bt, kF, kG, bu, bv, bw, kH, kI, bx, kJ, f5, kK, bn, by, ax, kL float64
	var ay, ca, f6, dK, f7, f8, cb, f9, dL, ga, kM, kN, kO, kP, kQ, bE float64
	var gb, kR, bO, gc, dM, gd, kS, bP, ge, dN, gf, gg, aQ, aR, aS, az float64
	var kT, kU, cc, cd, ce, bo, kV, kW, kX, kY, kZ, k0, k1, dO, dP, k2 float64
	var k3, k4, k5, k6, k7 float64
	var aG, C, F, I, L, P, D, G, J, N, Q, W, A, E, H, K int64
	var O, R, X, k8, k9, la, lb, cV, gh, cW, gi, lc, gj, gk, cX, cY int64
	var ld, le, lf, lg, lh, li, lj, lk, dQ, ll, lm, ln, lo, lp, gl, lq int64
	var lr, ls, lt, lu, lv, lw, lx, gm, ly, lz, gn, gp, lA, lB, lC, gq int64
	var gr, gs, gt, gu, gv, gw, gx, bz, dR, gy, gz, gA, gB, bF, dS, gC int64
	var gD, gE, gF, bQ, dT, gG, gH, gI, gJ, cf, dU, gK, gL, gM, gN, cF int64
	var dV, gO, gP, gQ, gR, cZ, dW, lD, lE, lF, lG, lH, lI, lJ, gS, gT int64
	var lK, lL, lM, gU, gV, gW, gX, gY, gZ, g0, bA, dX, g1, g2, g3, g4 int64
	var bG, dY, g5, g6, g7, g8, bR, dZ, g9, ha, hb, hc, cg, d0, hd, he int64
	var hf, hg, cG, d1, hh, hi, hj, hk, c0, d2, lN, lO, lP, lQ, lR, lS int64
	var lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma, hl, hm int64
	var hn, ho, hp, hq, hr, c1, hs, ht, mb, mc, md, me, mf, mg, hu, hv int64
	var hw, hx, hy, hz, hA, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, mh, mi, mj, mk, ml, mm, mn, mo, hB, hC, hD, mp, hE, hF, hG int64
	var hH, hI, hJ, bH, ef, hK, hL, hM, hN, bS, eg, hO, hP, hQ, hR, ch int64
	var eh, hS, hT, hU, hV, cH, ei, hW, hX, hY, hZ, c2, ej, mq, mr, ms int64
	var mt, mu, mv, mw, mx, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, ek, h0, h1, my, mz, mA, mB, mC, mD, mE int64
	var mF, mG, mH, mI, h2, mJ, mK, mL, h3, mM, h4, h5, h6, h7, h8, mN int64
	var mO, mP, mQ, h9, mR, ia, ib, ic, mS, mT, mU, mV, mW, mX, mY, id int64
	var mZ, m0, m1, m2, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, ie, m3, m4, ig, ih, m5, m6, m7, m8, ii, ij int64
	var m9, na, ik, nb, nc, nd, ne, nf, ng, il, nh, ni, nj, nk, nl, nm int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, el, nn, no, c3, np, nq, em, nr, ns, nt, nu, nv, nw, nx, ny int64
	var nz, nA, im, in, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM int64
	var nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2 int64
	var io int64
	_, _, _, _, _ = jI, jK, jL, jT, jV
	ad = 0
	cU = float64(0)
	aG = 0
	ip = m.G0
	b = ip - 6688
	m.G0 = b
	en = 33030144
	eo = -1
	g = ad
	d = ad
	f = ad
	h = ad
	p = ad
	q = ad
	s = cU
	r = ad
	t = ad
	u = ad
	v = ad
	w = ad
	x = ad
	y = ad
	z = ad
	B = ad
	S = ad
	U = cU
	T = ad
	C = aG
	V = cU
	F = aG
	I = aG
	L = aG
	P = aG
	D = aG
	G = aG
	J = aG
	N = aG
	Q = aG
	W = aG
	A = aG
	E = aG
	H = aG
	K = aG
	O = aG
	R = aG
	cz = ad
	cI = ad
	cJ = ad
	cK = ad
	c4 = ad
	c5 = ad
	c6 = ad
	dE = cU
	ep = ad
ah:
	if eo == 1 {
		aB = g
		aT = f
		aU = h
		aC = p
		aH = q
		aQ = s
		aI = r
		aJ = t
		aK = u
		aL = v
		aM = w
		aN = x
		aO = y
		aV = z
		aW = B
		aD = S
		aR = U
		aE = T
		a1 = C
		aS = V
		a2 = F
		a3 = I
		a4 = L
		a5 = P
		a6 = D
		a7 = G
		a8 = J
		a9 = N
		ba = Q
		bb = W
		bc = A
		bd = E
		be = H
		bf = K
		bg = O
		bh = R
		aX = cz
		aF = cI
		aP = cJ
		aY = cK
		aZ = c4
		a0 = c5
		ab = c6
		az = dE
		dB = ep
		goto k
	}
	if uint32(en) <= uint32(b+2224) {
		goto l
	}
	iq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(iq-(b+2224)) < 131073 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dE
	Fn1427(m, b+2224)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
l:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = X
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	c = eq + l1
	dF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	dG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.I64_extend_i32_u(cM)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.I64_extend_i32_u(cL) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = dF
	i = c + 9488
	j = c + 9480
	e = base.F64_convert_i32_u(l1)
	if cM != 1 {
		goto ai
	}
	if cL&255 != 1 {
		goto b
	}
	if base.F64_eq(dG, dF) != 0 {
		goto e
	}
b:
	kw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kw == 0 {
		goto aj
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n2
ak:
	m.G0 = b + 6688
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j5 = int32(m.ExcTag)
	nJ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if j5 == 0 {
		goto al
	}
	m.ExcPending = 1
am:
	return
m:
	el = 37
	*(*int64)(unsafe.Add(a, uint32(bl))) = el
	nn = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(bK))) = nn
	*(*int64)(unsafe.Add(a, uint32(bl))) = el
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(bl))) = el
	no = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+3984)))
	*(*int64)(unsafe.Add(a, uint32(bL))) = no
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = bo
	kV = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = kV
	kW = *(*float64)(unsafe.Add(a, uint32(Z)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = kW
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c3
	kX = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bV
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b6
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(b7)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cd
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(b8)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bo
	np = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	Fn2475(m, b+1216, b+136, b+120)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = em
	nr = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = nr
	kY = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[61]))) = kY
	*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[62]))) = uint8(em)
	if uint32(base.I32_wrap_i64(em)) < 3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bV
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b6
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(b7)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cd
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bo
	Fn3723(m, l1)
	a = m.M
an:
	if j2&255 != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(kX) != 0 {
		goto n
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = nt
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = bo
	nv = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = nv
	k0 = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = k0
	nw = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nw
	k1 = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = k1
	dO = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[65])))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[66]))))
	dP = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[67])))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.I64_extend_i32_u(cS)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.I64_extend_i32_u(cR) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = dO
	if cS != 1 {
		goto ap
	}
	cE = d
	cT = base.B2i32(cR&255 == 1) & base.F64_eq(dP, dO)
f:
	im = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_s(cT)
	in = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[73]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = in
	k2 = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[74])))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bV
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b6
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(b7)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cd
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(b8)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bo
	nB = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = in
	nI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nI
	Fn1100(m, b+1184, l1, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bl))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = bo
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[75]))))
	k3 = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(bN))) = k3
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(fS)
	if uint32(fS) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bV
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b6
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(b7)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cd
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bo
	Fn3723(m, l1)
	a = m.M
	goto b
k:
	if dB != 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(aP))) = 37
	*(*float64)(unsafe.Add(a, uint32(ab)+uint32(_consts[77]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[78]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = az
	if uint32(aD&255) < 3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	Fn3723(m, l1)
	a = m.M
ar:
	*(*int64)(unsafe.Add(a, uint32(aF))) = 37
	*(*float64)(unsafe.Add(a, uint32(ab)+uint32(_consts[79]))) = aS
	*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[80]))) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = az
	if uint32(aE&255) < 3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	Fn3723(m, l1)
	a = m.M
as:
	if uint32(en) <= uint32(b+4336) {
		goto o
	}
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(jP-(b+4336)) < 131073 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	Fn1427(m, b+4336)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
o:
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[81]))) = uint8(fP)
	ie = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[82]))) = ie
	*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[83]))) = uint8(fP)
	*(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[84]))) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = m4
	Fn3806(m, b+1280, b+280, 147936, 1318184)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ig
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = m8
	Fn69(m, b+1264, l1, b+264, b+248, b+232)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	ii = 37
	*(*int64)(unsafe.Add(a, uint32(aJ))) = ii
	*(*int64)(unsafe.Add(a, uint32(aB))) = ii
	ij = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[77]))) = ij
	fQ = 7
	*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[78]))) = uint8(fQ)
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[80]))) = uint8(fQ)
	*(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[79]))) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	Fn3723(m, l1)
	a = m.M
	jT = 0
	jU = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = jU + -1
at:
	*(*float64)(unsafe.Add(a, uint32(aI))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aC)
	if uint32(aC&255) < 3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	Fn3723(m, l1)
	a = m.M
au:
	*(*int64)(unsafe.Add(a, uint32(aF))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = az
	ik = int64(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*int64)(unsafe.Add(a, uint32(aK))) = ik
	kT = *(*float64)(unsafe.Add(a, uint32(aM)))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = kT
	if ik != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	Fn3694(m, 42, 85048)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = uint8(er)
	kx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = kx
	k = b + 2184
	l = b + 2200
	n = b + 2216
	if uint32(er) < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	Fn3723(m, l1)
	a = m.M
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	ac = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = ac
	cV = base.I64_extend_i32_u(cA)
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cV
	o = b + 2168
	cN = base.I32_trunc_sat_f64_u(ac)
	if cA != 7 {
		goto ax
	}
	if cN == 0 {
		ae = C
		af = F
		ag = I
		ah = L
		ai = P
		aj = D
		ak = G
		al = J
		am = N
		an = Q
		ao = W
		ap = A
		aq = E
		ar = H
		as = K
		at = O
		au = R
		goto d
	}
ax:
	gh = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gh
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = e
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gi
	ky = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gi
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cW
	Fn2475(m, b+2144, b+1128, b+1112)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = fX
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = uint8(c7)
	if uint32(c7) < 3 {
		cB = c7
		Y = fX
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	Fn3723(m, l1)
	a = m.M
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))))
	kz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	cB = iu
	Y = kz
ay:
	gj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gj
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gj
	aa = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aa
	gk = 255
	cX = base.I64_extend_i32_u(cB) & gk
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cX
	cY = base.I64_extend_i32_u(cO)
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cY
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	dH = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = base.I64_extend_i32_u(c8) & gk
	if 1 < uint32((c8+-1)&255) {
		goto az
	}
	fY = float64(0)
	c9 = base.F64_gt(dH, fY) | base.F64_lt(dH, fY) ^ 1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 2
	dI = base.F64_convert_i32_u(c9)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = dI
	fZ = float64(0)
	if base.F64_gt(dI, fZ)|base.F64_lt(dI, fZ) != 0 {
		goto aA
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if lf != 1 {
		goto q
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if lg != 1 {
		goto q
	}
	kA = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	kB = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	es = base.F64_le(kA, kB)
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(es)
aA:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dQ
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ll
	if 1 < uint64(dQ+-1) {
		goto aC
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	f1 = float64(0)
	if base.F64_gt(f0, f1)|base.F64_lt(f0, f1) != 1 {
		goto g
	}
	ae = C
	af = F
	ag = I
	ah = L
	ai = P
	aj = D
	ak = G
	al = J
	am = N
	an = Q
	ao = W
	ap = A
	aq = E
	ar = H
	as = K
	at = O
	au = R
d:
	ek = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ek
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ek
	ax = *(*float64)(unsafe.Add(a, uint32(c)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	h0 = 255
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(av) & h0
	h1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ek
	kL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = h1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))))
	ay = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(aw) & h0
	if h1 != 9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	my = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mz
	Fn1996(m, b+2208, b+472)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
aE:
	mE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if mE != 1 {
		goto aF
	}
	fx = b + 2208
aG:
	ca = *(*float64)(unsafe.Add(a, uint32(fx)))
	if base.F64_lt(base.F64_abs(ca), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	aA = B
	fy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ca))
aI:
	fz = fy & 8772
	if fz != 0 {
		goto aJ
	}
	f8 = float64(0)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mH = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mI
	Fn3806(m, b+1424, b+440, 148856, 1300688)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h2
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = mJ
	if h2 != 1 {
		goto aL
	}
	fA = b + 2208
aM:
	cb = *(*float64)(unsafe.Add(a, uint32(fA)))
	if base.F64_lt(base.F64_abs(cb), float64(9.223372036854776e+18)) == 0 {
		goto aN
	}
	fB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
	bi = z
aO:
	if fB&8772|fz == 0 {
		bT = g
		bU = f
		bV = h
		bW = p
		bX = q
		cc = s
		bY = r
		bZ = t
		b0 = u
		b1 = v
		b2 = w
		b3 = x
		b4 = y
		b5 = bi
		b6 = aA
		b7 = aw
		cd = ay
		b8 = av
		ci = ae
		ce = ax
		cj = af
		ck = ag
		cl = ah
		cm = ai
		cn = aj
		co = ak
		cp = al
		cq = am
		cr = an
		cs = ao
		ct = ap
		cu = aq
		cv = ar
		cw = as
		cx = at
		cy = au
		bK = o
		bL = k
		b9 = l
		bl = n
		bM = i
		bN = j
		Z = c
		bo = e
		goto m
	}
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h3
	kM = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	bj = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	bk = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h3
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mM
	Fn3806(m, b+1392, b+408, 85752, 1300760)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = h4
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(bj))))
	kN = *(*float64)(unsafe.Add(a, uint32(bk)))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h6
	if h6 != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	Fn3694(m, 42, 85048)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto c
ai:
	if cM&127 != 67 {
		goto aQ
	}
	if cL&127 == 67 {
		goto aR
	}
aQ:
	if cM != cL&255 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(dG) == base.I32_trunc_sat_f64_u(dF) {
		goto e
	}
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lb
	is = Fn3787(m, b+1160, b+1144)
	a = m.M
	if is == 0 {
		goto b
	}
	goto e
az:
	if c8&255 == 0 {
		c9 = 1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = le
	iv = Fn3680(m, b+1096)
	a = m.M
	c9 = base.B2i32(iv == 0)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lk
	iw = Fn3800(m, b+1080, b+1064)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	es = base.B2i32(iw < 1)
	goto aB
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	dJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = base.I64_extend_i32_u(da) & 255
	if 1 < uint32((da+-1)&255) {
		goto aS
	}
	f2 = float64(0)
	if base.F64_gt(dJ, f2)|base.F64_lt(dJ, f2) == 1 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mn = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mn
	mo = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mo
	Fn3806(m, b+2080, b+568, 84560, 1300472)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hC
	Fn3806(m, b+1552, b+552, 135360, 1300544)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	hD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hD
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = e
	kK = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	mp = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	bn = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hD
	hE = base.I64_extend_i32_u(fg)
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = mp
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = kK
	by = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	hF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hF
	switch cA + -1 {
	case 0:
		goto aT
	default:
	case 3:
		goto aU
	}
aV:
	bH = P
	ef = cV<<43 | base.I64_extend_i32_u(cN) | -2251799813685248
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ef
	switch cO + -1 {
	case 0:
		goto aW
	default:
	case 3:
		goto aX
	}
aY:
	bS = L
	eg = cY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eg
	switch cB&255 + -1 {
	case 0:
		goto aZ
	default:
	case 3:
		goto a0
	}
a1:
	ch = I
	eh = cX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eh
	switch fg + -1 {
	case 0:
		goto a2
	default:
	case 3:
		goto a3
	}
a4:
	cH = F
	ei = hE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bn)) | -2251799813685248
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ei
	switch fh + -1 {
	case 0:
		goto a5
	default:
	case 3:
		goto a6
	}
a7:
	c2 = C
	ej = base.I64_extend_i32_u(fh)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(by)) | -2251799813685248
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = -536561674195632
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mv
	Fn2513(m, b+1536, b+536, b+520, b+504, 6, b+1472)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = mx
	ae = c2
	af = cH
	ag = ch
	ah = bS
	ai = bH
	aj = D
	ak = G
	al = J
	am = N
	an = Q
	ao = W
	ap = A
	aq = E
	ar = H
	as = K
	at = O
	au = R
	goto d
aC:
	if dQ == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ln
	iy = Fn3680(m, b+1048)
	a = m.M
	if iy != 0 {
		ae = C
		af = F
		ag = I
		ah = L
		ai = P
		aj = D
		ak = G
		al = J
		am = N
		an = Q
		ao = W
		ap = A
		aq = E
		ar = H
		as = K
		at = O
		au = R
		goto d
	}
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = e
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gl
	kC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = kC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gl
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = lq
	Fn3806(m, b+1856, b+1016, 145608, 1300040)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = lr
	kD = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	ls = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ls
	lt = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lt
	Fn3806(m, b+2032, b+1000, 84560, 1300112)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = lv
	Fn3806(m, b+2016, b+984, 135360, 1300184)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if iD != 6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = lx
	Fn1927(m, b+1840, b+888)
	a = m.M
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(gm+-1) {
		goto a9
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	f4 = float64(0)
	if base.F64_gt(f3, f4)|base.F64_lt(f3, f4) == 1 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lT = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lT
	lU = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = lU
	Fn3806(m, b+1984, b+776, 84560, 1300400)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	lV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = lV
	kH = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = kH
	lW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = lW
	kI = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	e8 = 72
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(e7<<1)+uint32(_consts[103]))))
	dn = e7 * 12
	cP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[104])))
	ja = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[105])))
	if uint32(ja) <= uint32(cP) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[104]))) = cP + e9
	jb = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*uint8)(unsafe.Add(a, uint32(jb+int32(uint32(cP)>>4)))) = uint8(e8)
	bm = cP
bb:
	cQ = eq + bm
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = bm + 16
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lY
	Fn3768(m, bm, fa, b+760)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l4
	Fn3768(m, bm, 1, b+744)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l6
	Fn3768(m, bm, 2, b+728)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l8
	Fn3768(m, bm, 3, b+712)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ma
	Fn3768(m, bm, 4, b+696)
	a = m.M
	hl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hl
	hm = 4684705135383805952
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hm
	fb = b + 680
	bx = *(*float64)(unsafe.Add(a, uint32(fb)))
	hn = *(*int64)(unsafe.Add(a, uint32(fb)+8))
	ho = hn + -1
	if 3 < uint64(ho) {
		goto h
	}
	switch base.I32_wrap_i64(ho) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bc
	}
	hp = base.I64_reinterpret_f64(bx)
	if 18444492273895866367 < uint64(hp) {
		goto bd
	}
	hq = hp
be:
	c1 = hq
A:
	jf = *(*int32)(unsafe.Add(a, _consts[1]))
	ff = jf + bm
	*(*int32)(unsafe.Add(a, uint32(ff))) = 6
	if c1 == 0 {
		goto bf
	}
	hs = c1
bg:
	*(*int64)(unsafe.Add(a, uint32(ff+40)+16)) = hs
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 6
	ht = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = base.F64_convert_i32_u(bm)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ht
	Fn1776(m, b+1688, b+664, b+648, b+632)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+1688))
	hu = A
	hv = E
	hw = H
	hx = K
	hy = O
	hz = R
	f5 = kJ
	hA = mg
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hA
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = f5
	d3 = D
	d4 = G
	d5 = J
	d6 = N
	d7 = Q
	d8 = W
	d9 = hu
	ea = hv
	eb = hw
	ec = hx
	ed = hy
	ee = hz
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mm
	Fn2464(m, b+2096, b+616, b+600, b+584)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ae = C
	af = F
	ag = I
	ah = L
	ai = P
	aj = d3
	ak = d4
	al = d5
	am = d6
	an = d7
	ao = d8
	ap = d9
	aq = ea
	ar = eb
	as = ec
	at = ed
	au = ee
	goto d
aS:
	if da&255 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lp
	iz = Fn3680(m, b+1032)
	a = m.M
	if iz == 0 {
		goto s
	}
	goto r
a8:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gT
	Fn3806(m, b+1656, b+968, 86128, 1684592)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = lK
	kG = *(*float64)(unsafe.Add(a, uint32(b)+1656))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = kG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lL = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lL
	lM = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = lM
	Fn3806(m, b+1640, b+952, 84560, 1684664)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	gU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gU
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1640))
	bv = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	bw = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	gW = gV + -1
	if 3 < uint64(gW) {
		goto i
	}
	switch base.I32_wrap_i64(gW) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bj
	}
	gX = base.I64_reinterpret_f64(bu)
	if 18444492273895866367 < uint64(gX) {
		goto bk
	}
	gY = gX
bl:
	bA = W
	dX = gY
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dX
	switch cA + -1 {
	case 0:
		goto bm
	default:
	case 3:
		goto bn
	}
bo:
	bG = Q
	dY = cV<<43 | base.I64_extend_i32_u(cN) | -2251799813685248
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dY
	switch cO + -1 {
	case 0:
		goto bp
	default:
	case 3:
		goto bq
	}
br:
	bR = N
	dZ = cY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dZ
	switch cB&255 + -1 {
	case 0:
		goto bs
	default:
	case 3:
		goto bt
	}
bu:
	cg = J
	d0 = cX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d0
	switch eO + -1 {
	case 0:
		goto bv
	default:
	case 3:
		goto bw
	}
bx:
	cG = G
	d1 = base.I64_extend_i32_u(eO)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bw)) | -2251799813685248
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d1
	switch eN + -1 {
	case 0:
		goto by
	default:
	case 3:
		goto bz
	}
bA:
	c0 = D
	d2 = base.I64_extend_i32_u(eN)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bv)) | -2251799813685248
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = -536561674195632
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lS
	Fn2513(m, b+2000, b+936, b+920, b+904, 7, b+1568)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	d3 = c0
	d4 = cG
	d5 = cg
	d6 = bR
	d7 = bG
	d8 = bA
	d9 = A
	ea = E
	eb = H
	ec = K
	ed = O
	ee = R
	goto bi
y:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gp
	Fn3806(m, b+1824, b+856, 86128, 1300256)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = lA
	kE = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = kE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lB = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lB
	lC = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lC
	Fn3806(m, b+1808, b+840, 84560, 1300328)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	gq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gq
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gq
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = e
	gr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gr
	br = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	bs = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	bt = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	gt = gs + -1
	if 3 < uint64(gt) {
		goto j
	}
	switch base.I32_wrap_i64(gt) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bB
	}
	gu = base.I64_reinterpret_f64(br)
	if 18444492273895866367 < uint64(gu) {
		goto bC
	}
	gv = gu
bD:
	bz = R
	dR = gv
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dR
	switch cA + -1 {
	case 0:
		goto bE
	default:
	case 3:
		goto bF
	}
bG:
	bF = O
	dS = cV<<43 | base.I64_extend_i32_u(cN) | -2251799813685248
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dS
	switch cO + -1 {
	case 0:
		goto bH
	default:
	case 3:
		goto bI
	}
bJ:
	bQ = K
	dT = cY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dT
	switch cB&255 + -1 {
	case 0:
		goto bK
	default:
	case 3:
		goto bL
	}
bM:
	cf = H
	dU = cX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dU
	switch et + -1 {
	case 0:
		goto bN
	default:
	case 3:
		goto bO
	}
bP:
	cF = E
	dV = base.I64_extend_i32_u(et)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bs)) | -2251799813685248
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dV
	switch eu + -1 {
	case 0:
		goto bQ
	default:
	case 3:
		goto bR
	}
bS:
	cZ = A
	dW = base.I64_extend_i32_u(eu)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bt)) | -2251799813685248
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = -536561674195632
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	lD = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = lI
	Fn2513(m, b+1792, b+824, b+808, b+792, 7, b+1720)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	kF = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	hu = cZ
	hv = cF
	hw = cf
	hx = bQ
	hy = bF
	hz = bz
	f5 = kF
	hA = lJ
	goto bh
a9:
	if gm == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	ly = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lz
	iE = Fn3680(m, b+872)
	a = m.M
	if iE == 0 {
		goto z
	}
	goto y
j:
	bz = R
	dR = gs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(br)) | -2251799813685248
	goto H
bB:
	if base.F64_ge(br, float64(0)) == 0 {
		goto bT
	}
	if base.F64_lt(br, float64(4.294967296e+09)) != 0 {
		goto j
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(br, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(br, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	ex = base.I32_trunc_sat_f64_u(base.F64_add(br, float64(-2.251799813685248e+15)))
bU:
	gx = base.I64_extend_i32_u(ex) | -2212217395085312
	bz = gx
	dR = gx
	goto H
bC:
	gv = 9221120237041090560
	goto bD
N:
	iH = 0
	ev = Fn3674(m, iH, 4)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, _consts[1]))
	db = ev + iI
	gw = base.I64_trunc_sat_f64_u(base.F64_abs(br))
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(db))) = base.F64_lt(br, float64(0))
	if uint64(gw) < 4294967296 {
		goto bV
	}
	ew = 2
bW:
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = ew
	ex = ev
	goto bU
bV:
	ew = 1
	goto bW
bF:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bX
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto bG
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(ac, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(ac, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	eA = base.I32_trunc_sat_f64_u(base.F64_add(ac, float64(-2.251799813685248e+15)))
bY:
	gB = base.I64_extend_i32_u(eA) | -2212217395085312
	bF = gB
	dS = gB
	goto I
bE:
	gy = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(gy) {
		goto bZ
	}
	gz = gy
b0:
	bF = O
	dS = gz
	goto I
bZ:
	gz = 9221120237041090560
	goto b0
O:
	iJ = 0
	ey = Fn3674(m, iJ, 4)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, _consts[1]))
	dc = ey + iK
	gA = base.I64_trunc_sat_f64_u(base.F64_abs(ac))
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(dc))) = base.F64_lt(ac, float64(0))
	if uint64(gA) < 4294967296 {
		goto b1
	}
	ez = 2
b2:
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = ez
	eA = ey
	goto bY
b1:
	ez = 1
	goto b2
bI:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto b3
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto bJ
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	eD = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
b4:
	gF = base.I64_extend_i32_u(eD) | -2212217395085312
	bQ = gF
	dT = gF
	goto J
bH:
	gC = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(gC) {
		goto b5
	}
	gD = gC
b6:
	bQ = K
	dT = gD
	goto J
b5:
	gD = 9221120237041090560
	goto b6
P:
	iL = 0
	eB = Fn3674(m, iL, 4)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = eB + iM
	gE = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(dd))) = base.F64_lt(aa, float64(0))
	if uint64(gE) < 4294967296 {
		goto b7
	}
	eC = 2
b8:
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = eC
	eD = eB
	goto b4
b7:
	eC = 1
	goto b8
bL:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto bM
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	eG = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
ca:
	gJ = base.I64_extend_i32_u(eG) | -2212217395085312
	cf = gJ
	dU = gJ
	goto K
bK:
	gG = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(gG) {
		goto cb
	}
	gH = gG
cc:
	cf = H
	dU = gH
	goto K
cb:
	gH = 9221120237041090560
	goto cc
Q:
	iN = 0
	eE = Fn3674(m, iN, 4)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, _consts[1]))
	de = eE + iO
	gI = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(de))) = base.F64_lt(Y, float64(0))
	if uint64(gI) < 4294967296 {
		goto cd
	}
	eF = 2
ce:
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = eF
	eG = eE
	goto ca
cd:
	eF = 1
	goto ce
bO:
	if base.F64_ge(bs, float64(0)) == 0 {
		goto cf
	}
	if base.F64_lt(bs, float64(4.294967296e+09)) != 0 {
		goto bP
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(bs, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(bs, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	eJ = base.I32_trunc_sat_f64_u(base.F64_add(bs, float64(-2.251799813685248e+15)))
cg:
	gN = base.I64_extend_i32_u(eJ) | -2212217395085312
	cF = gN
	dV = gN
	goto L
bN:
	gK = base.I64_reinterpret_f64(bs)
	if 18444492273895866367 < uint64(gK) {
		goto ch
	}
	gL = gK
ci:
	cF = E
	dV = gL
	goto L
ch:
	gL = 9221120237041090560
	goto ci
R:
	iP = 0
	eH = Fn3674(m, iP, 4)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, _consts[1]))
	df = eH + iQ
	gM = base.I64_trunc_sat_f64_u(base.F64_abs(bs))
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(df))) = base.F64_lt(bs, float64(0))
	if uint64(gM) < 4294967296 {
		goto cj
	}
	eI = 2
ck:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = eI
	eJ = eH
	goto cg
cj:
	eI = 1
	goto ck
bR:
	if base.F64_ge(bt, float64(0)) == 0 {
		goto cl
	}
	if base.F64_lt(bt, float64(4.294967296e+09)) != 0 {
		goto bS
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(bt, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(bt, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	eM = base.I32_trunc_sat_f64_u(base.F64_add(bt, float64(-2.251799813685248e+15)))
cm:
	gR = base.I64_extend_i32_u(eM) | -2212217395085312
	cZ = gR
	dW = gR
	goto M
bQ:
	gO = base.I64_reinterpret_f64(bt)
	if 18444492273895866367 < uint64(gO) {
		goto cn
	}
	gP = gO
co:
	cZ = A
	dW = gP
	goto M
cn:
	gP = 9221120237041090560
	goto co
S:
	iR = 0
	eK = Fn3674(m, iR, 4)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = eK + iS
	gQ = base.I64_trunc_sat_f64_u(base.F64_abs(bt))
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(dg))) = base.F64_lt(bt, float64(0))
	if uint64(gQ) < 4294967296 {
		goto cp
	}
	eL = 2
cq:
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = eL
	eM = eK
	goto cm
cp:
	eL = 1
	goto cq
i:
	bA = W
	dX = gV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bu)) | -2251799813685248
	goto B
bj:
	if base.F64_ge(bu, float64(0)) == 0 {
		goto cr
	}
	if base.F64_lt(bu, float64(4.294967296e+09)) != 0 {
		goto i
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(bu, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(bu, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	eR = base.I32_trunc_sat_f64_u(base.F64_add(bu, float64(-2.251799813685248e+15)))
cs:
	g0 = base.I64_extend_i32_u(eR) | -2212217395085312
	bA = g0
	dX = g0
	goto B
bk:
	gY = 9221120237041090560
	goto bl
T:
	iW = 0
	eP = Fn3674(m, iW, 4)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, _consts[1]))
	dh = eP + iX
	gZ = base.I64_trunc_sat_f64_u(base.F64_abs(bu))
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = gZ
	*(*int32)(unsafe.Add(a, uint32(dh))) = base.F64_lt(bu, float64(0))
	if uint64(gZ) < 4294967296 {
		goto ct
	}
	eQ = 2
cu:
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = eQ
	eR = eP
	goto cs
ct:
	eQ = 1
	goto cu
bn:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto cv
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto bo
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(ac, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(ac, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	eU = base.I32_trunc_sat_f64_u(base.F64_add(ac, float64(-2.251799813685248e+15)))
cw:
	g4 = base.I64_extend_i32_u(eU) | -2212217395085312
	bG = g4
	dY = g4
	goto C
bm:
	g1 = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(g1) {
		goto cx
	}
	g2 = g1
cy:
	bG = Q
	dY = g2
	goto C
cx:
	g2 = 9221120237041090560
	goto cy
U:
	iY = 0
	eS = Fn3674(m, iY, 4)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, _consts[1]))
	di = eS + iZ
	g3 = base.I64_trunc_sat_f64_u(base.F64_abs(ac))
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(di))) = base.F64_lt(ac, float64(0))
	if uint64(g3) < 4294967296 {
		goto cz
	}
	eT = 2
cA:
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = eT
	eU = eS
	goto cw
cz:
	eT = 1
	goto cA
bq:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto cB
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto br
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	eX = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
cC:
	g8 = base.I64_extend_i32_u(eX) | -2212217395085312
	bR = g8
	dZ = g8
	goto D
bp:
	g5 = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(g5) {
		goto cD
	}
	g6 = g5
cE:
	bR = N
	dZ = g6
	goto D
cD:
	g6 = 9221120237041090560
	goto cE
V:
	i0 = 0
	eV = Fn3674(m, i0, 4)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, _consts[1]))
	dj = eV + i1
	g7 = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = g7
	*(*int32)(unsafe.Add(a, uint32(dj))) = base.F64_lt(aa, float64(0))
	if uint64(g7) < 4294967296 {
		goto cF
	}
	eW = 2
cG:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = eW
	eX = eV
	goto cC
cF:
	eW = 1
	goto cG
bt:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto cH
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto bu
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	e0 = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
cI:
	hc = base.I64_extend_i32_u(e0) | -2212217395085312
	cg = hc
	d0 = hc
	goto E
bs:
	g9 = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(g9) {
		goto cJ
	}
	ha = g9
cK:
	cg = J
	d0 = ha
	goto E
cJ:
	ha = 9221120237041090560
	goto cK
W:
	i2 = 0
	eY = Fn3674(m, i2, 4)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, _consts[1]))
	dk = eY + i3
	hb = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = hb
	*(*int32)(unsafe.Add(a, uint32(dk))) = base.F64_lt(Y, float64(0))
	if uint64(hb) < 4294967296 {
		goto cL
	}
	eZ = 2
cM:
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = eZ
	e0 = eY
	goto cI
cL:
	eZ = 1
	goto cM
bw:
	if base.F64_ge(bw, float64(0)) == 0 {
		goto cN
	}
	if base.F64_lt(bw, float64(4.294967296e+09)) != 0 {
		goto bx
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(bw, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(bw, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	e3 = base.I32_trunc_sat_f64_u(base.F64_add(bw, float64(-2.251799813685248e+15)))
cO:
	hg = base.I64_extend_i32_u(e3) | -2212217395085312
	cG = hg
	d1 = hg
	goto F
bv:
	hd = base.I64_reinterpret_f64(bw)
	if 18444492273895866367 < uint64(hd) {
		goto cP
	}
	he = hd
cQ:
	cG = G
	d1 = he
	goto F
cP:
	he = 9221120237041090560
	goto cQ
X:
	i4 = 0
	e1 = Fn3674(m, i4, 4)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, _consts[1]))
	dl = e1 + i5
	hf = base.I64_trunc_sat_f64_u(base.F64_abs(bw))
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = hf
	*(*int32)(unsafe.Add(a, uint32(dl))) = base.F64_lt(bw, float64(0))
	if uint64(hf) < 4294967296 {
		goto cR
	}
	e2 = 2
cS:
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = e2
	e3 = e1
	goto cO
cR:
	e2 = 1
	goto cS
bz:
	if base.F64_ge(bv, float64(0)) == 0 {
		goto cT
	}
	if base.F64_lt(bv, float64(4.294967296e+09)) != 0 {
		goto bA
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(bv, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(bv, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	e6 = base.I32_trunc_sat_f64_u(base.F64_add(bv, float64(-2.251799813685248e+15)))
cU:
	hk = base.I64_extend_i32_u(e6) | -2212217395085312
	c0 = hk
	d2 = hk
	goto G
by:
	hh = base.I64_reinterpret_f64(bv)
	if 18444492273895866367 < uint64(hh) {
		goto cV
	}
	hi = hh
cW:
	c0 = D
	d2 = hi
	goto G
cV:
	hi = 9221120237041090560
	goto cW
Y:
	i6 = 0
	e4 = Fn3674(m, i6, 4)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, _consts[1]))
	dm = e4 + i7
	hj = base.I64_trunc_sat_f64_u(base.F64_abs(bv))
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = hj
	*(*int32)(unsafe.Add(a, uint32(dm))) = base.F64_lt(bv, float64(0))
	if uint64(hj) < 4294967296 {
		goto cX
	}
	e5 = 2
cY:
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = e5
	e6 = e4
	goto cU
cX:
	e5 = 1
	goto cY
ba:
	jc = Fn3696(m, e9, e8)
	a = m.M
	bm = jc
	goto bb
h:
	c1 = hn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bx)) | -2251799813685248
	goto A
bc:
	if base.F64_ge(bx, float64(0)) == 0 {
		goto cZ
	}
	if base.F64_lt(bx, float64(4.294967296e+09)) != 0 {
		goto h
	}
cZ:
	if base.F64_ge(bx, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(bx, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	fe = base.I32_trunc_sat_f64_u(base.F64_add(bx, float64(-2.251799813685248e+15)))
c0:
	c1 = base.I64_extend_i32_u(fe) | -2212217395085312
	goto A
bd:
	hq = 9221120237041090560
	goto be
Z:
	jd = 0
	fc = Fn3674(m, jd, 4)
	a = m.M
	je = *(*int32)(unsafe.Add(a, _consts[1]))
	do = fc + je
	hr = base.I64_trunc_sat_f64_u(base.F64_abs(bx))
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = hr
	*(*int32)(unsafe.Add(a, uint32(do))) = base.F64_lt(bx, float64(0))
	if uint64(hr) < 4294967296 {
		goto c1
	}
	fd = 2
c2:
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = fd
	fe = fc
	goto c0
c1:
	fd = 1
	goto c2
bf:
	hs = -2243003720663040
	goto bg
aU:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto c3
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto aV
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(ac, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(ac, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	fk = base.I32_trunc_sat_f64_u(base.F64_add(ac, float64(-2.251799813685248e+15)))
c4:
	hJ = base.I64_extend_i32_u(fk) | -2212217395085312
	bH = hJ
	ef = hJ
	goto t
aT:
	hG = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(hG) {
		goto c5
	}
	hH = hG
c6:
	bH = P
	ef = hH
	goto t
c5:
	hH = 9221120237041090560
	goto c6
aa:
	jk = 0
	fi = Fn3674(m, jk, 4)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = fi + jl
	hI = base.I64_trunc_sat_f64_u(base.F64_abs(ac))
	*(*int64)(unsafe.Add(a, uint32(dp)+8)) = hI
	*(*int32)(unsafe.Add(a, uint32(dp))) = base.F64_lt(ac, float64(0))
	if uint64(hI) < 4294967296 {
		goto c7
	}
	fj = 2
c8:
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = fj
	fk = fi
	goto c4
c7:
	fj = 1
	goto c8
aX:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto c9
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto aY
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	fn = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
da:
	hN = base.I64_extend_i32_u(fn) | -2212217395085312
	bS = hN
	eg = hN
	goto u
aW:
	hK = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(hK) {
		goto db
	}
	hL = hK
dc:
	bS = L
	eg = hL
	goto u
db:
	hL = 9221120237041090560
	goto dc
ab:
	jm = 0
	fl = Fn3674(m, jm, 4)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = fl + jn
	hM = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(dq)+8)) = hM
	*(*int32)(unsafe.Add(a, uint32(dq))) = base.F64_lt(aa, float64(0))
	if uint64(hM) < 4294967296 {
		goto dd
	}
	fm = 2
de:
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = fm
	fn = fl
	goto da
dd:
	fm = 1
	goto de
a0:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto df
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto a1
	}
df:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	fq = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
dg:
	hR = base.I64_extend_i32_u(fq) | -2212217395085312
	ch = hR
	eh = hR
	goto v
aZ:
	hO = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(hO) {
		goto dh
	}
	hP = hO
di:
	ch = I
	eh = hP
	goto v
dh:
	hP = 9221120237041090560
	goto di
ac:
	jo = 0
	fo = Fn3674(m, jo, 4)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, _consts[1]))
	dr = fo + jp
	hQ = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = hQ
	*(*int32)(unsafe.Add(a, uint32(dr))) = base.F64_lt(Y, float64(0))
	if uint64(hQ) < 4294967296 {
		goto dj
	}
	fp = 2
dk:
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = fp
	fq = fo
	goto dg
dj:
	fp = 1
	goto dk
a3:
	if base.F64_ge(bn, float64(0)) == 0 {
		goto dl
	}
	if base.F64_lt(bn, float64(4.294967296e+09)) != 0 {
		goto a4
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(bn, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(bn, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	ft = base.I32_trunc_sat_f64_u(base.F64_add(bn, float64(-2.251799813685248e+15)))
dm:
	hV = base.I64_extend_i32_u(ft) | -2212217395085312
	cH = hV
	ei = hV
	goto w
a2:
	hS = base.I64_reinterpret_f64(bn)
	if 18444492273895866367 < uint64(hS) {
		goto dn
	}
	hT = hS
do:
	cH = F
	ei = hT
	goto w
dn:
	hT = 9221120237041090560
	goto do
ad:
	jq = 0
	fr = Fn3674(m, jq, 4)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = fr + jr
	hU = base.I64_trunc_sat_f64_u(base.F64_abs(bn))
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = hU
	*(*int32)(unsafe.Add(a, uint32(ds))) = base.F64_lt(bn, float64(0))
	if uint64(hU) < 4294967296 {
		goto dp
	}
	fs = 2
dq:
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = fs
	ft = fr
	goto dm
dp:
	fs = 1
	goto dq
a6:
	if base.F64_ge(by, float64(0)) == 0 {
		goto dr
	}
	if base.F64_lt(by, float64(4.294967296e+09)) != 0 {
		goto a7
	}
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if base.F64_ge(by, float64(2.251799813685248e+15)) == 0 {
		goto ae
	}
	if base.F64_lt(by, float64(2.251804108652544e+15)) == 0 {
		goto ae
	}
	fw = base.I32_trunc_sat_f64_u(base.F64_add(by, float64(-2.251799813685248e+15)))
ds:
	hZ = base.I64_extend_i32_u(fw) | -2212217395085312
	c2 = hZ
	ej = hZ
	goto x
a5:
	hW = base.I64_reinterpret_f64(by)
	if 18444492273895866367 < uint64(hW) {
		goto dt
	}
	hX = hW
du:
	c2 = C
	ej = hX
	goto x
dt:
	hX = 9221120237041090560
	goto du
ae:
	js = 0
	fu = Fn3674(m, js, 4)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, _consts[1]))
	dt = fu + jt
	hY = base.I64_trunc_sat_f64_u(base.F64_abs(by))
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(dt))) = base.F64_lt(by, float64(0))
	if uint64(hY) < 4294967296 {
		goto dv
	}
	fv = 2
dw:
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = fv
	fw = fu
	goto ds
dv:
	fv = 1
	goto dw
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mB
	Fn3806(m, b+1456, b+488, 48512, 1300616)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = mD
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mF = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mG
	Fn1523(m, b+1440, b+456)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	fx = b + 1440
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if 9218868437227405311 < base.I64_reinterpret_f64(ca)&9223372036854775807 {
		du = 0
		goto dx
	}
	f6 = float64(4.294967296e+09)
	dK = base.F64_copysign(base.F64_sub(ca, base.F64_mul(base.F64_trunc(base.F64_mul(ca, float64(2.3283064365386963e-10))), f6)), ca)
	if base.F64_lt(dK, float64(0)) != 0 {
		goto dy
	}
	f7 = dK
dz:
	du = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f7))
dx:
	aA = du
	fy = du
	goto aI
dy:
	f7 = base.F64_add(dK, f6)
	goto dz
aJ:
	f8 = float64(1)
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mK = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mL
	Fn1523(m, b+1408, b+424)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	fA = b + 1408
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if 9218868437227405311 < base.I64_reinterpret_f64(cb)&9223372036854775807 {
		dv = 0
		goto dA
	}
	f9 = float64(4.294967296e+09)
	dL = base.F64_copysign(base.F64_sub(cb, base.F64_mul(base.F64_trunc(base.F64_mul(cb, float64(2.3283064365386963e-10))), f9)), cb)
	if base.F64_lt(dL, float64(0)) != 0 {
		goto dB
	}
	ga = dL
dC:
	dv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ga))
dA:
	fB = dv
	bi = dv
	goto aO
dB:
	ga = base.F64_add(dL, f9)
	goto dC
aP:
	h7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h7
	h8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h7
	Fn1559(m, b+1376, b+392, 85752, b+376, 1300832, 1)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = mQ
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h9
	kO = *(*float64)(unsafe.Add(a, uint32(c)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = kO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	bp = c + 1200
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bp
	bq = c + 1192
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h9
	mR = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mR
	Fn3806(m, b+1344, b+360, 96528, 1300904)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ib
	ic = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	kP = *(*float64)(unsafe.Add(a, uint32(c)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = kP
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ia
	mS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1136)))
	kQ = *(*float64)(unsafe.Add(a, uint32(c)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = mS
	bB = b + 2104
	bC = b + 2152
	if ic != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	Fn3694(m, 42, 85048)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto c
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mW
	Fn1559(m, b+1328, b+344, 96528, b+328, 1300976, 1)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mY
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	id = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = id
	bE = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = id
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(bD)
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	gb = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = base.I64_extend_i32_u(fC) & 255
	bI = c + 4064
	bJ = c + 4056
	if bD == 1 {
		bO = bE
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = m0
	Fn1523(m, b+1312, b+312)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	kR = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bO = kR
dE:
	if base.F64_lt(base.F64_abs(bO), float64(9.223372036854776e+18)) == 0 {
		goto dF
	}
	fD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bO))
	cC = h
dG:
	if fC&255 == 1 {
		bP = gb
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = m2
	Fn1523(m, b+1296, b+296)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	kS = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bP = kS
dH:
	if base.F64_lt(base.F64_abs(bP), float64(9.223372036854776e+18)) == 0 {
		goto dI
	}
	fE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bP))
	dy = f
dJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	gg = base.F64_convert_i32_s(fE | fD)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = gg
	fF = 1
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(fF)
	*(*float64)(unsafe.Add(a, uint32(bJ))) = gg
	jI = 0
	fG = *(*int32)(unsafe.Add(a, _consts[85]))
	fH = fG + fF
	*(*int32)(unsafe.Add(a, _consts[85])) = fH
	fI = b + 2088
	jJ = *(*int32)(unsafe.Add(a, _consts[108]))
	if fG < jJ {
		fM = fH
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	jK = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[85]))
	dz = *(*int32)(unsafe.Add(a, _consts[108]))
	if fJ <= dz {
		fK = dz
		goto dK
	}
	dA = dz
dL:
	if dA != 0 {
		goto dM
	}
	cD = 8
dN:
	if cD < fJ {
		dA = cD
		goto dL
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = cD
	fK = cD
dK:
	jL = 0
	jM = *(*int32)(unsafe.Add(a, _consts[109]))
	fL = Fn1423(m, jM, fK*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[109])) = fL
	if fL != 0 {
		goto dO
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if 9218868437227405311 < base.I64_reinterpret_f64(bO)&9223372036854775807 {
		dw = 0
		goto dP
	}
	gc = float64(4.294967296e+09)
	dM = base.F64_copysign(base.F64_sub(bO, base.F64_mul(base.F64_trunc(base.F64_mul(bO, float64(2.3283064365386963e-10))), gc)), bO)
	if base.F64_lt(dM, float64(0)) != 0 {
		goto dQ
	}
	gd = dM
dR:
	dw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gd))
dP:
	fD = dw
	cC = dw
	goto dG
dQ:
	gd = base.F64_add(dM, gc)
	goto dR
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	if 9218868437227405311 < base.I64_reinterpret_f64(bP)&9223372036854775807 {
		dx = 0
		goto dS
	}
	ge = float64(4.294967296e+09)
	dN = base.F64_copysign(base.F64_sub(bP, base.F64_mul(base.F64_trunc(base.F64_mul(bP, float64(2.3283064365386963e-10))), ge)), bP)
	if base.F64_lt(dN, float64(0)) != 0 {
		goto dT
	}
	gf = dN
dU:
	dx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gf))
dS:
	fE = dx
	dy = dx
	goto dJ
dT:
	gf = base.F64_add(dN, ge)
	goto dU
af:
	jO = *(*int32)(unsafe.Add(a, _consts[109]))
	fN = jO + fM*164 + -164
	fO = b + 1180
	if fO == 0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO
	aB = fI
	aT = dy
	aU = cC
	aC = bD
	aH = bI
	aQ = bE
	aI = bJ
	aJ = bB
	aK = bC
	aL = bp
	aM = bq
	aN = bj
	aO = bk
	aV = bi
	aW = aA
	aD = aw
	aR = ay
	aE = av
	a1 = ae
	aS = ax
	a2 = af
	a3 = ag
	a4 = ah
	a5 = ai
	a6 = aj
	a7 = ak
	a8 = al
	a9 = am
	ba = an
	bb = ao
	bc = ap
	bd = aq
	be = ar
	bf = as
	bg = at
	bh = au
	aX = o
	aF = k
	aP = l
	aY = n
	aZ = i
	a0 = j
	ab = c
	az = e
	dB = 0
	goto k
dO:
	jN = *(*int32)(unsafe.Add(a, _consts[85]))
	fM = jN
	goto af
dM:
	cD = dA << 1
	goto dN
dV:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	jV = 0
	jW = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = jW + -1
	m9 = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = m9
	na = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = na
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	nb = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ne
	Fn1559(m, b+1248, b+216, 96528, b+200, 1318256, 1)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ng
	*(*int64)(unsafe.Add(a, uint32(aB))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = az
	il = int64(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = il
	kU = *(*float64)(unsafe.Add(a, uint32(aO)))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = kU
	if il != 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	Fn3694(m, 42, 85048)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto c
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	nh = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nk
	Fn1559(m, b+1232, b+184, 85752, b+168, 1318328, 1)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if dB == 0 {
		bT = aB
		bU = aT
		bV = aU
		bW = aC
		bX = aH
		cc = aQ
		bY = aI
		bZ = aJ
		b0 = aK
		b1 = aL
		b2 = aM
		b3 = aN
		b4 = aO
		b5 = aV
		b6 = aW
		b7 = aD
		cd = aR
		b8 = aE
		ci = a1
		ce = aS
		cj = a2
		ck = a3
		cl = a4
		cm = a5
		cn = a6
		co = a7
		cp = a8
		cq = a9
		cr = ba
		cs = bb
		ct = bc
		cu = bd
		cv = be
		cw = bf
		cx = bg
		cy = bh
		bK = aX
		bL = aF
		b9 = aP
		bl = aY
		bM = aZ
		bN = a0
		Z = ab
		bo = az
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = az
	nl = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nm
	Fn3692(m, b+152)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto c
n:
	nu = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[91]))))
	*(*int64)(unsafe.Add(a, uint32(bl))) = nu
	kZ = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[90])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = kZ
	goto ao
ap:
	if cS&127 != 67 {
		goto dX
	}
	if cR&127 == 67 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bT
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bU
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bV
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint8(bW)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bX
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cc
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bY
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bZ
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = b0
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b2
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = b3
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b4
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b5
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b6
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(b7)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cd
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(b8)
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ci
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ce
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cj
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ck
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cl
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cm
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cn
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = co
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cp
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cq
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cr
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cs
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ct
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cu
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cv
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cw
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cx
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cy
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bK
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bL
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bl
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bM
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bN
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Z
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bo
		nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = nx
		ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = ny
		nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = nz
		nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = nA
		fR = Fn3787(m, b+104, b+88)
		a = m.M
		cE = fR
		cT = fR
		goto f
	}
dX:
	if cS != cR&255 {
		cE = d
		cT = 0
		goto f
	}
	cE = d
	cT = base.B2i32(base.I32_trunc_sat_f64_u(dP) == base.I32_trunc_sat_f64_u(dO))
	goto f
al:
	fT = int32(nJ)
	m.G0 = b
	fU = *(*int32)(unsafe.Add(a, uint32(fT+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = b + 1180
	fW = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if fW == 0 {
		goto ag
	}
	if fV == 0 {
		goto ag
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if j6 == fV {
		goto dY
	}
	dD = 0
dZ:
	if dD != 0 {
		k4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
		j7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
		j8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
		j9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
		ka = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
		kb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
		kc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
		kd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
		nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
		nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
		nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
		nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
		nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		k5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		ke = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))))
		k6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		kf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))))
		kg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		kh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		ki = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		kj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		kk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		kl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		km = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		kn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		ko = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		k7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		kp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		kq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))))
		kr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		ks = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		kt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		ku = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		eo = dD
		g = kt
		d = ku
		f = ks
		h = kr
		p = kq
		q = kp
		s = k7
		r = ko
		t = kn
		u = km
		v = kl
		w = kk
		x = kj
		y = ki
		z = kh
		B = kg
		S = kf
		U = k6
		T = ke
		C = n0
		V = k5
		F = nZ
		I = nY
		L = nX
		P = nW
		D = nV
		G = nU
		J = nT
		N = nS
		Q = nR
		W = nQ
		A = nP
		E = nO
		H = nN
		K = nM
		O = nL
		R = nK
		cz = kd
		cI = kc
		cJ = kb
		cK = ka
		c4 = j9
		c5 = j8
		c6 = j7
		dE = k4
		ep = fU
		goto ah
	}
	Fn21(m, dC, fU)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	dD = fW
	goto dZ
aj:
	io = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = io
	*(*int64)(unsafe.Add(a, uint32(l0))) = io
	goto ak
}
func Fn1392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var fa, b, fb, fc, F, fd, fe, ff, a0, a1, a2, o, a3, fg, p, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, h, fu, fv, f int32
	var d, G, a4, q, a5, fw, a6, H, a7, r, a8, fx, a9, I, ba, s int32
	var bb, fy, bc, bd, be, fz, fA, fB, fC, J, K, L, fD, fE, fF, fG int32
	var fH, t, fI, bf, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, bg, bh, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, bi, bj, N, gd, ge, gf, gg, bk, bl, bm, bn, bo int32
	var gh, gi, gj, O, P, Q, gk, bp, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, bq, gw, br, bs, gx, R, S, T, gy, bt, bu, gz, gA, gB int32
	var gC, gD, gE, gF, bv, gG, gH, U, V, W, gI, gJ, bw, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, bx, by, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, bz, g5, g6, g7, X, Y, Z, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, aa, ab, ac, hk, hl, hm, hn, ho, hp int32
	var hq, hr, hs, bA, ht, ad, bB, hu, ae, af, ag, hv, bC, hw, hx, bD int32
	var hy, hz, hA, hB, hC, bE, bF, hD, hE, hF, hG, bG, bH, hH, hI, hJ int32
	var hK, hL, bI, bJ, ah, u, hM, hN, hO, hP, l, hQ, bK, v, bL, hR int32
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, ai, aj, ak, h3, h4 int32
	var h5, h6, h7, h8, h9, bM, ia, ib, bN, ic, id, bO, bP, w, bQ, ie int32
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, bR, bS, is, it int32
	var iu, iv, iw, ix, bT, bU, iy, iz, iA, iB, al, iC, iD, iE, bV, bW int32
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, bX int32
	var bY, iU, iV, iW, bZ, b0, x, b1, iX, iY, iZ, i0, i1, i2, i3, i4 int32
	var i5, i6, i7, i8, i9, ja, jb, b2, jc, jd, je, jf, jg, jh, ji, jj int32
	var jk, jl, jm, jn, jo, jp, b3, jq, n, jr, am, b4, js, an, ao, ap int32
	var jt, ju, jv int32
	var c, b5, jw, jx, jy, jz, y, jA, b6, aq, jB, jC, jD, jE, jF, b7 int64
	var b8, jG, jH, jI, jJ, ar, jK, jL, jM, jN, jO, as, jP, jQ, jR, jS int64
	var jT, jU, jV, at, jW, jX, jY, b9, ca, jZ, j0, j1, j2, j3, j4, j5 int64
	var j6, cb, j7, z, j8, j9, ka, kb, kc, kd, cc, au, ke, kf, kg, kh int64
	var ki, cd, ce, kj, kk, kl, km, cf, cg, kn, ko, kp, kq, ch, ci, A int64
	var kr, ks, kt, cj, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int64
	var kG, kH, kI, kJ, kK, kL, kM, kN, ck, kO, kP, kQ, kR, kS, kT, kU int64
	var kV, kW, kX, cl, kY, kZ, k0, k1, g, cm, cn, k2, k3, k4, k5, k6 int64
	var k7, k8, k9, av, aw, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk int64
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, co, cp, ly int64
	var lz, lA, lB, cq, cr, cs, ct, cu, cv, cw, lC, lD, cx, cy, cz, cA int64
	var lE, lF, cB, cC, lG, lH, lI, lJ, lK, lL, lM, lN, cD, cE, lO, lP int64
	var cF, lQ, ax, lR, lS, lT, lU, lV, ay, az, aA, aB, cG, cH, lW, lX int64
	var lY, lZ, cI, cJ, l9, ma, mb, mc, md, me, cK, cL, cM, mf, mg, cN int64
	var cO, aC, aD, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt int64
	var mu, cP, mv, mw, mx, my, aE, aF, aG, aH, cQ, cR, mz, mA, mB, mC int64
	var cS, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR int64
	var mS, mT, mU, mV, mW, cT, mX, mY, mZ, m0, m1, m2, m3, cU, cV, m4 int64
	var m5, m6, m7, m8, m9, na, nb, i, nc, nd, ne, nf, ng, nh, ni, nj int64
	var nk, nl, nm, nn, cW, no, np, nq, nr, ns, nt, nu, nv, nw, nx, cX int64
	var cY, cZ, c0, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, j, nJ int64
	var nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ int64
	var n0, n1, n2, n3, n4, n5, n6, n7, n8, c1, c2, n9, oa, ob, oc, c3 int64
	var c4, od, oe, of, og, c5, oh, oi, oj, ok, ol, c6, c7, om, on, oo int64
	var op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, c8 int64
	var c9, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS int64
	var oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, da int64
	var o8, o9, pa, db, dc, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl int64
	var pm, pn, po, pp, pq, pr, dd, ps, pt, pu, pv, pw, px, py, pz, pA int64
	var pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, de, df, pO int64
	var pP, pQ, pR, k, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3 int64
	var dg, dh, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, B, di int64
	var qg, qh, aI, qi, qj, qk, ql, qm, qn, qo, dj, qp, qq, qr, dk, dl int64
	var dm, dn, qs, qt, aJ, qu, do, qv, qw, qx, qy, qz, qA, dp, dq, dr int64
	var ds, qB, qC, aK, qD, dt, qE, qF, qG, qH, qI, qJ, qK, qL, du, dv int64
	var qM, qN, qO, qP, qQ, qR, C, dw, qS, qT, qU, qV, qW, qX, qY, qZ int64
	var q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, dx, dy, ra, rb, rc, rd int64
	var re, rf, rg, rh, ri, rj, rk, rl, rm, dz, rn, ro, rp, rq, rr, rs int64
	var rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, dA, dB, rE, rF, dC int64
	var dD, rG, rH, rI, aL, rJ, rK, aM, rL, rM, rN, rO, rP, rQ, rR, dE int64
	var D, dF, rS, rT, rU, rV, rW, rX, dG, rY, rZ, r0, r1, r2, dH, dI int64
	var r3, r4, r5, r6, r7, r8, dJ, dK, dL, dM, r9, sa, sb, sc, sd, se int64
	var sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su int64
	var dN, dO, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, aN, sG, dP int64
	var sH, sI, sJ, sK, sL, sM, sN, sO, dQ, sP, sQ, sR, sS, sT, sU, dR int64
	var dS, sV, sW, sX, sY, dT, dU, dV, dW, sZ, s0, s1, s2, s3, s4, s5 int64
	var s6, s7, s8, s9, ta, tb, tc, td, dX, dY, te, tf, tg, th, ti, tj int64
	var dZ, d0, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx int64
	var ty, tz, tA, tB, tC, tD, tE, tF, d1, d2, tG, tH, tI, tJ, tK, tL int64
	var tM, tN, tO, tP, tQ, aO, tR, d3, tS, tT, tU, tV, tW, tX, d4, d5 int64
	var d6, d7, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub int64
	var d8, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq int64
	var ur, us, d9, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF int64
	var uG, uH, ea, eb, uI, uJ, uK, uL, uM, ec, uN, uO, uP, uQ, uR, uS int64
	var uT, uU, uV, ed, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, ee int64
	var ef, u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, eg int64
	var eh int64
	var ei, vl, vm, ej, ek, aP, el, em, en, vn, eo, ep, vo, eq, er, es float64
	var aQ, vp, e, et, aR, eu, aS, aT, ev, aU, aV, ew, ex, vq, ey, ez float64
	var vr, eA, eB, eC, eD, eE, eF, eG, eH, E, eI, vs, eJ, eK, eL, eM float64
	var vt, eN, eO, vu, eP, aW, vv, vw, vx, vy, vz, vA, eQ, vB, vC, eR float64
	var eS, vD, eT, vE, vF, vG, eU, vH, eV, vI, eW, eX, eY, eZ, e0, e1 float64
	var vJ, e2, vK, e3, aX, e4, vL, vM, e5, e6, e7, e8, aY, vN, vO, aZ float64
	var e9, vP, vQ, vR, vS, vT float64
	_ = fI
	fa = m.G0
	b = fa - 8192
	m.G0 = b
	if 33030144 <= uint32(b+6128) {
		goto E
	}
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fb-(b+6128)) < 131073 {
		goto E
	}
	Fn1427(m, b+6128)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
E:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = c
	b5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	F = base.I32_wrap_i64(b5)
	if F != 33 {
		goto aq
	}
	jw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = jx
	Fn1896(m, b+5792, b+5264)
	a = m.M
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = jz
	fd = Fn3786(m, b+5248, 26712, 6)
	a = m.M
	ei = base.F64_convert_i32_s(fd)
ar:
	y = b5 & 4294967295
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = ei
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = jA
	b6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = b6
	vl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if base.F64_eq(vl, float64(0)) != 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 2
	vm = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = base.F64_convert_i32_u(base.B2i32(y != 7) | base.B2i32(base.I32_trunc_sat_f64_u(vm) != 0))
as:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = aq
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = jB
	if 1 < uint64(aq+-1) {
		goto at
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	ek = float64(0)
	if base.F64_gt(ej, ek)|base.F64_lt(ej, ek) == 1 {
		goto F
	}
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ar
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = jK
	if 1 < uint64(ar+-1) {
		goto au
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	en = float64(0)
	if base.F64_gt(em, en)|base.F64_lt(em, en) == 1 {
		goto G
	}
l:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = as
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = jP
	if 1 < uint64(as+-1) {
		goto av
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) == 1 {
		goto H
	}
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = at
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = jW
	if 1 < uint64(at+-1) {
		goto aw
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	es = float64(0)
	if base.F64_gt(er, es)|base.F64_lt(er, es) == 1 {
		goto I
	}
	z = y
n:
	h = base.I32_wrap_i64(z)
	if h != 33 {
		goto ax
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = j9
	Fn1896(m, b+5760, b+4992)
	a = m.M
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = kb
	fu = Fn3786(m, b+4976, 26712, 6)
	a = m.M
	aQ = base.F64_convert_i32_s(fu)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = aQ
	if base.F64_eq(aQ, float64(0)) != 0 {
		goto o
	}
	if h != 7 {
		goto az
	}
	vp = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(vp) == 0 {
		goto o
	}
az:
	kc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = kd
	Fn3806(m, b+6096, b+4960, 86176, 1370960)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	e = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = e
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l2
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	et = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = et
	cc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cc
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = au
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = ke
	a4 = f + G
	aR = *(*float64)(unsafe.Add(a, uint32(a4)+1672))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aR
	eu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if au != 1 {
		goto aA
	}
	if q != 1 {
		goto p
	}
	if base.F64_eq(eu, aR) != 0 {
		goto q
	}
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = base.F64_convert_i32_u(a6)
	H = a6
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = aS
	cd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cd
	a7 = f + H
	aT = *(*float64)(unsafe.Add(a, uint32(a7)+376))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aT
	ev = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if ce != 1 {
		goto aC
	}
	if r != 1 {
		goto r
	}
	if base.F64_eq(ev, aT) != 0 {
		goto s
	}
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = base.F64_convert_i32_u(a9)
	I = a9
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = aU
	cf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = cf
	ba = f + I
	aV = *(*float64)(unsafe.Add(a, uint32(ba)+472))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aV
	ew = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if cg != 1 {
		goto aE
	}
	if s != 1 {
		goto t
	}
	if base.F64_eq(ew, aV) != 0 {
		goto u
	}
t:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = base.F64_convert_i32_u(bc)
	bd = bc
aF:
	ch = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = ex
	be = f + bd
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(be)+16)))
	vq = *(*float64)(unsafe.Add(a, uint32(be)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = vq
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = A
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kt
	Fn2464(m, b+5648, b+2384, b+2368, b+2352)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	if 1 < uint64(cj+-1) {
		goto aG
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) == 1 {
		goto J
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = e
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	kM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kN
	Fn399(m, b+5616, fD, b+2224)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if 1 < uint64(ck+-1) {
		goto aH
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	eB = float64(0)
	if base.F64_gt(eA, eB)|base.F64_lt(eA, eB) == 1 {
		goto L
	}
M:
	mV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = mW
	Fn3806(m, b+8176, b+1136, 47120, 1391624)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cT
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = mX
	bp = base.I32_wrap_i64(cT)
	if bp != 33 {
		goto aI
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mZ
	Fn1896(m, b+5408, b+1120)
	a = m.M
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = m1
	gl = Fn3786(m, b+1104, 26696, 8)
	a = m.M
	aW = base.F64_convert_i32_s(gl)
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = aW
	if base.F64_eq(aW, float64(0)) != 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = e
	m2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = m3
	Fn3806(m, b+8176, b+832, 88368, 1391696)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = cV
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cV
	Fn1382(m, b+5952, gn, b+816)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = e
	m4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = m7
	gq = *(*int32)(unsafe.Add(a, uint32(d)))
	m8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = m9
	Fn1064(m, b+8176, gq, b+800)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = nb
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[175]))
	gu = Fn3674(m, gs, 6)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = gu + gv
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bq))) = gt + 562
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nl
	Fn1392(m, b+8176, b+784, l2, b+768, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = nn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = e
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = f + br
	vv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[180]))) = vv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 37
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[181]))) = uint8(cW)
	if uint32(base.I32_wrap_i64(cW)) < 3 {
		goto aL
	}
	Fn3723(m, br)
	a = m.M
aL:
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gx == 0 {
		goto aM
	}
	no = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = nr
	R = b + 672
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S < 6 {
		goto N
	}
	if S&2147483519 == 67 {
		goto N
	}
	vw = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.B2i32(S != 7)|base.B2i32(base.I32_trunc_sat_f64_u(vw) != 0) != 0 {
		T = R
		goto aN
	}
N:
	T = b + 656
aN:
	ns = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nt
b:
	m.G0 = b + 8192
	return
a:
	return
aq:
	ei = base.F64_convert_i32_u(base.B2i32(2 < uint32(F&-5)) & base.B2i32(F&-129 != 67))
	goto ar
F:
	jE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = jF
	Fn3806(m, b+6064, b+5216, 86568, 1360664)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(l2)
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(a1)
	b7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = b7
	a2 = a0 + a1
	aP = *(*float64)(unsafe.Add(a, uint32(a2)+264))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aP
	el = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if b8 != 1 {
		goto aO
	}
	p = base.B2i32(o == 1) & base.F64_eq(el, aP)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_s(p)
	goto k
at:
	if aq == 0 {
		goto k
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = jD
	fe = Fn3680(m, b+5232)
	a = m.M
	if fe == 0 {
		goto k
	}
	goto F
aO:
	a3 = base.I32_wrap_i64(b8)
	if a3&-129 != 67 {
		goto aP
	}
	if o&127 == 67 {
		jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = jG
		jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = jH
		jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = jI
		jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = jJ
		fg = Fn3787(m, b+5200, b+5184)
		a = m.M
		p = fg
		goto v
	}
aP:
	if a3 != o {
		p = 0
		goto v
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(el) == base.I32_trunc_sat_f64_u(aP))
	goto v
G:
	jN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = jO
	Fn3806(m, b+6048, b+5152, 87736, 1360736)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 2
	fj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	vn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.B2i32(fj == 7) & base.B2i32(base.I32_trunc_sat_f64_u(vn) == 0))
	goto l
au:
	if ar == 0 {
		goto l
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = jM
	fh = Fn3680(m, b+5168)
	a = m.M
	if fh == 0 {
		goto l
	}
	goto G
H:
	jS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = jT
	Fn3806(m, b+6032, b+5120, 85032, 1360808)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = jV
	Fn3806(m, b+6016, b+5104, 88000, 1360880)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 2
	fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	vo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if fn|base.I32_trunc_sat_f64_u(vo) != 0 {
		goto aQ
	}
	eq = float64(1)
aR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = eq
	goto m
av:
	if as == 0 {
		goto m
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = jR
	fk = Fn3680(m, b+5136)
	a = m.M
	if fk == 0 {
		goto m
	}
	goto H
aQ:
	eq = float64(0)
	goto aR
I:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 37
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = b9
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(l2)
	fp = *(*int32)(unsafe.Add(a, _consts[1]))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+l2)))
	jZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ca
	j1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = j2
	Fn1287(m, b+8176, fq, b+5072, b+5056, b+5040)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = j4
	Fn3806(m, b+6000, b+5024, 85032, 1370816)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = j6
	Fn3806(m, b+5984, b+5008, 90728, 1370888)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = cb
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = j7
	z = cb & 4294967295
	goto n
aw:
	if at == 0 {
		z = y
		goto n
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = jY
	fo = Fn3680(m, b+5088)
	a = m.M
	if fo == 0 {
		z = y
		goto n
	}
	goto I
ax:
	aQ = base.F64_convert_i32_u(base.B2i32(2 < uint32(h&-5)) & base.B2i32(h&-129 != 67))
	goto ay
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = e
	rE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = rF
	Fn3806(m, b+8176, b+4912, 88368, 1371032)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dD
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = dD
	Fn1382(m, b+5952, h7, b+4896)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	rG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = rH
	Fn3806(m, b+6080, b+4880, 87736, 1371104)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = rI
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = aL
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	bM = base.I32_wrap_i64(aL)
aS:
	ia = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ia != 7 {
		goto aT
	}
	vK = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(vK) == 0 {
		goto O
	}
aT:
	rJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = rK
	Fn3806(m, b+8176, b+4864, 87736, 1371176)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = aM
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = rL
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if aM != 1 {
		goto aU
	}
	if aL != 1 {
		goto e
	}
	if base.F64_ne(e3, e2) != 0 {
		goto e
	}
P:
	rQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = rR
	Fn3806(m, b+8176, b+4816, 86568, 1371248)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dE
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = e
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(bO)
	dF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = D
	bP = f + bO
	aX = *(*float64)(unsafe.Add(a, uint32(bP)+264))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aX
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	if D != 1 {
		goto aV
	}
	if w != 1 {
		goto f
	}
	if base.F64_ne(e4, aX) != 0 {
		goto f
	}
Q:
	rW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = rX
	Fn3806(m, b+8176, b+4768, 86328, 1371320)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dG
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = rY
	if dG != 1 {
		goto d
	}
	vL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.F64_ne(vL, float64(7)) != 0 {
		goto d
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = r2
	Fn3806(m, b+8176, b+4752, 149136, 1371752)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dI
	r3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = r4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = dH
	Fn1384(m, b+8176, l2, b+4736, b+4720)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	r5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = r8
	Fn3806(m, b+8176, b+4704, 85032, 1371968)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = dJ
	Fn3806(m, b+8176, b+4688, 90728, 1372040)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dM
	r9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = sa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = dL
	Fn1385(m, l8, l2, b+4672, b+4656)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	sb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = se
	Fn1383(m, b+8176, b+4640, b+4624)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if in == 0 {
		goto aW
	}
	sf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = si
	Fn1559(m, b+8176, b+4608, 5712, b+4592, 1372328, 1)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	sj = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = sm
	Fn3806(m, b+8176, b+4576, 88008, 1372400)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = so
	iq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if iq == 0 {
		goto aX
	}
	sp = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = ss
	Fn1559(m, b+8176, b+4560, 145496, b+4544, 1372472, 1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = su
	dN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dN
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.F64_convert_i32_u(bR)
	bS = f + bR
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[181]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dO
	vM = *(*float64)(unsafe.Add(a, uint32(bS)+uint32(_consts[180])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = vM
	sv = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = sx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = dO
	Fn1559(m, b+5920, b+4528, 88368, b+4512, 1372544, 1)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	it = *(*int32)(unsafe.Add(a, uint32(d)))
	sy = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = sD
	Fn1287(m, b+8176, it, b+4496, b+4480, b+4464)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	n = l5
w:
	u1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(n))) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = u4
	Fn737(m, b+8176, l2, b+3296)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = u6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = e
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_u(am)
	b4 = f + am
	vS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b4)+uint32(_consts[180]))) = vS
	ee = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[181]))) = uint8(ef)
	if uint32(base.I32_wrap_i64(ef)) < 3 {
		goto aY
	}
	Fn3723(m, am)
	a = m.M
aY:
	js = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if js == 0 {
		goto aZ
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = va
	an = b + 3280
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ao < 6 {
		goto R
	}
	if ao&2147483519 == 67 {
		goto R
	}
	vT = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.B2i32(ao != 7)|base.B2i32(base.I32_trunc_sat_f64_u(vT) != 0) != 0 {
		ap = an
		goto a0
	}
R:
	ap = b + 3264
a0:
	vb = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vc
	goto b
s:
	qc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = qf
	Fn3806(m, b+8176, b+3216, 87736, 1374776)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = B
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = di
	*(*int64)(unsafe.Add(a, uint32(l7))) = di
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = B
	eU = *(*float64)(unsafe.Add(a, uint32(l7)))
	bC = base.I32_wrap_i64(B)
a1:
	hw = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if hw != 7 {
		goto a2
	}
	vH = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(vH) == 0 {
		goto S
	}
a2:
	qg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = qh
	Fn3806(m, b+8176, b+3200, 87736, 1374848)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = aI
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = qi
	eV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if aI != 1 {
		goto a3
	}
	if B != 1 {
		goto g
	}
	if base.F64_ne(eV, eU) != 0 {
		goto g
	}
T:
	qn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = qo
	Fn3806(m, b+8176, b+3152, 86328, 1374920)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = dj
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = qp
	if dj != 1 {
		goto c
	}
	vI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if base.F64_ne(vI, float64(4)) != 0 {
		goto c
	}
	qq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qr
	Fn3806(m, b+8176, b+3136, 147208, 1374992)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dk
	Fn3806(m, b+8176, b+3120, 96992, 1375064)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dm
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = qt
	Fn3806(m, b+8176, b+3104, 96992, 1375136)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = aJ
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = qu
	eW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	eX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if do != 1 {
		goto a4
	}
	if aJ != 1 {
		goto c
	}
	if base.F64_ne(eW, eX) != 0 {
		goto c
	}
U:
	qz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = qA
	Fn3806(m, b+8176, b+3056, 147208, 1375208)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dp
	Fn3806(m, b+8176, b+3040, 97016, 1375280)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dr
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = qC
	Fn3806(m, b+8176, b+3024, 97016, 1375352)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = aK
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = qD
	eY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if dt != 1 {
		goto a5
	}
	if aK != 1 {
		goto c
	}
	if base.F64_ne(eY, eZ) != 0 {
		goto c
	}
V:
	qI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = qL
	Fn3806(m, b+8176, b+2976, 149136, 1375424)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dv
	qM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = du
	Fn1384(m, b+8176, l2, b+2960, b+2944)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	qO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = qR
	Fn3806(m, b+8176, b+2928, 90728, 1375496)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = C
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = C
	if 1 < uint64(C+-1) {
		goto a6
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) != 1 {
		goto x
	}
W:
	qU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = qX
	Fn1385(m, l8, l2, b+2896, b+2880)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if hS == 0 {
		goto a7
	}
	qY = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = q1
	Fn1559(m, b+8176, b+2864, 5712, b+2848, 1375568, 1)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = q3
a8:
	rm = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = rm
	dz = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dz
	rn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = rn
	Fn737(m, b+8176, l2, b+2656)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = rp
	h2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h2 == 0 {
		goto a9
	}
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = rt
	ai = b + 2640
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj < 6 {
		goto X
	}
	if aj&2147483519 == 67 {
		goto X
	}
	vJ = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(aj != 7)|base.B2i32(base.I32_trunc_sat_f64_u(vJ) != 0) != 0 {
		ak = ai
		goto ba
	}
X:
	ak = b + 2624
ba:
	ru = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rv
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = e
	pM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = pN
	Fn3806(m, b+8176, b+2576, 88368, 1376360)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = df
	hl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = df
	Fn1382(m, b+5952, hl, b+2560)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = e
	hn = *(*int32)(unsafe.Add(a, uint32(d)))
	pO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = pP
	Fn1286(m, b+8176, hn, b+2544)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = pR
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[175]))
	hr = Fn3674(m, hp, 6)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = hr + hs
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bA))) = hq + 562
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = k
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = p1
	Fn1392(m, b+8176, b+2528, l2, b+2512, b+2496, b+2480, b+2464, b+2448, b+2432)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = p3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = e
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(ad)
	bB = f + ad
	vF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(bB)+uint32(_consts[180]))) = vF
	dg = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[181]))) = uint8(dh)
	if uint32(base.I32_wrap_i64(dh)) < 3 {
		goto bb
	}
	Fn3723(m, ad)
	a = m.M
bb:
	hu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hu == 0 {
		goto bc
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p7
	ae = b + 2416
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af < 6 {
		goto Y
	}
	if af&2147483519 == 67 {
		goto Y
	}
	vG = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.B2i32(af != 7)|base.B2i32(base.I32_trunc_sat_f64_u(vG) != 0) != 0 {
		ag = ae
		goto bd
	}
Y:
	ag = b + 2400
bd:
	p8 = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p9
	goto b
o:
	if h&-129 != 67 {
		goto be
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n8
	bw = 0
	gK = Fn3786(m, b+608, bw, bw)
	a = m.M
	if gK != 0 {
		goto y
	}
	if (h|128)&255 == 195 {
		goto Z
	}
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = c1
	c2 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = c2
	n9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c1
	Fn1765(m, b+6112, b+464, b+448)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
bf:
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = c3
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c3
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oe
	Fn1710(m, b+5952, b+432, b+416)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if gN != 7 {
		goto bg
	}
	vz = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(vz) == 0 {
		goto z
	}
bg:
	of = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = og
	Fn3806(m, b+8176, b+400, 86328, 1391840)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = c5
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = oh
	if c5 != 1 {
		goto z
	}
	vA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if base.F64_ne(vA, float64(6)) != 0 {
		goto z
	}
	oi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ol
	Fn3806(m, b+8176, b+384, 149136, 1391912)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = c7
	om = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = on
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c6
	Fn1384(m, b+8176, l2, b+368, b+352)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	oo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = or
	Fn1385(m, l8, l2, b+336, b+320)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if gS == 0 {
		goto bh
	}
	os = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ov
	Fn1559(m, b+8176, b+304, 5712, b+288, 1391984, 1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ox
bi:
	db = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = db
	pb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pc
	Fn737(m, b+8176, l2, b+32)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = pe
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g7 == 0 {
		goto bj
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = pi
	X = b + 16
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y < 6 {
		goto aa
	}
	if Y&2147483519 == 67 {
		goto aa
	}
	vC = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(vC) != 0) != 0 {
		Z = X
		goto bk
	}
aa:
	Z = b
bk:
	pj = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pk
	goto b
aA:
	a5 = base.I32_wrap_i64(au)
	if a5&-129 != 67 {
		goto bl
	}
	if q&127 == 67 {
		goto bm
	}
bl:
	if a5 != q {
		aS = et
		H = G
		goto aB
	}
	if base.I32_trunc_sat_f64_u(eu) != base.I32_trunc_sat_f64_u(aR) {
		goto p
	}
	goto q
bm:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = ki
	fw = Fn3787(m, b+4944, b+4928)
	a = m.M
	if fw != 0 {
		goto q
	}
	goto p
aC:
	a8 = base.I32_wrap_i64(ce)
	if a8&-129 != 67 {
		goto bn
	}
	if r&127 == 67 {
		goto bo
	}
bn:
	if a8 != r {
		aU = aS
		I = H
		goto aD
	}
	if base.I32_trunc_sat_f64_u(ev) != base.I32_trunc_sat_f64_u(aT) {
		goto r
	}
	goto s
bo:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = km
	fx = Fn3787(m, b+3248, b+3232)
	a = m.M
	if fx != 0 {
		goto s
	}
	goto r
aE:
	bb = base.I32_wrap_i64(cg)
	if bb&-129 != 67 {
		goto bp
	}
	if s&127 == 67 {
		goto bq
	}
bp:
	if bb != s {
		ex = aU
		bd = I
		goto aF
	}
	if base.I32_trunc_sat_f64_u(ew) != base.I32_trunc_sat_f64_u(aV) {
		goto t
	}
	goto u
bq:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = kq
	fy = Fn3787(m, b+2608, b+2592)
	a = m.M
	if fy != 0 {
		goto u
	}
	goto t
J:
	kw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kD
	Fn1391(m, b+6048, l2, b+2320, b+2304, b+2288, b+2272)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fC == 0 {
		goto br
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kH
	J = b + 2256
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K < 6 {
		goto ab
	}
	if K&2147483519 == 67 {
		goto ab
	}
	vr = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(vr) != 0) != 0 {
		L = J
		goto bs
	}
ab:
	L = b + 2240
bs:
	kI = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kJ
	goto b
aG:
	if cj == 0 {
		goto K
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kv
	fA = Fn3680(m, b+2336)
	a = m.M
	if fA == 0 {
		goto K
	}
	goto J
br:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kL
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = e
	kQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = kR
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	kS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kT
	Fn399(m, b+8176, fG, b+2192)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = kV
	t = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if t == 33 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 2
	fI = base.B2i32(t != 6)
	if t != 6 {
		goto bu
	}
	eC = float64(0)
bv:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = eC
	if t != 6 {
		goto ac
	}
	kW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = kX
	Fn1927(m, b+5504, b+2176)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	if 1 < uint64(cl+-1) {
		goto bw
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	eE = float64(0)
	if base.F64_gt(eD, eE)|base.F64_lt(eD, eE) == 1 {
		goto ad
	}
ae:
	lq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lt
	Fn2475(m, b+8176, b+2080, b+2064)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = lv
bx:
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = lx
by:
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = co
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = lz
	fR = Fn3804(m, b+1952, b+1936)
	a = m.M
	if fR == 0 {
		goto bz
	}
	lA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = lB
	Fn3806(m, b+8176, b+1920, 86328, 1389536)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cr
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = cs
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cq
	fT = Fn3804(m, b+1904, b+1888)
	a = m.M
	if fT == 0 {
		goto af
	}
	cu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cu
	cv = 4679905767128563712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cu
	Fn1927(m, b+5472, b+1872)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	if 1 < uint64(cw+-1) {
		goto bA
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	eH = float64(0)
	if base.F64_gt(eG, eH)|base.F64_lt(eG, eH) == 1 {
		goto ag
	}
ah:
	lY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lZ
	Fn3806(m, b+8176, b+1760, 86568, 1389752)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = cJ
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cI
	Fn2475(m, b+8176, b+1744, b+1728)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = mc
bB:
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = me
	f7 = Fn3786(m, b+1712, 186784, 26)
	a = m.M
	if f7 == 0 {
		goto af
	}
	cK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cK
	cL = 4679905767128563712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cK
	Fn1927(m, b+5456, b+1696)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	if 1 < uint64(cM+-1) {
		goto bC
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	eM = float64(0)
	if base.F64_gt(eL, eM)|base.F64_lt(eL, eM) == 1 {
		goto ai
	}
aj:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mq
	Fn2475(m, b+8176, b+1600, b+1584)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ms
bD:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = mu
	gc = Fn3786(m, b+1568, 186816, 18)
	a = m.M
	if gc != 0 {
		goto A
	}
af:
	cP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cP
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(bi)
	bj = f + bi
	N = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[214]))))
	vt = *(*float64)(unsafe.Add(a, uint32(bj)+uint32(_consts[216])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = vt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.I64_extend_i32_u(N) & 255
	if 1 < uint32((N+-1)&255) {
		goto bE
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	eO = float64(0)
	if base.F64_gt(eN, eO)|base.F64_lt(eN, eO) != 1 {
		goto B
	}
ak:
	cS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = cS
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.F64_convert_i32_u(bk)
	bl = bk
	bm = 4912
	bn = 4904
bF:
	bo = f + bl
	*(*int64)(unsafe.Add(a, uint32(bo+bn))) = 4607182418800017408
	gh = 2
	*(*uint8)(unsafe.Add(a, uint32(bo+bm))) = uint8(gh)
A:
	mD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mK
	Fn423(m, b+8176, l2, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = mM
	gj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gj == 0 {
		goto bG
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mQ
	O = b + 1248
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if P < 6 {
		goto al
	}
	if P&2147483519 == 67 {
		goto al
	}
	vu = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.B2i32(P != 7)|base.B2i32(base.I32_trunc_sat_f64_u(vu) != 0) != 0 {
		Q = O
		goto bH
	}
al:
	Q = b + 1232
bH:
	mR = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mS
	goto b
aH:
	if ck == 0 {
		goto M
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kP
	fF = Fn3680(m, b+2208)
	a = m.M
	if fF == 0 {
		goto M
	}
	goto L
bI:
	lg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lh
	Fn3806(m, b+5808, b+2016, 84024, 1688984)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ll = *(*int64)(unsafe.Add(a, uint32(l7)))
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lk
	Fn2464(m, b+8176, b+2000, b+1984, b+1968)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = lp
	goto by
ad:
	k6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = k9
	Fn3806(m, b+8176, b+2144, 84024, 1389464)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = av
	la = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ld
	Fn2464(m, b+8176, b+2128, b+2112, b+2096)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = lf
	goto bx
bw:
	if cl == 0 {
		goto ae
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = k5
	fL = Fn3680(m, b+2160)
	a = m.M
	if fL == 0 {
		goto ae
	}
	goto ad
ac:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = g
	cm = 4685654288796483584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g
	Fn1509(m, b+5584, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = k3
	Fn3692(m, b+1152)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	kY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = kZ
	Fn1896(m, b+5600, b+2048)
	a = m.M
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = k1
	bf = Fn3786(m, b+2032, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 2
	if bf != 0 {
		goto bJ
	}
	eF = float64(1)
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = eF
	if bf != 0 {
		goto bI
	}
	goto ac
bu:
	eC = float64(1)
	goto bv
bJ:
	eF = float64(0)
	goto bK
bz:
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = lN
	Fn3806(m, b+8176, b+1456, 88584, 1390040)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cD
	lO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lP
	fZ = Fn3804(m, b+1440, b+1424)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 2
	if fZ != 0 {
		goto bL
	}
	E = float64(1)
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = E
	eI = float64(0)
	if base.F64_gt(E, eI)|base.F64_lt(E, eI) != 0 {
		goto bN
	}
	cF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = cF
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(bg)
	bh = f + bg
	lQ = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[272]))))
	vs = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[215])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = vs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = lQ
bN:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ax
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = lR
	if 1 < uint64(ax+-1) {
		goto bO
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	eK = float64(0)
	if base.F64_gt(eJ, eK)|base.F64_lt(eJ, eK) != 1 {
		goto C
	}
	goto A
ag:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cx
	Fn3806(m, b+8176, b+1840, 84024, 1389608)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = cz
	lE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = lF
	Fn3806(m, b+8176, b+1824, 86568, 1389680)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = cC
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cB
	Fn2464(m, b+8176, b+1808, b+1792, b+1776)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = lL
	goto bB
bA:
	if cw == 0 {
		goto ah
	}
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lD
	fU = Fn3680(m, b+1856)
	a = m.M
	if fU == 0 {
		goto ah
	}
	goto ag
bL:
	E = float64(0)
	goto bM
C:
	lU = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lU
	lV = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lV
	Fn3806(m, b+8176, b+1392, 84560, 1390112)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ay
	Fn3806(m, b+8176, b+1376, 84576, 1390184)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = aB
	cG = 4680824958849384448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = cG
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aA
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lX
	Fn2464(m, b+8176, b+1360, b+1344, b+1328)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = e
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = f4
	bm = 4928
	bn = 4920
	goto bF
bO:
	if ax == 0 {
		goto C
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = lT
	f0 = Fn3680(m, b+1408)
	a = m.M
	if f0 != 0 {
		goto A
	}
	goto C
ai:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cN
	Fn3806(m, b+8176, b+1664, 84024, 1389824)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aC
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = mk
	Fn2464(m, b+8176, b+1648, b+1632, b+1616)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = mm
	goto bD
bC:
	if cM == 0 {
		goto aj
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = mg
	f8 = Fn3680(m, b+1680)
	a = m.M
	if f8 == 0 {
		goto aj
	}
	goto ai
B:
	mx = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = mx
	my = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = my
	Fn3806(m, b+8176, b+1536, 84560, 1389896)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aE
	Fn3806(m, b+8176, b+1520, 84576, 1389968)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = aG
	cQ = 4685659786354622464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = cQ
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aG
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = mA
	Fn2464(m, b+8176, b+1504, b+1488, b+1472)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = mC
	goto ak
bE:
	if N&255 == 0 {
		goto B
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = mw
	gd = Fn3680(m, b+1552)
	a = m.M
	if gd != 0 {
		goto ak
	}
	goto B
bG:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mU
	goto b
aI:
	if bp == 6 {
		goto bP
	}
	eP = float64(0)
bQ:
	aW = eP
	goto aJ
bP:
	eP = float64(1)
	goto bQ
aK:
	nw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = nx
	Fn3806(m, b+8176, b+1088, 86176, 1391768)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = cY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = e
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_u(bt)
	cZ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cZ
	bu = f + bt
	vx = *(*float64)(unsafe.Add(a, uint32(bu)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = vx
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c0
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ny
	gz = Fn3804(m, b+1072, b+1056)
	a = m.M
	if gz == 0 {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	nz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = nC
	gA = *(*int32)(unsafe.Add(a, uint32(d)))
	nD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = nG
	Fn1381(m, b+8176, gA, b+1040, b+1024)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = nI
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[175]))
	gE = Fn3674(m, gC, 6)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = gE + gF
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bv))) = gD + 562
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = nS
	Fn1392(m, b+8176, b+1008, l2, b+992, b+976, b+960, b+944, b+928, b+912)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = nU
	gH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gH == 0 {
		goto bS
	}
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = nY
	U = b + 896
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if V < 6 {
		goto am
	}
	if V&2147483519 == 67 {
		goto am
	}
	vy = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.B2i32(V != 7)|base.B2i32(base.I32_trunc_sat_f64_u(vy) != 0) != 0 {
		W = U
		goto bT
	}
am:
	W = b + 880
bT:
	nZ = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n0
	goto b
aM:
	nu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nv
	goto b
bR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = e
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	n3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n6
	Fn820(m, b+8176, gI, b+864, b+848)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto o
bS:
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n2
	goto b
an:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = eS
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = pr
	dd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = dd
	vD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if base.F64_eq(vD, float64(0)) != 0 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(l2)
	hc = *(*int32)(unsafe.Add(a, _consts[1]))
	hd = *(*int32)(unsafe.Add(a, uint32(hc+l2)))
	ps = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = pv
	Fn821(m, b+8176, hd, b+592, b+576)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 2
	if h == 5 {
		goto bV
	}
	eT = float64(0)
bW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = eT
	if h != 5 {
		goto bX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = base.F64_convert_i32_u(l2)
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
	hg = *(*int32)(unsafe.Add(a, uint32(hf+l2)))
	pw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = pz
	Fn822(m, b+8176, hg, b+560, b+544)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
bX:
	pA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pD
	Fn1384(m, b+6112, l2, b+528, b+512)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hj == 0 {
		goto bY
	}
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = pH
	aa = b + 496
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab < 6 {
		goto ao
	}
	if ab&2147483519 == 67 {
		goto ao
	}
	vE = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.B2i32(ab != 7)|base.B2i32(base.I32_trunc_sat_f64_u(vE) != 0) != 0 {
		ac = aa
		goto bZ
	}
ao:
	ac = b + 480
bZ:
	pI = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pJ
	goto b
b0:
	pn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = po
	Fn1896(m, b+5280, b+640)
	a = m.M
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pq
	hb = Fn3786(m, b+624, 26696, 8)
	a = m.M
	eS = base.F64_convert_i32_s(hb)
	goto an
b1:
	Fn3694(m, 42, 85048)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	Fn3694(m, 42, 85048)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn3694(m, 42, 85048)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if h == 6 {
		goto b3
	}
	eR = float64(0)
b4:
	eS = eR
	goto an
b5:
	if h == 33 {
		goto b0
	}
	goto y
Z:
	ob = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = oc
	goto bf
be:
	switch h + -1 {
	case 0, 3:
		goto Z
	case 1, 2:
		goto y
	default:
		goto b5
	}
z:
	oy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oB
	Fn1384(m, b+8176, l2, b+272, b+256)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 37
	eQ = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = eQ
	oC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oD
	Fn3806(m, b+8176, b+240, 123240, 1392056)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = c9
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	by = bx + l2
	gW = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c9
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = oF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c8
	oG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oH
	Fn1380(m, b+8176, gW, b+224, b+208, b+192)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = oJ
	gY = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if gY == 0 {
		goto b2
	}
	oK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oN
	Fn1559(m, b+8176, b+176, 5712, b+160, 1392128, 1)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oT
	Fn1559(m, b+8176, b+144, 145496, b+128, 1392200, 1)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oZ
	Fn3806(m, b+8176, b+112, 88496, 1392272)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = o1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if g2 == 0 {
		goto b1
	}
	o2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o5
	Fn1559(m, b+8176, b+96, 88496, b+80, 1392344, 1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = eQ
	g4 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = bx + g4
	da = int64(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[181]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = da
	vB = *(*float64)(unsafe.Add(a, uint32(bz)+uint32(_consts[180])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = vB
	o8 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	o9 = *(*int64)(unsafe.Add(a, uint32(l8)))
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = da
	Fn1559(m, b+5888, b+64, 88368, b+48, 1392416, 1)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto bi
bj:
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pm
	goto b
b3:
	eR = float64(1)
	goto b4
bV:
	eT = float64(1)
	goto bW
bY:
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pL
	goto b
bc:
	qa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qb
	goto b
g:
	ry = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = rB
	Fn419(m, b+8176, l2, b+2800, b+2784)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	rC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = rD
	Fn3806(m, b+8176, b+2768, 149136, 1375640)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = dB
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(l6))) = dB
	goto a1
b6:
	Fn3694(m, 42, 85048)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = e
	q8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = q9
	Fn3806(m, b+8176, b+2752, 123240, 1376216)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dy
	hX = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dy
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dx
	rc = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = rd
	Fn1156(m, b+8176, hX, b+2736, b+2720, b+2704)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = rf
	hZ = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if hZ == 0 {
		goto b6
	}
	rg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = rj
	Fn1559(m, b+8176, b+2688, 5712, b+2672, 1376288, 1)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = rl
	goto a8
a3:
	bD = base.I32_wrap_i64(aI)
	if bD&-129 != 67 {
		goto b7
	}
	if bC&-129 == 67 {
		goto b8
	}
b7:
	if bD != bC {
		goto g
	}
	if base.I32_trunc_sat_f64_u(eV) == base.I32_trunc_sat_f64_u(eU) {
		goto T
	}
	goto g
b8:
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = qm
	hy = Fn3787(m, b+3184, b+3168)
	a = m.M
	if hy == 0 {
		goto g
	}
	goto T
c:
	q4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = q7
	Fn1384(m, b+8176, l2, b+2832, b+2816)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto S
a4:
	bE = base.I32_wrap_i64(aJ)
	bF = base.I32_wrap_i64(do)
	if bF&-129 != 67 {
		goto b9
	}
	if bE&-129 == 67 {
		goto ca
	}
b9:
	if bF != bE {
		goto c
	}
	if base.I32_trunc_sat_f64_u(eW) == base.I32_trunc_sat_f64_u(eX) {
		goto U
	}
	goto c
ca:
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = qy
	hD = Fn3787(m, b+3088, b+3072)
	a = m.M
	if hD == 0 {
		goto c
	}
	goto U
a5:
	bG = base.I32_wrap_i64(aK)
	bH = base.I32_wrap_i64(dt)
	if bH&-129 != 67 {
		goto cb
	}
	if bG&-129 == 67 {
		goto cc
	}
cb:
	if bH != bG {
		goto c
	}
	if base.I32_trunc_sat_f64_u(eY) != base.I32_trunc_sat_f64_u(eZ) {
		goto c
	}
	goto V
cc:
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = qH
	hH = Fn3787(m, b+3008, b+2992)
	a = m.M
	if hH == 0 {
		goto c
	}
	goto V
x:
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[306])))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[103]))))
	ah = bI * 12
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[104])))
	hM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[105])))
	if uint32(hM) <= uint32(u) {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[104]))) = u + bJ
	hN = *(*int32)(unsafe.Add(a, _consts[106]))
	hO = 72
	*(*uint8)(unsafe.Add(a, uint32(hN+int32(uint32(u)>>4)))) = uint8(hO)
	l = u
ce:
	hQ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bK + l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = hQ
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	bL = l + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	base.MemoryFill(m, bK+bL, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(f+l))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(l)
	goto W
a6:
	if C == 0 {
		goto x
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = qT
	hL = Fn3680(m, b+2912)
	a = m.M
	if hL != 0 {
		goto W
	}
	goto x
cd:
	hP = Fn3696(m, bJ, 72)
	a = m.M
	l = hP
	goto ce
a7:
	Fn3694(m, 42, 85048)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rx
	goto b
e:
	vf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = vi
	Fn419(m, b+8176, l2, b+3904, b+3888)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	vj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = vk
	Fn3806(m, b+8176, b+3872, 149136, 1373624)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = eh
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = eg
	*(*int64)(unsafe.Add(a, uint32(l6))) = eh
	goto aS
cf:
	Fn3694(m, 42, 85048)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	uE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = uH
	Fn3806(m, b+8176, b+3456, 123240, 1374416)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = eb
	jk = *(*int32)(unsafe.Add(a, uint32(d)))
	uI = *(*int64)(unsafe.Add(a, uint32(l7)))
	uJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = uI
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ea
	uK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = uL
	Fn1282(m, b+8176, jk, b+3440, b+3424, b+3408)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = uM
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ec
	uN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = uP
	Fn1383(m, b+8176, b+3392, b+3376)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if jn == 0 {
		goto cf
	}
	uQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = uT
	Fn1559(m, b+8176, b+3360, 5712, b+3344, 1374488, 1)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = uV
	jp = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = f + jp
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[181]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ed
	vR = *(*float64)(unsafe.Add(a, uint32(b3)+uint32(_consts[180])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = vR
	uW = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	uX = *(*int64)(unsafe.Add(a, uint32(l8)))
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = uY
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = uX
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = uW
	Fn1559(m, b+5872, b+3328, 88368, b+3312, 1374560, 1)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	uZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = u0
	n = b + 6032
	goto w
cg:
	Fn3694(m, 42, 85048)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	Fn3694(m, 42, 85048)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	Fn3694(m, 42, 85048)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	Fn3694(m, 42, 85048)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	tP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = tQ
	Fn3806(m, b+8176, b+3856, 86568, 1373696)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = aO
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = tR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = e
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(bZ)
	d3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d3
	b0 = f + bZ
	aZ = *(*float64)(unsafe.Add(a, uint32(b0)+264))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.I64_extend_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aZ
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if aO != 1 {
		goto ck
	}
	if x != 1 {
		goto h
	}
	if base.F64_ne(e9, aZ) != 0 {
		goto h
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	tW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = tX
	Fn3806(m, b+8176, b+3808, 85032, 1373768)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = d4
	Fn3806(m, b+8176, b+3792, 90728, 1373840)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = d6
	tY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = tZ
	Fn3806(m, b+8176, b+3776, 123240, 1373912)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = t0
	vP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = vP
	t1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = t2
	Fn3806(m, b+5872, b+3760, 87736, 1373984)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	t8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ua
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = t7
	Fn1379(m, b+8176, i2, b+3744, b+3728, b+3712, b+3696)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = ub
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = d8
	uc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ue
	Fn1383(m, b+8176, b+3680, b+3664)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if i5 == 0 {
		goto ch
	}
	uf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ui
	Fn1559(m, b+8176, b+3648, 5712, b+3632, 1374056, 1)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	uj = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = um
	Fn1559(m, b+8176, b+3616, 145496, b+3600, 1374128, 1)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	un = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = uo
	Fn3806(m, b+5856, b+3584, 88496, 1374200)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if i8 == 0 {
		goto cg
	}
	up = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = us
	Fn1559(m, b+8176, b+3568, 88496, b+3552, 1374272, 1)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = f + jb
	vQ = *(*float64)(unsafe.Add(a, uint32(b2)+uint32(_consts[180])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = vQ
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[181]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = d9
	ut = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = uv
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d9
	Fn1559(m, b+8176, b+3536, 88368, b+3520, 1374344, 1)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(d)))
	uw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = uB
	Fn1287(m, b+8176, jd, b+3504, b+3488, b+3472)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	uC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = uD
	n = b + 6032
	goto w
aU:
	bN = base.I32_wrap_i64(aM)
	if bN&-129 != 67 {
		goto cl
	}
	if bM&-129 == 67 {
		goto cm
	}
cl:
	if bN != bM {
		goto e
	}
	if base.I32_trunc_sat_f64_u(e3) == base.I32_trunc_sat_f64_u(e2) {
		goto P
	}
	goto e
cm:
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = rP
	ic = Fn3787(m, b+4848, b+4832)
	a = m.M
	if ic == 0 {
		goto e
	}
	goto P
d:
	tL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = tO
	Fn1384(m, b+8176, l2, b+3936, b+3920)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto O
f:
	sE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = sF
	Fn3806(m, b+8176, b+4448, 157384, 1372616)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aN
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = sG
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if aN != 1 {
		goto cn
	}
	if dP != 1 {
		goto i
	}
	if base.F64_ne(e6, e5) != 0 {
		goto i
	}
j:
	ta = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = tc
	td = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = td
	Fn3806(m, b+8176, b+4176, 149136, 1373192)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dY
	te = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = tf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = dX
	Fn1384(m, b+8176, l2, b+4160, b+4144)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	tg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = tg
	th = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = tj
	Fn3806(m, b+8176, b+4128, 85032, 1373264)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = d0
	tk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = tl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = dZ
	Fn1385(m, l8, l2, b+4112, b+4096)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	tm = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = tp
	Fn1383(m, b+8176, b+4080, b+4064)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if iP == 0 {
		goto cj
	}
	tq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = tt
	Fn1559(m, b+8176, b+4048, 5712, b+4032, 1373336, 1)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	tu = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = tx
	Fn3806(m, b+8176, b+4016, 88008, 1373408)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = tz
	iS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if iS == 0 {
		goto ci
	}
	tA = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = tD
	Fn1559(m, b+8176, b+4000, 145496, b+3984, 1373480, 1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = tF
	d1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = d1
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.F64_convert_i32_u(bX)
	bY = f + bX
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[181]))))
	vO = *(*float64)(unsafe.Add(a, uint32(bY)+uint32(_consts[180])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d2
	tG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = tI
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = d2
	Fn1559(m, b+8176, b+3968, 88368, b+3952, 1373552, 1)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = tK
	n = l5
	goto w
aV:
	bQ = base.I32_wrap_i64(D)
	if bQ&-129 != 67 {
		goto co
	}
	if w&127 == 67 {
		goto cp
	}
co:
	if bQ != w {
		goto f
	}
	if base.I32_trunc_sat_f64_u(e4) == base.I32_trunc_sat_f64_u(aX) {
		goto Q
	}
	goto f
cp:
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = rV
	ie = Fn3787(m, b+4800, b+4784)
	a = m.M
	if ie == 0 {
		goto f
	}
	goto Q
aX:
	Fn3694(m, 42, 85048)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn3694(m, 42, 85048)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	iz = *(*int32)(unsafe.Add(a, uint32(d)))
	sL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = sO
	Fn1281(m, b+5744, iz, b+4400, b+4384)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	if 1 < uint64(dQ+-1) {
		goto cq
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	e8 = float64(0)
	if base.F64_gt(e7, e8)|base.F64_lt(e7, e8) != 1 {
		goto D
	}
	goto j
cn:
	bT = base.I32_wrap_i64(dP)
	bU = base.I32_wrap_i64(aN)
	if bU&-129 != 67 {
		goto cr
	}
	if bT&-129 == 67 {
		goto cs
	}
cr:
	if bU != bT {
		goto i
	}
	if base.I32_trunc_sat_f64_u(e6) != base.I32_trunc_sat_f64_u(e5) {
		goto i
	}
	goto j
cs:
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = sK
	iy = Fn3787(m, b+4432, b+4416)
	a = m.M
	if iy != 0 {
		goto j
	}
	goto i
D:
	al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	if al != 33 {
		goto ct
	}
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = sS
	Fn1896(m, b+5728, b+4352)
	a = m.M
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = sU
	iC = Fn3786(m, b+4336, 26712, 6)
	a = m.M
	aY = base.F64_convert_i32_s(iC)
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = aY
	if base.F64_eq(aY, float64(0)) != 0 {
		goto d
	}
	dR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = dR
	dS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dR
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = sW
	iD = Fn3804(m, b+4320, b+4304)
	a = m.M
	if iD != 0 {
		goto d
	}
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = sY
	Fn3806(m, b+8176, b+4288, 86176, 1372976)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = e
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(bV)
	dV = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = dV
	bW = f + bV
	vN = *(*float64)(unsafe.Add(a, uint32(bW)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = vN
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = dW
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = sZ
	iF = Fn3804(m, b+4272, b+4256)
	a = m.M
	if iF == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = e
	iG = *(*int32)(unsafe.Add(a, uint32(d)))
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = s1
	Fn1286(m, b+8176, iG, b+4240)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = s5
	Fn3806(m, b+5920, b+4224, 86568, 1373120)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = s9
	iJ = Fn3804(m, b+4208, b+4192)
	a = m.M
	if iJ == 0 {
		goto d
	}
	goto j
cq:
	if dQ == 0 {
		goto D
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = sQ
	iB = Fn3680(m, b+4368)
	a = m.M
	if iB != 0 {
		goto j
	}
	goto D
ct:
	aY = base.F64_convert_i32_u(base.B2i32(2 < uint32(al&-5)) & base.B2i32(al&-129 != 67))
	goto cu
ck:
	b1 = base.I32_wrap_i64(aO)
	if b1&-129 != 67 {
		goto cv
	}
	if x&127 == 67 {
		goto cw
	}
cv:
	if b1 != x {
		goto h
	}
	if base.I32_trunc_sat_f64_u(e9) == base.I32_trunc_sat_f64_u(aZ) {
		goto ap
	}
	goto h
cw:
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = tV
	iX = Fn3787(m, b+3840, b+3824)
	a = m.M
	if iX == 0 {
		goto h
	}
	goto ap
aZ:
	vd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ve
	goto b
}

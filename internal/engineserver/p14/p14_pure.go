package p14

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p13"
	"math"
	"unsafe"
)

func Fn16(m *base.Module) {
	a := m.M
	var g, b, h, i, c, e, j, k, f, d, l, n, o, p int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if h&1 != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if i&1 != 0 {
		goto a
	}
	c = 3
d:
	e = Fn561(m, c, b+8)
	a = m.M
	if e == 0 {
		goto e
	}
	if e != 8 {
		goto b
	}
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(j)
a:
	m.G0 = b + 16
	return
c:
	Fn1108(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1108(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn383(m, f+1)
	a = m.M
	if d == 0 {
		goto c
	}
	l = Fn562(m, c, d, f)
	a = m.M
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(o)
	p = Fn1110(m, c, d)
	a = m.M
	if p != 0 {
		goto c
	}
	Fn385(m, d)
	a = m.M
f:
	c = c + 1
	goto d
}
func Fn46(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ej, b, ek, el, A, B, em, en, d, aZ, am, eo, ep, eq, a0, a1 int32
	var a2, a3, an, er, ao, ap, es, et, eu, ev, ew, ex, F, a4, f, G int32
	var a5, L, ey, ez, eA, eB, eC, eD, N, eE, a6, eF, eG, eH, eI, eJ int32
	var eK, a7, aq, a8, O, ar, eL, as, i, a9, P, q, r, at, eM, eN int32
	var eO, ba, eP, eQ, eR, eS, eT, au, eU, eV, eW, Q, av, eX, eY, eZ int32
	var R, e0, e1, e2, e3, e4, aw, e5, e6, e7, S, e8, e9, fa, fb, fc int32
	var C, fd, h, bb, bc, fe, ax, ff, bd, be, bf, t, bg, ay, fg, fh int32
	var fi, bh, fj, fk, fl, fm, az, bi, T, aA, fn, fo, fp, fq, H, fr int32
	var fs, aB, ft, fu, fv, fw, fx, bj, fy, fz, fA, fB, fC, U, fD, aC int32
	var fE, fF, fG, V, fH, fI, fJ, fK, fL, fM, fN, fO, fP, bk, bl, aD int32
	var W, fQ, fR, fS, D, u, bm, fT, bn, fU, aE, bo, bp, fV, bq, br int32
	var fW, bs, fX, aF, bt, bu, fY, bv, fZ, f0, f1, f2, f3, f4, bw, bx int32
	var aG, X, f5, f6, f7, E, v, by, f8, bz, f9, aH, bA, bB, ga, bC int32
	var bD, gb, bE, gc, aI, bF, bG, gd, bH, ge, gf, gg, bI, gh, gi, gj int32
	var gk, bJ, bK, bL, aJ, Y, gl, gm, gn, Z, aa, gp, gq, gr, gs, bM int32
	var bN, bO, aK, ab, gt, gu, gv, I, ac, bP, gw, bQ, gx, aL, bR, bS int32
	var gy, gz, bT, gA, gB, gC int32
	var c, gD, gE, bU, w, bV, bW, gF, gG, gH, gI, gJ, bX, bY, gK, bZ int64
	var gL, gM, gN, gO, x, b0, b1, gP, gQ, gR, gS, gT, gU, b2, gV, gW int64
	var aM, gX, gY, b3, gZ, g0, b4, g1, g2, aN, b5, b6, g3, b7, b8, g4 int64
	var g5, g6, g7, g8, b9, ca, g9, cb, cc, ha, hb, hc, hd, he, cd, ce int64
	var hf, hg, hh, hi, hj, hk, hl, hm, cf, hn, ho, aO, hp, hq, J, cg int64
	var hr, hs, ht, hu, hv, hw, y, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, hN, ch, ci, hO, cj, hP, hQ, hR, hS int64
	var hT, hU, hV, hW, z, hX, hY, ck, cl, hZ, h0, cm, h1, h2, h3, cn int64
	var co, h4, h5, h6, h7, cp, cq, h8, h9, cr, cs, ct, cu, cv, ia, ib int64
	var ic, cw, id, cx, cy, cz, ie, ig, ih, ii, ij, cA, cB, cC, ik, il int64
	var im, in, io, cD, cE, cF, ip, iq, ir, is, it, cG, iu, iv, iw, cH int64
	var ix, iy, aP, cI, cJ, cK, cL, iz, iA, cM, cN, iB, iC, iD, iE, iF int64
	var iG, cO, cP, iH, iI, cQ, cR, cS, cT, cU, cV, cW, cX, iJ, iK, iL int64
	var iM, iN, iO, cY, iP, iQ, iR, iS, aQ, aR, ad, cZ, c0, iT, iU, iV int64
	var iW, iX, iY, iZ, i0, i1, i2, c1, c2, c3, c4, c5, ae, c6, i3, i4 int64
	var c7, c8, c9, da, db, af, dc, dd, i5, i6, i7, i8, i9, ja, jb, jc int64
	var jd, je, jf, de, df, ag, dg, dh, jg, jh, ji, jj, jk, jl, jm, jn int64
	var jo, jp, jq, jr, js, jt, aS, aT, ah, di, dj, ju, jv, jw, jx, jy int64
	var jz, jA, jB, jC, jD, dk, dl, dm, dn, do, ai, dp, jE, jF, dq, dr int64
	var ds, dt, du, aj, dv, dw, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP int64
	var jQ, dx, dy, ak, dz, dA, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int64
	var j1, j2, dB, dC, dD, dE, j3, j4, dF, j5, j6, j7, j8, j9, ka, kb int64
	var dG, dH, dI, dJ, kc, kd, dK, dL, dM, dN, dO, dP, dQ, dR, al, dS int64
	var s, dT, dU, dV, ke, j, kf, kg, kh, ki int64
	var kj, kk, kl, km, kn, aU, e, dW, dX, dY, dZ, aV, ko, d0, d1, d2 float64
	var d3, aW, d4, d5, d6, d7, aX, kp, kq, kr, d8, ks, K, kt, d9, ku float64
	var kv, kw, kx, ea, ky, kz, kA, kB, eb, ec, ed, ee, aY, ef, kC, k float64
	var l, kD, n, o, g, eg, eh, ei, kE, p float64
	_, _ = eA, eH
	ej = m.G0
	b = ej - 4928
	m.G0 = b
	if 33030144 <= uint32(b+2880) {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ek-(b+2880)) < 131073 {
		goto A
	}
	Fn390(m, b+2880)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
A:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A != 33 {
		goto X
	}
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gE
	B = b + 2576
	em = 0
	en = m.G0
	d = en - 48
	m.G0 = d
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	kj = *(*float64)(unsafe.Add(a, uint32(b+1968)))
	am = aZ + base.I32_trunc_sat_f64_u(kj)
	eo = *(*int32)(unsafe.Add(a, uint32(am)))
	if eo == em {
		goto Y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if ep != 0 {
		goto Z
	}
Y:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bU
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bU
d:
	bW = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bW
	gF = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gF
	a0 = base.I32_wrap_i64(bW)
	if a0 == 33 {
		goto aa
	}
	if a0 != 6 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665131079630323712
B:
	m.G0 = d + 48
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gJ
	a1 = b + 1952
	a2 = 7664
	a3 = 6
	bX = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	if bX&-129 == 67 {
		goto ac
	}
	F = 0
e:
	if F != 0 {
		goto C
	}
D:
	gs = *(*int32)(unsafe.Add(a, _consts[2]))
	bM = 72
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[4]))))
	aK = bN * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[5])))
	gt = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6])))
	if uint32(gt) <= uint32(ab) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[5]))) = ab + bO
	gu = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(gu+int32(uint32(ab)>>4)))) = uint8(bM)
	I = ab
ae:
	ac = gs + I
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	dL = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dL
	dM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dL
	bP = b + 144
	p = *(*float64)(unsafe.Add(a, uint32(bP)))
	dN = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	dO = dN + -1
	if 3 < uint64(dO) {
		goto j
	}
	switch base.I32_wrap_i64(dO) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto af
	}
	dP = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(dP) {
		goto ag
	}
	dQ = dP
ah:
	al = dQ
E:
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[2]))
	bT = gz + I
	*(*int32)(unsafe.Add(a, uint32(bT))) = 1
	if al == 0 {
		goto ai
	}
	dS = al
aj:
	*(*int64)(unsafe.Add(a, uint32(bT+gy)+16)) = dS
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = s
	dT = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = s
	dU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dU
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(I)
	dV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dV
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ke
	Fn214(m, b+2848, b+128, b+112, b+96, b+80)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kg
	Fn471(m, b+2480, b+64, b+48, b+32, b+16)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b))) = ki
	Fn1756(m, b)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
C:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bY
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gK
	a4 = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	bZ = bY & 4294967295
	if bZ != 7 {
		N = a4
		goto k
	}
	km = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	G = base.I32_trunc_sat_f64_u(km)
	a5 = f + G
	L = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+6)))
	if L == 0 {
		N = G
		goto k
	}
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gM
	ey = Fn826(m, b+1936)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey != 0 {
		N = G
		goto k
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[2]))
	eC = *(*int32)(unsafe.Add(a, _consts[8]))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eB+eC+L*24)+22)))
	if eD == 0 {
		goto ak
	}
	N = G
k:
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gO
	Fn846(m, b+2848, b+1920)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	kn = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	a6 = base.I32_trunc_sat_f64_u(kn)
	eF = *(*int32)(unsafe.Add(a, uint32(f+a6)))
	a7 = a4
	aq = N
	a8 = a6
	O = 65536
	ar = eF
al:
	eL = *(*int32)(unsafe.Add(a, _consts[9]))
	if ar != 0 {
		goto am
	}
	eg = float64(1)
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = eg
	eh = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) != 1 {
		goto ao
	}
l:
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	m.G0 = b + 4928
	return
X:
	if uint32(A&-5) < 3 {
		goto D
	}
	if A&-129 == 67 {
		goto D
	}
	goto C
Z:
	eq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	w = *(*int64)(unsafe.Add(a, uint32(aZ+eq)))
	if w == 0 {
		bV = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bV
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bV
		goto d
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
		goto d
	}
	if w&4398046511104 != 0 {
		Fn1739(m, d+32, w)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto d
ab:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665148671816368128
	goto B
aa:
	gG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gH
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	kk = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kk))
	goto B
ac:
	kl = *(*float64)(unsafe.Add(a, uint32(a1)))
	an = base.I32_trunc_sat_f64_u(kl)
	if a2 == an {
		F = 1
		goto e
	}
	er = 0
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = ao + an
	es = *(*int32)(unsafe.Add(a, uint32(ap)))
	if es != a3 {
		goto ap
	}
	if bX == 195 {
		goto aq
	}
	et = Fn1848(m, a2, an, a3)
	a = m.M
	F = et
	goto e
ap:
	F = er
	goto e
aq:
	eu = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	ev = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[10])))
	ew = *(*int32)(unsafe.Add(a, uint32(ap+6)))
	ex = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[11])))
	F = base.B2i32(eu == ev) & base.B2i32(ew == ex)
	goto e
ak:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[2]))
	eJ = *(*int32)(unsafe.Add(a, _consts[8]))
	eK = *(*int32)(unsafe.Add(a, uint32(eI+eJ+L*24)+8))
	a7 = eK + 8
	aq = G
	a8 = 0
	O = L
	ar = eG
	goto al
am:
	as = f + a8
	i = f + l1
	a9 = f + aq
	P = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aU = base.F64_convert_i32_u(l1)
	q = a7 + f + 9
	r = 0
	e = float64(1)
	at = f
ar:
	if O != 65536 {
		goto as
	}
	eM = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(eM) <= uint32(r) {
		goto m
	}
	eN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(eN) <= uint32(r) {
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(as)+4))
	x = *(*int64)(unsafe.Add(a, uint32(at+eO)))
	if x == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(x) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = x
n:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gQ
au:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+6)))
	if O == eR {
		goto f
	}
	if bZ != 7 {
		goto av
	}
	eS = *(*int32)(unsafe.Add(a, _consts[9]))
	if eS == eL {
		goto f
	}
av:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gU
	Fn713(m, b+2400, b+1904, b+1888)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if 1 < uint64(b2+-1) {
		goto aw
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) == 1 {
		goto f
	}
	g = e
b:
	bI = r + 1
	if ar != bI {
		q = q + 12
		r = bI
		e = g
		at = at + 8
		goto ar
	}
	eg = g
	goto an
m:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b1
	goto n
as:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	if eP&4 == 0 {
		g = e
		goto b
	}
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
	if b0 == 5 {
		g = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b0
	eQ = *(*int32)(unsafe.Add(a, uint32(q+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(eQ)
	goto au
at:
	if x&4398046511104 != 0 {
		ba = b + 2416
		*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto n
f:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gY
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	ko = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = b3
	if b3 != 6 {
		goto ax
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g0
	Fn993(m, b+2384, b+1776)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(b4+-1) {
		goto ay
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) == 1 {
		goto F
	}
G:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cd
	hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hf
	Fn1159(m, b+2416, b+1664, b+1648, b+1632)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hk
az:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hm
aA:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(cf+-1) {
		goto aB
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) == 1 {
		goto H
	}
	g = e
	goto b
aw:
	if b2 == 0 {
		g = e
		goto b
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gW
	au = b + 1872
	aM = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if aM != 1 {
		goto aC
	}
	dY = *(*float64)(unsafe.Add(a, uint32(au)))
	dZ = float64(0)
	Q = base.F64_gt(dY, dZ) | base.F64_lt(dY, dZ)
o:
	if Q == 0 {
		g = e
		goto b
	}
	goto f
aC:
	aV = *(*float64)(unsafe.Add(a, uint32(au)))
	if aM&-129 == 67 {
		eU = 0
		eV = *(*int32)(unsafe.Add(a, _consts[2]))
		eW = *(*int32)(unsafe.Add(a, uint32(eV+base.I32_trunc_sat_f64_u(aV))))
		Q = base.B2i32(eW != eU)
		goto o
	}
	if aM == 4 {
		Q = base.F64_ne(aV, float64(0))
		goto o
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(aV) != 0)
	goto o
ax:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b9
	Fn1867(m, b+2672, b+1856, 66696, 1255944)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g9
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cc
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = he
	Fn1166(m, b+2784, b+1840, b+1824, b+1808, b+1792)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto aA
F:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b5
	Fn1867(m, b+2736, b+1744, 66696, 1087104)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g3
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b8
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g8
	Fn1166(m, b+2768, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto az
ay:
	if b4 == 0 {
		goto G
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = g2
	av = b + 1760
	aN = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if aN != 1 {
		goto aD
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(av)))
	d3 = float64(0)
	R = base.F64_gt(d2, d3) | base.F64_lt(d2, d3)
p:
	if R == 0 {
		goto G
	}
	goto F
aD:
	aW = *(*float64)(unsafe.Add(a, uint32(av)))
	if aN&-129 == 67 {
		eX = 0
		eY = *(*int32)(unsafe.Add(a, _consts[2]))
		eZ = *(*int32)(unsafe.Add(a, uint32(eY+base.I32_trunc_sat_f64_u(aW))))
		R = base.B2i32(eZ != eX)
		goto p
	}
	if aN == 4 {
		R = base.F64_ne(aW, float64(0))
		goto p
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(aW) != 0)
	goto p
H:
	if A == 72 {
		goto aE
	}
	if A != 7 {
		goto aF
	}
	kp = *(*float64)(unsafe.Add(a, uint32(l3)))
	if aq != base.I32_trunc_sat_f64_u(kp) {
		goto c
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+6)))
	if O != e8 {
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(q+-5)))
	kq = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if e9 != base.I32_trunc_sat_f64_u(kq) {
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+2840))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if fa != fb {
		goto c
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	if fc&1 != 0 {
		goto c
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hq
	C = b + 2416
	fd = m.G0
	h = fd - 48
	m.G0 = h
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	kr = *(*float64)(unsafe.Add(a, uint32(b+1552)))
	bc = bb + base.I32_trunc_sat_f64_u(kr)
	fe = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ax = bb + fe
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+6)))
	if ff != 0 {
		goto aG
	}
	bd = ax + r*20
	d8 = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+17)))
	if J != 58 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = J
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = d8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = J
	cg = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cg
	*(*int64)(unsafe.Add(a, uint32(h))) = cg
	Fn1847(m, h+32, h)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(C))) = hs
I:
	m.G0 = h + 48
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hv
aI:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hW
	z = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = z
	if z == 0 {
		g = e
		goto b
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	az = base.I32_trunc_sat_f64_u(d9)
	if base.B2i32(z != 7)|base.B2i32(az != 0) != 1 {
		g = e
		goto b
	}
	if z&4294967295 == 2 {
		g = e
		goto b
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hY
	bi = b + 1472
	T = 0
	ck = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	if ck&-129 == 67 {
		goto aJ
	}
	H = 0
g:
	if H != 0 {
		g = e
		goto b
	}
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cl
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h0
	cm = 4680356017140137984
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cl
	Fn1173(m, b+2352, b+1456, b+1440)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if h1 != 1 {
		goto J
	}
	kv = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.F64_ne(kv, float64(0)) != 0 {
		goto J
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h3
	Fn252(m, b+2688, l1, b+1424)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	aB = base.I32_wrap_i64(z)
	if aB < 6 {
		goto q
	}
	if base.B2i32(az == 0)&base.B2i32(aB == 7) != 0 {
		goto q
	}
	if aB|128 == 195 {
		goto q
	}
	cn = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = co
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = co
	Fn795(m, b+2416, b+1408, b+1392)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = h7
q:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cq
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h9
	Fn740(m, b+2416, b+1376, b+1360)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cr
	Fn1177(m, b+2416, b+1344)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ct
	Fn252(m, b+2704, l1, b+1328)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
aK:
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ef = float64(0)
	if base.F64_gt(e, ef)|base.F64_lt(e, ef) != 1 {
		goto aL
	}
	if cY != 72 {
		goto aM
	}
	kC = *(*float64)(unsafe.Add(a, uint32(l2)))
	fN = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(kC))+12))
	if fN == 0 {
		goto aN
	}
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iS
	Fn1867(m, b+2416, b+784, 68168, 1087176)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aQ
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ad
	cZ = 4680358216163393536
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ad
	c0 = 4679408238116995072
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aR
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cZ
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c0
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iY
	Fn1697(m, b+2416, b+768, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = i0
aO:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jb
aP:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jp
	g = float64(0)
	goto b
aB:
	if cf == 0 {
		g = e
		goto b
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ho
	aw = b + 1616
	aO = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if aO != 1 {
		goto aQ
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(aw)))
	d7 = float64(0)
	S = base.F64_gt(d6, d7) | base.F64_lt(d6, d7)
r:
	if S == 0 {
		g = e
		goto b
	}
	goto H
aQ:
	aX = *(*float64)(unsafe.Add(a, uint32(aw)))
	if aO&-129 == 67 {
		e5 = 0
		e6 = *(*int32)(unsafe.Add(a, _consts[2]))
		e7 = *(*int32)(unsafe.Add(a, uint32(e6+base.I32_trunc_sat_f64_u(aX))))
		S = base.B2i32(e7 != e5)
		goto r
	}
	if aO == 4 {
		S = base.F64_ne(aX, float64(0))
		goto r
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(aX) != 0)
	goto r
h:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hV
	goto aI
i:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ci
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hO
	if base.I32_wrap_i64(ci) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(bg)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cj
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hP
	Fn1040(m, b+2416, b+1568, t)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hR
aR:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hT
	goto h
s:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ch
	goto i
c:
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hL
	Fn1160(m, b+2416, b+1536, b+1520)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hN
	goto h
aF:
	if A&-129 != 67 {
		goto c
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if hB != 1 {
		goto c
	}
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hF
	Fn584(m, b+2416, b+1504, b+1488)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hH
	goto h
aE:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if hw != 1 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto K
	}
	t = base.I32_trunc_sat_f64_u(K)
aS:
	if 2147483646 < uint32(t) {
		goto L
	}
	if base.F64_ne(K, base.F64_convert_i32_u(t)) != 0 {
		goto L
	}
	kt = *(*float64)(unsafe.Add(a, uint32(l3)))
	bg = base.I32_trunc_sat_f64_u(kt)
	ay = f + bg
	fg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(fg) <= uint32(t) {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(fh) <= uint32(t) {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	y = *(*int64)(unsafe.Add(a, uint32(f+fi+t<<3)))
	if y == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(y) {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = y
	goto i
aG:
	be = r << 3
	ht = int64(*(*uint8)(unsafe.Add(a, uint32(ax+r+be&-64))))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ht
	ks = *(*float64)(unsafe.Add(a, uint32(ax+be+r&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(C))) = ks
	goto I
aH:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(C))) = d8
	goto I
K:
	if base.F64_gt(K, float64(0)) != 0 {
		goto aU
	}
	bf = 0
aV:
	t = bf
	goto aS
aU:
	bf = -1
	goto aV
L:
	hx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hA
	Fn1160(m, b+2752, b+1600, b+1584)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto h
aT:
	if y&4398046511104 != 0 {
		bh = b + 2416
		*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto i
aJ:
	ku = *(*float64)(unsafe.Add(a, uint32(bi)))
	aA = base.I32_trunc_sat_f64_u(ku)
	if T == aA {
		H = 1
		goto g
	}
	fn = 0
	fo = *(*int32)(unsafe.Add(a, _consts[2]))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+aA)))
	if fp != T {
		goto aW
	}
	if ck == 195 {
		goto aX
	}
	fq = Fn1848(m, T, aA, T)
	a = m.M
	H = fq
	goto g
aW:
	H = fn
	goto g
aX:
	H = 1
	goto g
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = aU
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(i)+144)))
	kw = *(*float64)(unsafe.Add(a, uint32(i)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cv
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ic
	Fn1157(m, b+2416, b+1312, b+1296)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cw
	id = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = id
	if base.I32_wrap_i64(cw) == 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = 0
M:
	U = base.I32_wrap_i64(z)
	if U != 1 {
		goto aZ
	}
	if z != 1 {
		goto a0
	}
	if base.F64_eq(d9, float64(0)) != 0 {
		goto t
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = aU
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(i)+192)))
	kB = *(*float64)(unsafe.Add(a, uint32(i)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cG
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iw
	Fn1163(m, b+2256, b+1008, b+992)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(cH+-1) {
		goto a1
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	ec = float64(0)
	if base.F64_gt(eb, ec)|base.F64_lt(eb, ec) == 1 {
		goto t
	}
N:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cV
	cW = 4680357666407579648
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cX
	Fn740(m, b+2416, b+928, b+912)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iK
a2:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iM
a3:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iO
	goto aK
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	bj = base.I32_trunc_sat_f64_u(kx)
	if bj != 0 {
		goto a4
	}
	ea = float64(1)
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = ea
	if bj != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = aU
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(i)+160)))
	ky = *(*float64)(unsafe.Add(a, uint32(i)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = ky
	cy = 4680356566895951872
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cy
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cx
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cz
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ih
	Fn1171(m, b+2656, b+1280, b+1264, b+1248)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ij
	Fn1178(m, b+2640, b+1232)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	kz = *(*float64)(unsafe.Add(a, uint32(i)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = kz
	cA = 4680357116651765760
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cA
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cB
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(i)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cC
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cB
	im = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = im
	Fn1171(m, b+2608, b+1216, b+1200, b+1184)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = io
	Fn252(m, b+2416, l1, b+1168)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cE
	kA = *(*float64)(unsafe.Add(a, uint32(i)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = kA
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(i)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cF
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cD
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ir
	Fn1164(m, b+2416, b+1152, b+1136, b+1120)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = it
	goto M
a4:
	ea = float64(0)
	goto a5
aZ:
	if U < 6 {
		goto u
	}
	if base.B2i32(az == 0)&base.B2i32(U == 7) != 0 {
		goto u
	}
	if U|128 == 195 {
		goto u
	}
	cM = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cM
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cN
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cN
	Fn795(m, b+2416, b+1104, b+1088)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iE
a6:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cO
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cP
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iI
	Fn740(m, b+2416, b+1072, b+1056)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cQ
	Fn1177(m, b+2416, b+1040)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cS
	Fn252(m, b+2720, l1, b+1024)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto a3
t:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cJ
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cK
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cI
	Fn740(m, b+2416, b+960, b+944)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iA
	goto a2
a1:
	if cH == 0 {
		goto N
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iy
	aC = b + 976
	aP = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if aP != 1 {
		goto a7
	}
	ed = *(*float64)(unsafe.Add(a, uint32(aC)))
	ee = float64(0)
	V = base.F64_gt(ed, ee) | base.F64_lt(ed, ee)
v:
	if V == 0 {
		goto N
	}
	goto t
a7:
	aY = *(*float64)(unsafe.Add(a, uint32(aC)))
	if aP&-129 == 67 {
		fE = 0
		fF = *(*int32)(unsafe.Add(a, _consts[2]))
		fG = *(*int32)(unsafe.Add(a, uint32(fF+base.I32_trunc_sat_f64_u(aY))))
		V = base.B2i32(fG != fE)
		goto v
	}
	if aP == 4 {
		V = base.F64_ne(aY, float64(0))
		goto v
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(aY) != 0)
	goto v
u:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iG
	goto a6
aL:
	if cY != 72 {
		goto a8
	}
	kD = *(*float64)(unsafe.Add(a, uint32(l2)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(kD))+12))
	if f2 == 0 {
		goto a9
	}
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jt
	Fn1867(m, b+2416, b+496, 68168, 1087248)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aS
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ah
	di = 4680359315675021312
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ah
	dj = 4679408238116995072
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aT
	ju = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = di
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dj
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jz
	Fn1697(m, b+2416, b+480, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jB
ba:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jM
bb:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = j0
	g = e
	goto b
aM:
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jf
	Fn1867(m, b+2416, b+896, 68168, 1256016)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = df
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ag
	dg = 4680358216163393536
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ag
	dh = 4679408238116995072
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = de
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jg
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dh
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jl
	Fn1697(m, b+2416, b+880, b+864, b+848, b+832, b+816, b+800)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jn
	goto aP
aN:
	bk = 72
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[4]))))
	aD = P * 12
	W = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[5])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[6])))
	if uint32(fQ) <= uint32(W) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[5]))) = W + bl
	fR = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(fR+int32(uint32(W)>>4)))) = uint8(bk)
	D = W
bd:
	u = f + D
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = -536561674272880
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i2
	bm = b + 672
	k = *(*float64)(unsafe.Add(a, uint32(bm)))
	c1 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	c2 = c1 + -1
	if 3 < uint64(c2) {
		goto w
	}
	switch base.I32_wrap_i64(c2) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto be
	}
	c3 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(c3) {
		goto bf
	}
	c4 = c3
bg:
	ae = c4
O:
	fV = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = fV + D
	*(*int32)(unsafe.Add(a, uint32(bq))) = 2
	if ae == 0 {
		goto bh
	}
	c6 = ae
bi:
	*(*int64)(unsafe.Add(a, uint32(bq+8)+16)) = c6
	*(*int32)(unsafe.Add(a, uint32(u))) = 3
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = -536561674286704
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i4
	br = b + 656
	l = *(*float64)(unsafe.Add(a, uint32(br)))
	c7 = *(*int64)(unsafe.Add(a, uint32(br)+8))
	c8 = c7 + -1
	if 3 < uint64(c8) {
		goto x
	}
	switch base.I32_wrap_i64(c8) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto bj
	}
	c9 = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(c9) {
		goto bk
	}
	da = c9
bl:
	af = da
P:
	fY = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = fY + D
	*(*int32)(unsafe.Add(a, uint32(bv))) = 4
	if af == 0 {
		goto bm
	}
	dc = af
bn:
	*(*int64)(unsafe.Add(a, uint32(bv+24)+16)) = dc
	*(*int32)(unsafe.Add(a, uint32(u))) = 4
	dd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dd
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(D)
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i5
	Fn804(m, b+2416, b+640, b+624)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = i9
	goto aO
bc:
	fS = Fn1760(m, bl, bk)
	a = m.M
	D = fS
	goto bd
w:
	ae = c1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto O
be:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto w
	}
bo:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	bp = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bp:
	ae = base.I64_extend_i32_u(bp) | -2212217395085312
	goto O
bf:
	c4 = 9221120237041090560
	goto bg
Q:
	fT = 0
	bn = Fn1738(m, fT, 4)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = bn + fU
	c5 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(k, float64(0))
	if uint64(c5) < 4294967296 {
		goto bq
	}
	bo = 2
br:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bo
	bp = bn
	goto bp
bq:
	bo = 1
	goto br
bh:
	c6 = -2243003720663040
	goto bi
x:
	af = c7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto P
bj:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bs
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto x
	}
bs:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bu = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bt:
	af = base.I64_extend_i32_u(bu) | -2212217395085312
	goto P
bk:
	da = 9221120237041090560
	goto bl
R:
	fW = 0
	bs = Fn1738(m, fW, 4)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = bs + fX
	db = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(l, float64(0))
	if uint64(db) < 4294967296 {
		goto bu
	}
	bt = 2
bv:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bt
	bu = bs
	goto bt
bu:
	bt = 1
	goto bv
bm:
	dc = -2243003720663040
	goto bn
a8:
	jN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jQ
	Fn1867(m, b+2416, b+608, 68168, 1256088)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dy
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ak
	dz = 4680359315675021312
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ak
	dA = 4679408238116995072
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dx
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jR
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dA
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jW
	Fn1697(m, b+2416, b+592, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jY
	goto bb
a9:
	bw = 72
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[4]))))
	aG = P * 12
	X = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[5])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6])))
	if uint32(f5) <= uint32(X) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[5]))) = X + bx
	f6 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(X)>>4)))) = uint8(bw)
	E = X
bx:
	v = f + E
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = -536561674272864
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jD
	by = b + 384
	n = *(*float64)(unsafe.Add(a, uint32(by)))
	dk = *(*int64)(unsafe.Add(a, uint32(by)+8))
	dl = dk + -1
	if 3 < uint64(dl) {
		goto y
	}
	switch base.I32_wrap_i64(dl) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto by
	}
	dm = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(dm) {
		goto bz
	}
	dn = dm
bA:
	ai = dn
S:
	ga = *(*int32)(unsafe.Add(a, _consts[2]))
	bC = ga + E
	*(*int32)(unsafe.Add(a, uint32(bC))) = 2
	if ai == 0 {
		goto bB
	}
	dp = ai
bC:
	*(*int64)(unsafe.Add(a, uint32(bC+8)+16)) = dp
	*(*int32)(unsafe.Add(a, uint32(v))) = 3
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = -536561674286704
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jF
	bD = b + 368
	o = *(*float64)(unsafe.Add(a, uint32(bD)))
	dq = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	dr = dq + -1
	if 3 < uint64(dr) {
		goto z
	}
	switch base.I32_wrap_i64(dr) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto bD
	}
	ds = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ds) {
		goto bE
	}
	dt = ds
bF:
	aj = dt
T:
	gd = *(*int32)(unsafe.Add(a, _consts[2]))
	bH = gd + E
	*(*int32)(unsafe.Add(a, uint32(bH))) = 4
	if aj == 0 {
		goto bG
	}
	dv = aj
bH:
	*(*int64)(unsafe.Add(a, uint32(bH+24)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(v))) = 4
	dw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dw
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(E)
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jH = *(*int64)(unsafe.Add(a, uint32(l2)))
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jG
	Fn804(m, b+2416, b+352, b+336)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jK
	goto ba
bw:
	f7 = Fn1760(m, bx, bw)
	a = m.M
	E = f7
	goto bx
y:
	ai = dk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto S
by:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto y
	}
bI:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	bB = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bJ:
	ai = base.I64_extend_i32_u(bB) | -2212217395085312
	goto S
bz:
	dn = 9221120237041090560
	goto bA
U:
	f8 = 0
	bz = Fn1738(m, f8, 4)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = bz + f9
	do = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(n, float64(0))
	if uint64(do) < 4294967296 {
		goto bK
	}
	bA = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bA
	bB = bz
	goto bJ
bK:
	bA = 1
	goto bL
bB:
	dp = -2243003720663040
	goto bC
z:
	aj = dq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto T
bD:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bM
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto z
	}
bM:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	bG = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bN:
	aj = base.I64_extend_i32_u(bG) | -2212217395085312
	goto T
bE:
	dt = 9221120237041090560
	goto bF
V:
	gb = 0
	bE = Fn1738(m, gb, 4)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = bE + gc
	du = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(o, float64(0))
	if uint64(du) < 4294967296 {
		goto bO
	}
	bF = 2
bP:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bF
	bG = bE
	goto bN
bO:
	bF = 1
	goto bP
bG:
	dv = -2243003720663040
	goto bH
ao:
	gh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gh != 72 {
		goto bQ
	}
	kE = *(*float64)(unsafe.Add(a, uint32(l2)))
	gi = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(kE))+12))
	if gi == 0 {
		goto bR
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j2
	Fn1867(m, b+2800, b+240, 68168, 1087320)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dB = 4680353268361068544
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dB
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dE
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j3
	Fn1159(m, b+2816, b+224, b+208, b+192)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto l
bQ:
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kb
	Fn1867(m, b+2416, b+304, 68168, 1256160)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dH
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dI
	dJ = 4680353268361068544
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dG
	kc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kc
	Fn1159(m, b+2416, b+288, b+272, b+256)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto l
bR:
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	bK = 72
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[4]))))
	aJ = bJ * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	gl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	if uint32(gl) <= uint32(Y) {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5]))) = Y + bL
	gm = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(gm+int32(uint32(Y)>>4)))) = uint8(bK)
	Z = Y
bT:
	aa = f + Z
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = -536561674272952
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z + 16
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	dF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dF
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(Z)
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j5
	Fn804(m, b+2816, b+176, b+160)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto l
bS:
	gn = Fn1760(m, bL, bK)
	a = m.M
	Z = gn
	goto bT
ad:
	gv = Fn1760(m, bO, bM)
	a = m.M
	I = gv
	goto ae
j:
	al = dN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto E
af:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bU
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto j
	}
bU:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	bS = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bV:
	al = base.I64_extend_i32_u(bS) | -2212217395085312
	goto E
ag:
	dQ = 9221120237041090560
	goto ah
W:
	gw = 0
	bQ = Fn1738(m, gw, 4)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = bQ + gx
	dR = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(p, float64(0))
	if uint64(dR) < 4294967296 {
		goto bW
	}
	bR = 2
bX:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bR
	bS = bQ
	goto bV
bW:
	bR = 1
	goto bX
ai:
	dS = -2243003720663040
	goto aj
}
func Fn107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c5, b, c6, c7, c8, c9, da, db, aq, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, ar, dn, do, dp, dq, dr, ds, dt, du, as, at, dv int32
	var dw, dx, au, dy, X, dz, dA, dB, v, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, av, dT, Y, dU, dV, dW int32
	var w, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aw int32
	var ax, Z, x, eb, ec, ed, ee, h, ay, ef, y, eg, eh, ei, ej, az int32
	var aA, aa, z, ek, el, em, en, q, eo, aB, A, aC, ep, eq, er, es int32
	var et, eu, aD, ev, ew, ex, ey, aE, ez, aF, aG, ab, B, eA, eB, eC int32
	var eD, C, eE, eF, D, aH, aI, aJ, eG, eH, eI, aK, aL, aM, ac, E int32
	var eJ, eK, eL, r, F, aN, eM, aO, eN, ad, aP, aQ, eO, eP, aR, eQ int32
	var eR, eS, eT, eU, eV, aS, eW, aT, aU, ae, G, eX, eY, eZ, e0, H int32
	var e1, e2, I, aV, aW, aX, e3, aY, aZ, af, J, e4, e5, e6, e7, i int32
	var a0, e8, K, e9, fa, fb, fc, a1, a2, ag, L, fd, fe, ff, fg, s int32
	var fh, a3, N, a4, fi, fj, fk, fl, fm, fn, a5, fo, fp, t, p, fq int32
	var j, a6, a7, fr, O, a8, fs, a9, ba, ah, P, ft, fu, fv, fw, Q int32
	var fx, fy, R, bb, bc, bd, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var be, bf, bg, ai, S, fJ, fK, fL, u, T, bh, fM, bi, fN, aj, bj int32
	var bk, fO, fP, bl, fQ, fR, fS int32
	var c, bm, bn, fT, fU, fV, fW, bo, bp, fX, fY, ak, bq, br, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, f7, bs, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, bt, gt, gu, bu int64
	var gv, gw, bv, gx, gy, gz, gA, gB, gC, gD, gE, gF, bw, gG, gH, gI int64
	var gJ, gK, bx, by, gL, gM, gN, gO, gP, gQ, bz, gR, gS, gT, gU, bA int64
	var gV, gW, gX, gY, bB, gZ, g0, al, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, bC, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int64
	var ho, hp, bD, bE, bF, bG, hq, hr, hs, ht, hu, bH, hv, hw, hx, hy int64
	var bI, hz, hA, am, hB, hC, hD, hE, hF, hG, bJ, hH, hI, hJ, hK, hL int64
	var hM, bK, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, bL, hZ int64
	var bM, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, bN, bO, ic int64
	var id, bP, bQ, ie, ig, ih, ii, bR, bS, ij, ik, il, im, bT, in, io int64
	var ip, iq, ir, bU, bV, bW, is, it, iu, k, iv, iw, ix, iy, iz, iA int64
	var iB, iC, iD, iE, iF, iG, bX, bY, bZ, b0, iH, iI, iJ, iK, an, b1 int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, b2, b3, b4, b5, b6, b7 int64
	var b8, U, b9, l, ca, cb, cc, iV, cd, ce, d, iW, iX, iY, iZ, cf int64
	var cg, i0, i1, ch, ci, cj, ck, i2, i3, i4, i5, cl, cm, i6, i7, i8 int64
	var i9, V, ja, jb, jc, jd, je, jf, jg, jh, cn, co, ji, jj, jk, jl int64
	var n, jm, jn, jo, jp, jq, jr, js, jt, cp, ju, jv, cq, cr, cs, jw int64
	var jx, ct, jy, jz, jA, jB, jC, jD, jE, cu, cv, cw, cx, jF, jG, jH int64
	var jI, jJ, jK, jL, jM, cy, cz, jN, jO, cA, cB, jP, jQ, jR, jS, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, W, cK, o, cL, cM, cN, jT, cO, cP int64
	var e, jU, jV int64
	var cQ, cR, jW, cS, jX, jY, cT, cU, jZ, j0, cV, cW, cX, cY, ao, cZ float64
	var j1, c0, c1, c2, c3, ap, c4, j2, j3, j4, j5, j6, f, j7, j8, j9 float64
	var ka, kb, g float64
	c5 = m.G0
	b = c5 - 5136
	m.G0 = b
	if 33030144 <= uint32(b+3088) {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(c6-(b+3088)) < 131073 {
		goto l
	}
	Fn390(m, b+3088)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
l:
	c = 0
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
	c8 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c8 == 0 {
		goto B
	}
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bm
	bn = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bn
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bm
	Fn529(m, b+3072, b+2160, 68192, b+2144, 1221528, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fW
	Fn1867(m, b+2816, b+2128, 94096, 1221600)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bo
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fY
	Fn1867(m, b+2816, b+2112, 83856, 1221672)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ak
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ak
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	br = ak & 4294967295
	if br != 7 {
		goto m
	}
	aq = base.I32_trunc_sat_f64_u(cQ)
	if aq != 0 {
		goto C
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f2
	Fn1867(m, b+3024, b+192, 82888, 1221744)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if dd != 1 {
		goto D
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = f4
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_add(cR, float64(1))
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f7
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bs
	if base.I32_wrap_i64(bs) == 0 {
		goto F
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gb
	Fn529(m, b+2976, b+160, 82888, b+144, 1221816, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = cR
	dg = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if dg == 0 {
		goto G
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gf
	Fn529(m, b+2992, b+128, 82880, b+112, 1221888, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gj
	Fn1867(m, b+2960, b+96, 82880, 1221960)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+2984))
	if dj == 0 {
		goto H
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gn
	Fn529(m, b+2944, b+80, 84336, b+64, 1222032, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gq
	Fn1867(m, b+2928, b+48, 82320, 1222104)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if dm == 7 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4607182418800017408
J:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gs
	Fn1867(m, b+2896, b+32, 82320, 1222176)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	if do == 0 {
		goto K
	}
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bt
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gu
	bu = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bu
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn529(m, b+2880, b+16, 68192, b, 1222248, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
c:
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
	m.G0 = b + 5136
	return
a:
	return
L:
	fI = *(*int32)(unsafe.Add(a, _consts[2]))
	be = 72
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[4]))))
	ai = bf * 12
	S = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	if uint32(fJ) <= uint32(S) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5]))) = S + bg
	fK = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(fK+int32(uint32(S)>>4)))) = uint8(be)
	u = S
N:
	T = fI + u
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	cD = 4647345379539419136
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cD
	bh = b + 944
	g = *(*float64)(unsafe.Add(a, uint32(bh)))
	cF = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	cG = cF + -1
	if 3 < uint64(cG) {
		goto e
	}
	switch base.I32_wrap_i64(cG) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	cH = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cH) {
		goto P
	}
	cI = cH
Q:
	W = cI
n:
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[2]))
	bl = fP + u
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if W == 0 {
		goto R
	}
	cK = W
S:
	*(*int64)(unsafe.Add(a, uint32(bl+fO)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = o
	cL = 4647345379539419136
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cL
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(u)
	cN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cN
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jT
	Fn214(m, b+2816, b+928, b+912, b+896, b+880)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cP
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	Fn471(m, b+2224, b+864, b+848, b+832, b+816)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jV
	Fn1756(m, b+800)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1758(m, 42, 67216)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn1758(m, 42, 67216)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1758(m, 42, 67216)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1758(m, 42, 67216)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ht
	Fn1867(m, b+2816, b+1712, 82880, 1223184)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hu
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	av = base.B2i32(bH == 1) & base.F64_eq(j1, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(av)
	if av != 1 {
		goto X
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hy
	Fn1867(m, b+2992, b+1696, 82856, 1223256)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if 1 < uint64(bI+-1) {
		goto Y
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) == 1 {
		goto o
	}
f:
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hG
	Fn1867(m, b+2816, b+1648, 82888, 1223400)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bJ
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hH
	if base.I32_wrap_i64(bJ) != 1 {
		goto Z
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hJ
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_add(c4, float64(1))
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hM
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bK
	if base.I32_wrap_i64(bK) == 0 {
		goto W
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hQ
	Fn529(m, b+2912, b+1616, 82888, b+1600, 1223472, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = c4
ab:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if d1 == 0 {
		goto V
	}
	hR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hU
	Fn529(m, b+2816, b+1584, 82880, b+1568, 1223544, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hW
X:
	hX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hY
	Fn1867(m, b+2816, b+1552, 94136, 1223616)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bL
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hZ
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3064)))
	if bL != 1 {
		goto p
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.F64_ne(j2, float64(-1)) != 0 {
		goto p
	}
	if bM != 7 {
		goto q
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.I32_trunc_sat_f64_u(j3) != 0 {
		goto q
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h3
	Fn1867(m, b+2816, b+1152, 82880, 1223688)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = h5
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if d5 == 0 {
		goto U
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h9
	Fn529(m, b+2976, b+1136, 84336, b+1120, 1223760, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto c
ac:
	Fn1758(m, 42, 67216)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn1758(m, 42, 67216)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hp
	Fn1867(m, b+2816, b+1776, 82880, 1223112)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bE
	bF = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bG
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bD
	Fn1162(m, b+2816, b+1760, b+1744, b+1728)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto c
s:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if dM == 0 {
		goto ac
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hj
	Fn529(m, b+2816, b+1808, 82880, b+1792, 1223040, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hl
	goto r
g:
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g6
	Fn1867(m, b+2944, b+1872, 82888, 1222896)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if dJ != 1 {
		goto ae
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g8
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_add(cZ, float64(1))
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hb
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bC
	if base.I32_wrap_i64(bC) == 0 {
		goto ad
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hf
	Fn529(m, b+2896, b+1840, 82888, b+1824, 1222968, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = cZ
	goto s
K:
	Fn1758(m, 42, 67216)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn1758(m, 42, 67216)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1758(m, 42, 67216)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1758(m, 42, 67216)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1758(m, 42, 67216)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gw
	Fn1867(m, b+2816, b+2096, 68192, 1222320)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bv
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gx
	if bv != 1 {
		goto b
	}
	jX = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.F64_ne(jX, float64(0)) != 0 {
		goto b
	}
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gD
	Fn105(m, b+2864, l1, b+2080, b+2064, b+2048)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gF
	Fn1867(m, b+2816, b+2032, 83928, 1222392)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bw
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gG
	if base.I32_wrap_i64(bw) != 7 {
		goto ag
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.I32_trunc_sat_f64_u(jY) == 0 {
		goto b
	}
ag:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gI
	Fn1867(m, b+3024, b+2016, 83928, 1222464)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gK
	Fn1867(m, b+3008, b+2000, 83944, 1222536)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	by = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if by != 1 {
		goto ah
	}
	if bx != 1 {
		goto b
	}
	if base.F64_ne(cT, cU) != 0 {
		goto b
	}
t:
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gQ
	Fn1867(m, b+2816, b+1952, 94136, 1222608)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bz
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gR
	if bz != 1 {
		goto b
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.F64_ne(jZ, float64(-1)) != 0 {
		goto b
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gT
	Fn1867(m, b+2816, b+1936, 82880, 1222680)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gU
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	au = base.B2i32(bA == 1) & base.F64_eq(j0, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(au)
	if au != 1 {
		goto r
	}
	gV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gY
	Fn1867(m, b+2976, b+1920, 82856, 1222752)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(bB+-1) {
		goto ai
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto u
	}
	goto g
C:
	if aq == 0 {
		goto b
	}
	goto m
D:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f6
	Fn477(m, b+2816, b+176)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto E
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ar = base.I32_trunc_sat_f64_u(jW)
	if ar != 0 {
		goto aj
	}
	cS = float64(0)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = cS
	if ar == 0 {
		goto c
	}
	goto J
aj:
	cS = float64(1)
	goto ak
ah:
	as = base.I32_wrap_i64(bx)
	at = base.I32_wrap_i64(by)
	if at&-129 != 67 {
		goto al
	}
	if as&-129 == 67 {
		goto am
	}
al:
	if at != as {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cT) == base.I32_trunc_sat_f64_u(cU) {
		goto t
	}
	goto b
am:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gO
	dv = Fn1850(m, b+1984, b+1968)
	a = m.M
	if dv == 0 {
		goto b
	}
	goto t
u:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g2
	Fn1867(m, b+2944, b+1888, 83904, 1222824)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = g4
	goto s
ai:
	if bB == 0 {
		goto g
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g0
	X = b + 1904
	al = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if al != 1 {
		goto an
	}
	cX = *(*float64)(unsafe.Add(a, uint32(X)))
	cY = float64(0)
	v = base.F64_gt(cX, cY) | base.F64_lt(cX, cY)
h:
	if v == 0 {
		goto g
	}
	goto u
an:
	ao = *(*float64)(unsafe.Add(a, uint32(X)))
	if al&-129 == 67 {
		dz = 0
		dA = *(*int32)(unsafe.Add(a, _consts[2]))
		dB = *(*int32)(unsafe.Add(a, uint32(dA+base.I32_trunc_sat_f64_u(ao))))
		v = base.B2i32(dB != dz)
		goto h
	}
	if al == 4 {
		v = base.F64_ne(ao, float64(0))
		goto h
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0)
	goto h
ae:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ha
	Fn477(m, b+2816, b+1856)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto af
o:
	if br != 7 {
		goto ao
	}
	if base.I32_trunc_sat_f64_u(cQ) == 0 {
		goto f
	}
ao:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hC
	Fn1867(m, b+2960, b+1664, 83904, 1223328)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hE
	goto ab
Y:
	if bI == 0 {
		goto f
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hA
	Y = b + 1680
	am = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if am != 1 {
		goto ap
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(Y)))
	c3 = float64(0)
	w = base.F64_gt(c2, c3) | base.F64_lt(c2, c3)
i:
	if w == 0 {
		goto f
	}
	goto o
ap:
	ap = *(*float64)(unsafe.Add(a, uint32(Y)))
	if am&-129 == 67 {
		dU = 0
		dV = *(*int32)(unsafe.Add(a, _consts[2]))
		dW = *(*int32)(unsafe.Add(a, uint32(dV+base.I32_trunc_sat_f64_u(ap))))
		w = base.B2i32(dW != dU)
		goto i
	}
	if am == 4 {
		w = base.F64_ne(ap, float64(0))
		goto i
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(ap) != 0)
	goto i
Z:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hL
	Fn477(m, b+2816, b+1632)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aa
p:
	if bM != 7 {
		goto v
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.I32_trunc_sat_f64_u(j5) != 0 {
		goto v
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iK
	Fn1867(m, b+2816, b+480, 84336, 1224048)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = an
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = b1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l2))) = b1
	switch base.I32_wrap_i64(an) + -1 {
	case 0:
		goto aq
	default:
	case 6:
		goto ar
	}
d:
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jM
	Fn1867(m, b+2816, b+272, 94136, 1224264)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cy
	jN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jO
	Fn1867(m, b+2816, b+256, 82880, 1224336)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cB
	jP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn1162(m, b+2816, b+240, b+224, b+208)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto c
q:
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ib
	Fn1867(m, b+2816, b+1536, 83984, 1223832)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bN
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = id
	Fn1157(m, l4, b+1520, b+1504)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d9 != 0 {
		goto w
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(j4) != 0 {
		goto w
	}
	ea = 4
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[4]))))
	Z = aw * 12
	x = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	eb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(eb) <= uint32(x) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5]))) = x + ax
	ec = *(*int32)(unsafe.Add(a, _consts[7]))
	ed = 72
	*(*uint8)(unsafe.Add(a, uint32(ec+int32(uint32(x)>>4)))) = uint8(ed)
	h = x
at:
	ay = 0
	ef = *(*int32)(unsafe.Add(a, _consts[2]))
	y = ef + h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bP
	bQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bP
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ig
	Fn1160(m, b+2768, b+1424, b+1408)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ii
	Fn1834(m, h, 0, b+1392)
	a = m.M
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bR
	bS = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bR
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ik
	Fn1160(m, b+2736, b+1376, b+1360)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = im
	Fn1834(m, h, 1, b+1344)
	a = m.M
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[2]))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[4]))))
	aa = az * 12
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	ek = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	if uint32(ek) <= uint32(z) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5]))) = z + aA
	el = *(*int32)(unsafe.Add(a, _consts[7]))
	em = 72
	*(*uint8)(unsafe.Add(a, uint32(el+int32(uint32(z)>>4)))) = uint8(em)
	q = z
av:
	eo = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	A = aB + q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	aC = q + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	base.MemoryFill(m, aB+aC, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(ej+q))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(q)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bT
	in = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = in
	Fn1834(m, h, 2, b+1328)
	a = m.M
	io = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ip
	Fn1867(m, b+2976, b+1312, 82880, 1223904)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ir
	Fn1834(m, h, 3, b+1296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(h)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bU
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bU
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bW
	is = *(*int64)(unsafe.Add(a, uint32(l4)))
	it = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = is
	Fn1160(m, b+2944, b+1280, b+1264)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[13]))
	et = Fn1738(m, er, 6)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = et + eu
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aD))) = es + 307
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iy = *(*int64)(unsafe.Add(a, uint32(l4)))
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ix
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iC
	Fn106(m, b+2992, b+1248, l1, b+1232, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto c
w:
	iD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iG
	Fn1867(m, b+2816, b+1488, 82880, 1223976)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bY
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bZ
	b0 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = b0
	iH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iH
	Fn1162(m, b+2816, b+1472, b+1456, b+1440)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto c
as:
	ee = Fn1760(m, ax, 72)
	a = m.M
	h = ee
	goto at
au:
	en = Fn1760(m, aA, 72)
	a = m.M
	q = en
	goto av
v:
	iY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iZ
	Fn1867(m, b+2816, b+1104, 83984, 1224192)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cf
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i1
	Fn1157(m, b+2864, b+1088, b+1072)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+2872))
	if eV != 0 {
		goto x
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.I32_trunc_sat_f64_u(j7) != 0 {
		goto x
	}
	aS = b + 2816
	eW = 2
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[4]))))
	ae = aT * 12
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[5])))
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[6])))
	if uint32(eX) <= uint32(G) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[5]))) = G + aU
	eY = *(*int32)(unsafe.Add(a, _consts[7]))
	eZ = 7
	*(*uint8)(unsafe.Add(a, uint32(eY+int32(uint32(G)>>4)))) = uint8(eZ)
	H = G
ax:
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_convert_i32_u(H)
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[2]))
	I = e2 + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(eW)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(e1)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	aV = H + 16
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto ay
	}
	aX = aW
az:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aX
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ci
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(l2))) = ci
	e3 = 4
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[4]))))
	af = aY * 12
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	if uint32(e4) <= uint32(J) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5]))) = J + aZ
	e5 = *(*int32)(unsafe.Add(a, _consts[7]))
	e6 = 72
	*(*uint8)(unsafe.Add(a, uint32(e5+int32(uint32(J)>>4)))) = uint8(e6)
	i = J
aB:
	a0 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[2]))
	K = e8 + i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cj
	ck = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i3
	Fn1160(m, b+2480, b+784, b+768)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i5
	Fn1834(m, i, 0, b+752)
	a = m.M
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cl
	cm = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cl
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i7
	Fn1160(m, b+2448, b+736, b+720)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i9
	Fn1834(m, i, 1, b+704)
	a = m.M
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[4]))))
	ag = a1 * 12
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	fd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	if uint32(fd) <= uint32(L) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5]))) = L + a2
	fe = *(*int32)(unsafe.Add(a, _consts[7]))
	ff = 72
	*(*uint8)(unsafe.Add(a, uint32(fe+int32(uint32(L)>>4)))) = uint8(ff)
	s = L
aD:
	fh = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	N = a3 + s
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = fh
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 4
	a4 = s + 16
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(N))) = fb
	base.MemoryFill(m, a3+a4, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(fc+s))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(s)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ja
	Fn1834(m, i, 2, b+688)
	a = m.M
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jc
	Fn1834(m, i, 3, b+672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jh
	Fn1164(m, b+2816, b+656, b+640, b+624)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = co
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jj
	Fn1160(m, b+2816, b+608, b+592)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jl
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[13]))
	fm = Fn1738(m, fk, 6)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = fm + fn
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fl + 307
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jt
	Fn106(m, b+2816, b+576, l1, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto d
aq:
	eI = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = 72
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[4]))))
	ac = aL * 12
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	if uint32(eJ) <= uint32(E) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5]))) = E + aM
	eK = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(eK+int32(uint32(E)>>4)))) = uint8(aK)
	r = E
aF:
	F = eI + r
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	b2 = 4647345379539419136
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = b2
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	aN = b + 464
	f = *(*float64)(unsafe.Add(a, uint32(aN)))
	b4 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	b5 = b4 + -1
	if 3 < uint64(b5) {
		goto j
	}
	switch base.I32_wrap_i64(b5) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aG
	}
	b6 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(b6) {
		goto aH
	}
	b7 = b6
aI:
	U = b7
y:
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = eP + r
	*(*int32)(unsafe.Add(a, uint32(aR))) = 1
	if U == 0 {
		goto aJ
	}
	b9 = U
aK:
	*(*int64)(unsafe.Add(a, uint32(aR+eO)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = l
	ca = 4647345379539419136
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ca
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(r)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iV
	Fn214(m, b+2816, b+448, b+432, b+416, b+400)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ce
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	Fn471(m, b+2544, b+384, b+368, b+352, b+336)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iX
	Fn1756(m, b+320)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	j6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(j6) != 0 {
		goto d
	}
	iL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iM
	aE = b + 2816
	ez = 2
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[4]))))
	ab = aF * 12
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	if uint32(eA) <= uint32(B) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5]))) = B + aG
	eB = *(*int32)(unsafe.Add(a, _consts[7]))
	eC = 7
	*(*uint8)(unsafe.Add(a, uint32(eB+int32(uint32(B)>>4)))) = uint8(eC)
	C = B
aM:
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_convert_i32_u(C)
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[2]))
	D = eF + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(ez)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(eE)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	aH = C + 16
	aI = 2147483647
	if uint32(aH) < uint32(aI) {
		goto aN
	}
	aJ = aI
aO:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aJ
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = iO
	eG = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if eG == 0 {
		goto T
	}
	iP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iS
	Fn529(m, b+2976, b+304, 84336, b+288, 1224120, 1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iU
	goto d
aL:
	eD = Fn1760(m, aG, 7)
	a = m.M
	C = eD
	goto aM
aN:
	aJ = aH
	goto aO
aE:
	eL = Fn1760(m, aM, aK)
	a = m.M
	r = eL
	goto aF
j:
	U = b4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto y
aG:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
aP:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	aQ = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aQ:
	U = base.I64_extend_i32_u(aQ) | -2212217395085312
	goto y
aH:
	b7 = 9221120237041090560
	goto aI
z:
	eM = 0
	aO = Fn1738(m, eM, 4)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = aO + eN
	b8 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(f, float64(0))
	if uint64(b8) < 4294967296 {
		goto aR
	}
	aP = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aP
	aQ = aO
	goto aQ
aR:
	aP = 1
	goto aS
aJ:
	b9 = -2243003720663040
	goto aK
x:
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cp
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jv
	cq = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cp
	Fn1160(m, l2, b+1056, b+1040)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cr
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cr
	jw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jx
	t = b + 1024
	p = b + 1008
	fq = m.G0
	j = fq - 32
	m.G0 = j
	ct = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if ct != 1 {
		goto aT
	}
	jy = *(*int64)(unsafe.Add(a, uint32(p)+8))
	j8 = *(*float64)(unsafe.Add(a, uint32(t)))
	j9 = *(*float64)(unsafe.Add(a, uint32(p)))
	O = base.B2i32(jy == 1) & base.F64_eq(j8, j9)
k:
	m.G0 = j + 32
	if O == 0 {
		goto aU
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jE
	a8 = b + 2816
	fs = 2
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[4]))))
	ah = a9 * 12
	P = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	if uint32(ft) <= uint32(P) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5]))) = P + ba
	fu = *(*int32)(unsafe.Add(a, _consts[7]))
	fv = 7
	*(*uint8)(unsafe.Add(a, uint32(fu+int32(uint32(P)>>4)))) = uint8(fv)
	Q = P
aW:
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_convert_i32_u(Q)
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[2]))
	R = fy + Q
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(fs)
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(fx)
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 65536
	bb = Q + 16
	bc = 2147483647
	if uint32(bb) < uint32(bc) {
		goto aX
	}
	bd = bc
aY:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bd
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cv
	cw = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cw
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cx
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cu
	Fn1162(m, b+2816, b+992, b+976, b+960)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jI
	goto d
aw:
	e0 = Fn1760(m, aU, 7)
	a = m.M
	H = e0
	goto ax
ay:
	aX = aV
	goto az
aA:
	e7 = Fn1760(m, aZ, 72)
	a = m.M
	i = e7
	goto aB
aC:
	fg = Fn1760(m, a2, 72)
	a = m.M
	s = fg
	goto aD
aU:
	fA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fA == 1 {
		goto L
	}
	goto d
aT:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a7 = base.I32_wrap_i64(ct)
	if a7&-129 != 67 {
		goto aZ
	}
	if a6&-129 == 67 {
		jz = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = jz
		jA = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = jA
		jB = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(j))) = jB
		jC = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = jC
		fr = Fn1850(m, j+16, j)
		a = m.M
		O = fr
		goto k
	}
aZ:
	if a7 != a6 {
		O = 0
		goto k
	}
	ka = *(*float64)(unsafe.Add(a, uint32(t)))
	kb = *(*float64)(unsafe.Add(a, uint32(p)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(ka) == base.I32_trunc_sat_f64_u(kb))
	goto k
aV:
	fw = Fn1760(m, ba, 7)
	a = m.M
	Q = fw
	goto aW
aX:
	bd = bb
	goto aY
M:
	fL = Fn1760(m, bg, be)
	a = m.M
	u = fL
	goto N
e:
	W = cF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
O:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
a0:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a1:
	W = base.I64_extend_i32_u(bk) | -2212217395085312
	goto n
P:
	cI = 9221120237041090560
	goto Q
A:
	fM = 0
	bi = Fn1738(m, fM, 4)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = bi + fN
	cJ = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.F64_lt(g, float64(0))
	if uint64(cJ) < 4294967296 {
		goto a2
	}
	bj = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bj
	bk = bi
	goto a1
a2:
	bj = 1
	goto a3
R:
	cK = -2243003720663040
	goto S
}
func Fn268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c8, b, c9, da, p, d, O, P, db, dc, dd, x, Q, de, df, dg int32
	var y, dh, di, R, dj, dk, dl, z, aO, aP, aQ, S, dm, T, U, dn int32
	var do, q, dp, dq, dr, ds, V, dt, du, dv, A, dw, dx, dy, dz, W int32
	var dA, dB, dC, B, dD, dE, dF, aR, X, dG, dH, dI, C, aS, dJ, dK int32
	var dL, Y, dM, dN, Z, dO, dP, dQ, dR, dS, aa, dT, dU, ab, dV, dW int32
	var dX, e, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, aT, ek, aU, el, em, aV, f, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, ac int32
	var eD, eE, eF, D, eG, eH, eI, eJ, eK, ad, eL, eM, eN, E, eO, eP int32
	var r, eQ, eR, eS, eT, eU, eV, eW, k, eX, g, eY, aW, ae, eZ, e0 int32
	var aX, e1, e2, e3, e4, e5, e6, l, e7, h, e8, aY, af, e9, fa, aZ int32
	var a0, ag, F, fb, fc, fd, fe, s, ff, a1, G, a2, fg, a3, a4, ah int32
	var H, fh, fi, fj, fk, I, fl, fm, J, a5, a6, a7, i, fn, fo, a8 int32
	var fp, fq, j, fr, t, ai, a9, aj, fs, ft, fu, ak, al, am, fv, fw int32
	var ba, bb, fx, fy, fz, fA, fB, fC, fD, fE int32
	var c, fF, fG, an, fH, n, fI, fJ, fK, ao, fL, fM, fN, fO, fP, fQ int64
	var bc, bd, be, bf, fR, fS, ap, fT, fU, bg, fV, fW, fX, fY, fZ, bh int64
	var f0, f1, f2, f3, f4, bi, bj, f5, f6, bk, bl, bm, bn, f7, f8, f9 int64
	var ga, aq, gb, gc, ar, gd, ge, gf, gg, gh, gi, bo, bp, bq, br, gj int64
	var gk, gl, gm, K, bs, gn, gp, as, gq, gr, bt, gs, bu, gt, gu, gv int64
	var gw, at, gx, gy, gz, au, bv, bw, gA, gB, gC, gD, gE, gF, bx, by int64
	var gG, gH, bz, bA, gI, gJ, gK, gL, bB, gM, gN, bC, gO, gP, bD, bE int64
	var gQ, gR, bF, gS, gT, bG, gU, gV, bH, gW, gX, bI, bJ, gY, bK, bL int64
	var gZ, g0, g1, g2, g3, g4, bM, bN, g5, g6, bO, bP, bQ, bR, g7, g8 int64
	var bS, bT, g9, ha, hb, hc, hd, he, bU, bV, hf, hg, bW, hh, bX, hi int64
	var hj, bY, hk, hl, bZ, hm, hn, b0, b1, b2, ho, hp, hq, hr, hs, ht int64
	var hu, hv, hw, av, u, b3, b4, hx, hy, hz, hA, hB, hC, b5, hD, b6 int64
	var b7, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, b8, hO, hP, hQ, hR int64
	var hS, v, hT, hU, aw, hV, hW, b9, ca, cb, cc, hX, hY, cd, ce, cf int64
	var cg, hZ, h0, h1, h2, L, h3, h4, h5, ax, ch, ci, h6, h7, cj, h8 int64
	var ck, cl, h9, ia, ib, ic, cm, cn, id, ie, ig, ih, ii, ij, co, cp int64
	var ik, il, im, in, cq, cr, io, ip, iq, ir, is, it, iu, iv, iw, ix int64
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, cs, ct, iI, iJ, ay, iK int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, cu, cv, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int64
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, cw, cx int64
	var jt, cy, ju, jv, jw, jx, jy, jz, jA, jB, jC, cz, cA, jD, jE, jF int64
	var jG, jH, jI, cB, jJ, cC, jK, jL, jM, jN, jO, jP, jQ, jR, jS, cD int64
	var N, az, aA, cE, cF, aB, jT, aC, cG, cH, cI, cJ, aD, cK, cL, cM float64
	var cN, aE, jU, cO, aF, cP, cQ, cR, aG, cS, cT, cU, cV, aH, jV, cW float64
	var cX, cY, cZ, aI, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 float64
	var aJ, w, j8, j9, ka, c0, kb, aK, kc, c1, o, c2, c3, c4, aL, aM float64
	var c5, c6, c7, aN, kd, ke, kf, kg, kh, ki, kj float64
	c8 = m.G0
	b = c8 - 4688
	m.G0 = b
	if 33030144 <= uint32(b+2624) {
		goto w
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(c9-(b+2624)) < 131073 {
		goto w
	}
	Fn390(m, b+2624)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
w:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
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
	N = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	d = p + l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	az = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.I64_extend_i32_u(O) & 255
	if 1 < uint32((O+-1)&255) {
		goto M
	}
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto x
	}
	aC = aA
	n = 7
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = n
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fI
	if 1 < uint64(n+-1) {
		goto N
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = N
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	ki = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jJ
	Fn1867(m, b+4672, b+64, 70624, 1137936)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	kj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = kj
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cC
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jQ
	Fn1166(m, b+4672, b+48, b+32, b+16, b)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
b:
	fE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fE == 0 {
		goto O
	}
	jR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jS
P:
	m.G0 = b + 4688
	return
a:
	return
B:
	aC = float64(0)
	n = 7
	goto y
x:
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	jT = *(*float64)(unsafe.Add(a, uint32(d)+600))
	aC = jT
	n = fH
	goto y
M:
	if O&255 == 0 {
		goto B
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fG
	P = b + 1872
	an = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if an != 1 {
		goto Q
	}
	cE = *(*float64)(unsafe.Add(a, uint32(P)))
	cF = float64(0)
	x = base.F64_gt(cE, cF) | base.F64_lt(cE, cF)
e:
	if x == 0 {
		goto B
	}
	goto x
Q:
	aB = *(*float64)(unsafe.Add(a, uint32(P)))
	if an&-129 == 67 {
		db = 0
		dc = *(*int32)(unsafe.Add(a, _consts[2]))
		dd = *(*int32)(unsafe.Add(a, uint32(dc+base.I32_trunc_sat_f64_u(aB))))
		x = base.B2i32(dd != db)
		goto e
	}
	if an == 4 {
		x = base.F64_ne(aB, float64(0))
		goto e
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto e
z:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fM
	Fn1867(m, b+2592, b+1840, 80112, 1136856)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fQ
	Fn1867(m, b+4672, b+1824, 80136, 1136928)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bc
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if be&4294967167 != 67 {
		goto b
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bf+-1) {
		goto R
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l4)))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto C
	}
	goto b
N:
	if n == 0 {
		goto A
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fK
	Q = b + 1856
	ao = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if ao != 1 {
		goto S
	}
	cI = *(*float64)(unsafe.Add(a, uint32(Q)))
	cJ = float64(0)
	y = base.F64_gt(cI, cJ) | base.F64_lt(cI, cJ)
f:
	if y == 0 {
		goto A
	}
	goto z
S:
	aD = *(*float64)(unsafe.Add(a, uint32(Q)))
	if ao&-129 == 67 {
		de = 0
		df = *(*int32)(unsafe.Add(a, _consts[2]))
		dg = *(*int32)(unsafe.Add(a, uint32(df+base.I32_trunc_sat_f64_u(aD))))
		y = base.B2i32(dg != de)
		goto f
	}
	if ao == 4 {
		y = base.F64_ne(aD, float64(0))
		goto f
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto f
C:
	fT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fU
	aO = b + 1792
	aP = 71184
	aQ = 15
	bg = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if bg&-129 == 67 {
		goto T
	}
	q = 0
c:
	if q == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 4681006378267967488
V:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f4
	Fn1867(m, b+4672, b+1776, 91272, 1137000)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bi
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f6
	Fn1160(m, b+2576, b+1760, b+1744)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bk
	Fn1867(m, b+2496, b+1728, 66672, 1271856)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bm
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ga
	Fn1159(m, b+4672, b+1712, b+1696, b+1680)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aF
	if 1 < uint64(aq+-1) {
		goto W
	}
	cP = float64(0)
	if base.F64_gt(aF, cP)|base.F64_lt(aF, cP) != 1 {
		goto g
	}
h:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jI
	Fn267(m, b+4672, l1, b+80)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto b
R:
	if bf == 0 {
		goto b
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fS
	R = b + 1808
	ap = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if ap != 1 {
		goto X
	}
	cM = *(*float64)(unsafe.Add(a, uint32(R)))
	cN = float64(0)
	z = base.F64_gt(cM, cN) | base.F64_lt(cM, cN)
i:
	if z == 0 {
		goto b
	}
	goto C
X:
	aE = *(*float64)(unsafe.Add(a, uint32(R)))
	if ap&-129 == 67 {
		dj = 0
		dk = *(*int32)(unsafe.Add(a, _consts[2]))
		dl = *(*int32)(unsafe.Add(a, uint32(dk+base.I32_trunc_sat_f64_u(aE))))
		z = base.B2i32(dl != dj)
		goto i
	}
	if ap == 4 {
		z = base.F64_ne(aE, float64(0))
		goto i
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto i
U:
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if fZ&4294967167 == 67 {
		goto Y
	}
	cO = float64(30584)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = cO
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bh
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = f0
	goto V
T:
	jU = *(*float64)(unsafe.Add(a, uint32(aO)))
	S = base.I32_trunc_sat_f64_u(jU)
	if aP == S {
		q = 1
		goto c
	}
	dm = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = T + S
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if dn != aQ {
		goto aa
	}
	if bg == 195 {
		goto ab
	}
	do = Fn1848(m, aP, S, aQ)
	a = m.M
	q = do
	goto c
aa:
	q = dm
	goto c
ab:
	fV = *(*int64)(unsafe.Add(a, uint32(U+4)))
	fW = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	fX = *(*int64)(unsafe.Add(a, uint32(U+11)))
	fY = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	q = base.B2i32(fV == fW) & base.B2i32(fX == fY)
	goto c
Y:
	cO = float64(91256)
	goto Z
g:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ge
	Fn1867(m, b+2512, b+1648, 91272, 1137072)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gi
	Fn1160(m, b+4672, b+1632, b+1616)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bp
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bq
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bo
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gj
	Fn1162(m, b+4672, b+1600, b+1584, b+1568)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gm
	Fn1867(m, b+4672, b+1552, 80168, 1137144)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = K
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = K
	if 1 < uint64(K+-1) {
		goto ac
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto D
	}
j:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = at
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gx
	if 1 < uint64(at+-1) {
		goto ad
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto E
	}
F:
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	aV = 0
	c1 = float64(0)
	o = kc
ae:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if v&-129 != 67 {
		goto af
	}
	f = base.I32_trunc_sat_f64_u(o)
	en = *(*int32)(unsafe.Add(a, _consts[19]))
	if en != f {
		goto ag
	}
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = eo
ag:
	ep = *(*int32)(unsafe.Add(a, _consts[21]))
	if ep != f {
		goto ah
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = eq
ah:
	er = *(*int32)(unsafe.Add(a, _consts[23]))
	if er != f {
		goto ai
	}
	es = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = es
ai:
	et = *(*int32)(unsafe.Add(a, _consts[25]))
	if et != f {
		goto aj
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = eu
aj:
	ev = *(*int32)(unsafe.Add(a, _consts[27]))
	if ev != f {
		goto ak
	}
	ew = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = ew
ak:
	ex = *(*int32)(unsafe.Add(a, _consts[29]))
	if ex != f {
		goto al
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = ey
al:
	ez = *(*int32)(unsafe.Add(a, _consts[31]))
	if ez != f {
		goto am
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = eA
am:
	eB = *(*int32)(unsafe.Add(a, _consts[33]))
	if eB != f {
		goto an
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = eC
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = o
ao:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hU
	ac = b + 768
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if aw != 1 {
		goto ap
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(ac)))
	c4 = float64(0)
	D = base.F64_gt(c3, c4) | base.F64_lt(c3, c4)
k:
	if D == 0 {
		goto l
	}
aq:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hW
	Fn1867(m, b+4672, b+752, 80472, 1137360)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b9
	Fn1867(m, b+4672, b+736, 91344, 1137432)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cb
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	Fn1160(m, b+4672, b+720, b+704)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ce
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cf
	cg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cd
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hZ
	Fn1162(m, b+4672, b+688, b+672, b+656)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h2
	Fn1867(m, b+4672, b+640, 80496, 1137504)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = L
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h3
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	if 1 < uint64(L+-1) {
		goto ar
	}
	c5 = float64(0)
	if base.F64_gt(aM, c5)|base.F64_lt(aM, c5) == 1 {
		goto G
	}
d:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if eZ == 0 {
		goto as
	}
	cs = 4680268056209915904
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cs
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ct
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ct
	Fn941(m, b+4672, b+384, b+368, -222109985, 1137720)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ay
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iK
	aX = base.I32_wrap_i64(ay)
	switch aX + -58 {
	case 0, 9:
		goto at
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto H
	default:
	}
	if aX != 195 {
		goto H
	}
at:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iO
	Fn1068(m, b+4672, b+352, b+336)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iQ
I:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if e3 != 58 {
		goto au
	}
	cu = 4680268056209915904
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cv
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i0
	Fn1051(m, b+4672, b+256, b+240, -222109985, b+224, 1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i2
av:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if e6 == 58 {
		goto aw
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ja
ax:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jk
	goto h
W:
	if aq == 0 {
		goto g
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gc
	V = b + 1664
	ar = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if ar != 1 {
		goto ay
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(V)))
	cR = float64(0)
	A = base.F64_gt(cQ, cR) | base.F64_lt(cQ, cR)
m:
	if A != 0 {
		goto h
	}
	goto g
ay:
	aG = *(*float64)(unsafe.Add(a, uint32(V)))
	if ar&-129 == 67 {
		dt = 0
		du = *(*int32)(unsafe.Add(a, _consts[2]))
		dv = *(*int32)(unsafe.Add(a, uint32(du+base.I32_trunc_sat_f64_u(aG))))
		A = base.B2i32(dv != dt)
		goto m
	}
	if ar == 4 {
		A = base.F64_ne(aG, float64(0))
		goto m
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0)
	goto m
D:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gr
	Fn1867(m, b+4672, b+1520, 80184, 1137216)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bt
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 0
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bu
	if bt != bu {
		goto az
	}
	jV = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	aR = base.F64_gt(jV, float64(0))
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(aR)
	goto j
ac:
	if K == 0 {
		goto j
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gp
	W = b + 1536
	as = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if as != 1 {
		goto aB
	}
	cU = *(*float64)(unsafe.Add(a, uint32(W)))
	cV = float64(0)
	B = base.F64_gt(cU, cV) | base.F64_lt(cU, cV)
n:
	if B == 0 {
		goto j
	}
	goto D
aB:
	aH = *(*float64)(unsafe.Add(a, uint32(W)))
	if as&-129 == 67 {
		dA = 0
		dB = *(*int32)(unsafe.Add(a, _consts[2]))
		dC = *(*int32)(unsafe.Add(a, uint32(dB+base.I32_trunc_sat_f64_u(aH))))
		B = base.B2i32(dC != dA)
		goto n
	}
	if as == 4 {
		B = base.F64_ne(aH, float64(0))
		goto n
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0)
	goto n
az:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gw
	dE = Fn1862(m, b+1504, b+1488)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aR = base.B2i32(dE == -1)
	goto aA
E:
	aS = base.I32_wrap_i64(be)
	if aS < 6 {
		goto J
	}
	if (aS|128)&255 == 195 {
		goto J
	}
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bv
	bw = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bw
	gA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gA
	Fn795(m, b+4672, b+1456, b+1440)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gD
aC:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bx
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bx
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gH
	Fn740(m, b+2448, b+1424, b+1408)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = N
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+624)))
	jW = *(*float64)(unsafe.Add(a, uint32(d)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bz
	jX = *(*float64)(unsafe.Add(a, uint32(d)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = jX
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bA
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bA
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gL
	Fn1171(m, b+2384, b+1392, b+1376, b+1360)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	if Y < 6 {
		goto o
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jY) == 0) != 0 {
		goto o
	}
	if Y|128 == 195 {
		goto o
	}
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bB
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gN
	bC = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bB
	Fn795(m, b+2368, b+1344, b+1328)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
aD:
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bD
	bE = 4680248265000615936
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bD
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gR
	Fn740(m, b+2352, b+1312, b+1296)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if Z < 6 {
		goto p
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.B2i32(Z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jZ) == 0) != 0 {
		goto p
	}
	if Z|128 == 195 {
		goto p
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bF
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gT
	bG = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bF
	Fn795(m, b+2336, b+1280, b+1264)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
aE:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bH
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gX
	bI = 4681010226558664704
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bH
	Fn740(m, b+2464, b+1248, b+1232)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bJ&4294967167 == 67 {
		goto aF
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	w = j0
	u = gY
aG:
	if u&-129 != 67 {
		goto K
	}
	e = base.I32_trunc_sat_f64_u(w)
	dY = *(*int32)(unsafe.Add(a, _consts[19]))
	if dY != e {
		goto aH
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = dZ
aH:
	d0 = *(*int32)(unsafe.Add(a, _consts[21]))
	if d0 != e {
		goto aI
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = d1
aI:
	d2 = *(*int32)(unsafe.Add(a, _consts[23]))
	if d2 != e {
		goto aJ
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = d3
aJ:
	d4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if d4 != e {
		goto aK
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = d5
aK:
	d6 = *(*int32)(unsafe.Add(a, _consts[27]))
	if d6 != e {
		goto aL
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = d7
aL:
	d8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if d8 != e {
		goto aM
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = d9
aM:
	ea = *(*int32)(unsafe.Add(a, _consts[31]))
	if ea != e {
		goto aN
	}
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = eb
aN:
	ec = *(*int32)(unsafe.Add(a, _consts[33]))
	if ec != e {
		goto K
	}
	ed = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ed
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = w
	ee = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if ee == 0 {
		goto aO
	}
	b3 = 4680246615733174272
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b4
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b4
	Fn807(m, b+4672, b+912, b+896, 914141616)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hA
	if base.I32_wrap_i64(u) != 72 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	eg = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(w))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(eg)
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_add(j8, float64(2))
aR:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if hI == 1 {
		aT = b + 2448
		goto aS
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hK
	Fn489(m, b+2048, b+832)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aT = b + 2048
aS:
	j9 = *(*float64)(unsafe.Add(a, uint32(aT)))
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if hL == 1 {
		aU = b + 2416
		goto aT
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hN
	Fn489(m, b+2032, b+816)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aU = b + 2032
aT:
	ka = *(*float64)(unsafe.Add(a, uint32(aU)))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_sub(j9, ka)
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b8
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b8
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hQ
	Fn529(m, b+4672, b+800, 80184, b+784, 1137288, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	c0 = float64(0)
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.F64_ge(kb, c0) != 0 {
		goto aU
	}
	aK = c0
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = aK
	aV = base.B2i32(u == 1)
	c1 = w
	o = aK
	goto ae
ad:
	if at == 0 {
		goto F
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gz
	X = b + 1472
	au = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if au != 1 {
		goto aW
	}
	cY = *(*float64)(unsafe.Add(a, uint32(X)))
	cZ = float64(0)
	C = base.F64_gt(cY, cZ) | base.F64_lt(cY, cZ)
q:
	if C == 0 {
		goto F
	}
	goto E
aW:
	aI = *(*float64)(unsafe.Add(a, uint32(X)))
	if au&-129 == 67 {
		dG = 0
		dH = *(*int32)(unsafe.Add(a, _consts[2]))
		dI = *(*int32)(unsafe.Add(a, uint32(dH+base.I32_trunc_sat_f64_u(aI))))
		C = base.B2i32(dI != dG)
		goto q
	}
	if au == 4 {
		C = base.F64_ne(aI, float64(0))
		goto q
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0)
	goto q
J:
	gE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gF
	goto aC
o:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gP
	goto aD
p:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gV
	goto aE
aF:
	if (base.I32_wrap_i64(bJ)|128)&255 == 195 {
		goto aX
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bK
	bL = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bL
	gZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gZ
	Fn795(m, b+4672, b+1216, b+1200)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g2
aY:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bN
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g6
	Fn740(m, b+4672, b+1184, b+1168)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = N
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+672)))
	j1 = *(*float64)(unsafe.Add(a, uint32(d)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bQ
	j2 = *(*float64)(unsafe.Add(a, uint32(d)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = j2
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bO
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bR
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g8
	Fn1171(m, b+2320, b+1152, b+1136, b+1120)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if aa < 6 {
		goto r
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.B2i32(aa == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j3) == 0) != 0 {
		goto r
	}
	if aa|128 == 195 {
		goto r
	}
	bS = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bT
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bT
	Fn795(m, b+4672, b+1104, b+1088)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hc
aZ:
	bU = 4681011875826106368
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bV
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hg
	Fn740(m, b+4672, b+1072, b+1056)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bW
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hh
	ab = base.I32_wrap_i64(bW)
	if ab < 6 {
		goto s
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j4) == 0) != 0 {
		goto s
	}
	if ab|128 == 195 {
		goto s
	}
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bX
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hj
	bY = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bX
	Fn795(m, b+2432, b+1040, b+1024)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
a0:
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bZ
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hn
	b0 = 4680353268361068544
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bZ
	Fn740(m, b+2416, b+1008, b+992)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if b2&4294967167 != 67 {
		goto a1
	}
	if b1&4294967167 != 67 {
		goto t
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hr
	Fn1843(m, b+4672, b+944, b+928)
	a = m.M
a2:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	aJ = j7
	av = hw
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = aJ
	w = aJ
	u = av
	goto aG
aX:
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g4
	goto aY
r:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = he
	goto aZ
s:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hl
	goto a0
t:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hv
	Fn845(m, b+4672, b+976, b+960)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto a2
a1:
	if b2 != 1 {
		goto t
	}
	if b1 != 1 {
		goto t
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aJ = base.F64_add(j5, j6)
	av = 1
	goto a3
aO:
	Fn1758(m, 42, 67216)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	b6 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b6
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b7
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b7
	Fn1037(m, b+4672, b+864, b+848)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hH
	goto aR
aP:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hC
	Fn1167(m, b+4672, b+880)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b5
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hD
	if b5 != 1 {
		goto a4
	}
	goto aQ
aU:
	aK = float64(1)
	goto aV
l:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[4]))))
	ag = aZ * 12
	F = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	fb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	if uint32(fb) <= uint32(F) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5]))) = F + a0
	fc = *(*int32)(unsafe.Add(a, _consts[7]))
	fd = 72
	*(*uint8)(unsafe.Add(a, uint32(fc+int32(uint32(F)>>4)))) = uint8(fd)
	s = F
a6:
	ff = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	G = a1 + s
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	a2 = s + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, a1+a2, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(p+s))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(s)
	jl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jo
	fg = 3
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[4]))))
	ah = a3 * 12
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
	fh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	if uint32(fh) <= uint32(H) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5]))) = H + a4
	fi = *(*int32)(unsafe.Add(a, _consts[7]))
	fj = 7
	*(*uint8)(unsafe.Add(a, uint32(fi+int32(uint32(H)>>4)))) = uint8(fj)
	I = H
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(I)
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[2]))
	J = fm + I
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(fg)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(fl)
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 65536
	a5 = I + 16
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto a9
	}
	a7 = a6
ba:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a7
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jq
	kf = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	i = p + base.I32_trunc_sat_f64_u(kf)
	fn = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(fn)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4679625941419294720
	kg = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = kg
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(jr)
	kh = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = kh
	js = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(js)
	fo = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(fo)
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	if a8 != 0 {
		goto bb
	}
	fp = 0
	fq = m.G0
	j = fq - 32
	m.G0 = j
	fr = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[36])))
	ai = Fn1828(m, t, t)
	a = m.M
	a9 = t << 3
	if a9 == fp {
		goto bc
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	fs = *(*int32)(unsafe.Add(a, uint32(aj+ai)+4))
	base.MemoryCopy(m, aj+fs, aj+91376, a9)
bc:
	if t < 1 {
		goto bd
	}
	ft = 0
	fu = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = 91376
	al = ft
	am = fu
be:
	cw = *(*int64)(unsafe.Add(a, uint32(am+ak)))
	if cw&-8796093022208 != -1618481116086272 {
		ba = am
		goto bf
	}
	fv = Fn1837(m, base.I32_wrap_i64(cw))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(fv)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cx
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cx
	jt = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = jt
	Fn1834(m, ai, al, j)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = fw
bf:
	bb = al + 1
	if t != bb {
		ak = ak + 8
		al = bb
		am = ba
		goto be
	}
bd:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(ai)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jw
	Fn721(m, b+4672, b+192, 1055352, b+176)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
bg:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jA
	Fn222(m, b+4672, l1, b+160, b+144)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jC
	Fn1867(m, b+4672, b+128, 80496, 1137864)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jE
	Fn1179(m, b+4672, b+112, b+96)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jG
	goto h
af:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = v
	if 1 < uint64(v+-1) {
		goto bh
	}
	c2 = float64(0)
	if base.F64_gt(o, c2)|base.F64_lt(o, c2) == 1 {
		goto aq
	}
	goto l
bh:
	if v == 0 {
		goto l
	}
	goto ao
ap:
	aL = *(*float64)(unsafe.Add(a, uint32(ac)))
	if aw&-129 == 67 {
		eD = 0
		eE = *(*int32)(unsafe.Add(a, _consts[2]))
		eF = *(*int32)(unsafe.Add(a, uint32(eE+base.I32_trunc_sat_f64_u(aL))))
		D = base.B2i32(eF != eD)
		goto k
	}
	if aw == 4 {
		D = base.F64_ne(aL, float64(0))
		goto k
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(aL) != 0)
	goto k
as:
	Fn1758(m, 42, 67216)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn1758(m, 42, 67216)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if eO == 0 {
		goto bi
	}
	ch = 4680268056209915904
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ch
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ci
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	Fn941(m, b+4672, b+608, b+592, -222109985, 1137576)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cj
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h8
	r = base.I32_wrap_i64(cj)
	switch r + -58 {
	case 0, 9:
		goto bj
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto L
	default:
	}
	if r != 195 {
		goto L
	}
bj:
	ck = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ck
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cl
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cl
	Fn1068(m, b+4672, b+576, b+560)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ic
bk:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if eT != 58 {
		goto bl
	}
	cq = 4680268056209915904
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cq
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cr
	io = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cr
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ir
	Fn1051(m, b+4672, b+448, b+432, -222109985, b+416, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = it
bm:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if eW != 58 {
		goto d
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iB
	k = b + 400
	eX = m.G0
	g = eX - 32
	m.G0 = g
	eY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eY != 58 {
		ae = k
		goto bn
	}
	iC = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = iF
	aW = g + 16
	Fn1847(m, aW, g)
	a = m.M
	ae = aW
bn:
	iG = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iH
	m.G0 = g + 32
	goto d
ar:
	if L == 0 {
		goto d
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h5
	ad = b + 624
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if ax != 1 {
		goto bo
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(ad)))
	c7 = float64(0)
	E = base.F64_gt(c6, c7) | base.F64_lt(c6, c7)
u:
	if E == 0 {
		goto d
	}
	goto G
bo:
	aN = *(*float64)(unsafe.Add(a, uint32(ad)))
	if ax&-129 == 67 {
		eL = 0
		eM = *(*int32)(unsafe.Add(a, _consts[2]))
		eN = *(*int32)(unsafe.Add(a, uint32(eM+base.I32_trunc_sat_f64_u(aN))))
		E = base.B2i32(eN != eL)
		goto u
	}
	if ax == 4 {
		E = base.F64_ne(aN, float64(0))
		goto u
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aN) != 0)
	goto u
L:
	if r < 6 {
		goto v
	}
	if r != 7 {
		goto bp
	}
	kd = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(kd) == 0 {
		goto v
	}
bp:
	if r|128 == 195 {
		goto v
	}
	cm = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cn
	id = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cn
	Fn795(m, b+4672, b+544, b+528)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ih
bq:
	co = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cp
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	Fn740(m, b+4672, b+512, b+496)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = in
	goto bk
v:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ij
	goto bq
bl:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ix
	Fn529(m, b+4672, b+480, 80496, b+464, 1137648, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iz
	goto bm
H:
	if base.B2i32(ay != 1)|(aV^1) == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
		ke = *(*float64)(unsafe.Add(a, uint32(b)+2384))
		*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_add(ke, c1)
		goto I
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iU
	Fn1037(m, b+4672, b+320, b+304)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iW
	goto I
au:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i6
	Fn529(m, b+4672, b+288, 80496, b+272, 1137792, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i8
	goto av
aw:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jc
	l = b + 208
	e7 = m.G0
	h = e7 - 32
	m.G0 = h
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e8 != 58 {
		af = l
		goto br
	}
	jd = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(h))) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = jg
	aY = h + 16
	Fn1847(m, aY, h)
	a = m.M
	af = aY
br:
	jh = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ji
	m.G0 = h + 32
	goto ax
a5:
	fe = Fn1760(m, a0, 72)
	a = m.M
	s = fe
	goto a6
a7:
	fk = Fn1760(m, a4, 7)
	a = m.M
	I = fk
	goto a8
a9:
	a7 = a5
	goto ba
bb:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(a8)
	goto bg
O:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
	goto P
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var d3, b, d4, d5, bC, d6, bD, bE, ap, I, d7, d8, d9, ea, J, eb int32
	var ec, K, bF, bG, bH, aq, bI, ed, bJ, ee, ar, ef, eg, bK, e, v int32
	var bL, L, eh, ei, ej, ek, el, em, N, en, eo, ep, eq, er, es, et int32
	var as, bM, at, au, eu, av, bN, bO, aw, O, ax, ay, ev, ew, ex, az int32
	var ey, ez, eA, eB, eC, aA, eD, eE, eF, P, aB, eG, eH, eI, Q, eJ int32
	var eK, eL, eM, eN, aC, eO, eP, eQ, R, bP, bQ, bR, aD, eR, bS, bT int32
	var eS, eT, aE, aF, aG, bU, bV, bW, bX, aH, S, aI, eU, eV, eW, T int32
	var aJ, eX, eY, eZ, U, bY, bZ, b0, aK, e0, aL, aM, e1, e2, e3, e4 int32
	var e5, e6, w, b1, b2, b3, aN, e7, aO, aP, e8, e9, x, aQ, fa, fb int32
	var fc, V, b4, i, fd, fe, ff, fg, fh, fi, fj, b5, fk, b6, W, fl int32
	var fm, fn, b7, b8, X, d, b9, Y, fo, fp, ca, cb, cc, aR, Z, fq int32
	var fr, fs, y, aa, cd, ft, ce, fu, aS, cf, cg, fv, fw, ch, fx, ci int32
	var j, fy, fz, fA, fB, fC, cj, fD, ck, ab, fE, fF, fG, aT, fH, fI int32
	var fJ, ac, fK, aU, fL, fM, fN, ad, fO, z, cl, ae, fP, fQ, fR, fS int32
	var fT, fU, af, fV, fW, fX, fY, fZ, f0, f1, aV, cm, cn, aW, f2, aX int32
	var ag, A, aY, f3, f4, f5, co, f6, f7, f8, f9, ga, aZ, gb, gc, gd int32
	var ah, cp, cq, k, cr, a0, ge, gf, gg, gh, gi, gj, gk, B, gl, cs int32
	var ct, l, cu, a1, gm, gn, gp, gq, gr, gs, gt, gu, cv, gv, cw, ai int32
	var gw, gx, gy, cx, gz, gA, a2, a3, a4, gB, gC int32
	var c, cy, gD, gE, a5, gF, gG, cz, gH, gI, gJ, cA, gK, gL, cB, gM int64
	var gN, cC, cD, gO, gP, gQ, gR, cE, gS, cF, gT, gU, gV, gW, gX, gY int64
	var n, cG, cH, gZ, g0, g1, g2, g3, g4, cI, g5, g6, a6, g7, g8, cJ int64
	var g9, ha, cK, hb, hc, a7, cL, cM, hd, he, cN, hf, hg, hh, hi, hj int64
	var cO, cP, hk, hl, hm, hn, ho, hp, hq, hr, cQ, cR, hs, ht, hu, hv int64
	var hw, hx, hy, hz, a8, hA, hB, hC, a9, hD, hE, cS, ba, hF, hG, hH int64
	var bb, C, hI, hJ, bc, hK, hL, cT, cU, hM, hN, cV, hO, hP, hQ, hR int64
	var t, hS, hT, bd, hU, hV, be, o, hW, bf, cW, hX, hY, bg, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, cX, ig int64
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw int64
	var ix, iy, iz, iA, iB, iC, iD, iE, iF, cY, cZ, c0, c1, c2, aj, c3 int64
	var h, c4, iG, iH, iI, c5, p, iJ, iK, iL, iM, iN, iO, c6, c7, iP int64
	var c8, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, c9, i3 int64
	var i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, da, jf, jg, bh, jh int64
	var ji, bi, jj, jk, jl, bj, jm, jn, ak, bk, db, jo, jp, jq, jr, js int64
	var jt, q, dc, dd, ju, jv, jw, jx, jy, jz, de, jA, jB, bl, jC, jD int64
	var df, r, jE, bm, dg, jF, jG, bn, jH, jI, jJ, jK, jL, jM, bo, jN int64
	var jO, jP, jQ, jR, jS, bp, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var s, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh int64
	var ki, kj, kk, dh, di, kl, dj, km, kn, ko, dk, kp, kq, kr, ks, kt int64
	var ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, dl, kH, kI int64
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY int64
	var kZ, k0, k1 int64
	var k2, k3, dm, k4, k5, k6, k7, dn, do, dp, dq, bq, k8, dr, ds, dt float64
	var du, br, k9, dv, dw, dx, dy, bs, la, dz, dA, dB, dC, dD, bt, al float64
	var dE, dF, bu, lb, bv, am, dG, lc, dH, an, dI, dJ, dK, dL, bw, D float64
	var E, ld, dM, le, bx, lf, lg, ao, f, g, u, lh, li, lj, dN, dO float64
	var dP, dQ, dR, dS, by, dT, dU, dV, dW, bz, lk, ll, lm, dX, dY, dZ float64
	var d0, bA, F, ln, lo, d1, lp, bB, lq, G, lr, ls, H, lt, lu, d2 float64
	var lv, lw float64
	_, _, _, _ = ej, eq, fR, fY
	d3 = m.G0
	b = d3 - 4224
	m.G0 = b
	if 33030144 <= uint32(b+2160) {
		goto Q
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(d4-(b+2160)) < 131073 {
		goto Q
	}
	Fn390(m, b+2160)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
Q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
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
	bC = b + 2112
	d6 = 2
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[4]))))
	ap = bD * 12
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[6])))
	if uint32(d7) <= uint32(I) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5]))) = I + bE
	d8 = *(*int32)(unsafe.Add(a, _consts[7]))
	d9 = 7
	*(*uint8)(unsafe.Add(a, uint32(d8+int32(uint32(I)>>4)))) = uint8(d9)
	J = I
av:
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bC))) = base.F64_convert_i32_u(J)
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	K = ec + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(d6)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(eb)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	bF = J + 16
	bG = 2147483647
	if uint32(bF) < uint32(bG) {
		goto aw
	}
	bH = bG
ax:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 7
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cy
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gE
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if a5 == cy {
		X = 0
		goto k
	}
	k2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	aq = base.I32_trunc_sat_f64_u(k2)
	if a5 != 7 {
		goto ay
	}
	bI = 0
	if aq == bI {
		X = bI
		goto k
	}
ay:
	gF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gG
	Fn1867(m, b+4208, b+1680, 67952, 1070904)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cz
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gH
	if base.I32_wrap_i64(cz) == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4607182418800017408
aA:
	gI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gJ
	Fn1867(m, b+2064, b+1664, 67952, 1070976)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if ar < 6 {
		goto l
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.B2i32(ar == 7)&base.B2i32(base.I32_trunc_sat_f64_u(k4) == 0) != 0 {
		goto l
	}
	if ar|128 == 195 {
		goto l
	}
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cA
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gL
	cB = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cA
	Fn795(m, b+2048, b+1648, b+1632)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
aB:
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cC
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cC
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gP
	Fn740(m, b+2096, b+1616, b+1600)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gR
aC:
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cE
	gS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gS
	bK = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	cF = cE & 4294967295
	if cF != 7 {
		N = bK
		goto m
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	v = base.I32_trunc_sat_f64_u(k5)
	bL = e + v
	L = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+6)))
	if L == 0 {
		N = v
		goto m
	}
	gT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gU
	eh = Fn826(m, b+1584)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh != 0 {
		N = v
		goto m
	}
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[2]))
	el = *(*int32)(unsafe.Add(a, _consts[8]))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ek+el+L*24)+22)))
	if em == 0 {
		goto aD
	}
	N = v
m:
	gV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gW
	Fn846(m, b+4208, b+1568)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gY
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	eo = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(k6))))
	as = bK
	bM = N
	at = eo
	au = 65536
aE:
	eu = *(*int32)(unsafe.Add(a, _consts[9]))
	if at == 0 {
		X = as
		goto k
	}
	av = e + aq
	bN = e + l1
	bO = base.I32_wrap_i64(a5)
	aw = as
	O = 0
	ax = e
aF:
	if au != 65536 {
		goto aG
	}
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	ay = e + base.I32_trunc_sat_f64_u(k7)
	ev = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(ev) <= uint32(O) {
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(ew) <= uint32(O) {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	n = *(*int64)(unsafe.Add(a, uint32(ax+ex)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = n
o:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g0
aI:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(e+bM)+6)))
	if au == eA {
		goto e
	}
	if cF != 7 {
		goto aJ
	}
	eB = *(*int32)(unsafe.Add(a, _consts[9]))
	if eB == eu {
		goto e
	}
aJ:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g4
	Fn713(m, b+1840, b+1552, b+1536)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(cI+-1) {
		goto aK
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) == 1 {
		goto e
	}
b:
	b7 = aw + 12
	b8 = O + 1
	if at != b8 {
		aw = b7
		O = b8
		ax = ax + 8
		goto aF
	}
	X = b7
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	lg = *(*float64)(unsafe.Add(a, uint32(l7)))
	b9 = base.I32_trunc_sat_f64_u(lg)
	Y = d + b9
	fo = *(*int32)(unsafe.Add(a, uint32(Y)))
	ao = base.F64_add(base.F64_convert_i32_u(fo), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = ao
	if base.F64_ne(ao, float64(1)) != 0 {
		goto aL
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iD
	Fn529(m, b+4208, b+624, 69144, b+608, 1053408, 1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
R:
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(da+-1) {
		goto aM
	}
	dP = *(*float64)(unsafe.Add(a, uint32(l4)))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) == 1 {
		goto S
	}
d:
	kO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kT
	Fn290(m, b+2112, l1, b+64, b+48, b+32)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gA == 0 {
		goto aN
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kX
	a2 = b + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if a3 < 6 {
		goto T
	}
	if a3&2147483519 == 67 {
		goto T
	}
	lw = *(*float64)(unsafe.Add(a, uint32(a2)))
	if base.B2i32(a3 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lw) != 0) != 0 {
		a4 = a2
		goto aO
	}
T:
	a4 = b
aO:
	kY = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kZ
aP:
	m.G0 = b + 4224
	return
a:
	return
au:
	ea = Fn1760(m, bE, 7)
	a = m.M
	J = ea
	goto av
aw:
	bH = bF
	goto ax
aQ:
	Fn1758(m, 42, 67216)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bJ = base.I32_trunc_sat_f64_u(k3)
	if bJ != 0 {
		goto aR
	}
	dm = float64(0)
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = dm
	if bJ == 0 {
		goto aC
	}
	goto aA
aR:
	dm = float64(1)
	goto aS
l:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gN
	goto aB
aD:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[2]))
	es = *(*int32)(unsafe.Add(a, _consts[8]))
	et = *(*int32)(unsafe.Add(a, uint32(er+es+L*24)+8))
	as = et + 8
	bM = v
	at = ep
	au = L
	goto aE
n:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cH
	goto o
aG:
	az = e + aw
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(az+8))))
	if ey&4 == 0 {
		goto b
	}
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(az+9))))
	if cG == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cG
	ez = *(*int32)(unsafe.Add(a, uint32(az+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(ez)
	goto aI
aH:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
e:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = g8
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cJ
	k8 = *(*float64)(unsafe.Add(a, uint32(bN)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = k8
	if cJ != 6 {
		goto aT
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ha
	Fn993(m, b+1824, b+1424)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(cK+-1) {
		goto aU
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto U
	}
V:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cQ
	hs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ht = *(*int64)(unsafe.Add(a, uint32(l5)))
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hs
	Fn1159(m, b+4208, b+1312, b+1296, b+1280)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hx
aV:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hz
aW:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a8
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hA
	if 1 < uint64(a8+-1) {
		goto aX
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto W
	}
p:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ba
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hF
	if 1 < uint64(ba+-1) {
		goto aY
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) != 1 {
		goto q
	}
aZ:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hL
	bY = b + 1216
	bZ = 69112
	b0 = 6
	cT = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	if cT&-129 == 67 {
		goto a0
	}
	w = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 2
	if w != 0 {
		goto a1
	}
	bv = float64(1)
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bv
	cU = 2
	am = bv
a3:
	dG = float64(0)
	if base.F64_gt(am, dG)|base.F64_lt(am, dG) != 1 {
		t = cU
		an = am
		goto r
	}
a4:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hN
	b1 = b + 1184
	b2 = 69128
	b3 = 8
	cV = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	if cV&-129 == 67 {
		goto a5
	}
	x = 0
g:
	if x != 0 {
		goto a6
	}
	dH = float64(1)
a7:
	t = 2
	an = dH
r:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = t
	if 1 < uint64(t+-1) {
		goto a8
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	dJ = float64(0)
	if base.F64_gt(dI, dJ)|base.F64_lt(dI, dJ) == 1 {
		goto X
	}
	goto b
aK:
	if cI == 0 {
		goto b
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g6
	aA = b + 1520
	a6 = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if a6 != 1 {
		goto a9
	}
	dp = *(*float64)(unsafe.Add(a, uint32(aA)))
	dq = float64(0)
	P = base.F64_gt(dp, dq) | base.F64_lt(dp, dq)
s:
	if P == 0 {
		goto b
	}
	goto e
a9:
	bq = *(*float64)(unsafe.Add(a, uint32(aA)))
	if a6&-129 == 67 {
		eD = 0
		eE = *(*int32)(unsafe.Add(a, _consts[2]))
		eF = *(*int32)(unsafe.Add(a, uint32(eE+base.I32_trunc_sat_f64_u(bq))))
		P = base.B2i32(eF != eD)
		goto s
	}
	if a6 == 4 {
		P = base.F64_ne(bq, float64(0))
		goto s
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(bq) != 0)
	goto s
aT:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cO
	Fn1867(m, b+1936, b+1504, 66696, 1255368)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hp = *(*int64)(unsafe.Add(a, uint32(l5)))
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ho
	Fn1166(m, b+2000, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aW
U:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cL
	Fn1867(m, b+4208, b+1392, 66696, 1071048)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = k9
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = he
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cN
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hj
	Fn1166(m, b+1984, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto aV
aU:
	if cK == 0 {
		goto V
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hc
	aB = b + 1408
	a7 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if a7 != 1 {
		goto ba
	}
	dt = *(*float64)(unsafe.Add(a, uint32(aB)))
	du = float64(0)
	Q = base.F64_gt(dt, du) | base.F64_lt(dt, du)
t:
	if Q == 0 {
		goto V
	}
	goto U
ba:
	br = *(*float64)(unsafe.Add(a, uint32(aB)))
	if a7&-129 == 67 {
		eG = 0
		eH = *(*int32)(unsafe.Add(a, _consts[2]))
		eI = *(*int32)(unsafe.Add(a, uint32(eH+base.I32_trunc_sat_f64_u(br))))
		Q = base.B2i32(eI != eG)
		goto t
	}
	if a7 == 4 {
		Q = base.F64_ne(br, float64(0))
		goto t
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(br) != 0)
	goto t
W:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hE
	bP = b + 1248
	bQ = 67952
	bR = 3
	cS = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	if cS&-129 == 67 {
		goto bb
	}
	S = 0
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	if S != 0 {
		goto bc
	}
	dz = float64(1)
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = dz
	goto p
aX:
	if a8 == 0 {
		goto p
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hC
	aC = b + 1264
	a9 = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if a9 != 1 {
		goto be
	}
	dx = *(*float64)(unsafe.Add(a, uint32(aC)))
	dy = float64(0)
	R = base.F64_gt(dx, dy) | base.F64_lt(dx, dy)
v:
	if R == 0 {
		goto p
	}
	goto W
be:
	bs = *(*float64)(unsafe.Add(a, uint32(aC)))
	if a9&-129 == 67 {
		eO = 0
		eP = *(*int32)(unsafe.Add(a, _consts[2]))
		eQ = *(*int32)(unsafe.Add(a, uint32(eP+base.I32_trunc_sat_f64_u(bs))))
		R = base.B2i32(eQ != eO)
		goto v
	}
	if a9 == 4 {
		R = base.F64_ne(bs, float64(0))
		goto v
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(bs) != 0)
	goto v
bb:
	la = *(*float64)(unsafe.Add(a, uint32(bP)))
	aD = base.I32_trunc_sat_f64_u(la)
	if bQ == aD {
		S = 1
		goto u
	}
	eR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[2]))
	bT = bS + aD
	eS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if eS != bR {
		aH = eR
		goto w
	}
	if cS == 195 {
		goto bf
	}
	eT = Fn1848(m, bQ, aD, bR)
	a = m.M
	S = eT
	goto u
w:
	S = aH
	goto u
bf:
	aE = bT + 4
	aF = bS + 67956
	aG = 2
bg:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bW = base.B2i32(bU == bV)
	if bU != bV {
		aH = bW
		goto w
	}
	bX = 1
	if aG != 0 {
		aE = aE + bX
		aF = aF + bX
		aG = aG + -1
		goto bg
	}
	aH = bW
	goto w
bc:
	dz = float64(0)
	goto bd
q:
	al = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	C = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = al
	if uint64(C+-1) < 2 {
		cU = C
		am = al
		goto a3
	}
	if C != 0 {
		goto bh
	}
	t = 0
	an = al
	goto r
aY:
	if ba == 0 {
		goto q
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hH
	aI = b + 1232
	bb = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	if bb != 1 {
		goto bi
	}
	dC = *(*float64)(unsafe.Add(a, uint32(aI)))
	dD = float64(0)
	T = base.F64_gt(dC, dD) | base.F64_lt(dC, dD)
x:
	if T != 0 {
		goto aZ
	}
	goto q
bi:
	bt = *(*float64)(unsafe.Add(a, uint32(aI)))
	if bb&-129 == 67 {
		eU = 0
		eV = *(*int32)(unsafe.Add(a, _consts[2]))
		eW = *(*int32)(unsafe.Add(a, uint32(eV+base.I32_trunc_sat_f64_u(bt))))
		T = base.B2i32(eW != eU)
		goto x
	}
	if bb == 4 {
		T = base.F64_ne(bt, float64(0))
		goto x
	}
	T = base.B2i32(base.I32_trunc_sat_f64_u(bt) != 0)
	goto x
bh:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hJ
	aJ = b + 1200
	bc = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	if bc != 1 {
		goto bj
	}
	dE = *(*float64)(unsafe.Add(a, uint32(aJ)))
	dF = float64(0)
	U = base.F64_gt(dE, dF) | base.F64_lt(dE, dF)
y:
	if U == 0 {
		t = C
		an = al
		goto r
	}
	goto a4
bj:
	bu = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if bc&-129 == 67 {
		eX = 0
		eY = *(*int32)(unsafe.Add(a, _consts[2]))
		eZ = *(*int32)(unsafe.Add(a, uint32(eY+base.I32_trunc_sat_f64_u(bu))))
		U = base.B2i32(eZ != eX)
		goto y
	}
	if bc == 4 {
		U = base.F64_ne(bu, float64(0))
		goto y
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(bu) != 0)
	goto y
a0:
	lb = *(*float64)(unsafe.Add(a, uint32(bY)))
	aK = base.I32_trunc_sat_f64_u(lb)
	if bZ == aK {
		w = 1
		goto f
	}
	e0 = 0
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = aL + aK
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if e1 != b0 {
		goto bk
	}
	if cT == 195 {
		goto bl
	}
	e2 = Fn1848(m, bZ, aK, b0)
	a = m.M
	w = e2
	goto f
bk:
	w = e0
	goto f
bl:
	e3 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[39])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aM+6)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[40])))
	w = base.B2i32(e3 == e4) & base.B2i32(e5 == e6)
	goto f
a1:
	bv = float64(0)
	goto a2
a5:
	lc = *(*float64)(unsafe.Add(a, uint32(b1)))
	aN = base.I32_trunc_sat_f64_u(lc)
	if b2 == aN {
		x = 1
		goto g
	}
	e7 = 0
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = aO + aN
	e8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if e8 != b3 {
		goto bm
	}
	if cV == 195 {
		goto bn
	}
	e9 = Fn1848(m, b2, aN, b3)
	a = m.M
	x = e9
	goto g
bm:
	x = e7
	goto g
bn:
	hO = *(*int64)(unsafe.Add(a, uint32(aP+4)))
	hP = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[41])))
	hQ = *(*int64)(unsafe.Add(a, uint32(aP+4)))
	hR = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[41])))
	x = base.B2i32(hO == hP) & base.B2i32(hQ == hR)
	goto g
a6:
	dH = float64(0)
	goto a7
X:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hV
	be = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	D = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if bO != 72 {
		goto bo
	}
	if be != 1 {
		goto z
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	i = base.I32_trunc_sat_f64_u(E)
bp:
	if 2147483646 < uint32(i) {
		goto Z
	}
	if base.F64_ne(E, base.F64_convert_i32_u(i)) != 0 {
		goto Z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(fd) <= uint32(i) {
		goto h
	}
	fe = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(fe) <= uint32(i) {
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(av)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+ff+i<<3)))
	if o == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(o) {
		goto bq
	}
	bg = 1
	bx = base.F64_reinterpret_i64(o)
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = bx
A:
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1944)))
	if base.I32_wrap_i64(be) != 1 {
		goto br
	}
	b5 = base.I32_wrap_i64(cX)
	if b5 == 72 {
		goto bs
	}
	if b5 != 0 {
		goto bt
	}
	Fn1758(m, 42, 67216)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	if t == 0 {
		goto b
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hT
	aQ = b + 1168
	bd = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if bd != 1 {
		goto bu
	}
	dK = *(*float64)(unsafe.Add(a, uint32(aQ)))
	dL = float64(0)
	V = base.F64_gt(dK, dL) | base.F64_lt(dK, dL)
B:
	if V == 0 {
		goto b
	}
	goto X
bu:
	bw = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if bd&-129 == 67 {
		fa = 0
		fb = *(*int32)(unsafe.Add(a, _consts[2]))
		fc = *(*int32)(unsafe.Add(a, uint32(fb+base.I32_trunc_sat_f64_u(bw))))
		V = base.B2i32(fc != fa)
		goto B
	}
	if bd == 4 {
		V = base.F64_ne(bw, float64(0))
		goto B
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(bw) != 0)
	goto B
z:
	h9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ic
	Fn1160(m, b+4208, b+1120, b+1104)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ie
	goto A
bo:
	if bO&-129 != 67 {
		goto z
	}
	if be != 1 {
		goto z
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h6
	Fn584(m, b+4208, b+1152, b+1136)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = h8
	goto A
Y:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bv
	}
	b4 = 0
bw:
	i = b4
	goto bp
bv:
	b4 = -1
	goto bw
Z:
	hZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h2
	Fn1160(m, b+1920, b+1088, b+1072)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto A
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(aq)
	cW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hX
	Fn1040(m, b+4208, b+1056, i)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	le = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	bg = hY
	bx = le
	goto aa
bq:
	if o&4398046511104 == 0 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	ld = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	bf = hW
	dM = ld
by:
	if base.I32_wrap_i64(bf) != 0 {
		bg = bf
		bx = dM
		goto aa
	}
	goto h
bx:
	bf = int64(uint64(o)>>43) & 255
	dM = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto by
br:
	if cX == 0 {
		goto aQ
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iz
	Fn794(m, b+4208, b+1040, b+1024, b+1008)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto b
bt:
	io = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = it
	Fn794(m, b+4208, b+928, b+912, b+896)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto b
bs:
	lf = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.F64_gt(D, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	W = base.I32_trunc_sat_f64_u(D)
bz:
	if 2147483646 < uint32(W) {
		goto ac
	}
	if base.F64_ne(D, base.F64_convert_i32_u(W)) != 0 {
		goto ac
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ih
	Fn1834(m, base.I32_trunc_sat_f64_u(lf), W, b+944)
	a = m.M
	goto b
ab:
	if base.F64_gt(D, float64(0)) != 0 {
		goto bA
	}
	b6 = 0
bB:
	W = b6
	goto bz
bA:
	b6 = -1
	goto bB
ac:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = in
	Fn794(m, b+4208, b+992, b+976, b+960)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto b
aL:
	if base.F64_gt(ao, float64(1)) == 0 {
		goto R
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	cb = 72
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[4]))))
	aR = ca * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[5])))
	fq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	if uint32(fq) <= uint32(Z) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[5]))) = Z + cc
	fr = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(Z)>>4)))) = uint8(cb)
	y = Z
bD:
	aa = d + y
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iF
	cd = b + 880
	f = *(*float64)(unsafe.Add(a, uint32(cd)))
	cY = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	cZ = cY + -1
	if 3 < uint64(cZ) {
		goto C
	}
	switch base.I32_wrap_i64(cZ) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto bE
	}
	c0 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(c0) {
		goto bF
	}
	c1 = c0
bG:
	aj = c1
ad:
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[2]))
	ch = fw + y
	*(*int32)(unsafe.Add(a, uint32(ch))) = 1
	if aj == 0 {
		goto bH
	}
	c3 = aj
bI:
	*(*int64)(unsafe.Add(a, uint32(ch+fv)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h
	c4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iG
	Fn892(m, b+1888, b+864, b+848, b+832)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	g = float64(0)
bJ:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iI
	c5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	u = base.F64_add(g, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = u
	if base.F64_gt(u, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	j = base.I32_trunc_sat_f64_u(u)
bK:
	if 2147483646 < uint32(j) {
		goto af
	}
	if base.F64_ne(u, base.F64_convert_i32_u(j)) != 0 {
		goto af
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(fy) <= uint32(j) {
		goto D
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(fz) <= uint32(j) {
		goto D
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+fA+j<<3)))
	if p == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(p) {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = p
E:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c7
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iP
	if base.I32_wrap_i64(c7) != 0 {
		goto bM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(b9)
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c8
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iQ
	Fn1040(m, b+2032, b+784, j)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
bM:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iS
bN:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if cj == 72 {
		goto bO
	}
	if cj != 0 {
		goto bP
	}
	Fn1758(m, 42, 67216)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	fs = Fn1760(m, cc, cb)
	a = m.M
	y = fs
	goto bD
C:
	aj = cY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto ad
bE:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bQ
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto C
	}
bQ:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto ag
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto ag
	}
	cg = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bR:
	aj = base.I64_extend_i32_u(cg) | -2212217395085312
	goto ad
bF:
	c1 = 9221120237041090560
	goto bG
ag:
	ft = 0
	ce = Fn1738(m, ft, 4)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = ce + fu
	c2 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(f, float64(0))
	if uint64(c2) < 4294967296 {
		goto bS
	}
	cf = 2
bT:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cf
	cg = ce
	goto bR
bS:
	cf = 1
	goto bT
bH:
	c3 = -2243003720663040
	goto bI
bU:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = je
	Fn529(m, b+4208, b+656, 69144, b+640, 1053480, 1)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto R
ae:
	if base.F64_gt(u, float64(0)) != 0 {
		goto bV
	}
	ci = 0
bW:
	j = ci
	goto bK
bV:
	ci = -1
	goto bW
D:
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c6
	goto E
af:
	iJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iM
	Fn789(m, b+4208, b+816, b+800)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iO
	goto bN
bL:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto E
ah:
	dO = base.F64_add(g, float64(1))
	if base.F64_lt(dO, ao) != 0 {
		g = dO
		goto bJ
	}
	goto bU
bP:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i8
	Fn794(m, b+4208, b+704, b+688, b+672)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ja
	goto ah
bO:
	lh = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	ab = base.I32_trunc_sat_f64_u(g)
bX:
	if 2147483646 < uint32(ab) {
		goto aj
	}
	if base.F64_ne(g, base.F64_convert_i32_u(ab)) != 0 {
		goto aj
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iU
	Fn1834(m, base.I32_trunc_sat_f64_u(lh), ab, b+720)
	a = m.M
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	li = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	c9 = iV
	dN = li
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c9
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = dN
	goto ah
ai:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bZ
	}
	ck = 0
b0:
	ab = ck
	goto bX
bZ:
	ck = -1
	goto b0
aj:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i1
	Fn794(m, b+4208, b+768, b+752, b+736)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	lj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	c9 = i2
	dN = lj
	goto bY
b1:
	Fn1758(m, 42, 67216)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	jh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ji
	Fn1867(m, b+4208, b+576, 69416, 1071120)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bi
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jj
	if 1 < uint64(bi+-1) {
		goto b2
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) == 1 {
		goto ak
	}
	goto d
aM:
	if da == 0 {
		goto d
	}
	jf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jg
	aT = b + 592
	bh = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if bh != 1 {
		goto b3
	}
	dR = *(*float64)(unsafe.Add(a, uint32(aT)))
	dS = float64(0)
	ac = base.F64_gt(dR, dS) | base.F64_lt(dR, dS)
F:
	if ac == 0 {
		goto d
	}
	goto S
b3:
	by = *(*float64)(unsafe.Add(a, uint32(aT)))
	if bh&-129 == 67 {
		fH = 0
		fI = *(*int32)(unsafe.Add(a, _consts[2]))
		fJ = *(*int32)(unsafe.Add(a, uint32(fI+base.I32_trunc_sat_f64_u(by))))
		ac = base.B2i32(fJ != fH)
		goto F
	}
	if bh == 4 {
		ac = base.F64_ne(by, float64(0))
		goto F
	}
	ac = base.B2i32(base.I32_trunc_sat_f64_u(by) != 0)
	goto F
ak:
	jm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jn
	Fn1867(m, b+4208, b+544, 69416, 1071192)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ak
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bk
	db = ak & 4294967295
	if db != 7 {
		af = 0
		goto G
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	z = base.I32_trunc_sat_f64_u(lk)
	cl = d + z
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(cl)+6)))
	if ae == 0 {
		af = z
		goto G
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jp
	fP = Fn826(m, b+528)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP != 0 {
		af = z
		goto G
	}
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[2]))
	fT = *(*int32)(unsafe.Add(a, _consts[8]))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fS+fT+ae*24)+22)))
	if fU == 0 {
		goto b4
	}
	af = z
G:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jr
	Fn846(m, b+4208, b+512)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jt
	ll = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	fW = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ll))))
	aV = fW
	cm = X
	cn = af
	aW = 65536
b5:
	f2 = *(*int32)(unsafe.Add(a, _consts[9]))
	if aV == 0 {
		goto d
	}
	aX = d
	ag = 0
	A = cm + d + 4
b6:
	if aW != 65536 {
		goto b7
	}
	lm = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aY = d + base.I32_trunc_sat_f64_u(lm)
	f3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(f3) <= uint32(ag) {
		goto H
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(f4) <= uint32(ag) {
		goto H
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	q = *(*int64)(unsafe.Add(a, uint32(aX+f5)))
	if q == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(q) {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = q
I:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jv
b9:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+cn)+6)))
	if aW == f8 {
		goto i
	}
	if db != 7 {
		goto ca
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[9]))
	if f9 == f2 {
		goto i
	}
ca:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jz
	Fn713(m, b+1728, b+496, b+480)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(de+-1) {
		goto cb
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) == 1 {
		goto i
	}
c:
	cx = ag + 1
	if aV != cx {
		aX = aX + 8
		ag = cx
		A = A + 12
		goto b6
	}
	goto d
b2:
	if bi == 0 {
		goto d
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jl
	aU = b + 560
	bj = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if bj != 1 {
		goto cc
	}
	dV = *(*float64)(unsafe.Add(a, uint32(aU)))
	dW = float64(0)
	ad = base.F64_gt(dV, dW) | base.F64_lt(dV, dW)
J:
	if ad == 0 {
		goto d
	}
	goto ak
cc:
	bz = *(*float64)(unsafe.Add(a, uint32(aU)))
	if bj&-129 == 67 {
		fL = 0
		fM = *(*int32)(unsafe.Add(a, _consts[2]))
		fN = *(*int32)(unsafe.Add(a, uint32(fM+base.I32_trunc_sat_f64_u(bz))))
		ad = base.B2i32(fN != fL)
		goto J
	}
	if bj == 4 {
		ad = base.F64_ne(bz, float64(0))
		goto J
	}
	ad = base.B2i32(base.I32_trunc_sat_f64_u(bz) != 0)
	goto J
b4:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[2]))
	f0 = *(*int32)(unsafe.Add(a, _consts[8]))
	f1 = *(*int32)(unsafe.Add(a, uint32(fZ+f0+ae*24)+8))
	aV = fX
	cm = f1 + 8
	cn = z
	aW = ae
	goto b5
H:
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dd
	goto I
b7:
	co = 4
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+co))))
	if f6&co == 0 {
		goto c
	}
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	if dc == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dc
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(f7)
	goto b9
b8:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto I
i:
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jD
	cp = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if cp != 72 {
		goto cd
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if df != 1 {
		bp = df
		goto K
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(F, float64(-1)) == 0 {
		goto al
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto al
	}
	k = base.I32_trunc_sat_f64_u(F)
ce:
	if 2147483646 < uint32(k) {
		goto am
	}
	if base.F64_ne(F, base.F64_convert_i32_u(k)) != 0 {
		goto am
	}
	ln = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	cr = base.I32_trunc_sat_f64_u(ln)
	a0 = d + cr
	ge = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(ge) <= uint32(k) {
		goto j
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(gf) <= uint32(k) {
		goto j
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+gg+k<<3)))
	if r == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(r) {
		goto cf
	}
	bn = 1
	bB = base.F64_reinterpret_i64(r)
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = bB
	B = 1
L:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if gl != 0 {
		goto c
	}
	lq = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(lq) != 0 {
		goto c
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = j2
	cs = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if cs != 72 {
		goto cg
	}
	if B == 0 {
		goto ao
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	l = base.I32_trunc_sat_f64_u(G)
ch:
	if 2147483646 < uint32(l) {
		goto aq
	}
	if base.F64_ne(G, base.F64_convert_i32_u(l)) != 0 {
		goto aq
	}
	lr = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cu = base.I32_trunc_sat_f64_u(lr)
	a1 = d + cu
	gm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(gm) <= uint32(l) {
		goto M
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if uint32(gn) <= uint32(l) {
		goto M
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+gp+l<<3)))
	if s == 0 {
		goto M
	}
	if 18444492273895866367 < uint64(s) {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = s
N:
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = di
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kl
	if base.I32_wrap_i64(di) != 0 {
		goto cj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(cu)
	dj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dj
	km = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = km
	Fn1040(m, b+1968, b+240, l)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
cj:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ko
O:
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if gu != 1 {
		goto ck
	}
	cv = base.I32_wrap_i64(dk)
	if cv == 72 {
		goto cl
	}
	if cv != 0 {
		goto cm
	}
	Fn1758(m, 42, 67216)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	if de == 0 {
		goto c
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jB
	aZ = b + 464
	bl = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	if bl != 1 {
		goto cn
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(aZ)))
	d0 = float64(0)
	ah = base.F64_gt(dZ, d0) | base.F64_lt(dZ, d0)
P:
	if ah == 0 {
		goto c
	}
	goto i
cn:
	bA = *(*float64)(unsafe.Add(a, uint32(aZ)))
	if bl&-129 == 67 {
		gb = 0
		gc = *(*int32)(unsafe.Add(a, _consts[2]))
		gd = *(*int32)(unsafe.Add(a, uint32(gc+base.I32_trunc_sat_f64_u(bA))))
		ah = base.B2i32(gd != gb)
		goto P
	}
	if bl == 4 {
		ah = base.F64_ne(bA, float64(0))
		goto P
	}
	ah = base.B2i32(base.I32_trunc_sat_f64_u(bA) != 0)
	goto P
K:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jW
	Fn1160(m, b+4208, b+416, b+400)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jY
	B = base.B2i32(bp == 1)
	goto L
cd:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if cp&-129 != 67 {
		bp = bo
		goto K
	}
	if bo != 1 {
		bp = bo
		goto K
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jQ
	Fn584(m, b+4208, b+448, b+432)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jS
	B = 1
	goto L
al:
	if base.F64_gt(F, float64(0)) != 0 {
		goto co
	}
	cq = 0
cp:
	k = cq
	goto ce
co:
	cq = -1
	goto cp
am:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jK
	Fn1160(m, b+4208, b+384, b+368)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jM
	B = 1
	goto L
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(cr)
	dg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dg
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jF
	Fn1040(m, b+4208, b+352, k)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	lp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	bn = jG
	bB = lp
	goto an
cf:
	if r&4398046511104 == 0 {
		goto cq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	lo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	bm = jE
	d1 = lo
cr:
	if base.I32_wrap_i64(bm) != 0 {
		bn = bm
		bB = d1
		goto an
	}
	goto j
cq:
	bm = int64(uint64(r)>>43) & 255
	d1 = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto cr
M:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dh
	goto N
ao:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ki
	Fn1160(m, b+4208, b+304, b+288)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = kk
	goto O
cg:
	if base.B2i32(cs&-129 == 67)&B != 1 {
		goto ao
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kc
	Fn584(m, b+4208, b+336, b+320)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ke
	goto O
ap:
	if base.F64_gt(G, float64(0)) != 0 {
		goto cs
	}
	ct = 0
ct:
	l = ct
	goto ch
cs:
	ct = -1
	goto ct
aq:
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j6
	Fn1160(m, b+4208, b+272, b+256)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j8
	goto O
ci:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto N
ck:
	if dk == 0 {
		goto b1
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kM
	Fn794(m, b+4208, b+224, b+208, b+192)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kN
	lv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = lv
	goto c
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = d2
	goto c
cm:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kF
	Fn794(m, b+4208, b+112, b+96, b+80)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	lu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	dl = kG
	d2 = lu
	goto ar
cl:
	ls = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	H = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto as
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto as
	}
	ai = base.I32_trunc_sat_f64_u(H)
cu:
	if 2147483646 < uint32(ai) {
		goto at
	}
	if base.F64_ne(H, base.F64_convert_i32_u(ai)) != 0 {
		goto at
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kq
	Fn1834(m, base.I32_trunc_sat_f64_u(ls), ai, b+128)
	a = m.M
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ks
cv:
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	lt = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	dl = kz
	d2 = lt
	goto ar
as:
	if base.F64_gt(H, float64(0)) != 0 {
		goto cw
	}
	cw = 0
cx:
	ai = cw
	goto cu
cw:
	cw = -1
	goto cx
at:
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ky
	Fn794(m, b+1952, b+176, b+160, b+144)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto cv
aN:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k1
	goto aP
}
func Fn341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var fj, b, cp, cq, fk, fl, fm, aH, aI, aJ, y, fn, z, fo, fp, e int32
	var cr, aK, fq, fr, fs, cs, ct, cu, cv, aL, ft, aM, aN, fu, fv, O int32
	var fw, fx, cw, af, cx, fy, fz, aO, aP, aQ, fA, c, ag, cy, fB, ah int32
	var cz, fC, P, A, fD, h, cA, cB, fE, ai, Q, B, fF, i, cC, cD int32
	var fG, aj, R, C, fH, j, cE, cF, fI, ak, S, D, fJ, k, cG, cH int32
	var fK, al, T, E, fL, l, cI, cJ, fM, am, fN, aR, aS, aT, fO, aU int32
	var aV, aW, fP, aX, aY, aZ, fQ, a0, a1, a2, fR, a3, a4, a5, F, fS int32
	var fT, f, cK, a6, fU, fV, fW, cL, cM, cN, cO, a7, fX, a8, a9, fY int32
	var fZ, f0, f1, f2, f3, U, f4, V, G, f5, n, cP, cQ, f6, an, W int32
	var H, f7, o, cR, cS, f8, ao, X, I, f9, p, cT, cU, ga, ap, Y int32
	var J, gb, q, cV, cW, gc, aq, Z, K, gd, r, cX, cY, ge, ar, aa int32
	var L, gf, s, cZ, c0, gg, as, gh, gi, gj, c1, c2, gk, gl, c3, ba int32
	var bb, ab, c4, gm, gn, c5, gp, c6, gq, c7, c8, c9, gr, gs, gt, gu int32
	var da, gv, db, gw, gx, bc, bd, be, gy, gz, gA, bf, bg, bh, gB, bi int32
	var gC, gD, gE, at, gF, bj, bk, bl, gG, gH, bm, gI, gJ, gK, au, gL int32
	var gM, bn, gN, gO, gP, av, gQ, bo, gR, gS, gT, aw, gU, bp, gV, gW int32
	var gX, ax, dc, ay, bq, gY, gZ, g0, g1, ac, br, g2, g3, bs, g4, g5 int32
	var g6, bt, bu, bv, g7, bw, g8, g9, ha, az, ad, N, hb, t, dd, de int32
	var hc, aA, hd, he, hf, hg, df, hh, dg, hi, bx, hj, hk, hl, aB, ae int32
	var hm, by, bz, bA, hn, ho, hp, hq, hr, bB, bC, bD, bE, hs, ht, hu int32
	var bF, bG, bH, hv, bI, bJ, bK, hw, bL, bM, bN, hx, bO, hy, hz, hA int32
	var aC, hB, bP, hC, hD, hE, aD, hF, bQ, bR, bS, hG, dh, di, bT, dj int32
	var dk, hH, bU, hI int32
	var d, bV, dl, dm, hJ, hK, hL, hM, hN, hO, dn, w, do, dp, hP, hQ int64
	var hR, hS, hT, dq, hU, hV, hW, hX, hY, hZ, bW, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, ib, dr, ic, id, ie, ig, ds, ih, ii, ij int64
	var ik, dt, il, im, in, du, io, ip, iq, ir, is, dv, it, iu, iv, dw int64
	var iw, ix, iy, iz, iA, dx, iB, iC, iD, dy, iE, iF, iG, iH, iI, dz int64
	var iJ, iK, iL, dA, iM, iN, iO, iP, iQ, dB, iR, iS, iT, dC, iU, iV int64
	var iW, iX, iY, dD, dE, iZ, i0, i1, i2, dF, dG, i3, i4, i5, i6, dH int64
	var dI, i7, i8, i9, ja, dJ, dK, jb, jc, jd, je, dL, dM, jf, jg, jh int64
	var ji, jj, jk, dN, x, dO, dP, jl, jm, jn, jo, jp, dQ, jq, jr, dR int64
	var dS, js, jt, dT, ju, jv, jw, jx, jy, dU, jz, jA, jB, dV, jC, jD int64
	var jE, jF, jG, dW, jH, jI, jJ, dX, jK, jL, jM, jN, jO, dY, jP, jQ int64
	var jR, dZ, jS, jT, jU, jV, jW, d0, jX, jY, jZ, d1, j0, j1, j2, j3 int64
	var j4, d2, j5, j6, j7, d3, j8, j9, ka, kb, kc, kd, ke, d4, d5, kf int64
	var kg, d6, d7, aE, kh, ki, kj, kk, kl, km, d8, u, kn, ko, kp, kq int64
	var kr, ks, kt, ku, kv, kw, d9, ea, kx, ky, kz, kA, kB, kC, bX, kD int64
	var kE, kF, bY, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, bZ int64
	var kS, kT, kU, b0, kV, kW, kX, kY, kZ, k0, aF, eb, k1, k2, b1, k3 int64
	var k4, b2, k5, k6, k7, b3, k8, k9, la, lb, b4, lc, ld, le, b5, lf int64
	var lg, lh, li, ec, ed, ee, lj, lk, ll, lm, ef, eg, ln, lo, eh, ei int64
	var lp, lq, lr, ls, ej, ek, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int64
	var lD, lE, lF, lG, aG, el, lH, lI, b6, em, en, lJ, lK, eo, lL, lM int64
	var lN, lO, lP, lQ, lR, ep, v, lS, lT, lU, lV, eq, lW, lX, b7, lY int64
	var lZ, l6, l7, l8, l9, ma, mb, mc, md, me, mf, er, es, mg, mh, mi int64
	var mj, et, eu, mk, ml, mm, mn, ev, ew, mo, mp, mq, mr, ms, mt, mu int64
	var mv, mw, mx, ex, ey, my, mz, mA, mB, ez, eA, mC, mD, mE, mF, mG int64
	var mH, b8, mI, mJ, mK, b9, mL, mM, mN, mO, ca, mP, mQ, mR, cb, mS int64
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int64
	var m3, m4, m5, m6, m7, eB, eC, cc, cd, m8, ce, eD, cf, eE, g, m9 float64
	var na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np float64
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF float64
	var eF, eG, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT float64
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9 float64
	var oa, eH, ob, oc, eI, eJ, eK, eL, cg, od, eM, eN, eO, eP, ch, eQ float64
	var eR, eS, eT, ci, eU, eV, eW, eX, cj, eY, eZ, e0, e1, ck, oe, of float64
	var og, oh, e2, e3, e4, e5, cl, oi, oj, ok, ol, e6, e7, e8, e9, fa float64
	var cm, om, on, oo, op, oq, or, fb, fc, fd, fe, cn, ff, fg, fh, fi float64
	var co, os float64
	_, _, _, _, _, _, _ = fn, gj, gl, gm, gy, hn, hp
	fj = m.G0
	b = fj - 4832
	m.G0 = b
	cp = -1
	cq = 0
aE:
	if cp == 1 {
		c9 = cq
		goto U
	}
	if 33030144 <= uint32(b+2720) {
		goto V
	}
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(fk-(b+2720)) < 131073 {
		goto V
	}
	Fn390(m, b+2720)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto b
	}
V:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bV == d {
		goto aF
	}
	if bV != 7 {
		goto W
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(m3) != 0 {
		goto W
	}
aF:
	fm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fm == 0 {
		goto aG
	}
	dl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dl
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dm
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hK
	aH = b + 200
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if aI < 6 {
		goto X
	}
	if aI&2147483519 == 67 {
		goto X
	}
	m4 = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.B2i32(aI != 7)|base.B2i32(base.I32_trunc_sat_f64_u(m4) != 0) != 0 {
		aJ = aH
		goto aH
	}
X:
	aJ = b + 184
aH:
	hL = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hM
a:
	m.G0 = b + 4832
	return
aI:
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = m2
	goto a
b:
	hG = int32(m.ExcTag)
	m0 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if hG == 0 {
		goto aJ
	}
	m.ExcPending = 1
aK:
	return
Y:
	hF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hF == 0 {
		goto aI
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mX
	bQ = b + 232
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if bR < 6 {
		goto Z
	}
	if bR&2147483519 == 67 {
		goto Z
	}
	os = *(*float64)(unsafe.Add(a, uint32(bQ)))
	if base.B2i32(bR != 7)|base.B2i32(base.I32_trunc_sat_f64_u(os) != 0) != 0 {
		bS = bQ
		goto aL
	}
Z:
	bS = b + 216
aL:
	mY = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mZ
	goto a
c:
	mG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mH
	Fn1867(m, b+2672, b+296, 94184, 1161192)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b8
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mI
	if 1 < uint64(b8+-1) {
		goto aM
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	fc = float64(0)
	if base.F64_gt(fb, fc)|base.F64_lt(fb, fc) != 1 {
		goto l
	}
aa:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ca
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = mP
	if 1 < uint64(ca+-1) {
		goto aN
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	fg = float64(0)
	if base.F64_gt(ff, fg)|base.F64_lt(ff, fg) != 1 {
		goto m
	}
ab:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mT
	goto Y
n:
	hw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hw == 0 {
		goto aO
	}
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ez
	eA = 4679458815651872768
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eA
	mC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mD
	bL = b + 1784
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if bM < 6 {
		goto ac
	}
	if bM&2147483519 == 67 {
		goto ac
	}
	or = *(*float64)(unsafe.Add(a, uint32(bL)))
	if base.B2i32(bM != 7)|base.B2i32(base.I32_trunc_sat_f64_u(or) != 0) != 0 {
		bN = bL
		goto aP
	}
ac:
	bN = b + 1768
aP:
	mE = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mF
	goto a
o:
	hv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hv == 0 {
		goto aQ
	}
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ex
	ey = 4679459915163500544
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ey
	my = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mz
	bI = b + 1720
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if bJ < 6 {
		goto ad
	}
	if bJ&2147483519 == 67 {
		goto ad
	}
	oq = *(*float64)(unsafe.Add(a, uint32(bI)))
	if base.B2i32(bJ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oq) != 0) != 0 {
		bK = bI
		goto aR
	}
ad:
	bK = b + 1704
aR:
	mA = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mB
	goto a
ae:
	ev = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ev
	ew = 4681213086453989376
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ew
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ev
	Fn740(m, b+2640, b+1048, b+1032)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto b
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hu == 0 {
		goto aS
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mt
	bF = b + 1016
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if bG < 6 {
		goto af
	}
	if bG&2147483519 == 67 {
		goto af
	}
	op = *(*float64)(unsafe.Add(a, uint32(bF)))
	if base.B2i32(bG != 7)|base.B2i32(base.I32_trunc_sat_f64_u(op) != 0) != 0 {
		bH = bF
		goto aT
	}
af:
	bH = b + 1000
aT:
	mu = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mv
	goto a
d:
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mn
	goto ae
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+2680))
	if bE < 6 {
		goto d
	}
	oo = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.B2i32(bE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oo) == 0) != 0 {
		goto d
	}
	if bE|128 == 195 {
		goto d
	}
	et = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = et
	eu = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eu
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = et
	Fn795(m, b+2656, b+1080, b+1064)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto b
	}
	goto ae
p:
	hr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hr == 0 {
		goto aU
	}
	er = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = er
	es = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = es
	mg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mh
	bB = b + 168
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if bC < 6 {
		goto ah
	}
	if bC&2147483519 == 67 {
		goto ah
	}
	on = *(*float64)(unsafe.Add(a, uint32(bB)))
	if base.B2i32(bC != 7)|base.B2i32(base.I32_trunc_sat_f64_u(on) != 0) != 0 {
		bD = bB
		goto aV
	}
ah:
	bD = b + 152
aV:
	mi = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mj
	goto a
aW:
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = hq + -1
	goto p
aX:
	me = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mf
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = ho + -1
	goto a
aY:
	lF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lG
	Fn1867(m, b+2032, b+632, 94184, 1161912)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aG
	el = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aG
	if 1 < uint64(aG+-1) {
		goto aZ
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	e3 = float64(0)
	if base.F64_gt(e2, e3)|base.F64_lt(e2, e3) != 1 {
		goto q
	}
ai:
	em = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = em
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = en
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lK
	ad = b + 600
	N = b + 584
	hb = m.G0
	t = hb - 32
	m.G0 = t
	eo = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if eo != 1 {
		goto a0
	}
	lL = *(*int64)(unsafe.Add(a, uint32(N)+8))
	oi = *(*float64)(unsafe.Add(a, uint32(ad)))
	oj = *(*float64)(unsafe.Add(a, uint32(N)))
	aA = base.B2i32(lL == 1) & base.F64_eq(oi, oj)
r:
	m.G0 = t + 32
	if aA != 0 {
		goto a1
	}
	ae = b + 2688
s:
	lY = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = lZ
	hm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hm == 0 {
		goto a2
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l9
	by = b + 472
	bz = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if bz < 6 {
		goto aj
	}
	if bz&2147483519 == 67 {
		goto aj
	}
	om = *(*float64)(unsafe.Add(a, uint32(by)))
	if base.B2i32(bz != 7)|base.B2i32(base.I32_trunc_sat_f64_u(om) != 0) != 0 {
		bA = by
		goto a3
	}
aj:
	bA = b + 456
a3:
	ma = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mb
	goto a
a4:
	kV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kW
	Fn1867(m, b+2704, b+952, 69504, 1161624)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto b
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k0
	Fn1867(m, b+2112, b+936, 94184, 1161696)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aF
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eb
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l5))) = eb
	if 1 < uint64(aF+-1) {
		goto a5
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	eR = float64(0)
	if base.F64_gt(eQ, eR)|base.F64_lt(eQ, eR) != 1 {
		goto t
	}
ak:
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g6 == 0 {
		goto a6
	}
	lx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lA
	bt = b + 696
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if bu < 6 {
		goto al
	}
	if bu&2147483519 == 67 {
		goto al
	}
	oh = *(*float64)(unsafe.Add(a, uint32(bt)))
	if base.B2i32(bu != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oh) != 0) != 0 {
		bv = bt
		goto a7
	}
al:
	bv = b + 680
a7:
	lB = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lC
	goto a
a8:
	kO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kP
	Fn1867(m, b+2704, b+1128, 69344, 1161480)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto b
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kR
	Fn1867(m, b+2688, b+1112, 94184, 1161552)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto b
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bZ
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kS
	if 1 < uint64(bZ+-1) {
		goto a9
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) != 1 {
		goto u
	}
	goto ag
ba:
	kB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kC
	Fn1867(m, b+2704, b+1224, 94184, 1161408)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bX
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kD
	if 1 < uint64(bX+-1) {
		goto bb
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	eJ = float64(0)
	if base.F64_gt(eI, eJ)|base.F64_lt(eI, eJ) != 1 {
		goto v
	}
am:
	gF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gF == 0 {
		goto bc
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kJ
	bj = b + 1192
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if bk < 6 {
		goto an
	}
	if bk&2147483519 == 67 {
		goto an
	}
	od = *(*float64)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(bk != 7)|base.B2i32(base.I32_trunc_sat_f64_u(od) != 0) != 0 {
		bl = bj
		goto bd
	}
an:
	bl = b + 1176
bd:
	kK = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kL
	goto a
be:
	gA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gA == 0 {
		goto bf
	}
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d9
	ea = 4681210887430733824
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ea
	kx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ky
	bf = b + 1288
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if bg < 6 {
		goto ao
	}
	if bg&2147483519 == 67 {
		goto ao
	}
	oc = *(*float64)(unsafe.Add(a, uint32(bf)))
	if base.B2i32(bg != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oc) != 0) != 0 {
		bh = bf
		goto bg
	}
ao:
	bh = b + 1272
bg:
	kz = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kA
	goto a
U:
	if c9 != 0 {
		goto aW
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aE
	kh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = km
	Fn1159(m, b+2688, b+136, b+120, b+104)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if gs == 6 {
		goto bh
	}
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[13]))
	da = Fn1738(m, gt, 6)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, _consts[2]))
	db = da + gv
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(db))) = gu + 175
	eH = base.F64_convert_i32_u(da)
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = eH
	d8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d8
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d8
bh:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = u
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kq
	Fn341(m, b+2672, b+88, l2, b+72, b+56, b+40)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gx == 0 {
		goto aX
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ku
	bc = b + 24
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if bd < 6 {
		goto ap
	}
	if bd&2147483519 == 67 {
		goto ap
	}
	ob = *(*float64)(unsafe.Add(a, uint32(bc)))
	if base.B2i32(bd != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ob) != 0) != 0 {
		be = bc
		goto bi
	}
ap:
	be = b + 8
bi:
	kv = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kw
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = gz + -1
	goto a
W:
	y = base.I32_wrap_i64(bV)
	fn = base.B2i32(y != 33)
	if y != 33 {
		goto bj
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hO
	z = b + 2512
	fo = 0
	fp = m.G0
	e = fp - 48
	m.G0 = e
	cr = *(*int32)(unsafe.Add(a, _consts[2]))
	m5 = *(*float64)(unsafe.Add(a, uint32(b+1848)))
	aK = cr + base.I32_trunc_sat_f64_u(m5)
	fq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if fq == fo {
		goto bk
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if fr != 0 {
		goto bl
	}
bk:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dn
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dn
e:
	dp = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dp
	hP = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hP
	cs = base.I32_wrap_i64(dp)
	if cs == 33 {
		goto bm
	}
	if cs != 6 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665131079630323712
aq:
	m.G0 = e + 48
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hT
	ct = b + 1832
	cu = 7648
	cv = 8
	dq = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	if dq&-129 == 67 {
		goto bo
	}
	O = 0
f:
	eC = base.F64_convert_i32_s(O)
bp:
	if base.F64_eq(eC, float64(0)) != 0 {
		goto bq
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hZ
	Fn1867(m, b+2496, b+344, 67896, 1161120)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	fx = *(*int32)(unsafe.Add(a, _consts[2]))
	cw = fx + l2
	cd = *(*float64)(unsafe.Add(a, uint32(cw)+728))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+736)))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.I64_extend_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cd
	if bW != 1 {
		goto br
	}
	if af != 1 {
		goto c
	}
	if base.F64_ne(cc, cd) != 0 {
		goto c
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	goto Y
aG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
bj:
	if y == 6 {
		goto bs
	}
	eB = float64(0)
bt:
	eC = eB
	goto bp
bl:
	fs = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	w = *(*int64)(unsafe.Add(a, uint32(cr+fs)))
	if w == 0 {
		do = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = do
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = do
		goto e
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = w
		goto e
	}
	if w&4398046511104 != 0 {
		Fn1739(m, e+32, w)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto e
bn:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665148671816368128
	goto aq
bm:
	hQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hR
	Fn732(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	m6 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(m6))
	goto aq
bo:
	m7 = *(*float64)(unsafe.Add(a, uint32(ct)))
	aL = base.I32_trunc_sat_f64_u(m7)
	if cu == aL {
		O = 1
		goto f
	}
	ft = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = aM + aL
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if fu != cv {
		goto bu
	}
	if dq == 195 {
		goto bv
	}
	fv = Fn1848(m, cu, aL, cv)
	a = m.M
	O = fv
	goto f
bu:
	O = ft
	goto f
bv:
	hU = *(*int64)(unsafe.Add(a, uint32(aN+4)))
	hV = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[47])))
	hW = *(*int64)(unsafe.Add(a, uint32(aN+4)))
	hX = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[47])))
	O = base.B2i32(hU == hV) & base.B2i32(hW == hX)
	goto f
bs:
	eB = float64(1)
	goto bt
bq:
	if y&-129 != 67 {
		goto bw
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fz == 0 {
		goto bx
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h7
	aO = b + 376
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if aP < 6 {
		goto as
	}
	if aP&2147483519 == 67 {
		goto as
	}
	m8 = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(aP != 7)|base.B2i32(base.I32_trunc_sat_f64_u(m8) != 0) != 0 {
		aQ = aO
		goto by
	}
as:
	aQ = b + 360
by:
	h8 = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h9
	goto a
br:
	cx = base.I32_wrap_i64(bW)
	if cx&-129 != 67 {
		goto bz
	}
	if af&127 == 67 {
		goto bA
	}
bz:
	if cx != af {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cc) == base.I32_trunc_sat_f64_u(cd) {
		goto ar
	}
	goto c
bA:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h3
	fy = Fn1850(m, b+328, b+312)
	a = m.M
	if fy == 0 {
		goto c
	}
	goto ar
bw:
	fA = *(*int32)(unsafe.Add(a, _consts[2]))
	c = fA + l2
	ce = *(*float64)(unsafe.Add(a, uint32(c)+744))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.I64_extend_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ce
	eD = *(*float64)(unsafe.Add(a, uint32(l5)))
	dr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if dr != 1 {
		goto bB
	}
	if ag != 1 {
		goto g
	}
	if base.F64_eq(eD, ce) != 0 {
		goto n
	}
g:
	cf = *(*float64)(unsafe.Add(a, uint32(c)+760))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+768)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.I64_extend_i32_u(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = cf
	eE = *(*float64)(unsafe.Add(a, uint32(l5)))
	ds = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ds != 1 {
		goto bC
	}
	if ah != 1 {
		goto h
	}
	if base.F64_eq(eE, cf) != 0 {
		goto o
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	g = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = g
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dt
	m9 = *(*float64)(unsafe.Add(a, uint32(c)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = m9
	il = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dt
	P = b + 1688
	A = b + 1672
	fD = m.G0
	h = fD - 32
	m.G0 = h
	du = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if du != 1 {
		goto bD
	}
	io = *(*int64)(unsafe.Add(a, uint32(A)+8))
	na = *(*float64)(unsafe.Add(a, uint32(P)))
	nb = *(*float64)(unsafe.Add(a, uint32(A)))
	ai = base.B2i32(io == 1) & base.F64_eq(na, nb)
w:
	m.G0 = h + 32
	if ai != 0 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = g
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+800)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dv
	ne = *(*float64)(unsafe.Add(a, uint32(c)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = ne
	it = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dv
	Q = b + 1624
	B = b + 1608
	fF = m.G0
	i = fF - 32
	m.G0 = i
	dw = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if dw != 1 {
		goto bF
	}
	iw = *(*int64)(unsafe.Add(a, uint32(B)+8))
	nf = *(*float64)(unsafe.Add(a, uint32(Q)))
	ng = *(*float64)(unsafe.Add(a, uint32(B)))
	aj = base.B2i32(iw == 1) & base.F64_eq(nf, ng)
x:
	m.G0 = i + 32
	if aj != 0 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = g
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+816)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dx
	nj = *(*float64)(unsafe.Add(a, uint32(c)+808))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = nj
	iB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dx
	R = b + 1560
	C = b + 1544
	fH = m.G0
	j = fH - 32
	m.G0 = j
	dy = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if dy != 1 {
		goto bH
	}
	iE = *(*int64)(unsafe.Add(a, uint32(C)+8))
	nk = *(*float64)(unsafe.Add(a, uint32(R)))
	nl = *(*float64)(unsafe.Add(a, uint32(C)))
	ak = base.B2i32(iE == 1) & base.F64_eq(nk, nl)
y:
	m.G0 = j + 32
	if ak != 0 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+832)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dz
	no = *(*float64)(unsafe.Add(a, uint32(c)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = no
	iJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dz
	S = b + 1496
	D = b + 1480
	fJ = m.G0
	k = fJ - 32
	m.G0 = k
	dA = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if dA != 1 {
		goto bJ
	}
	iM = *(*int64)(unsafe.Add(a, uint32(D)+8))
	np = *(*float64)(unsafe.Add(a, uint32(S)))
	nq = *(*float64)(unsafe.Add(a, uint32(D)))
	al = base.B2i32(iM == 1) & base.F64_eq(np, nq)
z:
	m.G0 = k + 32
	if al != 0 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+848)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dB
	nt = *(*float64)(unsafe.Add(a, uint32(c)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = nt
	iR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dB
	T = b + 1432
	E = b + 1416
	fL = m.G0
	l = fL - 32
	m.G0 = l
	dC = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if dC != 1 {
		goto bL
	}
	iU = *(*int64)(unsafe.Add(a, uint32(E)+8))
	nu = *(*float64)(unsafe.Add(a, uint32(T)))
	nv = *(*float64)(unsafe.Add(a, uint32(E)))
	am = base.B2i32(iU == 1) & base.F64_eq(nu, nv)
A:
	m.G0 = l + 32
	if am == 0 {
		goto bM
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fN == 0 {
		goto bN
	}
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dD
	dE = 4679464862965825536
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dE
	iZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i0
	aR = b + 1400
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS < 6 {
		goto at
	}
	if aS&2147483519 == 67 {
		goto at
	}
	ny = *(*float64)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(aS != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ny) != 0) != 0 {
		aT = aR
		goto bO
	}
at:
	aT = b + 1384
bO:
	i1 = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
	goto a
bx:
	ia = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ib
	goto a
bB:
	cy = base.I32_wrap_i64(dr)
	if cy&-129 != 67 {
		goto bP
	}
	if ag&127 == 67 {
		goto bQ
	}
bP:
	if cy != ag {
		goto g
	}
	if base.I32_trunc_sat_f64_u(eD) != base.I32_trunc_sat_f64_u(ce) {
		goto g
	}
	goto n
bQ:
	ic = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ig
	fB = Fn1850(m, b+1816, b+1800)
	a = m.M
	if fB != 0 {
		goto n
	}
	goto g
bC:
	cz = base.I32_wrap_i64(ds)
	if cz&-129 != 67 {
		goto bR
	}
	if ah&127 == 67 {
		goto bS
	}
bR:
	if cz != ah {
		goto h
	}
	if base.I32_trunc_sat_f64_u(eE) != base.I32_trunc_sat_f64_u(cf) {
		goto h
	}
	goto o
bS:
	ih = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ik
	fC = Fn1850(m, b+1752, b+1736)
	a = m.M
	if fC != 0 {
		goto o
	}
	goto h
bD:
	cA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cB = base.I32_wrap_i64(du)
	if cB&-129 != 67 {
		goto bT
	}
	if cA&-129 == 67 {
		ip = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = ip
		iq = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = iq
		ir = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(h))) = ir
		is = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = is
		fE = Fn1850(m, h+16, h)
		a = m.M
		ai = fE
		goto w
	}
bT:
	if cB != cA {
		ai = 0
		goto w
	}
	nc = *(*float64)(unsafe.Add(a, uint32(P)))
	nd = *(*float64)(unsafe.Add(a, uint32(A)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(nc) == base.I32_trunc_sat_f64_u(nd))
	goto w
bM:
	if y != 33 {
		goto bU
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jk
	F = b + 2288
	fS = 0
	fT = m.G0
	f = fT - 48
	m.G0 = f
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	nD = *(*float64)(unsafe.Add(a, uint32(b+1368)))
	a6 = cK + base.I32_trunc_sat_f64_u(nD)
	fU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fU == fS {
		goto bV
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if fV != 0 {
		goto bW
	}
bV:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dN
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dN
i:
	dP = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dP
	jl = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = jl
	cL = base.I32_wrap_i64(dP)
	if cL == 33 {
		goto bX
	}
	if cL != 6 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(F))) = 4665131079630323712
au:
	m.G0 = f + 48
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jp
	cM = b + 1352
	cN = 7664
	cO = 6
	dQ = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	if dQ&-129 == 67 {
		goto bZ
	}
	U = 0
j:
	eG = base.F64_convert_i32_s(U)
b0:
	if base.F64_eq(eG, float64(0)) != 0 {
		goto p
	}
	jq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jr
	Fn1867(m, b+2272, b+1336, 67896, 1161336)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = g
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dR
	nG = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = nG
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dS
	nH = *(*float64)(unsafe.Add(a, uint32(c)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dR
	js = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dS
	V = b + 1320
	G = b + 1304
	f5 = m.G0
	n = f5 - 32
	m.G0 = n
	dT = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if dT != 1 {
		goto b1
	}
	ju = *(*int64)(unsafe.Add(a, uint32(G)+8))
	nI = *(*float64)(unsafe.Add(a, uint32(V)))
	nJ = *(*float64)(unsafe.Add(a, uint32(G)))
	an = base.B2i32(ju == 1) & base.F64_eq(nI, nJ)
B:
	m.G0 = n + 32
	if an != 0 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = g
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dU
	nM = *(*float64)(unsafe.Add(a, uint32(c)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = nM
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dU
	W = b + 1256
	H = b + 1240
	f7 = m.G0
	o = f7 - 32
	m.G0 = o
	dV = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if dV != 1 {
		goto b2
	}
	jC = *(*int64)(unsafe.Add(a, uint32(H)+8))
	nN = *(*float64)(unsafe.Add(a, uint32(W)))
	nO = *(*float64)(unsafe.Add(a, uint32(H)))
	ao = base.B2i32(jC == 1) & base.F64_eq(nN, nO)
C:
	m.G0 = o + 32
	if ao != 0 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = g
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dW
	nR = *(*float64)(unsafe.Add(a, uint32(c)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = nR
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dW
	X = b + 1160
	I = b + 1144
	f9 = m.G0
	p = f9 - 32
	m.G0 = p
	dX = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if dX != 1 {
		goto b3
	}
	jK = *(*int64)(unsafe.Add(a, uint32(I)+8))
	nS = *(*float64)(unsafe.Add(a, uint32(X)))
	nT = *(*float64)(unsafe.Add(a, uint32(I)))
	ap = base.B2i32(jK == 1) & base.F64_eq(nS, nT)
D:
	m.G0 = p + 32
	if ap != 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dY
	nW = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = nW
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dY
	Y = b + 984
	J = b + 968
	gb = m.G0
	q = gb - 32
	m.G0 = q
	dZ = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if dZ != 1 {
		goto b4
	}
	jS = *(*int64)(unsafe.Add(a, uint32(J)+8))
	nX = *(*float64)(unsafe.Add(a, uint32(Y)))
	nY = *(*float64)(unsafe.Add(a, uint32(J)))
	aq = base.B2i32(jS == 1) & base.F64_eq(nX, nY)
E:
	m.G0 = q + 32
	if aq != 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d0
	n1 = *(*float64)(unsafe.Add(a, uint32(c)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = n1
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d0
	Z = b + 664
	K = b + 648
	gd = m.G0
	r = gd - 32
	m.G0 = r
	d1 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if d1 != 1 {
		goto b5
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	n2 = *(*float64)(unsafe.Add(a, uint32(Z)))
	n3 = *(*float64)(unsafe.Add(a, uint32(K)))
	ar = base.B2i32(j0 == 1) & base.F64_eq(n2, n3)
F:
	m.G0 = r + 32
	if ar != 0 {
		goto aY
	}
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+960)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d2
	n6 = *(*float64)(unsafe.Add(a, uint32(c)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = n6
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d2
	aa = b + 440
	L = b + 424
	gf = m.G0
	s = gf - 32
	m.G0 = s
	d3 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if d3 != 1 {
		goto b6
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	n7 = *(*float64)(unsafe.Add(a, uint32(aa)))
	n8 = *(*float64)(unsafe.Add(a, uint32(L)))
	as = base.B2i32(j8 == 1) & base.F64_eq(n7, n8)
G:
	m.G0 = s + 32
	if as == 0 {
		goto p
	}
	kd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ke
	Fn1867(m, b+1968, b+408, 67928, 1162056)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto b
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d4
	kf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kg
	Fn1867(m, b+1952, b+392, 67912, 1162128)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(l5))) = d7
	gj = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[42]))
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, _consts[42])) = c2
	gk = *(*int32)(unsafe.Add(a, _consts[52]))
	if c1 < gk {
		c6 = c2
		goto av
	}
	gl = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[42]))
	ba = *(*int32)(unsafe.Add(a, _consts[52]))
	if c3 <= ba {
		c4 = ba
		goto b7
	}
	bb = ba
b8:
	if bb != 0 {
		goto b9
	}
	ab = 8
ca:
	if ab < c3 {
		bb = ab
		goto b8
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = ab
	c4 = ab
b7:
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[53]))
	c5 = Fn386(m, gn, c4*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[53])) = c5
	if c5 != 0 {
		goto cb
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679464862965825536
	goto a
bK:
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fR == 0 {
		goto cc
	}
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dL
	dM = 4679455517116989440
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dM
	jf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jg
	a3 = b + 1464
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if a4 < 6 {
		goto aw
	}
	if a4&2147483519 == 67 {
		goto aw
	}
	nC = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.B2i32(a4 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nC) != 0) != 0 {
		a5 = a3
		goto cd
	}
aw:
	a5 = b + 1448
cd:
	jh = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ji
	goto a
bI:
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fQ == 0 {
		goto ce
	}
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dJ
	dK = 4681209787919106048
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dK
	jb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jc
	a0 = b + 1528
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if a1 < 6 {
		goto ax
	}
	if a1&2147483519 == 67 {
		goto ax
	}
	nB = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.B2i32(a1 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nB) != 0) != 0 {
		a2 = a0
		goto cf
	}
ax:
	a2 = b + 1512
cf:
	jd = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = je
	goto a
bG:
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fP == 0 {
		goto cg
	}
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dH
	dI = 4679463763454197760
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dI
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = i8
	aX = b + 1592
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if aY < 6 {
		goto ay
	}
	if aY&2147483519 == 67 {
		goto ay
	}
	nA = *(*float64)(unsafe.Add(a, uint32(aX)))
	if base.B2i32(aY != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nA) != 0) != 0 {
		aZ = aX
		goto ch
	}
ay:
	aZ = b + 1576
ch:
	i9 = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
	goto a
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fO == 0 {
		goto ci
	}
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dF
	dG = 4679462663942569984
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dG
	i3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i4
	aU = b + 1656
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if aV < 6 {
		goto az
	}
	if aV&2147483519 == 67 {
		goto az
	}
	nz = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.B2i32(aV != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nz) != 0) != 0 {
		aW = aU
		goto cj
	}
az:
	aW = b + 1640
cj:
	i5 = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i6
	goto a
bF:
	cC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cD = base.I32_wrap_i64(dw)
	if cD&-129 != 67 {
		goto ck
	}
	if cC&-129 == 67 {
		ix = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = ix
		iy = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = iy
		iz = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(i))) = iz
		iA = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = iA
		fG = Fn1850(m, i+16, i)
		a = m.M
		aj = fG
		goto x
	}
ck:
	if cD != cC {
		aj = 0
		goto x
	}
	nh = *(*float64)(unsafe.Add(a, uint32(Q)))
	ni = *(*float64)(unsafe.Add(a, uint32(B)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(nh) == base.I32_trunc_sat_f64_u(ni))
	goto x
bH:
	cE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cF = base.I32_wrap_i64(dy)
	if cF&-129 != 67 {
		goto cl
	}
	if cE&-129 == 67 {
		iF = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = iF
		iG = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = iG
		iH = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(j))) = iH
		iI = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = iI
		fI = Fn1850(m, j+16, j)
		a = m.M
		ak = fI
		goto y
	}
cl:
	if cF != cE {
		ak = 0
		goto y
	}
	nm = *(*float64)(unsafe.Add(a, uint32(R)))
	nn = *(*float64)(unsafe.Add(a, uint32(C)))
	ak = base.B2i32(base.I32_trunc_sat_f64_u(nm) == base.I32_trunc_sat_f64_u(nn))
	goto y
bJ:
	cG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cH = base.I32_wrap_i64(dA)
	if cH&-129 != 67 {
		goto cm
	}
	if cG&-129 == 67 {
		iN = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = iN
		iO = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = iO
		iP = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(k))) = iP
		iQ = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = iQ
		fK = Fn1850(m, k+16, k)
		a = m.M
		al = fK
		goto z
	}
cm:
	if cH != cG {
		al = 0
		goto z
	}
	nr = *(*float64)(unsafe.Add(a, uint32(S)))
	ns = *(*float64)(unsafe.Add(a, uint32(D)))
	al = base.B2i32(base.I32_trunc_sat_f64_u(nr) == base.I32_trunc_sat_f64_u(ns))
	goto z
bL:
	cI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cJ = base.I32_wrap_i64(dC)
	if cJ&-129 != 67 {
		goto cn
	}
	if cI&-129 == 67 {
		iV = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = iV
		iW = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = iW
		iX = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(l))) = iX
		iY = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = iY
		fM = Fn1850(m, l+16, l)
		a = m.M
		am = fM
		goto A
	}
cn:
	if cJ != cI {
		am = 0
		goto A
	}
	nw = *(*float64)(unsafe.Add(a, uint32(T)))
	nx = *(*float64)(unsafe.Add(a, uint32(E)))
	am = base.B2i32(base.I32_trunc_sat_f64_u(nw) == base.I32_trunc_sat_f64_u(nx))
	goto A
ci:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679462663942569984
	goto a
cg:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679463763454197760
	goto a
ce:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681209787919106048
	goto a
cc:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679455517116989440
	goto a
bU:
	if 2 < uint32(y&-5) {
		goto co
	}
	eF = float64(0)
cp:
	eG = eF
	goto b0
bW:
	fW = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	x = *(*int64)(unsafe.Add(a, uint32(cK+fW)))
	if x == 0 {
		dO = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = dO
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = dO
		goto i
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = x
		goto i
	}
	if x&4398046511104 != 0 {
		Fn1739(m, f+32, x)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto i
bY:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(F))) = 4665148671816368128
	goto au
bX:
	jm = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jn
	Fn732(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	nE = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(nE))
	goto au
bZ:
	nF = *(*float64)(unsafe.Add(a, uint32(cM)))
	a7 = base.I32_trunc_sat_f64_u(nF)
	if cN == a7 {
		U = 1
		goto j
	}
	fX = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = a8 + a7
	fY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if fY != cO {
		goto cq
	}
	if dQ == 195 {
		goto cr
	}
	fZ = Fn1848(m, cN, a7, cO)
	a = m.M
	U = fZ
	goto j
cq:
	U = fX
	goto j
cr:
	f0 = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	f1 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[10])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9+6)))
	f3 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[11])))
	U = base.B2i32(f0 == f1) & base.B2i32(f2 == f3)
	goto j
co:
	eF = float64(1)
	goto cp
b1:
	cP = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cQ = base.I32_wrap_i64(dT)
	if cQ&-129 != 67 {
		goto cs
	}
	if cP&-129 == 67 {
		jv = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = jv
		jw = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = jw
		jx = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(n))) = jx
		jy = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = jy
		f6 = Fn1850(m, n+16, n)
		a = m.M
		an = f6
		goto B
	}
cs:
	if cQ != cP {
		an = 0
		goto B
	}
	nK = *(*float64)(unsafe.Add(a, uint32(V)))
	nL = *(*float64)(unsafe.Add(a, uint32(G)))
	an = base.B2i32(base.I32_trunc_sat_f64_u(nK) == base.I32_trunc_sat_f64_u(nL))
	goto B
b2:
	cR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cS = base.I32_wrap_i64(dV)
	if cS&-129 != 67 {
		goto ct
	}
	if cR&-129 == 67 {
		jD = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = jD
		jE = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = jE
		jF = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(o))) = jF
		jG = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = jG
		f8 = Fn1850(m, o+16, o)
		a = m.M
		ao = f8
		goto C
	}
ct:
	if cS != cR {
		ao = 0
		goto C
	}
	nP = *(*float64)(unsafe.Add(a, uint32(W)))
	nQ = *(*float64)(unsafe.Add(a, uint32(H)))
	ao = base.B2i32(base.I32_trunc_sat_f64_u(nP) == base.I32_trunc_sat_f64_u(nQ))
	goto C
b3:
	cT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cU = base.I32_wrap_i64(dX)
	if cU&-129 != 67 {
		goto cu
	}
	if cT&-129 == 67 {
		jL = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = jL
		jM = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = jM
		jN = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(p))) = jN
		jO = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = jO
		ga = Fn1850(m, p+16, p)
		a = m.M
		ap = ga
		goto D
	}
cu:
	if cU != cT {
		ap = 0
		goto D
	}
	nU = *(*float64)(unsafe.Add(a, uint32(X)))
	nV = *(*float64)(unsafe.Add(a, uint32(I)))
	ap = base.B2i32(base.I32_trunc_sat_f64_u(nU) == base.I32_trunc_sat_f64_u(nV))
	goto D
b4:
	cV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cW = base.I32_wrap_i64(dZ)
	if cW&-129 != 67 {
		goto cv
	}
	if cV&-129 == 67 {
		jT = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = jT
		jU = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = jU
		jV = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(q))) = jV
		jW = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = jW
		gc = Fn1850(m, q+16, q)
		a = m.M
		aq = gc
		goto E
	}
cv:
	if cW != cV {
		aq = 0
		goto E
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(Y)))
	n0 = *(*float64)(unsafe.Add(a, uint32(J)))
	aq = base.B2i32(base.I32_trunc_sat_f64_u(nZ) == base.I32_trunc_sat_f64_u(n0))
	goto E
b5:
	cX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cY = base.I32_wrap_i64(d1)
	if cY&-129 != 67 {
		goto cw
	}
	if cX&-129 == 67 {
		j1 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = j1
		j2 = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = j2
		j3 = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(r))) = j3
		j4 = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = j4
		ge = Fn1850(m, r+16, r)
		a = m.M
		ar = ge
		goto F
	}
cw:
	if cY != cX {
		ar = 0
		goto F
	}
	n4 = *(*float64)(unsafe.Add(a, uint32(Z)))
	n5 = *(*float64)(unsafe.Add(a, uint32(K)))
	ar = base.B2i32(base.I32_trunc_sat_f64_u(n4) == base.I32_trunc_sat_f64_u(n5))
	goto F
b6:
	cZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c0 = base.I32_wrap_i64(d3)
	if c0&-129 != 67 {
		goto cx
	}
	if cZ&-129 == 67 {
		j9 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = j9
		ka = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = ka
		kb = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(s))) = kb
		kc = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = kc
		gg = Fn1850(m, s+16, s)
		a = m.M
		as = gg
		goto G
	}
cx:
	if c0 != cZ {
		as = 0
		goto G
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(aa)))
	oa = *(*float64)(unsafe.Add(a, uint32(L)))
	as = base.B2i32(base.I32_trunc_sat_f64_u(n9) == base.I32_trunc_sat_f64_u(oa))
	goto G
av:
	gq = *(*int32)(unsafe.Add(a, _consts[53]))
	c7 = gq + c6*164 + -164
	c8 = b + 1868
	if c8 == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	c9 = 0
	goto U
cb:
	gp = *(*int32)(unsafe.Add(a, _consts[42]))
	c6 = gp
	goto av
b9:
	ab = bb << 1
	goto ca
cy:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681210887430733824
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4681211986942361600
	goto am
bb:
	if bX == 0 {
		goto v
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kF
	bi = b + 1208
	bY = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	if bY != 1 {
		goto cz
	}
	eK = *(*float64)(unsafe.Add(a, uint32(bi)))
	eL = float64(0)
	at = base.F64_gt(eK, eL) | base.F64_lt(eK, eL)
H:
	if at != 0 {
		goto am
	}
	goto v
cz:
	cg = *(*float64)(unsafe.Add(a, uint32(bi)))
	if bY&-129 == 67 {
		gC = 0
		gD = *(*int32)(unsafe.Add(a, _consts[2]))
		gE = *(*int32)(unsafe.Add(a, uint32(gD+base.I32_trunc_sat_f64_u(cg))))
		at = base.B2i32(gE != gC)
		goto H
	}
	if bY == 4 {
		at = base.F64_ne(cg, float64(0))
		goto H
	}
	at = base.B2i32(base.I32_trunc_sat_f64_u(cg) != 0)
	goto H
bc:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kN
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 4681211986942361600
	goto d
a9:
	if bZ == 0 {
		goto u
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kU
	bm = b + 1096
	b0 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	if b0 != 1 {
		goto cA
	}
	eO = *(*float64)(unsafe.Add(a, uint32(bm)))
	eP = float64(0)
	au = base.F64_gt(eO, eP) | base.F64_lt(eO, eP)
I:
	if au != 0 {
		goto ag
	}
	goto u
cA:
	ch = *(*float64)(unsafe.Add(a, uint32(bm)))
	if b0&-129 == 67 {
		gI = 0
		gJ = *(*int32)(unsafe.Add(a, _consts[2]))
		gK = *(*int32)(unsafe.Add(a, uint32(gJ+base.I32_trunc_sat_f64_u(ch))))
		au = base.B2i32(gK != gI)
		goto I
	}
	if b0 == 4 {
		au = base.F64_ne(ch, float64(0))
		goto I
	}
	au = base.B2i32(base.I32_trunc_sat_f64_u(ch) != 0)
	goto I
t:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k4
	Fn1867(m, b+2688, b+904, 94184, 1161768)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b2
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = k5
	if 1 < uint64(b2+-1) {
		goto cB
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	eV = float64(0)
	if base.F64_gt(eU, eV)|base.F64_lt(eU, eV) != 1 {
		goto J
	}
aA:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b4
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = lc
	if 1 < uint64(b4+-1) {
		goto cC
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) != 1 {
		goto K
	}
aB:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l5))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = li
	dc = b + 840
	ay = 0
	ec = *(*int64)(unsafe.Add(a, uint32(dc)+8))
	if ec&-129 == 67 {
		goto cD
	}
	ac = 0
k:
	if ac != 0 {
		goto cE
	}
	br = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if br < 6 {
		goto L
	}
	of = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(br == 7)&base.B2i32(base.I32_trunc_sat_f64_u(of) == 0) != 0 {
		goto L
	}
	if br|128 == 195 {
		goto L
	}
	ed = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ed
	ee = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ee
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ed
	Fn795(m, b+2608, b+824, b+808)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto b
	}
cF:
	ef = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ef
	eg = 4681214185965617152
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eg
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lo
	Fn740(m, b+2576, b+792, b+776)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if bs < 6 {
		goto M
	}
	og = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.B2i32(bs == 7)&base.B2i32(base.I32_trunc_sat_f64_u(og) == 0) != 0 {
		goto M
	}
	if bs|128 == 195 {
		goto M
	}
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eh
	ei = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ei
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eh
	Fn795(m, b+2560, b+760, b+744)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto b
	}
cG:
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ej
	ek = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ek
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ej
	Fn740(m, b+2640, b+728, b+712)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto b
	}
cH:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l5))) = lw
	goto ak
a5:
	if aF == 0 {
		goto t
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k2
	bn = b + 920
	b1 = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	if b1 != 1 {
		goto cI
	}
	eS = *(*float64)(unsafe.Add(a, uint32(bn)))
	eT = float64(0)
	av = base.F64_gt(eS, eT) | base.F64_lt(eS, eT)
N:
	if av != 0 {
		goto ak
	}
	goto t
cI:
	ci = *(*float64)(unsafe.Add(a, uint32(bn)))
	if b1&-129 == 67 {
		gN = 0
		gO = *(*int32)(unsafe.Add(a, _consts[2]))
		gP = *(*int32)(unsafe.Add(a, uint32(gO+base.I32_trunc_sat_f64_u(ci))))
		av = base.B2i32(gP != gN)
		goto N
	}
	if b1 == 4 {
		av = base.F64_ne(ci, float64(0))
		goto N
	}
	av = base.B2i32(base.I32_trunc_sat_f64_u(ci) != 0)
	goto N
J:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k9
	Fn1867(m, b+2656, b+872, 320, 1161840)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto b
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = lb
	goto aA
cB:
	if b2 == 0 {
		goto J
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k7
	bo = b + 888
	b3 = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if b3 != 1 {
		goto cJ
	}
	eW = *(*float64)(unsafe.Add(a, uint32(bo)))
	eX = float64(0)
	aw = base.F64_gt(eW, eX) | base.F64_lt(eW, eX)
O:
	if aw != 0 {
		goto aA
	}
	goto J
cJ:
	cj = *(*float64)(unsafe.Add(a, uint32(bo)))
	if b3&-129 == 67 {
		gR = 0
		gS = *(*int32)(unsafe.Add(a, _consts[2]))
		gT = *(*int32)(unsafe.Add(a, uint32(gS+base.I32_trunc_sat_f64_u(cj))))
		aw = base.B2i32(gT != gR)
		goto O
	}
	if b3 == 4 {
		aw = base.F64_ne(cj, float64(0))
		goto O
	}
	aw = base.B2i32(base.I32_trunc_sat_f64_u(cj) != 0)
	goto O
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto aB
cC:
	if b4 == 0 {
		goto K
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = le
	bp = b + 856
	b5 = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if b5 != 1 {
		goto cK
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(bp)))
	e1 = float64(0)
	ax = base.F64_gt(e0, e1) | base.F64_lt(e0, e1)
P:
	if ax != 0 {
		goto aB
	}
	goto K
cK:
	ck = *(*float64)(unsafe.Add(a, uint32(bp)))
	if b5&-129 == 67 {
		gV = 0
		gW = *(*int32)(unsafe.Add(a, _consts[2]))
		gX = *(*int32)(unsafe.Add(a, uint32(gW+base.I32_trunc_sat_f64_u(ck))))
		ax = base.B2i32(gX != gV)
		goto P
	}
	if b5 == 4 {
		ax = base.F64_ne(ck, float64(0))
		goto P
	}
	ax = base.B2i32(base.I32_trunc_sat_f64_u(ck) != 0)
	goto P
cD:
	oe = *(*float64)(unsafe.Add(a, uint32(dc)))
	bq = base.I32_trunc_sat_f64_u(oe)
	if ay == bq {
		ac = 1
		goto k
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[2]))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+bq)))
	if g0 != ay {
		goto cL
	}
	if ec == 195 {
		goto cM
	}
	g1 = Fn1848(m, ay, bq, ay)
	a = m.M
	ac = g1
	goto k
cL:
	ac = gY
	goto k
cM:
	ac = 1
	goto k
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4681215285477244928
	goto cH
L:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = lm
	goto cF
M:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ls
	goto cG
a6:
	lD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lE
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	goto ai
aZ:
	if aG == 0 {
		goto q
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lI
	bw = b + 616
	b6 = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	if b6 != 1 {
		goto cN
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(bw)))
	e5 = float64(0)
	az = base.F64_gt(e4, e5) | base.F64_lt(e4, e5)
Q:
	if az != 0 {
		goto ai
	}
	goto q
cN:
	cl = *(*float64)(unsafe.Add(a, uint32(bw)))
	if b6&-129 == 67 {
		g8 = 0
		g9 = *(*int32)(unsafe.Add(a, _consts[2]))
		ha = *(*int32)(unsafe.Add(a, uint32(g9+base.I32_trunc_sat_f64_u(cl))))
		az = base.B2i32(ha != g8)
		goto Q
	}
	if b6 == 4 {
		az = base.F64_ne(cl, float64(0))
		goto Q
	}
	az = base.B2i32(base.I32_trunc_sat_f64_u(cl) != 0)
	goto Q
a0:
	dd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	de = base.I32_wrap_i64(eo)
	if de&-129 != 67 {
		goto cO
	}
	if dd&-129 == 67 {
		lM = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = lM
		lN = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = lN
		lO = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(t))) = lO
		lP = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = lP
		hc = Fn1850(m, t+16, t)
		a = m.M
		aA = hc
		goto r
	}
cO:
	if de != dd {
		aA = 0
		goto r
	}
	ok = *(*float64)(unsafe.Add(a, uint32(ad)))
	ol = *(*float64)(unsafe.Add(a, uint32(N)))
	aA = base.B2i32(base.I32_trunc_sat_f64_u(ok) == base.I32_trunc_sat_f64_u(ol))
	goto r
a1:
	lQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lR
	Fn1867(m, b+2656, b+568, 68104, 1161984)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if he == 6 {
		goto cP
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[13]))
	df = Fn1738(m, hf, 6)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, _consts[2]))
	dg = df + hh
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(dg))) = hg + 175
	e6 = base.F64_convert_i32_u(df)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = e6
	ep = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ep
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ep
cP:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = v
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lV
	Fn341(m, b+2640, b+552, l2, b+536, b+520, b+504)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto b
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(eq+-1) {
		goto cQ
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	e8 = float64(0)
	if base.F64_gt(e7, e8)|base.F64_lt(e7, e8) == 1 {
		ae = b + 2640
		goto s
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4681216384988872704
	ae = b + 2640
	goto s
cQ:
	if eq == 0 {
		goto aC
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lX
	bx = b + 488
	b7 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	if b7 != 1 {
		goto cR
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(bx)))
	fa = float64(0)
	aB = base.F64_gt(e9, fa) | base.F64_lt(e9, fa)
R:
	if aB == 0 {
		goto aC
	}
	ae = b + 2640
	goto s
cR:
	cm = *(*float64)(unsafe.Add(a, uint32(bx)))
	if b7&-129 == 67 {
		hj = 0
		hk = *(*int32)(unsafe.Add(a, _consts[2]))
		hl = *(*int32)(unsafe.Add(a, uint32(hk+base.I32_trunc_sat_f64_u(cm))))
		aB = base.B2i32(hl != hj)
		goto R
	}
	if b7 == 4 {
		aB = base.F64_ne(cm, float64(0))
		goto R
	}
	aB = base.B2i32(base.I32_trunc_sat_f64_u(cm) != 0)
	goto R
a2:
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = md
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aS:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mx
	goto a
aQ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679459915163500544
	goto a
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679458815651872768
	goto a
l:
	mL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mM
	Fn1867(m, b+2640, b+264, 320, 1161264)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto b
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mO
	goto aa
aM:
	if b8 == 0 {
		goto l
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mK
	bO = b + 280
	b9 = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	if b9 != 1 {
		goto cS
	}
	fd = *(*float64)(unsafe.Add(a, uint32(bO)))
	fe = float64(0)
	aC = base.F64_gt(fd, fe) | base.F64_lt(fd, fe)
S:
	if aC != 0 {
		goto aa
	}
	goto l
cS:
	cn = *(*float64)(unsafe.Add(a, uint32(bO)))
	if b9&-129 == 67 {
		hy = 0
		hz = *(*int32)(unsafe.Add(a, _consts[2]))
		hA = *(*int32)(unsafe.Add(a, uint32(hz+base.I32_trunc_sat_f64_u(cn))))
		aC = base.B2i32(hA != hy)
		goto S
	}
	if b9 == 4 {
		aC = base.F64_ne(cn, float64(0))
		goto S
	}
	aC = base.B2i32(base.I32_trunc_sat_f64_u(cn) != 0)
	goto S
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	goto ab
aN:
	if ca == 0 {
		goto m
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mR
	bP = b + 248
	cb = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	if cb != 1 {
		goto cT
	}
	fh = *(*float64)(unsafe.Add(a, uint32(bP)))
	fi = float64(0)
	aD = base.F64_gt(fh, fi) | base.F64_lt(fh, fi)
T:
	if aD != 0 {
		goto ab
	}
	goto m
cT:
	co = *(*float64)(unsafe.Add(a, uint32(bP)))
	if cb&-129 == 67 {
		hC = 0
		hD = *(*int32)(unsafe.Add(a, _consts[2]))
		hE = *(*int32)(unsafe.Add(a, uint32(hD+base.I32_trunc_sat_f64_u(co))))
		aD = base.B2i32(hE != hC)
		goto T
	}
	if cb == 4 {
		aD = base.F64_ne(co, float64(0))
		goto T
	}
	aD = base.B2i32(base.I32_trunc_sat_f64_u(co) != 0)
	goto T
aJ:
	dh = int32(m0)
	m.G0 = b
	di = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = b + 1868
	dk = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if dk == 0 {
		goto aD
	}
	if dj == 0 {
		goto aD
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if hH == dj {
		goto cU
	}
	bU = 0
cV:
	if bU != 0 {
		goto cW
	}
	Fn22(m, bT, di)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	cp = bU
	cq = di
	goto aE
aD:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	bU = dk
	goto cV
}
func Fn690(m *base.Module) int32 {
	b := m.M
	var cv, cw, a, cx, cy, v, cz, j, w, x, cA, y, cB, k, z, A int32
	var cC, cD, cE, cF, B, C, D, l, h, cG, cH, cI, g, n, E, F int32
	var G, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, H, eJ, o int32
	var I, J, eK, K, eL, p, L, N, eM, eN, eO, eP, eQ, eR int32
	var c, d, O, e, f float64
	var P, Q, R, S, T, q, U, V, W, X, Y, r, Z, aa, ab, eS int64
	var eT, eU, ac, s, ad, ae, af, ag, ah, ai, eV, eW, aj, ak, al, am int64
	var eX, eY, an, ao, i, eZ, e0, ap, aq, e1, e2, e3, e4, ar, as, at int64
	var au, e5, e6, e7, e8, e9, av, aw, fa, fb, fc, fd, ax, ay, fe, ff int64
	var fg, fh, az, aA, fi, fj, fk, fl, aB, aC, fm, fn, fo, fp, aD, aE int64
	var fq, fr, fs, ft, aF, aG, fu, fv, fw, fx, aH, aI, fy, fz, fA, fB int64
	var aJ, aK, fC, fD, fE, fF, aL, aM, fG, fH, fI, fJ, aN, aO, aP, aQ int64
	var fK, fL, fM, fN, fO, aR, aS, fP, fQ, fR, fS, aT, aU, aV, aW, fT int64
	var fU, aX, aY, aZ, a0, fV, fW, a1, a2, a3, a4, fX, fY, fZ, f0, f1 int64
	var a5, a6, f2, f3, f4, f5, a7, a8, f6, f7, f8, f9, a9, ba, ga, gb int64
	var gc, gd, bb, bc, bd, be, ge, gf, bf, bg, gg, gh, gi, gj, bh, bi int64
	var bj, bk, gk, gl, bl, bm, bn, bo, gm, gn, bp, bq, gp, gq, gr, gs int64
	var br, bs, bt, bu, gt, gu, bv, bw, bx, by, gv, gw, bz, bA, bB, bC int64
	var gx, gy, bD, bE, bF, bG, gz, gA, bH, bI, bJ, bK, gB, gC, bL, bM int64
	var bN, bO, gD, gE, gF, gG, bP, gH, gI, gJ, gK, gL, bQ, bR, gM, gN int64
	var gO, gP, bS, bT, gQ, gR, gS, gT, bU, bV, gU, gV, gW, gX, bW, bX int64
	var bY, bZ, gY, gZ, b0, b1, b2, b3, g0, g1, b4, b5, b6, b7, g2, g3 int64
	var g4, g5, g6, b8, b9, g7, g8, g9, ha, ca, cb, cc, cd, hb, hc, hd int64
	var he, hf, ce, cf, hg, hh, hi, hj, cg, hk, hl, hm, hn, ho, ch, hp int64
	var hq, hr, hs, ht, ci, cj, ck, cl, cm, t, cn, co, cp, cq, cr, u int64
	var cs, ct, cu, hu, hv, hw, hx, hy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cC, cO, cY, c2, c6, da, de, di, dm, dq, dI, dM, dR, dX, ed, eh
	_, _, _, _ = el, eM, eP, eQ
	cv = 0
	cw = m.G0
	a = cw - 3856
	m.G0 = a
	cx = *(*int32)(unsafe.Add(b, _consts[54]))
	if cx == cv {
		goto o
	}
	c = *(*float64)(unsafe.Add(b, _consts[56]))
	P = *(*int64)(unsafe.Add(b, _consts[57]))
	Q = P + -1
	if 3 < uint64(Q) {
		goto b
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	R = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(R) {
		goto q
	}
	S = R
r:
	q = S
f:
	d = *(*float64)(unsafe.Add(b, _consts[58]))
	U = *(*int64)(unsafe.Add(b, _consts[59]))
	V = U + -1
	if 3 < uint64(V) {
		goto c
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto t
	}
	X = W
u:
	r = X
g:
	if q == r {
		goto h
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(b, _consts[54]))
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = base.F64_convert_i32_u(cD)
	Z = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = Z
	aa = 4675960169652289536
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ab
	eS = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eS
	eT = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eU
	Fn828(m, a+3840, a+2384, a+2368, a+2352)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
v:
	eP = 8
	hx = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, _consts[59])) = hx
	eQ = 0
	hy = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, _consts[58])) = hy
h:
	eR = *(*int32)(unsafe.Add(b, _consts[54]))
	m.G0 = a + 3856
	return eR
o:
	cF = *(*int32)(unsafe.Add(b, _consts[2]))
	B = int32(*(*uint8)(unsafe.Add(b, _consts[55])))
	C = 7
	D = int32(*(*uint16)(unsafe.Add(b, uint32(B<<1)+uint32(_consts[4]))))
	l = B * 12
	h = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[5])))
	cG = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[6])))
	if uint32(cG) <= uint32(h) {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[5]))) = h + D
	cH = *(*int32)(unsafe.Add(b, _consts[7]))
	*(*uint8)(unsafe.Add(b, uint32(cH+int32(uint32(h)>>4)))) = uint8(C)
	g = h
x:
	n = cF + g
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(n))) = 281474984050688
	E = g + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto y
	}
	G = F
z:
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = G
	*(*int32)(unsafe.Add(b, _consts[54])) = g
	*(*float64)(unsafe.Add(b, uint32(a)+3760)) = base.F64_convert_i32_u(g)
	ac = 4675961269163917312
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ac
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = s
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = s
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ae
	Fn646(m, a+3840, a+2336, a+2320, a+2304, 10)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	af = 4675963468187172864
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = ag
	ah = 9218868437227405312
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ah
	ai = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ai
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = eW
	Fn646(m, a+3840, a+2288, a+2272, a+2256, 0)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aj = 4675965667210428416
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = ak
	al = 9221120237041090560
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = al
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = am
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eY
	Fn646(m, a+3840, a+2240, a+2224, a+2208, 0)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	an = 4657900691166068736
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = ao
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = i
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = e0
	Fn646(m, a+3840, a+2192, a+2176, a+2160, 0)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = 4674593476698963968
	cN = *(*int32)(unsafe.Add(b, _consts[60]))
	if cN != 0 {
		goto A
	}
	cO = Fn648(m)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
A:
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = ap
	aq = 4678095421233430528
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = aq
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = ap
	Fn646(m, a+3840, a+2144, a+2128, a+2112, 10)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = 4674613267908263936
	cR = *(*int32)(unsafe.Add(b, _consts[61]))
	if cR != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(b, _consts[61])) = 1
	ar = 4678096520745058304
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = as
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = at
	Fn797(m, a+3840, a+2096)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = 4644477853214179328
	cT = Fn652(m)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(cT)
	au = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = au
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = e9
	Fn498(m, a+3776, a+2080, a+2064, a+2048, 0)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
B:
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = av
	aw = 4678096520745058304
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = aw
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fd
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = av
	Fn646(m, a+3840, a+2032, a+2016, a+2000, 10)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = 4674626462047797248
	cX = *(*int32)(unsafe.Add(b, _consts[62]))
	if cX != 0 {
		goto C
	}
	cY = Fn653(m)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
C:
	ax = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = ax
	ay = 4678097620256686080
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = ay
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ax
	Fn646(m, a+3840, a+1984, a+1968, a+1952, 10)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = 4674608869861752832
	c1 = *(*int32)(unsafe.Add(b, _consts[63]))
	if c1 != 0 {
		goto D
	}
	c2 = Fn645(m)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
D:
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = az
	aA = 4678098719768313856
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = aA
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fl
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = az
	Fn646(m, a+3840, a+1936, a+1920, a+1904, 10)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = 4675966766722056192
	c5 = *(*int32)(unsafe.Add(b, _consts[64]))
	if c5 != 0 {
		goto E
	}
	c6 = Fn643(m)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
E:
	aB = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aB
	aC = 4678094321721802752
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = aC
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = fp
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aB
	Fn646(m, a+3840, a+1888, a+1872, a+1856, 10)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = 4675970065256939520
	c9 = *(*int32)(unsafe.Add(b, _consts[65]))
	if c9 != 0 {
		goto F
	}
	da = Fn679(m)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
F:
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = aD
	aE = 4678115212442730496
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = aE
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aD
	Fn646(m, a+3840, a+1840, a+1824, a+1808, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = 4675972264280195072
	dd = *(*int32)(unsafe.Add(b, _consts[66]))
	if dd != 0 {
		goto G
	}
	de = Fn668(m)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
G:
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = aF
	aG = 4678108615372963840
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = aG
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aF
	Fn646(m, a+3840, a+1792, a+1776, a+1760, 10)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = 4675975562815078400
	dh = *(*int32)(unsafe.Add(b, _consts[67]))
	if dh != 0 {
		goto H
	}
	di = Fn677(m)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
H:
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aH
	aI = 4678114112931102720
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = aI
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aH
	Fn646(m, a+3840, a+1744, a+1728, a+1712, 10)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = 4675977761838333952
	dl = *(*int32)(unsafe.Add(b, _consts[68]))
	if dl != 0 {
		goto I
	}
	dm = Fn666(m)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
I:
	aJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = aJ
	aK = 4678107515861336064
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = aK
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aJ
	Fn646(m, a+3840, a+1696, a+1680, a+1664, 10)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = 4675979960861589504
	dp = *(*int32)(unsafe.Add(b, _consts[69]))
	if dp != 0 {
		goto J
	}
	dq = Fn681(m)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
J:
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = aL
	aM = 4678116311954358272
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aM
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aL
	Fn646(m, a+3840, a+1648, a+1632, a+1616, 10)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = 4674604471815241728
	dt = *(*int32)(unsafe.Add(b, _consts[70]))
	if dt != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(b, _consts[70])) = 1
	aN = 4678099819279941632
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aO
	aP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = aP
	Fn797(m, a+3840, a+1600)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = 4644477853214179328
	dv = Fn655(m)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(dv)
	aQ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aQ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fO
	Fn498(m, a+3776, a+1584, a+1568, a+1552, 0)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
K:
	aR = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aR
	aS = 4678099819279941632
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = aS
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aR
	Fn646(m, a+3840, a+1536, a+1520, a+1504, 10)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aT = 4675982159884845056
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aU
	aV = 4678025052489252864
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aW
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = fU
	Fn646(m, a+3840, a+1488, a+1472, a+1456, 10)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aX = 4675985458419728384
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = aY
	aZ = 4678026152000880640
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aZ
	a0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a0
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fW
	Fn646(m, a+3840, a+1440, a+1424, a+1408, 10)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = 4675823830210445312
	dB = *(*int32)(unsafe.Add(b, _consts[71]))
	if dB != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(b, _consts[71])) = 1
	a1 = 4678100918791569408
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = a1
	a2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = a3
	Fn797(m, a+3840, a+1392)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = 4644477853214179328
	dD = Fn656(m)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(dD)
	a4 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = a4
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = f1
	Fn498(m, a+3776, a+1376, a+1360, a+1344, 0)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
L:
	a5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = a5
	a6 = 4678100918791569408
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = a6
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = a5
	Fn646(m, a+3840, a+1328, a+1312, a+1296, 10)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = 4674633059117563904
	dH = *(*int32)(unsafe.Add(b, _consts[72]))
	if dH != 0 {
		goto M
	}
	dI = Fn657(m)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
M:
	a7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = a7
	a8 = 4678102018303197184
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = a8
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = a7
	Fn646(m, a+3840, a+1280, a+1264, a+1248, 10)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = 4674617665954775040
	dL = *(*int32)(unsafe.Add(b, _consts[73]))
	if dL != 0 {
		goto N
	}
	dM = Fn660(m)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
N:
	a9 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = a9
	ba = 4678103117814824960
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ba
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = a9
	Fn646(m, a+3840, a+1232, a+1216, a+1200, 10)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bb = 4675988756954611712
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bb
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bc
	bd = 4678946443233329152
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bd
	be = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = be
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gf
	Fn646(m, a+3840, a+1184, a+1168, a+1152, 10)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = 4674589078652452864
	dQ = *(*int32)(unsafe.Add(b, _consts[74]))
	if dQ != 0 {
		goto O
	}
	dR = Fn662(m)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
O:
	bf = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bf
	bg = 4678104217326452736
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bg
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bf
	Fn646(m, a+3840, a+1136, a+1120, a+1104, 10)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bh = 4675990955977867264
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bi
	bj = 4678027251512508416
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bj
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bk
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gl
	Fn646(m, a+3840, a+1088, a+1072, a+1056, 10)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bl = 4675994254512750592
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bm
	bn = 4678028351024136192
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bn
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bo
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gn
	Fn646(m, a+3840, a+1040, a+1024, a+1008, 10)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = 4674650651303608320
	dW = *(*int32)(unsafe.Add(b, _consts[75]))
	if dW != 0 {
		goto P
	}
	dX = Fn664(m)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
P:
	bp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bp
	bq = 4678105316838080512
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bq
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bp
	Fn646(m, a+3840, a+992, a+976, a+960, 10)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	br = 4675997553047633920
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = br
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bs
	bt = 4678029450535763968
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bt
	bu = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bu
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gu
	Fn646(m, a+3840, a+944, a+928, a+912, 10)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bv = 4676000851582517248
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bv
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bw
	bx = 4678030550047391744
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bx
	by = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = by
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gw
	Fn646(m, a+3840, a+896, a+880, a+864, 10)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bz = 4676004150117400576
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bz
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bA
	bB = 4678031649559019520
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bB
	bC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bC
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gy
	Fn646(m, a+3840, a+848, a+832, a+816, 10)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bD = 4676007448652283904
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bD
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bE
	bF = 4678032749070647296
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bF
	bG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bG
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gA
	Fn646(m, a+3840, a+800, a+784, a+768, 10)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bH = 4676010747187167232
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bH
	bI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bI
	bJ = 4678033848582275072
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bJ
	bK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bK
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gC
	Fn646(m, a+3840, a+752, a+736, a+720, 10)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4676014045722050560
	d5 = *(*int32)(unsafe.Add(b, _consts[76]))
	if d5 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(b, _consts[76])) = 1
	bL = 4678106416349708288
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = bL
	bM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bM
	Fn797(m, a+3840, a+704)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
Q:
	bN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bN
	bO = 4678106416349708288
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bO
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bN
	Fn646(m, a+3840, a+688, a+672, a+656, 10)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = 4674628661071052800
	d8 = *(*int32)(unsafe.Add(b, _consts[77]))
	if d8 != 0 {
		O = float64(57312)
		goto R
	}
	d9 = Fn891(m)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	O = base.F64_convert_i32_u(d9)
R:
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = O
	bP = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bP
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bP
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gL
	Fn646(m, a+3840, a+640, a+624, a+608, 10)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = 4674635258140819456
	ec = *(*int32)(unsafe.Add(b, _consts[78]))
	if ec != 0 {
		goto S
	}
	ed = Fn671(m)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
S:
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bQ
	bR = 4678110814396219392
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bR
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bQ
	Fn646(m, a+3840, a+592, a+576, a+560, 10)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = 4674622064001286144
	eg = *(*int32)(unsafe.Add(b, _consts[79]))
	if eg != 0 {
		goto T
	}
	eh = Fn673(m)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
T:
	bS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bS
	bT = 4678111913907847168
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bT
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bS
	Fn646(m, a+3840, a+544, a+528, a+512, 10)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 4674655049350119424
	ek = *(*int32)(unsafe.Add(b, _consts[80]))
	if ek != 0 {
		goto U
	}
	el = Fn675(m)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
U:
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bU
	bV = 4678113013419474944
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bV
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gX
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bU
	Fn646(m, a+3840, a+496, a+480, a+464, 10)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bW = 4676016244745306112
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bW
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bX
	bY = 4678945343721701376
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bY
	bZ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bZ
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gZ
	Fn646(m, a+3840, a+448, a+432, a+416, 10)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b0 = 4676018443768561664
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = b1
	b2 = 4678944244210073600
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = b2
	b3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b3
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = g1
	Fn646(m, a+3840, a+400, a+384, a+368, 10)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 4674637457164075008
	eq = *(*int32)(unsafe.Add(b, _consts[81]))
	if eq != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(b, _consts[81])) = 1
	b4 = 4678117411465986048
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = b4
	b5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b5
	b6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = b6
	Fn797(m, a+3840, a+352)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = 4644477853214179328
	es = Fn683(m)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(es)
	b7 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = b7
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = g6
	Fn498(m, a+3776, a+336, a+320, a+304, 0)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
V:
	b8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = b8
	b9 = 4678117411465986048
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = b9
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ha
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = b8
	Fn646(m, a+3840, a+288, a+272, a+256, 10)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = 4674646253257097216
	ew = *(*int32)(unsafe.Add(b, _consts[82]))
	if ew != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(b, _consts[82])) = 1
	ca = 4678118510977613824
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ca
	cb = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cb
	cc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = cc
	Fn797(m, a+3840, a+240)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = 4644477853214179328
	ey = Fn684(m)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(ey)
	cd = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cd
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hf
	Fn498(m, a+3776, a+224, a+208, a+192, 0)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
W:
	ce = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ce
	cf = 4678118510977613824
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = cf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hj
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ce
	Fn646(m, a+3840, a+176, a+160, a+144, 10)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = 4674085502326931456
	eC = Fn659(m)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = base.F64_convert_i32_u(eC)
	cg = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cg
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ho
	Fn646(m, a+3840, a+128, a+112, a+96, 10)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 4675574241070940160
	eF = Fn670(m)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(eF)
	ch = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ch
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ht
	Fn646(m, a+3840, a+80, a+64, a+48, 10)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, _consts[56]))
	ci = *(*int64)(unsafe.Add(b, _consts[57]))
	cj = ci + -1
	if 3 < uint64(cj) {
		goto d
	}
	switch base.I32_wrap_i64(cj) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto X
	}
	ck = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ck) {
		goto Y
	}
	cl = ck
Z:
	t = cl
i:
	f = *(*float64)(unsafe.Add(b, _consts[58]))
	cn = *(*int64)(unsafe.Add(b, _consts[59]))
	co = cn + -1
	if 3 < uint64(co) {
		goto e
	}
	switch base.I32_wrap_i64(co) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aa
	}
	cp = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cp) {
		goto ab
	}
	cq = cp
ac:
	u = cq
j:
	if t == u {
		goto h
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(b, _consts[54]))
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = base.F64_convert_i32_u(eN)
	cs = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = cs
	ct = 4675960169652289536
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ct
	cu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cu
	hu = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, uint32(a))) = hu
	hv = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hw
	Fn828(m, a+3840, a+32, a+16, a)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto v
b:
	q = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
p:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
ad:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
ae:
	q = base.I64_extend_i32_u(x) | -2212217395085312
	goto f
q:
	S = 9221120237041090560
	goto r
k:
	cy = 0
	v = Fn1738(m, cy, 4)
	b = m.M
	cz = *(*int32)(unsafe.Add(b, _consts[2]))
	j = v + cz
	T = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(b, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(T) < 4294967296 {
		goto af
	}
	w = 2
ag:
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = w
	x = v
	goto ae
af:
	w = 1
	goto ag
c:
	r = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
s:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
ah:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	A = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ai:
	r = base.I64_extend_i32_u(A) | -2212217395085312
	goto g
t:
	X = 9221120237041090560
	goto u
l:
	cA = 0
	y = Fn1738(m, cA, 4)
	b = m.M
	cB = *(*int32)(unsafe.Add(b, _consts[2]))
	k = y + cB
	Y = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(b, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(Y) < 4294967296 {
		goto aj
	}
	z = 2
ak:
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = z
	A = y
	goto ai
aj:
	z = 1
	goto ak
a:
	return 0
w:
	cI = Fn1760(m, D, C)
	b = m.M
	g = cI
	goto x
y:
	G = E
	goto z
d:
	t = ci<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
X:
	if base.F64_ge(e, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
al:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
am:
	t = base.I64_extend_i32_u(J) | -2212217395085312
	goto i
Y:
	cl = 9221120237041090560
	goto Z
m:
	eI = 0
	H = Fn1738(m, eI, 4)
	b = m.M
	eJ = *(*int32)(unsafe.Add(b, _consts[2]))
	o = H + eJ
	cm = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = cm
	*(*int32)(unsafe.Add(b, uint32(o))) = base.F64_lt(e, float64(0))
	if uint64(cm) < 4294967296 {
		goto an
	}
	I = 2
ao:
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = I
	J = H
	goto am
an:
	I = 1
	goto ao
e:
	u = cn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
aa:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
ap:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aq:
	u = base.I64_extend_i32_u(N) | -2212217395085312
	goto j
ab:
	cq = 9221120237041090560
	goto ac
n:
	eK = 0
	K = Fn1738(m, eK, 4)
	b = m.M
	eL = *(*int32)(unsafe.Add(b, _consts[2]))
	p = K + eL
	cr = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = cr
	*(*int32)(unsafe.Add(b, uint32(p))) = base.F64_lt(f, float64(0))
	if uint64(cr) < 4294967296 {
		goto ar
	}
	L = 2
as:
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = L
	N = K
	goto aq
ar:
	L = 1
	goto as
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ad, aT, ei, ej, ek, el, em, en, bG, aU, eo, ep, eq, er, es int64
	var et, eu, ev, ew, bH, ex, ey, bI, ez, eA, bJ, bK, eB, eC, bL, eD int64
	var eE, eF, eG, eH, eI, bM, bN, eJ, eK, bO, eL, eM, eN, eO, bP, bQ int64
	var eP, eQ, L, eR, eS, aV, eT, eU, eV, N, bR, bS, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, ae, bT, fc, o int64
	var bU, fd, fe, bV, O, aW, p, bW, ff, fg, fh, fi, q, fj, r, bX int64
	var fk, fl, bY, bZ, b0, b1, b2, fm, fn, fo, fp, fq, fr, b3, b4, fs int64
	var ft, b5, fu, fv, fw, fx, af, fy, fz, fA, fB, fC, aX, fD, b6, fE int64
	var fF, b7, fG, fH, s, b8, fI, fJ, fK, b9, fL, fM, fN, fO, ca, fP int64
	var fQ, fR, fS, fT, k, fU, fV, fW, fX, cb, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, aY, cc, ag, ge, gf, gg int64
	var cd, ah, gh, gi, gj, ce, cf, cg, aZ, a0, gk, ch, ai, P, gl, gm int64
	var ci, aj, gn, gp, gq, cj, ak, gr, gs, gt, ck, cl, gu, gv, a1, cm int64
	var cn, co, cp, gw, gx, gy, gz, gA, gB, gC, cq, cr, gD, gE, gF, cs int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, ct, cu, cv, gR, gS int64
	var gT, gU int64
	var gV, b, a2, a3, gW, t, d, al, cw, gX, am, an, cx, cy, Q, a4 int32
	var cz, cA, a5, cB, cC, cD, R, gY, ao, cE, gZ, g0, g1, cF, ap, g2 int32
	var cG, cH, g3, cI, g4, l, g5, g6, g7, g8, a6, g9, ha, hb, aq, hc int32
	var hd, cJ, cK, S, cL, he, cM, hf, hg, cN, cO, a7, ar, hh, hi, hj int32
	var hk, u, hl, cP, as, cQ, a8, a9, cR, hm, hn, cS, cT, cU, cV, ho int32
	var hp, cW, ba, hq, hr, hs, cX, ht, at, bb, cY, v, bc, cZ, w, hu int32
	var hv, hw, c0, hx, hy, hz, bd, hA, hB, hC, c1, hD, hE, hF, hG, c2 int32
	var c3, be, au, hH, hI, hJ, hK, x, hL, c4, av, c5, aw, hM, hN, c6 int32
	var bf, hO, c7, c8, bg, bh, ax, c9, ay, az, da, hP, db, dc, bi, aA int32
	var hQ, hR, hS, hT, g, dd, de, aB, df, bj, T, dg, y, hU, hV, hW int32
	var dh, hX, di, bk, dj, hY, hZ, h0, h1, dk, dl, dm, h2, dn, do, dp int32
	var h3, h4, dq, aC, dr, h5, aD, aE, U, ds, dt, V, bl, du, dv, bm int32
	var dw, dx, dy, bn, dz, dA, aF, dB, bo, bp, h6, h7, n, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, aG int32
	var dC, ir, aH, aI, W, dD, dE, X, bq, dF, dG, br, dH, dI, dJ, bs int32
	var is, dK, it, iu, iv, iw, dL, aJ, ix, Y, dM, dN, dO, iy, dP, iz int32
	var iA, dQ, dR, iB, iC, iD, dS, dT, iE int32
	var bt, iF, aK, z, h, iG, iH, iI, iJ, dU, Z, aa, dV, dW, dX, bu float64
	var iK, dY, ab, A, iL, iM, bv, dZ, bw, bx, by, iN, B, iO, iP, d0 float64
	var iQ, d1, iR, C, D, bz, d2, d3, ac, d4, bA, bB, iS, d5, e, E float64
	var aL, d6, iT, iU, iV, iW, iX, d7, bC, iY, d8, d9, iZ, aM, F, i float64
	var G, aN, bD, i0, ea, eb, i1, i2, bE, i3, i4, aO, H, j, i5, i6 float64
	var i7, I, bF, ec, ed, aP, ee, ef, J, aQ, K, i8, i9, aR, eg, eh float64
	var aS, f float64
	c = 0
	gV = m.G0
	b = gV - 1792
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
	a2 = base.I32_wrap_i64(ad)
	if a2&-129 == 67 {
		goto k
	}
	if a2 < 6 {
		goto k
	}
	aT = ad & 4294967295
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = base.I32_trunc_sat_f64_u(bt)
	if base.B2i32(aT == 7)&base.B2i32(a3 == 0) != 0 {
		goto k
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ei&4294967167 != 67 {
		goto ae
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ek
af:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = en
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bG
	t = base.I32_wrap_i64(bG)
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	al = d + base.I32_trunc_sat_f64_u(iF)
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if cw != -1 {
		R = cw
		goto w
	}
	aK = float64(0)
	gX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d+(gX-am)+-4)))
	if an < 0 {
		h = aK
		goto f
	}
	if 83 <= t {
		goto ag
	}
	Q = 1
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if -1 < a4 {
		goto ah
	}
	if an < am {
		h = aK
		goto f
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(an-am), base.F64_convert_i32_u(Q)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto x
	}
	a5 = base.I32_trunc_sat_f64_s(z)
ai:
	if a5 < 0 {
		h = aK
		goto f
	}
	cB = a5
aj:
	h = base.F64_convert_i32_u(cB)
f:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto y
	}
	R = base.I32_trunc_sat_f64_s(h)
w:
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aU == 6 {
		goto ak
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eo&4294967167 != 67 {
		goto al
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eq
am:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eu
ak:
	ao = 0
	if a2 != 9 {
		l = ao
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bt
	if aT != 9 {
		l = ao
		goto c
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ew
	Fn993(m, b+1776, b+1376)
	a = m.M
	iG = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cE = base.I32_trunc_sat_f64_u(iG)
	if cE == 0 {
		goto an
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+cE))))
	if gZ != 0 {
		l = ao
		goto c
	}
an:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bH
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ey
	bI = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bH
	Fn832(m, b+1760, b+1360, b+1344)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	iH = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cF = base.I32_trunc_sat_f64_u(iH)
	ap = base.B2i32(g1 == 6) & base.B2i32(cF == 62544)
	if aU == 6 {
		goto m
	}
	if ap == 0 {
		goto m
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eA
	Fn619(m, b+1536, b+1328, 36)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bJ
	bK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bK
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bJ
	iI = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1544)))
	cG = Fn1863(m, b+1312, b+1296)
	a = m.M
	if cG != 2 {
		cI = cG
		goto ao
	}
	if bL == 2 {
		goto z
	}
	if bL&4294967167 != 67 {
		goto z
	}
	cH = base.I32_trunc_sat_f64_u(iI)
	if cH == 0 {
		goto ap
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d+cH)))
	cI = base.B2i32(g3 == 0)
ao:
	if cI == 0 {
		goto m
	}
ap:
	eD = *(*int64)(unsafe.Add(a, uint32(l1)))
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eD
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eI
	Fn862(m, l0, b+32, b+16, b)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
A:
	m.G0 = b + 1792
	return
d:
	cL = base.F64_eq(ab, float64(0))
	if cL != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if he != 9 {
		goto C
	}
	iL = *(*float64)(unsafe.Add(a, uint32(l1)))
	cM = d + base.I32_trunc_sat_f64_u(iL)
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+20)))
	if hf != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = 0
B:
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(cN<<1)+uint32(_consts[4]))))
	a7 = cN * 12
	ar = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[5])))
	hh = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[6])))
	if uint32(hh) <= uint32(ar) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[5]))) = ar + cO
	hi = *(*int32)(unsafe.Add(a, _consts[7]))
	hj = 72
	*(*uint8)(unsafe.Add(a, uint32(hi+int32(uint32(ar)>>4)))) = uint8(hj)
	u = ar
ar:
	hl = 0
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	as = cP + u
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = hl
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 4
	cQ = u + 16
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	base.MemoryFill(m, cP+cQ, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(u)
	a8 = d + a3
g:
	if S == 0 {
		goto as
	}
	iM = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = d + base.I32_trunc_sat_f64_u(iM)
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+4)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+20)))
	if hm == 0 {
		goto at
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e3
	Fn767(m, b+1776, b+1088, b+1072, 0, cR)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
D:
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cW = base.I32_trunc_sat_f64_u(bv)
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	bT = ae & 4294967295
	if bT != 7 {
		goto au
	}
	if cW == 0 {
		goto E
	}
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ae
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fc
	Fn1842(m, b+1776, u, b+1024)
	a = m.M
	if cL != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bv
	if bT != 72 {
		goto F
	}
	ba = d + cW
	hq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if hq == 0 {
		goto F
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if hr == 0 {
		goto G
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+hs)))
	if o == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(o) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = o
n:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cn
aw:
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = i3
	if cp&4294967167 != 67 {
		goto ax
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gx
ay:
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	aG = d + base.I32_trunc_sat_f64_u(i4)
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dC != -1 {
		bs = dC
		goto H
	}
	aO = float64(0)
	ir = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d+(ir-aH)+-4)))
	if aI < 0 {
		j = aO
		goto h
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	W = base.I32_wrap_i64(gA)
	if 83 <= W {
		goto az
	}
	X = 1
o:
	bq = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if -1 < bq {
		goto aA
	}
	if aI < aH {
		j = aO
		goto h
	}
	H = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aI-aH), base.F64_convert_i32_u(X)))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto I
	}
	br = base.I32_trunc_sat_f64_s(H)
aB:
	if br < 0 {
		j = aO
		goto h
	}
	dH = br
aC:
	j = base.F64_convert_i32_u(dH)
h:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto J
	}
	bs = base.I32_trunc_sat_f64_s(j)
H:
	if bs != 0 {
		goto g
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gC
	is = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if is != 9 {
		goto K
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dK = d + base.I32_trunc_sat_f64_u(i5)
	it = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+20)))
	if it != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	iu = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(iu)
aD:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gF
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cs
	if base.I32_wrap_i64(cs) != 1 {
		goto aE
	}
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	I = i6
aF:
	bF = float64(0)
	if base.F64_gt(I, bF)|base.F64_lt(I, bF) != 1 {
		J = bF
		goto i
	}
	if base.F64_eq(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aP = I
		goto aG
	}
	ec = float64(0)
	ed = base.F64_trunc(I)
	if base.F64_eq(ed, ec) != 0 {
		J = ec
		goto i
	}
	aP = ed
aG:
	ee = float64(0)
	if base.F64_le(aP, ee) != 0 {
		J = ee
		goto i
	}
	ef = float64(9.007199254740991e+15)
	if base.F64_gt(aP, ef) != 0 {
		J = ef
		goto i
	}
	J = aP
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = A
	if base.F64_ne(A, float64(0)) != 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_add(J, float64(1))
aI:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gQ
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bt
	if aT != 9 {
		goto b
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+20)))
	if iD != 0 {
		goto b
	}
	if ct&4294967295 != 1 {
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
		goto aJ
	}
	if base.F64_lt(base.F64_div(float64(1), f), float64(0)) != 0 {
		goto b
	}
aJ:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = base.I32_trunc_sat_f64_s(f)
	goto g
M:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(d+a3)+4)))
	if cK&144 != 0 {
		goto aK
	}
	dY = float64(0)
aL:
	ab = base.F64_convert_i32_u(cK & 1)
	S = cJ
	A = dY
	N = 2
	goto d
k:
	Fn1758(m, 42, 38104)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = em
	Fn694(m, b+1776, b+1408)
	a = m.M
	gW = m.ExcPending
	if gW == 0 {
		goto af
	}
a:
	return
ag:
	if !(85 <= uint32(t)) {
		Q = 2
		goto l
	}
	if !(87 <= uint32(t)) {
		Q = 4
		goto l
	}
	if t == 90 {
		goto aM
	}
	cx = 8
aN:
	if t == 89 {
		goto aO
	}
	cy = cx
aP:
	Q = cy
	goto l
aM:
	cx = 4
	goto aN
aO:
	cy = 2
	goto aP
x:
	if base.F64_lt(z, float64(0)) != 0 {
		goto aQ
	}
	cz = 2147483647
aR:
	if base.F64_ne(z, z) != 0 {
		goto aS
	}
	cA = cz
aT:
	a5 = cA
	goto ai
ah:
	if a4*Q+am <= an {
		cB = a4
		goto aj
	}
	h = aK
	goto f
aQ:
	cz = -2147483648
	goto aR
aS:
	cA = 0
	goto aT
y:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aU
	}
	cC = 2147483647
aV:
	if base.F64_ne(h, h) != 0 {
		goto aW
	}
	cD = cC
aX:
	R = cD
	goto w
aU:
	cC = -2147483648
	goto aV
aW:
	cD = 0
	goto aX
al:
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = es
	Fn694(m, b+1776, b+1392)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto am
c:
	bM = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bN
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bN
	Fn832(m, b+1776, b+1280, b+1264)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iJ
	if bO&4294967167 != 67 {
		goto aY
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eM
aZ:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bQ
	Fn619(m, b+1776, b+1232, 103)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dU = float64(0)
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_ne(Z, dU) != 0 {
		goto a0
	}
	ab = Z
	S = l
	A = dU
	N = 2
	goto d
z:
	if cF == 62544 {
		cJ = ap
		goto M
	}
	l = ap
	goto c
m:
	if ap == 0 {
		l = ao
		goto c
	}
	cJ = 1
	goto M
aY:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eO
	Fn694(m, b+1760, b+1248)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto aZ
a0:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eQ
	Fn619(m, b+1776, b+1216, 117)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = aa
	if 1 < uint64(L+-1) {
		goto a1
	}
	dV = float64(0)
	if base.F64_gt(aa, dV)|base.F64_lt(aa, dV) == 1 {
		ab = Z
		S = l
		A = aa
		N = L
		goto d
	}
N:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eU
	Fn619(m, b+1776, b+1184, 118)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iK = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ab = Z
	S = l
	A = iK
	N = eV
	goto d
a1:
	if L == 0 {
		goto N
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eS
	a6 = b + 1200
	aV = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if aV != 1 {
		goto a2
	}
	dW = *(*float64)(unsafe.Add(a, uint32(a6)))
	dX = float64(0)
	aq = base.F64_gt(dW, dX) | base.F64_lt(dW, dX)
p:
	if aq != 0 {
		ab = Z
		S = l
		A = aa
		N = L
		goto d
	}
	goto N
a2:
	bu = *(*float64)(unsafe.Add(a, uint32(a6)))
	if aV&-129 == 67 {
		g9 = 0
		ha = *(*int32)(unsafe.Add(a, _consts[2]))
		hb = *(*int32)(unsafe.Add(a, uint32(ha+base.I32_trunc_sat_f64_u(bu))))
		aq = base.B2i32(hb != g9)
		goto p
	}
	if aV == 4 {
		aq = base.F64_ne(bu, float64(0))
		goto p
	}
	aq = base.B2i32(base.I32_trunc_sat_f64_u(bu) != 0)
	goto p
aK:
	dY = float64(1)
	goto aL
C:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bR
	bS = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bS
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bR
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eZ
	Fn794(m, b+1760, b+1168, b+1152, b+1136)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto B
aq:
	hk = Fn1760(m, cO, 72)
	a = m.M
	u = hk
	goto ar
as:
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fb
	Fn535(m, b+1776, b+1120, b+1104)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto D
at:
	if cR&33 != 0 {
		goto a3
	}
	cV = 0
a4:
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e7
	Fn855(m, b+1776, b+1056, b+1040, 0, cV)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto D
a3:
	cS = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	cT = 0
	if cT < cS {
		goto a5
	}
	cU = cT
a6:
	cV = cU
	goto a4
a5:
	cU = cS
	goto a6
G:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cm
	goto n
E:
	at = d + u
	bb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1 <= bb {
		goto a7
	}
	bp = 0
	P = 195
	bD = float64(0)
a8:
	if bb != 0 {
		goto a9
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gm
	goto A
F:
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bU
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fe
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bU
	Fn789(m, b+1728, b+1008, b+992)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto aw
av:
	if o&4398046511104 != 0 {
		cX = b + 1760
		*(*int64)(unsafe.Add(a, uint32(cX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
ba:
	Fn1758(m, 42, 56280)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	dZ = base.F64_convert_i32_s(R)
	cY = 0
	v = cY
	bc = cY
	O = 195
	bw = float64(0)
bb:
	bx = base.F64_convert_i32_s(v)
	if -1 < v {
		w = v
		goto bc
	}
	if base.F64_gt(bx, float64(0)) != 0 {
		goto bd
	}
	cZ = 0
be:
	w = cZ
bc:
	if 2147483646 < uint32(w) {
		goto O
	}
	if base.F64_ne(bx, base.F64_convert_i32_u(w)) != 0 {
		goto O
	}
	by = float64(0)
	aW = 0
	hu = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(hu) <= uint32(w) {
		q = aW
		B = by
		goto e
	}
	hv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(hv) <= uint32(w) {
		q = aW
		B = by
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(at)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+hw+w<<3)))
	if p == 0 {
		q = aW
		B = by
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto bf
	}
	q = 1
	B = base.F64_reinterpret_i64(p)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fj
	Fn790(m, b+1776, b+784)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if hz != 72 {
		goto P
	}
	iP = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	bd = d + base.I32_trunc_sat_f64_u(iP)
	hA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if hA == 0 {
		goto P
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if hB == 0 {
		goto Q
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+hC)))
	if r == 0 {
		goto Q
	}
	if 18444492273895866367 < uint64(r) {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = r
q:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b0
bh:
	d0 = base.F64_add(iO, float64(-1))
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iQ
	if b2&4294967167 != 67 {
		goto bi
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fn
bj:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fr
	b3 = 4674235035908308992
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b4
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b4
	Fn789(m, b+1776, b+720, b+704)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = d1
	if base.I32_wrap_i64(b5) == 1 {
		C = d1
		goto bk
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fv
	Fn477(m, b+1776, b+688)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	C = iR
bk:
	if base.F64_lt(d0, float64(0)) != 0 {
		goto bl
	}
	D = d0
bm:
	bz = float64(0)
	if base.F64_gt(C, bz)|base.F64_lt(C, bz) != 1 {
		ac = bz
		goto r
	}
	if base.F64_ne(base.F64_abs(C), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bn
	}
	ac = C
r:
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c2<<1)+uint32(_consts[4]))))
	be = c2 * 12
	au = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	hH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[6])))
	if uint32(hH) <= uint32(au) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5]))) = au + c3
	hI = *(*int32)(unsafe.Add(a, _consts[7]))
	hJ = 72
	*(*uint8)(unsafe.Add(a, uint32(hI+int32(uint32(au)>>4)))) = uint8(hJ)
	x = au
bp:
	hL = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[2]))
	av = c4 + x
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = hL
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 4
	c5 = x + 16
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	base.MemoryFill(m, c4+c5, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(x)
	d4 = float64(0)
	if base.F64_lt(ac, d4) != 0 {
		goto bq
	}
	bA = ac
br:
	if base.F64_ge(D, float64(1)) == 0 {
		goto bs
	}
	aw = 1
bt:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fx
	Fn1055(m, b+1776, b+672, aw)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if base.I32_wrap_i64(af) != 0 {
		goto bu
	}
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		aX = af
		d5 = bB
		goto bv
	}
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = af
	if af&4294967167 != 67 {
		goto bw
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fz
bx:
	iS = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	aX = fC
	d5 = iS
bv:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aX
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fD
	Fn1842(m, b+1776, x, b+640)
	a = m.M
	c6 = aw + 1
	if c6 < aw {
		goto by
	}
	bf = c6
bz:
	if base.F64_ge(D, base.F64_convert_i32_s(bf)) != 0 {
		aw = bf
		goto bt
	}
bs:
	if base.F64_gt(bA, dZ) != 0 {
		goto bA
	}
	e = bA
bB:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b6
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fF
	b7 = 4674243832001331200
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b6
	Fn789(m, b+1568, b+624, b+608)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if aU != 6 {
		goto bC
	}
	E = base.F64_add(D, float64(4))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto R
	}
	bg = base.I32_trunc_sat_f64_s(E)
bD:
	bh = 0
	if bh < bg {
		goto bE
	}
	ax = bh
bF:
	c9 = 4
	if c9 < ax {
		goto bG
	}
	ay = c9
bH:
	if 16777217 <= ax {
		goto bI
	}
	az = ay << 3
	da = az + 16
	if uint32(da) < 8193 {
		goto bJ
	}
	hP = Fn1760(m, da, 72)
	a = m.M
	g = hP
S:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = de + g
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ay
	df = g + 16
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(aB))) = bh
	if az == dd {
		goto bK
	}
	base.MemoryFill(m, de+df, int32(0), az)
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(g)
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fH
	Fn1842(m, b+1776, g, b+592)
	a = m.M
	if base.F64_gt(D, float64(0)) == 0 {
		goto bL
	}
	bj = d + x
	T = 0
	aL = float64(0)
bM:
	if -1 < T {
		y = T
		goto bN
	}
	if base.F64_gt(aL, float64(0)) != 0 {
		goto bO
	}
	dg = 0
bP:
	y = dg
bN:
	if 2147483646 < uint32(y) {
		goto T
	}
	if base.F64_ne(aL, base.F64_convert_i32_u(y)) != 0 {
		goto T
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(hU) <= uint32(y) {
		goto s
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if uint32(hV) <= uint32(y) {
		goto s
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+hW+y<<3)))
	if s == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(s) {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = s
t:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fM
bR:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fO
	Fn1842(m, b+1776, g, b+544)
	a = m.M
	di = T + 1
	if di < T {
		goto bS
	}
	bk = di
bT:
	d6 = base.F64_convert_i32_s(bk)
	if base.F64_gt(D, d6) != 0 {
		T = bk
		aL = d6
		goto bM
	}
bL:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = e
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ca
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fP
	dj = b + 1776
	Fn1842(m, dj, g, b+528)
	a = m.M
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fR
	Fn1842(m, dj, g, b+512)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if hY != 0 {
		goto bU
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(iT) == 0 {
		goto bV
	}
bU:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fT
	Fn1842(m, b+1776, g, b+496)
	a = m.M
bV:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fX
	Fn1703(m, b+1776, b+480, b+464, b+448, b+432)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iU
	if cb&4294967167 != 67 {
		goto bW
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fZ
bX:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	aY = f2
	d7 = iV
bY:
	bC = base.F64_convert_i32_s(bc)
	if base.F64_ge(e, bC) == 0 {
		aF = bc
		ai = O
		aN = bw
		goto U
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto V
	}
	dp = base.I32_trunc_sat_f64_s(e)
bZ:
	iY = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iY))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 0
	d8 = base.F64_convert_i32_s(dp)
	if t != 195 {
		goto b0
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d8
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cc
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ag
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gg
	Fn1001(m, b+1728, b+272, b+256, b+240)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
b1:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = O
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ce
	dq = b + 1760
	Fn1843(m, dq, b+224, b+208)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aY
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gk
	Fn1843(m, dq, b+192, b+176)
	a = m.M
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aC = d + base.I32_trunc_sat_f64_u(iZ)
	dr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dr != -1 {
		bn = dr
		goto W
	}
	aM = float64(0)
	h5 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d+(h5-aD)+-4)))
	if aE < 0 {
		i = aM
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if 83 <= U {
		goto b2
	}
	V = 1
u:
	bl = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if -1 < bl {
		goto b3
	}
	if aE < aD {
		i = aM
		goto j
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aE-aD), base.F64_convert_i32_u(V)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto X
	}
	bm = base.I32_trunc_sat_f64_s(F)
b4:
	if bm < 0 {
		i = aM
		goto j
	}
	dw = bm
b5:
	i = base.F64_convert_i32_u(dw)
j:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	bn = base.I32_trunc_sat_f64_s(i)
W:
	G = base.F64_add(e, base.F64_convert_i32_s(bn))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto Z
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto Z
	}
	aF = base.I32_trunc_sat_f64_s(G)
	ai = ch
	aN = d9
U:
	dB = v + 1
	if dB < v {
		goto b6
	}
	bo = dB
b7:
	if bo < bb {
		v = bo
		bc = aF
		O = ai
		bw = aN
		goto bb
	}
	bp = aF
	P = ai
	bD = aN
	goto a8
bd:
	cZ = -1
	goto be
aa:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	q = fi
	B = iN
	goto e
O:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bx
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bW
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bW
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fh
	Fn789(m, b+1776, b+816, b+800)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto aa
bf:
	if p&4398046511104 != 0 {
		c0 = b + 1776
		*(*int64)(unsafe.Add(a, uint32(c0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto aa
	}
	q = int64(uint64(p)>>43) & 255
	B = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
Q:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bZ
	goto q
P:
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bX
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fl
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bX
	Fn789(m, b+1744, b+768, b+752)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto bh
bg:
	if r&4398046511104 != 0 {
		c1 = b + 1760
		*(*int64)(unsafe.Add(a, uint32(c1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto q
bi:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fp
	Fn694(m, b+1760, b+736)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	goto bj
bl:
	D = float64(0)
	goto bm
bn:
	d2 = float64(0)
	d3 = base.F64_trunc(C)
	if base.F64_eq(d3, d2) != 0 {
		ac = d2
		goto r
	}
	ac = d3
	goto r
bo:
	hK = Fn1760(m, c3, 72)
	a = m.M
	x = hK
	goto bp
bq:
	bA = d4
	goto br
bw:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fB
	Fn694(m, b+1760, b+656)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto bx
by:
	bf = 2147483647
	goto bz
bA:
	e = dZ
	goto bB
bC:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if h1 != 7 {
		goto b8
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(iW) == 0 {
		goto ba
	}
b8:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto ab
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto ab
	}
	dm = base.I32_trunc_sat_f64_s(e)
b9:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gc
	Fn766(m, b+1776, b+400, b+384, dm, b+368, b+352, b+336)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iX = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aY = gd
	d7 = iX
	goto bY
R:
	if base.F64_lt(E, float64(0)) != 0 {
		goto ca
	}
	c7 = 2147483647
cb:
	if base.F64_ne(E, E) != 0 {
		goto cc
	}
	c8 = c7
cd:
	bg = c8
	goto bD
ca:
	c7 = -2147483648
	goto cb
cc:
	c8 = 0
	goto cd
bE:
	ax = bg
	goto bF
bG:
	ay = ax
	goto bH
bI:
	Fn1827(m, base.I64_extend_i32_u(ay))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+23)>>3))+uint32(_consts[83]))))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(db<<1)+uint32(_consts[4]))))
	bi = db * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[5])))
	hQ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[6])))
	if !(uint32(hQ) <= uint32(aA)) {
		*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[5]))) = aA + dc
		hR = *(*int32)(unsafe.Add(a, _consts[7]))
		hS = 72
		*(*uint8)(unsafe.Add(a, uint32(hR+int32(uint32(aA)>>4)))) = uint8(hS)
		g = aA
		goto S
	}
	hT = Fn1760(m, dc, 72)
	a = m.M
	g = hT
	goto S
bO:
	dg = -1
	goto bP
s:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b9
	goto t
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aL
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b8
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b8
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fK
	Fn789(m, b+1664, b+576, b+560)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto bR
bQ:
	if s&4398046511104 != 0 {
		dh = b + 1776
		*(*int64)(unsafe.Add(a, uint32(dh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto t
bS:
	bk = 2147483647
	goto bT
bW:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f1
	Fn694(m, b+1760, b+416)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto bX
ab:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ce
	}
	dk = 2147483647
cf:
	if base.F64_ne(e, e) != 0 {
		goto cg
	}
	dl = dk
ch:
	dm = dl
	goto b9
ce:
	dk = -2147483648
	goto cf
cg:
	dl = 0
	goto ch
V:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ci
	}
	dn = 2147483647
cj:
	if base.F64_ne(e, e) != 0 {
		goto ck
	}
	do = dn
cl:
	dp = do
	goto bZ
ci:
	dn = -2147483648
	goto cj
ck:
	do = 0
	goto cl
b0:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d8
	cd = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cd
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ah
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gj
	Fn634(m, b+1728, b+320, b+304, b+288)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto b1
b2:
	if !(85 <= uint32(U)) {
		V = 2
		goto u
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto u
	}
	if U == 90 {
		goto cm
	}
	ds = 8
cn:
	if U == 89 {
		goto co
	}
	dt = ds
cp:
	V = dt
	goto u
cm:
	ds = 4
	goto cn
co:
	dt = 2
	goto cp
X:
	if base.F64_lt(F, float64(0)) != 0 {
		goto cq
	}
	du = 2147483647
cr:
	if base.F64_ne(F, F) != 0 {
		goto cs
	}
	dv = du
ct:
	bm = dv
	goto b4
b3:
	if bl*V+aD <= aE {
		dw = bl
		goto b5
	}
	i = aM
	goto j
cq:
	du = -2147483648
	goto cr
cs:
	dv = 0
	goto ct
Y:
	if base.F64_lt(i, float64(0)) != 0 {
		goto cu
	}
	dx = 2147483647
cv:
	if base.F64_ne(i, i) != 0 {
		goto cw
	}
	dy = dx
cx:
	bn = dy
	goto W
cu:
	dx = -2147483648
	goto cv
cw:
	dy = 0
	goto cx
Z:
	if base.F64_lt(G, float64(0)) != 0 {
		goto cy
	}
	dz = 2147483647
cz:
	if base.F64_ne(G, G) != 0 {
		goto cA
	}
	dA = dz
cB:
	aF = dA
	ai = ch
	aN = d9
	goto U
cy:
	dz = -2147483648
	goto cz
cA:
	dA = 0
	goto cB
b6:
	bo = 2147483647
	goto b7
a9:
	if R <= bp {
		a1 = P
		bE = bD
		goto cC
	}
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(i0))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 0
	ea = base.F64_convert_i32_s(R)
	eb = base.F64_convert_i32_s(bp)
	if t != 195 {
		goto cD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = eb
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = ea
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ci
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aj
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gq
	Fn1001(m, b+1728, b+112, b+96, b+80)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
cE:
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ck
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = i1
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gu
	Fn1843(m, b+1744, b+64, b+48)
	a = m.M
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	a1 = gv
	bE = i2
cC:
	if a1&-129 != 67 {
		goto ac
	}
	n = base.I32_trunc_sat_f64_u(bE)
	h8 = *(*int32)(unsafe.Add(a, _consts[19]))
	if h8 != n {
		goto cF
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = h9
cF:
	ia = *(*int32)(unsafe.Add(a, _consts[21]))
	if ia != n {
		goto cG
	}
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = ib
cG:
	ic = *(*int32)(unsafe.Add(a, _consts[23]))
	if ic != n {
		goto cH
	}
	id = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = id
cH:
	ie = *(*int32)(unsafe.Add(a, _consts[25]))
	if ie != n {
		goto cI
	}
	ig = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ig
cI:
	ih = *(*int32)(unsafe.Add(a, _consts[27]))
	if ih != n {
		goto cJ
	}
	ii = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = ii
cJ:
	ij = *(*int32)(unsafe.Add(a, _consts[29]))
	if ij != n {
		goto cK
	}
	ik = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = ik
cK:
	il = *(*int32)(unsafe.Add(a, _consts[31]))
	if il != n {
		goto cL
	}
	im = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = im
cL:
	in = *(*int32)(unsafe.Add(a, _consts[33]))
	if in != n {
		goto ac
	}
	io = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = io
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*float64)(unsafe.Add(a, uint32(l0))) = bE
	goto A
cD:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = eb
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = ea
	cj = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ak
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gt
	Fn634(m, b+1728, b+160, b+144, b+128)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto cE
ax:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gz
	Fn694(m, b+1760, b+976)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto ay
az:
	if !(85 <= uint32(W)) {
		X = 2
		goto o
	}
	if !(87 <= uint32(W)) {
		X = 4
		goto o
	}
	if W == 90 {
		goto cM
	}
	dD = 8
cN:
	if W == 89 {
		goto cO
	}
	dE = dD
cP:
	X = dE
	goto o
cM:
	dD = 4
	goto cN
cO:
	dE = 2
	goto cP
I:
	if base.F64_lt(H, float64(0)) != 0 {
		goto cQ
	}
	dF = 2147483647
cR:
	if base.F64_ne(H, H) != 0 {
		goto cS
	}
	dG = dF
cT:
	br = dG
	goto aB
aA:
	if bq*X+aH <= aI {
		dH = bq
		goto aC
	}
	j = aO
	goto h
cQ:
	dF = -2147483648
	goto cR
cS:
	dG = 0
	goto cT
J:
	if base.F64_lt(j, float64(0)) != 0 {
		goto cU
	}
	dI = 2147483647
cV:
	if base.F64_ne(j, j) != 0 {
		goto cW
	}
	dJ = dI
cX:
	bs = dJ
	goto H
cU:
	dI = -2147483648
	goto cV
cW:
	dJ = 0
	goto cX
K:
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cq
	cr = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cr
	gD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cq
	Fn789(m, b+1760, b+960, b+944)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto aD
aE:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gH
	Fn477(m, b+1776, b+928)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	I = i7
	goto aF
aH:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gN
	dL = b + 1744
	aJ = b + 912
	ix = m.G0
	Y = ix - 16
	m.G0 = Y
	aQ = *(*float64)(unsafe.Add(a, uint32(b+896)))
	K = base.F64_add(aQ, float64(1))
	i8 = *(*float64)(unsafe.Add(a, uint32(b+880)))
	if base.F64_eq(i8, float64(0)) != 0 {
		aS = K
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, _consts[2]))
	i9 = *(*float64)(unsafe.Add(a, uint32(aJ)))
	dN = base.I32_trunc_sat_f64_u(i9)
	dO = *(*int32)(unsafe.Add(a, uint32(dM+dN)))
	if dO != -1 {
		dP = dO
		goto cY
	}
	gO = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = gP
	iy = Fn580(m, Y)
	a = m.M
	dP = iy
cY:
	if base.F64_ge(K, base.F64_convert_i32_s(dP)) != 0 {
		aS = K
		goto v
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if iz != 67 {
		aS = K
		goto v
	}
	aR = base.F64_add(base.F64_add(aQ, aQ), base.F64_convert_i32_u(dN))
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	dQ = base.I32_trunc_sat_f64_s(aR)
cZ:
	dR = dM + dQ
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(dR)+6)))
	if uint32((iB+8192)&65535) < 64512 {
		goto c0
	}
	eg = base.F64_add(aQ, float64(2))
c1:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(dR)+4)))
	if iC&64512 != 55296 {
		goto c2
	}
	eh = eg
c3:
	aS = eh
v:
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(dL))) = aS
	m.G0 = Y + 16
	goto aI
ad:
	iA = Fn1747(m, aR)
	a = m.M
	dQ = iA
	goto cZ
c0:
	eg = K
	goto c1
c2:
	eh = K
	goto c3
b:
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cu
	cv = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cv
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cu
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gU
	Fn794(m, b+1760, b+864, b+848, b+832)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto g
L:
	if base.F64_lt(f, float64(0)) != 0 {
		goto c4
	}
	dS = 2147483647
c5:
	if base.F64_ne(f, f) != 0 {
		goto c6
	}
	dT = dS
c7:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = dT
	goto g
c4:
	dS = -2147483648
	goto c5
c6:
	dT = 0
	goto c7
}
func Fn1063(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, T, aE, aF, aG, aH, aI, aJ, s, U, z, V, v, A, aK, aL int32
	var aM, aN, aO, aP, t, W, B, X, w, Y, aQ, e, aR, Z, aS, aT int32
	var aU, aV, aW, aX, aa, ab, ac, ad, x, C, D, E, aY, aZ, i, ae int32
	var F, af, ag, ah, a0, h, a1, a2, c, a3, a4, j, ai, G, aj, H int32
	var ak, a5, a6, k, al, I, am, a7, a8, l, an, J, ao, a9, ba, n int32
	var ap, K, bb, L, u, f, bc, bd, aq, y, be, bf, bg, bh, bi, bj int32
	var bk, ar, as, N, at, bl, bm, o, au, O, P, av, bn, bo, p, aw int32
	var Q, ax, bp, bq, q, ay, R, az, br, bs, r, aA, S, aB, aC, aD int32
	var d int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, g, bF, bG, bH float64
	_, _, _, _, _, _, _, _, _ = aE, aH, aK, aN, aS, aV, a1, bf, bi
	b = *(*int32)(unsafe.Add(a, _consts[84]))
	if l0 != 120 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, _consts[85]))
	if T <= b {
		z = -1
		goto d
	}
	bt = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(bt, float64(0)) != 0 {
		goto s
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = *(*float64)(unsafe.Add(a, _consts[87]))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(bu)+b<<1)+4)))
	s = aG
t:
	U = s + -48
	if uint32(U) < 10 {
		v = U
		goto e
	}
	if 5 < uint32(s+-97) {
		z = s
		goto d
	}
	v = s + -87
e:
	A = b + 1
	if T <= A {
		B = -1
		goto f
	}
	bw = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto u
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	bx = *(*float64)(unsafe.Add(a, _consts[87]))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL+base.I32_trunc_sat_f64_u(bx)+A<<1)+4)))
	t = aM
v:
	W = t + -48
	if uint32(W) < 10 {
		w = W
		goto g
	}
	if 5 < uint32(t+-97) {
		B = t
		goto f
	}
	w = t + -87
g:
	Y = -1
	if v < 0 {
		d = Y
		goto a
	}
	if w < 0 {
		d = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = b + 2
	return w + v<<4
a:
	return d
r:
	aQ = 0
	e = *(*int32)(unsafe.Add(a, _consts[85]))
	aR = *(*int32)(unsafe.Add(a, _consts[88]))
	Z = aR & 144
	if Z == aQ {
		goto c
	}
	if e <= b {
		goto c
	}
	bz = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto w
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	bA = *(*float64)(unsafe.Add(a, _consts[87]))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT+base.I32_trunc_sat_f64_u(bA)+b<<1)+4)))
	aa = aU
x:
	if aa != 123 {
		goto c
	}
	if b+1 < e {
		goto y
	}
	return -1
d:
	if uint32(z+-65) < 6 {
		goto z
	}
	V = -1
A:
	v = V
	goto e
s:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = *(*float64)(unsafe.Add(a, _consts[87]))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(bv)+b)+4)))
	s = aJ
	goto t
z:
	V = z + -55
	goto A
f:
	if uint32(B+-65) < 6 {
		goto B
	}
	X = -1
C:
	w = X
	goto g
u:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	by = *(*float64)(unsafe.Add(a, _consts[87]))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(by)+A)+4)))
	t = aP
	goto v
B:
	X = B + -55
	goto C
c:
	h = -1
	if e <= b {
		d = h
		goto a
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	bE = *(*float64)(unsafe.Add(a, _consts[87]))
	c = a2 + base.I32_trunc_sat_f64_u(bE)
	g = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(g, float64(0)) != 0 {
		goto D
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+b<<1)+4)))
	j = a3
E:
	ai = j + -48
	if uint32(ai) < 10 {
		G = ai
		goto h
	}
	if 5 < uint32(j+-97) {
		goto F
	}
	G = j + -87
h:
	if e < b {
		goto G
	}
	aj = e
H:
	H = aj - b
	if H == 1 {
		d = h
		goto a
	}
	ak = b + 1
	if base.F64_ne(g, float64(0)) != 0 {
		goto I
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ak)+4)))
	k = a5
J:
	al = k + -48
	if uint32(al) < 10 {
		I = al
		goto i
	}
	if uint32(k+-97) < 6 {
		goto K
	}
	if uint32(k+-71) < 4294967290 {
		d = h
		goto a
	}
	I = k + -55
i:
	if H == 2 {
		d = h
		goto a
	}
	am = b + 2
	if base.F64_ne(g, float64(0)) != 0 {
		goto L
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+am)+4)))
	l = a7
M:
	an = l + -48
	if uint32(an) < 10 {
		J = an
		goto j
	}
	if uint32(l+-97) < 6 {
		goto N
	}
	if uint32(l+-71) < 4294967290 {
		d = h
		goto a
	}
	J = l + -55
j:
	if H == 3 {
		d = h
		goto a
	}
	ao = b + 3
	if base.F64_ne(g, float64(0)) != 0 {
		goto O
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ao)+4)))
	n = a9
P:
	ap = n + -48
	if uint32(ap) < 10 {
		K = ap
		goto k
	}
	if uint32(n+-97) < 6 {
		goto Q
	}
	if uint32(n+-71) < 4294967290 {
		d = h
		goto a
	}
	K = n + -55
k:
	bb = 0
	L = 4
	u = b + L
	*(*int32)(unsafe.Add(a, _consts[84])) = u
	f = K + (J+(G<<8+I<<(uint(L)%32)))<<(uint(L)%32)
	if Z == bb {
		d = f
		goto a
	}
	if f&-1024 != 55296 {
		d = f
		goto a
	}
	if e <= u {
		d = f
		goto a
	}
	if base.F64_eq(g, float64(0)) != 0 {
		goto R
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+u<<1)+4)))
	aq = bc
S:
	if aq != 92 {
		d = f
		goto a
	}
	y = b + 5
	if e <= y {
		d = f
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[85]))
	if be <= y {
		ar = -1
		goto l
	}
	bF = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(bF, float64(0)) != 0 {
		goto T
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	bG = *(*float64)(unsafe.Add(a, _consts[87]))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+base.I32_trunc_sat_f64_u(bG)+y<<1)+4)))
	as = bh
U:
	if as != 117 {
		d = f
		goto a
	}
	N = b + 6
	*(*int32)(unsafe.Add(a, _consts[84])) = N
	at = e + -6
	if at == b {
		goto b
	}
	if base.F64_eq(g, float64(0)) != 0 {
		goto V
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+N<<1)+4)))
	o = bl
W:
	au = o + -48
	if uint32(au) < 10 {
		O = au
		goto m
	}
	if 5 < uint32(o+-97) {
		goto X
	}
	O = o + -87
m:
	P = at - b
	if P == 1 {
		goto b
	}
	av = b + 7
	if base.F64_ne(g, float64(0)) != 0 {
		goto Y
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+av)+4)))
	p = bn
Z:
	aw = p + -48
	if uint32(aw) < 10 {
		Q = aw
		goto n
	}
	if uint32(p+-97) < 6 {
		goto aa
	}
	if uint32(p+-71) < 4294967290 {
		goto b
	}
	Q = p + -55
n:
	if P == 2 {
		goto b
	}
	ax = b + 8
	if base.F64_ne(g, float64(0)) != 0 {
		goto ab
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax)+4)))
	q = bp
ac:
	ay = q + -48
	if uint32(ay) < 10 {
		R = ay
		goto o
	}
	if uint32(q+-97) < 6 {
		goto ad
	}
	if uint32(q+-71) < 4294967290 {
		goto b
	}
	R = q + -55
o:
	if P == 3 {
		goto b
	}
	az = b + 9
	if base.F64_ne(g, float64(0)) != 0 {
		goto ae
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+az)+4)))
	r = br
af:
	aA = r + -48
	if uint32(aA) < 10 {
		S = aA
		goto p
	}
	if uint32(r+-97) < 6 {
		goto ag
	}
	if uint32(r+-71) < 4294967290 {
		goto b
	}
	S = r + -55
p:
	aB = 4
	aC = S + (R+(O<<8+Q<<(uint(aB)%32)))<<(uint(aB)%32)
	if uint32(aC+-57344) < 4294966272 {
		goto b
	}
	aD = 10
	*(*int32)(unsafe.Add(a, _consts[84])) = b + aD
	return f<<(uint(aD)%32) + aC + -56613888
w:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	bB = *(*float64)(unsafe.Add(a, _consts[87]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(bB)+b)+4)))
	aa = aX
	goto x
y:
	ab = 0
	bC = *(*float64)(unsafe.Add(a, _consts[87]))
	ac = base.I32_trunc_sat_f64_u(bC)
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	bD = *(*float64)(unsafe.Add(a, _consts[86]))
	x = ab
	C = ac + b<<1 + ad + 6
	D = ab
	E = -2 - b
ah:
	if base.F64_eq(bD, float64(0)) != 0 {
		goto ai
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	i = aY
aj:
	if i == 125 {
		goto ak
	}
	ae = i + -48
	if uint32(ae) < 10 {
		F = ae
		goto q
	}
	if 5 < uint32(i+-97) {
		goto al
	}
	F = i + -87
q:
	af = F + D<<4
	if af <= 1114111 {
		goto am
	}
	return -1
an:
	return -1
ak:
	if x != 0 {
		goto ao
	}
	return -1
ai:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac+b+ad+5+x))))
	i = aZ
	goto aj
al:
	if uint32(i+-71) < 4294967290 {
		goto an
	}
	F = i + -55
	goto q
am:
	ag = -1
	ah = x + 1
	if e+(b^-1) != ah {
		x = ah
		C = C + 2
		D = af
		E = E + ag
		goto ah
	}
	d = ag
	goto a
ao:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = a0 - E
	return D
D:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+b)+4)))
	j = a4
	goto E
F:
	if uint32(j+-71) < 4294967290 {
		d = h
		goto a
	}
	G = j + -55
	goto h
G:
	aj = b
	goto H
I:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak<<1)+4)))
	k = a6
	goto J
K:
	I = k + -87
	goto i
L:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+am<<1)+4)))
	l = a8
	goto M
N:
	J = l + -87
	goto j
O:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao<<1)+4)))
	n = ba
	goto P
Q:
	K = n + -87
	goto k
R:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+u)+4)))
	aq = bd
	goto S
l:
	as = ar
	goto U
T:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	bH = *(*float64)(unsafe.Add(a, _consts[87]))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(bH)+y)+4)))
	ar = bk
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[84])) = u
	d = f
	goto a
V:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+N)+4)))
	o = bm
	goto W
X:
	if uint32(o+-71) < 4294967290 {
		goto b
	}
	O = o + -55
	goto m
Y:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+av<<1)+4)))
	p = bo
	goto Z
aa:
	Q = p + -87
	goto n
ab:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+ax<<1)+4)))
	q = bq
	goto ac
ad:
	R = q + -87
	goto o
ae:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+az<<1)+4)))
	r = bs
	goto af
ag:
	S = r + -87
	goto p
}

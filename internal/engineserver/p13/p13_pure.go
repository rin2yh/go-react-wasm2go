package p13

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p12"
	"math"
	"unsafe"
)

func Fn130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, fP, b, A, cl, d, c, e, n, o, af, fQ, fR, fS, cm, cn int32
	var fT, fU, co, a1, a2, ak, cp, fV, fW, cq, fX, cr, fY, cs, ct, cu int32
	var s, u, a3, a4, fZ, f0, f1, ay, y, f2, cv, cw, f3, cx, f4, cy int32
	var cz, f5, cA, B, cB, f6, cC, cD, a5, az, f7, f8, f9, ga, aA, gb int32
	var gc, aB, cE, cF, cG, aC, gd, ge, cH, gf, gg, J, gh, al, a6, cI int32
	var a7, gi, gj, gk, a8, a9, ba, gl, gm, cJ, cK, gn, gp, gq, gr, cL int32
	var cM, cN, bb, gs, bc, bd, gt, gu, gv, gw, gx, gy, am, be, gz, gA int32
	var gB, aD, gC, cO, cP, gD, gE, cQ, bf, bg, an, cR, gF, gG, cS, gH int32
	var cT, gI, cU, cV, ag, K, ah, L, N, cW, cX, cY, bh, aE, gJ, gK int32
	var gL, gM, ao, gN, cZ, aF, c0, gO, gP, gQ, c1, c2, bi, aG, gR, gS int32
	var gT, gU, ap, gV, c3, aH, c4, gW, gX, c5, c6, gY, gZ, c7, bj, bk int32
	var aq, c8, g0, g1, c9, g2, da, g3, db, dc, C, O, P, Q, R, dd int32
	var bl, g4, g5, g6, aI, g7, g8, g9, ha, bm, hb, hc, hd, aJ, bn, he int32
	var hf, hg, aK, hh, hi, de, df, bo, aL, hj, hk, hl, hm, ai, dg, hn int32
	var aM, ho, hp, hq, bp, bq, br, hr, hs, bs, ht, hu, dh, bt, bu, ar int32
	var di, hv, hw, dj, hx, dk, hy, dl, dm, k, i, l, g, j, bv, hz int32
	var hA, hB, dn, do, hC, dp, dq, hD, dr, ds, bw, aN, hE, hF, hG, hH int32
	var aO, hI, hJ, aP, dt, du, dv, as, hK, hL, dw, hM, hN, S, hO, at int32
	var bx, dx, by, hP, hQ, hR, bz, bA, bB, hS, hT, dy, dz, hU, hV, au int32
	var bC, hW, w, dA, hX, dB, bD, hY, hZ, h0, h1, h2, h3, bE, h4, h5 int32
	var h6, aQ, h7, h8, h9, dC, ia, dD, dE, bF, aR, ib, ic, id, ie, aS int32
	var ig, ih, aT, dF, dG, dH, ii, ij, ik, il, im, bG, in, io, ip, aU int32
	var iq, ir, is, it, iu, iv, iw, dI, dJ, ix, iy, dK, bH, bI, av, dL int32
	var iz, iA, dM, iB, dN, iC, dO, dP, r, v, dQ, iD, iE, iF, iG, iH int32
	var bJ, iI, iJ, iK, aV, iL, dR, aj, iM, iN, q, dS, bK, iO, iP, iQ int32
	var dT, dU, dV, dW, bL, iR, bM, bN, iS, iT, aw, bO, iU, iV, iW, aW int32
	var iX, dX, iY, dY, iZ, dZ, i0, i1, i2, i3, V, W, X, Y, Z, i4 int32
	var i5, D, E, F, G, H, i6, i7, T, i8, ax, bP, d0, bQ, i9, ja int32
	var jb, bR, bS, bT, jc, jd, d1, d2, je, bU, bV, bW, jf, d3, d4, bX int32
	var d5, d6, jg, bY, jh, ji, jj, jk, jl, jm int32
	var p, x, bZ, d7, d8, d9, b0, jn, ea, jo, jp, eb, ec, b1, aa, jq float64
	var U, ed, ee, ef, eg, b2, eh, ei, ej, ek, b3, el, em, en, eo, b4 float64
	var jr, js, h, jt, ju, ep, jv, jw, jx, jy, jz, eq, er, es, et, b5 float64
	var eu, ev, ew, ex, b6, jA, jB, jC, t, jD, ey, ez, eA, eB, b7, jE float64
	var jF, jG, eC, eD, eE, eF, eG, eH, b8, jH, ab, I, jI, jJ float64
	var f, jK, jL, b9, eI, eJ, eK, jM, eL, eM, jN, eN, jO, jP, jQ, eO int64
	var eP, jR, jS, jT, jU, eQ, eR, eS, eT, eU, ca, aX, jV, jW, jX, jY int64
	var eV, eW, jZ, eX, j0, j1, j2, j3, j4, j5, j6, eY, j7, j8, cb, eZ int64
	var e0, j9, ka, e1, e2, kb, kc, e3, e4, kd, cc, ke, kf, cd, e5, kg int64
	var kh, ce, ki, kj, kk, kl, km, e6, e7, kn, ko, e8, e9, kp, kq, kr int64
	var ks, kt, ku, kv, kw, aY, kx, ky, kz, kA, fa, fb, kB, fc, fd, kC int64
	var kD, kE, kF, fe, kG, ff, fg, fh, fi, kH, fj, kI, kJ, kK, fk, fl int64
	var kL, kM, kN, kO, fm, fn, kP, fo, ac, fp, fq, fr, fs, kQ, kR, cf int64
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, ft, fu, k2, k3, cg, k4 int64
	var k5, k6, ch, fv, k7, fw, fx, k8, k9, la, lb, lc, ld, fy, le, fz int64
	var fA, lf, lg, lh, li, lj, lk, z, ll, lm, fB, fC, fD, aZ, ln, a0 int64
	var fE, lo, lp, ci, lq, lr, ls, lt, fF, ad, fG, fH, lu, lv, lw, lx int64
	var ly, fI, lz, lA, lB, lC, fJ, lD, cj, lE, lF, lG, ck, fK, lH, lI int64
	var lJ, lK, fL, fM, lL, lM, lN, lO, lP, lQ, fN, fO, lR, lS, lT, lU int64
	var lV, lW, lX, lY, lZ, l4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fS, fU, fV, gC, gE, gF, gX, gZ, g0, g9, hs, hu, hv, h8, il, iw
	_, _, _, _ = iy, iz, iF, i4
	ae = 0
	fP = m.G0
	b = fP - 4320
	m.G0 = b
	A = b + 2184
	cl = -1
	d = ae
	c = ae
	e = ae
	n = ae
	o = ae
	p = float64(0)
	af = ae
V:
	switch cl + -1 {
	case 0:
		cu = af
		goto y
	case 1:
		ag = d
		K = c
		ah = e
		L = n
		N = o
		aa = p
		cW = af
		goto z
	case 2:
		C = d
		O = c
		P = e
		Q = n
		R = o
		U = p
		dd = af
		goto A
	case 3:
		k = d
		i = c
		l = e
		g = n
		j = o
		h = p
		bv = af
		goto B
	case 4:
		r = n
		v = o
		t = p
		dQ = af
		goto C
	default:
	}
	if 33030144 <= uint32(b+2208) {
		goto D
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fQ-(b+2208)) < 131073 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	Fn390(m, b+2208)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
D:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f
	fS = 0
	cm = *(*int32)(unsafe.Add(a, _consts[7]))
	cn = cm + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f
	fT = *(*int32)(unsafe.Add(a, _consts[8]))
	if cm < fT {
		cr = cn
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	fU = 0
	co = *(*int32)(unsafe.Add(a, _consts[7]))
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	if co <= a1 {
		cp = a1
		goto W
	}
	a2 = a1
X:
	if a2 != 0 {
		goto Y
	}
	ak = 8
Z:
	if ak < co {
		a2 = ak
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ak
	cp = ak
W:
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[9]))
	cq = Fn386(m, fW, cp*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = cq
	if cq != 0 {
		goto aa
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 4320
	return
ab:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l4
	goto e
a:
	jf = int32(m.ExcTag)
	lY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if jf == 0 {
		goto ac
	}
	m.ExcPending = 1
ad:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	i6 = 0
	i7 = m.G0
	T = i7 - 32
	m.G0 = T
	i8 = *(*int32)(unsafe.Add(a, _consts[10]))
	ax = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[11])))
	bP = Fn1828(m, ax, ax)
	a = m.M
	d0 = ax << 3
	if d0 == i6 {
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	i9 = *(*int32)(unsafe.Add(a, uint32(bQ+bP)+4))
	base.MemoryCopy(m, bQ+i9, bQ+97528, d0)
ae:
	if ax < 1 {
		goto af
	}
	ja = 0
	jb = *(*int32)(unsafe.Add(a, _consts[10]))
	bR = 97528
	bS = ja
	bT = jb
ag:
	fN = *(*int64)(unsafe.Add(a, uint32(bT+bR)))
	if fN&-8796093022208 != -1618481116086272 {
		d1 = bT
		goto ah
	}
	jc = Fn1837(m, base.I32_wrap_i64(fN))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(T)+16)) = base.F64_convert_i32_u(jc)
	fO = 72
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = fO
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = fO
	lR = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(T))) = lR
	Fn1834(m, bP, bS, T)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, _consts[10]))
	d1 = jd
ah:
	d2 = bS + 1
	if ax != d2 {
		bR = bR + 8
		bS = d2
		bT = d1
		goto ag
	}
af:
	m.G0 = T + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(bP)
	je = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if je == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lV
	bU = b + 96
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV < 6 {
		goto F
	}
	if bV&2147483519 == 67 {
		goto F
	}
	jI = *(*float64)(unsafe.Add(a, uint32(bU)))
	if base.B2i32(bV != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jI) != 0) != 0 {
		bW = bU
		goto ai
	}
F:
	bW = b + 80
ai:
	lW = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lX
	goto e
c:
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = i5 + -1
	D = V
	E = W
	F = X
	G = Y
	H = Z
	I = ab
	goto b
C:
	if dQ != 0 {
		goto aj
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	Fn471(m, b+1416, b+64, b+48, b+32, b+16)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b))) = lm
	Fn1756(m, b)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto d
k:
	iw = 0
	dI = *(*int32)(unsafe.Add(a, _consts[7]))
	dJ = dI + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = dJ
	ix = *(*int32)(unsafe.Add(a, _consts[8]))
	if dI < ix {
		dN = dJ
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	iy = 0
	dK = *(*int32)(unsafe.Add(a, _consts[7]))
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	if dK <= bH {
		dL = bH
		goto ak
	}
	bI = bH
al:
	if bI != 0 {
		goto am
	}
	av = 8
an:
	if av < dK {
		bI = av
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = av
	dL = av
ak:
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[9]))
	dM = Fn386(m, iA, dL*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = dM
	if dM != 0 {
		goto ao
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if bv != 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fb
	jt = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fb
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kB
	Fn1867(m, b+2064, b+720, 328, 1207272)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fc
	fd = 4679354362047234048
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fc
	Fn809(m, b+1664, b+704, b+688)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kF
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	ju = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ju
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fe
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kG
	Fn1867(m, b+1632, b+672, 328, 1207344)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	dn = 0
	do = Fn1738(m, dn, 6)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, _consts[10]))
	dp = do + hC
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(dp))) = l + 238
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	ep = base.F64_convert_i32_u(do)
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = ep
	dq = b + 1968
	hD = 2
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1)+uint32(_consts[13]))))
	bw = dr * 12
	aN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[14])))
	hE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	if uint32(hE) <= uint32(aN) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[14]))) = aN + ds
	hF = *(*int32)(unsafe.Add(a, _consts[16]))
	hG = 7
	*(*uint8)(unsafe.Add(a, uint32(hF+int32(uint32(aN)>>4)))) = uint8(hG)
	aO = aN
ar:
	*(*int64)(unsafe.Add(a, uint32(dq)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dq))) = base.F64_convert_i32_u(aO)
	hI = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aP = hJ + aO
	*(*uint16)(unsafe.Add(a, uint32(aP)+2)) = uint16(hD)
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(hI)
	*(*int64)(unsafe.Add(a, uint32(aP)+4)) = 65536
	dt = aO + 16
	du = 2147483647
	if uint32(dt) < uint32(du) {
		goto as
	}
	dv = du
at:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dv
	jv = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	as = j + base.I32_trunc_sat_f64_u(jv)
	hK = 1538
	*(*uint16)(unsafe.Add(a, uint32(as)+16)) = uint16(hK)
	*(*float64)(unsafe.Add(a, uint32(as)+32)) = ep
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = 4607182418800017408
	hL = 2
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(hL)
	dw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if dw != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	hM = 0
	hN = m.G0
	S = hN - 32
	m.G0 = S
	hO = *(*int32)(unsafe.Add(a, _consts[10]))
	at = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[18])))
	bx = Fn1828(m, at, at)
	a = m.M
	dx = at << 3
	if dx == hM {
		goto av
	}
	by = *(*int32)(unsafe.Add(a, _consts[10]))
	hP = *(*int32)(unsafe.Add(a, uint32(by+bx)+4))
	base.MemoryCopy(m, by+hP, by+97480, dx)
av:
	if at < 1 {
		goto aw
	}
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[10]))
	bz = 97480
	bA = hQ
	bB = hR
ax:
	fh = *(*int64)(unsafe.Add(a, uint32(bB+bz)))
	if fh&-8796093022208 != -1618481116086272 {
		dy = bB
		goto ay
	}
	hS = Fn1837(m, base.I32_wrap_i64(fh))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(S)+16)) = base.F64_convert_i32_u(hS)
	fi = 72
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = fi
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = fi
	kH = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(S))) = kH
	Fn1834(m, bx, bA, S)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, _consts[10]))
	dy = hT
ay:
	dz = bA + 1
	if at != dz {
		bz = bz + 8
		bA = dz
		bB = dy
		goto ax
	}
aw:
	m.G0 = S + 32
	fj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fj
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fj
	Fn721(m, b+1600, b+656, 1059816, b+640)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
az:
	fk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fk
	fl = 4679354362047234048
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fk
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kO
	Fn808(m, b+1568, b+624, b+608, b+592)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = 4607182418800017408
	fm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fm
	jw = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = jw
	*(*int64)(unsafe.Add(a, uint32(k))) = fm
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	jx = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = jx
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fn
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kP
	au = b + 1552
	bC = b + 576
	hW = m.G0
	w = hW - 48
	m.G0 = w
	dA = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if dA == 6 {
		goto aA
	}
	if dA != 33 {
		goto aB
	}
	hX = 0
	dB = *(*int32)(unsafe.Add(a, _consts[10]))
	jy = *(*float64)(unsafe.Add(a, uint32(bC)))
	bD = dB + base.I32_trunc_sat_f64_u(jy)
	hY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if hY == hX {
		goto aC
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if hZ != 0 {
		goto aD
	}
aC:
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = fo
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = fo
f:
	fq = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fr
	*(*int64)(unsafe.Add(a, uint32(w))) = fr
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fq
	Fn726(m, au, w)
	a = m.M
H:
	m.G0 = w + 48
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(fs+-1) {
		goto aE
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) != 1 {
		goto l
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	dC = b + 1536
	ia = 4
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(dD<<1)+uint32(_consts[13]))))
	bF = dD * 12
	aR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[14])))
	ib = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[15])))
	if uint32(ib) <= uint32(aR) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[14]))) = aR + dE
	ic = *(*int32)(unsafe.Add(a, _consts[16]))
	id = 7
	*(*uint8)(unsafe.Add(a, uint32(ic+int32(uint32(aR)>>4)))) = uint8(id)
	aS = aR
aH:
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dC))) = base.F64_convert_i32_u(aS)
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[10]))
	aT = ih + aS
	*(*uint16)(unsafe.Add(a, uint32(aT)+2)) = uint16(ia)
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(ig)
	*(*int64)(unsafe.Add(a, uint32(aT)+4)) = 65536
	dF = aS + 16
	dG = 2147483647
	if uint32(dF) < uint32(dG) {
		goto aI
	}
	dH = dG
aJ:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dH
	kU = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kX
	Fn1867(m, b+2000, b+544, 328, 1207416)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k1
	Fn816(m, b+1520, b+528, b+512)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = -2251799813685248
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fu
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ft
	Fn1195(m, b+1496, b+496, b+480, b+464, 0, b+1512)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	il = 0
	im = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = im + -1
aK:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cg
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = k4
	if 1 < uint64(cg+-1) {
		goto aL
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) == 1 {
		goto I
	}
g:
	if bv == 0 {
		V = k
		W = i
		X = l
		Y = g
		Z = j
		ab = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lk
	Fn1756(m, b+320)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto d
m:
	hs = 0
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 0
	fa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fa
	js = *(*float64)(unsafe.Add(a, uint32(b)+1688))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = js
	*(*int64)(unsafe.Add(a, uint32(C))) = fa
	*(*int32)(unsafe.Add(a, _consts[7])) = bs
	ht = *(*int32)(unsafe.Add(a, _consts[8]))
	if bs <= ht {
		dk = bs
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = U
	hu = 0
	dh = *(*int32)(unsafe.Add(a, _consts[7]))
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	if dh <= bt {
		di = bt
		goto aM
	}
	bu = bt
aN:
	if bu != 0 {
		goto aO
	}
	ar = 8
aP:
	if ar < dh {
		bu = ar
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ar
	di = ar
aM:
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[9]))
	dj = Fn386(m, hw, di*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = dj
	if dj != 0 {
		goto aQ
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = U
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aY
	Fn1170(m, b+1712, b+752, b+736)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = kA
	goto m
aR:
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = ha + -1
	kd = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = kd
	cc = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cc
	if 1 < uint64(cc+-1) {
		goto aS
	}
	eh = *(*float64)(unsafe.Add(a, _consts[20]))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) != 1 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
aT:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(e5+-1) {
		goto aU
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) != 1 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kj
	Fn1867(m, b+2192, b+1216, 97320, 1207704)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if kk&4294967167 != 67 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	hi = 2
	de = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[13]))))
	bo = de * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[14])))
	hj = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[15])))
	if uint32(hj) <= uint32(aL) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[14]))) = aL + df
	hk = *(*int32)(unsafe.Add(a, _consts[16]))
	hl = 72
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(aL)>>4)))) = uint8(hl)
	ai = aL
aX:
	dg = 0
	hn = *(*int32)(unsafe.Add(a, _consts[10]))
	aM = hn + ai
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = hi
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ai + 16
	*(*int32)(unsafe.Add(a, uint32(aM))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = km
	Fn1867(m, b+1288, b+1200, 97320, 1207776)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e7
	Fn1834(m, ai, 0, b+1184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ko
	Fn1867(m, b+1272, b+1168, 97320, 1207848)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e9
	Fn1834(m, ai, 1, b+1152)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(ai)
	hq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hq == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ks
	bp = b + 1136
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if bq < 6 {
		goto K
	}
	if bq&2147483519 == 67 {
		goto K
	}
	jr = *(*float64)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(bq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jr) != 0) != 0 {
		br = bp
		goto aZ
	}
K:
	br = b + 1120
aZ:
	kt = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ku
	goto e
A:
	if dd != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = U
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j6
	Fn993(m, b+1760, b+848)
	a = m.M
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(eY+-1) {
		goto a1
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	ee = float64(0)
	if base.F64_gt(ed, ee)|base.F64_lt(ed, ee) == 1 {
		goto L
	}
	goto n
M:
	gX = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[7]))
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = c6
	gY = *(*int32)(unsafe.Add(a, _consts[8]))
	if c5 < gY {
		da = c6
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	gZ = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	bj = *(*int32)(unsafe.Add(a, _consts[8]))
	if c7 <= bj {
		c8 = bj
		goto a2
	}
	bk = bj
a3:
	if bk != 0 {
		goto a4
	}
	aq = 8
a5:
	if aq < c7 {
		bk = aq
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aq
	c8 = aq
a2:
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[9]))
	c9 = Fn386(m, g1, c8*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = c9
	if c9 != 0 {
		goto a6
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if cW != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX<<1)+uint32(_consts[13]))))
	bh = cX * 12
	aE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[14])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[15])))
	if uint32(gJ) <= uint32(aE) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[14]))) = aE + cY
	gK = *(*int32)(unsafe.Add(a, _consts[16]))
	gL = 72
	*(*uint8)(unsafe.Add(a, uint32(gK+int32(uint32(aE)>>4)))) = uint8(gL)
	ao = aE
a9:
	gN = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[10]))
	aF = cZ + ao
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 4
	c0 = ao + 16
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	base.MemoryFill(m, cZ+c0, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(K))) = 72
	*(*int32)(unsafe.Add(a, uint32(N+ao))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(ao)
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = N
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aX
	Fn541(m, b+1792, b+944, b+928, b+912)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
ba:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(K))) = 37
	*(*int32)(unsafe.Add(a, _consts[7])) = gQ + -1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = L
	jZ = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jZ
	jq = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = jq
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c1<<1)+uint32(_consts[13]))))
	bi = c1 * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[14])))
	gR = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[15])))
	if uint32(gR) <= uint32(aG) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[14]))) = aG + c2
	gS = *(*int32)(unsafe.Add(a, _consts[16]))
	gT = 72
	*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(aG)>>4)))) = uint8(gT)
	ap = aG
bc:
	gV = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[10]))
	aH = c3 + ap
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = gV
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 4
	c4 = ap + 16
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(aH))) = gP
	base.MemoryFill(m, c3+c4, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(N+ap))) = 0
	eX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eX
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eX
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j4
	Fn541(m, b+1776, b+896, b+880, b+864)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	V = ag
	W = K
	X = ah
	Y = L
	Z = N
	ab = aa
	goto c
y:
	if cu != 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	x = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = x
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	u = s + l1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	bZ = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.I64_extend_i32_u(a3) & 255
	if 1 < uint32((a3+-1)&255) {
		goto bd
	}
	d7 = float64(0)
	if base.F64_gt(bZ, d7)|base.F64_lt(bZ, d7) == 1 {
		goto O
	}
	goto k
E:
	fY = *(*int32)(unsafe.Add(a, _consts[9]))
	cs = fY + cr*164 + -164
	ct = b + 1268
	if ct == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	cu = 0
	goto y
aa:
	fX = *(*int32)(unsafe.Add(a, _consts[7]))
	cr = fX
	goto E
Y:
	ak = a2 << 1
	goto Z
be:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	y = *(*int32)(unsafe.Add(a, _consts[26]))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+2160))
	if f2 == 6 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	cv = 0
	cw = Fn1738(m, cv, 6)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, _consts[10]))
	cx = cw + f3
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cx))) = y + 236
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2168)) = base.F64_convert_i32_u(cw)
bf:
	jn = *(*float64)(unsafe.Add(a, uint32(b)+2168))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = jn
	eI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eI
	eJ = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eK
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eI
	Fn807(m, b+2144, b+1088, b+1072, 132808088)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	cy = 0
	cz = Fn1738(m, cy, 6)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, _consts[10]))
	cA = cz + f5
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cA))) = y + 237
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	ea = base.F64_convert_i32_u(cz)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = ea
	B = b + 2136
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	cB = b + 2112
	f6 = 2
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[13]))))
	a5 = cC * 12
	az = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[14])))
	f7 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	if uint32(f7) <= uint32(az) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[14]))) = az + cD
	f8 = *(*int32)(unsafe.Add(a, _consts[16]))
	f9 = 7
	*(*uint8)(unsafe.Add(a, uint32(f8+int32(uint32(az)>>4)))) = uint8(f9)
	aA = az
bh:
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cB))) = base.F64_convert_i32_u(aA)
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = gc + aA
	*(*uint16)(unsafe.Add(a, uint32(aB)+2)) = uint16(f6)
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(gb)
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = 65536
	cE = aA + 16
	cF = 2147483647
	if uint32(cE) < uint32(cF) {
		goto bi
	}
	cG = cF
bj:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cG
	jo = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	aC = s + base.I32_trunc_sat_f64_u(jo)
	gd = 6
	*(*uint8)(unsafe.Add(a, uint32(aC)+16)) = uint8(gd)
	*(*float64)(unsafe.Add(a, uint32(aC)+24)) = ea
	ge = 1
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(ge)
	cH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	if cH != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	gf = 0
	gg = m.G0
	J = gg - 32
	m.G0 = J
	gh = *(*int32)(unsafe.Add(a, _consts[10]))
	al = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[28])))
	a6 = Fn1828(m, al, al)
	a = m.M
	cI = al << 3
	if cI == gf {
		goto bl
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
	gi = *(*int32)(unsafe.Add(a, uint32(a7+a6)+4))
	base.MemoryCopy(m, a7+gi, a7+97456, cI)
bl:
	if al < 1 {
		goto bm
	}
	gj = 0
	gk = *(*int32)(unsafe.Add(a, _consts[10]))
	a8 = 97456
	a9 = gj
	ba = gk
bn:
	eL = *(*int64)(unsafe.Add(a, uint32(ba+a8)))
	if eL&-8796093022208 != -1618481116086272 {
		cJ = ba
		goto bo
	}
	gl = Fn1837(m, base.I32_wrap_i64(eL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(J)+16)) = base.F64_convert_i32_u(gl)
	eM = 72
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = eM
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = eM
	jN = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(J))) = jN
	Fn1834(m, a6, a9, J)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, _consts[10]))
	cJ = gm
bo:
	cK = a9 + 1
	if al != cK {
		a8 = a8 + 8
		a9 = cK
		ba = cJ
		goto bn
	}
bm:
	m.G0 = J + 32
	eN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eN
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eN
	Fn721(m, b+1872, b+1056, 1059744, b+1040)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
bp:
	eO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eO
	eP = 4679354362047234048
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eO
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jU
	Fn808(m, b+1840, b+1024, b+1008, b+992)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	gq = Fn670(m)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 7
	eQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eQ
	eR = 4665148671816368128
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(gq)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eR
	cL = b + 976
	cM = 7664
	cN = 6
	eS = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	if eS&-129 == 67 {
		goto bq
	}
	am = 0
h:
	if am == 0 {
		goto M
	}
	eT = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eT
	eU = 4678792511605440512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eU
	be = b + 960
	ca = *(*int64)(unsafe.Add(a, uint32(be)+8))
	if ca != 1 {
		goto br
	}
	eb = *(*float64)(unsafe.Add(a, uint32(be)))
	ec = float64(0)
	aD = base.F64_gt(eb, ec) | base.F64_lt(eb, ec)
o:
	if aD == 0 {
		goto M
	}
	gC = 0
	cO = *(*int32)(unsafe.Add(a, _consts[7]))
	cP = cO + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = cP
	gD = *(*int32)(unsafe.Add(a, _consts[8]))
	if cO < gD {
		cT = cP
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	gE = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[7]))
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	if cQ <= bf {
		cR = bf
		goto bs
	}
	bg = bf
bt:
	if bg != 0 {
		goto bu
	}
	an = 8
bv:
	if an < cQ {
		bg = an
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = an
	cR = an
bs:
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[9]))
	cS = Fn386(m, gG, cR*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = cS
	if cS != 0 {
		goto bw
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	if a3&255 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jL
	a4 = b + 1104
	b9 = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if b9 != 1 {
		goto bx
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(a4)))
	d9 = float64(0)
	ay = base.F64_gt(d8, d9) | base.F64_lt(d8, d9)
p:
	if ay == 0 {
		goto k
	}
	goto O
bx:
	b0 = *(*float64)(unsafe.Add(a, uint32(a4)))
	if b9&-129 == 67 {
		fZ = 0
		f0 = *(*int32)(unsafe.Add(a, _consts[10]))
		f1 = *(*int32)(unsafe.Add(a, uint32(f0+base.I32_trunc_sat_f64_u(b0))))
		ay = base.B2i32(f1 != fZ)
		goto p
	}
	if b9 == 4 {
		ay = base.F64_ne(b0, float64(0))
		goto p
	}
	ay = base.B2i32(base.I32_trunc_sat_f64_u(b0) != 0)
	goto p
bg:
	ga = Fn1760(m, cD, 7)
	a = m.M
	aA = ga
	goto bh
bi:
	cG = cE
	goto bj
bk:
	*(*uint16)(unsafe.Add(a, uint32(aC)+6)) = uint16(cH)
	goto bp
bq:
	jp = *(*float64)(unsafe.Add(a, uint32(cL)))
	bb = base.I32_trunc_sat_f64_u(jp)
	if cM == bb {
		am = 1
		goto h
	}
	gs = 0
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	bd = bc + bb
	gt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if gt != cN {
		goto by
	}
	if eS == 195 {
		goto bz
	}
	gu = Fn1848(m, cM, bb, cN)
	a = m.M
	am = gu
	goto h
by:
	am = gs
	goto h
bz:
	gv = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	gw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[31])))
	gx = *(*int32)(unsafe.Add(a, uint32(bd+6)))
	gy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[32])))
	am = base.B2i32(gv == gw) & base.B2i32(gx == gy)
	goto h
br:
	b1 = *(*float64)(unsafe.Add(a, uint32(be)))
	if ca&-129 == 67 {
		gz = 0
		gA = *(*int32)(unsafe.Add(a, _consts[10]))
		gB = *(*int32)(unsafe.Add(a, uint32(gA+base.I32_trunc_sat_f64_u(b1))))
		aD = base.B2i32(gB != gz)
		goto o
	}
	if ca == 4 {
		aD = base.F64_ne(b1, float64(0))
		goto o
	}
	aD = base.B2i32(base.I32_trunc_sat_f64_u(b1) != 0)
	goto o
P:
	gI = *(*int32)(unsafe.Add(a, _consts[9]))
	cU = gI + cT*164 + -164
	cV = b + 1268
	if cV == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	ag = A
	K = B
	ah = y
	L = u
	N = s
	aa = x
	cW = 0
	goto z
bw:
	gH = *(*int32)(unsafe.Add(a, _consts[7]))
	cT = gH
	goto P
bu:
	an = bg << 1
	goto bv
bA:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	eV = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eV
	eW = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eW
	goto ba
a8:
	gM = Fn1760(m, cY, 72)
	a = m.M
	ao = gM
	goto a9
bb:
	gU = Fn1760(m, c2, 72)
	a = m.M
	ap = gU
	goto bc
N:
	g3 = *(*int32)(unsafe.Add(a, _consts[9]))
	db = g3 + da*164 + -164
	dc = b + 1268
	if dc == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	C = A
	O = B
	P = y
	Q = u
	R = s
	U = x
	dd = 0
	goto A
a6:
	g2 = *(*int32)(unsafe.Add(a, _consts[7]))
	da = g2
	goto N
a4:
	aq = bk << 1
	goto a5
bB:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	e3 = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e3
	e4 = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e4
	goto m
L:
	eZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eZ
	e0 = 4679319727430959104
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = U
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eZ
	Fn807(m, b+1744, b+816, b+800, 1865583036)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e2
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kc
	Fn1170(m, b+2128, b+784, b+768)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto m
a1:
	if eY == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = U
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j8
	bl = b + 832
	cb = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	if cb != 1 {
		goto bC
	}
	ef = *(*float64)(unsafe.Add(a, uint32(bl)))
	eg = float64(0)
	aI = base.F64_gt(ef, eg) | base.F64_lt(ef, eg)
q:
	if aI == 0 {
		goto n
	}
	goto L
bC:
	b2 = *(*float64)(unsafe.Add(a, uint32(bl)))
	if cb&-129 == 67 {
		g4 = 0
		g5 = *(*int32)(unsafe.Add(a, _consts[10]))
		g6 = *(*int32)(unsafe.Add(a, uint32(g5+base.I32_trunc_sat_f64_u(b2))))
		aI = base.B2i32(g6 != g4)
		goto q
	}
	if cb == 4 {
		aI = base.F64_ne(b2, float64(0))
		goto q
	}
	aI = base.B2i32(base.I32_trunc_sat_f64_u(b2) != 0)
	goto q
aS:
	if cc == 0 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	ke = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ke
	kf = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kf
	bm = b + 1248
	cd = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	if cd != 1 {
		goto bD
	}
	ej = *(*float64)(unsafe.Add(a, uint32(bm)))
	ek = float64(0)
	aJ = base.F64_gt(ej, ek) | base.F64_lt(ej, ek)
r:
	if aJ == 0 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
	goto aT
bD:
	b3 = *(*float64)(unsafe.Add(a, uint32(bm)))
	if cd&-129 == 67 {
		hb = 0
		hc = *(*int32)(unsafe.Add(a, _consts[10]))
		hd = *(*int32)(unsafe.Add(a, uint32(hc+base.I32_trunc_sat_f64_u(b3))))
		aJ = base.B2i32(hd != hb)
		goto r
	}
	if cd == 4 {
		aJ = base.F64_ne(b3, float64(0))
		goto r
	}
	aJ = base.B2i32(base.I32_trunc_sat_f64_u(b3) != 0)
	goto r
aU:
	if e5 == 0 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = p
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kh
	bn = b + 1232
	ce = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	if ce != 1 {
		goto bE
	}
	en = *(*float64)(unsafe.Add(a, uint32(bn)))
	eo = float64(0)
	aK = base.F64_gt(en, eo) | base.F64_lt(en, eo)
s:
	if aK == 0 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
	goto aV
bE:
	b4 = *(*float64)(unsafe.Add(a, uint32(bn)))
	if ce&-129 == 67 {
		he = 0
		hf = *(*int32)(unsafe.Add(a, _consts[10]))
		hg = *(*int32)(unsafe.Add(a, uint32(hf+base.I32_trunc_sat_f64_u(b4))))
		aK = base.B2i32(hg != he)
		goto s
	}
	if ce == 4 {
		aK = base.F64_ne(b4, float64(0))
		goto s
	}
	aK = base.B2i32(base.I32_trunc_sat_f64_u(b4) != 0)
	goto s
aW:
	hm = Fn1760(m, df, 72)
	a = m.M
	ai = hm
	goto aX
aY:
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kw
	goto e
J:
	hy = *(*int32)(unsafe.Add(a, _consts[9]))
	dl = hy + dk*164 + -164
	dm = b + 1268
	if dm == 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	k = C
	i = O
	l = P
	g = Q
	j = R
	h = U
	bv = 0
	goto B
aQ:
	hx = *(*int32)(unsafe.Add(a, _consts[7]))
	dk = hx
	goto J
aO:
	ar = bu << 1
	goto aP
bF:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	h8 = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = h9 + -1
	kS = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = kS
	kT = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kT
	goto aK
aq:
	hH = Fn1760(m, ds, 7)
	a = m.M
	aO = hH
	goto ar
as:
	dv = dt
	goto at
au:
	*(*uint16)(unsafe.Add(a, uint32(as)+6)) = uint16(dw)
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 2
	h1 = *(*int32)(unsafe.Add(a, _consts[10]))
	jz = *(*float64)(unsafe.Add(a, uint32(bC)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+base.I32_trunc_sat_f64_u(jz))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(int32(uint32(h3)>>4) & 1)
	goto H
aB:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(au))) = 0
	goto H
aD:
	h0 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ac = *(*int64)(unsafe.Add(a, uint32(dB+h0)))
	if ac == 0 {
		fp = 0
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = fp
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = fp
		goto f
	}
	if !(18444492273895866367 < uint64(ac)) {
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = ac
		goto f
	}
	if ac&4398046511104 != 0 {
		Fn1739(m, w+32, ac)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	Fn1758(m, 42, 67760)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto d
aE:
	if fs == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kR
	bE = b + 560
	cf = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	if cf != 1 {
		goto bG
	}
	es = *(*float64)(unsafe.Add(a, uint32(bE)))
	et = float64(0)
	aQ = base.F64_gt(es, et) | base.F64_lt(es, et)
t:
	if aQ != 0 {
		goto aF
	}
	goto l
bG:
	b5 = *(*float64)(unsafe.Add(a, uint32(bE)))
	if cf&-129 == 67 {
		h4 = 0
		h5 = *(*int32)(unsafe.Add(a, _consts[10]))
		h6 = *(*int32)(unsafe.Add(a, uint32(h5+base.I32_trunc_sat_f64_u(b5))))
		aQ = base.B2i32(h6 != h4)
		goto t
	}
	if cf == 4 {
		aQ = base.F64_ne(b5, float64(0))
		goto t
	}
	aQ = base.B2i32(base.I32_trunc_sat_f64_u(b5) != 0)
	goto t
aG:
	ie = Fn1760(m, dE, 7)
	a = m.M
	aS = ie
	goto aH
aI:
	dH = dF
	goto aJ
I:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if iq != 0 {
		goto bH
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(jA) == 0 {
		goto bI
	}
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fv
	jB = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fv
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k7
	Fn1867(m, b+1984, b+432, 328, 1207488)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	fw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fw
	fx = 4679354362047234048
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fw
	la = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lb
	Fn808(m, b+1480, b+416, b+400, b+384)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ld
	goto g
aL:
	if cg == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k6
	bG = b + 448
	ch = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	if ch != 1 {
		goto bJ
	}
	ew = *(*float64)(unsafe.Add(a, uint32(bG)))
	ex = float64(0)
	aU = base.F64_gt(ew, ex) | base.F64_lt(ew, ex)
u:
	if aU == 0 {
		goto g
	}
	goto I
bJ:
	b6 = *(*float64)(unsafe.Add(a, uint32(bG)))
	if ch&-129 == 67 {
		in = 0
		io = *(*int32)(unsafe.Add(a, _consts[10]))
		ip = *(*int32)(unsafe.Add(a, uint32(io+base.I32_trunc_sat_f64_u(b6))))
		aU = base.B2i32(ip != in)
		goto u
	}
	if ch == 4 {
		aU = base.F64_ne(b6, float64(0))
		goto u
	}
	aU = base.B2i32(base.I32_trunc_sat_f64_u(b6) != 0)
	goto u
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fy
	jC = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fy
	le = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = le
	Fn1867(m, b+1984, b+368, 328, 1207560)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fz
	fA = 4679354362047234048
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	lf = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fz
	Fn511(m, b+1448, b+352, b+336)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = li
	goto g
G:
	iC = *(*int32)(unsafe.Add(a, _consts[9]))
	dO = iC + dN*164 + -164
	dP = b + 1268
	if dP == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	r = u
	v = s
	t = x
	dQ = 0
	goto C
ao:
	iB = *(*int32)(unsafe.Add(a, _consts[7]))
	dN = iB
	goto G
am:
	av = bI << 1
	goto an
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = iG + -1
	fB = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fB
	fC = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = t
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fD
	jD = *(*float64)(unsafe.Add(a, uint32(r)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fC
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fD
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	Fn1170(m, b+1336, b+304, b+288)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a0
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fE
	if 1 < uint64(a0+-1) {
		goto bL
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) == 1 {
		goto Q
	}
v:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cj
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = lE
	if 1 < uint64(cj+-1) {
		goto bM
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) == 1 {
		goto R
	}
	V = d
	W = c
	X = e
	Y = r
	Z = v
	ab = t
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lr
	Fn1867(m, b+2064, b+256, 97496, 1207632)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if dR != 33 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lt
	aj = b + 1304
	iM = 0
	iN = m.G0
	q = iN - 48
	m.G0 = q
	dS = *(*int32)(unsafe.Add(a, _consts[10]))
	jE = *(*float64)(unsafe.Add(a, uint32(b+240)))
	bK = dS + base.I32_trunc_sat_f64_u(jE)
	iO = *(*int32)(unsafe.Add(a, uint32(bK)))
	if iO == iM {
		goto bO
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if iP != 0 {
		goto bP
	}
bO:
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = fF
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = fF
i:
	fH = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fH
	lu = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = lu
	dT = base.I32_wrap_i64(fH)
	if dT == 33 {
		goto bQ
	}
	if dT != 6 {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aj))) = 4665131079630323712
S:
	m.G0 = q + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ly
	dU = b + 224
	dV = 7648
	dW = 8
	fI = *(*int64)(unsafe.Add(a, uint32(dU)+8))
	if fI&-129 == 67 {
		goto bS
	}
	aw = 0
j:
	eD = base.F64_convert_i32_s(aw)
bT:
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eD
	fJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fJ
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = lD
	goto v
bL:
	if a0 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lp
	bJ = b + 272
	ci = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	if ci != 1 {
		goto bU
	}
	eA = *(*float64)(unsafe.Add(a, uint32(bJ)))
	eB = float64(0)
	aV = base.F64_gt(eA, eB) | base.F64_lt(eA, eB)
w:
	if aV == 0 {
		goto v
	}
	goto Q
bU:
	b7 = *(*float64)(unsafe.Add(a, uint32(bJ)))
	if ci&-129 == 67 {
		iI = 0
		iJ = *(*int32)(unsafe.Add(a, _consts[10]))
		iK = *(*int32)(unsafe.Add(a, uint32(iJ+base.I32_trunc_sat_f64_u(b7))))
		aV = base.B2i32(iK != iI)
		goto w
	}
	if ci == 4 {
		aV = base.F64_ne(b7, float64(0))
		goto w
	}
	aV = base.B2i32(base.I32_trunc_sat_f64_u(b7) != 0)
	goto w
bN:
	if dR == 6 {
		goto bV
	}
	eC = float64(0)
bW:
	eD = eC
	goto bT
bP:
	iQ = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ad = *(*int64)(unsafe.Add(a, uint32(dS+iQ)))
	if ad == 0 {
		fG = 0
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = fG
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = fG
		goto i
	}
	if !(18444492273895866367 < uint64(ad)) {
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = ad
		goto i
	}
	if ad&4398046511104 != 0 {
		Fn1739(m, q+32, ad)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = int64(uint64(ad)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	goto i
bR:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aj))) = 4665148671816368128
	goto S
bQ:
	lv = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = lw
	Fn732(m, q+32, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 195
	jF = *(*float64)(unsafe.Add(a, uint32(q)+32))
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(jF))
	goto S
bS:
	jG = *(*float64)(unsafe.Add(a, uint32(dU)))
	bL = base.I32_trunc_sat_f64_u(jG)
	if dV == bL {
		aw = 1
		goto j
	}
	iR = 0
	bM = *(*int32)(unsafe.Add(a, _consts[10]))
	bN = bM + bL
	iS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if iS != dW {
		goto bX
	}
	if fI == 195 {
		goto bY
	}
	iT = Fn1848(m, dV, bL, dW)
	a = m.M
	aw = iT
	goto j
bX:
	aw = iR
	goto j
bY:
	lz = *(*int64)(unsafe.Add(a, uint32(bN+4)))
	lA = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[34])))
	lB = *(*int64)(unsafe.Add(a, uint32(bN+4)))
	lC = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[34])))
	aw = base.B2i32(lz == lA) & base.B2i32(lB == lC)
	goto j
bV:
	eC = float64(1)
	goto bW
R:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if fK == 0 {
		goto bZ
	}
	if fK != 7 {
		goto T
	}
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.I32_trunc_sat_f64_u(jH) != 0 {
		goto T
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	Fn1758(m, 42, 68032)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	goto d
bM:
	if cj == 0 {
		V = d
		W = c
		X = e
		Y = r
		Z = v
		ab = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lG
	bO = b + 208
	ck = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	if ck != 1 {
		goto b0
	}
	eG = *(*float64)(unsafe.Add(a, uint32(bO)))
	eH = float64(0)
	aW = base.F64_gt(eG, eH) | base.F64_lt(eG, eH)
x:
	if aW == 0 {
		V = d
		W = c
		X = e
		Y = r
		Z = v
		ab = t
		goto c
	}
	goto R
b0:
	b8 = *(*float64)(unsafe.Add(a, uint32(bO)))
	if ck&-129 == 67 {
		iU = 0
		iV = *(*int32)(unsafe.Add(a, _consts[10]))
		iW = *(*int32)(unsafe.Add(a, uint32(iV+base.I32_trunc_sat_f64_u(b8))))
		aW = base.B2i32(iW != iU)
		goto x
	}
	if ck == 4 {
		aW = base.F64_ne(b8, float64(0))
		goto x
	}
	aW = base.B2i32(base.I32_trunc_sat_f64_u(b8) != 0)
	goto x
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	dX = 0
	iY = *(*int32)(unsafe.Add(a, _consts[26]))
	dY = Fn1738(m, dX, 6)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, _consts[10]))
	dZ = dY + iZ
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(dZ))) = iY + 239
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(dY)
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if i0 != 32 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lK
	Fn1073(m, b+1984, b+128, b+112)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	V = d
	W = c
	X = e
	Y = r
	Z = v
	ab = t
	goto c
b1:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fM
	Fn1867(m, b+1920, b+192, 97496, 1282080)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = t
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lQ
	Fn1159(m, b+1984, b+176, b+160, b+144)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	V = d
	W = c
	X = e
	Y = r
	Z = v
	ab = t
	goto c
ac:
	d3 = int32(lY)
	m.G0 = b
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = b + 1268
	d6 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if d6 == 0 {
		goto U
	}
	if d5 == 0 {
		goto U
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if jg == d5 {
		goto b2
	}
	bY = 0
b3:
	if bY != 0 {
		jJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		jh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		ji = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		jj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		jk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		jl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		cl = bY
		d = jk
		c = jl
		e = jj
		n = ji
		o = jh
		p = jJ
		af = d4
		goto V
	}
	Fn22(m, bX, d4)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	bY = d6
	goto b3
}
func Fn132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ea, b, bw, bx, eb, ec, ae, ed, ee, af, ag, ah, q, ef, eg, d int32
	var by, ai, eh, ei, ej, bz, bA, bB, bC, aj, ek, ak, al, el, em, B int32
	var en, am, eo, ep, eq, N, er, es, an, et, eu, ev, O, ew, ao, r int32
	var ex, ey, e, bD, ap, ez, eA, eB, bE, bF, bG, bH, aq, eC, ar, as int32
	var eD, eE, eF, eG, eH, eI, C, eJ, eK, eL, s, P, bI, eM, Q, bJ int32
	var eN, D, t, eO, f, bK, bL, eP, R, eQ, eR, eS, bM, bN, eT, eU int32
	var bO, at, au, E, bP, eV, eW, bQ, eX, bR, eY, bS, bT, bU, eZ, e0 int32
	var e1, e2, av, aw, ax, e3, e4, e5, e6, e7, e8, bV, e9, fa, ay, az int32
	var aA, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, aB, ft, fu, fv, S, fw, fx, F, u, fy, g, bW, bX int32
	var fz, T, fA, fB, fC, G, v, fD, h, bY, bZ, fE, H, fF, I, w int32
	var fG, i, b0, b1, fH, U, fI, fJ, J, x, fK, j, b2, b3, fL, V int32
	var fM, fN, fO, K, y, fP, k, b4, b5, fQ, W, aC, fR, fS, aD, fT int32
	var fU, fV, X, aE, fW, fX, aF, fY, fZ, f0, z, Y, b6, f1, Z, b7 int32
	var f2, L, A, f3, l, b8, b9, f4, aa, f5, f6, aG, aH, aI, f7, aJ int32
	var aK, aL, f8, f9, aM, aN, aO, ga, gb, aP, aQ, aR, gc, gd, ge, aS int32
	var aT, aU, gf, gg, gh, aV, aW, aX, gi, gj, gk, aY, aZ, a0, gl, gm int32
	var a1, a2, a3, gn, ca, cb, a4, cc, cd, gp, a5, gq int32
	var c, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, ce, o, cf int64
	var cg, gD, gE, gF, gG, gH, ch, gI, gJ, gK, gL, gM, gN, a6, gO, gP int64
	var a7, gQ, gR, gS, gT, ci, gU, gV, a8, cj, ck, gW, gX, gY, gZ, g0 int64
	var g1, cl, p, cm, cn, g2, g3, g4, g5, g6, co, g7, g8, a9, g9, ha int64
	var hb, hc, cp, hd, he, hf, hg, cq, hh, hi, hj, cr, hk, hl, hm, hn int64
	var ho, cs, ct, hp, hq, hr, hs, cu, cv, cw, cx, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, cy, cz, ab, hD, hE, hF, hG, n, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int64
	var h0, h1, h2, h3, cA, cB, h4, h5, ac, cC, cD, cE, cF, h6, h7, h8 int64
	var cG, cH, cI, ad, h9, ia, ib, ic, id, cJ, cK, cL, ie, ig, ih, cM int64
	var cN, ii, ij, cO, ik, il, ba, cP, cQ, im, in, io, ip, cR, cS, iq int64
	var ir, is, it, bb, cT, iu, iv, cU, iw, ix, iy, iz, iA, iB, cV, cW int64
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, cX, cY, iM, iN, iO, iP int64
	var bc, cZ, iQ, iR, c0, iS, iT, iU, iV, iW, c1, c2, iX, iY, iZ, i0 int64
	var i1, c3, i2, bd, c4, i3, i4, c5, i5, i6, i7, i8, i9, c6, c7, ja int64
	var jb, jc, jd, c8, je, be, c9, da, jf, jg, db, dc, bf, dd, de, jh int64
	var ji, jj, jk, jl, jm, jn, jo, df, dg, jp, jq, jr, js, jt, ju, jv int64
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, dh, jH, jI, jJ, jK int64
	var jL, di, dj, jM, jN, jO, jP, jQ, jR, dk, dl, jS, jT, jU, jV, dm int64
	var jW, jX, bg, dn, do, jY, jZ, j0, j1, j2, j3, dp, dq, j4, j5, dr int64
	var ds, j6, j7, j8, j9, ka, kb, dt, du, kc, kd, ke, kf, bh, kg, kh int64
	var ki, kj, kk, dv, kl, km, kn, ko, dw, kp, kq, kr, dx, ks, kt, ku int64
	var kv, kw, dy, dz, kx, ky, kz, kA, kB, kC, kD, kE, dA, dB, kF, kG int64
	var kH, kI, dC, dD, kJ, kK, kL, kM, kN, kO, kP, kQ, dE, dF, kR, kS int64
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8 int64
	var k9, la, lb, lc, ld, le, lf, lg, dG, dH, lh, li, lj, lk, ll, lm int64
	var ln, lo, lp, lq, lr, ls, dI, dJ, lt, lu, lv, lw, lx, ly, lz, lA int64
	var lB, lC, dK, dL, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO int64
	var lP int64
	var lQ, lR, lS, lT, dM, bi, bj, dN, dO, dP, bk, dQ, dR, dS, dT, bl float64
	var lU, lV, lW, bm, lX, bn, bo, bp, bq, dU, lY, lZ, l6, l7, l8, l9 float64
	var ma, mb, dV, dW, dX, dY, dZ, d0, d1, br, mc, md, me, mf, mg, mh float64
	var mi, mj, mk, d2, ml, mm, mn, mo, mp, bs, mq, mr, ms, mt, mu, mv float64
	var mw, mx, my, mz, d3, d4, d5, d6, bt, mA, mB, mC, mD, d7, bu, d8 float64
	var bv, d9, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ float64
	_, _, _, _ = eS, eU, eV, eZ
	ea = m.G0
	b = ea - 5616
	m.G0 = b
	bw = -1
	bx = 0
af:
	if bw == 1 {
		bU = bx
		goto I
	}
	if 33030144 <= uint32(b+3488) {
		goto J
	}
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eb-(b+3488)) < 131073 {
		goto J
	}
	Fn390(m, b+3488)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
J:
	c = 0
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
	ae = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ae&-129 != 67 {
		goto ag
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gs
	Fn128(m, b+3472, l2, b+232)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ee == 0 {
		goto ah
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gw
	af = b + 216
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ag < 6 {
		goto K
	}
	if ag&2147483519 == 67 {
		goto K
	}
	lQ = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.B2i32(ag != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lQ) != 0) != 0 {
		ah = af
		goto ai
	}
K:
	ah = b + 200
ai:
	gx = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gy
b:
	m.G0 = b + 5616
	return
aj:
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lP
	goto b
a:
	gn = int32(m.ExcTag)
	lN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if gn == 0 {
		goto ak
	}
	m.ExcPending = 1
al:
	return
L:
	gm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gm == 0 {
		goto aj
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lK
	a1 = b + 264
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if a2 < 6 {
		goto M
	}
	if a2&2147483519 == 67 {
		goto M
	}
	mQ = *(*float64)(unsafe.Add(a, uint32(a1)))
	if base.B2i32(a2 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mQ) != 0) != 0 {
		a3 = a1
		goto am
	}
M:
	a3 = b + 248
am:
	lL = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lM
	goto b
c:
	dK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dK
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dL
	lD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lE
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dK
	Fn129(m, b+3152, l2, b+296, b+280)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = lG
	goto L
l:
	lr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ls
	Fn1867(m, b+3456, b+2024, 69504, 1208424)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	dI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dI
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dJ
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dI
	Fn129(m, b+3440, l2, b+2008, b+1992)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gk == 0 {
		goto an
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ly
	aY = b + 1976
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ < 6 {
		goto N
	}
	if aZ&2147483519 == 67 {
		goto N
	}
	mP = *(*float64)(unsafe.Add(a, uint32(aY)))
	if base.B2i32(aZ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mP) != 0) != 0 {
		a0 = aY
		goto ao
	}
N:
	a0 = b + 1960
ao:
	lz = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lA
	goto b
m:
	lf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lg
	Fn1867(m, b+3456, b+1912, 68104, 1208496)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dG
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dH
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dG
	Fn129(m, b+3440, l2, b+1896, b+1880)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gh == 0 {
		goto ap
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lm
	aV = b + 1864
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aW < 6 {
		goto O
	}
	if aW&2147483519 == 67 {
		goto O
	}
	mO = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.B2i32(aW != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mO) != 0) != 0 {
		aX = aV
		goto aq
	}
O:
	aX = b + 1848
aq:
	ln = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lo
	goto b
P:
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ge == 0 {
		goto ar
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = la
	aS = b + 712
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if aT < 6 {
		goto Q
	}
	if aT&2147483519 == 67 {
		goto Q
	}
	mN = *(*float64)(unsafe.Add(a, uint32(aS)))
	if base.B2i32(aT != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mN) != 0) != 0 {
		aU = aS
		goto as
	}
Q:
	aU = b + 696
as:
	lb = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lc
	goto b
R:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k6
	Fn128(m, b+3376, l2, b+728)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto P
n:
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k2
	Fn1037(m, b+2240, b+760, b+744)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = k4
	goto R
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	goto n
p:
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bh
	kg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = kg
	d7 = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 37
	f0 = *(*int32)(unsafe.Add(a, _consts[10]))
	z = f0 + l2
	bu = *(*float64)(unsafe.Add(a, uint32(z)+808))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+816)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if bh != 1 {
		goto at
	}
	if Y != 1 {
		goto d
	}
	if base.F64_eq(d8, bu) != 0 {
		goto q
	}
d:
	bv = *(*float64)(unsafe.Add(a, uint32(z)+792))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z)+800)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.I64_extend_i32_u(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bv
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if dv != 1 {
		goto au
	}
	if Z != 1 {
		goto e
	}
	if base.F64_eq(d9, bv) != 0 {
		goto r
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = d7
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(z)+848)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dw
	mE = *(*float64)(unsafe.Add(a, uint32(z)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = mE
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dw
	L = b + 520
	A = b + 504
	f3 = m.G0
	l = f3 - 32
	m.G0 = l
	dx = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if dx != 1 {
		goto av
	}
	ks = *(*int64)(unsafe.Add(a, uint32(A)+8))
	mF = *(*float64)(unsafe.Add(a, uint32(L)))
	mG = *(*float64)(unsafe.Add(a, uint32(A)))
	aa = base.B2i32(ks == 1) & base.F64_eq(mF, mG)
s:
	m.G0 = l + 32
	if aa == 0 {
		goto aw
	}
	dy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dy
	dz = 4679464862965825536
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	Fn128(m, b+3472, l2, b+488)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f6 == 0 {
		goto ax
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kA
	aG = b + 472
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if aH < 6 {
		goto S
	}
	if aH&2147483519 == 67 {
		goto S
	}
	mJ = *(*float64)(unsafe.Add(a, uint32(aG)))
	if base.B2i32(aH != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mJ) != 0) != 0 {
		aI = aG
		goto ay
	}
S:
	aI = b + 456
ay:
	kB = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kC
	goto b
az:
	hV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hW
	Fn1867(m, b+2912, b+1768, 320, 1208712)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if hX&4294967167 != 67 {
		goto p
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hZ
	Fn1867(m, b+3456, b+1752, 320, 1208784)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = h3
	Fn1867(m, b+2896, b+1736, 97672, 1208856)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cA
	h4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = h5
	Fn1867(m, b+2880, b+1720, 97680, 1208928)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ac
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ac
	if ac == 0 {
		goto t
	}
	if ac != 7 {
		goto aA
	}
	mb = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	if base.I32_trunc_sat_f64_u(mb) == 0 {
		goto t
	}
aA:
	ff = *(*int32)(unsafe.Add(a, _consts[39]))
	if ff != 0 {
		dV = float64(57232)
		goto aB
	}
	fg = Fn645(m)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	dV = base.F64_convert_i32_u(fg)
aB:
	cD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = dV
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cE
	cF = 4681430789756289024
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cD
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cE
	Fn807(m, b+2864, b+1704, b+1688, 597382131)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(l5))) = h8
	fj = *(*int32)(unsafe.Add(a, _consts[39]))
	if fj != 0 {
		dW = float64(57232)
		goto aC
	}
	fk = Fn645(m)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dW = base.F64_convert_i32_u(fk)
aC:
	cG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = dW
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cH
	cI = 4681430789756289024
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cI
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cG
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ad
	Fn810(m, b+2800, b+1672, b+1656, b+1640, 597382131)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ib
	Fn1867(m, b+3408, b+1624, 97320, 1209000)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = id
	fo = *(*int32)(unsafe.Add(a, _consts[39]))
	if fo != 0 {
		dX = float64(57232)
		goto aD
	}
	fp = Fn645(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	dX = base.F64_convert_i32_u(fp)
aD:
	cJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = dX
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cK
	cL = 4681430789756289024
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cJ
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cK
	ig = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ih
	Fn810(m, b+2768, b+1608, b+1592, b+1576, 597382131)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cM
	cN = 4681450580965588992
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cN
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cM
	Fn1161(m, b+3312, b+1560, b+1544)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(cO+-1) {
		goto aE
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	dZ = float64(0)
	if base.F64_gt(dY, dZ)|base.F64_lt(dY, dZ) == 1 {
		goto T
	}
u:
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cR
	cS = 4681018472895873024
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cS
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cR
	Fn1173(m, b+2720, b+1480, b+1464)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(l5))) = it
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bb
	cT = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cT
	iu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iv
	F = b + 1448
	u = b + 1432
	fy = m.G0
	g = fy - 32
	m.G0 = g
	cU = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if cU != bb {
		goto aF
	}
	iw = *(*int64)(unsafe.Add(a, uint32(u)+8))
	mc = *(*float64)(unsafe.Add(a, uint32(F)))
	md = *(*float64)(unsafe.Add(a, uint32(u)))
	T = base.B2i32(iw == 1) & base.F64_eq(mc, md)
v:
	m.G0 = g + 32
	if T != 0 {
		goto aG
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if iB != 1 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	mg = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_add(mg, float64(1))
aI:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iJ
	Fn1188(m, b+2640, b+1384, b+1368)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = iL
aG:
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cX
	cY = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cY
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cX
	Fn1173(m, b+2624, b+1352, b+1336)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l5))) = iP
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bc
	cZ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cZ
	iQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iR
	G = b + 1320
	v = b + 1304
	fD = m.G0
	h = fD - 32
	m.G0 = h
	c0 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if c0 != bc {
		goto aJ
	}
	iS = *(*int64)(unsafe.Add(a, uint32(v)+8))
	mh = *(*float64)(unsafe.Add(a, uint32(G)))
	mi = *(*float64)(unsafe.Add(a, uint32(v)))
	H = base.B2i32(iS == 1) & base.F64_eq(mh, mi)
w:
	m.G0 = h + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 2
	if H != 0 {
		goto aK
	}
	d2 = float64(1)
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = d2
	if H != 0 {
		goto aM
	}
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c1
	c2 = 4681018472895873024
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c2
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c1
	iZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i0
	Fn1189(m, b+2576, b+1288, b+1272, b+1256)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = i1
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l5))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c3
	i2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = i2
aM:
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bd
	c4 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c4
	i3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i4
	I = b + 1240
	w = b + 1224
	fG = m.G0
	i = fG - 32
	m.G0 = i
	c5 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if c5 != bd {
		goto aN
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	ml = *(*float64)(unsafe.Add(a, uint32(I)))
	mm = *(*float64)(unsafe.Add(a, uint32(w)))
	U = base.B2i32(i5 == 1) & base.F64_eq(ml, mm)
x:
	m.G0 = i + 32
	if U == 0 {
		goto aO
	}
	bs = float64(0)
	be = 195
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+3288)) = bs
	*(*float64)(unsafe.Add(a, uint32(l5))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = be
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = be
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c9
	da = 4681018472895873024
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = da
	jf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c9
	Fn1190(m, b+2496, b+1160, b+1144)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dc
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bf
	dd = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = db
	J = b + 1128
	x = b + 1112
	fK = m.G0
	j = fK - 32
	m.G0 = j
	de = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if de != bf {
		goto aQ
	}
	jh = *(*int64)(unsafe.Add(a, uint32(x)+8))
	mq = *(*float64)(unsafe.Add(a, uint32(J)))
	mr = *(*float64)(unsafe.Add(a, uint32(x)))
	V = base.B2i32(jh == 1) & base.F64_eq(mq, mr)
y:
	m.G0 = j + 32
	if V == 0 {
		goto aR
	}
	jm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jn
aS:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(l5))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = -4616189618054758400
	jz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jC
	Fn1173(m, b+2400, b+1032, b+1016)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jG
	K = b + 1000
	y = b + 984
	fP = m.G0
	k = fP - 32
	m.G0 = k
	dh = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if dh != 1 {
		goto aT
	}
	jH = *(*int64)(unsafe.Add(a, uint32(y)+8))
	mv = *(*float64)(unsafe.Add(a, uint32(K)))
	mw = *(*float64)(unsafe.Add(a, uint32(y)))
	W = base.B2i32(jH == 1) & base.F64_eq(mv, mw)
z:
	m.G0 = k + 32
	if W != 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aC < 6 {
		goto A
	}
	mz = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(aC == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mz) == 0) != 0 {
		goto A
	}
	if aC|128 == 195 {
		goto A
	}
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = di
	dj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dj
	jM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = di
	Fn795(m, b+2384, b+968, b+952)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jP
aU:
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dk
	dl = 4681018472895873024
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dl
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jT
	Fn740(m, b+3376, b+936, b+920)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto P
I:
	if bU == 0 {
		goto aV
	}
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = e0 + -1
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cw
	cx = 4681447832186519552
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	Fn128(m, b+2992, l2, b+184)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hu
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e2 == 0 {
		goto aW
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hy
	av = b + 168
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if aw < 6 {
		goto U
	}
	if aw&2147483519 == 67 {
		goto U
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.B2i32(aw != 7)|base.B2i32(base.I32_trunc_sat_f64_u(l9) != 0) != 0 {
		ax = av
		goto aX
	}
U:
	ax = b + 152
aX:
	hz = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hA
	goto b
ag:
	if ae != 33 {
		goto aY
	}
	gB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gC
	q = b + 3216
	ef = 0
	eg = m.G0
	d = eg - 48
	m.G0 = d
	by = *(*int32)(unsafe.Add(a, _consts[10]))
	lR = *(*float64)(unsafe.Add(a, uint32(b+2136)))
	ai = by + base.I32_trunc_sat_f64_u(lR)
	eh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eh == ef {
		goto aZ
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if ei != 0 {
		goto a0
	}
aZ:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ce
f:
	cg = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cg
	gD = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gD
	bz = base.I32_wrap_i64(cg)
	if bz == 33 {
		goto a1
	}
	if bz != 6 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665131079630323712
V:
	m.G0 = d + 48
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gH
	bA = b + 2120
	bB = 7648
	bC = 8
	ch = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	if ch&-129 == 67 {
		goto a3
	}
	B = 0
g:
	bi = base.F64_convert_i32_s(B)
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = bi
	if base.F64_eq(bi, float64(0)) != 0 {
		goto a5
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gN
	Fn1867(m, b+3200, b+408, 328, 1207056)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bj
	if 1 < uint64(a6+-1) {
		goto a6
	}
	dN = float64(0)
	if base.F64_gt(bj, dN)|base.F64_lt(bj, dN) == 1 {
		goto W
	}
	goto c
ah:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gA
	goto b
aY:
	if ae == 6 {
		goto a7
	}
	dM = float64(0)
a8:
	bi = dM
	goto a4
a0:
	ej = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	o = *(*int64)(unsafe.Add(a, uint32(by+ej)))
	if o == 0 {
		cf = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = cf
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = cf
		goto f
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto f
	}
	if o&4398046511104 != 0 {
		Fn1739(m, d+32, o)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
a2:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665148671816368128
	goto V
a1:
	gE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gF
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	lS = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lS))
	goto V
a3:
	lT = *(*float64)(unsafe.Add(a, uint32(bA)))
	aj = base.I32_trunc_sat_f64_u(lT)
	if bB == aj {
		B = 1
		goto g
	}
	ek = 0
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = ak + aj
	el = *(*int32)(unsafe.Add(a, uint32(al)))
	if el != bC {
		goto a9
	}
	if ch == 195 {
		goto ba
	}
	em = Fn1848(m, bB, aj, bC)
	a = m.M
	B = em
	goto g
a9:
	B = ek
	goto g
ba:
	gI = *(*int64)(unsafe.Add(a, uint32(al+4)))
	gJ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[34])))
	gK = *(*int64)(unsafe.Add(a, uint32(al+4)))
	gL = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[34])))
	B = base.B2i32(gI == gJ) & base.B2i32(gK == gL)
	goto g
a7:
	dM = float64(1)
	goto a8
a5:
	ao = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ao != 33 {
		goto bb
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g1
	r = b + 3120
	ex = 0
	ey = m.G0
	e = ey - 48
	m.G0 = e
	bD = *(*int32)(unsafe.Add(a, _consts[10]))
	lU = *(*float64)(unsafe.Add(a, uint32(b+2104)))
	ap = bD + base.I32_trunc_sat_f64_u(lU)
	ez = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ez == ex {
		goto bc
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if eA != 0 {
		goto bd
	}
bc:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cl
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cl
h:
	cn = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cn
	g2 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g2
	bE = base.I32_wrap_i64(cn)
	if bE == 33 {
		goto be
	}
	if bE != 6 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665131079630323712
X:
	m.G0 = e + 48
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g6
	bF = b + 2088
	bG = 7664
	bH = 6
	co = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	if co&-129 == 67 {
		goto bg
	}
	C = 0
i:
	bm = base.F64_convert_i32_s(C)
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = bm
	if base.F64_eq(bm, float64(0)) != 0 {
		goto p
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eJ != 7 {
		goto bi
	}
	lX = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(lX) == 0 {
		goto p
	}
bi:
	g7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = g8
	Fn1867(m, b+3104, b+2072, 67896, 1208352)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bn = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 37
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = a9
	bo = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = bo
	eL = *(*int32)(unsafe.Add(a, _consts[10]))
	s = eL + l2
	bp = *(*float64)(unsafe.Add(a, uint32(s)+904))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.I64_extend_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bp
	if a9 != 1 {
		goto bj
	}
	if P != 1 {
		goto j
	}
	if base.F64_eq(bo, bp) != 0 {
		goto l
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 37
	bq = *(*float64)(unsafe.Add(a, uint32(s)+936))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.I64_extend_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bq
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if cp != 1 {
		goto bk
	}
	if Q != 1 {
		goto k
	}
	if base.F64_eq(dU, bq) != 0 {
		goto m
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = bn
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+960)))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cq
	lY = *(*float64)(unsafe.Add(a, uint32(s)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = lY
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cq
	D = b + 1832
	t = b + 1816
	eO = m.G0
	f = eO - 32
	m.G0 = f
	cr = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if cr != 1 {
		goto bl
	}
	hk = *(*int64)(unsafe.Add(a, uint32(t)+8))
	lZ = *(*float64)(unsafe.Add(a, uint32(D)))
	l6 = *(*float64)(unsafe.Add(a, uint32(t)))
	R = base.B2i32(hk == 1) & base.F64_eq(lZ, l6)
B:
	m.G0 = f + 32
	if R == 0 {
		goto az
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ct
	Fn1867(m, b+3456, b+1800, 67928, 1208568)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hs
	Fn1867(m, b+3040, b+1784, 67912, 1208640)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = 0
	bM = *(*int32)(unsafe.Add(a, _consts[7]))
	bN = bM + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = bN
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cu
	eT = *(*int32)(unsafe.Add(a, _consts[8]))
	if bM < eT {
		bR = bN
		goto Y
	}
	eU = 0
	bO = *(*int32)(unsafe.Add(a, _consts[7]))
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	if bO <= at {
		bP = at
		goto bm
	}
	au = at
bn:
	if au != 0 {
		goto bo
	}
	E = 8
bp:
	if E < bO {
		au = E
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = E
	bP = E
bm:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[9]))
	bQ = Fn386(m, eW, bP*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = bQ
	if bQ != 0 {
		goto bq
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	gQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gR
	Fn1867(m, b+3456, b+376, 328, 1207128)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gT
	Fn1867(m, b+3440, b+360, 67296, 1207200)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if 1 < uint64(ci+-1) {
		goto br
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) != 1 {
		goto c
	}
bs:
	cj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cj
	ck = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ck
	gW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cj
	Fn129(m, b+3184, l2, b+328, b+312)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = gZ
	goto L
a6:
	if a6 == 0 {
		goto c
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gP
	am = b + 392
	a7 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if a7 != 1 {
		goto bt
	}
	dO = *(*float64)(unsafe.Add(a, uint32(am)))
	dP = float64(0)
	N = base.F64_gt(dO, dP) | base.F64_lt(dO, dP)
C:
	if N == 0 {
		goto c
	}
	goto W
bt:
	bk = *(*float64)(unsafe.Add(a, uint32(am)))
	if a7&-129 == 67 {
		eo = 0
		ep = *(*int32)(unsafe.Add(a, _consts[10]))
		eq = *(*int32)(unsafe.Add(a, uint32(ep+base.I32_trunc_sat_f64_u(bk))))
		N = base.B2i32(eq != eo)
		goto C
	}
	if a7 == 4 {
		N = base.F64_ne(bk, float64(0))
		goto C
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(bk) != 0)
	goto C
br:
	if ci == 0 {
		goto c
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gV
	an = b + 344
	a8 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if a8 != 1 {
		goto bu
	}
	dS = *(*float64)(unsafe.Add(a, uint32(an)))
	dT = float64(0)
	O = base.F64_gt(dS, dT) | base.F64_lt(dS, dT)
D:
	if O == 0 {
		goto c
	}
	goto bs
bu:
	bl = *(*float64)(unsafe.Add(a, uint32(an)))
	if a8&-129 == 67 {
		et = 0
		eu = *(*int32)(unsafe.Add(a, _consts[10]))
		ev = *(*int32)(unsafe.Add(a, uint32(eu+base.I32_trunc_sat_f64_u(bl))))
		O = base.B2i32(ev != et)
		goto D
	}
	if a8 == 4 {
		O = base.F64_ne(bl, float64(0))
		goto D
	}
	O = base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0)
	goto D
bb:
	bm = base.F64_convert_i32_u(base.B2i32(2 < uint32(ao&-5)) & base.B2i32(ao&-129 != 67))
	goto bh
bd:
	eB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bD+eB)))
	if p == 0 {
		cm = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cm
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cm
		goto h
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
		goto h
	}
	if p&4398046511104 != 0 {
		Fn1739(m, e+32, p)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto h
bf:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665148671816368128
	goto X
be:
	g3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g4
	Fn732(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	lV = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lV))
	goto X
bg:
	lW = *(*float64)(unsafe.Add(a, uint32(bF)))
	aq = base.I32_trunc_sat_f64_u(lW)
	if bG == aq {
		C = 1
		goto i
	}
	eC = 0
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = ar + aq
	eD = *(*int32)(unsafe.Add(a, uint32(as)))
	if eD != bH {
		goto bv
	}
	if co == 195 {
		goto bw
	}
	eE = Fn1848(m, bG, aq, bH)
	a = m.M
	C = eE
	goto i
bv:
	C = eC
	goto i
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(as+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[31])))
	eH = *(*int32)(unsafe.Add(a, uint32(as+6)))
	eI = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	C = base.B2i32(eF == eG) & base.B2i32(eH == eI)
	goto i
bj:
	bI = base.I32_wrap_i64(a9)
	if bI&-129 != 67 {
		goto bx
	}
	if P&127 == 67 {
		goto by
	}
bx:
	if bI != P {
		goto j
	}
	if base.I32_trunc_sat_f64_u(bo) != base.I32_trunc_sat_f64_u(bp) {
		goto j
	}
	goto l
by:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hc
	eM = Fn1850(m, b+2056, b+2040)
	a = m.M
	if eM != 0 {
		goto l
	}
	goto j
bk:
	bJ = base.I32_wrap_i64(cp)
	if bJ&-129 != 67 {
		goto bz
	}
	if Q&127 == 67 {
		goto bA
	}
bz:
	if bJ != Q {
		goto k
	}
	if base.I32_trunc_sat_f64_u(dU) != base.I32_trunc_sat_f64_u(bq) {
		goto k
	}
	goto m
bA:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hg
	eN = Fn1850(m, b+1944, b+1928)
	a = m.M
	if eN != 0 {
		goto m
	}
	goto k
bl:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = base.I32_wrap_i64(cr)
	if bL&-129 != 67 {
		goto bB
	}
	if bK&-129 == 67 {
		hl = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = hl
		hm = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = hm
		hn = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(f))) = hn
		ho = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ho
		eP = Fn1850(m, f+16, f)
		a = m.M
		R = eP
		goto B
	}
bB:
	if bL != bK {
		R = 0
		goto B
	}
	l7 = *(*float64)(unsafe.Add(a, uint32(D)))
	l8 = *(*float64)(unsafe.Add(a, uint32(t)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(l7) == base.I32_trunc_sat_f64_u(l8))
	goto B
Y:
	eY = *(*int32)(unsafe.Add(a, _consts[9]))
	bS = eY + bR*164 + -164
	bT = b + 2156
	if bT == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	bU = 0
	goto I
bq:
	eX = *(*int32)(unsafe.Add(a, _consts[7]))
	bR = eX
	goto Y
bo:
	E = au << 1
	goto bp
bC:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cz
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hE
	Fn1159(m, b+3024, b+136, b+120, b+104)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(l5))) = hG
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = e5 + -1
	e6 = *(*int32)(unsafe.Add(a, _consts[26]))
	e7 = Fn1738(m, e4, 6)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, _consts[10]))
	bV = e7 + e8
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bV))) = e6 + 240
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	hJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hK
	Fn132(m, b+2960, b+88, l2, b+72, b+56, b+40)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hM
	fa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fa == 0 {
		goto bD
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hQ
	ay = b + 24
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az < 6 {
		goto Z
	}
	if az&2147483519 == 67 {
		goto Z
	}
	ma = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(az != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ma) != 0) != 0 {
		aA = ay
		goto bE
	}
Z:
	aA = b + 8
bE:
	hR = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hS
	goto b
aW:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hC
	goto b
bD:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hU
	goto b
t:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jV
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(dm+-1) {
		goto bF
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) == 1 {
		goto aa
	}
	goto o
T:
	cP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cP
	cQ = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cQ
	im = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cP
	Fn1188(m, b+3344, b+1512, b+1496)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ip
	goto u
aE:
	if cO == 0 {
		goto u
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = il
	aB = b + 1528
	ba = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if ba != 1 {
		goto bG
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(aB)))
	d1 = float64(0)
	S = base.F64_gt(d0, d1) | base.F64_lt(d0, d1)
E:
	if S == 0 {
		goto u
	}
	goto T
bG:
	br = *(*float64)(unsafe.Add(a, uint32(aB)))
	if ba&-129 == 67 {
		ft = 0
		fu = *(*int32)(unsafe.Add(a, _consts[10]))
		fv = *(*int32)(unsafe.Add(a, uint32(fu+base.I32_trunc_sat_f64_u(br))))
		S = base.B2i32(fv != ft)
		goto E
	}
	if ba == 4 {
		S = base.F64_ne(br, float64(0))
		goto E
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(br) != 0)
	goto E
aF:
	bW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bX = base.I32_wrap_i64(cU)
	if bX&-129 != 67 {
		goto bH
	}
	if bW&-129 == 67 {
		ix = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = ix
		iy = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = iy
		iz = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(g))) = iz
		iA = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = iA
		fz = Fn1850(m, g+16, g)
		a = m.M
		T = fz
		goto v
	}
bH:
	if bX != bW {
		T = 0
		goto v
	}
	me = *(*float64)(unsafe.Add(a, uint32(F)))
	mf = *(*float64)(unsafe.Add(a, uint32(u)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(me) == base.I32_trunc_sat_f64_u(mf))
	goto v
aH:
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cV
	cW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cW
	iC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cV
	Fn1037(m, b+2672, b+1416, b+1400)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = iF
	goto aI
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = base.I32_wrap_i64(c0)
	if bZ&-129 != 67 {
		goto bI
	}
	if bY&-129 == 67 {
		iT = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = iT
		iU = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = iU
		iV = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(h))) = iV
		iW = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = iW
		fE = Fn1850(m, h+16, h)
		a = m.M
		H = fE
		goto w
	}
bI:
	if bZ != bY {
		H = 0
		goto w
	}
	mj = *(*float64)(unsafe.Add(a, uint32(G)))
	mk = *(*float64)(unsafe.Add(a, uint32(v)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(mj) == base.I32_trunc_sat_f64_u(mk))
	goto w
aK:
	d2 = float64(0)
	goto aL
aN:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b1 = base.I32_wrap_i64(c5)
	if b1&-129 != 67 {
		goto bJ
	}
	if b0&-129 == 67 {
		i6 = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = i6
		i7 = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = i7
		i8 = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(i))) = i8
		i9 = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = i9
		fH = Fn1850(m, i+16, i)
		a = m.M
		U = fH
		goto x
	}
bJ:
	if b1 != b0 {
		U = 0
		goto x
	}
	mn = *(*float64)(unsafe.Add(a, uint32(I)))
	mo = *(*float64)(unsafe.Add(a, uint32(w)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(mn) == base.I32_trunc_sat_f64_u(mo))
	goto x
aO:
	c6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c6
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c7
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c6
	jc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jd
	Fn1176(m, b+2528, b+1208, b+1192, b+1176)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c8
	je = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = je
	mp = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bs = mp
	be = c8
	goto aP
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = base.I32_wrap_i64(de)
	if b3&-129 != 67 {
		goto bK
	}
	if b2&-129 == 67 {
		ji = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = ji
		jj = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = jj
		jk = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(j))) = jk
		jl = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = jl
		fL = Fn1850(m, j+16, j)
		a = m.M
		V = fL
		goto y
	}
bK:
	if b3 != b2 {
		V = 0
		goto y
	}
	ms = *(*float64)(unsafe.Add(a, uint32(J)))
	mt = *(*float64)(unsafe.Add(a, uint32(x)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(ms) == base.I32_trunc_sat_f64_u(mt))
	goto y
aR:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if jo != 1 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	mu = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_add(mu, float64(1))
bM:
	jr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ju
	Fn1188(m, b+2432, b+1064, b+1048)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jw
	goto aS
bL:
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = df
	dg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = dg
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = df
	Fn1037(m, b+3248, b+1096, b+1080)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto bM
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b5 = base.I32_wrap_i64(dh)
	if b5&-129 != 67 {
		goto bN
	}
	if b4&-129 == 67 {
		jI = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = jI
		jJ = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = jJ
		jK = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(k))) = jK
		jL = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = jL
		fQ = Fn1850(m, k+16, k)
		a = m.M
		W = fQ
		goto z
	}
bN:
	if b5 != b4 {
		W = 0
		goto z
	}
	mx = *(*float64)(unsafe.Add(a, uint32(K)))
	my = *(*float64)(unsafe.Add(a, uint32(y)))
	W = base.B2i32(base.I32_trunc_sat_f64_u(mx) == base.I32_trunc_sat_f64_u(my))
	goto z
A:
	jQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jR
	goto aU
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+3400))
	if aE < 6 {
		goto F
	}
	mA = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	if base.B2i32(aE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mA) == 0) != 0 {
		goto F
	}
	if aE|128 == 195 {
		goto F
	}
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dn
	do = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = do
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dn
	Fn795(m, b+2336, b+888, b+872)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = j1
bO:
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dp
	dq = 4681455528767913984
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dq
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j5
	Fn740(m, b+3328, b+856, b+840)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+3336))
	if aF < 6 {
		goto G
	}
	mB = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.B2i32(aF == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mB) == 0) != 0 {
		goto G
	}
	if aF|128 == 195 {
		goto G
	}
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dr
	ds = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ds
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dr
	Fn795(m, b+2288, b+824, b+808)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = j9
bP:
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dt
	du = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = du
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dt
	Fn740(m, b+3440, b+792, b+776)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if ke != 1 {
		goto n
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if kf != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 1
	mC = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	mD = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_add(mC, mD)
	goto R
bF:
	if dm == 0 {
		goto o
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jX
	aD = b + 904
	bg = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if bg != 1 {
		goto bQ
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(aD)))
	d6 = float64(0)
	X = base.F64_gt(d5, d6) | base.F64_lt(d5, d6)
H:
	if X == 0 {
		goto o
	}
	goto aa
bQ:
	bt = *(*float64)(unsafe.Add(a, uint32(aD)))
	if bg&-129 == 67 {
		fT = 0
		fU = *(*int32)(unsafe.Add(a, _consts[10]))
		fV = *(*int32)(unsafe.Add(a, uint32(fU+base.I32_trunc_sat_f64_u(bt))))
		X = base.B2i32(fV != fT)
		goto H
	}
	if bg == 4 {
		X = base.F64_ne(bt, float64(0))
		goto H
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(bt) != 0)
	goto H
F:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = j3
	goto bO
G:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kb
	goto bP
q:
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dE
	dF = 4681209787919106048
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dF
	Fn128(m, b+3472, l2, b+648)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gb == 0 {
		goto bR
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kU
	aP = b + 632
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ < 6 {
		goto ab
	}
	if aQ&2147483519 == 67 {
		goto ab
	}
	mM = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(aQ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mM) != 0) != 0 {
		aR = aP
		goto bS
	}
ab:
	aR = b + 616
bS:
	kV = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kW
	goto b
at:
	b6 = base.I32_wrap_i64(bh)
	if b6&-129 != 67 {
		goto bT
	}
	if Y&127 == 67 {
		goto bU
	}
bT:
	if b6 != Y {
		goto d
	}
	if base.I32_trunc_sat_f64_u(d8) != base.I32_trunc_sat_f64_u(bu) {
		goto d
	}
	goto q
bU:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kk
	f1 = Fn1850(m, b+680, b+664)
	a = m.M
	if f1 != 0 {
		goto q
	}
	goto d
r:
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dC
	dD = 4679463763454197760
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dD
	Fn128(m, b+3472, l2, b+568)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f9 == 0 {
		goto bV
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kM
	aM = b + 552
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if aN < 6 {
		goto ac
	}
	if aN&2147483519 == 67 {
		goto ac
	}
	mL = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(aN != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mL) != 0) != 0 {
		aO = aM
		goto bW
	}
ac:
	aO = b + 536
bW:
	kN = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kO
	goto b
au:
	b7 = base.I32_wrap_i64(dv)
	if b7&-129 != 67 {
		goto bX
	}
	if Z&127 == 67 {
		goto bY
	}
bX:
	if b7 != Z {
		goto e
	}
	if base.I32_trunc_sat_f64_u(d9) != base.I32_trunc_sat_f64_u(bv) {
		goto e
	}
	goto r
bY:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ko
	f2 = Fn1850(m, b+600, b+584)
	a = m.M
	if f2 != 0 {
		goto r
	}
	goto e
av:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b9 = base.I32_wrap_i64(dx)
	if b9&-129 != 67 {
		goto bZ
	}
	if b8&-129 == 67 {
		kt = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = kt
		ku = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = ku
		kv = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(l))) = kv
		kw = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = kw
		f4 = Fn1850(m, l+16, l)
		a = m.M
		aa = f4
		goto s
	}
bZ:
	if b9 != b8 {
		aa = 0
		goto s
	}
	mH = *(*float64)(unsafe.Add(a, uint32(L)))
	mI = *(*float64)(unsafe.Add(a, uint32(A)))
	aa = base.B2i32(base.I32_trunc_sat_f64_u(mH) == base.I32_trunc_sat_f64_u(mI))
	goto s
aw:
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f7 == 0 {
		goto b0
	}
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dA
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dB
	kF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kG
	aJ = b + 440
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK < 6 {
		goto ad
	}
	if aK&2147483519 == 67 {
		goto ad
	}
	mK = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(aK != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mK) != 0) != 0 {
		aL = aJ
		goto b1
	}
ad:
	aL = b + 424
b1:
	kH = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kI
	goto b
ax:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kE
	goto b
b0:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bV:
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kQ
	goto b
bR:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kY
	goto b
ar:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = le
	goto b
ap:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lq
	goto b
an:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lC
	goto b
ak:
	ca = int32(lN)
	m.G0 = b
	cb = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = b + 2156
	cd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if cd == 0 {
		goto ae
	}
	if cc == 0 {
		goto ae
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if gp == cc {
		goto b2
	}
	a5 = 0
b3:
	if a5 != 0 {
		goto b4
	}
	Fn22(m, a4, cb)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	bw = a5
	bx = cb
	goto af
ae:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	a5 = cd
	goto b3
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, wR, wS, b, c, aB, fr, d, wT, bI, jf, wU, wV, jg, fs, wW int32
	var jh, t, wX, ji, dB, ft, aC, wY, wZ, w0, w1, w2, w3, w4, bJ, jj int32
	var fu, w5, jk, jl, w6, w7, w8, jm, jn, jo, jp, fv, w9, jq, u, xa int32
	var jr, dC, fw, aD, xb, xc, xd, xe, xf, xg, xh, bK, js, fx, xi, jt int32
	var ju, xj, xk, xl, xm, jv, xn, xo, jw, fy, xp, jx, v, xq, jy, dD int32
	var fz, aE, xr, xs, xt, xu, xv, xw, xx, bL, jz, fA, xy, jA, jB, xz int32
	var xA, xB, xC, jC, jD, jE, fB, xD, jF, w, xE, jG, dE, fC, aF, xF int32
	var xG, xH, xI, xJ, xK, xL, bM, jH, fD, xM, jI, jJ, xN, xO, jK, jL int32
	var xP, xQ, jM, fE, xR, jN, x, xS, jO, dF, fF, aG, xT, xU, xV, xW int32
	var xX, xY, xZ, bN, jP, fG, x0, jQ, jR, x1, x2, x3, x4, jS, jT, jU int32
	var fH, x5, jV, y, x6, jW, dG, fI, aH, x7, x8, x9, ya, yb, yc, yd int32
	var bO, jX, fJ, ye, jY, jZ, yf, yg, yh, yi, fK, dH, dI, j0, yj, yk int32
	var j1, fL, yl, j2, z, ym, j3, dJ, fM, aI, yn, yo, yp, yq, yr, ys int32
	var yt, bP, j4, fN, yu, j5, j6, yv, yw, yx, yy, yz, dK, j7, fO, j8 int32
	var yA, yB, j9, ka, yC, kb, kc, yD, yE, yF, kd, fP, ke, yG, yH, yI int32
	var kf, yJ, yK, yL, kg, fQ, kh, ki, yM, kj, yN, yO, yP, kk, fR, kl int32
	var km, yQ, dL, kn, yR, ko, yS, yT, kp, fS, yU, kq, A, yV, kr, dM int32
	var fT, aJ, yW, yX, yY, yZ, y0, y1, y2, bQ, ks, fU, y3, kt, ku, y4 int32
	var y5, y6, y7, kv, fV, kw, kx, fW, y8, ky, B, y9, kz, dN, fX, aK int32
	var za, zb, zc, zd, ze, zf, zg, bR, kA, fY, zh, kB, kC, zi, zj, dO int32
	var zk, dP, kD, kE, kF, kG, zl, bS, kH, kI, kJ, kK, zm, kL, zn, kM int32
	var fZ, zo, kN, f0, kO, zp, zq, kP, f1, zr, kQ, C, zs, kR, dQ, f2 int32
	var aL, zt, zu, zv, zw, zx, zy, zz, bT, kS, f3, zA, kT, kU, zB, zC int32
	var zD, zE, zF, kV, zG, zH, kW, f4, zI, kX, D, zJ, kY, dR, f5, aM int32
	var zK, zL, zM, zN, zO, zP, zQ, bU, kZ, f6, zR, k0, k1, zS, zT, zU int32
	var zV, zW, k2, k3, k4, k5, k6, zX, zY, k7, f7, zZ, k8, E, z0, k9 int32
	var dS, f8, aN, z1, z2, z3, z4, z5, z6, z7, bV, la, f9, z8, lb, lc int32
	var z9, Aa, Ab, Ac, dT, Ad, ld, le, aO, ga, Ae, Af, Ag, lf, Ah, lg int32
	var Ai, Aj, lh, Ak, li, gb, Al, lj, F, Am, lk, dU, gc, aP, An, Ao int32
	var Ap, Aq, Ar, As, At, bW, ll, gd, Au, lm, ln, Av, Aw, Ax, lo, Ay int32
	var Az, aQ, ge, lp, lq, lr, ls, AA, AB, lt, gf, AC, lu, G, AD, lv int32
	var dV, gg, aR, AE, AF, AG, AH, AI, AJ, AK, bX, lw, gh, AL, lx, ly int32
	var AM, AN, lz, AO, bY, lA, aS, AP, AQ, AR, lB, AS, lC, lD, lE, lF int32
	var AT, AU, lG, gi, AV, lH, H, AW, lI, dW, gj, aT, AX, AY, AZ, A0 int32
	var A1, A2, A3, bZ, lJ, gk, A4, lK, lL, A5, A6, lM, lN, A7, lO, gl int32
	var A8, A9, lP, Ba, Bb, lQ, gm, Bc, lR, I, Bd, lS, dX, gn, aU, Be int32
	var Bf, Bg, Bh, Bi, Bj, Bk, b0, lT, gp, Bl, lU, lV, Bm, Bn, Bo, lW int32
	var Bp, lX, lY, lZ, gq, Bq, l3, J, Br, l4, dY, gr, aV, Bs, Bt, Bu int32
	var Bv, Bw, Bx, By, b1, l5, gs, Bz, l6, l7, BA, BB, l8, l9, ma, BC int32
	var BD, mb, gt, BE, mc, K, BF, md, dZ, gu, aW, BG, BH, BI, BJ, BK int32
	var BL, BM, b2, me, gv, BN, mf, mg, BO, BP, BQ, BR, mh, mi, mj, gw int32
	var BS, mk, L, BT, ml, d0, gx, aX, BU, BV, BW, BX, BY, BZ, B0, b3 int32
	var mm, gy, B1, mn, mo, B2, B3, mp, mq, B4, mr, gz, B5, ms, N, B6 int32
	var mt, d1, gA, aY, B7, B8, B9, Ca, Cb, Cc, Cd, b4, mu, gB, Ce, mv int32
	var mw, Cf, Cg, Ch, Ci, mx, Cj, my, Ck, Cl, mz, gC, Cm, mA, O, Cn int32
	var mB, d2, gD, aZ, Co, Cp, Cq, Cr, Cs, Ct, Cu, b5, mC, gE, Cv, mD int32
	var mE, Cw, Cx, Cy, Cz, mF, mG, mH, gF, CA, mI, P, CB, mJ, d3, gG int32
	var a0, CC, CD, CE, CF, CG, CH, CI, b6, mK, gH, CJ, mL, mM, CK, CL int32
	var mN, mO, CM, mP, gI, CN, mQ, Q, CO, mR, d4, gJ, a1, CP, CQ, CR int32
	var CS, CT, CU, CV, b7, mS, gK, CW, mT, mU, CX, CY, CZ, mV, C0, C1 int32
	var mW, C2, mX, C3, mY, mZ, d5, m0, C4, C5, m1, gL, C6, m2, R, C7 int32
	var m3, d6, gM, a2, C8, C9, Da, Db, Dc, Dd, De, b8, m4, gN, Df, m5 int32
	var m6, Dg, Dh, Di, Dj, m7, m8, m9, gO, Dk, na, S, Dl, nb, d7, gP int32
	var a3, Dm, Dn, Do, Dp, Dq, Dr, Ds, b9, nc, gQ, Dt, nd, ne, Du, Dv int32
	var Dw, nf, Dx, ng, nh, ni, gR, Dy, nj, T, Dz, nk, d8, gS, a4, DA int32
	var DB, DC, DD, DE, DF, DG, ca, nl, gT, DH, nm, nn, DI, DJ, DK, gU int32
	var no, DL, np, d9, nq, DM, nr, gV, DN, ns, U, DO, nt, ea, gW, a5 int32
	var DP, DQ, DR, DS, DT, DU, DV, cb, nu, gX, DW, nv, nw, DX, DY, DZ int32
	var D0, nx, D1, ny, D2, D3, nz, gY, D4, nA, V, D5, nB, eb, gZ, a6 int32
	var D6, D7, D8, D9, Ea, Eb, Ec, cc, nC, g0, Ed, nD, nE, Ee, Ef, Eg int32
	var Eh, Ei, nF, nG, ec, Ej, Ek, El, Em, nH, En, nI, nJ, cd, ed, nK int32
	var ee, g1, nL, g2, Eo, nM, Ep, nN, nO, ef, nP, Eq, Er, nQ, g3, Es int32
	var nR, W, Et, nS, eg, g4, a7, Eu, Ev, Ew, Ex, Ey, Ez, EA, ce, nT int32
	var g5, EB, nU, nV, EC, ED, EE, EF, g6, nW, nX, g7, EG, nY, X, EH int32
	var nZ, eh, g8, a8, EI, EJ, EK, EL, EM, EN, EO, cf, n0, g9, EP, n1 int32
	var n2, EQ, ER, ES, ET, n3, n4, ei, n5, EU, n6, ha, EV, n7, Y, EW int32
	var n8, ej, hb, a9, EX, EY, EZ, E0, E1, E2, E3, cg, n9, hc, E4, oa int32
	var ob, E5, E6, E7, E8, E9, oc, Fa, Fb, od, hd, Fc, oe, Z, Fd, of int32
	var ek, he, ba, Fe, Ff, Fg, Fh, Fi, Fj, Fk, ch, og, hf, Fl, oh, oi int32
	var Fm, Fn, Fo, Fp, Fq, oj, el, ok, Fr, ol, hg, Fs, om, aa, Ft, on int32
	var em, hh, bb, Fu, Fv, Fw, Fx, Fy, Fz, FA, ci, oo, hi, FB, op, oq int32
	var FC, FD, FE, FF, or, os, en, FG, FH, FI, ot, ou, FJ, ov, ow, eo int32
	var FK, FL, FM, ox, hj, FN, oy, oz, oA, hk, cj, oB, oC, ep, eq, hl int32
	var hm, oD, hn, ck, oE, oF, er, FO, FP, FQ, ho, oG, oH, oI, oJ, oK int32
	var oL, oM, FR, oN, oO, FS, es, hp, bc, oP, FT, FU, oQ, ab, et, k int32
	var o, hq, oR, eu, FV, FW, oS, FX, oT, oU, FY, FZ, oV, ev, oW, F0 int32
	var F1, F2, oX, hr, oY, F3, F4, F5, oZ, F6, F7, o0, hs, o1, F8, F9 int32
	var Ga, o2, Gb, Gc, o3, ht, o4, o5, Gd, o6, o7, o8, o9, Ge, Gf, pa int32
	var hu, pb, pc, Gg, pd, Gh, Gi, pe, hv, pf, pg, Gj, ph, pi, Gk, Gl int32
	var Gm, pj, hw, pk, Gn, Go, Gp, pl, Gq, pm, Gr, Gs, Gt, pn, hx, po int32
	var Gu, Gv, Gw, pp, Gx, Gy, Gz, pq, hy, pr, GA, GB, GC, ps, GD, GE int32
	var GF, pt, hz, pu, GG, GH, GI, ew, pv, GJ, GK, pw, hA, GL, px, ac int32
	var GM, py, ex, hB, bd, GN, GO, GP, GQ, GR, GS, GT, cl, pz, hC, GU int32
	var pA, pB, GV, GW, GX, pC, pD, pE, hD, GY, pF, ad, GZ, pG, ey, hE int32
	var be, G1, G2, G3, G4, G5, G6, G7, cm, pH, hF, G8, pI, pJ, G9, Ha int32
	var pK, pL, pM, pN, pO, Hb, Hc, pP, hG, Hd, pQ, ae, He, pR, ez, hH int32
	var bf, Hf, Hg, Hh, Hi, Hj, Hk, Hl, cn, pS, hI, Hm, pT, pU, Hn, Ho int32
	var pV, hJ, pW, Hp, Hq, Hr, pX, hK, pY, pZ, Hs, Ht, p0, hL, hM, p1 int32
	var Hu, p2, Hv, Hw, p3, hN, Hx, p4, af, Hy, p5, eA, hO, bg, Hz, HA int32
	var HB, HC, HD, HE, HF, co, p6, hP, HG, p7, p8, HH, HI, eB, HJ, eC int32
	var p9, qa, qb, qc, HK, cp, qd, qe, qf, qg, HL, qh, HM, qi, hQ, HN int32
	var qj, hR, HO, eD, qk, HP, ql, qm, l, eE, HQ, eF, q, eG, HR, qn int32
	var HS, HT, HU, qo, qp, hS, hT, qq, eH, qr, HV, qs, hU, qt, HW, qu int32
	var qv, hV, qw, qx, qy, HX, HY, qz, qA, qB, bh, r, qC, HZ, H0, H1 int32
	var qD, hW, qE, H2, H3, H4, qF, H5, H6, H7, qG, hX, qH, H8, H9, Ia int32
	var qI, Ib, Ic, qJ, e, Id, hY, qK, qL, Ie, If, Ig, qM, Ih, Ii, qN int32
	var f, Ij, hZ, qO, qP, Ik, Il, Im, qQ, In, Io, h0, Ip, qR, h1, Iq int32
	var Ir, Is, qS, It, Iu, Iv, qT, h2, qU, Iw, Ix, Iy, qV, qW, Iz, IA int32
	var qX, h3, qY, qZ, IB, q0, IC, ID, IE, q1, h4, q2, q3, IF, IG, IH int32
	var II, h5, IJ, eI, p, IK, q4, IL, q5, q6, ag, q7, IM, IN, q8, h6 int32
	var IO, q9, ah, IP, ra, eJ, h7, bi, IQ, IR, IS, IT, IU, IV, IW, cq int32
	var rb, h8, IX, rc, rd, IY, IZ, I0, I1, re, rf, rg, h9, I2, rh, ai int32
	var I3, ri, eK, ia, bj, I4, I5, I6, I7, I8, I9, Ja, cr, rj, ib, Jb int32
	var rk, rl, Jc, Jd, rm, rn, ro, eL, Je, Jf, Jg, rp, Jh, Ji, rq, ic int32
	var Jj, rr, aj, Jk, rs, eM, id, bk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, cs int32
	var rt, ie, Js, ru, rv, Jt, Ju, Jv, Jw, rw, rx, ry, ig, Jx, rz, ak int32
	var Jy, rA, eN, ih, bl, Jz, JA, JB, JC, JD, JE, JF, ct, rB, ii, JG int32
	var rC, rD, JH, JI, rE, rF, JJ, rG, ij, JK, rH, al, JL, rI, eO, ik int32
	var bm, JM, JN, JO, JP, JQ, JR, JS, cu, rJ, il, JT, rK, rL, JU, JV int32
	var JW, rM, JX, rN, rO, rP, im, JY, rQ, am, JZ, rR, eP, in, bn, J0 int32
	var J1, J2, J3, J4, J5, J6, cv, rS, io, J7, rT, rU, J8, J9, rV, rW int32
	var rX, rY, rZ, r0, r1, Ka, Kb, r2, ip, Kc, r3, an, Kd, r4, eQ, iq int32
	var bo, Ke, Kf, Kg, Kh, Ki, Kj, Kk, cw, r5, ir, Kl, r6, r7, Km, Kn int32
	var r8, r9, eR, sa, Ko, sb, is, Kp, sc, ao, Kq, sd, eS, it, bp, Kr int32
	var Ks, Kt, Ku, Kv, Kw, Kx, cx, se, iu, Ky, sf, sg, Kz, KA, KB, KC int32
	var KD, sh, KE, KF, KG, si, iv, sj, KH, KI, KJ, sk, KK, KL, sl, iw int32
	var sm, sn, KM, so, KN, KO, KP, sp, ix, sq, KQ, KR, KS, sr, KT, KU int32
	var ss, g, KV, iy, st, su, KW, KX, KY, sv, KZ, K0, K1, sw, iz, sx int32
	var K2, K3, K4, sy, K5, K6, sz, iA, sA, sB, K7, sC, K8, K9, sD, h int32
	var La, iB, sE, sF, Lb, Lc, Ld, sG, Le, Lf, sH, iC, Lg, sI, ap, Lh int32
	var sJ, eT, iD, bq, Li, Lj, Lk, Ll, Lm, Ln, Lo, cy, sK, iE, Lp, sL int32
	var sM, Lq, Lr, Ls, Lt, sN, sO, sP, iF, Lu, sQ, aq, Lv, sR, eU, iG int32
	var br, Lw, Lx, Ly, Lz, LA, LB, LC, cz, sS, iH, LD, sT, sU, LE, LF int32
	var sV, sW, sX, LG, sY, iI, LH, sZ, ar, LI, s0, eV, iJ, bs, LJ, LK int32
	var LL, LM, LN, LO, LP, cA, s1, iK, LQ, s2, s3, LR, LS, s4, LT, LU int32
	var s5, LV, LW, s6, iL, LX, s7, as, LY, s8, eW, iM, bt, LZ, L0, L4 int32
	var Ma, Mb, Mc, Md, cB, s9, iN, Me, ta, tb, Mf, Mg, Mh, Mi, tc, td int32
	var te, iO, Mj, tf, at, Mk, tg, eX, iP, bu, Ml, Mm, Mn, Mo, Mp, Mq int32
	var Mr, cC, th, iQ, Ms, ti, tj, Mt, Mu, tk, tl, Mv, tm, iR, Mw, tn int32
	var au, Mx, to, eY, iS, bv, My, Mz, MA, MB, MC, MD, ME, cD, tp, iT int32
	var MF, tq, tr, MG, MH, MI, MJ, ts, tt, tu, iU, MK, tv, av, ML, tw int32
	var eZ, iV, bw, MM, MN, MO, MP, MQ, MR, MS, cE, tx, iW, MT, ty, tz int32
	var MU, MV, tA, tB, tC, MW, tD, iX, MX, tE, aw, MY, tF, e0, iY, bx int32
	var MZ, M0, M1, M2, M3, M4, M5, cF, tG, iZ, M6, tH, tI, M7, M8, tJ int32
	var tK, tL, M9, tM, e1, tN, Na, tO, i0, Nb, tP, ax, Nc, tQ, e2, i1 int32
	var by, Nd, Ne, Nf, Ng, Nh, Ni, Nj, cG, tR, i2, Nk, tS, tT, Nl, Nm int32
	var Nn, No, tU, Np, Nq, Nr, tV, i3, tW, Ns, Nt, Nu, tX, Nv, Nw, tY int32
	var i4, tZ, t0, Nx, t1, t2, Ny, Nz, t3, i, NA, i5, t4, t5, NB, NC int32
	var ND, t6, t7, e3, NE, NF, NG, NH, NI int32
	var s, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, e4, uk, ul int64
	var e5, NJ, NK, um, bz, un, NL, NM, NN, uo, up, bA, uq, NO, NP, NQ int64
	var ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, e6, NR int64
	var NS, uF, uG, uH, NT, e7, NU, NV, NW, NX, uI, uJ, uK, uL, uM, uN int64
	var e8, NY, NZ, uO, uP, e9, N0, N1, uQ, uR, N2, fa, N3, N4, N5, N6 int64
	var uS, N7, fb, N8, N9, Oa, Ob, uT, uU, uV, uW, uX, uY, uZ, u0, u1 int64
	var u2, u3, u4, u5, u6, fc, u7, u8, u9, va, fd, Oc, Od, vb, fe, Oe int64
	var Of, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, Og, ff, Oh, Oi, Oj int64
	var Ok, vm, vn, vo, vp, vq, fg, Ol, Om, vr, vs, vt, vu, fh, On, Oo int64
	var vv, vw, vx, fi, Op, Oq, vy, vz, vA, vB, vC, vD, vE, vF, vG, fj int64
	var Or, Os, vH, vI, vJ, fk, Ot, Ou, vK, vL, Ov, fl, Ow, Ox, Oy, Oz int64
	var vM, vN, vO int64
	var OA, cH, vP, OB, cI, vQ, OC, cJ, vR, OD, cK, vS, OE, cL, vT, OF float64
	var cM, vU, OG, cN, vV, OH, OI, OJ, OK, OL, OM, ON, OO, cO, vW, OP float64
	var cP, vX, OQ, OR, i6, OS, vY, vZ, cQ, v0, OT, cR, v1, OU, v2, bB float64
	var cS, v3, OV, OW, i7, i8, OX, bC, OY, cT, v4, OZ, i9, cU, v5, O0 float64
	var fm, ja, O1, n, cV, v6, O2, v7, cW, v8, O3, cX, v9, O4, cY, wa float64
	var O5, cZ, wb, O6, c0, wc, O7, O8, c1, wd, O9, c2, we, Pa, c3, wf float64
	var Pb, Pc, bD, c4, wg, Pd, c5, wh, Pe, c6, wi, Pf, Pg, fn, c7, wj float64
	var Ph, Pi, c8, wk, Pj, Pk, Pl, bE, Pm, wl, Pn, Po, bF, c9, wm, Pp float64
	var da, wn, Pq, Pr, fo, db, wo, Ps, dc, wp, Pt, Pu, dd, wq, Pv, Pw float64
	var Px, fp, Py, Pz, PA, PB, PC, PD, PE, PF, ay, PG, PH, PI, PJ, PK float64
	var PL, PM, de, wr, PN, df, ws, PO, az, dg, wt, PP, PQ, PR, PS, PT float64
	var dh, wu, PU, PV, jb, PW, wv, ww, PX, bG, PY, PZ, P0, di, P1, P2 float64
	var P3, P4, P5, P6, P7, P8, P9, Qa, Qb, dj, wx, jc, fq, Qc, bH, dk float64
	var wy, Qd, dl, wz, Qe, Qf, jd, dm, wA, Qg, dn, wB, Qh, do, wC, Qi float64
	var dp, wD, Qj, wE, wF, aA, dq, wG, Qk, Ql, dr, wH, Qm, Qn, Qo, Qp float64
	var Qq, Qr, Qs, Qt, Qu, Qv, ds, wI, Qw, dt, wJ, Qx, du, wK, Qy, dv float64
	var wL, Qz, dw, wM, QA, dx, wN, QB, dy, wO, QC, dz, wP, QD, QE, dA float64
	var wQ, QF, QG, QH, QI, QJ, QK, je float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wR, wU, w6, w7, xj, xk, xn, xz, xA, xN, xO, xP, x1, x2, yf, yg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yj, yv, yw, yE, yJ, yN, yS, y4, y5, zi, zj, zp, zB, zC, zG, zS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zT, zX, z9, Aa, Ai, Av, Aw, Ay, AA, AM, AT, A5, A6, Ba, Bm, Bn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bp, BA, BB, BC, BO, BP, B2, B3, Cf, Cg, Ck, Cw, Cx, CK, CL, CX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = CY, C4, Dg, Dh, Du, Dv, DI, DJ, DX, D2, Ee, Ef, Eq, EC, ED, EQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ER, E5, Fa, Fm, Fn, FC, F1, F6, Gb, Ge, Gh, Gl, Gs, Gy, GE, GJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GV, GW, G9, Ha, Hb, Hn, Hp, Ht, Hv, HH, HI, HQ, H0, H5, In, Iu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Iz, ID, II, IJ, IM, IY, IZ, Jc, Jd, Jh, Jt, Ju, JH, JI, JU, JV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = J8, J9, Ka, Km, Kn, Kz, KF, KK, KN, K0, K5, Le, Lq, Lr, LE, LF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LR, LS, LV, Mf, Mg, Mt, Mu, MG, MH, MU, MV, M7, M8, M9, Nl, Nq
	_ = Nv
	j = l2
	wR = 0
	s = 0
	wS = m.G0
	b = wS - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = c + l1*24
	OA = *(*float64)(unsafe.Add(a, _consts[46]))
	fr = base.I32_trunc_sat_f64_u(OA)
	d = aB + fr
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch wT {
	case 0:
		goto a
	case 1:
		goto cy
	case 2:
		goto cz
	case 3:
		goto cA
	case 4:
		goto cB
	case 5:
		goto cC
	case 6:
		goto cD
	case 7:
		goto cE
	case 8:
		goto cF
	case 9:
		goto cG
	default:
	}
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	es = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hp = c + es*24
	bc = hp + fr
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch oP + -1 {
	case 0:
		goto cH
	case 1:
		goto cI
	case 2:
		ab = oP
		goto i
	default:
	}
	ab = 0
i:
	et = FS & 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab == 0 {
		goto h
	}
	if et == 0 {
		goto h
	}
	if 65534 < k {
		goto h
	}
	if 65534 < o {
		goto h
	}
	if ab != 2 {
		goto cJ
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	switch oR + -1 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
e:
	pl = 0
	PJ = *(*float64)(unsafe.Add(a, _consts[47]))
	Gq = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PJ)+(oR+hq)<<3+-4)))
	if 255 < Gq {
		goto cM
	}
	pm = b + 848
	Gr = 8
	Gs = 0
	Gt = m.G0
	pn = 16
	hx = Gt - pn
	m.G0 = hx
	po = 1
	Fn850(m, hx, po)
	a = m.M
	Gu = *(*int32)(unsafe.Add(a, _consts[10]))
	PK = *(*float64)(unsafe.Add(a, _consts[48]))
	Gv = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(Gu+base.I32_trunc_sat_f64_u(PK)+Gv))) = uint8(Gr)
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(pm))) = uZ
	*(*int64)(unsafe.Add(a, uint32(pm)+8)) = uZ
	Gw = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Gw + po
	m.G0 = hx + pn
	ew = pl
j:
	pv = b + 848
	GJ = 0
	GK = *(*int32)(unsafe.Add(a, _consts[49]))
	pw = GK + 1
	hA = *(*int32)(unsafe.Add(a, _consts[50]))
	if pw <= hA {
		goto cN
	}
	if hA != 0 {
		goto cO
	}
	de = float64(4096)
cP:
	if base.F64_gt(de, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(de, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	px = base.I32_trunc_sat_f64_s(de)
cQ:
	ac = px
cR:
	if ac < pw {
		ac = ac << 1
		goto cR
	}
	if uint32(ac) < 8193 {
		goto cS
	}
	GM = Fn1760(m, ac, 0)
	a = m.M
	cl = GM
k:
	pz = 2147483647
	if uint32(cl) < uint32(pz) {
		goto cT
	}
	hC = pz
cU:
	wr = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wr, float64(0)) != 0 {
		goto ap
	}
	GU = 0
	pA = *(*int32)(unsafe.Add(a, _consts[49]))
	if pA == GU {
		goto ap
	}
	pB = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, pB+hC, pB+base.I32_trunc_sat_f64_u(wr), pA)
ap:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	GV = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(hC)
	*(*int32)(unsafe.Add(a, _consts[50])) = ac
cN:
	u2 = 0
	*(*int64)(unsafe.Add(a, uint32(pv)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(pv))) = u2
	GW = 0
	PN = *(*float64)(unsafe.Add(a, _consts[48]))
	GX = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PN)+GX))) = uint8(j)
	pC = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = pC + 1
	pD = b + 848
	pE = pC + 3
	hD = *(*int32)(unsafe.Add(a, _consts[50]))
	if pE <= hD {
		goto cV
	}
	if hD != 0 {
		goto cW
	}
	df = float64(4096)
cX:
	if base.F64_gt(df, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(df, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	pF = base.I32_trunc_sat_f64_s(df)
cY:
	ad = pF
cZ:
	if ad < pE {
		ad = ad << 1
		goto cZ
	}
	if uint32(ad) < 8193 {
		goto c0
	}
	GZ = Fn1760(m, ad, 0)
	a = m.M
	cm = GZ
l:
	pH = 2147483647
	if uint32(cm) < uint32(pH) {
		goto c1
	}
	hF = pH
c2:
	ws = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(ws, float64(0)) != 0 {
		goto ar
	}
	G8 = 0
	pI = *(*int32)(unsafe.Add(a, _consts[49]))
	if pI == G8 {
		goto ar
	}
	pJ = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, pJ+hF, pJ+base.I32_trunc_sat_f64_u(ws), pI)
ar:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	G9 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(hF)
	*(*int32)(unsafe.Add(a, _consts[50])) = ad
cV:
	u3 = 0
	*(*int64)(unsafe.Add(a, uint32(pD)+8)) = u3
	*(*int64)(unsafe.Add(a, uint32(pD))) = u3
	Ha = 0
	pK = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = pK + 2
	PO = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(pK+(c+base.I32_trunc_sat_f64_u(PO))))) = uint16(o)
	if k == -1 {
		goto c3
	}
	az = base.F64_convert_i32_s(k)
c4:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto as
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto as
	}
	pN = base.I32_trunc_sat_f64_s(az)
c5:
	pO = b + 848
	Hb = 0
	Hc = *(*int32)(unsafe.Add(a, _consts[49]))
	pP = Hc + 2
	hG = *(*int32)(unsafe.Add(a, _consts[50]))
	if pP <= hG {
		goto c6
	}
	if hG != 0 {
		goto c7
	}
	dg = float64(4096)
c8:
	if base.F64_gt(dg, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(dg, float64(2.147483648e+09)) == 0 {
		goto at
	}
	pQ = base.I32_trunc_sat_f64_s(dg)
c9:
	ae = pQ
da:
	if ae < pP {
		ae = ae << 1
		goto da
	}
	if uint32(ae) < 8193 {
		goto db
	}
	He = Fn1760(m, ae, 0)
	a = m.M
	cn = He
m:
	pS = 2147483647
	if uint32(cn) < uint32(pS) {
		goto dc
	}
	hI = pS
dd:
	wt = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wt, float64(0)) != 0 {
		goto au
	}
	Hm = 0
	pT = *(*int32)(unsafe.Add(a, _consts[49]))
	if pT == Hm {
		goto au
	}
	pU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, pU+hI, pU+base.I32_trunc_sat_f64_u(wt), pT)
au:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Hn = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(hI)
	*(*int32)(unsafe.Add(a, _consts[50])) = ae
c6:
	u4 = 0
	*(*int64)(unsafe.Add(a, uint32(pO)+8)) = u4
	*(*int64)(unsafe.Add(a, uint32(pO))) = u4
	Ho = 0
	pV = *(*int32)(unsafe.Add(a, _consts[49]))
	hJ = pV + 2
	*(*int32)(unsafe.Add(a, _consts[49])) = hJ
	PP = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(pV+(c+base.I32_trunc_sat_f64_u(PP))))) = uint16(pN)
	if ew == Ho {
		goto de
	}
	pW = b + 848
	Hp = 0
	PQ = *(*float64)(unsafe.Add(a, _consts[46]))
	Hq = *(*int32)(unsafe.Add(a, uint32(hp+base.I32_trunc_sat_f64_u(PQ))+4))
	Hr = m.G0
	pX = 16
	hK = Hr - pX
	m.G0 = hK
	pY = 2
	Fn850(m, hK, pY)
	a = m.M
	u5 = 0
	*(*int64)(unsafe.Add(a, uint32(pW))) = u5
	*(*int64)(unsafe.Add(a, uint32(pW)+8)) = u5
	pZ = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = pZ + pY
	Hs = *(*int32)(unsafe.Add(a, _consts[10]))
	PR = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(pZ+(Hs+base.I32_trunc_sat_f64_u(PR))))) = uint16(Hq)
	m.G0 = hK + pX
a:
	vM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vM
	*(*int64)(unsafe.Add(a, uint32(l0))) = vM
	m.G0 = b + 864
	return
av:
	vN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = vN
	vO = 4673918376559509504
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = vO
	*(*int64)(unsafe.Add(a, uint32(b))) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = vN
	Fn749(m, b, b)
	a = m.M
	NI = m.ExcPending
	if NI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn763(m, b+848, hn, j)
	a = m.M
	NH = m.ExcPending
	if NH != 0 {
		goto b
	}
	goto a
cG:
	if j != 0 {
		goto dg
	}
	ox = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ox == -1 {
		goto a
	}
	hj = ox
dh:
	Fn763(m, b+848, hj, 0)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto b
	}
	Pz = *(*float64)(unsafe.Add(a, _consts[46]))
	oy = *(*int32)(unsafe.Add(a, uint32(c+hj*24+base.I32_trunc_sat_f64_u(Pz))+16))
	if oy != -1 {
		hj = oy
		goto dh
	}
	goto a
cF:
	Em = 0
	Pl = *(*float64)(unsafe.Add(a, _consts[52]))
	uI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uI
	uJ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = uI
	nH = base.I32_trunc_sat_f64_u(Pl)
	Fn1842(m, b+848, nH, b+656)
	a = m.M
	En = *(*int32)(unsafe.Add(a, uint32(c+nH)))
	bE = base.F64_add(base.F64_convert_i32_u(En), float64(-1))
	if base.F64_gt(bE, float64(-2.147483649e+09)) == Em {
		goto aw
	}
	if base.F64_lt(bE, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	cd = base.I32_trunc_sat_f64_s(bE)
di:
	Pm = *(*float64)(unsafe.Add(a, _consts[46]))
	ed = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pm))+12))
	if ed != -1 {
		goto dj
	}
	fp = base.F64_convert_i32_s(cd)
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Py = *(*float64)(unsafe.Add(a, _consts[52]))
	ov = base.I32_trunc_sat_f64_u(Py)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ov)
	if -1 < cd {
		eo = cd
		goto dl
	}
	if base.F64_gt(fp, float64(0)) != 0 {
		goto dm
	}
	ow = 0
dn:
	eo = ow
dl:
	if 2147483646 < uint32(eo) {
		goto ax
	}
	if base.F64_ne(fp, base.F64_convert_i32_u(eo)) != 0 {
		goto ax
	}
	FK = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FK)
	uS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = uS
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N7
	Fn1834(m, ov, eo, b+448)
	a = m.M
	goto a
cE:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C2 = 0
	Pc = *(*float64)(unsafe.Add(a, _consts[52]))
	uA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uA
	uB = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uA
	mX = base.I32_trunc_sat_f64_u(Pc)
	Fn1842(m, b+848, mX, b+432)
	a = m.M
	C3 = *(*int32)(unsafe.Add(a, uint32(c+mX)))
	bD = base.F64_add(base.F64_convert_i32_u(C3), float64(-1))
	if base.F64_gt(bD, float64(-2.147483649e+09)) == C2 {
		goto ay
	}
	if base.F64_lt(bD, float64(2.147483648e+09)) == 0 {
		goto ay
	}
	d5 = base.I32_trunc_sat_f64_s(bD)
do:
	m0 = b + 848
	C4 = 0
	C5 = *(*int32)(unsafe.Add(a, _consts[49]))
	m1 = C5 + 1
	gL = *(*int32)(unsafe.Add(a, _consts[50]))
	if m1 <= gL {
		goto dp
	}
	if gL != 0 {
		goto dq
	}
	c4 = float64(4096)
dr:
	if base.F64_gt(c4, float64(-2.147483649e+09)) == 0 {
		goto az
	}
	if base.F64_lt(c4, float64(2.147483648e+09)) == 0 {
		goto az
	}
	m2 = base.I32_trunc_sat_f64_s(c4)
ds:
	R = m2
dt:
	if R < m1 {
		R = R << 1
		goto dt
	}
	if uint32(R) < 8193 {
		goto du
	}
	C7 = Fn1760(m, R, 0)
	a = m.M
	b8 = C7
n:
	m4 = 2147483647
	if uint32(b8) < uint32(m4) {
		goto dv
	}
	gN = m4
dw:
	wg = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wg, float64(0)) != 0 {
		goto aA
	}
	Df = 0
	m5 = *(*int32)(unsafe.Add(a, _consts[49]))
	if m5 == Df {
		goto aA
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, m6+gN, m6+base.I32_trunc_sat_f64_u(wg), m5)
aA:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Dg = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gN)
	*(*int32)(unsafe.Add(a, _consts[50])) = R
dp:
	uC = 0
	*(*int64)(unsafe.Add(a, uint32(m0)+8)) = uC
	*(*int64)(unsafe.Add(a, uint32(m0))) = uC
	Dh = 0
	Pd = *(*float64)(unsafe.Add(a, _consts[48]))
	Di = *(*int32)(unsafe.Add(a, _consts[49]))
	Dj = 26
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pd)+Di))) = uint8(Dj)
	m7 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = m7 + 1
	m8 = b + 848
	m9 = m7 + 2
	gO = *(*int32)(unsafe.Add(a, _consts[50]))
	if m9 <= gO {
		goto dx
	}
	if gO != 0 {
		goto dy
	}
	c5 = float64(4096)
dz:
	if base.F64_gt(c5, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(c5, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	na = base.I32_trunc_sat_f64_s(c5)
dA:
	S = na
dB:
	if S < m9 {
		S = S << 1
		goto dB
	}
	if uint32(S) < 8193 {
		goto dC
	}
	Dl = Fn1760(m, S, 0)
	a = m.M
	b9 = Dl
o:
	nc = 2147483647
	if uint32(b9) < uint32(nc) {
		goto dD
	}
	gQ = nc
dE:
	wh = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wh, float64(0)) != 0 {
		goto aC
	}
	Dt = 0
	nd = *(*int32)(unsafe.Add(a, _consts[49]))
	if nd == Dt {
		goto aC
	}
	ne = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ne+gQ, ne+base.I32_trunc_sat_f64_u(wh), nd)
aC:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Du = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gQ)
	*(*int32)(unsafe.Add(a, _consts[50])) = S
dx:
	uD = 0
	*(*int64)(unsafe.Add(a, uint32(m8)+8)) = uD
	*(*int64)(unsafe.Add(a, uint32(m8))) = uD
	Dv = 0
	Pe = *(*float64)(unsafe.Add(a, _consts[48]))
	Dw = *(*int32)(unsafe.Add(a, _consts[49]))
	nf = 1
	Dx = mW & nf
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pe)+Dw))) = uint8(Dx)
	ng = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = ng + nf
	nh = b + 848
	ni = ng + 2
	gR = *(*int32)(unsafe.Add(a, _consts[50]))
	if ni <= gR {
		goto dF
	}
	if gR != 0 {
		goto dG
	}
	c6 = float64(4096)
dH:
	if base.F64_gt(c6, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(c6, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	nj = base.I32_trunc_sat_f64_s(c6)
dI:
	T = nj
dJ:
	if T < ni {
		T = T << 1
		goto dJ
	}
	if uint32(T) < 8193 {
		goto dK
	}
	Dz = Fn1760(m, T, 0)
	a = m.M
	ca = Dz
p:
	nl = 2147483647
	if uint32(ca) < uint32(nl) {
		goto dL
	}
	gT = nl
dM:
	wi = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wi, float64(0)) != 0 {
		goto aE
	}
	DH = 0
	nm = *(*int32)(unsafe.Add(a, _consts[49]))
	if nm == DH {
		goto aE
	}
	nn = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, nn+gT, nn+base.I32_trunc_sat_f64_u(wi), nm)
aE:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	DI = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gT)
	*(*int32)(unsafe.Add(a, _consts[50])) = T
dF:
	uE = 0
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = uE
	*(*int64)(unsafe.Add(a, uint32(nh))) = uE
	DJ = 0
	Pf = *(*float64)(unsafe.Add(a, _consts[48]))
	DK = *(*int32)(unsafe.Add(a, _consts[49]))
	gU = 1
	no = int32(uint32(mW)>>(uint(gU)%32)) & gU
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pf)+DK))) = uint8(no)
	DL = *(*int32)(unsafe.Add(a, _consts[49]))
	np = DL + gU
	*(*int32)(unsafe.Add(a, _consts[49])) = np
	Pg = *(*float64)(unsafe.Add(a, _consts[53]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(np)
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e6
	NR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = NR
	d9 = b + 848
	nq = base.I32_trunc_sat_f64_u(Pg)
	Fn1842(m, d9, nq, b+416)
	a = m.M
	fn = base.F64_convert_i32_s(d5)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e6
	NS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = NS
	Fn1842(m, d9, nq, b+400)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, _consts[49]))
	nr = DM + 4
	gV = *(*int32)(unsafe.Add(a, _consts[50]))
	if nr <= gV {
		goto dN
	}
	if gV != 0 {
		goto dO
	}
	c7 = float64(4096)
dP:
	if base.F64_gt(c7, float64(-2.147483649e+09)) == 0 {
		goto aF
	}
	if base.F64_lt(c7, float64(2.147483648e+09)) == 0 {
		goto aF
	}
	ns = base.I32_trunc_sat_f64_s(c7)
dQ:
	U = ns
dR:
	if U < nr {
		U = U << 1
		goto dR
	}
	if uint32(U) < 8193 {
		goto dS
	}
	DO = Fn1760(m, U, 0)
	a = m.M
	cb = DO
q:
	nu = 2147483647
	if uint32(cb) < uint32(nu) {
		goto dT
	}
	gX = nu
dU:
	wj = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wj, float64(0)) != 0 {
		goto aG
	}
	DW = 0
	nv = *(*int32)(unsafe.Add(a, _consts[49]))
	if nv == DW {
		goto aG
	}
	nw = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, nw+gX, nw+base.I32_trunc_sat_f64_u(wj), nv)
aG:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	DX = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gX)
	*(*int32)(unsafe.Add(a, _consts[50])) = U
dN:
	uF = 0
	*(*int64)(unsafe.Add(a, uint32(d9)+8)) = uF
	*(*int64)(unsafe.Add(a, uint32(d9))) = uF
	DY = 0
	Ph = *(*float64)(unsafe.Add(a, _consts[48]))
	DZ = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ph)+DZ))) = DY
	D0 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = D0 + 4
	Pi = *(*float64)(unsafe.Add(a, _consts[46]))
	nx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pi))+12))
	if nx == -1 {
		goto dV
	}
	Fn763(m, b+848, nx, no)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto b
	}
dV:
	ny = b + 848
	D2 = 0
	D3 = *(*int32)(unsafe.Add(a, _consts[49]))
	nz = D3 + 1
	gY = *(*int32)(unsafe.Add(a, _consts[50]))
	if nz <= gY {
		goto dW
	}
	if gY != 0 {
		goto dX
	}
	c8 = float64(4096)
dY:
	if base.F64_gt(c8, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(c8, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	nA = base.I32_trunc_sat_f64_s(c8)
dZ:
	V = nA
d0:
	if V < nz {
		V = V << 1
		goto d0
	}
	if uint32(V) < 8193 {
		goto d1
	}
	D5 = Fn1760(m, V, 0)
	a = m.M
	cc = D5
r:
	nC = 2147483647
	if uint32(cc) < uint32(nC) {
		goto d2
	}
	g0 = nC
d3:
	wk = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wk, float64(0)) != 0 {
		goto aI
	}
	Ed = 0
	nD = *(*int32)(unsafe.Add(a, _consts[49]))
	if nD == Ed {
		goto aI
	}
	nE = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, nE+g0, nE+base.I32_trunc_sat_f64_u(wk), nD)
aI:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Ee = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(g0)
	*(*int32)(unsafe.Add(a, _consts[50])) = V
dW:
	uG = 0
	*(*int64)(unsafe.Add(a, uint32(ny)+8)) = uG
	*(*int64)(unsafe.Add(a, uint32(ny))) = uG
	Ef = 0
	Pj = *(*float64)(unsafe.Add(a, _consts[48]))
	Eg = *(*int32)(unsafe.Add(a, _consts[49]))
	Eh = 27
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pj)+Eg))) = uint8(Eh)
	Ei = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Ei + 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pk = *(*float64)(unsafe.Add(a, _consts[52]))
	nF = base.I32_trunc_sat_f64_u(Pk)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(nF)
	if -1 < d5 {
		ec = d5
		goto d4
	}
	if base.F64_gt(fn, float64(0)) != 0 {
		goto d5
	}
	nG = 0
d6:
	ec = nG
d4:
	if 2147483646 < uint32(ec) {
		goto aJ
	}
	if base.F64_ne(fn, base.F64_convert_i32_u(ec)) != 0 {
		goto aJ
	}
	Ej = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Ej)
	uH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uH
	NT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = NT
	Fn1834(m, nF, ec, b+336)
	a = m.M
	goto a
cD:
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ma = b + 848
	BC = 0
	BD = *(*int32)(unsafe.Add(a, _consts[49]))
	mb = BD + 1
	gt = *(*int32)(unsafe.Add(a, _consts[50]))
	if mb <= gt {
		goto d7
	}
	if gt != 0 {
		goto d8
	}
	cY = float64(4096)
d9:
	if base.F64_gt(cY, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(cY, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	mc = base.I32_trunc_sat_f64_s(cY)
ea:
	K = mc
eb:
	if K < mb {
		K = K << 1
		goto eb
	}
	if uint32(K) < 8193 {
		goto ec
	}
	BF = Fn1760(m, K, 0)
	a = m.M
	b2 = BF
s:
	me = 2147483647
	if uint32(b2) < uint32(me) {
		goto ed
	}
	gv = me
ee:
	wa = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wa, float64(0)) != 0 {
		goto aL
	}
	BN = 0
	mf = *(*int32)(unsafe.Add(a, _consts[49]))
	if mf == BN {
		goto aL
	}
	mg = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mg+gv, mg+base.I32_trunc_sat_f64_u(wa), mf)
aL:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	BO = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gv)
	*(*int32)(unsafe.Add(a, _consts[50])) = K
d7:
	uu = 0
	*(*int64)(unsafe.Add(a, uint32(ma)+8)) = uu
	*(*int64)(unsafe.Add(a, uint32(ma))) = uu
	BP = 0
	O5 = *(*float64)(unsafe.Add(a, _consts[48]))
	BQ = *(*int32)(unsafe.Add(a, _consts[49]))
	BR = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O5)+BQ))) = uint8(BR)
	mh = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = mh + 1
	mi = b + 848
	mj = mh + 3
	gw = *(*int32)(unsafe.Add(a, _consts[50]))
	if mj <= gw {
		goto ef
	}
	if gw != 0 {
		goto eg
	}
	cZ = float64(4096)
eh:
	if base.F64_gt(cZ, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(cZ, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	mk = base.I32_trunc_sat_f64_s(cZ)
ei:
	L = mk
ej:
	if L < mj {
		L = L << 1
		goto ej
	}
	if uint32(L) < 8193 {
		goto ek
	}
	BT = Fn1760(m, L, 0)
	a = m.M
	b3 = BT
t:
	mm = 2147483647
	if uint32(b3) < uint32(mm) {
		goto el
	}
	gy = mm
em:
	wb = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wb, float64(0)) != 0 {
		goto aN
	}
	B1 = 0
	mn = *(*int32)(unsafe.Add(a, _consts[49]))
	if mn == B1 {
		goto aN
	}
	mo = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mo+gy, mo+base.I32_trunc_sat_f64_u(wb), mn)
aN:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	B2 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gy)
	*(*int32)(unsafe.Add(a, _consts[50])) = L
ef:
	uv = 0
	*(*int64)(unsafe.Add(a, uint32(mi)+8)) = uv
	*(*int64)(unsafe.Add(a, uint32(mi))) = uv
	B3 = 0
	mp = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = mp + 2
	O6 = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(mp+(c+base.I32_trunc_sat_f64_u(O6))))) = uint16(l9)
	mq = b + 848
	B4 = *(*int32)(unsafe.Add(a, _consts[49]))
	mr = B4 + 1
	gz = *(*int32)(unsafe.Add(a, _consts[50]))
	if mr <= gz {
		goto en
	}
	if gz != 0 {
		goto eo
	}
	c0 = float64(4096)
ep:
	if base.F64_gt(c0, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(c0, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	ms = base.I32_trunc_sat_f64_s(c0)
eq:
	N = ms
er:
	if N < mr {
		N = N << 1
		goto er
	}
	if uint32(N) < 8193 {
		goto es
	}
	B6 = Fn1760(m, N, 0)
	a = m.M
	b4 = B6
u:
	mu = 2147483647
	if uint32(b4) < uint32(mu) {
		goto et
	}
	gB = mu
eu:
	wc = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wc, float64(0)) != 0 {
		goto aP
	}
	Ce = 0
	mv = *(*int32)(unsafe.Add(a, _consts[49]))
	if mv == Ce {
		goto aP
	}
	mw = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mw+gB, mw+base.I32_trunc_sat_f64_u(wc), mv)
aP:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Cf = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gB)
	*(*int32)(unsafe.Add(a, _consts[50])) = N
en:
	uw = 0
	*(*int64)(unsafe.Add(a, uint32(mq)+8)) = uw
	*(*int64)(unsafe.Add(a, uint32(mq))) = uw
	Cg = 0
	O7 = *(*float64)(unsafe.Add(a, _consts[48]))
	Ch = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O7)+Ch))) = uint8(j)
	Ci = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Ci + 1
	O8 = *(*float64)(unsafe.Add(a, _consts[46]))
	mx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(O8))+12))
	if mx == -1 {
		goto ev
	}
	Fn763(m, b+848, mx, j)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto b
	}
ev:
	my = b + 848
	Ck = 0
	Cl = *(*int32)(unsafe.Add(a, _consts[49]))
	mz = Cl + 1
	gC = *(*int32)(unsafe.Add(a, _consts[50]))
	if mz <= gC {
		goto ew
	}
	if gC != 0 {
		goto ex
	}
	c1 = float64(4096)
ey:
	if base.F64_gt(c1, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(c1, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	mA = base.I32_trunc_sat_f64_s(c1)
ez:
	O = mA
eA:
	if O < mz {
		O = O << 1
		goto eA
	}
	if uint32(O) < 8193 {
		goto eB
	}
	Cn = Fn1760(m, O, 0)
	a = m.M
	b5 = Cn
v:
	mC = 2147483647
	if uint32(b5) < uint32(mC) {
		goto eC
	}
	gE = mC
eD:
	wd = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wd, float64(0)) != 0 {
		goto aR
	}
	Cv = 0
	mD = *(*int32)(unsafe.Add(a, _consts[49]))
	if mD == Cv {
		goto aR
	}
	mE = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mE+gE, mE+base.I32_trunc_sat_f64_u(wd), mD)
aR:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Cw = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gE)
	*(*int32)(unsafe.Add(a, _consts[50])) = O
ew:
	ux = 0
	*(*int64)(unsafe.Add(a, uint32(my)+8)) = ux
	*(*int64)(unsafe.Add(a, uint32(my))) = ux
	Cx = 0
	O9 = *(*float64)(unsafe.Add(a, _consts[48]))
	Cy = *(*int32)(unsafe.Add(a, _consts[49]))
	Cz = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O9)+Cy))) = uint8(Cz)
	mF = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = mF + 1
	mG = b + 848
	mH = mF + 3
	gF = *(*int32)(unsafe.Add(a, _consts[50]))
	if mH <= gF {
		goto eE
	}
	if gF != 0 {
		goto eF
	}
	c2 = float64(4096)
eG:
	if base.F64_gt(c2, float64(-2.147483649e+09)) == 0 {
		goto aS
	}
	if base.F64_lt(c2, float64(2.147483648e+09)) == 0 {
		goto aS
	}
	mI = base.I32_trunc_sat_f64_s(c2)
eH:
	P = mI
eI:
	if P < mH {
		P = P << 1
		goto eI
	}
	if uint32(P) < 8193 {
		goto eJ
	}
	CB = Fn1760(m, P, 0)
	a = m.M
	b6 = CB
w:
	mK = 2147483647
	if uint32(b6) < uint32(mK) {
		goto eK
	}
	gH = mK
eL:
	we = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(we, float64(0)) != 0 {
		goto aT
	}
	CJ = 0
	mL = *(*int32)(unsafe.Add(a, _consts[49]))
	if mL == CJ {
		goto aT
	}
	mM = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mM+gH, mM+base.I32_trunc_sat_f64_u(we), mL)
aT:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	CK = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gH)
	*(*int32)(unsafe.Add(a, _consts[50])) = P
eE:
	uy = 0
	*(*int64)(unsafe.Add(a, uint32(mG)+8)) = uy
	*(*int64)(unsafe.Add(a, uint32(mG))) = uy
	CL = 0
	mN = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = mN + 2
	Pa = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(mN+(c+base.I32_trunc_sat_f64_u(Pa))))) = uint16(l9)
	mO = b + 848
	CM = *(*int32)(unsafe.Add(a, _consts[49]))
	mP = CM + 1
	gI = *(*int32)(unsafe.Add(a, _consts[50]))
	if mP <= gI {
		goto eM
	}
	if gI != 0 {
		goto eN
	}
	c3 = float64(4096)
eO:
	if base.F64_gt(c3, float64(-2.147483649e+09)) == 0 {
		goto aU
	}
	if base.F64_lt(c3, float64(2.147483648e+09)) == 0 {
		goto aU
	}
	mQ = base.I32_trunc_sat_f64_s(c3)
eP:
	Q = mQ
eQ:
	if Q < mP {
		Q = Q << 1
		goto eQ
	}
	if uint32(Q) < 8193 {
		goto eR
	}
	CO = Fn1760(m, Q, 0)
	a = m.M
	b7 = CO
x:
	mS = 2147483647
	if uint32(b7) < uint32(mS) {
		goto eS
	}
	gK = mS
eT:
	wf = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wf, float64(0)) != 0 {
		goto aV
	}
	CW = 0
	mT = *(*int32)(unsafe.Add(a, _consts[49]))
	if mT == CW {
		goto aV
	}
	mU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mU+gK, mU+base.I32_trunc_sat_f64_u(wf), mT)
aV:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	CX = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gK)
	*(*int32)(unsafe.Add(a, _consts[50])) = Q
eM:
	uz = 0
	*(*int64)(unsafe.Add(a, uint32(mO)+8)) = uz
	*(*int64)(unsafe.Add(a, uint32(mO))) = uz
	CY = 0
	Pb = *(*float64)(unsafe.Add(a, _consts[48]))
	CZ = *(*int32)(unsafe.Add(a, _consts[49]))
	mV = 1
	C0 = mV - j
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pb)+CZ))) = uint8(C0)
	C1 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = C1 + mV
	goto a
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Ad != 1 {
		goto eU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	OW = *(*float64)(unsafe.Add(a, _consts[54]))
	ld = base.I32_trunc_sat_f64_u(OW)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ld)
	i7 = base.F64_convert_i32_s(dT)
	if -1 < dT {
		aO = dT
		goto eV
	}
	if base.F64_gt(i7, float64(0)) != 0 {
		goto eW
	}
	le = 0
eX:
	aO = le
eV:
	if 2147483646 < uint32(aO) {
		goto aW
	}
	if base.F64_ne(i7, base.F64_convert_i32_u(aO)) != 0 {
		goto aW
	}
	i8 = float64(0)
	ga = c + ld
	Ae = *(*int32)(unsafe.Add(a, uint32(ga)))
	if uint32(Ae) <= uint32(aO) {
		bC = i8
		goto f
	}
	Af = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	if uint32(Af) <= uint32(aO) {
		bC = i8
		goto f
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(c+Ag+aO<<3)))
	if bz == 0 {
		bC = i8
		goto f
	}
	if 18444492273895866367 < uint64(bz) {
		goto eY
	}
	bC = base.F64_reinterpret_i64(bz)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	lg = base.I32_trunc_sat_f64_u(bC)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(lg)
	Ai = 0
	OY = *(*float64)(unsafe.Add(a, _consts[46]))
	Aj = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(OY))+8))
	lh = b + 848
	Ak = *(*int32)(unsafe.Add(a, _consts[49]))
	li = Ak + 1
	gb = *(*int32)(unsafe.Add(a, _consts[50]))
	if li <= gb {
		goto eZ
	}
	if gb != 0 {
		goto e0
	}
	cT = float64(4096)
e1:
	if base.F64_gt(cT, float64(-2.147483649e+09)) == 0 {
		goto aX
	}
	if base.F64_lt(cT, float64(2.147483648e+09)) == 0 {
		goto aX
	}
	lj = base.I32_trunc_sat_f64_s(cT)
e2:
	F = lj
e3:
	if F < li {
		F = F << 1
		goto e3
	}
	if uint32(F) < 8193 {
		goto e4
	}
	Am = Fn1760(m, F, 0)
	a = m.M
	bW = Am
y:
	ll = 2147483647
	if uint32(bW) < uint32(ll) {
		goto e5
	}
	gd = ll
e6:
	v4 = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(v4, float64(0)) != 0 {
		goto aY
	}
	Au = 0
	lm = *(*int32)(unsafe.Add(a, _consts[49]))
	if lm == Au {
		goto aY
	}
	ln = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ln+gd, ln+base.I32_trunc_sat_f64_u(v4), lm)
aY:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Av = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gd)
	*(*int32)(unsafe.Add(a, _consts[50])) = F
eZ:
	uo = 0
	*(*int64)(unsafe.Add(a, uint32(lh)+8)) = uo
	*(*int64)(unsafe.Add(a, uint32(lh))) = uo
	Aw = 0
	OZ = *(*float64)(unsafe.Add(a, _consts[48]))
	Ax = *(*int32)(unsafe.Add(a, _consts[49]))
	if Aj != 0 {
		goto e7
	}
	lo = 21
e8:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OZ)+Ax))) = uint8(lo)
	Ay = 0
	Az = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Az + 1
	aQ = c + lg
	ge = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if -1 < ge {
		lr = ge
		goto e9
	}
	i9 = base.F64_convert_i32_u(ge)
	if base.F64_lt(i9, float64(0)) != 0 {
		goto fa
	}
	lp = 2147483647
fb:
	if base.F64_ne(i9, i9) != 0 {
		goto fc
	}
	lq = lp
fd:
	lr = lq
e9:
	ls = b + 848
	AA = 0
	AB = *(*int32)(unsafe.Add(a, _consts[49]))
	lt = AB + 2
	gf = *(*int32)(unsafe.Add(a, _consts[50]))
	if lt <= gf {
		goto fe
	}
	if gf != 0 {
		goto ff
	}
	cU = float64(4096)
fg:
	if base.F64_gt(cU, float64(-2.147483649e+09)) == 0 {
		goto aZ
	}
	if base.F64_lt(cU, float64(2.147483648e+09)) == 0 {
		goto aZ
	}
	lu = base.I32_trunc_sat_f64_s(cU)
fh:
	G = lu
fi:
	if G < lt {
		G = G << 1
		goto fi
	}
	if uint32(G) < 8193 {
		goto fj
	}
	AD = Fn1760(m, G, 0)
	a = m.M
	bX = AD
z:
	lw = 2147483647
	if uint32(bX) < uint32(lw) {
		goto fk
	}
	gh = lw
fl:
	v5 = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(v5, float64(0)) != 0 {
		goto a0
	}
	AL = 0
	lx = *(*int32)(unsafe.Add(a, _consts[49]))
	if lx == AL {
		goto a0
	}
	ly = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ly+gh, ly+base.I32_trunc_sat_f64_u(v5), lx)
a0:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	AM = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gh)
	*(*int32)(unsafe.Add(a, _consts[50])) = G
fe:
	up = 0
	*(*int64)(unsafe.Add(a, uint32(ls)+8)) = up
	*(*int64)(unsafe.Add(a, uint32(ls))) = up
	AN = 0
	lz = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = lz + 2
	O0 = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(lz+(c+base.I32_trunc_sat_f64_u(O0))))) = uint16(lr)
	AO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if AO == AN {
		goto a
	}
	bY = 0
	fm = float64(0)
fm:
	if -1 < bY {
		aS = bY
		goto fn
	}
	if base.F64_gt(fm, float64(0)) != 0 {
		goto fo
	}
	lA = 0
fp:
	aS = lA
fn:
	if 2147483646 < uint32(aS) {
		goto a1
	}
	if base.F64_ne(fm, base.F64_convert_i32_u(aS)) != 0 {
		goto a1
	}
	ja = float64(0)
	AP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(AP) <= uint32(aS) {
		n = ja
		goto g
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if uint32(AQ) <= uint32(aS) {
		n = ja
		goto g
	}
	AR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bA = *(*int64)(unsafe.Add(a, uint32(c+AR+aS<<3)))
	if bA == 0 {
		n = ja
		goto g
	}
	if 18444492273895866367 < uint64(bA) {
		goto fq
	}
	n = base.F64_reinterpret_i64(bA)
g:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto a2
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto a2
	}
	lE = base.I32_trunc_sat_f64_s(n)
fr:
	lF = b + 848
	AT = 0
	AU = *(*int32)(unsafe.Add(a, _consts[49]))
	lG = AU + 2
	gi = *(*int32)(unsafe.Add(a, _consts[50]))
	if lG <= gi {
		goto fs
	}
	if gi != 0 {
		goto ft
	}
	cV = float64(4096)
fu:
	if base.F64_gt(cV, float64(-2.147483649e+09)) == 0 {
		goto a3
	}
	if base.F64_lt(cV, float64(2.147483648e+09)) == 0 {
		goto a3
	}
	lH = base.I32_trunc_sat_f64_s(cV)
fv:
	H = lH
fw:
	if H < lG {
		H = H << 1
		goto fw
	}
	if uint32(H) < 8193 {
		goto fx
	}
	AW = Fn1760(m, H, 0)
	a = m.M
	bZ = AW
A:
	lJ = 2147483647
	if uint32(bZ) < uint32(lJ) {
		goto fy
	}
	gk = lJ
fz:
	v6 = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(v6, float64(0)) != 0 {
		goto a4
	}
	A4 = 0
	lK = *(*int32)(unsafe.Add(a, _consts[49]))
	if lK == A4 {
		goto a4
	}
	lL = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, lL+gk, lL+base.I32_trunc_sat_f64_u(v6), lK)
a4:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	A5 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gk)
	*(*int32)(unsafe.Add(a, _consts[50])) = H
fs:
	ur = 0
	*(*int64)(unsafe.Add(a, uint32(lF)+8)) = ur
	*(*int64)(unsafe.Add(a, uint32(lF))) = ur
	A6 = 0
	lM = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = lM + 2
	O2 = *(*float64)(unsafe.Add(a, _consts[48]))
	lN = 1
	A7 = lE + lN
	*(*uint16)(unsafe.Add(a, uint32(lM+(c+base.I32_trunc_sat_f64_u(O2))))) = uint16(A7)
	lO = bY + lN
	if lO < bY {
		goto fA
	}
	gl = lO
fB:
	v7 = base.F64_convert_i32_s(gl)
	A8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(v7, base.F64_convert_i32_u(A8)) != 0 {
		bY = gl
		fm = v7
		goto fm
	}
	goto a
cB:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if k2&16 != 0 {
		goto fC
	}
	v2 = float64(22)
fD:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = v2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(k2 & 3)
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e5
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = NK
	Fn1860(m, b+848, b+256, b+240)
	a = m.M
	bB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_gt(bB, float64(-2.147483649e+09)) == 0 {
		goto a5
	}
	if base.F64_lt(bB, float64(2.147483648e+09)) == 0 {
		goto a5
	}
	k5 = base.I32_trunc_sat_f64_s(bB)
fE:
	k6 = b + 848
	zX = 0
	zY = *(*int32)(unsafe.Add(a, _consts[49]))
	k7 = zY + 1
	f7 = *(*int32)(unsafe.Add(a, _consts[50]))
	if k7 <= f7 {
		goto fF
	}
	if f7 != 0 {
		goto fG
	}
	cS = float64(4096)
fH:
	if base.F64_gt(cS, float64(-2.147483649e+09)) == 0 {
		goto a6
	}
	if base.F64_lt(cS, float64(2.147483648e+09)) == 0 {
		goto a6
	}
	k8 = base.I32_trunc_sat_f64_s(cS)
fI:
	E = k8
fJ:
	if E < k7 {
		E = E << 1
		goto fJ
	}
	if uint32(E) < 8193 {
		goto fK
	}
	z0 = Fn1760(m, E, 0)
	a = m.M
	bV = z0
B:
	la = 2147483647
	if uint32(bV) < uint32(la) {
		goto fL
	}
	f9 = la
fM:
	v3 = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(v3, float64(0)) != 0 {
		goto a7
	}
	z8 = 0
	lb = *(*int32)(unsafe.Add(a, _consts[49]))
	if lb == z8 {
		goto a7
	}
	lc = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, lc+f9, lc+base.I32_trunc_sat_f64_u(v3), lb)
a7:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	z9 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(f9)
	*(*int32)(unsafe.Add(a, _consts[50])) = E
fF:
	um = 0
	*(*int64)(unsafe.Add(a, uint32(k6)+8)) = um
	*(*int64)(unsafe.Add(a, uint32(k6))) = um
	Aa = 0
	OV = *(*float64)(unsafe.Add(a, _consts[48]))
	Ab = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OV)+Ab))) = uint8(k5)
	Ac = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Ac + 1
	goto a
cA:
	kV = b + 848
	zG = 0
	zH = *(*int32)(unsafe.Add(a, _consts[49]))
	kW = zH + 1
	f4 = *(*int32)(unsafe.Add(a, _consts[50]))
	if kW <= f4 {
		goto fN
	}
	if f4 != 0 {
		goto fO
	}
	cR = float64(4096)
fP:
	if base.F64_gt(cR, float64(-2.147483649e+09)) == 0 {
		goto a8
	}
	if base.F64_lt(cR, float64(2.147483648e+09)) == 0 {
		goto a8
	}
	kX = base.I32_trunc_sat_f64_s(cR)
fQ:
	D = kX
fR:
	if D < kW {
		D = D << 1
		goto fR
	}
	if uint32(D) < 8193 {
		goto fS
	}
	zJ = Fn1760(m, D, 0)
	a = m.M
	bU = zJ
C:
	kZ = 2147483647
	if uint32(bU) < uint32(kZ) {
		goto fT
	}
	f6 = kZ
fU:
	v1 = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(v1, float64(0)) != 0 {
		goto a9
	}
	zR = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[49]))
	if k0 == zR {
		goto a9
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, k1+f6, k1+base.I32_trunc_sat_f64_u(v1), k0)
a9:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	zS = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(f6)
	*(*int32)(unsafe.Add(a, _consts[50])) = D
fN:
	ul = 0
	*(*int64)(unsafe.Add(a, uint32(kV)+8)) = ul
	*(*int64)(unsafe.Add(a, uint32(kV))) = ul
	zT = 0
	OU = *(*float64)(unsafe.Add(a, _consts[48]))
	zU = *(*int32)(unsafe.Add(a, _consts[49]))
	zV = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OU)+zU))) = uint8(zV)
	zW = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = zW + 1
	goto a
cz:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch dI {
	case 0:
		goto fV
	default:
	case 2:
		goto fW
	}
	OO = *(*float64)(unsafe.Add(a, _consts[47]))
	dL = base.I32_trunc_sat_f64_u(OO)
D:
	kn = dI + dH
	yR = *(*int32)(unsafe.Add(a, uint32(c+dL+kn<<3+-4)))
	if 255 < yR {
		goto fX
	}
	ko = b + 848
	yS = 0
	yT = *(*int32)(unsafe.Add(a, _consts[49]))
	kp = yT + 1
	fS = *(*int32)(unsafe.Add(a, _consts[50]))
	if kp <= fS {
		goto fY
	}
	if fS != 0 {
		goto fZ
	}
	cO = float64(4096)
f0:
	if base.F64_gt(cO, float64(-2.147483649e+09)) == 0 {
		goto ba
	}
	if base.F64_lt(cO, float64(2.147483648e+09)) == 0 {
		goto ba
	}
	kq = base.I32_trunc_sat_f64_s(cO)
f1:
	A = kq
f2:
	if A < kp {
		A = A << 1
		goto f2
	}
	if uint32(A) < 8193 {
		goto f3
	}
	yV = Fn1760(m, A, 0)
	a = m.M
	bQ = yV
E:
	ks = 2147483647
	if uint32(bQ) < uint32(ks) {
		goto f4
	}
	fU = ks
f5:
	vW = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(vW, float64(0)) != 0 {
		goto bb
	}
	y3 = 0
	kt = *(*int32)(unsafe.Add(a, _consts[49]))
	if kt == y3 {
		goto bb
	}
	ku = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ku+fU, ku+base.I32_trunc_sat_f64_u(vW), kt)
bb:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	y4 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(fU)
	*(*int32)(unsafe.Add(a, _consts[50])) = A
fY:
	ui = 0
	*(*int64)(unsafe.Add(a, uint32(ko)+8)) = ui
	*(*int64)(unsafe.Add(a, uint32(ko))) = ui
	y5 = 0
	OP = *(*float64)(unsafe.Add(a, _consts[48]))
	y6 = *(*int32)(unsafe.Add(a, _consts[49]))
	y7 = 4
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OP)+y6))) = uint8(y7)
	kv = *(*int32)(unsafe.Add(a, _consts[49]))
	fV = kv + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = fV
	kw = b + 848
	kx = kv + 33
	fW = *(*int32)(unsafe.Add(a, _consts[50]))
	if kx <= fW {
		goto f6
	}
	if fW != 0 {
		goto f7
	}
	cP = float64(4096)
f8:
	if base.F64_gt(cP, float64(-2.147483649e+09)) == 0 {
		goto bc
	}
	if base.F64_lt(cP, float64(2.147483648e+09)) == 0 {
		goto bc
	}
	ky = base.I32_trunc_sat_f64_s(cP)
f9:
	B = ky
ga:
	if B < kx {
		B = B << 1
		goto ga
	}
	if uint32(B) < 8193 {
		goto gb
	}
	y9 = Fn1760(m, B, 0)
	a = m.M
	bR = y9
F:
	kA = 2147483647
	if uint32(bR) < uint32(kA) {
		goto gc
	}
	fY = kA
gd:
	vX = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(vX, float64(0)) != 0 {
		goto bd
	}
	zh = 0
	kB = *(*int32)(unsafe.Add(a, _consts[49]))
	if kB == zh {
		goto bd
	}
	kC = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, kC+fY, kC+base.I32_trunc_sat_f64_u(vX), kB)
bd:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	zi = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(fY)
	*(*int32)(unsafe.Add(a, _consts[50])) = B
f6:
	uj = 0
	*(*int64)(unsafe.Add(a, uint32(kw)+8)) = uj
	*(*int64)(unsafe.Add(a, uint32(kw))) = uj
	zj = 0
	OQ = *(*float64)(unsafe.Add(a, _consts[48]))
	dO = c + base.I32_trunc_sat_f64_u(OQ) + fV
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(dO)+24)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+16)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO))) = e4
	zk = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = zk + 32
	if dI < 1 {
		goto a
	}
	OR = *(*float64)(unsafe.Add(a, _consts[47]))
	dP = dH
	i6 = OR
ge:
	kD = base.I32_trunc_sat_f64_u(i6)
	kE = dP << 3
	kF = *(*int32)(unsafe.Add(a, uint32(c+kD+kE)))
	kG = c + kE
	zl = *(*int32)(unsafe.Add(a, uint32(kG+kD)+4))
	if zl < kF {
		vZ = i6
		goto gf
	}
	bS = kF
gg:
	OS = *(*float64)(unsafe.Add(a, _consts[48]))
	kH = bS>>3 + fV + base.I32_trunc_sat_f64_u(OS)
	kI = 2147483647
	if uint32(kH) < uint32(kI) {
		goto gh
	}
	kJ = kI
gi:
	kK = c + kJ
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	kL = 1
	zn = int32(int64(zm) | int64(kL<<(uint(bS&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(zn)
	kM = bS + kL
	if kM < bS {
		goto gj
	}
	fZ = kM
gk:
	vY = *(*float64)(unsafe.Add(a, _consts[47]))
	zo = *(*int32)(unsafe.Add(a, uint32(kG+base.I32_trunc_sat_f64_u(vY))+4))
	if fZ <= zo {
		bS = fZ
		goto gg
	}
	vZ = vY
gf:
	kN = dP + 1
	if kN < dP {
		goto gl
	}
	f0 = kN
gm:
	if f0 < kn {
		dP = f0
		i6 = vZ
		goto ge
	}
	goto a
cy:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 255 < bI {
		goto gn
	}
	jf = b + 848
	wU = 0
	wV = *(*int32)(unsafe.Add(a, _consts[49]))
	jg = wV + 1
	fs = *(*int32)(unsafe.Add(a, _consts[50]))
	if jg <= fs {
		goto gp
	}
	if fs != 0 {
		goto gq
	}
	cH = float64(4096)
gr:
	if base.F64_gt(cH, float64(-2.147483649e+09)) == 0 {
		goto be
	}
	if base.F64_lt(cH, float64(2.147483648e+09)) == 0 {
		goto be
	}
	jh = base.I32_trunc_sat_f64_s(cH)
gs:
	t = jh
gt:
	if t < jg {
		t = t << 1
		goto gt
	}
	if uint32(t) < 8193 {
		goto gu
	}
	wX = Fn1760(m, t, 0)
	a = m.M
	bJ = wX
G:
	jj = 2147483647
	if uint32(bJ) < uint32(jj) {
		goto gv
	}
	fu = jj
gw:
	vP = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(vP, float64(0)) != 0 {
		goto bf
	}
	w5 = 0
	jk = *(*int32)(unsafe.Add(a, _consts[49]))
	if jk == w5 {
		goto bf
	}
	jl = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, jl+fu, jl+base.I32_trunc_sat_f64_u(vP), jk)
bf:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	w6 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(fu)
	*(*int32)(unsafe.Add(a, _consts[50])) = t
gp:
	t8 = 0
	*(*int64)(unsafe.Add(a, uint32(jf)+8)) = t8
	*(*int64)(unsafe.Add(a, uint32(jf))) = t8
	w7 = 0
	OB = *(*float64)(unsafe.Add(a, _consts[48]))
	w8 = *(*int32)(unsafe.Add(a, _consts[49]))
	jm = 1
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OB)+w8))) = uint8(jm)
	jn = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = jn + jm
	jo = b + 848
	jp = jn + 2
	fv = *(*int32)(unsafe.Add(a, _consts[50]))
	if jp <= fv {
		goto gx
	}
	if fv != 0 {
		goto gy
	}
	cI = float64(4096)
gz:
	if base.F64_gt(cI, float64(-2.147483649e+09)) == 0 {
		goto bg
	}
	if base.F64_lt(cI, float64(2.147483648e+09)) == 0 {
		goto bg
	}
	jq = base.I32_trunc_sat_f64_s(cI)
gA:
	u = jq
gB:
	if u < jp {
		u = u << 1
		goto gB
	}
	if uint32(u) < 8193 {
		goto gC
	}
	xa = Fn1760(m, u, 0)
	a = m.M
	bK = xa
H:
	js = 2147483647
	if uint32(bK) < uint32(js) {
		goto gD
	}
	fx = js
gE:
	vQ = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(vQ, float64(0)) != 0 {
		goto bh
	}
	xi = 0
	jt = *(*int32)(unsafe.Add(a, _consts[49]))
	if jt == xi {
		goto bh
	}
	ju = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ju+fx, ju+base.I32_trunc_sat_f64_u(vQ), jt)
bh:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	xj = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(fx)
	*(*int32)(unsafe.Add(a, _consts[50])) = u
gx:
	t9 = 0
	*(*int64)(unsafe.Add(a, uint32(jo)+8)) = t9
	*(*int64)(unsafe.Add(a, uint32(jo))) = t9
	xk = 0
	OC = *(*float64)(unsafe.Add(a, _consts[48]))
	xl = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OC)+xl))) = uint8(bI)
	xm = *(*int32)(unsafe.Add(a, _consts[49]))
	fK = xm + 1
bi:
	*(*int32)(unsafe.Add(a, _consts[49])) = fK
	goto a
gn:
	if 65535 < uint32(bI) {
		goto gF
	}
	jv = b + 848
	xn = 0
	xo = *(*int32)(unsafe.Add(a, _consts[49]))
	jw = xo + 1
	fy = *(*int32)(unsafe.Add(a, _consts[50]))
	if jw <= fy {
		goto gG
	}
	if fy != 0 {
		goto gH
	}
	cJ = float64(4096)
gI:
	if base.F64_gt(cJ, float64(-2.147483649e+09)) == 0 {
		goto bj
	}
	if base.F64_lt(cJ, float64(2.147483648e+09)) == 0 {
		goto bj
	}
	jx = base.I32_trunc_sat_f64_s(cJ)
gJ:
	v = jx
gK:
	if v < jw {
		v = v << 1
		goto gK
	}
	if uint32(v) < 8193 {
		goto gL
	}
	xq = Fn1760(m, v, 0)
	a = m.M
	bL = xq
I:
	jz = 2147483647
	if uint32(bL) < uint32(jz) {
		goto gM
	}
	fA = jz
gN:
	vR = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(vR, float64(0)) != 0 {
		goto bk
	}
	xy = 0
	jA = *(*int32)(unsafe.Add(a, _consts[49]))
	if jA == xy {
		goto bk
	}
	jB = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, jB+fA, jB+base.I32_trunc_sat_f64_u(vR), jA)
bk:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	xz = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(fA)
	*(*int32)(unsafe.Add(a, _consts[50])) = v
gG:
	ua = 0
	*(*int64)(unsafe.Add(a, uint32(jv)+8)) = ua
	*(*int64)(unsafe.Add(a, uint32(jv))) = ua
	xA = 0
	OD = *(*float64)(unsafe.Add(a, _consts[48]))
	xB = *(*int32)(unsafe.Add(a, _consts[49]))
	xC = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OD)+xB))) = uint8(xC)
	jC = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = jC + 1
	jD = b + 848
	jE = jC + 3
	fB = *(*int32)(unsafe.Add(a, _consts[50]))
	if jE <= fB {
		goto gO
	}
	if fB != 0 {
		goto gP
	}
	cK = float64(4096)
gQ:
	if base.F64_gt(cK, float64(-2.147483649e+09)) == 0 {
		goto bl
	}
	if base.F64_lt(cK, float64(2.147483648e+09)) == 0 {
		goto bl
	}
	jF = base.I32_trunc_sat_f64_s(cK)
gR:
	w = jF
gS:
	if w < jE {
		w = w << 1
		goto gS
	}
	if uint32(w) < 8193 {
		goto gT
	}
	xE = Fn1760(m, w, 0)
	a = m.M
	bM = xE
J:
	jH = 2147483647
	if uint32(bM) < uint32(jH) {
		goto gU
	}
	fD = jH
gV:
	vS = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(vS, float64(0)) != 0 {
		goto bm
	}
	xM = 0
	jI = *(*int32)(unsafe.Add(a, _consts[49]))
	if jI == xM {
		goto bm
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, jJ+fD, jJ+base.I32_trunc_sat_f64_u(vS), jI)
bm:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	xN = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(fD)
	*(*int32)(unsafe.Add(a, _consts[50])) = w
gO:
	ub = 0
	*(*int64)(unsafe.Add(a, uint32(jD)+8)) = ub
	*(*int64)(unsafe.Add(a, uint32(jD))) = ub
	xO = 0
	OE = *(*float64)(unsafe.Add(a, _consts[48]))
	jK = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OE)+jK))) = uint16(bI)
	fK = jK + 2
	goto bi
be:
	wW = Fn1747(m, cH)
	a = m.M
	jh = wW
	goto gs
gq:
	cH = base.F64_convert_i32_s(fs)
	goto gr
gu:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[55]))))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<1)+uint32(_consts[13]))))
	ft = ji * 12
	aC = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[14])))
	wY = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[15])))
	if uint32(wY) <= uint32(aC) {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[14]))) = aC + dB
	wZ = 0
	w0 = *(*int32)(unsafe.Add(a, _consts[16]))
	w1 = 254
	*(*uint8)(unsafe.Add(a, uint32(w0+int32(uint32(aC)>>4)))) = uint8(w1)
	if dB == wZ {
		bJ = aC
		goto G
	}
	w2 = 0
	w3 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, w3+aC, w2, dB)
	bJ = aC
	goto G
gW:
	w4 = Fn1760(m, dB, 0)
	a = m.M
	bJ = w4
	goto G
gv:
	fu = bJ
	goto gw
bg:
	w9 = Fn1747(m, cI)
	a = m.M
	jq = w9
	goto gA
gy:
	cI = base.F64_convert_i32_s(fv)
	goto gz
gC:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[55]))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(jr<<1)+uint32(_consts[13]))))
	fw = jr * 12
	aD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[14])))
	xb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[15])))
	if uint32(xb) <= uint32(aD) {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[14]))) = aD + dC
	xc = 0
	xd = *(*int32)(unsafe.Add(a, _consts[16]))
	xe = 254
	*(*uint8)(unsafe.Add(a, uint32(xd+int32(uint32(aD)>>4)))) = uint8(xe)
	if dC == xc {
		bK = aD
		goto H
	}
	xf = 0
	xg = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, xg+aD, xf, dC)
	bK = aD
	goto H
gX:
	xh = Fn1760(m, dC, 0)
	a = m.M
	bK = xh
	goto H
gD:
	fx = bK
	goto gE
gF:
	jL = b + 848
	xP = 0
	xQ = *(*int32)(unsafe.Add(a, _consts[49]))
	jM = xQ + 1
	fE = *(*int32)(unsafe.Add(a, _consts[50]))
	if jM <= fE {
		goto gY
	}
	if fE != 0 {
		goto gZ
	}
	cL = float64(4096)
g0:
	if base.F64_gt(cL, float64(-2.147483649e+09)) == 0 {
		goto bn
	}
	if base.F64_lt(cL, float64(2.147483648e+09)) == 0 {
		goto bn
	}
	jN = base.I32_trunc_sat_f64_s(cL)
g1:
	x = jN
g2:
	if x < jM {
		x = x << 1
		goto g2
	}
	if uint32(x) < 8193 {
		goto g3
	}
	xS = Fn1760(m, x, 0)
	a = m.M
	bN = xS
K:
	jP = 2147483647
	if uint32(bN) < uint32(jP) {
		goto g4
	}
	fG = jP
g5:
	vT = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(vT, float64(0)) != 0 {
		goto bo
	}
	x0 = 0
	jQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if jQ == x0 {
		goto bo
	}
	jR = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, jR+fG, jR+base.I32_trunc_sat_f64_u(vT), jQ)
bo:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	x1 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(fG)
	*(*int32)(unsafe.Add(a, _consts[50])) = x
gY:
	uc = 0
	*(*int64)(unsafe.Add(a, uint32(jL)+8)) = uc
	*(*int64)(unsafe.Add(a, uint32(jL))) = uc
	x2 = 0
	OF = *(*float64)(unsafe.Add(a, _consts[48]))
	x3 = *(*int32)(unsafe.Add(a, _consts[49]))
	x4 = 29
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OF)+x3))) = uint8(x4)
	jS = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = jS + 1
	jT = b + 848
	jU = jS + 5
	fH = *(*int32)(unsafe.Add(a, _consts[50]))
	if jU <= fH {
		goto g6
	}
	if fH != 0 {
		goto g7
	}
	cM = float64(4096)
g8:
	if base.F64_gt(cM, float64(-2.147483649e+09)) == 0 {
		goto bp
	}
	if base.F64_lt(cM, float64(2.147483648e+09)) == 0 {
		goto bp
	}
	jV = base.I32_trunc_sat_f64_s(cM)
g9:
	y = jV
ha:
	if y < jU {
		y = y << 1
		goto ha
	}
	if uint32(y) < 8193 {
		goto hb
	}
	x6 = Fn1760(m, y, 0)
	a = m.M
	bO = x6
L:
	jX = 2147483647
	if uint32(bO) < uint32(jX) {
		goto hc
	}
	fJ = jX
hd:
	vU = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(vU, float64(0)) != 0 {
		goto bq
	}
	ye = 0
	jY = *(*int32)(unsafe.Add(a, _consts[49]))
	if jY == ye {
		goto bq
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, jZ+fJ, jZ+base.I32_trunc_sat_f64_u(vU), jY)
bq:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	yf = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(fJ)
	*(*int32)(unsafe.Add(a, _consts[50])) = y
g6:
	ud = 0
	*(*int64)(unsafe.Add(a, uint32(jT)+8)) = ud
	*(*int64)(unsafe.Add(a, uint32(jT))) = ud
	yg = 0
	OG = *(*float64)(unsafe.Add(a, _consts[48]))
	yh = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OG)+yh))) = bI
	yi = *(*int32)(unsafe.Add(a, _consts[49]))
	fK = yi + 4
	goto bi
bj:
	xp = Fn1747(m, cJ)
	a = m.M
	jx = xp
	goto gJ
gH:
	cJ = base.F64_convert_i32_s(fy)
	goto gI
gL:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[55]))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(jy<<1)+uint32(_consts[13]))))
	fz = jy * 12
	aE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[14])))
	xr = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[15])))
	if uint32(xr) <= uint32(aE) {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[14]))) = aE + dD
	xs = 0
	xt = *(*int32)(unsafe.Add(a, _consts[16]))
	xu = 254
	*(*uint8)(unsafe.Add(a, uint32(xt+int32(uint32(aE)>>4)))) = uint8(xu)
	if dD == xs {
		bL = aE
		goto I
	}
	xv = 0
	xw = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, xw+aE, xv, dD)
	bL = aE
	goto I
he:
	xx = Fn1760(m, dD, 0)
	a = m.M
	bL = xx
	goto I
gM:
	fA = bL
	goto gN
bl:
	xD = Fn1747(m, cK)
	a = m.M
	jF = xD
	goto gR
gP:
	cK = base.F64_convert_i32_s(fB)
	goto gQ
gT:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[55]))))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(jG<<1)+uint32(_consts[13]))))
	fC = jG * 12
	aF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[14])))
	xF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[15])))
	if uint32(xF) <= uint32(aF) {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[14]))) = aF + dE
	xG = 0
	xH = *(*int32)(unsafe.Add(a, _consts[16]))
	xI = 254
	*(*uint8)(unsafe.Add(a, uint32(xH+int32(uint32(aF)>>4)))) = uint8(xI)
	if dE == xG {
		bM = aF
		goto J
	}
	xJ = 0
	xK = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, xK+aF, xJ, dE)
	bM = aF
	goto J
hf:
	xL = Fn1760(m, dE, 0)
	a = m.M
	bM = xL
	goto J
gU:
	fD = bM
	goto gV
bn:
	xR = Fn1747(m, cL)
	a = m.M
	jN = xR
	goto g1
gZ:
	cL = base.F64_convert_i32_s(fE)
	goto g0
g3:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[55]))))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(jO<<1)+uint32(_consts[13]))))
	fF = jO * 12
	aG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[14])))
	xT = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[15])))
	if uint32(xT) <= uint32(aG) {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[14]))) = aG + dF
	xU = 0
	xV = *(*int32)(unsafe.Add(a, _consts[16]))
	xW = 254
	*(*uint8)(unsafe.Add(a, uint32(xV+int32(uint32(aG)>>4)))) = uint8(xW)
	if dF == xU {
		bN = aG
		goto K
	}
	xX = 0
	xY = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, xY+aG, xX, dF)
	bN = aG
	goto K
hg:
	xZ = Fn1760(m, dF, 0)
	a = m.M
	bN = xZ
	goto K
g4:
	fG = bN
	goto g5
bp:
	x5 = Fn1747(m, cM)
	a = m.M
	jV = x5
	goto g9
g7:
	cM = base.F64_convert_i32_s(fH)
	goto g8
hb:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[55]))))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(jW<<1)+uint32(_consts[13]))))
	fI = jW * 12
	aH = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[14])))
	x7 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[15])))
	if uint32(x7) <= uint32(aH) {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[14]))) = aH + dG
	x8 = 0
	x9 = *(*int32)(unsafe.Add(a, _consts[16]))
	ya = 254
	*(*uint8)(unsafe.Add(a, uint32(x9+int32(uint32(aH)>>4)))) = uint8(ya)
	if dG == x8 {
		bO = aH
		goto L
	}
	yb = 0
	yc = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, yc+aH, yb, dG)
	bO = aH
	goto L
hh:
	yd = Fn1760(m, dG, 0)
	a = m.M
	bO = yd
	goto L
hc:
	fJ = bO
	goto hd
fW:
	OI = *(*float64)(unsafe.Add(a, _consts[47]))
	dK = base.I32_trunc_sat_f64_u(OI)
	j7 = c + dK
	fO = dH << 3
	j8 = j7 + fO
	yA = *(*int32)(unsafe.Add(a, uint32(j8)))
	yB = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	if yA != yB {
		dL = dK
		goto D
	}
	j9 = fO + 8
	ka = j7 + j9
	yC = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	if yC != kb {
		dL = dK
		goto D
	}
	if 55295 < kb {
		dL = dK
		goto D
	}
	kc = b + 848
	yD = 3
	yE = 0
	yF = m.G0
	kd = 16
	fP = yF - kd
	m.G0 = fP
	ke = 1
	Fn850(m, fP, ke)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, _consts[10]))
	OJ = *(*float64)(unsafe.Add(a, _consts[48]))
	yH = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(yG+base.I32_trunc_sat_f64_u(OJ)+yH))) = uint8(yD)
	uf = 0
	*(*int64)(unsafe.Add(a, uint32(kc))) = uf
	*(*int64)(unsafe.Add(a, uint32(kc)+8)) = uf
	yI = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = yI + ke
	m.G0 = fP + kd
	kf = b + 848
	yJ = 0
	OK = *(*float64)(unsafe.Add(a, _consts[47]))
	yK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OK)+fO)))
	yL = m.G0
	kg = 16
	fQ = yL - kg
	m.G0 = fQ
	kh = 2
	Fn850(m, fQ, kh)
	a = m.M
	ug = 0
	*(*int64)(unsafe.Add(a, uint32(kf))) = ug
	*(*int64)(unsafe.Add(a, uint32(kf)+8)) = ug
	ki = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = ki + kh
	yM = *(*int32)(unsafe.Add(a, _consts[10]))
	OL = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(ki+(yM+base.I32_trunc_sat_f64_u(OL))))) = uint16(yK)
	m.G0 = fQ + kg
	kj = b + 848
	yN = 0
	OM = *(*float64)(unsafe.Add(a, _consts[47]))
	yO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OM)+j9)))
	yP = m.G0
	kk = 16
	fR = yP - kk
	m.G0 = fR
	kl = 2
	Fn850(m, fR, kl)
	a = m.M
	uh = 0
	*(*int64)(unsafe.Add(a, uint32(kj))) = uh
	*(*int64)(unsafe.Add(a, uint32(kj)+8)) = uh
	km = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = km + kl
	yQ = *(*int32)(unsafe.Add(a, _consts[10]))
	ON = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(km+(yQ+base.I32_trunc_sat_f64_u(ON))))) = uint16(yO)
	m.G0 = fR + kk
	goto a
fV:
	j0 = b + 848
	yj = 0
	yk = *(*int32)(unsafe.Add(a, _consts[49]))
	j1 = yk + 1
	fL = *(*int32)(unsafe.Add(a, _consts[50]))
	if j1 <= fL {
		goto hi
	}
	if fL != 0 {
		goto hj
	}
	cN = float64(4096)
hk:
	if base.F64_gt(cN, float64(-2.147483649e+09)) == 0 {
		goto br
	}
	if base.F64_lt(cN, float64(2.147483648e+09)) == 0 {
		goto br
	}
	j2 = base.I32_trunc_sat_f64_s(cN)
hl:
	z = j2
hm:
	if z < j1 {
		z = z << 1
		goto hm
	}
	if uint32(z) < 8193 {
		goto hn
	}
	ym = Fn1760(m, z, 0)
	a = m.M
	bP = ym
M:
	j4 = 2147483647
	if uint32(bP) < uint32(j4) {
		goto ho
	}
	fN = j4
hp:
	vV = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(vV, float64(0)) != 0 {
		goto bs
	}
	yu = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[49]))
	if j5 == yu {
		goto bs
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, j6+fN, j6+base.I32_trunc_sat_f64_u(vV), j5)
bs:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	yv = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(fN)
	*(*int32)(unsafe.Add(a, _consts[50])) = z
hi:
	ue = 0
	*(*int64)(unsafe.Add(a, uint32(j0)+8)) = ue
	*(*int64)(unsafe.Add(a, uint32(j0))) = ue
	yw = 0
	OH = *(*float64)(unsafe.Add(a, _consts[48]))
	yx = *(*int32)(unsafe.Add(a, _consts[49]))
	yy = 28
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OH)+yx))) = uint8(yy)
	yz = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = yz + 1
	goto a
br:
	yl = Fn1747(m, cN)
	a = m.M
	j2 = yl
	goto hl
hj:
	cN = base.F64_convert_i32_s(fL)
	goto hk
hn:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[55]))))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(j3<<1)+uint32(_consts[13]))))
	fM = j3 * 12
	aI = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[14])))
	yn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[15])))
	if uint32(yn) <= uint32(aI) {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[14]))) = aI + dJ
	yo = 0
	yp = *(*int32)(unsafe.Add(a, _consts[16]))
	yq = 254
	*(*uint8)(unsafe.Add(a, uint32(yp+int32(uint32(aI)>>4)))) = uint8(yq)
	if dJ == yo {
		bP = aI
		goto M
	}
	yr = 0
	ys = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, ys+aI, yr, dJ)
	bP = aI
	goto M
hq:
	yt = Fn1760(m, dJ, 0)
	a = m.M
	bP = yt
	goto M
ho:
	fN = bP
	goto hp
fX:
	kO = b + 848
	zp = 0
	zq = *(*int32)(unsafe.Add(a, _consts[49]))
	kP = zq + 1
	f1 = *(*int32)(unsafe.Add(a, _consts[50]))
	if kP <= f1 {
		goto hr
	}
	if f1 != 0 {
		goto hs
	}
	cQ = float64(4096)
ht:
	if base.F64_gt(cQ, float64(-2.147483649e+09)) == 0 {
		goto bt
	}
	if base.F64_lt(cQ, float64(2.147483648e+09)) == 0 {
		goto bt
	}
	kQ = base.I32_trunc_sat_f64_s(cQ)
hu:
	C = kQ
hv:
	if C < kP {
		C = C << 1
		goto hv
	}
	if uint32(C) < 8193 {
		goto hw
	}
	zs = Fn1760(m, C, 0)
	a = m.M
	bT = zs
N:
	kS = 2147483647
	if uint32(bT) < uint32(kS) {
		goto hx
	}
	f3 = kS
hy:
	v0 = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(v0, float64(0)) != 0 {
		goto bu
	}
	zA = 0
	kT = *(*int32)(unsafe.Add(a, _consts[49]))
	if kT == zA {
		goto bu
	}
	kU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, kU+f3, kU+base.I32_trunc_sat_f64_u(v0), kT)
bu:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	zB = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(f3)
	*(*int32)(unsafe.Add(a, _consts[50])) = C
hr:
	uk = 0
	*(*int64)(unsafe.Add(a, uint32(kO)+8)) = uk
	*(*int64)(unsafe.Add(a, uint32(kO))) = uk
	zC = 0
	OT = *(*float64)(unsafe.Add(a, _consts[48]))
	zD = *(*int32)(unsafe.Add(a, _consts[49]))
	zE = 5
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OT)+zD))) = uint8(zE)
	zF = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = zF + 1
	Fn762(m, b+848, dH, dI)
	a = m.M
	goto a
ba:
	yU = Fn1747(m, cO)
	a = m.M
	kq = yU
	goto f1
fZ:
	cO = base.F64_convert_i32_s(fS)
	goto f0
f3:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[55]))))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(kr<<1)+uint32(_consts[13]))))
	fT = kr * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[14])))
	yW = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[15])))
	if uint32(yW) <= uint32(aJ) {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[14]))) = aJ + dM
	yX = 0
	yY = *(*int32)(unsafe.Add(a, _consts[16]))
	yZ = 254
	*(*uint8)(unsafe.Add(a, uint32(yY+int32(uint32(aJ)>>4)))) = uint8(yZ)
	if dM == yX {
		bQ = aJ
		goto E
	}
	y0 = 0
	y1 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, y1+aJ, y0, dM)
	bQ = aJ
	goto E
hz:
	y2 = Fn1760(m, dM, 0)
	a = m.M
	bQ = y2
	goto E
f4:
	fU = bQ
	goto f5
bc:
	y8 = Fn1747(m, cP)
	a = m.M
	ky = y8
	goto f9
f7:
	cP = base.F64_convert_i32_s(fW)
	goto f8
gb:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[55]))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(kz<<1)+uint32(_consts[13]))))
	fX = kz * 12
	aK = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[14])))
	za = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[15])))
	if uint32(za) <= uint32(aK) {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[14]))) = aK + dN
	zb = 0
	zc = *(*int32)(unsafe.Add(a, _consts[16]))
	zd = 254
	*(*uint8)(unsafe.Add(a, uint32(zc+int32(uint32(aK)>>4)))) = uint8(zd)
	if dN == zb {
		bR = aK
		goto F
	}
	ze = 0
	zf = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, zf+aK, ze, dN)
	bR = aK
	goto F
hA:
	zg = Fn1760(m, dN, 0)
	a = m.M
	bR = zg
	goto F
gc:
	fY = bR
	goto gd
gh:
	kJ = kH
	goto gi
gj:
	fZ = 2147483647
	goto gk
gl:
	f0 = 2147483647
	goto gm
bt:
	zr = Fn1747(m, cQ)
	a = m.M
	kQ = zr
	goto hu
hs:
	cQ = base.F64_convert_i32_s(f1)
	goto ht
hw:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[55]))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(kR<<1)+uint32(_consts[13]))))
	f2 = kR * 12
	aL = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[14])))
	zt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[15])))
	if uint32(zt) <= uint32(aL) {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[14]))) = aL + dQ
	zu = 0
	zv = *(*int32)(unsafe.Add(a, _consts[16]))
	zw = 254
	*(*uint8)(unsafe.Add(a, uint32(zv+int32(uint32(aL)>>4)))) = uint8(zw)
	if dQ == zu {
		bT = aL
		goto N
	}
	zx = 0
	zy = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, zy+aL, zx, dQ)
	bT = aL
	goto N
hB:
	zz = Fn1760(m, dQ, 0)
	a = m.M
	bT = zz
	goto N
hx:
	f3 = bT
	goto hy
a8:
	zI = Fn1747(m, cR)
	a = m.M
	kX = zI
	goto fQ
fO:
	cR = base.F64_convert_i32_s(f4)
	goto fP
fS:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[55]))))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(kY<<1)+uint32(_consts[13]))))
	f5 = kY * 12
	aM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[14])))
	zK = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[15])))
	if uint32(zK) <= uint32(aM) {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[14]))) = aM + dR
	zL = 0
	zM = *(*int32)(unsafe.Add(a, _consts[16]))
	zN = 254
	*(*uint8)(unsafe.Add(a, uint32(zM+int32(uint32(aM)>>4)))) = uint8(zN)
	if dR == zL {
		bU = aM
		goto C
	}
	zO = 0
	zP = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, zP+aM, zO, dR)
	bU = aM
	goto C
hC:
	zQ = Fn1760(m, dR, 0)
	a = m.M
	bU = zQ
	goto C
fT:
	f6 = bU
	goto fU
fC:
	v2 = float64(34)
	goto fD
a5:
	if base.F64_lt(bB, float64(0)) != 0 {
		goto hD
	}
	k3 = 2147483647
hE:
	if base.F64_ne(bB, bB) != 0 {
		goto hF
	}
	k4 = k3
hG:
	k5 = k4
	goto fE
hD:
	k3 = -2147483648
	goto hE
hF:
	k4 = 0
	goto hG
a6:
	zZ = Fn1747(m, cS)
	a = m.M
	k8 = zZ
	goto fI
fG:
	cS = base.F64_convert_i32_s(f7)
	goto fH
fK:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[55]))))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(k9<<1)+uint32(_consts[13]))))
	f8 = k9 * 12
	aN = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[14])))
	z1 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[15])))
	if uint32(z1) <= uint32(aN) {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[14]))) = aN + dS
	z2 = 0
	z3 = *(*int32)(unsafe.Add(a, _consts[16]))
	z4 = 254
	*(*uint8)(unsafe.Add(a, uint32(z3+int32(uint32(aN)>>4)))) = uint8(z4)
	if dS == z2 {
		bV = aN
		goto B
	}
	z5 = 0
	z6 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, z6+aN, z5, dS)
	bV = aN
	goto B
hH:
	z7 = Fn1760(m, dS, 0)
	a = m.M
	bV = z7
	goto B
fL:
	f9 = bV
	goto fM
eU:
	A9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lP = b + 848
	Ba = 0
	Bb = *(*int32)(unsafe.Add(a, _consts[49]))
	lQ = Bb + 1
	gm = *(*int32)(unsafe.Add(a, _consts[50]))
	if lQ <= gm {
		goto hI
	}
	if gm != 0 {
		goto hJ
	}
	cW = float64(4096)
hK:
	if base.F64_gt(cW, float64(-2.147483649e+09)) == 0 {
		goto bv
	}
	if base.F64_lt(cW, float64(2.147483648e+09)) == 0 {
		goto bv
	}
	lR = base.I32_trunc_sat_f64_s(cW)
hL:
	I = lR
hM:
	if I < lQ {
		I = I << 1
		goto hM
	}
	if uint32(I) < 8193 {
		goto hN
	}
	Bd = Fn1760(m, I, 0)
	a = m.M
	b0 = Bd
O:
	lT = 2147483647
	if uint32(b0) < uint32(lT) {
		goto hO
	}
	gp = lT
hP:
	v8 = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(v8, float64(0)) != 0 {
		goto bw
	}
	Bl = 0
	lU = *(*int32)(unsafe.Add(a, _consts[49]))
	if lU == Bl {
		goto bw
	}
	lV = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, lV+gp, lV+base.I32_trunc_sat_f64_u(v8), lU)
bw:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Bm = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gp)
	*(*int32)(unsafe.Add(a, _consts[50])) = I
hI:
	us = 0
	*(*int64)(unsafe.Add(a, uint32(lP)+8)) = us
	*(*int64)(unsafe.Add(a, uint32(lP))) = us
	Bn = 0
	O3 = *(*float64)(unsafe.Add(a, _consts[48]))
	Bo = *(*int32)(unsafe.Add(a, _consts[49]))
	if A9 != 0 {
		goto hQ
	}
	lW = 20
hR:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O3)+Bo))) = uint8(lW)
	Bp = 0
	lX = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = lX + 1
	lY = b + 848
	lZ = lX + 3
	gq = *(*int32)(unsafe.Add(a, _consts[50]))
	if lZ <= gq {
		goto hS
	}
	if gq != 0 {
		goto hT
	}
	cX = float64(4096)
hU:
	if base.F64_gt(cX, float64(-2.147483649e+09)) == 0 {
		goto bx
	}
	if base.F64_lt(cX, float64(2.147483648e+09)) == 0 {
		goto bx
	}
	l3 = base.I32_trunc_sat_f64_s(cX)
hV:
	J = l3
hW:
	if J < lZ {
		J = J << 1
		goto hW
	}
	if uint32(J) < 8193 {
		goto hX
	}
	Br = Fn1760(m, J, 0)
	a = m.M
	b1 = Br
P:
	l5 = 2147483647
	if uint32(b1) < uint32(l5) {
		goto hY
	}
	gs = l5
hZ:
	v9 = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(v9, float64(0)) != 0 {
		goto by
	}
	Bz = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if l6 == Bz {
		goto by
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, l7+gs, l7+base.I32_trunc_sat_f64_u(v9), l6)
by:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	BA = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(gs)
	*(*int32)(unsafe.Add(a, _consts[50])) = J
hS:
	ut = 0
	*(*int64)(unsafe.Add(a, uint32(lY)+8)) = ut
	*(*int64)(unsafe.Add(a, uint32(lY))) = ut
	BB = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = l8 + 2
	O4 = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(l8+(c+base.I32_trunc_sat_f64_u(O4))))) = uint16(dT)
	goto a
eW:
	le = -1
	goto eX
bz:
	OX = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bC = OX
	goto f
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = i7
	un = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = un
	NL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = NM
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = un
	NN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = NN
	Fn789(m, b+848, b+320, b+304)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto b
	}
	goto bz
eY:
	if bz&4398046511104 != 0 {
		lf = b + 848
		*(*int64)(unsafe.Add(a, uint32(lf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(lf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bz)), float64(2.251799813685248e+15))
		goto bz
	}
	bC = base.F64_convert_i32_u(base.I32_wrap_i64(bz))
	goto f
b:
	return
aX:
	Al = Fn1747(m, cT)
	a = m.M
	lj = Al
	goto e2
e0:
	cT = base.F64_convert_i32_s(gb)
	goto e1
e4:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[55]))))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(lk<<1)+uint32(_consts[13]))))
	gc = lk * 12
	aP = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[14])))
	An = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[15])))
	if uint32(An) <= uint32(aP) {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[14]))) = aP + dU
	Ao = 0
	Ap = *(*int32)(unsafe.Add(a, _consts[16]))
	Aq = 254
	*(*uint8)(unsafe.Add(a, uint32(Ap+int32(uint32(aP)>>4)))) = uint8(Aq)
	if dU == Ao {
		bW = aP
		goto y
	}
	Ar = 0
	As = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, As+aP, Ar, dU)
	bW = aP
	goto y
h0:
	At = Fn1760(m, dU, 0)
	a = m.M
	bW = At
	goto y
e5:
	gd = bW
	goto e6
e7:
	lo = 39
	goto e8
fa:
	lp = -2147483648
	goto fb
fc:
	lq = 0
	goto fd
aZ:
	AC = Fn1747(m, cU)
	a = m.M
	lu = AC
	goto fh
ff:
	cU = base.F64_convert_i32_s(gf)
	goto fg
fj:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[55]))))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(lv<<1)+uint32(_consts[13]))))
	gg = lv * 12
	aR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[14])))
	AE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[15])))
	if uint32(AE) <= uint32(aR) {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[14]))) = aR + dV
	AF = 0
	AG = *(*int32)(unsafe.Add(a, _consts[16]))
	AH = 254
	*(*uint8)(unsafe.Add(a, uint32(AG+int32(uint32(aR)>>4)))) = uint8(AH)
	if dV == AF {
		bX = aR
		goto z
	}
	AI = 0
	AJ = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, AJ+aR, AI, dV)
	bX = aR
	goto z
h1:
	AK = Fn1760(m, dV, 0)
	a = m.M
	bX = AK
	goto z
fk:
	gh = bX
	goto fl
fo:
	lA = -1
	goto fp
bA:
	O1 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	n = O1
	goto g
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fm
	uq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = uq
	NO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = NP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = uq
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = NQ
	Fn789(m, b+848, b+288, b+272)
	a = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto b
	}
	goto bA
fq:
	if bA&4398046511104 != 0 {
		lB = b + 848
		*(*int64)(unsafe.Add(a, uint32(lB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(lB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bA)), float64(2.251799813685248e+15))
		goto bA
	}
	n = base.F64_convert_i32_u(base.I32_wrap_i64(bA))
	goto g
a2:
	if base.F64_lt(n, float64(0)) != 0 {
		goto h2
	}
	lC = 2147483647
h3:
	if base.F64_ne(n, n) != 0 {
		goto h4
	}
	lD = lC
h5:
	lE = lD
	goto fr
h2:
	lC = -2147483648
	goto h3
h4:
	lD = 0
	goto h5
a3:
	AV = Fn1747(m, cV)
	a = m.M
	lH = AV
	goto fv
ft:
	cV = base.F64_convert_i32_s(gi)
	goto fu
fx:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[55]))))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(lI<<1)+uint32(_consts[13]))))
	gj = lI * 12
	aT = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[14])))
	AX = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[15])))
	if uint32(AX) <= uint32(aT) {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[14]))) = aT + dW
	AY = 0
	AZ = *(*int32)(unsafe.Add(a, _consts[16]))
	A0 = 254
	*(*uint8)(unsafe.Add(a, uint32(AZ+int32(uint32(aT)>>4)))) = uint8(A0)
	if dW == AY {
		bZ = aT
		goto A
	}
	A1 = 0
	A2 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, A2+aT, A1, dW)
	bZ = aT
	goto A
h6:
	A3 = Fn1760(m, dW, 0)
	a = m.M
	bZ = A3
	goto A
fy:
	gk = bZ
	goto fz
fA:
	gl = 2147483647
	goto fB
bv:
	Bc = Fn1747(m, cW)
	a = m.M
	lR = Bc
	goto hL
hJ:
	cW = base.F64_convert_i32_s(gm)
	goto hK
hN:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[55]))))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(lS<<1)+uint32(_consts[13]))))
	gn = lS * 12
	aU = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[14])))
	Be = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[15])))
	if uint32(Be) <= uint32(aU) {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[14]))) = aU + dX
	Bf = 0
	Bg = *(*int32)(unsafe.Add(a, _consts[16]))
	Bh = 254
	*(*uint8)(unsafe.Add(a, uint32(Bg+int32(uint32(aU)>>4)))) = uint8(Bh)
	if dX == Bf {
		b0 = aU
		goto O
	}
	Bi = 0
	Bj = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Bj+aU, Bi, dX)
	b0 = aU
	goto O
h7:
	Bk = Fn1760(m, dX, 0)
	a = m.M
	b0 = Bk
	goto O
hO:
	gp = b0
	goto hP
hQ:
	lW = 38
	goto hR
bx:
	Bq = Fn1747(m, cX)
	a = m.M
	l3 = Bq
	goto hV
hT:
	cX = base.F64_convert_i32_s(gq)
	goto hU
hX:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[55]))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l4<<1)+uint32(_consts[13]))))
	gr = l4 * 12
	aV = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[14])))
	Bs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[15])))
	if uint32(Bs) <= uint32(aV) {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[14]))) = aV + dY
	Bt = 0
	Bu = *(*int32)(unsafe.Add(a, _consts[16]))
	Bv = 254
	*(*uint8)(unsafe.Add(a, uint32(Bu+int32(uint32(aV)>>4)))) = uint8(Bv)
	if dY == Bt {
		b1 = aV
		goto P
	}
	Bw = 0
	Bx = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Bx+aV, Bw, dY)
	b1 = aV
	goto P
h8:
	By = Fn1760(m, dY, 0)
	a = m.M
	b1 = By
	goto P
hY:
	gs = b1
	goto hZ
aK:
	BE = Fn1747(m, cY)
	a = m.M
	mc = BE
	goto ea
d8:
	cY = base.F64_convert_i32_s(gt)
	goto d9
ec:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[55]))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(md<<1)+uint32(_consts[13]))))
	gu = md * 12
	aW = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[14])))
	BG = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[15])))
	if uint32(BG) <= uint32(aW) {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[14]))) = aW + dZ
	BH = 0
	BI = *(*int32)(unsafe.Add(a, _consts[16]))
	BJ = 254
	*(*uint8)(unsafe.Add(a, uint32(BI+int32(uint32(aW)>>4)))) = uint8(BJ)
	if dZ == BH {
		b2 = aW
		goto s
	}
	BK = 0
	BL = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, BL+aW, BK, dZ)
	b2 = aW
	goto s
h9:
	BM = Fn1760(m, dZ, 0)
	a = m.M
	b2 = BM
	goto s
ed:
	gv = b2
	goto ee
aM:
	BS = Fn1747(m, cZ)
	a = m.M
	mk = BS
	goto ei
eg:
	cZ = base.F64_convert_i32_s(gw)
	goto eh
ek:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[55]))))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(ml<<1)+uint32(_consts[13]))))
	gx = ml * 12
	aX = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[14])))
	BU = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[15])))
	if uint32(BU) <= uint32(aX) {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[14]))) = aX + d0
	BV = 0
	BW = *(*int32)(unsafe.Add(a, _consts[16]))
	BX = 254
	*(*uint8)(unsafe.Add(a, uint32(BW+int32(uint32(aX)>>4)))) = uint8(BX)
	if d0 == BV {
		b3 = aX
		goto t
	}
	BY = 0
	BZ = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, BZ+aX, BY, d0)
	b3 = aX
	goto t
ia:
	B0 = Fn1760(m, d0, 0)
	a = m.M
	b3 = B0
	goto t
el:
	gy = b3
	goto em
aO:
	B5 = Fn1747(m, c0)
	a = m.M
	ms = B5
	goto eq
eo:
	c0 = base.F64_convert_i32_s(gz)
	goto ep
es:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[55]))))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(mt<<1)+uint32(_consts[13]))))
	gA = mt * 12
	aY = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[14])))
	B7 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[15])))
	if uint32(B7) <= uint32(aY) {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[14]))) = aY + d1
	B8 = 0
	B9 = *(*int32)(unsafe.Add(a, _consts[16]))
	Ca = 254
	*(*uint8)(unsafe.Add(a, uint32(B9+int32(uint32(aY)>>4)))) = uint8(Ca)
	if d1 == B8 {
		b4 = aY
		goto u
	}
	Cb = 0
	Cc = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Cc+aY, Cb, d1)
	b4 = aY
	goto u
ib:
	Cd = Fn1760(m, d1, 0)
	a = m.M
	b4 = Cd
	goto u
et:
	gB = b4
	goto eu
aQ:
	Cm = Fn1747(m, c1)
	a = m.M
	mA = Cm
	goto ez
ex:
	c1 = base.F64_convert_i32_s(gC)
	goto ey
eB:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[55]))))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(mB<<1)+uint32(_consts[13]))))
	gD = mB * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[14])))
	Co = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[15])))
	if uint32(Co) <= uint32(aZ) {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[14]))) = aZ + d2
	Cp = 0
	Cq = *(*int32)(unsafe.Add(a, _consts[16]))
	Cr = 254
	*(*uint8)(unsafe.Add(a, uint32(Cq+int32(uint32(aZ)>>4)))) = uint8(Cr)
	if d2 == Cp {
		b5 = aZ
		goto v
	}
	Cs = 0
	Ct = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Ct+aZ, Cs, d2)
	b5 = aZ
	goto v
ic:
	Cu = Fn1760(m, d2, 0)
	a = m.M
	b5 = Cu
	goto v
eC:
	gE = b5
	goto eD
aS:
	CA = Fn1747(m, c2)
	a = m.M
	mI = CA
	goto eH
eF:
	c2 = base.F64_convert_i32_s(gF)
	goto eG
eJ:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[55]))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(mJ<<1)+uint32(_consts[13]))))
	gG = mJ * 12
	a0 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[14])))
	CC = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[15])))
	if uint32(CC) <= uint32(a0) {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[14]))) = a0 + d3
	CD = 0
	CE = *(*int32)(unsafe.Add(a, _consts[16]))
	CF = 254
	*(*uint8)(unsafe.Add(a, uint32(CE+int32(uint32(a0)>>4)))) = uint8(CF)
	if d3 == CD {
		b6 = a0
		goto w
	}
	CG = 0
	CH = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, CH+a0, CG, d3)
	b6 = a0
	goto w
id:
	CI = Fn1760(m, d3, 0)
	a = m.M
	b6 = CI
	goto w
eK:
	gH = b6
	goto eL
aU:
	CN = Fn1747(m, c3)
	a = m.M
	mQ = CN
	goto eP
eN:
	c3 = base.F64_convert_i32_s(gI)
	goto eO
eR:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[55]))))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(mR<<1)+uint32(_consts[13]))))
	gJ = mR * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[14])))
	CP = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[15])))
	if uint32(CP) <= uint32(a1) {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[14]))) = a1 + d4
	CQ = 0
	CR = *(*int32)(unsafe.Add(a, _consts[16]))
	CS = 254
	*(*uint8)(unsafe.Add(a, uint32(CR+int32(uint32(a1)>>4)))) = uint8(CS)
	if d4 == CQ {
		b7 = a1
		goto x
	}
	CT = 0
	CU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, CU+a1, CT, d4)
	b7 = a1
	goto x
ie:
	CV = Fn1760(m, d4, 0)
	a = m.M
	b7 = CV
	goto x
eS:
	gK = b7
	goto eT
ay:
	if base.F64_lt(bD, float64(0)) != 0 {
		goto ig
	}
	mY = 2147483647
ih:
	if base.F64_ne(bD, bD) != 0 {
		goto ii
	}
	mZ = mY
ij:
	d5 = mZ
	goto do
ig:
	mY = -2147483648
	goto ih
ii:
	mZ = 0
	goto ij
az:
	C6 = Fn1747(m, c4)
	a = m.M
	m2 = C6
	goto ds
dq:
	c4 = base.F64_convert_i32_s(gL)
	goto dr
du:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[55]))))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(m3<<1)+uint32(_consts[13]))))
	gM = m3 * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[14])))
	C8 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[15])))
	if uint32(C8) <= uint32(a2) {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[14]))) = a2 + d6
	C9 = 0
	Da = *(*int32)(unsafe.Add(a, _consts[16]))
	Db = 254
	*(*uint8)(unsafe.Add(a, uint32(Da+int32(uint32(a2)>>4)))) = uint8(Db)
	if d6 == C9 {
		b8 = a2
		goto n
	}
	Dc = 0
	Dd = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Dd+a2, Dc, d6)
	b8 = a2
	goto n
ik:
	De = Fn1760(m, d6, 0)
	a = m.M
	b8 = De
	goto n
dv:
	gN = b8
	goto dw
aB:
	Dk = Fn1747(m, c5)
	a = m.M
	na = Dk
	goto dA
dy:
	c5 = base.F64_convert_i32_s(gO)
	goto dz
dC:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[55]))))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(nb<<1)+uint32(_consts[13]))))
	gP = nb * 12
	a3 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[14])))
	Dm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[15])))
	if uint32(Dm) <= uint32(a3) {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[14]))) = a3 + d7
	Dn = 0
	Do = *(*int32)(unsafe.Add(a, _consts[16]))
	Dp = 254
	*(*uint8)(unsafe.Add(a, uint32(Do+int32(uint32(a3)>>4)))) = uint8(Dp)
	if d7 == Dn {
		b9 = a3
		goto o
	}
	Dq = 0
	Dr = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Dr+a3, Dq, d7)
	b9 = a3
	goto o
il:
	Ds = Fn1760(m, d7, 0)
	a = m.M
	b9 = Ds
	goto o
dD:
	gQ = b9
	goto dE
aD:
	Dy = Fn1747(m, c6)
	a = m.M
	nj = Dy
	goto dI
dG:
	c6 = base.F64_convert_i32_s(gR)
	goto dH
dK:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[55]))))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(nk<<1)+uint32(_consts[13]))))
	gS = nk * 12
	a4 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[14])))
	DA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[15])))
	if uint32(DA) <= uint32(a4) {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[14]))) = a4 + d8
	DB = 0
	DC = *(*int32)(unsafe.Add(a, _consts[16]))
	DD = 254
	*(*uint8)(unsafe.Add(a, uint32(DC+int32(uint32(a4)>>4)))) = uint8(DD)
	if d8 == DB {
		ca = a4
		goto p
	}
	DE = 0
	DF = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, DF+a4, DE, d8)
	ca = a4
	goto p
im:
	DG = Fn1760(m, d8, 0)
	a = m.M
	ca = DG
	goto p
dL:
	gT = ca
	goto dM
aF:
	DN = Fn1747(m, c7)
	a = m.M
	ns = DN
	goto dQ
dO:
	c7 = base.F64_convert_i32_s(gV)
	goto dP
dS:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[55]))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(nt<<1)+uint32(_consts[13]))))
	gW = nt * 12
	a5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[14])))
	DP = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[15])))
	if uint32(DP) <= uint32(a5) {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[14]))) = a5 + ea
	DQ = 0
	DR = *(*int32)(unsafe.Add(a, _consts[16]))
	DS = 254
	*(*uint8)(unsafe.Add(a, uint32(DR+int32(uint32(a5)>>4)))) = uint8(DS)
	if ea == DQ {
		cb = a5
		goto q
	}
	DT = 0
	DU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, DU+a5, DT, ea)
	cb = a5
	goto q
in:
	DV = Fn1760(m, ea, 0)
	a = m.M
	cb = DV
	goto q
dT:
	gX = cb
	goto dU
aH:
	D4 = Fn1747(m, c8)
	a = m.M
	nA = D4
	goto dZ
dX:
	c8 = base.F64_convert_i32_s(gY)
	goto dY
d1:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[55]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(nB<<1)+uint32(_consts[13]))))
	gZ = nB * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[14])))
	D6 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[15])))
	if uint32(D6) <= uint32(a6) {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[14]))) = a6 + eb
	D7 = 0
	D8 = *(*int32)(unsafe.Add(a, _consts[16]))
	D9 = 254
	*(*uint8)(unsafe.Add(a, uint32(D8+int32(uint32(a6)>>4)))) = uint8(D9)
	if eb == D7 {
		cc = a6
		goto r
	}
	Ea = 0
	Eb = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Eb+a6, Ea, eb)
	cc = a6
	goto r
io:
	Ec = Fn1760(m, eb, 0)
	a = m.M
	cc = Ec
	goto r
d2:
	g0 = cc
	goto d3
d5:
	nG = -1
	goto d6
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = fn
	Ek = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(Ek)
	e7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e7
	NU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = NV
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e7
	NW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = NX
	Fn794(m, b+816, b+384, b+368, b+352)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto b
	}
	goto a
aw:
	if base.F64_lt(bE, float64(0)) != 0 {
		goto ip
	}
	nI = 2147483647
iq:
	if base.F64_ne(bE, bE) != 0 {
		goto ir
	}
	nJ = nI
is:
	cd = nJ
	goto di
ip:
	nI = -2147483648
	goto iq
ir:
	nJ = 0
	goto is
dj:
	wl = base.F64_convert_i32_s(cd)
	Pn = *(*float64)(unsafe.Add(a, _consts[46]))
	nK = *(*int32)(unsafe.Add(a, uint32(c+ed*24+base.I32_trunc_sat_f64_u(Pn))+16))
	if nK != -1 {
		goto it
	}
	ou = ed
iu:
	Fn763(m, b+848, ou, j)
	a = m.M
	FJ = m.ExcPending
	if FJ != 0 {
		goto b
	}
	fp = wl
	goto dk
it:
	g1 = nK
	g2 = ed
	ee = g1
	nL = g2
iv:
	Eo = 0
	Po = *(*float64)(unsafe.Add(a, _consts[52]))
	uK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uK
	uL = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = uK
	nM = base.I32_trunc_sat_f64_u(Po)
	Fn1842(m, b+848, nM, b+640)
	a = m.M
	Ep = *(*int32)(unsafe.Add(a, uint32(c+nM)))
	bF = base.F64_add(base.F64_convert_i32_u(Ep), float64(-1))
	if base.F64_gt(bF, float64(-2.147483649e+09)) == Eo {
		goto bB
	}
	if base.F64_lt(bF, float64(2.147483648e+09)) == 0 {
		goto bB
	}
	ef = base.I32_trunc_sat_f64_s(bF)
iw:
	nP = b + 848
	Eq = 0
	Er = *(*int32)(unsafe.Add(a, _consts[49]))
	nQ = Er + 1
	g3 = *(*int32)(unsafe.Add(a, _consts[50]))
	if nQ <= g3 {
		goto ix
	}
	if g3 != 0 {
		goto iy
	}
	c9 = float64(4096)
iz:
	if base.F64_gt(c9, float64(-2.147483649e+09)) == 0 {
		goto bC
	}
	if base.F64_lt(c9, float64(2.147483648e+09)) == 0 {
		goto bC
	}
	nR = base.I32_trunc_sat_f64_s(c9)
iA:
	W = nR
iB:
	if W < nQ {
		W = W << 1
		goto iB
	}
	if uint32(W) < 8193 {
		goto iC
	}
	Et = Fn1760(m, W, 0)
	a = m.M
	ce = Et
Q:
	nT = 2147483647
	if uint32(ce) < uint32(nT) {
		goto iD
	}
	g5 = nT
iE:
	wm = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wm, float64(0)) != 0 {
		goto bD
	}
	EB = 0
	nU = *(*int32)(unsafe.Add(a, _consts[49]))
	if nU == EB {
		goto bD
	}
	nV = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, nV+g5, nV+base.I32_trunc_sat_f64_u(wm), nU)
bD:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	EC = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(g5)
	*(*int32)(unsafe.Add(a, _consts[50])) = W
ix:
	uM = 0
	*(*int64)(unsafe.Add(a, uint32(nP)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(nP))) = uM
	ED = 0
	Pp = *(*float64)(unsafe.Add(a, _consts[48]))
	EE = *(*int32)(unsafe.Add(a, _consts[49]))
	EF = 11
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pp)+EE))) = uint8(EF)
	g6 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = g6 + 1
	nW = b + 848
	nX = g6 + 5
	g7 = *(*int32)(unsafe.Add(a, _consts[50]))
	if nX <= g7 {
		goto iF
	}
	if g7 != 0 {
		goto iG
	}
	da = float64(4096)
iH:
	if base.F64_gt(da, float64(-2.147483649e+09)) == 0 {
		goto bE
	}
	if base.F64_lt(da, float64(2.147483648e+09)) == 0 {
		goto bE
	}
	nY = base.I32_trunc_sat_f64_s(da)
iI:
	X = nY
iJ:
	if X < nX {
		X = X << 1
		goto iJ
	}
	if uint32(X) < 8193 {
		goto iK
	}
	EH = Fn1760(m, X, 0)
	a = m.M
	cf = EH
R:
	n0 = 2147483647
	if uint32(cf) < uint32(n0) {
		goto iL
	}
	g9 = n0
iM:
	wn = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wn, float64(0)) != 0 {
		goto bF
	}
	EP = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[49]))
	if n1 == EP {
		goto bF
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, n2+g9, n2+base.I32_trunc_sat_f64_u(wn), n1)
bF:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	EQ = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(g9)
	*(*int32)(unsafe.Add(a, _consts[50])) = X
iF:
	uN = 0
	*(*int64)(unsafe.Add(a, uint32(nW)+8)) = uN
	*(*int64)(unsafe.Add(a, uint32(nW))) = uN
	ER = 0
	Pq = *(*float64)(unsafe.Add(a, _consts[48]))
	ES = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pq)+ES))) = g6 + 9
	ET = *(*int32)(unsafe.Add(a, _consts[49]))
	n3 = 4
	n4 = ET + n3
	*(*int32)(unsafe.Add(a, _consts[49])) = n4
	Pr = *(*float64)(unsafe.Add(a, _consts[53]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(n4)
	e8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e8
	NY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = NY
	ei = b + 848
	n5 = base.I32_trunc_sat_f64_u(Pr)
	Fn1842(m, ei, n5, b+624)
	a = m.M
	fo = base.F64_convert_i32_s(ef)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e8
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = NZ
	Fn1842(m, ei, n5, b+608)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, _consts[49]))
	n6 = EU + n3
	ha = *(*int32)(unsafe.Add(a, _consts[50]))
	if n6 <= ha {
		goto iN
	}
	if ha != 0 {
		goto iO
	}
	db = float64(4096)
iP:
	if base.F64_gt(db, float64(-2.147483649e+09)) == 0 {
		goto bG
	}
	if base.F64_lt(db, float64(2.147483648e+09)) == 0 {
		goto bG
	}
	n7 = base.I32_trunc_sat_f64_s(db)
iQ:
	Y = n7
iR:
	if Y < n6 {
		Y = Y << 1
		goto iR
	}
	if uint32(Y) < 8193 {
		goto iS
	}
	EW = Fn1760(m, Y, 0)
	a = m.M
	cg = EW
S:
	n9 = 2147483647
	if uint32(cg) < uint32(n9) {
		goto iT
	}
	hc = n9
iU:
	wo = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wo, float64(0)) != 0 {
		goto bH
	}
	E4 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[49]))
	if oa == E4 {
		goto bH
	}
	ob = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ob+hc, ob+base.I32_trunc_sat_f64_u(wo), oa)
bH:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	E5 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(hc)
	*(*int32)(unsafe.Add(a, _consts[50])) = Y
iN:
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = uO
	*(*int64)(unsafe.Add(a, uint32(ei))) = uO
	E6 = 0
	Ps = *(*float64)(unsafe.Add(a, _consts[48]))
	E7 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ps)+E7))) = E6
	E8 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = E8 + 4
	Fn763(m, b+848, nL, j)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto b
	}
	oc = b + 848
	Fa = 0
	Fb = *(*int32)(unsafe.Add(a, _consts[49]))
	od = Fb + 1
	hd = *(*int32)(unsafe.Add(a, _consts[50]))
	if od <= hd {
		goto iV
	}
	if hd != 0 {
		goto iW
	}
	dc = float64(4096)
iX:
	if base.F64_gt(dc, float64(-2.147483649e+09)) == 0 {
		goto bI
	}
	if base.F64_lt(dc, float64(2.147483648e+09)) == 0 {
		goto bI
	}
	oe = base.I32_trunc_sat_f64_s(dc)
iY:
	Z = oe
iZ:
	if Z < od {
		Z = Z << 1
		goto iZ
	}
	if uint32(Z) < 8193 {
		goto i0
	}
	Fd = Fn1760(m, Z, 0)
	a = m.M
	ch = Fd
T:
	og = 2147483647
	if uint32(ch) < uint32(og) {
		goto i1
	}
	hf = og
i2:
	wp = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wp, float64(0)) != 0 {
		goto bJ
	}
	Fl = 0
	oh = *(*int32)(unsafe.Add(a, _consts[49]))
	if oh == Fl {
		goto bJ
	}
	oi = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, oi+hf, oi+base.I32_trunc_sat_f64_u(wp), oh)
bJ:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Fm = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(hf)
	*(*int32)(unsafe.Add(a, _consts[50])) = Z
iV:
	uP = 0
	*(*int64)(unsafe.Add(a, uint32(oc)+8)) = uP
	*(*int64)(unsafe.Add(a, uint32(oc))) = uP
	Fn = 0
	Pt = *(*float64)(unsafe.Add(a, _consts[48]))
	Fo = *(*int32)(unsafe.Add(a, _consts[49]))
	Fp = 12
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pt)+Fo))) = uint8(Fp)
	Fq = *(*int32)(unsafe.Add(a, _consts[49]))
	oj = Fq + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = oj
	Pu = *(*float64)(unsafe.Add(a, _consts[53]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(oj)
	e9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e9
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N0
	el = b + 848
	ok = base.I32_trunc_sat_f64_u(Pu)
	Fn1842(m, el, ok, b+592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e9
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N1
	Fn1842(m, el, ok, b+576)
	a = m.M
	Fr = *(*int32)(unsafe.Add(a, _consts[49]))
	ol = Fr + 4
	hg = *(*int32)(unsafe.Add(a, _consts[50]))
	if ol <= hg {
		goto i3
	}
	if hg != 0 {
		goto i4
	}
	dd = float64(4096)
i5:
	if base.F64_gt(dd, float64(-2.147483649e+09)) == 0 {
		goto bK
	}
	if base.F64_lt(dd, float64(2.147483648e+09)) == 0 {
		goto bK
	}
	om = base.I32_trunc_sat_f64_s(dd)
i6:
	aa = om
i7:
	if aa < ol {
		aa = aa << 1
		goto i7
	}
	if uint32(aa) < 8193 {
		goto i8
	}
	Ft = Fn1760(m, aa, 0)
	a = m.M
	ci = Ft
U:
	oo = 2147483647
	if uint32(ci) < uint32(oo) {
		goto i9
	}
	hi = oo
ja:
	wq = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wq, float64(0)) != 0 {
		goto bL
	}
	FB = 0
	op = *(*int32)(unsafe.Add(a, _consts[49]))
	if op == FB {
		goto bL
	}
	oq = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, oq+hi, oq+base.I32_trunc_sat_f64_u(wq), op)
bL:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	FC = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(hi)
	*(*int32)(unsafe.Add(a, _consts[50])) = aa
i3:
	uQ = 0
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = uQ
	*(*int64)(unsafe.Add(a, uint32(el))) = uQ
	FD = 0
	Pv = *(*float64)(unsafe.Add(a, _consts[48]))
	FE = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pv)+FE))) = FD
	FF = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = FF + 4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pw = *(*float64)(unsafe.Add(a, _consts[52]))
	or = base.I32_trunc_sat_f64_u(Pw)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(or)
	if -1 < ef {
		en = ef
		goto jb
	}
	if base.F64_gt(fo, float64(0)) != 0 {
		goto jc
	}
	os = 0
jd:
	en = os
jb:
	if 2147483646 < uint32(en) {
		goto bM
	}
	if base.F64_ne(fo, base.F64_convert_i32_u(en)) != 0 {
		goto bM
	}
	FG = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FG)
	uR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = uR
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N2
	Fn1834(m, or, en, b+512)
	a = m.M
je:
	Px = *(*float64)(unsafe.Add(a, _consts[46]))
	ot = *(*int32)(unsafe.Add(a, uint32(c+ee*24+base.I32_trunc_sat_f64_u(Px))+16))
	if ot != -1 {
		g1 = ot
		g2 = ee
		ee = g1
		nL = g2
		goto iv
	}
	ou = ee
	goto iu
bB:
	if base.F64_lt(bF, float64(0)) != 0 {
		goto jf
	}
	nN = 2147483647
jg:
	if base.F64_ne(bF, bF) != 0 {
		goto jh
	}
	nO = nN
ji:
	ef = nO
	goto iw
jf:
	nN = -2147483648
	goto jg
jh:
	nO = 0
	goto ji
bC:
	Es = Fn1747(m, c9)
	a = m.M
	nR = Es
	goto iA
iy:
	c9 = base.F64_convert_i32_s(g3)
	goto iz
iC:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[55]))))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(nS<<1)+uint32(_consts[13]))))
	g4 = nS * 12
	a7 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[14])))
	Eu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[15])))
	if uint32(Eu) <= uint32(a7) {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[14]))) = a7 + eg
	Ev = 0
	Ew = *(*int32)(unsafe.Add(a, _consts[16]))
	Ex = 254
	*(*uint8)(unsafe.Add(a, uint32(Ew+int32(uint32(a7)>>4)))) = uint8(Ex)
	if eg == Ev {
		ce = a7
		goto Q
	}
	Ey = 0
	Ez = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Ez+a7, Ey, eg)
	ce = a7
	goto Q
jj:
	EA = Fn1760(m, eg, 0)
	a = m.M
	ce = EA
	goto Q
iD:
	g5 = ce
	goto iE
bE:
	EG = Fn1747(m, da)
	a = m.M
	nY = EG
	goto iI
iG:
	da = base.F64_convert_i32_s(g7)
	goto iH
iK:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[55]))))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(nZ<<1)+uint32(_consts[13]))))
	g8 = nZ * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[14])))
	EI = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[15])))
	if uint32(EI) <= uint32(a8) {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[14]))) = a8 + eh
	EJ = 0
	EK = *(*int32)(unsafe.Add(a, _consts[16]))
	EL = 254
	*(*uint8)(unsafe.Add(a, uint32(EK+int32(uint32(a8)>>4)))) = uint8(EL)
	if eh == EJ {
		cf = a8
		goto R
	}
	EM = 0
	EN = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, EN+a8, EM, eh)
	cf = a8
	goto R
jk:
	EO = Fn1760(m, eh, 0)
	a = m.M
	cf = EO
	goto R
iL:
	g9 = cf
	goto iM
bG:
	EV = Fn1747(m, db)
	a = m.M
	n7 = EV
	goto iQ
iO:
	db = base.F64_convert_i32_s(ha)
	goto iP
iS:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[55]))))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(n8<<1)+uint32(_consts[13]))))
	hb = n8 * 12
	a9 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[14])))
	EX = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[15])))
	if uint32(EX) <= uint32(a9) {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[14]))) = a9 + ej
	EY = 0
	EZ = *(*int32)(unsafe.Add(a, _consts[16]))
	E0 = 254
	*(*uint8)(unsafe.Add(a, uint32(EZ+int32(uint32(a9)>>4)))) = uint8(E0)
	if ej == EY {
		cg = a9
		goto S
	}
	E1 = 0
	E2 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, E2+a9, E1, ej)
	cg = a9
	goto S
jl:
	E3 = Fn1760(m, ej, 0)
	a = m.M
	cg = E3
	goto S
iT:
	hc = cg
	goto iU
bI:
	Fc = Fn1747(m, dc)
	a = m.M
	oe = Fc
	goto iY
iW:
	dc = base.F64_convert_i32_s(hd)
	goto iX
i0:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[55]))))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(of<<1)+uint32(_consts[13]))))
	he = of * 12
	ba = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[14])))
	Fe = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[15])))
	if uint32(Fe) <= uint32(ba) {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[14]))) = ba + ek
	Ff = 0
	Fg = *(*int32)(unsafe.Add(a, _consts[16]))
	Fh = 254
	*(*uint8)(unsafe.Add(a, uint32(Fg+int32(uint32(ba)>>4)))) = uint8(Fh)
	if ek == Ff {
		ch = ba
		goto T
	}
	Fi = 0
	Fj = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Fj+ba, Fi, ek)
	ch = ba
	goto T
jm:
	Fk = Fn1760(m, ek, 0)
	a = m.M
	ch = Fk
	goto T
i1:
	hf = ch
	goto i2
bK:
	Fs = Fn1747(m, dd)
	a = m.M
	om = Fs
	goto i6
i4:
	dd = base.F64_convert_i32_s(hg)
	goto i5
i8:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[55]))))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(on<<1)+uint32(_consts[13]))))
	hh = on * 12
	bb = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[14])))
	Fu = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[15])))
	if uint32(Fu) <= uint32(bb) {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[14]))) = bb + em
	Fv = 0
	Fw = *(*int32)(unsafe.Add(a, _consts[16]))
	Fx = 254
	*(*uint8)(unsafe.Add(a, uint32(Fw+int32(uint32(bb)>>4)))) = uint8(Fx)
	if em == Fv {
		ci = bb
		goto U
	}
	Fy = 0
	Fz = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Fz+bb, Fy, em)
	ci = bb
	goto U
jn:
	FA = Fn1760(m, em, 0)
	a = m.M
	ci = FA
	goto U
i9:
	hi = ci
	goto ja
jc:
	os = -1
	goto jd
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = fo
	FH = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(FH)
	fa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fa
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N4
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fa
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = N6
	Fn794(m, b+832, b+560, b+544, b+528)
	a = m.M
	FI = m.ExcPending
	if FI != 0 {
		goto b
	}
	goto je
dm:
	ow = -1
	goto dn
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = fp
	FL = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(FL)
	fb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fb
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fb
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Ob
	Fn794(m, b+816, b+496, b+480, b+464)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto b
	}
	goto a
dg:
	oz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if oz == -1 {
		goto a
	}
	oA = oz
	hk = -1
jo:
	cj = hk + 1
	oB = *(*int32)(unsafe.Add(a, uint32(c+fr+oA*24)+16))
	if oB != -1 {
		oA = oB
		hk = cj
		goto jo
	}
	oC = 0
	ep = hk + 2
	eq = oC
	hl = cj
	hm = cj
jp:
	PA = *(*float64)(unsafe.Add(a, _consts[46]))
	oD = base.I32_trunc_sat_f64_u(PA)
	hn = *(*int32)(unsafe.Add(a, uint32(aB+oD)+12))
	if uint32(ep) < 2 {
		goto df
	}
	ck = c + oD
	if 4294967292 < uint32(oC-cj+eq) {
		oH = hn
		goto jq
	}
	oE = hn
	oF = hm & -4
jr:
	er = 24
	FO = *(*int32)(unsafe.Add(a, uint32(ck+oE*er)+16))
	FP = *(*int32)(unsafe.Add(a, uint32(ck+FO*er)+16))
	FQ = *(*int32)(unsafe.Add(a, uint32(ck+FP*er)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(ck+FQ*er)+16))
	oG = oF + -4
	if oG != 0 {
		oE = ho
		oF = oG
		goto jr
	}
	if (cj-eq)&3 == 0 {
		oM = ho
		goto js
	}
	oH = ho
jq:
	oI = oH
	oJ = hl & 3
jt:
	oK = *(*int32)(unsafe.Add(a, uint32(ck+oI*24)+16))
	oL = oJ + -1
	if oL != 0 {
		oI = oK
		oJ = oL
		goto jt
	}
	oM = oK
js:
	Fn763(m, b+848, oM, j)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto b
	}
	oN = -1
	oO = 1
	if oO < ep {
		ep = ep + oN
		eq = eq + oO
		hl = hl + 3
		hm = hm + oN
		goto jp
	}
	goto a
cI:
	FU = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if FU != 0 {
		goto ju
	}
	oQ = 0
jv:
	ab = oQ
	goto i
cH:
	FT = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ab = base.B2i32(FT < 65536)
	goto i
ju:
	oQ = 2
	goto jv
h:
	HO = 0
	PX = *(*float64)(unsafe.Add(a, _consts[52]))
	eD = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	u7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u7
	u8 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u7
	qk = base.I32_trunc_sat_f64_u(PX)
	Fn1842(m, b+848, qk, b+224)
	a = m.M
	HP = *(*int32)(unsafe.Add(a, uint32(c+qk)))
	bG = base.F64_add(base.F64_convert_i32_u(HP), float64(-1))
	if base.F64_gt(bG, float64(-2.147483649e+09)) == HO {
		goto bN
	}
	if base.F64_lt(bG, float64(2.147483648e+09)) == 0 {
		goto bN
	}
	l = base.I32_trunc_sat_f64_s(bG)
jw:
	eE = int32(uint32(eD) >> 16)
	if k != 1 {
		goto jx
	}
	if o != 0 {
		goto bO
	}
	HQ = 0
	eF = *(*int32)(unsafe.Add(a, _consts[10]))
	PY = *(*float64)(unsafe.Add(a, _consts[46]))
	q = eF + es*24 + base.I32_trunc_sat_f64_u(PY)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch eG + -1 {
	case 0:
		goto jy
	case 1:
		goto jz
	case 2:
		bh = 1
		goto d
	default:
	}
	if eG&251 != 0 {
		goto jA
	}
	r = 0
c:
	if r == 0 {
		goto jB
	}
	qC = b + 848
	HZ = 11
	H0 = 0
	H1 = m.G0
	qD = 16
	hW = H1 - qD
	m.G0 = hW
	qE = 1
	Fn850(m, hW, qE)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, _consts[10]))
	P2 = *(*float64)(unsafe.Add(a, _consts[48]))
	H3 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(H2+base.I32_trunc_sat_f64_u(P2)+H3))) = uint8(HZ)
	u9 = 0
	*(*int64)(unsafe.Add(a, uint32(qC))) = u9
	*(*int64)(unsafe.Add(a, uint32(qC)+8)) = u9
	H4 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = H4 + qE
	m.G0 = hW + qD
	if et == 0 {
		goto jC
	}
	qF = b + 848
	H5 = 0
	H6 = *(*int32)(unsafe.Add(a, _consts[49]))
	H7 = m.G0
	qG = 16
	hX = H7 - qG
	m.G0 = hX
	qH = 4
	Fn850(m, hX, qH)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, _consts[10]))
	P3 = *(*float64)(unsafe.Add(a, _consts[48]))
	H9 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(H8+base.I32_trunc_sat_f64_u(P3)+H9))) = H6 + 8
	va = 0
	*(*int64)(unsafe.Add(a, uint32(qF))) = va
	*(*int64)(unsafe.Add(a, uint32(qF)+8)) = va
	Ia = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Ia + qH
	m.G0 = hX + qG
	qI = b + 848
	Ib = 0
	Ic = m.G0
	qJ = 64
	e = Ic - qJ
	m.G0 = e
	P4 = *(*float64)(unsafe.Add(a, _consts[53]))
	Id = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(Id)
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fd
	Oc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Oc
	hY = e + 48
	qK = base.I32_trunc_sat_f64_u(P4)
	Fn1842(m, hY, qK, e+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fd
	Od = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = Od
	Fn1842(m, hY, qK, e)
	a = m.M
	qL = 4
	Fn850(m, hY, qL)
	a = m.M
	Ie = *(*int32)(unsafe.Add(a, _consts[10]))
	P5 = *(*float64)(unsafe.Add(a, _consts[48]))
	If = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(Ie+base.I32_trunc_sat_f64_u(P5)+If))) = Ib
	vb = 0
	*(*int64)(unsafe.Add(a, uint32(qI))) = vb
	*(*int64)(unsafe.Add(a, uint32(qI)+8)) = vb
	Ig = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Ig + qL
	m.G0 = e + qJ
bO:
	if eE != 0 {
		qS = b + 848
		It = 19
		Iu = 0
		Iv = m.G0
		qT = 16
		h2 = Iv - qT
		m.G0 = h2
		qU = 1
		Fn850(m, h2, qU)
		a = m.M
		Iw = *(*int32)(unsafe.Add(a, _consts[10]))
		P9 = *(*float64)(unsafe.Add(a, _consts[48]))
		Ix = *(*int32)(unsafe.Add(a, _consts[49]))
		*(*uint8)(unsafe.Add(a, uint32(Iw+base.I32_trunc_sat_f64_u(P9)+Ix))) = uint8(It)
		ve = 0
		*(*int64)(unsafe.Add(a, uint32(qS))) = ve
		*(*int64)(unsafe.Add(a, uint32(qS)+8)) = ve
		Iy = *(*int32)(unsafe.Add(a, _consts[49]))
		*(*int32)(unsafe.Add(a, _consts[49])) = Iy + qU
		m.G0 = h2 + qT
		qV = b + 848
		qW = eD & 65535
		Iz = 0
		IA = m.G0
		qX = 16
		h3 = IA - qX
		m.G0 = h3
		qY = 2
		Fn850(m, h3, qY)
		a = m.M
		vf = 0
		*(*int64)(unsafe.Add(a, uint32(qV))) = vf
		*(*int64)(unsafe.Add(a, uint32(qV)+8)) = vf
		qZ = *(*int32)(unsafe.Add(a, _consts[49]))
		*(*int32)(unsafe.Add(a, _consts[49])) = qZ + qY
		IB = *(*int32)(unsafe.Add(a, _consts[10]))
		Qa = *(*float64)(unsafe.Add(a, _consts[48]))
		*(*uint16)(unsafe.Add(a, uint32(qZ+(IB+base.I32_trunc_sat_f64_u(Qa))))) = uint16(qW)
		m.G0 = h3 + qX
		q0 = b + 848
		IC = qW + eE
		ID = 0
		IE = m.G0
		q1 = 16
		h4 = IE - q1
		m.G0 = h4
		q2 = 2
		Fn850(m, h4, q2)
		a = m.M
		vg = 0
		*(*int64)(unsafe.Add(a, uint32(q0))) = vg
		*(*int64)(unsafe.Add(a, uint32(q0)+8)) = vg
		q3 = *(*int32)(unsafe.Add(a, _consts[49]))
		*(*int32)(unsafe.Add(a, _consts[49])) = q3 + q2
		IF = *(*int32)(unsafe.Add(a, _consts[10]))
		Qb = *(*float64)(unsafe.Add(a, _consts[48]))
		*(*uint16)(unsafe.Add(a, uint32(q3+(IF+base.I32_trunc_sat_f64_u(Qb))))) = uint16(IC)
		m.G0 = h4 + q1
	}
	Fn763(m, b+848, es, j)
	a = m.M
	IG = m.ExcPending
	if IG != 0 {
		goto b
	}
	Fn1054(m, b+848, l)
	a = m.M
	IH = m.ExcPending
	if IH != 0 {
		goto b
	}
	goto a
jD:
	ps = b + 848
	GD = 10
	GE = 0
	GF = m.G0
	pt = 16
	hz = GF - pt
	m.G0 = hz
	pu = 1
	Fn850(m, hz, pu)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, _consts[10]))
	PM = *(*float64)(unsafe.Add(a, _consts[48]))
	GH = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(GG+base.I32_trunc_sat_f64_u(PM)+GH))) = uint8(GD)
	u1 = 0
	*(*int64)(unsafe.Add(a, uint32(ps))) = u1
	*(*int64)(unsafe.Add(a, uint32(ps)+8)) = u1
	GI = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = GI + pu
	m.G0 = hz + pt
	ew = 0
	goto j
cJ:
	ph = 1
	if ab != ph {
		goto jD
	}
	pi = b + 848
	Gk = 7
	Gl = 0
	Gm = m.G0
	pj = 16
	hw = Gm - pj
	m.G0 = hw
	pk = 1
	Fn850(m, hw, pk)
	a = m.M
	Gn = *(*int32)(unsafe.Add(a, _consts[10]))
	PI = *(*float64)(unsafe.Add(a, _consts[48]))
	Go = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(Gn+base.I32_trunc_sat_f64_u(PI)+Go))) = uint8(Gk)
	uY = 0
	*(*int64)(unsafe.Add(a, uint32(pi))) = uY
	*(*int64)(unsafe.Add(a, uint32(pi)+8)) = uY
	Gp = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Gp + pk
	m.G0 = hw + pj
	ew = ph
	goto j
bP:
	if ev == -1 {
		goto e
	}
	if 65535 < ev {
		goto e
	}
	oW = b + 848
	F0 = 32
	F1 = 0
	F2 = m.G0
	oX = 16
	hr = F2 - oX
	m.G0 = hr
	oY = 1
	Fn850(m, hr, oY)
	a = m.M
	F3 = *(*int32)(unsafe.Add(a, _consts[10]))
	PD = *(*float64)(unsafe.Add(a, _consts[48]))
	F4 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(F3+base.I32_trunc_sat_f64_u(PD)+F4))) = uint8(F0)
	uT = 0
	*(*int64)(unsafe.Add(a, uint32(oW))) = uT
	*(*int64)(unsafe.Add(a, uint32(oW)+8)) = uT
	F5 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = F5 + oY
	m.G0 = hr + oX
	oZ = b + 848
	F6 = 0
	F7 = m.G0
	o0 = 16
	hs = F7 - o0
	m.G0 = hs
	o1 = 1
	Fn850(m, hs, o1)
	a = m.M
	F8 = *(*int32)(unsafe.Add(a, _consts[10]))
	PE = *(*float64)(unsafe.Add(a, _consts[48]))
	F9 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(F8+base.I32_trunc_sat_f64_u(PE)+F9))) = uint8(j)
	uU = 0
	*(*int64)(unsafe.Add(a, uint32(oZ))) = uU
	*(*int64)(unsafe.Add(a, uint32(oZ)+8)) = uU
	Ga = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Ga + o1
	m.G0 = hs + o0
	o2 = b + 848
	Gb = 0
	Gc = m.G0
	o3 = 16
	ht = Gc - o3
	m.G0 = ht
	o4 = 2
	Fn850(m, ht, o4)
	a = m.M
	uV = 0
	*(*int64)(unsafe.Add(a, uint32(o2))) = uV
	*(*int64)(unsafe.Add(a, uint32(o2)+8)) = uV
	o5 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = o5 + o4
	Gd = *(*int32)(unsafe.Add(a, _consts[10]))
	PF = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(o5+(Gd+base.I32_trunc_sat_f64_u(PF))))) = uint16(o)
	m.G0 = ht + o3
	if k == -1 {
		goto jE
	}
	ay = base.F64_convert_i32_s(k)
jF:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto bQ
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto bQ
	}
	o8 = base.I32_trunc_sat_f64_s(ay)
jG:
	o9 = b + 848
	Ge = 0
	Gf = m.G0
	pa = 16
	hu = Gf - pa
	m.G0 = hu
	pb = 2
	Fn850(m, hu, pb)
	a = m.M
	uW = 0
	*(*int64)(unsafe.Add(a, uint32(o9))) = uW
	*(*int64)(unsafe.Add(a, uint32(o9)+8)) = uW
	pc = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = pc + pb
	Gg = *(*int32)(unsafe.Add(a, _consts[10]))
	PG = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(pc+(Gg+base.I32_trunc_sat_f64_u(PG))))) = uint16(o8)
	m.G0 = hu + pa
	pd = b + 848
	Gh = 0
	Gi = m.G0
	pe = 16
	hv = Gi - pe
	m.G0 = hv
	pf = 2
	Fn850(m, hv, pf)
	a = m.M
	uX = 0
	*(*int64)(unsafe.Add(a, uint32(pd))) = uX
	*(*int64)(unsafe.Add(a, uint32(pd)+8)) = uX
	pg = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = pg + pf
	Gj = *(*int32)(unsafe.Add(a, _consts[10]))
	PH = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(pg+(Gj+base.I32_trunc_sat_f64_u(PH))))) = uint16(ev)
	m.G0 = hv + pe
	goto a
cK:
	PC = *(*float64)(unsafe.Add(a, _consts[47]))
	oU = c + base.I32_trunc_sat_f64_u(PC) + hq<<3
	FY = *(*int32)(unsafe.Add(a, uint32(oU)))
	if FY != 1 {
		goto e
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	if FZ < 1114111 {
		goto jH
	}
	oV = 0
jI:
	ev = oV
	goto bP
cL:
	PB = *(*float64)(unsafe.Add(a, _consts[47]))
	eu = c + base.I32_trunc_sat_f64_u(PB) + hq<<3
	FV = *(*int32)(unsafe.Add(a, uint32(eu)))
	if FV != 0 {
		goto e
	}
	FW = *(*int32)(unsafe.Add(a, uint32(eu+12)))
	if FW < 1114111 {
		goto e
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	FX = *(*int32)(unsafe.Add(a, uint32(eu+8)))
	if FX-oS == 2 {
		goto jJ
	}
	oT = -1
jK:
	ev = oT
	goto bP
jJ:
	oT = oS + 1
	goto jK
jH:
	oV = -1
	goto jI
bQ:
	if base.F64_lt(ay, float64(0)) != 0 {
		goto jL
	}
	o6 = 2147483647
jM:
	if base.F64_ne(ay, ay) != 0 {
		goto jN
	}
	o7 = o6
jO:
	o8 = o7
	goto jG
jE:
	ay = float64(65535)
	goto jF
jL:
	o6 = -2147483648
	goto jM
jN:
	o7 = 0
	goto jO
cM:
	pp = b + 848
	Gx = 9
	Gy = 0
	Gz = m.G0
	pq = 16
	hy = Gz - pq
	m.G0 = hy
	pr = 1
	Fn850(m, hy, pr)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, _consts[10]))
	PL = *(*float64)(unsafe.Add(a, _consts[48]))
	GB = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(GA+base.I32_trunc_sat_f64_u(PL)+GB))) = uint8(Gx)
	u0 = 0
	*(*int64)(unsafe.Add(a, uint32(pp))) = u0
	*(*int64)(unsafe.Add(a, uint32(pp)+8)) = u0
	GC = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = GC + pr
	m.G0 = hy + pq
	ew = pl
	goto j
ao:
	GL = Fn1747(m, de)
	a = m.M
	px = GL
	goto cQ
cO:
	de = base.F64_convert_i32_s(hA)
	goto cP
cS:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[55]))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(py<<1)+uint32(_consts[13]))))
	hB = py * 12
	bd = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[14])))
	GN = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[15])))
	if uint32(GN) <= uint32(bd) {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[14]))) = bd + ex
	GO = 0
	GP = *(*int32)(unsafe.Add(a, _consts[16]))
	GQ = 254
	*(*uint8)(unsafe.Add(a, uint32(GP+int32(uint32(bd)>>4)))) = uint8(GQ)
	if ex == GO {
		cl = bd
		goto k
	}
	GR = 0
	GS = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, GS+bd, GR, ex)
	cl = bd
	goto k
jP:
	GT = Fn1760(m, ex, 0)
	a = m.M
	cl = GT
	goto k
cT:
	hC = cl
	goto cU
aq:
	GY = Fn1747(m, df)
	a = m.M
	pF = GY
	goto cY
cW:
	df = base.F64_convert_i32_s(hD)
	goto cX
c0:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[55]))))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(pG<<1)+uint32(_consts[13]))))
	hE = pG * 12
	be = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[14])))
	G1 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[15])))
	if uint32(G1) <= uint32(be) {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[14]))) = be + ey
	G2 = 0
	G3 = *(*int32)(unsafe.Add(a, _consts[16]))
	G4 = 254
	*(*uint8)(unsafe.Add(a, uint32(G3+int32(uint32(be)>>4)))) = uint8(G4)
	if ey == G2 {
		cm = be
		goto l
	}
	G5 = 0
	G6 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, G6+be, G5, ey)
	cm = be
	goto l
jQ:
	G7 = Fn1760(m, ey, 0)
	a = m.M
	cm = G7
	goto l
c1:
	hF = cm
	goto c2
as:
	if base.F64_lt(az, float64(0)) != 0 {
		goto jR
	}
	pL = 2147483647
jS:
	if base.F64_ne(az, az) != 0 {
		goto jT
	}
	pM = pL
jU:
	pN = pM
	goto c5
c3:
	az = float64(65535)
	goto c4
jR:
	pL = -2147483648
	goto jS
jT:
	pM = 0
	goto jU
at:
	Hd = Fn1747(m, dg)
	a = m.M
	pQ = Hd
	goto c9
c7:
	dg = base.F64_convert_i32_s(hG)
	goto c8
db:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+7)>>3))+uint32(_consts[55]))))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(pR<<1)+uint32(_consts[13]))))
	hH = pR * 12
	bf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[14])))
	Hf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[15])))
	if uint32(Hf) <= uint32(bf) {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[14]))) = bf + ez
	Hg = 0
	Hh = *(*int32)(unsafe.Add(a, _consts[16]))
	Hi = 254
	*(*uint8)(unsafe.Add(a, uint32(Hh+int32(uint32(bf)>>4)))) = uint8(Hi)
	if ez == Hg {
		cn = bf
		goto m
	}
	Hj = 0
	Hk = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Hk+bf, Hj, ez)
	cn = bf
	goto m
jV:
	Hl = Fn1760(m, ez, 0)
	a = m.M
	cn = Hl
	goto m
dc:
	hI = cn
	goto dd
de:
	if ab != 2 {
		goto a
	}
	Ht = 0
	PS = *(*float64)(unsafe.Add(a, _consts[47]))
	PT = *(*float64)(unsafe.Add(a, _consts[46]))
	p0 = hp + base.I32_trunc_sat_f64_u(PT)
	hL = *(*int32)(unsafe.Add(a, uint32(p0)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	p1 = hL + hM
	Hu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PS)+p1<<3+-4)))
	if 255 < Hu {
		goto jW
	}
	p2 = b + 848
	Hv = 0
	Hw = *(*int32)(unsafe.Add(a, _consts[49]))
	p3 = Hw + 32
	hN = *(*int32)(unsafe.Add(a, _consts[50]))
	if p3 <= hN {
		goto jX
	}
	if hN != 0 {
		goto jY
	}
	dh = float64(4096)
jZ:
	if base.F64_gt(dh, float64(-2.147483649e+09)) == 0 {
		goto bR
	}
	if base.F64_lt(dh, float64(2.147483648e+09)) == 0 {
		goto bR
	}
	p4 = base.I32_trunc_sat_f64_s(dh)
j0:
	af = p4
j1:
	if af < p3 {
		af = af << 1
		goto j1
	}
	if uint32(af) < 8193 {
		goto j2
	}
	Hy = Fn1760(m, af, 0)
	a = m.M
	co = Hy
V:
	p6 = 2147483647
	if uint32(co) < uint32(p6) {
		goto j3
	}
	hP = p6
j4:
	wu = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wu, float64(0)) != 0 {
		goto bS
	}
	HG = 0
	p7 = *(*int32)(unsafe.Add(a, _consts[49]))
	if p7 == HG {
		goto bS
	}
	p8 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, p8+hP, p8+base.I32_trunc_sat_f64_u(wu), p7)
bS:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	HH = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(hP)
	*(*int32)(unsafe.Add(a, _consts[50])) = af
jX:
	u6 = 0
	*(*int64)(unsafe.Add(a, uint32(p2)+8)) = u6
	*(*int64)(unsafe.Add(a, uint32(p2))) = u6
	HI = 0
	PU = *(*float64)(unsafe.Add(a, _consts[48]))
	eB = c + base.I32_trunc_sat_f64_u(PU) + hJ
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(eB)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+16)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB))) = fc
	HJ = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = HJ + 32
	if hL < 1 {
		goto a
	}
	PV = *(*float64)(unsafe.Add(a, _consts[47]))
	eC = hM
	jb = PV
j5:
	p9 = base.I32_trunc_sat_f64_u(jb)
	qa = eC << 3
	qb = *(*int32)(unsafe.Add(a, uint32(c+p9+qa)))
	qc = c + qa
	HK = *(*int32)(unsafe.Add(a, uint32(qc+p9)+4))
	if HK < qb {
		ww = jb
		goto j6
	}
	cp = qb
j7:
	PW = *(*float64)(unsafe.Add(a, _consts[48]))
	qd = cp>>3 + hJ + base.I32_trunc_sat_f64_u(PW)
	qe = 2147483647
	if uint32(qd) < uint32(qe) {
		goto j8
	}
	qf = qe
j9:
	qg = c + qf
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(qg))))
	qh = 1
	HM = int32(int64(HL) | int64(qh<<(uint(cp&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(qg))) = uint8(HM)
	qi = cp + qh
	if qi < cp {
		goto ka
	}
	hQ = qi
kb:
	wv = *(*float64)(unsafe.Add(a, _consts[47]))
	HN = *(*int32)(unsafe.Add(a, uint32(qc+base.I32_trunc_sat_f64_u(wv))+4))
	if hQ <= HN {
		cp = hQ
		goto j7
	}
	ww = wv
j6:
	qj = eC + 1
	if qj < eC {
		goto kc
	}
	hR = qj
kd:
	if hR < p1 {
		eC = hR
		jb = ww
		goto j5
	}
	goto a
jW:
	Fn762(m, b+848, hM, hL)
	a = m.M
	goto a
bR:
	Hx = Fn1747(m, dh)
	a = m.M
	p4 = Hx
	goto j0
jY:
	dh = base.F64_convert_i32_s(hN)
	goto jZ
j2:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+7)>>3))+uint32(_consts[55]))))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(p5<<1)+uint32(_consts[13]))))
	hO = p5 * 12
	bg = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[14])))
	Hz = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[15])))
	if uint32(Hz) <= uint32(bg) {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[14]))) = bg + eA
	HA = 0
	HB = *(*int32)(unsafe.Add(a, _consts[16]))
	HC = 254
	*(*uint8)(unsafe.Add(a, uint32(HB+int32(uint32(bg)>>4)))) = uint8(HC)
	if eA == HA {
		co = bg
		goto V
	}
	HD = 0
	HE = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, HE+bg, HD, eA)
	co = bg
	goto V
ke:
	HF = Fn1760(m, eA, 0)
	a = m.M
	co = HF
	goto V
j3:
	hP = co
	goto j4
j8:
	qf = qd
	goto j9
ka:
	hQ = 2147483647
	goto kb
kc:
	hR = 2147483647
	goto kd
bN:
	if base.F64_lt(bG, float64(0)) != 0 {
		goto kf
	}
	ql = 2147483647
kg:
	if base.F64_ne(bG, bG) != 0 {
		goto kh
	}
	qm = ql
ki:
	l = qm
	goto jw
kf:
	ql = -2147483648
	goto kg
kh:
	qm = 0
	goto ki
W:
	IK = 0
	Qc = *(*float64)(unsafe.Add(a, _consts[52]))
	vh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vh
	vi = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vh
	q4 = base.I32_trunc_sat_f64_u(Qc)
	Fn1842(m, b+848, q4, b+208)
	a = m.M
	IL = *(*int32)(unsafe.Add(a, uint32(c+q4)))
	bH = base.F64_add(base.F64_convert_i32_u(IL), float64(-1))
	if base.F64_gt(bH, float64(-2.147483649e+09)) == IK {
		goto bT
	}
	if base.F64_lt(bH, float64(2.147483648e+09)) == 0 {
		goto bT
	}
	ag = base.I32_trunc_sat_f64_s(bH)
kj:
	if base.F64_eq(fq, float64(0)) != 0 {
		goto kk
	}
	q7 = b + 848
	IM = 0
	IN = *(*int32)(unsafe.Add(a, _consts[49]))
	q8 = IN + 1
	h6 = *(*int32)(unsafe.Add(a, _consts[50]))
	if q8 <= h6 {
		goto kl
	}
	if h6 != 0 {
		goto km
	}
	dk = float64(4096)
kn:
	if base.F64_gt(dk, float64(-2.147483649e+09)) == 0 {
		goto bU
	}
	if base.F64_lt(dk, float64(2.147483648e+09)) == 0 {
		goto bU
	}
	q9 = base.I32_trunc_sat_f64_s(dk)
ko:
	ah = q9
kp:
	if ah < q8 {
		ah = ah << 1
		goto kp
	}
	if uint32(ah) < 8193 {
		goto kq
	}
	IP = Fn1760(m, ah, 0)
	a = m.M
	cq = IP
X:
	rb = 2147483647
	if uint32(cq) < uint32(rb) {
		goto kr
	}
	h8 = rb
ks:
	wy = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wy, float64(0)) != 0 {
		goto bV
	}
	IX = 0
	rc = *(*int32)(unsafe.Add(a, _consts[49]))
	if rc == IX {
		goto bV
	}
	rd = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rd+h8, rd+base.I32_trunc_sat_f64_u(wy), rc)
bV:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	IY = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(h8)
	*(*int32)(unsafe.Add(a, _consts[50])) = ah
kl:
	vj = 0
	*(*int64)(unsafe.Add(a, uint32(q7)+8)) = vj
	*(*int64)(unsafe.Add(a, uint32(q7))) = vj
	IZ = 0
	Qd = *(*float64)(unsafe.Add(a, _consts[48]))
	I0 = *(*int32)(unsafe.Add(a, _consts[49]))
	I1 = 15
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qd)+I0))) = uint8(I1)
	re = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = re + 1
	rf = b + 848
	rg = re + 3
	h9 = *(*int32)(unsafe.Add(a, _consts[50]))
	if rg <= h9 {
		goto kt
	}
	if h9 != 0 {
		goto ku
	}
	dl = float64(4096)
kv:
	if base.F64_gt(dl, float64(-2.147483649e+09)) == 0 {
		goto bW
	}
	if base.F64_lt(dl, float64(2.147483648e+09)) == 0 {
		goto bW
	}
	rh = base.I32_trunc_sat_f64_s(dl)
kw:
	ai = rh
kx:
	if ai < rg {
		ai = ai << 1
		goto kx
	}
	if uint32(ai) < 8193 {
		goto ky
	}
	I3 = Fn1760(m, ai, 0)
	a = m.M
	cr = I3
Y:
	rj = 2147483647
	if uint32(cr) < uint32(rj) {
		goto kz
	}
	ib = rj
kA:
	wz = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wz, float64(0)) != 0 {
		goto bX
	}
	Jb = 0
	rk = *(*int32)(unsafe.Add(a, _consts[49]))
	if rk == Jb {
		goto bX
	}
	rl = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rl+ib, rl+base.I32_trunc_sat_f64_u(wz), rk)
bX:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Jc = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(ib)
	*(*int32)(unsafe.Add(a, _consts[50])) = ai
kt:
	vk = 0
	*(*int64)(unsafe.Add(a, uint32(rf)+8)) = vk
	*(*int64)(unsafe.Add(a, uint32(rf))) = vk
	Jd = 0
	rm = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = rm + 2
	Qe = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(rm+(c+base.I32_trunc_sat_f64_u(Qe))))) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Qf = *(*float64)(unsafe.Add(a, _consts[52]))
	rn = base.I32_trunc_sat_f64_u(Qf)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(rn)
	jd = base.F64_convert_i32_s(ag)
	if -1 < ag {
		eL = ag
		goto kB
	}
	if base.F64_gt(jd, float64(0)) != 0 {
		goto kC
	}
	ro = 0
kD:
	eL = ro
kB:
	if 2147483646 < uint32(eL) {
		goto bY
	}
	if base.F64_ne(jd, base.F64_convert_i32_u(eL)) != 0 {
		goto bY
	}
	Je = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Je)
	vl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vl
	Og = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Og
	Fn1834(m, rn, eL, b+144)
	a = m.M
kE:
	rp = b + 848
	Jh = 0
	Ji = *(*int32)(unsafe.Add(a, _consts[49]))
	rq = Ji + 1
	ic = *(*int32)(unsafe.Add(a, _consts[50]))
	if rq <= ic {
		goto kF
	}
	if ic != 0 {
		goto kG
	}
	dm = float64(4096)
kH:
	if base.F64_gt(dm, float64(-2.147483649e+09)) == 0 {
		goto bZ
	}
	if base.F64_lt(dm, float64(2.147483648e+09)) == 0 {
		goto bZ
	}
	rr = base.I32_trunc_sat_f64_s(dm)
kI:
	aj = rr
kJ:
	if aj < rq {
		aj = aj << 1
		goto kJ
	}
	if uint32(aj) < 8193 {
		goto kK
	}
	Jk = Fn1760(m, aj, 0)
	a = m.M
	cs = Jk
Z:
	rt = 2147483647
	if uint32(cs) < uint32(rt) {
		goto kL
	}
	ie = rt
kM:
	wA = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wA, float64(0)) != 0 {
		goto b0
	}
	Js = 0
	ru = *(*int32)(unsafe.Add(a, _consts[49]))
	if ru == Js {
		goto b0
	}
	rv = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rv+ie, rv+base.I32_trunc_sat_f64_u(wA), ru)
b0:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Jt = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(ie)
	*(*int32)(unsafe.Add(a, _consts[50])) = aj
kF:
	vm = 0
	*(*int64)(unsafe.Add(a, uint32(rp)+8)) = vm
	*(*int64)(unsafe.Add(a, uint32(rp))) = vm
	Ju = 0
	Qg = *(*float64)(unsafe.Add(a, _consts[48]))
	Jv = *(*int32)(unsafe.Add(a, _consts[49]))
	Jw = 16
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qg)+Jv))) = uint8(Jw)
	rw = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = rw + 1
	rx = b + 848
	ry = rw + 3
	ig = *(*int32)(unsafe.Add(a, _consts[50]))
	if ry <= ig {
		goto kN
	}
	if ig != 0 {
		goto kO
	}
	dn = float64(4096)
kP:
	if base.F64_gt(dn, float64(-2.147483649e+09)) == 0 {
		goto b1
	}
	if base.F64_lt(dn, float64(2.147483648e+09)) == 0 {
		goto b1
	}
	rz = base.I32_trunc_sat_f64_s(dn)
kQ:
	ak = rz
kR:
	if ak < ry {
		ak = ak << 1
		goto kR
	}
	if uint32(ak) < 8193 {
		goto kS
	}
	Jy = Fn1760(m, ak, 0)
	a = m.M
	ct = Jy
aa:
	rB = 2147483647
	if uint32(ct) < uint32(rB) {
		goto kT
	}
	ii = rB
kU:
	wB = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wB, float64(0)) != 0 {
		goto b2
	}
	JG = 0
	rC = *(*int32)(unsafe.Add(a, _consts[49]))
	if rC == JG {
		goto b2
	}
	rD = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rD+ii, rD+base.I32_trunc_sat_f64_u(wB), rC)
b2:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	JH = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(ii)
	*(*int32)(unsafe.Add(a, _consts[50])) = ak
kN:
	vn = 0
	*(*int64)(unsafe.Add(a, uint32(rx)+8)) = vn
	*(*int64)(unsafe.Add(a, uint32(rx))) = vn
	JI = 0
	rE = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = rE + 2
	Qh = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(rE+(c+base.I32_trunc_sat_f64_u(Qh))))) = uint16(p)
	rF = b + 848
	JJ = *(*int32)(unsafe.Add(a, _consts[49]))
	rG = JJ + 1
	ij = *(*int32)(unsafe.Add(a, _consts[50]))
	if rG <= ij {
		goto kV
	}
	if ij != 0 {
		goto kW
	}
	do = float64(4096)
kX:
	if base.F64_gt(do, float64(-2.147483649e+09)) == 0 {
		goto b3
	}
	if base.F64_lt(do, float64(2.147483648e+09)) == 0 {
		goto b3
	}
	rH = base.I32_trunc_sat_f64_s(do)
kY:
	al = rH
kZ:
	if al < rG {
		al = al << 1
		goto kZ
	}
	if uint32(al) < 8193 {
		goto k0
	}
	JL = Fn1760(m, al, 0)
	a = m.M
	cu = JL
ab:
	rJ = 2147483647
	if uint32(cu) < uint32(rJ) {
		goto k1
	}
	il = rJ
k2:
	wC = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wC, float64(0)) != 0 {
		goto b4
	}
	JT = 0
	rK = *(*int32)(unsafe.Add(a, _consts[49]))
	if rK == JT {
		goto b4
	}
	rL = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rL+il, rL+base.I32_trunc_sat_f64_u(wC), rK)
b4:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	JU = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(il)
	*(*int32)(unsafe.Add(a, _consts[50])) = al
kV:
	vo = 0
	*(*int64)(unsafe.Add(a, uint32(rF)+8)) = vo
	*(*int64)(unsafe.Add(a, uint32(rF))) = vo
	JV = 0
	Qi = *(*float64)(unsafe.Add(a, _consts[48]))
	JW = *(*int32)(unsafe.Add(a, _consts[49]))
	rM = 1
	JX = et ^ rM
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qi)+JW))) = uint8(JX)
	rN = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = rN + rM
	rO = b + 848
	rP = rN + 3
	im = *(*int32)(unsafe.Add(a, _consts[50]))
	if rP <= im {
		goto k3
	}
	if im != 0 {
		goto k4
	}
	dp = float64(4096)
k5:
	if base.F64_gt(dp, float64(-2.147483649e+09)) == 0 {
		goto b5
	}
	if base.F64_lt(dp, float64(2.147483648e+09)) == 0 {
		goto b5
	}
	rQ = base.I32_trunc_sat_f64_s(dp)
k6:
	am = rQ
k7:
	if am < rP {
		am = am << 1
		goto k7
	}
	if uint32(am) < 8193 {
		goto k8
	}
	JZ = Fn1760(m, am, 0)
	a = m.M
	cv = JZ
ac:
	rS = 2147483647
	if uint32(cv) < uint32(rS) {
		goto k9
	}
	io = rS
la:
	wD = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wD, float64(0)) != 0 {
		goto b6
	}
	J7 = 0
	rT = *(*int32)(unsafe.Add(a, _consts[49]))
	if rT == J7 {
		goto b6
	}
	rU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rU+io, rU+base.I32_trunc_sat_f64_u(wD), rT)
b6:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	J8 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(io)
	*(*int32)(unsafe.Add(a, _consts[50])) = am
k3:
	vp = 0
	*(*int64)(unsafe.Add(a, uint32(rO)+8)) = vp
	*(*int64)(unsafe.Add(a, uint32(rO))) = vp
	J9 = 0
	rV = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = rV + 2
	Qj = *(*float64)(unsafe.Add(a, _consts[48]))
	rW = 65534
	if o < rW {
		goto lb
	}
	rX = rW
lc:
	*(*uint16)(unsafe.Add(a, uint32(rV+(c+base.I32_trunc_sat_f64_u(Qj))))) = uint16(rX)
	wE = float64(65535)
	if 65534 < k {
		goto ld
	}
	wF = base.F64_convert_i32_s(k)
le:
	if k == -1 {
		goto lf
	}
	aA = wF
lg:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto b7
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto b7
	}
	r0 = base.I32_trunc_sat_f64_s(aA)
lh:
	r1 = b + 848
	Ka = 0
	Kb = *(*int32)(unsafe.Add(a, _consts[49]))
	r2 = Kb + 2
	ip = *(*int32)(unsafe.Add(a, _consts[50]))
	if r2 <= ip {
		goto li
	}
	if ip != 0 {
		goto lj
	}
	dq = float64(4096)
lk:
	if base.F64_gt(dq, float64(-2.147483649e+09)) == 0 {
		goto b8
	}
	if base.F64_lt(dq, float64(2.147483648e+09)) == 0 {
		goto b8
	}
	r3 = base.I32_trunc_sat_f64_s(dq)
ll:
	an = r3
lm:
	if an < r2 {
		an = an << 1
		goto lm
	}
	if uint32(an) < 8193 {
		goto ln
	}
	Kd = Fn1760(m, an, 0)
	a = m.M
	cw = Kd
ad:
	r5 = 2147483647
	if uint32(cw) < uint32(r5) {
		goto lo
	}
	ir = r5
lp:
	wG = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wG, float64(0)) != 0 {
		goto b9
	}
	Kl = 0
	r6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if r6 == Kl {
		goto b9
	}
	r7 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, r7+ir, r7+base.I32_trunc_sat_f64_u(wG), r6)
b9:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Km = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(ir)
	*(*int32)(unsafe.Add(a, _consts[50])) = an
li:
	vq = 0
	*(*int64)(unsafe.Add(a, uint32(r1)+8)) = vq
	*(*int64)(unsafe.Add(a, uint32(r1))) = vq
	Kn = 0
	Qk = *(*float64)(unsafe.Add(a, _consts[48]))
	r8 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qk)+r8))) = uint16(r0)
	r9 = r8 + 2
	*(*int32)(unsafe.Add(a, _consts[49])) = r9
	Ql = *(*float64)(unsafe.Add(a, _consts[53]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(r9)
	fg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fg
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ol
	eR = b + 848
	sa = base.I32_trunc_sat_f64_u(Ql)
	Fn1842(m, eR, sa, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	Om = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Om
	Fn1842(m, eR, sa, b+112)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, _consts[49]))
	sb = Ko + 4
	is = *(*int32)(unsafe.Add(a, _consts[50]))
	if sb <= is {
		goto lq
	}
	if is != 0 {
		goto lr
	}
	dr = float64(4096)
ls:
	if base.F64_gt(dr, float64(-2.147483649e+09)) == 0 {
		goto ca
	}
	if base.F64_lt(dr, float64(2.147483648e+09)) == 0 {
		goto ca
	}
	sc = base.I32_trunc_sat_f64_s(dr)
lt:
	ao = sc
lu:
	if ao < sb {
		ao = ao << 1
		goto lu
	}
	if uint32(ao) < 8193 {
		goto lv
	}
	Kq = Fn1760(m, ao, 0)
	a = m.M
	cx = Kq
ae:
	se = 2147483647
	if uint32(cx) < uint32(se) {
		goto lw
	}
	iu = se
lx:
	wH = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wH, float64(0)) != 0 {
		goto cb
	}
	Ky = 0
	sf = *(*int32)(unsafe.Add(a, _consts[49]))
	if sf == Ky {
		goto cb
	}
	sg = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, sg+iu, sg+base.I32_trunc_sat_f64_u(wH), sf)
cb:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Kz = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(iu)
	*(*int32)(unsafe.Add(a, _consts[50])) = ao
lq:
	vr = 0
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = vr
	*(*int64)(unsafe.Add(a, uint32(eR))) = vr
	KA = 0
	Qm = *(*float64)(unsafe.Add(a, _consts[48]))
	KB = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qm)+KB))) = KA
	KC = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = KC + 4
cc:
	if eE == 0 {
		goto ly
	}
	sG = b + 848
	Le = 0
	Lf = *(*int32)(unsafe.Add(a, _consts[49]))
	sH = Lf + 1
	iC = *(*int32)(unsafe.Add(a, _consts[50]))
	if sH <= iC {
		goto lz
	}
	if iC != 0 {
		goto lA
	}
	ds = float64(4096)
lB:
	if base.F64_gt(ds, float64(-2.147483649e+09)) == 0 {
		goto cd
	}
	if base.F64_lt(ds, float64(2.147483648e+09)) == 0 {
		goto cd
	}
	sI = base.I32_trunc_sat_f64_s(ds)
lC:
	ap = sI
lD:
	if ap < sH {
		ap = ap << 1
		goto lD
	}
	if uint32(ap) < 8193 {
		goto lE
	}
	Lh = Fn1760(m, ap, 0)
	a = m.M
	cy = Lh
af:
	sK = 2147483647
	if uint32(cy) < uint32(sK) {
		goto lF
	}
	iE = sK
lG:
	wI = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wI, float64(0)) != 0 {
		goto ce
	}
	Lp = 0
	sL = *(*int32)(unsafe.Add(a, _consts[49]))
	if sL == Lp {
		goto ce
	}
	sM = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, sM+iE, sM+base.I32_trunc_sat_f64_u(wI), sL)
ce:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Lq = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(iE)
	*(*int32)(unsafe.Add(a, _consts[50])) = ap
lz:
	vz = 0
	*(*int64)(unsafe.Add(a, uint32(sG)+8)) = vz
	*(*int64)(unsafe.Add(a, uint32(sG))) = vz
	Lr = 0
	Qw = *(*float64)(unsafe.Add(a, _consts[48]))
	Ls = *(*int32)(unsafe.Add(a, _consts[49]))
	Lt = 19
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qw)+Ls))) = uint8(Lt)
	sN = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = sN + 1
	sO = b + 848
	sP = sN + 3
	iF = *(*int32)(unsafe.Add(a, _consts[50]))
	if sP <= iF {
		goto lH
	}
	if iF != 0 {
		goto lI
	}
	dt = float64(4096)
lJ:
	if base.F64_gt(dt, float64(-2.147483649e+09)) == 0 {
		goto cf
	}
	if base.F64_lt(dt, float64(2.147483648e+09)) == 0 {
		goto cf
	}
	sQ = base.I32_trunc_sat_f64_s(dt)
lK:
	aq = sQ
lL:
	if aq < sP {
		aq = aq << 1
		goto lL
	}
	if uint32(aq) < 8193 {
		goto lM
	}
	Lv = Fn1760(m, aq, 0)
	a = m.M
	cz = Lv
ag:
	sS = 2147483647
	if uint32(cz) < uint32(sS) {
		goto lN
	}
	iH = sS
lO:
	wJ = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wJ, float64(0)) != 0 {
		goto cg
	}
	LD = 0
	sT = *(*int32)(unsafe.Add(a, _consts[49]))
	if sT == LD {
		goto cg
	}
	sU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, sU+iH, sU+base.I32_trunc_sat_f64_u(wJ), sT)
cg:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	LE = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(iH)
	*(*int32)(unsafe.Add(a, _consts[50])) = aq
lH:
	vA = 0
	*(*int64)(unsafe.Add(a, uint32(sO)+8)) = vA
	*(*int64)(unsafe.Add(a, uint32(sO))) = vA
	LF = 0
	sV = *(*int32)(unsafe.Add(a, _consts[49]))
	sW = 2
	*(*int32)(unsafe.Add(a, _consts[49])) = sV + sW
	Qx = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(sV+(c+base.I32_trunc_sat_f64_u(Qx))))) = uint16(eD)
	sX = b + 848
	LG = *(*int32)(unsafe.Add(a, _consts[49]))
	sY = LG + sW
	iI = *(*int32)(unsafe.Add(a, _consts[50]))
	if sY <= iI {
		goto lP
	}
	if iI != 0 {
		goto lQ
	}
	du = float64(4096)
lR:
	if base.F64_gt(du, float64(-2.147483649e+09)) == 0 {
		goto ch
	}
	if base.F64_lt(du, float64(2.147483648e+09)) == 0 {
		goto ch
	}
	sZ = base.I32_trunc_sat_f64_s(du)
lS:
	ar = sZ
lT:
	if ar < sY {
		ar = ar << 1
		goto lT
	}
	if uint32(ar) < 8193 {
		goto lU
	}
	LI = Fn1760(m, ar, 0)
	a = m.M
	cA = LI
ah:
	s1 = 2147483647
	if uint32(cA) < uint32(s1) {
		goto lV
	}
	iK = s1
lW:
	wK = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wK, float64(0)) != 0 {
		goto ci
	}
	LQ = 0
	s2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if s2 == LQ {
		goto ci
	}
	s3 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, s3+iK, s3+base.I32_trunc_sat_f64_u(wK), s2)
ci:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	LR = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(iK)
	*(*int32)(unsafe.Add(a, _consts[50])) = ar
lP:
	vB = 0
	*(*int64)(unsafe.Add(a, uint32(sX)+8)) = vB
	*(*int64)(unsafe.Add(a, uint32(sX))) = vB
	LS = 0
	s4 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = s4 + 2
	Qy = *(*float64)(unsafe.Add(a, _consts[48]))
	LT = eE + eD
	*(*uint16)(unsafe.Add(a, uint32(s4+(c+base.I32_trunc_sat_f64_u(Qy))))) = uint16(LT)
ly:
	Fn763(m, b+848, es, j)
	a = m.M
	LU = m.ExcPending
	if LU != 0 {
		goto b
	}
	if base.F64_eq(fq, float64(0)) != 0 {
		goto lX
	}
	s5 = b + 848
	LV = 0
	LW = *(*int32)(unsafe.Add(a, _consts[49]))
	s6 = LW + 1
	iL = *(*int32)(unsafe.Add(a, _consts[50]))
	if s6 <= iL {
		goto lY
	}
	if iL != 0 {
		goto lZ
	}
	dv = float64(4096)
l0:
	if base.F64_gt(dv, float64(-2.147483649e+09)) == 0 {
		goto cj
	}
	if base.F64_lt(dv, float64(2.147483648e+09)) == 0 {
		goto cj
	}
	s7 = base.I32_trunc_sat_f64_s(dv)
l1:
	as = s7
l2:
	if as < s6 {
		as = as << 1
		goto l2
	}
	if uint32(as) < 8193 {
		goto l3
	}
	LY = Fn1760(m, as, 0)
	a = m.M
	cB = LY
ai:
	s9 = 2147483647
	if uint32(cB) < uint32(s9) {
		goto l4
	}
	iN = s9
l5:
	wL = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wL, float64(0)) != 0 {
		goto ck
	}
	Me = 0
	ta = *(*int32)(unsafe.Add(a, _consts[49]))
	if ta == Me {
		goto ck
	}
	tb = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tb+iN, tb+base.I32_trunc_sat_f64_u(wL), ta)
ck:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Mf = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(iN)
	*(*int32)(unsafe.Add(a, _consts[50])) = as
lY:
	vC = 0
	*(*int64)(unsafe.Add(a, uint32(s5)+8)) = vC
	*(*int64)(unsafe.Add(a, uint32(s5))) = vC
	Mg = 0
	Qz = *(*float64)(unsafe.Add(a, _consts[48]))
	Mh = *(*int32)(unsafe.Add(a, _consts[49]))
	Mi = 17
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qz)+Mh))) = uint8(Mi)
	tc = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = tc + 1
	td = b + 848
	te = tc + 3
	iO = *(*int32)(unsafe.Add(a, _consts[50]))
	if te <= iO {
		goto l6
	}
	if iO != 0 {
		goto l7
	}
	dw = float64(4096)
l8:
	if base.F64_gt(dw, float64(-2.147483649e+09)) == 0 {
		goto cl
	}
	if base.F64_lt(dw, float64(2.147483648e+09)) == 0 {
		goto cl
	}
	tf = base.I32_trunc_sat_f64_s(dw)
l9:
	at = tf
ma:
	if at < te {
		at = at << 1
		goto ma
	}
	if uint32(at) < 8193 {
		goto mb
	}
	Mk = Fn1760(m, at, 0)
	a = m.M
	cC = Mk
aj:
	th = 2147483647
	if uint32(cC) < uint32(th) {
		goto mc
	}
	iQ = th
md:
	wM = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wM, float64(0)) != 0 {
		goto cm
	}
	Ms = 0
	ti = *(*int32)(unsafe.Add(a, _consts[49]))
	if ti == Ms {
		goto cm
	}
	tj = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tj+iQ, tj+base.I32_trunc_sat_f64_u(wM), ti)
cm:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Mt = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(iQ)
	*(*int32)(unsafe.Add(a, _consts[50])) = at
l6:
	vD = 0
	*(*int64)(unsafe.Add(a, uint32(td)+8)) = vD
	*(*int64)(unsafe.Add(a, uint32(td))) = vD
	Mu = 0
	tk = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = tk + 2
	QA = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(tk+(c+base.I32_trunc_sat_f64_u(QA))))) = uint16(p)
	tl = b + 848
	Mv = *(*int32)(unsafe.Add(a, _consts[49]))
	tm = Mv + 1
	iR = *(*int32)(unsafe.Add(a, _consts[50]))
	if tm <= iR {
		goto me
	}
	if iR != 0 {
		goto mf
	}
	dx = float64(4096)
mg:
	if base.F64_gt(dx, float64(-2.147483649e+09)) == 0 {
		goto cn
	}
	if base.F64_lt(dx, float64(2.147483648e+09)) == 0 {
		goto cn
	}
	tn = base.I32_trunc_sat_f64_s(dx)
mh:
	au = tn
mi:
	if au < tm {
		au = au << 1
		goto mi
	}
	if uint32(au) < 8193 {
		goto mj
	}
	Mx = Fn1760(m, au, 0)
	a = m.M
	cD = Mx
ak:
	tp = 2147483647
	if uint32(cD) < uint32(tp) {
		goto mk
	}
	iT = tp
ml:
	wN = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wN, float64(0)) != 0 {
		goto co
	}
	MF = 0
	tq = *(*int32)(unsafe.Add(a, _consts[49]))
	if tq == MF {
		goto co
	}
	tr = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tr+iT, tr+base.I32_trunc_sat_f64_u(wN), tq)
co:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	MG = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(iT)
	*(*int32)(unsafe.Add(a, _consts[50])) = au
me:
	vE = 0
	*(*int64)(unsafe.Add(a, uint32(tl)+8)) = vE
	*(*int64)(unsafe.Add(a, uint32(tl))) = vE
	MH = 0
	QB = *(*float64)(unsafe.Add(a, _consts[48]))
	MI = *(*int32)(unsafe.Add(a, _consts[49]))
	MJ = 30
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QB)+MI))) = uint8(MJ)
	ts = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = ts + 1
	tt = b + 848
	tu = ts + 3
	iU = *(*int32)(unsafe.Add(a, _consts[50]))
	if tu <= iU {
		goto mm
	}
	if iU != 0 {
		goto mn
	}
	dy = float64(4096)
mo:
	if base.F64_gt(dy, float64(-2.147483649e+09)) == 0 {
		goto cp
	}
	if base.F64_lt(dy, float64(2.147483648e+09)) == 0 {
		goto cp
	}
	tv = base.I32_trunc_sat_f64_s(dy)
mp:
	av = tv
mq:
	if av < tu {
		av = av << 1
		goto mq
	}
	if uint32(av) < 8193 {
		goto mr
	}
	ML = Fn1760(m, av, 0)
	a = m.M
	cE = ML
al:
	tx = 2147483647
	if uint32(cE) < uint32(tx) {
		goto ms
	}
	iW = tx
mt:
	wO = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wO, float64(0)) != 0 {
		goto cq
	}
	MT = 0
	ty = *(*int32)(unsafe.Add(a, _consts[49]))
	if ty == MT {
		goto cq
	}
	tz = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tz+iW, tz+base.I32_trunc_sat_f64_u(wO), ty)
cq:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	MU = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(iW)
	*(*int32)(unsafe.Add(a, _consts[50])) = av
mm:
	vF = 0
	*(*int64)(unsafe.Add(a, uint32(tt)+8)) = vF
	*(*int64)(unsafe.Add(a, uint32(tt))) = vF
	MV = 0
	tA = *(*int32)(unsafe.Add(a, _consts[49]))
	tB = 2
	*(*int32)(unsafe.Add(a, _consts[49])) = tA + tB
	QC = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(tA+(c+base.I32_trunc_sat_f64_u(QC))))) = uint16(p)
	tC = b + 848
	MW = *(*int32)(unsafe.Add(a, _consts[49]))
	tD = MW + tB
	iX = *(*int32)(unsafe.Add(a, _consts[50]))
	if tD <= iX {
		goto mu
	}
	if iX != 0 {
		goto mv
	}
	dz = float64(4096)
mw:
	if base.F64_gt(dz, float64(-2.147483649e+09)) == 0 {
		goto cr
	}
	if base.F64_lt(dz, float64(2.147483648e+09)) == 0 {
		goto cr
	}
	tE = base.I32_trunc_sat_f64_s(dz)
mx:
	aw = tE
my:
	if aw < tD {
		aw = aw << 1
		goto my
	}
	if uint32(aw) < 8193 {
		goto mz
	}
	MY = Fn1760(m, aw, 0)
	a = m.M
	cF = MY
am:
	tG = 2147483647
	if uint32(cF) < uint32(tG) {
		goto mA
	}
	iZ = tG
mB:
	wP = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wP, float64(0)) != 0 {
		goto cs
	}
	M6 = 0
	tH = *(*int32)(unsafe.Add(a, _consts[49]))
	if tH == M6 {
		goto cs
	}
	tI = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tI+iZ, tI+base.I32_trunc_sat_f64_u(wP), tH)
cs:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	M7 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(iZ)
	*(*int32)(unsafe.Add(a, _consts[50])) = aw
mu:
	vG = 0
	*(*int64)(unsafe.Add(a, uint32(tC)+8)) = vG
	*(*int64)(unsafe.Add(a, uint32(tC))) = vG
	M8 = 0
	QD = *(*float64)(unsafe.Add(a, _consts[48]))
	tJ = *(*int32)(unsafe.Add(a, _consts[49]))
	tK = 65534
	if o < tK {
		goto mC
	}
	tL = tK
mD:
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QD)+tJ))) = uint16(tL)
	M9 = 0
	tM = tJ + 2
	*(*int32)(unsafe.Add(a, _consts[49])) = tM
	QE = *(*float64)(unsafe.Add(a, _consts[53]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(tM)
	fj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fj
	Or = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Or
	e1 = b + 848
	tN = base.I32_trunc_sat_f64_u(QE)
	Fn1842(m, e1, tN, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	Os = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Os
	Fn1842(m, e1, tN, b+80)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, _consts[49]))
	tO = Na + 4
	i0 = *(*int32)(unsafe.Add(a, _consts[50]))
	if tO <= i0 {
		goto mE
	}
	if i0 != 0 {
		goto mF
	}
	dA = float64(4096)
mG:
	if base.F64_gt(dA, float64(-2.147483649e+09)) == 0 {
		goto ct
	}
	if base.F64_lt(dA, float64(2.147483648e+09)) == 0 {
		goto ct
	}
	tP = base.I32_trunc_sat_f64_s(dA)
mH:
	ax = tP
mI:
	if ax < tO {
		ax = ax << 1
		goto mI
	}
	if uint32(ax) < 8193 {
		goto mJ
	}
	Nc = Fn1760(m, ax, 0)
	a = m.M
	cG = Nc
an:
	tR = 2147483647
	if uint32(cG) < uint32(tR) {
		goto mK
	}
	i2 = tR
mL:
	wQ = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(wQ, float64(0)) != 0 {
		goto cu
	}
	Nk = 0
	tS = *(*int32)(unsafe.Add(a, _consts[49]))
	if tS == Nk {
		goto cu
	}
	tT = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tT+i2, tT+base.I32_trunc_sat_f64_u(wQ), tS)
cu:
	*(*int64)(unsafe.Add(a, _consts[51])) = 195
	Nl = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(i2)
	*(*int32)(unsafe.Add(a, _consts[50])) = ax
mE:
	vH = 0
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = vH
	*(*int64)(unsafe.Add(a, uint32(e1))) = vH
	Nm = 0
	QF = *(*float64)(unsafe.Add(a, _consts[48]))
	Nn = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QF)+Nn))) = Nm
	No = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = No + 4
mM:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	QK = *(*float64)(unsafe.Add(a, _consts[52]))
	t6 = base.I32_trunc_sat_f64_u(QK)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(t6)
	je = base.F64_convert_i32_s(l)
	if -1 < l {
		e3 = l
		goto mN
	}
	if base.F64_gt(je, float64(0)) != 0 {
		goto mO
	}
	t7 = 0
mP:
	e3 = t7
mN:
	if 2147483646 < uint32(e3) {
		goto cv
	}
	if base.F64_ne(je, base.F64_convert_i32_u(e3)) != 0 {
		goto cv
	}
	NE = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(NE)
	vL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vL
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Ov
	Fn1834(m, t6, e3, b+16)
	a = m.M
	goto a
jx:
	IJ = 0
	eI = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = eI + 1
	if 65535 < eI {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if 0 < o {
		goto mQ
	}
	dj = float64(0)
mR:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dj
	wx = float64(0)
	if base.F64_gt(dj, wx)|base.F64_lt(dj, wx) != 0 {
		p = eI
		fq = dj
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if k != -1 {
		goto mS
	}
	jc = float64(0)
mT:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = jc
	p = eI
	fq = jc
	goto W
jB:
	II = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = h5 + 1
	if h5 < 65536 {
		p = h5
		fq = float64(0)
		goto W
	}
	goto av
d:
	r = bh
	goto c
jz:
	HS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if HS != 0 {
		goto mU
	}
	r = 65535
	goto c
jy:
	HR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 65535 < HR {
		goto mV
	}
	qn = 1
mW:
	r = qn
	goto c
mV:
	qn = 2
	goto mW
mU:
	PZ = *(*float64)(unsafe.Add(a, _consts[47]))
	HT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	HU = *(*int32)(unsafe.Add(a, uint32(eF+base.I32_trunc_sat_f64_u(PZ)+HT<<3)))
	if 65535 < HU {
		goto mX
	}
	qo = 1
mY:
	r = qo
	goto c
mX:
	qo = 2
	goto mY
jA:
	if eG&253 == 5 {
		r = 0
		goto c
	}
	switch eG + -6 {
	case 0, 3:
		goto mZ
	default:
		bh = 0
		goto d
	case 2:
		goto m0
	case 4:
	}
	qx = 0
	qy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if qy == qx {
		bh = qx
		goto d
	}
	HX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	HY = Fn764(m, HX)
	a = m.M
	qz = HY * qy
	qA = 65535
	if qz < qA {
		goto m1
	}
	qB = qA
m2:
	bh = qB
	goto d
mZ:
	qs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if qs == -1 {
		bh = 0
		goto d
	}
	hU = qs
	qt = 0
m3:
	HW = Fn764(m, hU)
	a = m.M
	qu = HW + qt
	qv = 65535
	if qu < qv {
		goto m4
	}
	hV = qv
m5:
	P1 = *(*float64)(unsafe.Add(a, _consts[46]))
	qw = *(*int32)(unsafe.Add(a, uint32(eF+hU*24+base.I32_trunc_sat_f64_u(P1))+16))
	if qw != -1 {
		hU = qw
		qt = hV
		goto m3
	}
	bh = hV
	goto d
m0:
	qp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if qp == -1 {
		goto cw
	}
	hS = qp
	hT = 65535
m6:
	qq = Fn764(m, hS)
	a = m.M
	if qq < hT {
		goto m7
	}
	eH = hT
m8:
	P0 = *(*float64)(unsafe.Add(a, _consts[46]))
	qr = *(*int32)(unsafe.Add(a, uint32(eF+hS*24+base.I32_trunc_sat_f64_u(P0))+16))
	if qr != -1 {
		hS = qr
		hT = eH
		goto m6
	}
	if eH == 65535 {
		goto cw
	}
	di = base.F64_convert_i32_s(eH)
m9:
	if base.F64_gt(di, float64(-2.147483649e+09)) == 0 {
		goto cx
	}
	if base.F64_lt(di, float64(2.147483648e+09)) == 0 {
		goto cx
	}
	r = base.I32_trunc_sat_f64_s(di)
	goto c
cw:
	di = float64(0)
	goto m9
m7:
	eH = qq
	goto m8
cx:
	HV = Fn1747(m, di)
	a = m.M
	r = HV
	goto c
m4:
	hV = qu
	goto m5
m1:
	qB = qz
	goto m2
jC:
	qM = b + 848
	Ih = 0
	Ii = m.G0
	qN = 64
	f = Ii - qN
	m.G0 = f
	P6 = *(*float64)(unsafe.Add(a, _consts[53]))
	Ij = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(Ij)
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fe
	Oe = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Oe
	hZ = f + 48
	qO = base.I32_trunc_sat_f64_u(P6)
	Fn1842(m, hZ, qO, f+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fe
	Of = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = Of
	Fn1842(m, hZ, qO, f)
	a = m.M
	qP = 4
	Fn850(m, hZ, qP)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, _consts[10]))
	P7 = *(*float64)(unsafe.Add(a, _consts[48]))
	Il = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(Ik+base.I32_trunc_sat_f64_u(P7)+Il))) = Ih
	vc = 0
	*(*int64)(unsafe.Add(a, uint32(qM))) = vc
	*(*int64)(unsafe.Add(a, uint32(qM)+8)) = vc
	Im = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Im + qP
	m.G0 = f + qN
	qQ = b + 848
	In = 0
	Io = *(*int32)(unsafe.Add(a, _consts[49]))
	h0 = 4
	Ip = m.G0
	qR = 16
	h1 = Ip - qR
	m.G0 = h1
	Fn850(m, h1, h0)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, _consts[10]))
	P8 = *(*float64)(unsafe.Add(a, _consts[48]))
	Ir = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(Iq+base.I32_trunc_sat_f64_u(P8)+Ir))) = Io + h0
	vd = 0
	*(*int64)(unsafe.Add(a, uint32(qQ))) = vd
	*(*int64)(unsafe.Add(a, uint32(qQ)+8)) = vd
	Is = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Is + h0
	m.G0 = h1 + qR
	goto bO
mQ:
	dj = float64(1)
	goto mR
mS:
	jc = float64(1)
	goto mT
bT:
	if base.F64_lt(bH, float64(0)) != 0 {
		goto na
	}
	q5 = 2147483647
nb:
	if base.F64_ne(bH, bH) != 0 {
		goto nc
	}
	q6 = q5
nd:
	ag = q6
	goto kj
na:
	q5 = -2147483648
	goto nb
nc:
	q6 = 0
	goto nd
kk:
	Fn1054(m, b+784, ag)
	a = m.M
	KD = m.ExcPending
	if KD != 0 {
		goto b
	}
	if et == 0 {
		goto ne
	}
	sh = b + 848
	KE = 13
	KF = 0
	KG = m.G0
	si = 16
	iv = KG - si
	m.G0 = iv
	sj = 1
	Fn850(m, iv, sj)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, _consts[10]))
	Qn = *(*float64)(unsafe.Add(a, _consts[48]))
	KI = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(KH+base.I32_trunc_sat_f64_u(Qn)+KI))) = uint8(KE)
	vs = 0
	*(*int64)(unsafe.Add(a, uint32(sh))) = vs
	*(*int64)(unsafe.Add(a, uint32(sh)+8)) = vs
	KJ = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = KJ + sj
	m.G0 = iv + si
	sk = b + 848
	KK = 0
	KL = m.G0
	sl = 16
	iw = KL - sl
	m.G0 = iw
	sm = 2
	Fn850(m, iw, sm)
	a = m.M
	vt = 0
	*(*int64)(unsafe.Add(a, uint32(sk))) = vt
	*(*int64)(unsafe.Add(a, uint32(sk)+8)) = vt
	sn = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = sn + sm
	KM = *(*int32)(unsafe.Add(a, _consts[10]))
	Qo = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(sn+(KM+base.I32_trunc_sat_f64_u(Qo))))) = uint16(p)
	m.G0 = iw + sl
	so = b + 848
	KN = 0
	KO = *(*int32)(unsafe.Add(a, _consts[49]))
	KP = m.G0
	sp = 16
	ix = KP - sp
	m.G0 = ix
	sq = 4
	Fn850(m, ix, sq)
	a = m.M
	KQ = *(*int32)(unsafe.Add(a, _consts[10]))
	Qp = *(*float64)(unsafe.Add(a, _consts[48]))
	KR = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(KQ+base.I32_trunc_sat_f64_u(Qp)+KR))) = KO + 8
	vu = 0
	*(*int64)(unsafe.Add(a, uint32(so))) = vu
	*(*int64)(unsafe.Add(a, uint32(so)+8)) = vu
	KS = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = KS + sq
	m.G0 = ix + sp
	sr = b + 848
	KT = 0
	KU = m.G0
	ss = 64
	g = KU - ss
	m.G0 = g
	Qq = *(*float64)(unsafe.Add(a, _consts[53]))
	KV = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(KV)
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fh
	On = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = On
	iy = g + 48
	st = base.I32_trunc_sat_f64_u(Qq)
	Fn1842(m, iy, st, g+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fh
	Oo = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = Oo
	Fn1842(m, iy, st, g)
	a = m.M
	su = 4
	Fn850(m, iy, su)
	a = m.M
	KW = *(*int32)(unsafe.Add(a, _consts[10]))
	Qr = *(*float64)(unsafe.Add(a, _consts[48]))
	KX = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(KW+base.I32_trunc_sat_f64_u(Qr)+KX))) = KT
	vv = 0
	*(*int64)(unsafe.Add(a, uint32(sr))) = vv
	*(*int64)(unsafe.Add(a, uint32(sr)+8)) = vv
	KY = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = KY + su
	m.G0 = g + ss
	goto cc
bU:
	IO = Fn1747(m, dk)
	a = m.M
	q9 = IO
	goto ko
km:
	dk = base.F64_convert_i32_s(h6)
	goto kn
kq:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah+7)>>3))+uint32(_consts[55]))))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ra<<1)+uint32(_consts[13]))))
	h7 = ra * 12
	bi = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[14])))
	IQ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[15])))
	if uint32(IQ) <= uint32(bi) {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[14]))) = bi + eJ
	IR = 0
	IS = *(*int32)(unsafe.Add(a, _consts[16]))
	IT = 254
	*(*uint8)(unsafe.Add(a, uint32(IS+int32(uint32(bi)>>4)))) = uint8(IT)
	if eJ == IR {
		cq = bi
		goto X
	}
	IU = 0
	IV = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, IV+bi, IU, eJ)
	cq = bi
	goto X
nf:
	IW = Fn1760(m, eJ, 0)
	a = m.M
	cq = IW
	goto X
kr:
	h8 = cq
	goto ks
bW:
	I2 = Fn1747(m, dl)
	a = m.M
	rh = I2
	goto kw
ku:
	dl = base.F64_convert_i32_s(h9)
	goto kv
ky:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[55]))))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ri<<1)+uint32(_consts[13]))))
	ia = ri * 12
	bj = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[14])))
	I4 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[15])))
	if uint32(I4) <= uint32(bj) {
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[14]))) = bj + eK
	I5 = 0
	I6 = *(*int32)(unsafe.Add(a, _consts[16]))
	I7 = 254
	*(*uint8)(unsafe.Add(a, uint32(I6+int32(uint32(bj)>>4)))) = uint8(I7)
	if eK == I5 {
		cr = bj
		goto Y
	}
	I8 = 0
	I9 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, I9+bj, I8, eK)
	cr = bj
	goto Y
ng:
	Ja = Fn1760(m, eK, 0)
	a = m.M
	cr = Ja
	goto Y
kz:
	ib = cr
	goto kA
kC:
	ro = -1
	goto kD
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = jd
	Jf = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(Jf)
	ff = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ff
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Oi
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ff
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ok
	Fn794(m, b+832, b+192, b+176, b+160)
	a = m.M
	Jg = m.ExcPending
	if Jg != 0 {
		goto b
	}
	goto kE
bZ:
	Jj = Fn1747(m, dm)
	a = m.M
	rr = Jj
	goto kI
kG:
	dm = base.F64_convert_i32_s(ic)
	goto kH
kK:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+7)>>3))+uint32(_consts[55]))))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(rs<<1)+uint32(_consts[13]))))
	id = rs * 12
	bk = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[14])))
	Jl = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[15])))
	if uint32(Jl) <= uint32(bk) {
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[14]))) = bk + eM
	Jm = 0
	Jn = *(*int32)(unsafe.Add(a, _consts[16]))
	Jo = 254
	*(*uint8)(unsafe.Add(a, uint32(Jn+int32(uint32(bk)>>4)))) = uint8(Jo)
	if eM == Jm {
		cs = bk
		goto Z
	}
	Jp = 0
	Jq = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Jq+bk, Jp, eM)
	cs = bk
	goto Z
nh:
	Jr = Fn1760(m, eM, 0)
	a = m.M
	cs = Jr
	goto Z
kL:
	ie = cs
	goto kM
b1:
	Jx = Fn1747(m, dn)
	a = m.M
	rz = Jx
	goto kQ
kO:
	dn = base.F64_convert_i32_s(ig)
	goto kP
kS:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+7)>>3))+uint32(_consts[55]))))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(rA<<1)+uint32(_consts[13]))))
	ih = rA * 12
	bl = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[14])))
	Jz = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[15])))
	if uint32(Jz) <= uint32(bl) {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[14]))) = bl + eN
	JA = 0
	JB = *(*int32)(unsafe.Add(a, _consts[16]))
	JC = 254
	*(*uint8)(unsafe.Add(a, uint32(JB+int32(uint32(bl)>>4)))) = uint8(JC)
	if eN == JA {
		ct = bl
		goto aa
	}
	JD = 0
	JE = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, JE+bl, JD, eN)
	ct = bl
	goto aa
ni:
	JF = Fn1760(m, eN, 0)
	a = m.M
	ct = JF
	goto aa
kT:
	ii = ct
	goto kU
b3:
	JK = Fn1747(m, do)
	a = m.M
	rH = JK
	goto kY
kW:
	do = base.F64_convert_i32_s(ij)
	goto kX
k0:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+7)>>3))+uint32(_consts[55]))))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(rI<<1)+uint32(_consts[13]))))
	ik = rI * 12
	bm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[14])))
	JM = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[15])))
	if uint32(JM) <= uint32(bm) {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[14]))) = bm + eO
	JN = 0
	JO = *(*int32)(unsafe.Add(a, _consts[16]))
	JP = 254
	*(*uint8)(unsafe.Add(a, uint32(JO+int32(uint32(bm)>>4)))) = uint8(JP)
	if eO == JN {
		cu = bm
		goto ab
	}
	JQ = 0
	JR = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, JR+bm, JQ, eO)
	cu = bm
	goto ab
nj:
	JS = Fn1760(m, eO, 0)
	a = m.M
	cu = JS
	goto ab
k1:
	il = cu
	goto k2
b5:
	JY = Fn1747(m, dp)
	a = m.M
	rQ = JY
	goto k6
k4:
	dp = base.F64_convert_i32_s(im)
	goto k5
k8:
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am+7)>>3))+uint32(_consts[55]))))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(rR<<1)+uint32(_consts[13]))))
	in = rR * 12
	bn = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[14])))
	J0 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[15])))
	if uint32(J0) <= uint32(bn) {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[14]))) = bn + eP
	J1 = 0
	J2 = *(*int32)(unsafe.Add(a, _consts[16]))
	J3 = 254
	*(*uint8)(unsafe.Add(a, uint32(J2+int32(uint32(bn)>>4)))) = uint8(J3)
	if eP == J1 {
		cv = bn
		goto ac
	}
	J4 = 0
	J5 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, J5+bn, J4, eP)
	cv = bn
	goto ac
nk:
	J6 = Fn1760(m, eP, 0)
	a = m.M
	cv = J6
	goto ac
k9:
	io = cv
	goto la
lb:
	rX = o
	goto lc
b7:
	if base.F64_lt(aA, float64(0)) != 0 {
		goto nl
	}
	rY = 2147483647
nm:
	if base.F64_ne(aA, aA) != 0 {
		goto nn
	}
	rZ = rY
no:
	r0 = rZ
	goto lh
ld:
	wF = wE
	goto le
lf:
	aA = wE
	goto lg
nl:
	rY = -2147483648
	goto nm
nn:
	rZ = 0
	goto no
b8:
	Kc = Fn1747(m, dq)
	a = m.M
	r3 = Kc
	goto ll
lj:
	dq = base.F64_convert_i32_s(ip)
	goto lk
ln:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+7)>>3))+uint32(_consts[55]))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(r4<<1)+uint32(_consts[13]))))
	iq = r4 * 12
	bo = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[14])))
	Ke = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[15])))
	if uint32(Ke) <= uint32(bo) {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[14]))) = bo + eQ
	Kf = 0
	Kg = *(*int32)(unsafe.Add(a, _consts[16]))
	Kh = 254
	*(*uint8)(unsafe.Add(a, uint32(Kg+int32(uint32(bo)>>4)))) = uint8(Kh)
	if eQ == Kf {
		cw = bo
		goto ad
	}
	Ki = 0
	Kj = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Kj+bo, Ki, eQ)
	cw = bo
	goto ad
np:
	Kk = Fn1760(m, eQ, 0)
	a = m.M
	cw = Kk
	goto ad
lo:
	ir = cw
	goto lp
ca:
	Kp = Fn1747(m, dr)
	a = m.M
	sc = Kp
	goto lt
lr:
	dr = base.F64_convert_i32_s(is)
	goto ls
lv:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao+7)>>3))+uint32(_consts[55]))))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(sd<<1)+uint32(_consts[13]))))
	it = sd * 12
	bp = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[14])))
	Kr = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[15])))
	if uint32(Kr) <= uint32(bp) {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[14]))) = bp + eS
	Ks = 0
	Kt = *(*int32)(unsafe.Add(a, _consts[16]))
	Ku = 254
	*(*uint8)(unsafe.Add(a, uint32(Kt+int32(uint32(bp)>>4)))) = uint8(Ku)
	if eS == Ks {
		cx = bp
		goto ae
	}
	Kv = 0
	Kw = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Kw+bp, Kv, eS)
	cx = bp
	goto ae
nq:
	Kx = Fn1760(m, eS, 0)
	a = m.M
	cx = Kx
	goto ae
lw:
	iu = cx
	goto lx
ne:
	sv = b + 848
	KZ = 31
	K0 = 0
	K1 = m.G0
	sw = 16
	iz = K1 - sw
	m.G0 = iz
	sx = 1
	Fn850(m, iz, sx)
	a = m.M
	K2 = *(*int32)(unsafe.Add(a, _consts[10]))
	Qs = *(*float64)(unsafe.Add(a, _consts[48]))
	K3 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(K2+base.I32_trunc_sat_f64_u(Qs)+K3))) = uint8(KZ)
	vw = 0
	*(*int64)(unsafe.Add(a, uint32(sv))) = vw
	*(*int64)(unsafe.Add(a, uint32(sv)+8)) = vw
	K4 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = K4 + sx
	m.G0 = iz + sw
	sy = b + 848
	K5 = 0
	K6 = m.G0
	sz = 16
	iA = K6 - sz
	m.G0 = iA
	sA = 2
	Fn850(m, iA, sA)
	a = m.M
	vx = 0
	*(*int64)(unsafe.Add(a, uint32(sy))) = vx
	*(*int64)(unsafe.Add(a, uint32(sy)+8)) = vx
	sB = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = sB + sA
	K7 = *(*int32)(unsafe.Add(a, _consts[10]))
	Qt = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(sB+(K7+base.I32_trunc_sat_f64_u(Qt))))) = uint16(p)
	m.G0 = iA + sz
	sC = b + 848
	K8 = 0
	K9 = m.G0
	sD = 64
	h = K9 - sD
	m.G0 = h
	Qu = *(*float64)(unsafe.Add(a, _consts[53]))
	La = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(La)
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fi
	Op = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Op
	iB = h + 48
	sE = base.I32_trunc_sat_f64_u(Qu)
	Fn1842(m, iB, sE, h+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fi
	Oq = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = Oq
	Fn1842(m, iB, sE, h)
	a = m.M
	sF = 4
	Fn850(m, iB, sF)
	a = m.M
	Lb = *(*int32)(unsafe.Add(a, _consts[10]))
	Qv = *(*float64)(unsafe.Add(a, _consts[48]))
	Lc = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(Lb+base.I32_trunc_sat_f64_u(Qv)+Lc))) = K8
	vy = 0
	*(*int64)(unsafe.Add(a, uint32(sC))) = vy
	*(*int64)(unsafe.Add(a, uint32(sC)+8)) = vy
	Ld = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Ld + sF
	m.G0 = h + sD
	goto cc
cd:
	Lg = Fn1747(m, ds)
	a = m.M
	sI = Lg
	goto lC
lA:
	ds = base.F64_convert_i32_s(iC)
	goto lB
lE:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+7)>>3))+uint32(_consts[55]))))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(sJ<<1)+uint32(_consts[13]))))
	iD = sJ * 12
	bq = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[14])))
	Li = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[15])))
	if uint32(Li) <= uint32(bq) {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[14]))) = bq + eT
	Lj = 0
	Lk = *(*int32)(unsafe.Add(a, _consts[16]))
	Ll = 254
	*(*uint8)(unsafe.Add(a, uint32(Lk+int32(uint32(bq)>>4)))) = uint8(Ll)
	if eT == Lj {
		cy = bq
		goto af
	}
	Lm = 0
	Ln = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Ln+bq, Lm, eT)
	cy = bq
	goto af
nr:
	Lo = Fn1760(m, eT, 0)
	a = m.M
	cy = Lo
	goto af
lF:
	iE = cy
	goto lG
cf:
	Lu = Fn1747(m, dt)
	a = m.M
	sQ = Lu
	goto lK
lI:
	dt = base.F64_convert_i32_s(iF)
	goto lJ
lM:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq+7)>>3))+uint32(_consts[55]))))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(sR<<1)+uint32(_consts[13]))))
	iG = sR * 12
	br = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[14])))
	Lw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[15])))
	if uint32(Lw) <= uint32(br) {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[14]))) = br + eU
	Lx = 0
	Ly = *(*int32)(unsafe.Add(a, _consts[16]))
	Lz = 254
	*(*uint8)(unsafe.Add(a, uint32(Ly+int32(uint32(br)>>4)))) = uint8(Lz)
	if eU == Lx {
		cz = br
		goto ag
	}
	LA = 0
	LB = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, LB+br, LA, eU)
	cz = br
	goto ag
ns:
	LC = Fn1760(m, eU, 0)
	a = m.M
	cz = LC
	goto ag
lN:
	iH = cz
	goto lO
ch:
	LH = Fn1747(m, du)
	a = m.M
	sZ = LH
	goto lS
lQ:
	du = base.F64_convert_i32_s(iI)
	goto lR
lU:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+7)>>3))+uint32(_consts[55]))))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(s0<<1)+uint32(_consts[13]))))
	iJ = s0 * 12
	bs = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[14])))
	LJ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[15])))
	if uint32(LJ) <= uint32(bs) {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[14]))) = bs + eV
	LK = 0
	LL = *(*int32)(unsafe.Add(a, _consts[16]))
	LM = 254
	*(*uint8)(unsafe.Add(a, uint32(LL+int32(uint32(bs)>>4)))) = uint8(LM)
	if eV == LK {
		cA = bs
		goto ah
	}
	LN = 0
	LO = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, LO+bs, LN, eV)
	cA = bs
	goto ah
nt:
	LP = Fn1760(m, eV, 0)
	a = m.M
	cA = LP
	goto ah
lV:
	iK = cA
	goto lW
lX:
	tU = b + 848
	Np = 14
	Nq = 0
	Nr = m.G0
	tV = 16
	i3 = Nr - tV
	m.G0 = i3
	tW = 1
	Fn850(m, i3, tW)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, _consts[10]))
	QG = *(*float64)(unsafe.Add(a, _consts[48]))
	Nt = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(Ns+base.I32_trunc_sat_f64_u(QG)+Nt))) = uint8(Np)
	vI = 0
	*(*int64)(unsafe.Add(a, uint32(tU))) = vI
	*(*int64)(unsafe.Add(a, uint32(tU)+8)) = vI
	Nu = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = Nu + tW
	m.G0 = i3 + tV
	tX = b + 848
	Nv = 0
	Nw = m.G0
	tY = 16
	i4 = Nw - tY
	m.G0 = i4
	tZ = 2
	Fn850(m, i4, tZ)
	a = m.M
	vJ = 0
	*(*int64)(unsafe.Add(a, uint32(tX))) = vJ
	*(*int64)(unsafe.Add(a, uint32(tX)+8)) = vJ
	t0 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = t0 + tZ
	Nx = *(*int32)(unsafe.Add(a, _consts[10]))
	QH = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(t0+(Nx+base.I32_trunc_sat_f64_u(QH))))) = uint16(p)
	m.G0 = i4 + tY
	t1 = b + 848
	if k == 1 {
		goto nu
	}
	t2 = ag
nv:
	Ny = 0
	Nz = m.G0
	t3 = 64
	i = Nz - t3
	m.G0 = i
	QI = *(*float64)(unsafe.Add(a, _consts[53]))
	NA = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(NA)
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fk
	Ot = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Ot
	i5 = i + 48
	t4 = base.I32_trunc_sat_f64_u(QI)
	Fn1842(m, i5, t4, i+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(t2)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fk
	Ou = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = Ou
	Fn1842(m, i5, t4, i)
	a = m.M
	t5 = 4
	Fn850(m, i5, t5)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, _consts[10]))
	QJ = *(*float64)(unsafe.Add(a, _consts[48]))
	NC = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(NB+base.I32_trunc_sat_f64_u(QJ)+NC))) = Ny
	vK = 0
	*(*int64)(unsafe.Add(a, uint32(t1))) = vK
	*(*int64)(unsafe.Add(a, uint32(t1)+8)) = vK
	ND = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = ND + t5
	m.G0 = i + t3
	goto mM
cj:
	LX = Fn1747(m, dv)
	a = m.M
	s7 = LX
	goto l1
lZ:
	dv = base.F64_convert_i32_s(iL)
	goto l0
l3:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[55]))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(s8<<1)+uint32(_consts[13]))))
	iM = s8 * 12
	bt = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[14])))
	LZ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[15])))
	if uint32(LZ) <= uint32(bt) {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[14]))) = bt + eW
	L0 = 0
	L4 = *(*int32)(unsafe.Add(a, _consts[16]))
	Ma = 254
	*(*uint8)(unsafe.Add(a, uint32(L4+int32(uint32(bt)>>4)))) = uint8(Ma)
	if eW == L0 {
		cB = bt
		goto ai
	}
	Mb = 0
	Mc = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Mc+bt, Mb, eW)
	cB = bt
	goto ai
nw:
	Md = Fn1760(m, eW, 0)
	a = m.M
	cB = Md
	goto ai
l4:
	iN = cB
	goto l5
cl:
	Mj = Fn1747(m, dw)
	a = m.M
	tf = Mj
	goto l9
l7:
	dw = base.F64_convert_i32_s(iO)
	goto l8
mb:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[55]))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(tg<<1)+uint32(_consts[13]))))
	iP = tg * 12
	bu = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[14])))
	Ml = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[15])))
	if uint32(Ml) <= uint32(bu) {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[14]))) = bu + eX
	Mm = 0
	Mn = *(*int32)(unsafe.Add(a, _consts[16]))
	Mo = 254
	*(*uint8)(unsafe.Add(a, uint32(Mn+int32(uint32(bu)>>4)))) = uint8(Mo)
	if eX == Mm {
		cC = bu
		goto aj
	}
	Mp = 0
	Mq = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Mq+bu, Mp, eX)
	cC = bu
	goto aj
nx:
	Mr = Fn1760(m, eX, 0)
	a = m.M
	cC = Mr
	goto aj
mc:
	iQ = cC
	goto md
cn:
	Mw = Fn1747(m, dx)
	a = m.M
	tn = Mw
	goto mh
mf:
	dx = base.F64_convert_i32_s(iR)
	goto mg
mj:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[55]))))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(to<<1)+uint32(_consts[13]))))
	iS = to * 12
	bv = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[14])))
	My = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[15])))
	if uint32(My) <= uint32(bv) {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[14]))) = bv + eY
	Mz = 0
	MA = *(*int32)(unsafe.Add(a, _consts[16]))
	MB = 254
	*(*uint8)(unsafe.Add(a, uint32(MA+int32(uint32(bv)>>4)))) = uint8(MB)
	if eY == Mz {
		cD = bv
		goto ak
	}
	MC = 0
	MD = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, MD+bv, MC, eY)
	cD = bv
	goto ak
ny:
	ME = Fn1760(m, eY, 0)
	a = m.M
	cD = ME
	goto ak
mk:
	iT = cD
	goto ml
cp:
	MK = Fn1747(m, dy)
	a = m.M
	tv = MK
	goto mp
mn:
	dy = base.F64_convert_i32_s(iU)
	goto mo
mr:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[55]))))
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(tw<<1)+uint32(_consts[13]))))
	iV = tw * 12
	bw = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[14])))
	MM = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[15])))
	if uint32(MM) <= uint32(bw) {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[14]))) = bw + eZ
	MN = 0
	MO = *(*int32)(unsafe.Add(a, _consts[16]))
	MP = 254
	*(*uint8)(unsafe.Add(a, uint32(MO+int32(uint32(bw)>>4)))) = uint8(MP)
	if eZ == MN {
		cE = bw
		goto al
	}
	MQ = 0
	MR = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, MR+bw, MQ, eZ)
	cE = bw
	goto al
nz:
	MS = Fn1760(m, eZ, 0)
	a = m.M
	cE = MS
	goto al
ms:
	iW = cE
	goto mt
cr:
	MX = Fn1747(m, dz)
	a = m.M
	tE = MX
	goto mx
mv:
	dz = base.F64_convert_i32_s(iX)
	goto mw
mz:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[55]))))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(tF<<1)+uint32(_consts[13]))))
	iY = tF * 12
	bx = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[14])))
	MZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[15])))
	if uint32(MZ) <= uint32(bx) {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[14]))) = bx + e0
	M0 = 0
	M1 = *(*int32)(unsafe.Add(a, _consts[16]))
	M2 = 254
	*(*uint8)(unsafe.Add(a, uint32(M1+int32(uint32(bx)>>4)))) = uint8(M2)
	if e0 == M0 {
		cF = bx
		goto am
	}
	M3 = 0
	M4 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, M4+bx, M3, e0)
	cF = bx
	goto am
nA:
	M5 = Fn1760(m, e0, 0)
	a = m.M
	cF = M5
	goto am
mA:
	iZ = cF
	goto mB
mC:
	tL = o
	goto mD
ct:
	Nb = Fn1747(m, dA)
	a = m.M
	tP = Nb
	goto mH
mF:
	dA = base.F64_convert_i32_s(i0)
	goto mG
mJ:
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[55]))))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(tQ<<1)+uint32(_consts[13]))))
	i1 = tQ * 12
	by = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[14])))
	Nd = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[15])))
	if uint32(Nd) <= uint32(by) {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[14]))) = by + e2
	Ne = 0
	Nf = *(*int32)(unsafe.Add(a, _consts[16]))
	Ng = 254
	*(*uint8)(unsafe.Add(a, uint32(Nf+int32(uint32(by)>>4)))) = uint8(Ng)
	if e2 == Ne {
		cG = by
		goto an
	}
	Nh = 0
	Ni = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, Ni+by, Nh, e2)
	cG = by
	goto an
nB:
	Nj = Fn1760(m, e2, 0)
	a = m.M
	cG = Nj
	goto an
mK:
	i2 = cG
	goto mL
nu:
	t2 = l
	goto nv
mO:
	t7 = -1
	goto mP
cv:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = je
	NF = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(NF)
	fl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fl
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Ox
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Oz
	Fn794(m, b+832, b+64, b+48, b+32)
	a = m.M
	NG = m.ExcPending
	if NG != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, aX, cC, cD, hr, hs, ht, I, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, cE, hH, hI, cF, hJ, hK, hL, hM, hN, hO, hP int64
	var cG, cH, hQ, hR, cI, cJ, hS, hT, hU, hV, hW, hX, cK, hY, cL, cM int64
	var hZ, h0, cN, cO, h1, h2, cP, h3, h4, aY, cQ, h5, cR, cS, h6, h7 int64
	var cT, cU, h8, h9, aZ, ia, ib, ic, a0, cV, id, cW, cX, ie, ig, a1 int64
	var cY, cZ, ih, ii, c0, c1, c2, ij, ik, c3, c4, il, im, a2, c5, c6 int64
	var in, io, a3, ip, iq, ir, a4, c7, is, c8, c9, it, iu, ag, da, db int64
	var iv, iw, ah, a5, dc, dd, ix, iy, ai, de, df, iz, iA, aj, a6, iB int64
	var iC, iD, iE, dg, dh, iF, iG, a7, iH, iI, a8, iJ, iK, a9, di, dj int64
	var iL, iM, iN, u, dk, iO, iP, dl, iQ, iR, dm, dn, iS, iT, do, dp int64
	var dq, dr, iU, iV, ds, dt, iW, iX, du, dv, dw, dx, iY, iZ, dy, dz int64
	var dA, dB, i0, i1, dC, dD, dE, dF, i2, i3, dG, dH, j, dI, i4, i5 int64
	var ba, dJ, i6, i7, bb, dK, i8, i9, bc, ja, jb, bd, jc, jd, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, p, jp, dL, jq, jr, js, jt int64
	var dM, dN, ju, jv, dO, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, jL, jM, q, jN, dP, jO, jP, jQ, jR, dQ, dR, jS int64
	var jT, dS, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, dT int64
	var j7, j8, j9, ka, kb, kc, kd int64
	var ke, b, y, J, be, kf, dU, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var kp, K, kq, dV, dW, kr, ks, d, kt, ku, bf, kv, kw, kx, ak, bg int32
	var ky, kz, bh, kA, kB, kC, al, bi, kD, kE, kF, kG, bj, kH, kI, kJ int32
	var am, bk, kK, kL, kM, kN, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, kO, eh, bl, kP, kQ, kR int32
	var an, bm, kS, kT, kU, ao, bn, bo, kV, kW, kX, ap, bp, kY, kZ, k0 int32
	var k1, k2, k3, k4, k5, L, bq, k6, k7, k8, aq, n, br, k9, la, lb int32
	var ar, o, bs, lc, ld, le, as, v, bt, lf, lg, lh, at, bu, li, ei int32
	var bv, ej, z, au, bw, ek, el, em, en, bx, eo, N, by, ep, eq, er int32
	var es, av, bz, O, et, eu, ev, bA, bB, ew, ex, ey, ez, eA, lj, lk int32
	var ll, lm, ln, lo, e, bC, lp, lq, lr, ls, lt, eB, bD, eC, A, bE int32
	var eD, eE, eF, eG, bF, eH, P, bG, eI, eJ, eK, eL, aw, bH, Q, eM int32
	var eN, eO, bI, bJ, eP, eQ, eR, eS, eT, bK, ax, eU, eV, lu, eW, ay int32
	var bL, lv, eX, bM, eY, eZ, R, e0, e1, w, e2, B, az, lw, bN, C int32
	var e3, e4, e5, e6, aA, e7, lx, ly, e8, e9, S, bO, lz, fa, lA, fb int32
	var fc, lB, fd, aB, lC, bP, bQ, aC, fe, ff, lD, aD, bR, aE, lE, fg int32
	var T, fh, fi, lF, fj, fk, lG, fl, bS, lH, lI, bT, fm, fn, fo, U int32
	var lJ, fp, fq, lK, lL, bU, fr, fs, bV, bW, lM, ft, lN, V, lO, fu int32
	var fv, lP, lQ, bX, D, lR, fw, lS, lT, aF, fx, lU, lV, fy, fz, fA int32
	var fB, fC, aG, lW, bY, bZ, lX, fD, fE, lY, fF, fG, lZ, fH, fI, l4 int32
	var fJ, fK, fL, l5, l6, W, l7, X, aH, b0, b1, b2, fM, fN, l8, l9 int32
	var b3, fO, b4, ma, mb, mc, md, b5, aI, fP, fQ, me, fR, aJ, b6, mf int32
	var fS, b7, fT, fU, Y, fV, fW, x, fX, f, E, aK, mg, b8, Z, fY int32
	var fZ, f0, f1, aL, f2, mh, mi, f3, f4, aa, b9, mj, f5, mk, f6, f7 int32
	var ml, f8, aM, mm, ca, cb, aN, f9, ga, mn, aO, cc, aP, mo, gb, ab int32
	var gc, gd, mp, ge, gf, mq, gg, cd, mr, ms, gh, ce, gi, gj, ac, gk int32
	var mt, mu, cf, cg, ch, mv, gl, mw, F, mx, gm, gn, my, mz, mA, aQ int32
	var ci, mB, mC, gp, gq, gr, gs, gt, aR, mD, cj, ck, mE, gu, gv, mF int32
	var aS, gw, mG, gx, gy, mH, gz, cl, gA, cm, cn, mI, mJ, mK, mL, mM int32
	var ad, mN, gB, co, gC, mO, gD, mP, mQ, aT, gE, aU, mR, mS int32
	var mT, mU, cp, mV, aV, mW, mX, gF, gG, cq, gH, gI, gJ, gK, gL, cr float64
	var gM, gN, gO, gP, gQ, gR, cs, gS, k, gT, l, gU, gV, gW, gX, ct float64
	var gY, h, mY, i, mZ, aW, gZ, g0, g1, g2, cu, g3, g4, g5, cv, g6 float64
	var g7, g8, cw, m0, r, g9, g, ha, hb, hc, hd, cx, he, hf, hg, hh float64
	var cy, hi, hj, hk, hl, cz, hm, hn, ho, cA, m1, m2, m3, hp, s, m4 float64
	var ae, G, m5, hq, t, m6, af, H, m7, m8, m9, na, cB float64
	c = 0
	ke = m.G0
	b = ke - 2160
	m.G0 = b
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
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y&-129 == 67 {
		goto o
	}
	if y < 6 {
		goto o
	}
	mT = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(mT)
	if base.B2i32(y == 7)&base.B2i32(J == 0) != 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be&-129 == 67 {
		goto p
	}
	if be < 6 {
		goto p
	}
	mU = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(be == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mU) == 0) != 0 {
		goto p
	}
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aX) != 7 {
		aV = cp
		I = aX
		goto E
	}
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		aV = cp
		I = aX
		goto E
	}
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cC
	cD = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cD
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cC
	Fn795(m, b+2128, b+1568, b+1552)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	mV = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	aV = mV
	I = ht
E:
	dU = base.I32_wrap_i64(I)
	if dU != 5 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aV
F:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hz
	if y != 33 {
		goto am
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hF
	Fn729(m, b+2144, b+32, b+16, b)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	mW = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(mW, float64(0)) != 0 {
		goto d
	}
	Fn1758(m, 42, 48624)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn1758(m, 42, 6752)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	kc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kd
	m.G0 = b + 2160
	return
q:
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	fX = base.I32_trunc_sat_f64_u(hq)
	if fX == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	t = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	E = f + fX
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if aK != 0 {
		goto ao
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jN
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hq
	mg = *(*int32)(unsafe.Add(a, uint32(E)))
	b8 = mg * 20
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fY = b8 + Z
	if base.I32_wrap_i64(q) != 5 {
		goto ap
	}
	if b8 < 1 {
		goto c
	}
	fZ = base.I32_trunc_sat_f64_u(t)
	f0 = 2147483647
	if uint32(fZ) < uint32(f0) {
		goto aq
	}
	f1 = f0
ar:
	aL = Z
as:
	f2 = f + aL
	mh = *(*int32)(unsafe.Add(a, uint32(f2+4)))
	if mh != f1 {
		goto at
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(f2+18))))
	if mi&255 == 5 {
		F = aL
		goto g
	}
at:
	f3 = aL + 20
	if f3 < fY {
		aL = f3
		goto as
	}
c:
	gA = *(*int32)(unsafe.Add(a, _consts[10]))
	m7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cm = base.I32_trunc_sat_f64_u(m7)
	cn = gA + cm
	mI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(mI) <= uint32(d) {
		goto G
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if uint32(mJ) <= uint32(d) {
		goto G
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	jW = *(*int64)(unsafe.Add(a, uint32(gA+mK+d<<3)))
	if jW != 0 {
		aT = cm
		goto r
	}
G:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jY
	Fn709(m, b+2144, b+272)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(m8, float64(0)) != 0 {
		aT = cm
		goto r
	}
	Fn1758(m, 42, 6784)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fV = (int32(uint32(Y)>>15) ^ Y) * -2048144777
	fW = (int32(uint32(fV)>>13) ^ fV) * -1028477379
	x = int32(uint32(fW)>>16) ^ fW
	goto q
au:
	b5 = z + bw
	if bw < 4 {
		aJ = z
		b6 = 374761393
		goto av
	}
	aI = z
	fP = 374761393
aw:
	fQ = aI + 4
	me = *(*int32)(unsafe.Add(a, uint32(au+4+aI)))
	fR = base.I32_rotl(me*-1028477379+fP, int32(17)) * 668265263
	if aI+8 <= b5 {
		aI = fQ
		fP = fR
		goto aw
	}
	aJ = fQ
	b6 = fR
av:
	if b5 == aJ {
		b7 = b6
		goto ax
	}
	mf = *(*int32)(unsafe.Add(a, uint32(au+aJ)+4))
	fS = -1
	b7 = base.I32_rotl(mf&int32(int64(fS<<(uint((b5-aJ)<<3)%32))^int64(fS))*-1028477379+b6, int32(17)) * 668265263
ax:
	fT = (int32(uint32(b7)>>15) ^ b7) * -2048144777
	fU = (int32(uint32(fT)>>13) ^ fT) * -1028477379
	x = int32(uint32(fU)>>16) ^ fU
	goto q
b:
	Fn1758(m, 42, 6784)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.F64_eq(g, float64(0)) != 0 {
		goto ay
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jF
	Fn649(m, b+2144, b+144, b+128, b+112, b+96, v)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
az:
	if d == -1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	m5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = base.I32_trunc_sat_f64_u(m5)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(W)
	l7 = *(*int32)(unsafe.Add(a, _consts[10]))
	jM = int64(*(*uint32)(unsafe.Add(a, uint32(l7+W))))
	if base.I64_extend_i32_s(d) < jM {
		goto aA
	}
	X = d + 1
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	b0 = aH + W
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(b1) <= uint32(X) {
		b3 = aH
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if uint32(b2) <= uint32(X) {
		b3 = aH
		goto H
	}
	if uint32(b1) < uint32(b2) {
		goto aB
	}
	fM = b2
aC:
	fN = (fM - X) << 3
	if fN == 0 {
		goto aD
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	base.MemoryFill(m, aH+l8+X<<3, int32(0), fN)
aD:
	l9 = *(*int32)(unsafe.Add(a, _consts[10]))
	b3 = l9
H:
	*(*int32)(unsafe.Add(a, uint32(b3+W))) = X
aA:
	fO = *(*int32)(unsafe.Add(a, _consts[10]))
	b4 = fO + W
	ma = *(*int32)(unsafe.Add(a, uint32(b4)))
	if uint32(ma) <= uint32(d) {
		goto I
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if uint32(mb) <= uint32(d) {
		goto I
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	*(*int64)(unsafe.Add(a, uint32(fO+mc+d<<3))) = 0
I:
	goto d
J:
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	bC = e + J
	lp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if uint32(lp) <= uint32(d) {
		goto K
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if uint32(lq) <= uint32(d) {
		goto K
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ji = *(*int64)(unsafe.Add(a, uint32(e+lr+d<<3)))
	if ji != 0 {
		goto f
	}
K:
	jj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jk
	Fn709(m, b+2144, b+576)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(m2, float64(0)) != 0 {
		goto f
	}
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jm
	Fn797(m, b+2064, b+560)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jo
	eB = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if eB == 5 {
		w = 0
		goto L
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bD = base.I32_trunc_sat_f64_u(m3)
	eC = 2147483647
	if uint32(bD) < uint32(eC) {
		goto aE
	}
	A = eC
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(e+bD)))
	if eB != 67 {
		goto aG
	}
	eD = 1
	eE = bE << (uint(eD) % 32)
	if eD <= eE {
		goto aH
	}
	R = 374761393
s:
	e0 = (int32(uint32(R)>>15) ^ R) * -2048144777
	e1 = (int32(uint32(e0)>>13) ^ e0) * -1028477379
	w = int32(uint32(e1)>>16) ^ e1
L:
	hp = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	e2 = base.I32_trunc_sat_f64_u(hp)
	if e2 == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	s = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	B = e + e2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if az != 0 {
		goto aI
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jp
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hp
	lw = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = lw * 20
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e3 = bN + C
	if base.I32_wrap_i64(p) != 5 {
		goto aJ
	}
	if bN < 1 {
		goto b
	}
	e4 = base.I32_trunc_sat_f64_u(s)
	e5 = 2147483647
	if uint32(e4) < uint32(e5) {
		goto aK
	}
	e6 = e5
aL:
	aA = C
aM:
	e7 = e + aA
	lx = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	if lx != e6 {
		goto aN
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(e7+18))))
	if ly&255 == 5 {
		D = aA
		goto h
	}
aN:
	e8 = aA + 20
	if e8 < e3 {
		aA = e8
		goto aM
	}
	goto b
o:
	Fn1758(m, 42, 6360)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1758(m, 42, 6392)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = aV
	if dU&-129 == 67 {
		hu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hu
		hv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hv
		goto F
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hx
	Fn694(m, b+2128, b+1536)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto F
am:
	if 11 < uint32(y+-80) {
		goto aO
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if hG&4294967167 == 67 {
		goto aP
	}
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cE
aQ:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cF
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hJ
	if base.I32_wrap_i64(cF) == 1 {
		goto aR
	}
	d = -1
i:
	cL = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cL
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cM
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cM
	Fn616(m, b+2144, b+1408, b+1392)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	cq = float64(0)
	gH = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(gH, cq) != 0 {
		gM = cq
		goto aS
	}
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cN
	cO = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cO
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cN
	Fn807(m, b+2048, b+1376, b+1360, -2091850227)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(cP+-1) {
		goto aT
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gJ = float64(0)
	bg = base.F64_gt(gI, gJ) | base.F64_lt(gI, gJ)
M:
	gM = base.F64_convert_i32_s(bg)
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gM
	cQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cQ
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = h5
	cR = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cR
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cS
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cS
	Fn616(m, b+2144, b+1328, b+1312)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(gN, float64(0)) != 0 {
		gS = cq
		goto aU
	}
	cT = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cT
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cU
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cU
	Fn807(m, b+2144, b+1296, b+1280, 378559351)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aZ
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ia
	if 1 < uint64(aZ+-1) {
		goto aV
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gP = float64(0)
	bi = base.F64_gt(gO, gP) | base.F64_lt(gO, gP)
N:
	gS = base.F64_convert_i32_s(bi)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gS
	cV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cV
	id = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = id
	cW = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cX
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cX
	Fn616(m, b+2144, b+1248, b+1232)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	k = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(k, float64(0)) != 0 {
		goto aW
	}
	cY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cY
	cZ = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cZ
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ih
	Fn807(m, b+2144, b+1216, b+1200, 344506837)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c0
aX:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ik
	c3 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c3
	c4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c4
	il = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c4
	Fn616(m, b+2144, b+1184, b+1168)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	gT = float64(0)
	l = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(l, gT) != 0 {
		gY = gT
		goto aY
	}
	c5 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c5
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c6
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c6
	Fn807(m, b+2144, b+1152, b+1136, 1217607948)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a3
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ip
	if 1 < uint64(a3+-1) {
		goto aZ
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gV = float64(0)
	bk = base.F64_gt(gU, gV) | base.F64_lt(gU, gV)
O:
	gY = base.F64_convert_i32_s(bk)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gY
	c7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c7
	is = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = is
	c8 = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c8
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c9
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c9
	Fn616(m, b+2144, b+1104, b+1088)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(h, float64(0)) != 0 {
		goto a0
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ag
P:
	dc = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dc
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dd
	ix = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dd
	Fn616(m, b+2144, b+1040, b+1024)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(i, float64(0)) != 0 {
		goto a1
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ai
Q:
	dX = base.F64_gt(h, float64(-2.147483649e+09)) & base.F64_lt(h, float64(2.147483648e+09))
	if dX != 1 {
		goto a2
	}
	d0 = base.I32_trunc_sat_f64_s(h)
a3:
	d1 = base.F64_gt(i, float64(-2.147483649e+09)) & base.F64_lt(i, float64(2.147483648e+09))
	if d1 != 1 {
		goto a4
	}
	d4 = base.I32_trunc_sat_f64_s(i)
a5:
	if d4|d0 == 0 {
		goto a6
	}
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto R
	}
	d7 = base.I32_trunc_sat_f64_s(k)
a7:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto S
	}
	ea = base.I32_trunc_sat_f64_s(l)
a8:
	if ea|d7 != 0 {
		goto a9
	}
a6:
	if dX == 0 {
		goto ba
	}
	ed = base.I32_trunc_sat_f64_s(h)
bb:
	if d1 == 0 {
		goto bc
	}
	eg = base.I32_trunc_sat_f64_s(i)
bd:
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iE
	Fn809(m, b+1936, b+976, b+960)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	eh = eg | ed
	aW = base.F64_convert_i32_s(eh)
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(dg+-1) {
		goto be
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	g0 = float64(0)
	if base.F64_gt(gZ, g0)|base.F64_lt(gZ, g0) == 1 {
		goto T
	}
	j = 2
	g = aW
e:
	L = base.F64_ne(g, float64(0))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(dI+-1) {
		goto bf
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	hb = float64(0)
	if base.F64_gt(ha, hb)|base.F64_lt(ha, hb) != 1 {
		n = L
		goto l
	}
	n = L | 2
l:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(dJ+-1) {
		goto bg
	}
	he = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	hf = float64(0)
	if base.F64_gt(he, hf)|base.F64_lt(he, hf) != 1 {
		o = n
		goto m
	}
	o = n | 4
m:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(dK+-1) {
		goto bh
	}
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	hj = float64(0)
	if base.F64_gt(hi, hj)|base.F64_lt(hi, hj) != 1 {
		v = o
		goto n
	}
	v = o | 8
n:
	if d == -1 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = j
	if 1 < uint64(j+-1) {
		goto bi
	}
	hm = float64(0)
	bu = base.F64_gt(g, hm) | base.F64_lt(g, hm) ^ 1
U:
	if v != 14 {
		goto J
	}
	if bu == 0 {
		goto J
	}
	jc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jd
	Fn797(m, b+1920, b+432)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jh
	ei = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if ei == 5 {
		x = 0
		goto q
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bv = base.I32_trunc_sat_f64_u(m1)
	ej = 2147483647
	if uint32(bv) < uint32(ej) {
		goto bj
	}
	z = ej
bk:
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	bw = *(*int32)(unsafe.Add(a, uint32(au+bv)))
	if ei != 67 {
		goto au
	}
	ek = 1
	el = bw << (uint(ek) % 32)
	if ek <= el {
		goto bl
	}
	Y = 374761393
	goto k
bm:
	Fn1758(m, 42, 6552)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if y == 72 {
		goto bn
	}
	d = -1
	goto i
aP:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hI
	Fn1071(m, b+2144, b+1424)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto aQ
aR:
	hK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hP
	Fn622(m, b+2144, b+80, b+64, b+48)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	mX = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(mX, float64(0)) != 0 {
		goto d
	}
	Fn1758(m, 42, 6424)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if base.I32_wrap_i64(cG) != 195 {
		goto t
	}
	gF = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = gF
	km = *(*int32)(unsafe.Add(a, _consts[10]))
	kn = *(*int32)(unsafe.Add(a, uint32(km+base.I32_trunc_sat_f64_u(gF))))
	if kn != 6 {
		goto t
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cH
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hR
	cI = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cH
	ko = Fn1850(m, b+1520, b+1504)
	a = m.M
	if ko == 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(J)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cJ
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hU
	Fn1038(m, b+2144, b+1488, b+1472)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto d
t:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hW
	K = Fn609(m, b+1456)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if K == -1 {
		d = -1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	gG = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gG
	dV = *(*int32)(unsafe.Add(a, _consts[10]))
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(dV+J))))
	if !(hX <= base.I64_extend_i32_s(K)) {
		d = K
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = gG
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cK
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hY
	dW = Fn1039(m, b+1440)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if dW == 0 {
		d = K
		goto i
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(dV+dW)+16)))
	if ks&8 == 0 {
		goto bm
	}
	d = K
	goto i
aT:
	if base.B2i32(cP == 0) != 0 {
		bg = 0
		goto M
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h4
	bf = b + 1344
	aY = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	if aY != 1 {
		goto bo
	}
	gK = *(*float64)(unsafe.Add(a, uint32(bf)))
	gL = float64(0)
	ak = base.F64_gt(gK, gL) | base.F64_lt(gK, gL)
u:
	bg = ak
	goto M
bo:
	cr = *(*float64)(unsafe.Add(a, uint32(bf)))
	if aY&-129 == 67 {
		kv = 0
		kw = *(*int32)(unsafe.Add(a, _consts[10]))
		kx = *(*int32)(unsafe.Add(a, uint32(kw+base.I32_trunc_sat_f64_u(cr))))
		ak = base.B2i32(kx != kv)
		goto u
	}
	if aY == 4 {
		ak = base.F64_ne(cr, float64(0))
		goto u
	}
	ak = base.B2i32(base.I32_trunc_sat_f64_u(cr) != 0)
	goto u
aV:
	if base.B2i32(aZ == 0) != 0 {
		bi = 0
		goto N
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ic
	bh = b + 1264
	a0 = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	if a0 != 1 {
		goto bp
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(bh)))
	gR = float64(0)
	al = base.F64_gt(gQ, gR) | base.F64_lt(gQ, gR)
v:
	bi = al
	goto N
bp:
	cs = *(*float64)(unsafe.Add(a, uint32(bh)))
	if a0&-129 == 67 {
		kA = 0
		kB = *(*int32)(unsafe.Add(a, _consts[10]))
		kC = *(*int32)(unsafe.Add(a, uint32(kB+base.I32_trunc_sat_f64_u(cs))))
		al = base.B2i32(kC != kA)
		goto v
	}
	if a0 == 4 {
		al = base.F64_ne(cs, float64(0))
		goto v
	}
	al = base.B2i32(base.I32_trunc_sat_f64_u(cs) != 0)
	goto v
aW:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c2
	goto aX
aZ:
	if base.B2i32(a3 == 0) != 0 {
		bk = 0
		goto O
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ir
	bj = b + 1120
	a4 = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	if a4 != 1 {
		goto bq
	}
	gW = *(*float64)(unsafe.Add(a, uint32(bj)))
	gX = float64(0)
	am = base.F64_gt(gW, gX) | base.F64_lt(gW, gX)
w:
	bk = am
	goto O
bq:
	ct = *(*float64)(unsafe.Add(a, uint32(bj)))
	if a4&-129 == 67 {
		kH = 0
		kI = *(*int32)(unsafe.Add(a, _consts[10]))
		kJ = *(*int32)(unsafe.Add(a, uint32(kI+base.I32_trunc_sat_f64_u(ct))))
		am = base.B2i32(kJ != kH)
		goto w
	}
	if a4 == 4 {
		am = base.F64_ne(ct, float64(0))
		goto w
	}
	am = base.B2i32(base.I32_trunc_sat_f64_u(ct) != 0)
	goto w
V:
	Fn1758(m, 42, 6608)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = da
	db = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = db
	iv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iv
	Fn807(m, b+2144, b+1072, b+1056, -1892672149)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ah
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a5
	switch base.I32_wrap_i64(ah) {
	case 0:
	default:
		goto V
	case 6:
		goto P
	}
	mY = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(mY) != 0 {
		goto V
	}
	goto P
W:
	Fn1758(m, 42, 6640)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = de
	df = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = df
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iz
	Fn807(m, b+2144, b+1008, b+992, 1512546099)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aj
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a6
	switch base.I32_wrap_i64(aj) {
	case 0:
	default:
		goto W
	case 6:
		goto Q
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(mZ) != 0 {
		goto W
	}
	goto Q
a2:
	if base.F64_lt(h, float64(0)) != 0 {
		goto br
	}
	dY = 2147483647
bs:
	if base.F64_ne(h, h) != 0 {
		goto bt
	}
	dZ = dY
bu:
	d0 = dZ
	goto a3
br:
	dY = -2147483648
	goto bs
bt:
	dZ = 0
	goto bu
a4:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bv
	}
	d2 = 2147483647
bw:
	if base.F64_ne(i, i) != 0 {
		goto bx
	}
	d3 = d2
by:
	d4 = d3
	goto a5
bv:
	d2 = -2147483648
	goto bw
bx:
	d3 = 0
	goto by
a9:
	Fn1758(m, 42, 6672)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if base.F64_lt(k, float64(0)) != 0 {
		goto bz
	}
	d5 = 2147483647
bA:
	if base.F64_ne(k, k) != 0 {
		goto bB
	}
	d6 = d5
bC:
	d7 = d6
	goto a7
bz:
	d5 = -2147483648
	goto bA
bB:
	d6 = 0
	goto bC
S:
	if base.F64_lt(l, float64(0)) != 0 {
		goto bD
	}
	d8 = 2147483647
bE:
	if base.F64_ne(l, l) != 0 {
		goto bF
	}
	d9 = d8
bG:
	ea = d9
	goto a8
bD:
	d8 = -2147483648
	goto bE
bF:
	d9 = 0
	goto bG
ba:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bH
	}
	eb = 2147483647
bI:
	if base.F64_ne(h, h) != 0 {
		goto bJ
	}
	ec = eb
bK:
	ed = ec
	goto bb
bH:
	eb = -2147483648
	goto bI
bJ:
	ec = 0
	goto bK
bc:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bL
	}
	ee = 2147483647
bM:
	if base.F64_ne(i, i) != 0 {
		goto bN
	}
	ef = ee
bO:
	eg = ef
	goto bd
bL:
	ee = -2147483648
	goto bM
bN:
	ef = 0
	goto bO
T:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a1
	if 1 < uint64(a1+-1) {
		goto bP
	}
	g3 = float64(0)
	bn = base.F64_gt(k, g3) | base.F64_lt(k, g3) ^ 1
X:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a2
	if 1 < uint64(a2+-1) {
		goto bQ
	}
	g6 = float64(0)
	bp = base.F64_gt(l, g6) | base.F64_lt(l, g6) ^ 1
Y:
	if base.B2i32(eh == 0)&bn&bp != 1 {
		u = 2
		r = aW
		goto bR
	}
	di = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = di
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dj
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dj
	Fn616(m, b+2144, b+896, b+880)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	u = iN
	r = m0
bR:
	if base.F64_ne(gN, float64(0)) != 0 {
		goto bS
	}
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dk
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iP
	dl = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dk
	Fn807(m, b+2064, b+864, b+848, 378559351)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iR
bS:
	if base.F64_ne(gH, float64(0)) != 0 {
		goto bT
	}
	dm = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dm
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dn
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dn
	Fn807(m, b+2144, b+832, b+816, -2091850227)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = do
bT:
	dq = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dq
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dr
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dr
	Fn616(m, b+2144, b+800, b+784)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(r, float64(0)) != 0 {
		goto bU
	}
	if base.F64_eq(g9, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto bV
	}
	ds = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ds
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dt
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dt
	Fn807(m, b+2144, b+704, b+688, -1892672149)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = du
bV:
	if base.F64_ne(i, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	dw = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dx
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dx
	Fn807(m, b+2144, b+672, b+656, 1512546099)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dy
	j = u
	g = r
	goto e
be:
	dh = 2
	if dg == 0 {
		j = dh
		g = aW
		goto e
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iG
	bl = b + 944
	a7 = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	if a7 != 1 {
		goto bW
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(bl)))
	g2 = float64(0)
	an = base.F64_gt(g1, g2) | base.F64_lt(g1, g2)
x:
	if an == 0 {
		j = dh
		g = aW
		goto e
	}
	goto T
bW:
	cu = *(*float64)(unsafe.Add(a, uint32(bl)))
	if a7&-129 == 67 {
		kP = 0
		kQ = *(*int32)(unsafe.Add(a, _consts[10]))
		kR = *(*int32)(unsafe.Add(a, uint32(kQ+base.I32_trunc_sat_f64_u(cu))))
		an = base.B2i32(kR != kP)
		goto x
	}
	if a7 == 4 {
		an = base.F64_ne(cu, float64(0))
		goto x
	}
	an = base.B2i32(base.I32_trunc_sat_f64_u(cu) != 0)
	goto x
bP:
	if base.B2i32(a1 == 0) != 0 {
		bn = 1
		goto X
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iI
	bm = b + 928
	a8 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	if a8 != 1 {
		goto bX
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(bm)))
	g5 = float64(0)
	ao = base.F64_gt(g4, g5) | base.F64_lt(g4, g5)
y:
	bn = base.B2i32(ao == 0)
	goto X
bX:
	cv = *(*float64)(unsafe.Add(a, uint32(bm)))
	if a8&-129 == 67 {
		kS = 0
		kT = *(*int32)(unsafe.Add(a, _consts[10]))
		kU = *(*int32)(unsafe.Add(a, uint32(kT+base.I32_trunc_sat_f64_u(cv))))
		ao = base.B2i32(kU != kS)
		goto y
	}
	if a8 == 4 {
		ao = base.F64_ne(cv, float64(0))
		goto y
	}
	ao = base.B2i32(base.I32_trunc_sat_f64_u(cv) != 0)
	goto y
bQ:
	if base.B2i32(a2 == 0) != 0 {
		bp = 1
		goto Y
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iK
	bo = b + 912
	a9 = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if a9 != 1 {
		goto bY
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(bo)))
	g8 = float64(0)
	ap = base.F64_gt(g7, g8) | base.F64_lt(g7, g8)
z:
	bp = base.B2i32(ap == 0)
	goto Y
bY:
	cw = *(*float64)(unsafe.Add(a, uint32(bo)))
	if a9&-129 == 67 {
		kV = 0
		kW = *(*int32)(unsafe.Add(a, _consts[10]))
		kX = *(*int32)(unsafe.Add(a, uint32(kW+base.I32_trunc_sat_f64_u(cw))))
		ap = base.B2i32(kX != kV)
		goto z
	}
	if a9 == 4 {
		ap = base.F64_ne(cw, float64(0))
		goto z
	}
	ap = base.B2i32(base.I32_trunc_sat_f64_u(cw) != 0)
	goto z
bU:
	if base.F64_ne(g9, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto bZ
	}
	dA = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dA
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dB
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dB
	Fn807(m, b+2144, b+768, b+752, 344506837)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dC
bZ:
	if base.F64_ne(l, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	dE = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dE
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dF
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dF
	Fn807(m, b+2144, b+736, b+720, 1217607948)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dG
	j = u
	g = r
	goto e
bf:
	if dI == 0 {
		n = L
		goto l
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i5
	bq = b + 640
	ba = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	if ba != 1 {
		goto b0
	}
	hc = *(*float64)(unsafe.Add(a, uint32(bq)))
	hd = float64(0)
	aq = base.F64_gt(hc, hd) | base.F64_lt(hc, hd)
A:
	if aq == 0 {
		n = L
		goto l
	}
	n = L | 2
	goto l
b0:
	cx = *(*float64)(unsafe.Add(a, uint32(bq)))
	if ba&-129 == 67 {
		k6 = 0
		k7 = *(*int32)(unsafe.Add(a, _consts[10]))
		k8 = *(*int32)(unsafe.Add(a, uint32(k7+base.I32_trunc_sat_f64_u(cx))))
		aq = base.B2i32(k8 != k6)
		goto A
	}
	if ba == 4 {
		aq = base.F64_ne(cx, float64(0))
		goto A
	}
	aq = base.B2i32(base.I32_trunc_sat_f64_u(cx) != 0)
	goto A
bg:
	if dJ == 0 {
		o = n
		goto m
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i7
	br = b + 624
	bb = *(*int64)(unsafe.Add(a, uint32(br)+8))
	if bb != 1 {
		goto b1
	}
	hg = *(*float64)(unsafe.Add(a, uint32(br)))
	hh = float64(0)
	ar = base.F64_gt(hg, hh) | base.F64_lt(hg, hh)
B:
	if ar == 0 {
		o = n
		goto m
	}
	o = n | 4
	goto m
b1:
	cy = *(*float64)(unsafe.Add(a, uint32(br)))
	if bb&-129 == 67 {
		k9 = 0
		la = *(*int32)(unsafe.Add(a, _consts[10]))
		lb = *(*int32)(unsafe.Add(a, uint32(la+base.I32_trunc_sat_f64_u(cy))))
		ar = base.B2i32(lb != k9)
		goto B
	}
	if bb == 4 {
		ar = base.F64_ne(cy, float64(0))
		goto B
	}
	ar = base.B2i32(base.I32_trunc_sat_f64_u(cy) != 0)
	goto B
bh:
	if dK == 0 {
		v = o
		goto n
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i9
	bs = b + 608
	bc = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	if bc != 1 {
		goto b2
	}
	hk = *(*float64)(unsafe.Add(a, uint32(bs)))
	hl = float64(0)
	as = base.F64_gt(hk, hl) | base.F64_lt(hk, hl)
C:
	if as == 0 {
		v = o
		goto n
	}
	v = o | 8
	goto n
b2:
	cz = *(*float64)(unsafe.Add(a, uint32(bs)))
	if bc&-129 == 67 {
		lc = 0
		ld = *(*int32)(unsafe.Add(a, _consts[10]))
		le = *(*int32)(unsafe.Add(a, uint32(ld+base.I32_trunc_sat_f64_u(cz))))
		as = base.B2i32(le != lc)
		goto C
	}
	if bc == 4 {
		as = base.F64_ne(cz, float64(0))
		goto C
	}
	as = base.B2i32(base.I32_trunc_sat_f64_u(cz) != 0)
	goto C
bi:
	if base.B2i32(j == 0) != 0 {
		bu = 1
		goto U
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jb
	bt = b + 592
	bd = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	if bd != 1 {
		goto b3
	}
	hn = *(*float64)(unsafe.Add(a, uint32(bt)))
	ho = float64(0)
	at = base.F64_gt(hn, ho) | base.F64_lt(hn, ho)
D:
	bu = base.B2i32(at == 0)
	goto U
b3:
	cA = *(*float64)(unsafe.Add(a, uint32(bt)))
	if bd&-129 == 67 {
		lf = 0
		lg = *(*int32)(unsafe.Add(a, _consts[10]))
		lh = *(*int32)(unsafe.Add(a, uint32(lg+base.I32_trunc_sat_f64_u(cA))))
		at = base.B2i32(lh != lf)
		goto D
	}
	if bd == 4 {
		at = base.F64_ne(cA, float64(0))
		goto D
	}
	at = base.B2i32(base.I32_trunc_sat_f64_u(cA) != 0)
	goto D
bj:
	z = bv
	goto bk
bl:
	em = el + z
	en = 0
	bx = en
	eo = en
	N = z + 2
	by = 374761393
b4:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(au+N+2))))
	eq = int32(int64(ep&255<<(uint(bx)%32)) | int64(eo))
	er = bx + 8
	if er != 32 {
		av = er
		bz = eq
		O = by
		goto b5
	}
	es = 0
	av = es
	bz = es
	O = base.I32_rotl(eq*-1028477379+by, int32(17)) * 668265263
b5:
	et = int32(uint32(ep) >> 8)
	if et == 0 {
		bA = av
		bB = bz
		goto b6
	}
	eu = int32(int64(et<<(uint(av)%32)) | int64(bz))
	ev = av + 8
	if ev == 32 {
		goto b7
	}
	bA = ev
	bB = eu
b6:
	if em <= N {
		goto b8
	}
	ey = bA
	ez = bB
	eA = O
b9:
	bx = ey
	eo = ez
	N = N + 2
	by = eA
	goto b4
b8:
	if bA == 0 {
		Y = O
		goto k
	}
	Y = base.I32_rotl(bB*-1028477379+O, int32(17)) * 668265263
	goto k
b7:
	ew = base.I32_rotl(eu*-1028477379+O, int32(17)) * 668265263
	ex = 0
	if N < em {
		ey = ex
		ez = ex
		eA = ew
		goto b9
	}
	Y = ew
	goto k
aE:
	A = bD
	goto aF
aG:
	bK = A + bE
	if bE < 4 {
		ay = A
		bL = 374761393
		goto ca
	}
	ax = A
	eU = 374761393
cb:
	eV = ax + 4
	lu = *(*int32)(unsafe.Add(a, uint32(e+4+ax)))
	eW = base.I32_rotl(lu*-1028477379+eU, int32(17)) * 668265263
	if ax+8 <= bK {
		ax = eV
		eU = eW
		goto cb
	}
	ay = eV
	bL = eW
ca:
	if bK == ay {
		bM = bL
		goto cc
	}
	lv = *(*int32)(unsafe.Add(a, uint32(e+ay)+4))
	eX = -1
	bM = base.I32_rotl(lv&int32(int64(eX<<(uint((bK-ay)<<3)%32))^int64(eX))*-1028477379+bL, int32(17)) * 668265263
cc:
	eY = (int32(uint32(bM)>>15) ^ bM) * -2048144777
	eZ = (int32(uint32(eY)>>13) ^ eY) * -1028477379
	w = int32(uint32(eZ)>>16) ^ eZ
	goto L
aH:
	eF = A + eE
	eG = 0
	bF = eG
	eH = eG
	P = A + 2
	bG = 374761393
cd:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(e+P+2))))
	eJ = int32(int64(eI&255<<(uint(bF)%32)) | int64(eH))
	eK = bF + 8
	if eK != 32 {
		aw = eK
		bH = eJ
		Q = bG
		goto ce
	}
	eL = 0
	aw = eL
	bH = eL
	Q = base.I32_rotl(eJ*-1028477379+bG, int32(17)) * 668265263
ce:
	eM = int32(uint32(eI) >> 8)
	if eM == 0 {
		bI = aw
		bJ = bH
		goto cf
	}
	eN = int32(int64(eM<<(uint(aw)%32)) | int64(bH))
	eO = aw + 8
	if eO == 32 {
		goto cg
	}
	bI = eO
	bJ = eN
cf:
	if eF <= P {
		goto ch
	}
	eR = bI
	eS = bJ
	eT = Q
ci:
	bF = eR
	eH = eS
	P = P + 2
	bG = eT
	goto cd
ch:
	if bI == 0 {
		R = Q
		goto s
	}
	R = base.I32_rotl(bJ*-1028477379+Q, int32(17)) * 668265263
	goto s
cg:
	eP = base.I32_rotl(eN*-1028477379+Q, int32(17)) * 668265263
	eQ = 0
	if P < eF {
		eR = eQ
		eS = eQ
		eT = eP
		goto ci
	}
	R = eP
	goto s
Z:
	if fL == 0 {
		goto b
	}
	goto f
aa:
	if base.F64_lt(G, float64(0)) != 0 {
		goto cj
	}
	fJ = 2147483647
ck:
	if base.F64_ne(G, G) != 0 {
		goto cl
	}
	fK = fJ
cm:
	fL = fK
	goto Z
aI:
	if base.I32_wrap_i64(p) != 5 {
		goto cn
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if fw == 0 {
		goto b
	}
	lS = *(*int32)(unsafe.Add(a, _consts[57]))
	lT = *(*int32)(unsafe.Add(a, uint32(e+lS+az*24)+8))
	aF = lT + e + 17
	fx = fw
co:
	lU = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	if lU != base.I32_trunc_sat_f64_u(s) {
		goto cp
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if lV&255 == 5 {
		goto f
	}
cp:
	fy = fx + -1
	if fy == 0 {
		goto b
	}
	aF = aF + 12
	fx = fy
	goto co
h:
	if D == 0 {
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(D-lR), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	fL = base.I32_trunc_sat_f64_s(G)
	goto Z
aJ:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if e9&8 != 0 {
		goto cq
	}
	if bN < 1 {
		goto b
	}
	S = C
cr:
	bO = e + S
	lz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if lz != w {
		goto cs
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if fa == base.I32_trunc_sat_f64_u(s) {
		D = S
		goto h
	}
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(bO+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dL
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jr
	lA = Fn1850(m, b+464, b+448)
	a = m.M
	if lA != 0 {
		D = S
		goto h
	}
cs:
	fb = S + 20
	if fb < e3 {
		S = fb
		goto cr
	}
	goto b
aK:
	e6 = e4
	goto aL
cq:
	if e9&32 == 0 {
		goto ct
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jt
	fc = b + 2144
	lB = 0
	fd = *(*int32)(unsafe.Add(a, _consts[10]))
	m4 = *(*float64)(unsafe.Add(a, uint32(b+512)))
	aB = fd + base.I32_trunc_sat_f64_u(m4)
	lC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bP = fd + lC
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+19)))
	aC = bQ & 31
	fe = *(*int32)(unsafe.Add(a, uint32(aB)))
	ff = int32(1) << (uint(bQ) % 32)
	if ff < 16 {
		aD = lB
		goto ab
	}
	if 15 < uint32(aC) {
		goto cu
	}
	ae = base.F64_convert_i32_u(int32(5) << (uint(aC) % 32))
cv:
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	aD = base.I32_trunc_sat_f64_s(ae)
ab:
	bR = int32(int64(bP) + int64(int32(20)<<(uint(bQ)%32)))
	if aD == 0 {
		goto cw
	}
	base.MemoryFill(m, bR, int32(0), aD)
cw:
	if fe < 1 {
		goto cx
	}
	aE = 0
cy:
	lE = *(*int32)(unsafe.Add(a, uint32(bP+aE*20)))
	fg = lE
cz:
	T = fg & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if ff < 32769 {
		goto cA
	}
	fh = 2
	fi = bR + int32(uint32(T)>>(uint(fh)%32))*20 + T<<(uint(fh)%32)&12
	lF = *(*int32)(unsafe.Add(a, uint32(fi)))
	if lF != 0 {
		goto ad
	}
	fj = aE + 1
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	bS = fj
cB:
	if bS != fe {
		aE = bS
		goto cy
	}
cx:
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(fc))) = dM
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = dM
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	lI = lH & 223
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(lI)
ct:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e+C)+19)))
	fm = int32(int64(int32(20)<<(uint(bT)%32)) + int64(C))
	fn = int32(1) << (uint(bT) % 32)
	fo = int32(int64(int32(2)<<(uint(bT)%32)) + int64(int32(-1)))
	U = w & fo
	lJ = *(*int32)(unsafe.Add(a, _consts[10]))
	fp = lJ + fm
	if fn < 32769 {
		goto cC
	}
	fq = 2
	lK = *(*int32)(unsafe.Add(a, uint32(fp+int32(uint32(U)>>(uint(fq)%32))*20+U<<(uint(fq)%32)&12)))
	bU = lK
cD:
	if bU == 0 {
		goto b
	}
	fr = bU
	fs = U
cE:
	bV = C + -20 + fr*20
	bW = e + bV
	lM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if lM != w {
		goto cF
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if ft == base.I32_trunc_sat_f64_u(s) {
		D = bV
		goto h
	}
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(ft)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dN
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jv
	lN = Fn1850(m, b+496, b+480)
	a = m.M
	if lN != 0 {
		D = bV
		goto h
	}
cF:
	V = (fs + 1) & fo
	lO = *(*int32)(unsafe.Add(a, _consts[10]))
	fu = lO + fm
	if fn < 32769 {
		goto cG
	}
	fv = 2
	lP = *(*int32)(unsafe.Add(a, uint32(fu+int32(uint32(V)>>(uint(fv)%32))*20+V<<(uint(fv)%32)&12)))
	bX = lP
cH:
	if bX != 0 {
		fr = bX
		fs = V
		goto cE
	}
	goto b
ac:
	lD = Fn1747(m, ae)
	a = m.M
	aD = lD
	goto ab
cu:
	ae = base.F64_convert_i32_s(int32(10) << (uint(aC) % 32))
	goto cv
cI:
	fl = aE + 1
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(fl)
	bS = fl
	goto cB
ad:
	fg = T + 1
	goto cz
cA:
	fk = bR + T>>3*20 + T<<1&14
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	if lG == 0 {
		goto cI
	}
	goto ad
cC:
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(fp+U>>3*20+U<<1&14))))
	bU = lL
	goto cD
cG:
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(fu+V>>3*20+V<<1&14))))
	bX = lQ
	goto cH
cn:
	if az == 1 {
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, _consts[57]))
	fA = az * 24
	fB = fz + fA
	fC = e + fB
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(fC)+6)))
	if 11 < uint32(aG) {
		goto cJ
	}
	if aG == 0 {
		goto b
	}
	lW = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	bY = e + lW + 8
	bZ = 0
cK:
	lX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if lX == w {
		goto cL
	}
	fD = bZ + 1
	if aG != fD {
		bY = bY + 12
		bZ = fD
		goto cK
	}
	goto b
ae:
	lZ = *(*int32)(unsafe.Add(a, uint32(e+fG+fA)+8))
	fH = e + lZ + fF*12
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if fI == base.I32_trunc_sat_f64_u(s) {
		goto f
	}
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(fH+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fI)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dO
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jx
	l4 = Fn1850(m, b+544, b+528)
	a = m.M
	if l4 == 0 {
		goto b
	}
	goto f
cL:
	fF = bZ + 1
	fG = fz
	goto ae
cJ:
	fE = Fn942(m, fB, aG, w)
	a = m.M
	if fE == 0 {
		goto b
	}
	lY = *(*int32)(unsafe.Add(a, _consts[57]))
	fF = fE
	fG = lY
	goto ae
cj:
	fJ = -2147483648
	goto ck
cl:
	fK = 0
	goto cm
ay:
	jG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jL
	Fn498(m, b+2144, b+192, b+176, b+160, v)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	goto az
aB:
	fM = b1
	goto aC
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(aT)
	cB = base.F64_convert_i32_s(d)
	if -1 < d {
		aU = d
		goto cM
	}
	if base.F64_gt(cB, float64(0)) != 0 {
		goto cN
	}
	gE = 0
cO:
	aU = gE
cM:
	if 2147483646 < uint32(aU) {
		goto af
	}
	if base.F64_ne(cB, base.F64_convert_i32_u(aU)) != 0 {
		goto af
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j6
	Fn1834(m, aT, aU, b+208)
	a = m.M
	goto d
j:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = j0
	mN = *(*int32)(unsafe.Add(a, _consts[57]))
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	gB = f + base.I32_trunc_sat_f64_u(m9)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(gB)+6)))
	if co != 0 {
		goto cP
	}
	gC = gB + 12
cQ:
	mO = *(*int32)(unsafe.Add(a, uint32(gC)))
	if co != 0 {
		goto cR
	}
	gD = 20
cS:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(f+mO+(ad+-1)*gD+16))))
	if mP&2 == 0 {
		goto an
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j4
	Fn803(m, b+2144, b+304, b+288)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	na = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = base.I32_trunc_sat_f64_u(na)
	goto r
ag:
	if base.F64_lt(H, float64(0)) != 0 {
		goto cT
	}
	gz = 2147483647
cU:
	if base.F64_ne(H, H) != 0 {
		goto cV
	}
	cl = gz
cW:
	if cl != 0 {
		ad = cl
		goto j
	}
	goto c
ao:
	if base.I32_wrap_i64(q) != 5 {
		goto cX
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if gn == 0 {
		goto c
	}
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[57]))
	mA = *(*int32)(unsafe.Add(a, uint32(f+mz+aK*24)+8))
	aQ = mA + f + 17
	ci = my
cY:
	mB = *(*int32)(unsafe.Add(a, uint32(aQ+-5)))
	if mB != base.I32_trunc_sat_f64_u(t) {
		goto cZ
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if mC&255 == 5 {
		goto c0
	}
cZ:
	gp = ci + 1
	if gn != gp {
		aQ = aQ + 12
		ci = gp
		goto cY
	}
	goto c
g:
	if F == 0 {
		goto c
	}
	mx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(F-mx), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	gm = base.I32_trunc_sat_f64_s(H)
	if gm != 0 {
		ad = gm
		goto j
	}
	goto c
ap:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if f4&8 != 0 {
		goto c1
	}
	if b8 < 1 {
		goto c
	}
	aa = Z
c2:
	b9 = f + aa
	mj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if mj != x {
		goto c3
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	if f5 == base.I32_trunc_sat_f64_u(t) {
		F = aa
		goto g
	}
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(b9+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(f5)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dP
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jP
	mk = Fn1850(m, b+336, b+320)
	a = m.M
	if mk != 0 {
		F = aa
		goto g
	}
c3:
	f6 = aa + 20
	if f6 < fY {
		aa = f6
		goto c2
	}
	goto c
aq:
	f1 = fZ
	goto ar
c1:
	if f4&32 == 0 {
		goto c4
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jR
	f7 = b + 2144
	ml = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[10]))
	m6 = *(*float64)(unsafe.Add(a, uint32(b+384)))
	aM = f8 + base.I32_trunc_sat_f64_u(m6)
	mm = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ca = f8 + mm
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+19)))
	aN = cb & 31
	f9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	ga = int32(1) << (uint(cb) % 32)
	if ga < 16 {
		aO = ml
		goto ah
	}
	if 15 < uint32(aN) {
		goto c5
	}
	af = base.F64_convert_i32_u(int32(5) << (uint(aN) % 32))
c6:
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto ai
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto ai
	}
	aO = base.I32_trunc_sat_f64_s(af)
ah:
	cc = int32(int64(ca) + int64(int32(20)<<(uint(cb)%32)))
	if aO == 0 {
		goto c7
	}
	base.MemoryFill(m, cc, int32(0), aO)
c7:
	if f9 < 1 {
		goto c8
	}
	aP = 0
c9:
	mo = *(*int32)(unsafe.Add(a, uint32(ca+aP*20)))
	gb = mo
da:
	ab = gb & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if ga < 32769 {
		goto db
	}
	gc = 2
	gd = cc + int32(uint32(ab)>>(uint(gc)%32))*20 + ab<<(uint(gc)%32)&12
	mp = *(*int32)(unsafe.Add(a, uint32(gd)))
	if mp != 0 {
		goto aj
	}
	ge = aP + 1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge
	cd = ge
dc:
	if cd != f9 {
		aP = cd
		goto c9
	}
c8:
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(f7))) = dQ
	*(*int64)(unsafe.Add(a, uint32(f7)+8)) = dQ
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	ms = mr & 223
	*(*uint8)(unsafe.Add(a, uint32(aM)+4)) = uint8(ms)
c4:
	gh = f + Z
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+19)))
	gi = int32(int64(gh) + int64(int32(20)<<(uint(ce)%32)))
	gj = x
dd:
	ac = gj & int32(int64(int32(2)<<(uint(ce)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ce)%32) < 32769 {
		goto de
	}
	gk = 2
	mt = *(*int32)(unsafe.Add(a, uint32(gi+int32(uint32(ac)>>(uint(gk)%32))*20+ac<<(uint(gk)%32)&12)))
	cf = mt
df:
	if cf == 0 {
		goto c
	}
	cg = Z + -20 + cf*20
	ch = f + cg
	mv = *(*int32)(unsafe.Add(a, uint32(ch)))
	if mv != x {
		goto dg
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if gl == base.I32_trunc_sat_f64_u(t) {
		F = cg
		goto g
	}
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(ch)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(gl)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jT
	mw = Fn1850(m, b+368, b+352)
	a = m.M
	if mw != 0 {
		F = cg
		goto g
	}
dg:
	gj = ac + 1
	goto dd
ai:
	mn = Fn1747(m, af)
	a = m.M
	aO = mn
	goto ah
c5:
	af = base.F64_convert_i32_s(int32(10) << (uint(aN) % 32))
	goto c6
dh:
	gg = aP + 1
	*(*uint16)(unsafe.Add(a, uint32(gf))) = uint16(gg)
	cd = gg
	goto dc
aj:
	gb = ab + 1
	goto da
db:
	gf = cc + ab>>3*20 + ab<<1&14
	mq = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	if mq == 0 {
		goto dh
	}
	goto aj
de:
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(gi+ac>>3*20+ac<<1&14))))
	cf = mu
	goto df
c0:
	ad = ci + 1
	goto j
cX:
	if aK == 1 {
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, _consts[57]))
	gr = aK * 24
	gs = gq + gr
	gt = f + gs
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(gt)+6)))
	if 11 < uint32(aR) {
		goto di
	}
	if aR == 0 {
		goto c
	}
	mD = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	cj = f + mD + 8
	ck = 0
dj:
	mE = *(*int32)(unsafe.Add(a, uint32(cj)))
	if mE == x {
		goto dk
	}
	gu = ck + 1
	if aR != gu {
		cj = cj + 12
		ck = gu
		goto dj
	}
	goto c
ak:
	mG = *(*int32)(unsafe.Add(a, uint32(f+gw+gr)+8))
	gx = f + mG + aS*12
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	if gy == base.I32_trunc_sat_f64_u(t) {
		ad = aS
		goto j
	}
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(gx+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(gy)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dS
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jV
	mH = Fn1850(m, b+416, b+400)
	a = m.M
	if mH != 0 {
		ad = aS
		goto j
	}
	goto c
dk:
	aS = ck + 1
	gw = gq
	goto ak
di:
	gv = Fn942(m, gs, aR, x)
	a = m.M
	if gv == 0 {
		goto c
	}
	mF = *(*int32)(unsafe.Add(a, _consts[57]))
	aS = gv
	gw = mF
	goto ak
cT:
	gz = -2147483648
	goto cU
cV:
	cl = 0
	goto cW
cP:
	gC = f + mN + co*24 + 8
	goto cQ
cR:
	gD = 12
	goto cS
cN:
	gE = -1
	goto cO
af:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cB
	dT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dT
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dT
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kb
	Fn794(m, b+2048, b+256, b+240, b+224)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, bc, cC, cD, hc, hd, he, T, hf, hg, hh, hi, cE, cF, hj, hk int64
	var hl, hm, hn, ho, hp, hq, bd, hr, be, cG, cH, hs, ht, hu, U, hv int64
	var hw, hx, hy, cI, hz, hA, hB, cJ, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, cK, cL, hT, hU, hV, hW, hX int64
	var hY, cM, hZ, h0, bf, bg, cN, cO, h1, h2, h3, V, h4, h5, h6, h7 int64
	var h8, h9, bh, ia, cP, cQ, cR, ib, ic, cS, id, ie, cT, cU, ig, ih int64
	var au, bi, t, cV, ii, ij, cW, cX, cY, cZ, ik, il, im, in, io, h int64
	var ip, iq, c0, ir, is, it, iu, c1, c2, iv, iw, c3, ix, iy, iz, c4 int64
	var c5, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, c6, iN int64
	var iO, c7, bj, iP, iQ, c8, iR, iS, iT, iU, iV, iW, iX, c9, da, db int64
	var dc, dd, bk, iY, iZ, i0, i1, j, de, i2, i3, i4, i5, df, dg, i6 int64
	var i7, dh, i8, i9, di, ja, jb, jc, jd, je, dj, jf, jg, jh, dk, ji int64
	var jj, jk, jl, jm, jn, jo, bl, jp, jq, jr, js, jt, dl, dm, ju, jv int64
	var av, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, dn, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, bm, W, jP, jQ, jR, jS, jT, jU, jV, jW, jX int64
	var jY, jZ, j0, j1, do, dp, u, dq, j2, j3, j4, j5, dr, ds, j6, j7 int64
	var dt, j8, j9, du, ka, kb, kc, kd, ke, dv, kf, kg, bn, kh, ki, kj int64
	var kk, kl, km, kn, ko, kp, kq, kr, ks, bo, kt, bp, ku, kv, kw, kx int64
	var dw, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, dx, kI, kJ, dy, kK int64
	var kL, bq, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, br, kW, kX, kY int64
	var kZ int64
	var k0, b, v, k1, dz, k2, k3, k4, dA, k5, k6, dB, k7, dC, aw, k8 int32
	var k9, la, dD, lb, lc, ld, dE, dF, dG, le, ax, lf, dH, lg, bs, dI int32
	var dJ, bt, lh, li, lj, lk, ll, bu, dK, lm, dL, dM, dN, dO, ln, X int32
	var E, bv, bw, dP, F, ay, dQ, dR, dS, dT, bx, Y, dU, by, dV, dW int32
	var dX, dY, az, bz, Z, dZ, d0, d1, bA, bB, d2, d3, d4, d5, d6, bC int32
	var aA, d7, d8, lo, d9, aB, bD, lp, ea, C, eb, ec, aa, aC, lq, lr int32
	var i, r, w, p, ls, n, G, aD, lt, bE, ab, ed, ee, ef, eg, aE int32
	var eh, lu, lv, ei, ej, ac, bF, lw, ek, lx, el, em, ly, en, aF, lz int32
	var bG, bH, aG, eo, ep, lA, aH, bI, aI, lB, eq, ad, er, es, lC, et int32
	var eu, lD, ev, bJ, lE, lF, ew, bK, ex, ey, ae, ez, lG, lH, bL, bM int32
	var bN, lI, eA, lJ, H, lK, eB, eC, eD, lL, lM, aJ, eE, lN, lO, eF int32
	var eG, eH, eI, eJ, eK, aK, lP, bO, bP, lQ, eL, eM, lR, eN, eO, lS int32
	var eP, eQ, eR, lT, o, lU, x, aL, lV, lW, bQ, lX, lY, lZ, l4, bR int32
	var l5, l6, l7, l8, eS, k, eT, eU, eV, eW, eX, l9, eY, eZ, ma, e0 int32
	var af, I, mb, y, e1, e2, mc, aM, aN, md, e3, me, bS, e4, e5, mf int32
	var mg, e6, mh, e7, e8, mi, mj, mk, e9, fa, ml, bT, mm, mn, mo, bU int32
	var mp, mq, fb, mr, ms, c, z, s, g, J, aO, mt, bV, ag, fc, fd int32
	var fe, ff, aP, fg, mu, mv, fh, fi, ah, bW, mw, fj, mx, fk, fl, my int32
	var fm, aQ, mz, bX, bY, aR, fn, fo, mA, aS, bZ, aT, mB, fp, ai, fq int32
	var fr, mC, fs, ft, mD, fu, b0, mE, mF, fv, b1, fw, fx, aj, fy, mG int32
	var mH, b2, b3, b4, mI, fz, mJ, K, mK, fA, mL, mM, mN, aU, b5, mO int32
	var mP, fB, fC, fD, fE, fF, aV, mQ, b6, b7, mR, fG, fH, mS, aW, fI int32
	var mT, fJ, fK, mU, fL, fM, b8, fN, mV, mW, mX, mY, fO, mZ, fP, m0 int32
	var m1, m2, m3, fQ, m4, m5, fR, fS, m6, aX, m7, fT, b9, fU, m8, ak int32
	var fV, fW, fX, m9, na, fY, fZ, nb, f0, nc, nd, L, f1, f2, e, ca int32
	var N, aY, ne, cb, al, f3, aZ, f4, nf, ng, f5, f6, am, cc, nh, f7 int32
	var ni, f8, f9, nj, ga, a0, nk, cd, ce, a1, gb, gc, nl, a2, cf, a3 int32
	var nm, gd, an, ge, gf, nn, gg, gh, no, gi, cg, np, nq, gj, ch, gk int32
	var gl, ao, gm, nr, ns, ci, cj, ck, nt, gn, nu, O, nv, gp, nw, nx int32
	var ny, a4, cl, nz, nA, gq, gr, gs, gt, gu, a5, nB, cm, cn, nC, gv int32
	var gw, nD, a6, gx, nE, gy, gz, nF, gA, gB, co, gC, nG, nH, nI, gD int32
	var nJ, gE, nK, nL, gF, gG, cp, ap, nM, gH, cq, gI, nN, gJ, gK, gL int32
	var nO, nP, gM, gN, nQ, gO, nR, cr, nS, nT, nU, a7, nV, nW, nX, nY int32
	var nZ, n0, aq, cs, q, gP, gQ, n1, gR, gS, gT, n2, n3, gU, n4, gV int32
	var gW, n5, n6, n7, gX, gY, n8, ct, n9, oa, ob, cu, oc, od, gZ, oe int32
	var of int32
	var cv, og, a8, cw, oh, a9, P, oi, oj, l, cx, cy, ok, ba, g0, ol float64
	var om, cz, g1, A, on, f, oo, ar, Q, op, oq, or, os, ot, ou, ov float64
	var ow, B, ox, g2, d, oy, as, R, oz, oA, oB, g3, oC, oD, oE, g4 float64
	var oF, g5, cA, oG, at, S, oH, g6, oI, oJ, g7, g8, g9, ha, cB, oK float64
	var bb, oL, hb float64
	_ = lU
	D = 0
	k0 = m.G0
	b = k0 - 1712
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = D
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 33 {
		goto ay
	}
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bc) != 7 {
		a8 = cv
		T = bc
		goto A
	}
	if base.I32_trunc_sat_f64_u(cv) == 0 {
		a8 = cv
		T = bc
		goto A
	}
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cC
	cD = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cD
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	Fn795(m, b+1680, b+96, b+80)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	og = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	he = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a8 = og
	T = he
A:
	dz = base.I32_wrap_i64(T)
	if dz != 5 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a8
B:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cF
	hj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ho
	Fn800(m, b+1696, b+48, b+32, b+16, b)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hq
b:
	m.G0 = b + 1712
	return
ay:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bd
	hr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hr
	if base.I32_wrap_i64(bd) == 7 {
		bf = bd
		goto C
	}
	if 11 < uint32(v+-80) {
		goto aA
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(be) != 7 {
		a9 = cw
		U = be
		goto D
	}
	if base.I32_trunc_sat_f64_u(cw) == 0 {
		a9 = cw
		U = be
		goto D
	}
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cG
	cH = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cH
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cG
	Fn795(m, b+1680, b+1488, b+1472)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	oh = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a9 = oh
	U = hu
D:
	dA = base.I32_wrap_i64(U)
	if dA != 5 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a9
E:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cI
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hz
	if cI&4294967167 != 67 {
		goto e
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hB
	Fn1071(m, b+1696, b+1440)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if base.I32_wrap_i64(cJ) != 1 {
		goto e
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = P
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dB == 72 {
		goto aC
	}
	if dB != 0 {
		goto aD
	}
	Fn1758(m, 42, 42120)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a8
	if dz&-129 == 67 {
		hf = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hf
		hg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hg
		goto B
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hi
	Fn694(m, b+1680, b+64)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	goto B
C:
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ax = base.I32_trunc_sat_f64_u(cx)
	if ax == 0 {
		goto aE
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bg) != 7 {
		ba = cy
		V = bg
		goto F
	}
	if base.I32_trunc_sat_f64_u(cy) == 0 {
		ba = cy
		V = bg
		goto F
	}
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cN
	cO = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cO
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cN
	Fn795(m, b+1680, b+1296, b+1280)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	ok = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	ba = ok
	V = h3
F:
	dH = base.I32_wrap_i64(V)
	if dH != 5 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ba
G:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = h9
	if v != 36 {
		goto aG
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bs = *(*int32)(unsafe.Add(a, _consts[10]))
	ol = *(*float64)(unsafe.Add(a, uint32(l1)))
	dI = base.I32_trunc_sat_f64_u(ol)
	dJ = *(*int32)(unsafe.Add(a, uint32(bs+dI)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bh
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ia
	bt = Fn609(m, b+1248)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if bt == -1 {
		goto aH
	}
	if bt < dJ {
		goto aI
	}
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cP
r:
	ll = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if ll != 0 {
		goto aJ
	}
	om = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.I32_trunc_sat_f64_u(om) == 0 {
		goto aK
	}
aJ:
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ih
	goto b
e:
	hX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hY
	Fn797(m, b+1616, b+1424)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if base.I32_wrap_i64(cM) == 7 {
		bf = cM
		goto C
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h0
	goto b
aA:
	if v != 9 {
		goto e
	}
	la = *(*int32)(unsafe.Add(a, _consts[10]))
	oj = *(*float64)(unsafe.Add(a, uint32(l1)))
	dD = la + base.I32_trunc_sat_f64_u(oj)
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+20)))
	if lb != 0 {
		goto e
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hS&4294967167 != 67 {
		goto e
	}
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cK
	cL = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cL
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cK
	lc = Fn1850(m, b+1520, b+1504)
	a = m.M
	if lc == 0 {
		goto e
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ld != 1 {
		goto e
	}
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(l, base.F64_trunc(l)) != 0 {
		goto e
	}
	if base.F64_gt(l, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(l, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto aL
	}
	if base.F64_lt(base.F64_div(float64(1), l), float64(0)) != 0 {
		goto e
	}
aL:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto H
	}
	dG = base.I32_trunc_sat_f64_s(l)
aM:
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = dG
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hW
	goto b
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a9
	if dA&-129 == 67 {
		hv = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hv
		hw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hw
		goto E
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hy
	Fn694(m, b+1680, b+1456)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto E
s:
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hR
	goto b
aD:
	hK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hP
	Fn794(m, b+1696, b+1344, b+1328, b+1312)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto s
aC:
	oi = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto I
	}
	aw = base.I32_trunc_sat_f64_u(P)
aN:
	if 2147483646 < uint32(aw) {
		goto J
	}
	if base.F64_ne(P, base.F64_convert_i32_u(aw)) != 0 {
		goto J
	}
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hD
	Fn1834(m, base.I32_trunc_sat_f64_u(oi), aw, b+1360)
	a = m.M
	goto s
I:
	if base.F64_gt(P, float64(0)) != 0 {
		goto aO
	}
	dC = 0
aP:
	aw = dC
	goto aN
aO:
	dC = -1
	goto aP
J:
	hE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hJ
	Fn794(m, b+1696, b+1408, b+1392, b+1376)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto s
H:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aQ
	}
	dE = 2147483647
aR:
	if base.F64_ne(l, l) != 0 {
		goto aS
	}
	dF = dE
aT:
	dG = dF
	goto aM
aQ:
	dE = -2147483648
	goto aR
aS:
	dF = 0
	goto aT
h:
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	J = g + ax
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	if aO != 0 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cx
	mt = *(*int32)(unsafe.Add(a, uint32(J)))
	bV = mt * 20
	ag = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fc = bV + ag
	if s == 0 {
		goto aV
	}
	if bV < 1 {
		goto d
	}
	fd = base.I32_trunc_sat_f64_u(d)
	fe = 2147483647
	if uint32(fd) < uint32(fe) {
		goto aW
	}
	ff = fe
aX:
	aP = ag
aY:
	fg = g + aP
	mu = *(*int32)(unsafe.Add(a, uint32(fg+4)))
	if mu != ff {
		goto aZ
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(fg+18))))
	if mv&255 == 5 {
		K = aP
		goto k
	}
aZ:
	fh = aP + 20
	if fh < fc {
		aP = fh
		goto aY
	}
d:
	if v != 7 {
		goto a0
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = di
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ja
	fN = base.I32_wrap_i64(di)
	if fN == 7 {
		goto K
	}
	if fN != 33 {
		goto a1
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jc
	Fn799(m, b+1680, b+624)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
L:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jh
a2:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = js
	if c == 212292208 {
		goto a3
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	bm = jt
a4:
	if bm == 0 {
		goto j
	}
	W = bm
M:
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if W != 7 {
		goto a5
	}
	if base.I32_trunc_sat_f64_u(g4) == 0 {
		goto j
	}
a5:
	f0 = base.I32_wrap_i64(W)
	if f0 == 7 {
		do = W
		g5 = g4
		goto N
	}
	if f0 != 33 {
		goto a6
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jW
	Fn800(m, b+1696, b+528, b+512, b+496, b+480)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jY
	goto b
l:
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iq
	p = Fn609(m, b+1088)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	G = n + ax
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if aD != 0 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cx
	lt = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = lt * 20
	ab = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ed = bE + ab
	if w == 0 {
		goto a8
	}
	if bE < 1 {
		goto p
	}
	ee = base.I32_trunc_sat_f64_u(f)
	ef = 2147483647
	if uint32(ee) < uint32(ef) {
		goto a9
	}
	eg = ef
ba:
	aE = ab
bb:
	eh = n + aE
	lu = *(*int32)(unsafe.Add(a, uint32(eh+4)))
	if lu != eg {
		goto bc
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(eh+18))))
	if lv&255 == 5 {
		H = aE
		goto m
	}
bc:
	ei = aE + 20
	if ei < ed {
		aE = ei
		goto bb
	}
p:
	o = 0
f:
	if p == -1 {
		d = f
		j = h
		c = i
		z = r
		s = w
		goto h
	}
	if o != 0 {
		d = f
		j = h
		c = i
		z = r
		s = w
		goto h
	}
	lU = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	op = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = base.I32_trunc_sat_f64_u(op)
	lV = *(*int32)(unsafe.Add(a, _consts[58]))
	if lV != 0 {
		goto bd
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(x+ax)+5)))
	if lW&255 == 0 {
		goto t
	}
bd:
	bQ = x + aL
	lX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(lX) <= uint32(p) {
		goto O
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if uint32(lY) <= uint32(p) {
		goto O
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	iz = *(*int64)(unsafe.Add(a, uint32(x+lZ+p<<3)))
	if iz != 0 {
		goto t
	}
O:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c4
	c5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c5
	iA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iE
	Fn724(m, b+1696, b+960, b+944, i, b+928, b+912)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	oq = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(oq, float64(0)) != 0 {
		goto t
	}
	iG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iH
	goto b
P:
	bw = base.I32_trunc_sat_f64_u(A)
	dP = 2147483647
	if uint32(bw) < uint32(dP) {
		goto be
	}
	F = dP
bf:
	ay = *(*int32)(unsafe.Add(a, uint32(X+bw)))
	if bv != 67 {
		goto bg
	}
	dQ = 1
	dR = ay << (uint(dQ) % 32)
	if dQ <= dR {
		goto bh
	}
	C = 374761393
n:
	eb = (int32(uint32(C)>>15) ^ C) * -2048144777
	ec = (int32(uint32(eb)>>13) ^ eb) * -1028477379
	aa = int32(uint32(ec)>>16) ^ ec
	if v == 72 {
		goto bi
	}
	d = A
	j = t
	c = aa
	z = E
	s = 0
	goto h
aE:
	Fn1758(m, 42, 6296)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ba
	if dH&-129 == 67 {
		h4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h4
		h5 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = h5
		goto G
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h7
	Fn694(m, b+1680, b+1264)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	goto G
bj:
	dN = 0
	dO = 1
	if v == 72 {
		f = cz
		h = au
		i = dN
		r = bu
		w = dO
		goto l
	}
	d = cz
	j = au
	c = dN
	z = bu
	s = dO
	goto h
aK:
	dL = l2 + 8
	g1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dM = base.I32_wrap_i64(bi)
	if dM != 5 {
		A = g1
		t = bi
		X = bs
		E = dL
		bv = dM
		goto P
	}
	d = g1
	j = bi
	c = 0
	z = dL
	s = 1
	goto h
aG:
	bu = l2 + 8
	cz = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dK = base.I32_wrap_i64(au)
	if dK == 5 {
		goto bj
	}
	lm = *(*int32)(unsafe.Add(a, _consts[10]))
	A = cz
	t = au
	X = lm
	E = bu
	bv = dK
	goto P
aH:
	if base.I32_wrap_i64(bh) != 195 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = g0
	lj = *(*int32)(unsafe.Add(a, uint32(bs+base.I32_trunc_sat_f64_u(g0))))
	if lj != 6 {
		goto u
	}
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cS
	id = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ie
	cT = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cS
	lk = Fn1850(m, b+1200, b+1184)
	a = m.M
	if lk == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(dJ)
	goto r
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(dI)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(bt)
	cQ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cQ
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cR
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ic
	Fn584(m, b+1584, b+1232, b+1216)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	goto r
u:
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cU
	goto r
be:
	F = bw
	goto bf
bg:
	bC = F + ay
	if ay < 4 {
		aB = F
		bD = 374761393
		goto bk
	}
	aA = F
	d7 = 374761393
bl:
	d8 = aA + 4
	lo = *(*int32)(unsafe.Add(a, uint32(X+4+aA)))
	d9 = base.I32_rotl(lo*-1028477379+d7, int32(17)) * 668265263
	if aA+8 <= bC {
		aA = d8
		d7 = d9
		goto bl
	}
	aB = d8
	bD = d9
bk:
	if bC == aB {
		C = bD
		goto n
	}
	lp = *(*int32)(unsafe.Add(a, uint32(X+aB)+4))
	ea = -1
	C = base.I32_rotl(lp&int32(int64(ea<<(uint((bC-aB)<<3)%32))^int64(ea))*-1028477379+bD, int32(17)) * 668265263
	goto n
bh:
	dS = dR + F
	dT = 0
	bx = dT
	Y = F + 2
	dU = dT
	by = 374761393
bm:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(X+Y+2))))
	dW = int32(int64(dV&255<<(uint(bx)%32)) | int64(dU))
	dX = bx + 8
	if dX != 32 {
		az = dX
		bz = dW
		Z = by
		goto bn
	}
	dY = 0
	az = dY
	bz = dY
	Z = base.I32_rotl(dW*-1028477379+by, int32(17)) * 668265263
bn:
	dZ = int32(uint32(dV) >> 8)
	if dZ == 0 {
		bA = az
		bB = bz
		goto bo
	}
	d0 = int32(int64(dZ<<(uint(az)%32)) | int64(bz))
	d1 = az + 8
	if d1 == 32 {
		goto bp
	}
	bA = d1
	bB = d0
bo:
	if dS <= Y {
		goto bq
	}
	d4 = bA
	d5 = bB
	d6 = Z
br:
	bx = d4
	Y = Y + 2
	dU = d5
	by = d6
	goto bm
bq:
	if bA == 0 {
		C = Z
		goto n
	}
	C = base.I32_rotl(bB*-1028477379+Z, int32(17)) * 668265263
	goto n
bp:
	d2 = base.I32_rotl(d0*-1028477379+Z, int32(17)) * 668265263
	d3 = 0
	if Y < dS {
		d4 = d3
		d5 = d3
		d6 = d2
		goto br
	}
	C = d2
	goto n
bi:
	aC = 0
	if bv != 195 {
		f = A
		h = t
		i = aa
		r = E
		w = aC
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = t
	if base.I32_wrap_i64(t) != 195 {
		f = A
		h = t
		i = aa
		r = E
		w = aC
		goto l
	}
	if ay != 6 {
		f = A
		h = t
		i = aa
		r = E
		w = aC
		goto l
	}
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cV
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ij
	cW = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cV
	lq = Fn1850(m, b+1168, b+1152)
	a = m.M
	if lq == 0 {
		f = A
		h = t
		i = aa
		r = E
		w = aC
		goto l
	}
	on = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(on))
	cX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cX
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cY
	cZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cX
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = il
	Fn610(m, b+1696, b+1136, b+1120, b+1104)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = io
	goto b
a7:
	if w == 0 {
		goto bs
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if eD != 0 {
		goto bt
	}
	o = 0
	goto f
m:
	if H != 0 {
		goto bu
	}
	o = 0
	goto f
a8:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if ej&8 != 0 {
		goto bv
	}
	if bE < 1 {
		goto p
	}
	ac = ab
bw:
	bF = n + ac
	lw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if lw != i {
		goto bx
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if ek == base.I32_trunc_sat_f64_u(f) {
		H = ac
		goto m
	}
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(bF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ek)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c0
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = is
	lx = Fn1850(m, b+992, b+976)
	a = m.M
	if lx != 0 {
		H = ac
		goto m
	}
bx:
	el = ac + 20
	if el < ed {
		ac = el
		goto bw
	}
	goto p
a9:
	eg = ee
	goto ba
bv:
	if ej&32 == 0 {
		goto by
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iu
	em = b + 1696
	ly = 0
	en = *(*int32)(unsafe.Add(a, _consts[10]))
	oo = *(*float64)(unsafe.Add(a, uint32(b+1040)))
	aF = en + base.I32_trunc_sat_f64_u(oo)
	lz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	bG = en + lz
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	aG = bH & 31
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	ep = int32(1) << (uint(bH) % 32)
	if ep < 16 {
		aH = ly
		goto Q
	}
	if 15 < uint32(aG) {
		goto bz
	}
	ar = base.F64_convert_i32_u(int32(5) << (uint(aG) % 32))
bA:
	if base.F64_gt(ar, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto R
	}
	aH = base.I32_trunc_sat_f64_s(ar)
Q:
	bI = int32(int64(bG) + int64(int32(20)<<(uint(bH)%32)))
	if aH == 0 {
		goto bB
	}
	base.MemoryFill(m, bI, int32(0), aH)
bB:
	if eo < 1 {
		goto bC
	}
	aI = 0
bD:
	lB = *(*int32)(unsafe.Add(a, uint32(bG+aI*20)))
	eq = lB
bE:
	ad = eq & int32(int64(int32(2)<<(uint(aG)%32))+int64(int32(-1)))
	if ep < 32769 {
		goto bF
	}
	er = 2
	es = bI + int32(uint32(ad)>>(uint(er)%32))*20 + ad<<(uint(er)%32)&12
	lC = *(*int32)(unsafe.Add(a, uint32(es)))
	if lC != 0 {
		goto S
	}
	et = aI + 1
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	bJ = et
bG:
	if bJ != eo {
		aI = bJ
		goto bD
	}
bC:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(em))) = c1
	*(*int64)(unsafe.Add(a, uint32(em)+8)) = c1
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	lF = lE & 223
	*(*uint8)(unsafe.Add(a, uint32(aF)+4)) = uint8(lF)
by:
	ew = n + ab
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+19)))
	ex = int32(int64(ew) + int64(int32(20)<<(uint(bK)%32)))
	ey = i
bH:
	ae = ey & int32(int64(int32(2)<<(uint(bK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bK)%32) < 32769 {
		goto bI
	}
	ez = 2
	lG = *(*int32)(unsafe.Add(a, uint32(ex+int32(uint32(ae)>>(uint(ez)%32))*20+ae<<(uint(ez)%32)&12)))
	bL = lG
bJ:
	if bL == 0 {
		goto p
	}
	bM = ab + -20 + bL*20
	bN = n + bM
	lI = *(*int32)(unsafe.Add(a, uint32(bN)))
	if lI != i {
		goto bK
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if eA == base.I32_trunc_sat_f64_u(f) {
		H = bM
		goto m
	}
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eA)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c2
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iw
	lJ = Fn1850(m, b+1024, b+1008)
	a = m.M
	if lJ != 0 {
		H = bM
		goto m
	}
bK:
	ey = ae + 1
	goto bH
R:
	lA = Fn1747(m, ar)
	a = m.M
	aH = lA
	goto Q
bz:
	ar = base.F64_convert_i32_s(int32(10) << (uint(aG) % 32))
	goto bA
bL:
	ev = aI + 1
	*(*uint16)(unsafe.Add(a, uint32(eu))) = uint16(ev)
	bJ = ev
	goto bG
S:
	eq = ad + 1
	goto bE
bF:
	eu = bI + ad>>3*20 + ad<<1&14
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(eu))))
	if lD == 0 {
		goto bL
	}
	goto S
bI:
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(ex+ae>>3*20+ae<<1&14))))
	bL = lH
	goto bJ
bu:
	lK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Q = base.F64_add(base.F64_div(base.F64_convert_i32_s(H-lK), float64(20)), float64(1))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto bM
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) != 0 {
		o = base.I32_trunc_sat_f64_s(Q)
		goto f
	}
bM:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto bN
	}
	eB = 2147483647
bO:
	if base.F64_ne(Q, Q) != 0 {
		goto bP
	}
	eC = eB
bQ:
	o = eC
	goto f
bN:
	eB = -2147483648
	goto bO
bP:
	eC = 0
	goto bQ
bs:
	if aD != 1 {
		goto bR
	}
	o = 0
	goto f
bt:
	lL = *(*int32)(unsafe.Add(a, _consts[57]))
	lM = *(*int32)(unsafe.Add(a, uint32(n+lL+aD*24)+8))
	aJ = lM + n + 17
	eE = eD
bS:
	lN = *(*int32)(unsafe.Add(a, uint32(aJ+-5)))
	if lN != base.I32_trunc_sat_f64_u(f) {
		goto bT
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if lO&255 == 5 {
		goto bU
	}
bT:
	eF = eE + -1
	if eF != 0 {
		aJ = aJ + 12
		eE = eF
		goto bS
	}
	o = 0
	goto f
bU:
	d = f
	j = h
	c = i
	z = r
	s = 1
	goto h
bR:
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[57]))
	eI = aD * 24
	eJ = eH + eI
	eK = n + eJ
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(eK)+6)))
	if 11 < uint32(aK) {
		goto bV
	}
	if aK == 0 {
		o = eG
		goto f
	}
	lP = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	bO = n + lP + 8
	bP = 0
bW:
	lQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if lQ == i {
		goto bX
	}
	eL = bP + 1
	if aK != eL {
		bO = bO + 12
		bP = eL
		goto bW
	}
	o = 0
	goto f
T:
	lS = *(*int32)(unsafe.Add(a, uint32(n+eO+eI)+8))
	eP = n + lS + eN*12
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if eQ != base.I32_trunc_sat_f64_u(f) {
		goto bY
	}
	d = f
	j = h
	c = i
	z = r
	s = 0
	goto h
bX:
	eN = bP + 1
	eO = eH
	goto T
bV:
	eM = Fn942(m, eJ, aK, i)
	a = m.M
	if eM == 0 {
		o = eG
		goto f
	}
	lR = *(*int32)(unsafe.Add(a, _consts[57]))
	eN = eM
	eO = lR
	goto T
bY:
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(eP+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c3
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iy
	eR = 0
	lT = Fn1850(m, b+1072, b+1056)
	a = m.M
	if lT == eR {
		o = eR
		goto f
	}
	d = f
	j = h
	c = i
	z = r
	s = 0
	goto h
t:
	bR = x + aL
	l5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if uint32(l5) <= uint32(p) {
		goto U
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if uint32(l6) <= uint32(p) {
		goto U
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	iI = *(*int64)(unsafe.Add(a, uint32(x+l7+p<<3)))
	if iI != 0 {
		goto bZ
	}
U:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iK
	Fn709(m, b+1696, b+896)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	or = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(or, float64(0)) == 0 {
		iL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iL
		iM = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = iM
		goto b
	}
bZ:
	eS = 2147483647
	if uint32(aL) < uint32(eS) {
		goto b0
	}
	k = eS
b1:
	eT = p + 1
	eU = Fn1833(m, k, eT)
	a = m.M
	eV = 2147483647
	if uint32(eU) < uint32(eV) {
		goto b2
	}
	eW = eV
b3:
	eX = x + k
	l9 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if p < l9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = eT
b4:
	eY = eW + p<<3
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eZ = base.I32_wrap_i64(c6)
	if eZ != 1 {
		goto v
	}
	if c6 == 1 {
		e0 = l3
		goto b5
	}
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iO
	Fn489(m, b+1696, b+880)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	e0 = b + 1696
b5:
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c7
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bj
	os = *(*float64)(unsafe.Add(a, uint32(e0)))
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	af = b + 864
	I = b + 848
	mb = m.G0
	y = mb - 32
	m.G0 = y
	c8 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if c8 != bj {
		goto b6
	}
	iR = *(*int64)(unsafe.Add(a, uint32(I)+8))
	ot = *(*float64)(unsafe.Add(a, uint32(af)))
	ou = *(*float64)(unsafe.Add(a, uint32(I)))
	aM = base.B2i32(iR == 1) & base.F64_eq(ot, ou)
w:
	m.G0 = y + 32
	if base.F64_ne(base.F64_div(float64(1), os), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	if aM == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(x+eY))) = -2243003720663040
V:
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i1
	goto b
b0:
	k = aL
	goto b1
b2:
	eW = eU
	goto b3
v:
	iW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iX
	aN = b + 832
	c9 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	da = c9 + -1
	if 3 < uint64(da) {
		goto W
	}
	switch base.I32_wrap_i64(da) {
	default:
	case 1, 2:
		goto W
	case 3:
		goto b7
	}
	db = *(*int64)(unsafe.Add(a, uint32(aN)))
	if 18444492273895866367 < uint64(db) {
		goto b8
	}
	dc = db
b9:
	bk = dc
X:
	*(*int64)(unsafe.Add(a, uint32(x+eY))) = bk
	if uint32(eZ) < 3 {
		goto V
	}
	mf = 72
	if k == 0 {
		goto i
	}
	mg = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[59]))
	if e6 == mg {
		goto i
	}
	if uint32(k) < uint32(e6) {
		goto ca
	}
	mh = *(*int32)(unsafe.Add(a, _consts[60]))
	e7 = int32(uint32(k) >> 5)
	e8 = mh + e7&134217472 + e7&224
	iY = *(*int64)(unsafe.Add(a, uint32(e8)))
	iZ = *(*int64)(unsafe.Add(a, uint32(e8)+16))
	if iY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(iZ^-1) == 0 {
		goto cb
	}
ca:
	mi = *(*int32)(unsafe.Add(a, _consts[61]))
	mj = 1
	*(*uint8)(unsafe.Add(a, uint32(mi+int32(uint32(k)>>9)))) = uint8(mj)
cb:
	mk = *(*int32)(unsafe.Add(a, _consts[16]))
	e9 = mk + int32(uint32(k)>>4)
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	if fa == 72 {
		goto i
	}
	if fa == 246 {
		goto i
	}
	ml = *(*int32)(unsafe.Add(a, _consts[62]))
	bT = int32(uint32(k) >> 13)
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ml+bT))))
	switch mm + -1 {
	case 0:
		goto cc
	case 1:
		goto cd
	default:
	}
i:
	goto V
b6:
	e1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e2 = base.I32_wrap_i64(c8)
	if e2&-129 != 67 {
		goto ce
	}
	if e1&-129 == 67 {
		iS = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = iS
		iT = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = iT
		iU = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(y))) = iU
		iV = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = iV
		mc = Fn1850(m, y+16, y)
		a = m.M
		aM = mc
		goto w
	}
ce:
	if e2 != e1 {
		aM = 0
		goto w
	}
	ov = *(*float64)(unsafe.Add(a, uint32(af)))
	ow = *(*float64)(unsafe.Add(a, uint32(I)))
	aM = base.B2i32(base.I32_trunc_sat_f64_u(ov) == base.I32_trunc_sat_f64_u(ow))
	goto w
Y:
	bk = c9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g2)) | -2251799813685248
	goto X
W:
	ox = *(*float64)(unsafe.Add(a, uint32(aN)))
	g2 = ox
	goto Y
b7:
	B = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.F64_ge(B, float64(0)) == 0 {
		goto cf
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		g2 = B
		goto Y
	}
cf:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	e5 = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
cg:
	bk = base.I64_extend_i32_u(e5) | -2212217395085312
	goto X
b8:
	dc = 9221120237041090560
	goto b9
Z:
	md = 0
	e3 = Fn1738(m, md, 4)
	a = m.M
	me = *(*int32)(unsafe.Add(a, _consts[10]))
	bS = e3 + me
	dd = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(bS))) = base.F64_lt(B, float64(0))
	if uint64(dd) < 4294967296 {
		goto ch
	}
	e4 = 2
ci:
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = e4
	e5 = e3
	goto cg
ch:
	e4 = 1
	goto ci
aa:
	*(*uint8)(unsafe.Add(a, uint32(e9))) = uint8(mf)
	goto i
cd:
	if k&8191 != 0 {
		goto i
	}
	goto aa
cc:
	mn = 0
	mo = *(*int32)(unsafe.Add(a, _consts[63]))
	bU = mo + bT*12
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	if mp&8 == mn {
		fb = bT
		goto cj
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	fb = mq
cj:
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	ms = base.I32_rem_u_s(k-fb<<13, mr)
	if ms == 0 {
		goto aa
	}
	goto i
ab:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kV
	cs = *(*int32)(unsafe.Add(a, _consts[10]))
	oL = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	q = base.I32_trunc_sat_f64_u(oL)
	gP = cs + q
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hb = *(*float64)(unsafe.Add(a, uint32(l3)))
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(gP)+6)))
	if n1 != 0 {
		goto ck
	}
	gR = cs + gQ + aq*20
	*(*uint8)(unsafe.Add(a, uint32(gR)+17)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(gR)+8)) = hb
cl:
	if uint32(base.I32_wrap_i64(br)) < 3 {
		goto g
	}
	n2 = 7
	if q == 0 {
		goto g
	}
	n3 = 0
	gU = *(*int32)(unsafe.Add(a, _consts[59]))
	if gU == n3 {
		goto g
	}
	if uint32(q) < uint32(gU) {
		goto cm
	}
	n4 = *(*int32)(unsafe.Add(a, _consts[60]))
	gV = int32(uint32(q) >> 5)
	gW = n4 + gV&134217472 + gV&224
	kW = *(*int64)(unsafe.Add(a, uint32(gW)))
	kX = *(*int64)(unsafe.Add(a, uint32(gW)+16))
	if kW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(kX^-1) == 0 {
		goto cn
	}
cm:
	n5 = *(*int32)(unsafe.Add(a, _consts[61]))
	n6 = 1
	*(*uint8)(unsafe.Add(a, uint32(n5+int32(uint32(q)>>9)))) = uint8(n6)
cn:
	n7 = *(*int32)(unsafe.Add(a, _consts[16]))
	gX = n7 + int32(uint32(q)>>4)
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	if gY == 7 {
		goto g
	}
	if gY == 246 {
		goto g
	}
	n8 = *(*int32)(unsafe.Add(a, _consts[62]))
	ct = int32(uint32(q) >> 13)
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(n8+ct))))
	switch n9 + -1 {
	case 0:
		goto co
	case 1:
		goto cp
	default:
	}
g:
	kY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kZ
	goto b
j:
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kH
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dx
	gO = base.I32_wrap_i64(dx)
	if gO == 7 {
		goto ac
	}
	if gO != 33 {
		goto cq
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kJ
	Fn501(m, b+1696, b+176)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(dy+-1) {
		goto cr
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	g8 = float64(0)
	bb = base.F64_convert_i32_u(base.F64_gt(g7, g8) | base.F64_lt(g7, g8) ^ 1)
x:
	if base.F64_eq(bb, float64(0)) != 0 {
		goto ad
	}
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kP
	goto b
q:
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jD
	m7 = *(*int32)(unsafe.Add(a, _consts[57]))
	oD = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fT = g + base.I32_trunc_sat_f64_u(oD)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(fT)+6)))
	if b9 != 0 {
		goto cs
	}
	fU = fT + 12
ct:
	m8 = *(*int32)(unsafe.Add(a, uint32(fU)))
	ak = aX + -1
	if b9 != 0 {
		goto cu
	}
	fV = 20
cv:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(g+m8+ak*fV+16))))
	if fW&1 == 0 {
		goto cw
	}
	oE = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fX = g + base.I32_trunc_sat_f64_u(oE)
	m9 = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	na = int32(*(*uint16)(unsafe.Add(a, uint32(fX)+6)))
	if na != 0 {
		goto cx
	}
	fY = ak*20 + 8
cy:
	fZ = *(*int32)(unsafe.Add(a, uint32(g+fY+m9)+4))
	if fZ != 0 {
		goto cz
	}
	jE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jF
	goto b
cA:
	aX = b5 + 1
	goto q
ae:
	if b8 != 0 {
		aX = b8
		goto q
	}
	goto d
af:
	if base.F64_lt(R, float64(0)) != 0 {
		goto cB
	}
	fL = 2147483647
cC:
	if base.F64_ne(R, R) != 0 {
		goto cD
	}
	fM = fL
cE:
	b8 = fM
	goto ae
aU:
	if s == 0 {
		goto cF
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if fA == 0 {
		goto d
	}
	mL = 0
	mM = *(*int32)(unsafe.Add(a, _consts[57]))
	mN = *(*int32)(unsafe.Add(a, uint32(g+mM+aO*24)+8))
	aU = mN + g + 17
	b5 = mL
cG:
	mO = *(*int32)(unsafe.Add(a, uint32(aU+-5)))
	if mO != base.I32_trunc_sat_f64_u(d) {
		goto cH
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if mP&255 == 5 {
		goto cA
	}
cH:
	fB = b5 + 1
	if fA != fB {
		aU = aU + 12
		b5 = fB
		goto cG
	}
	goto d
k:
	if K == 0 {
		goto d
	}
	mK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	R = base.F64_add(base.F64_div(base.F64_convert_i32_s(K-mK), float64(20)), float64(1))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto af
	}
	b8 = base.I32_trunc_sat_f64_s(R)
	goto ae
aV:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if fi&8 != 0 {
		goto cI
	}
	if bV < 1 {
		goto d
	}
	ah = ag
cJ:
	bW = g + ah
	mw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if mw != c {
		goto cK
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	if fj == base.I32_trunc_sat_f64_u(d) {
		K = ah
		goto k
	}
	de = int64(*(*uint8)(unsafe.Add(a, uint32(bW+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fj)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = de
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i3
	mx = Fn1850(m, b+736, b+720)
	a = m.M
	if mx != 0 {
		K = ah
		goto k
	}
cK:
	fk = ah + 20
	if fk < fc {
		ah = fk
		goto cJ
	}
	goto d
aW:
	ff = fd
	goto aX
cI:
	if fi&32 == 0 {
		goto cL
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i5
	fl = b + 1696
	my = 0
	fm = *(*int32)(unsafe.Add(a, _consts[10]))
	oy = *(*float64)(unsafe.Add(a, uint32(b+784)))
	aQ = fm + base.I32_trunc_sat_f64_u(oy)
	mz = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	bX = fm + mz
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+19)))
	aR = bY & 31
	fn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fo = int32(1) << (uint(bY) % 32)
	if fo < 16 {
		aS = my
		goto ag
	}
	if 15 < uint32(aR) {
		goto cM
	}
	as = base.F64_convert_i32_u(int32(5) << (uint(aR) % 32))
cN:
	if base.F64_gt(as, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(as, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	aS = base.I32_trunc_sat_f64_s(as)
ag:
	bZ = int32(int64(bX) + int64(int32(20)<<(uint(bY)%32)))
	if aS == 0 {
		goto cO
	}
	base.MemoryFill(m, bZ, int32(0), aS)
cO:
	if fn < 1 {
		goto cP
	}
	aT = 0
cQ:
	mB = *(*int32)(unsafe.Add(a, uint32(bX+aT*20)))
	fp = mB
cR:
	ai = fp & int32(int64(int32(2)<<(uint(aR)%32))+int64(int32(-1)))
	if fo < 32769 {
		goto cS
	}
	fq = 2
	fr = bZ + int32(uint32(ai)>>(uint(fq)%32))*20 + ai<<(uint(fq)%32)&12
	mC = *(*int32)(unsafe.Add(a, uint32(fr)))
	if mC != 0 {
		goto ai
	}
	fs = aT + 1
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	b0 = fs
cT:
	if b0 != fn {
		aT = b0
		goto cQ
	}
cP:
	df = 0
	*(*int64)(unsafe.Add(a, uint32(fl))) = df
	*(*int64)(unsafe.Add(a, uint32(fl)+8)) = df
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	mF = mE & 223
	*(*uint8)(unsafe.Add(a, uint32(aQ)+4)) = uint8(mF)
cL:
	fv = g + ag
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+19)))
	fw = int32(int64(fv) + int64(int32(20)<<(uint(b1)%32)))
	fx = c
cU:
	aj = fx & int32(int64(int32(2)<<(uint(b1)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b1)%32) < 32769 {
		goto cV
	}
	fy = 2
	mG = *(*int32)(unsafe.Add(a, uint32(fw+int32(uint32(aj)>>(uint(fy)%32))*20+aj<<(uint(fy)%32)&12)))
	b2 = mG
cW:
	if b2 == 0 {
		goto d
	}
	b3 = ag + -20 + b2*20
	b4 = g + b3
	mI = *(*int32)(unsafe.Add(a, uint32(b4)))
	if mI != c {
		goto cX
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if fz == base.I32_trunc_sat_f64_u(d) {
		K = b3
		goto k
	}
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(b4)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fz)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dg
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i7
	mJ = Fn1850(m, b+768, b+752)
	a = m.M
	if mJ != 0 {
		K = b3
		goto k
	}
cX:
	fx = aj + 1
	goto cU
ah:
	mA = Fn1747(m, as)
	a = m.M
	aS = mA
	goto ag
cM:
	as = base.F64_convert_i32_s(int32(10) << (uint(aR) % 32))
	goto cN
cY:
	fu = aT + 1
	*(*uint16)(unsafe.Add(a, uint32(ft))) = uint16(fu)
	b0 = fu
	goto cT
ai:
	fp = ai + 1
	goto cR
cS:
	ft = bZ + ai>>3*20 + ai<<1&14
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(ft))))
	if mD == 0 {
		goto cY
	}
	goto ai
cV:
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(fw+aj>>3*20+aj<<1&14))))
	b2 = mH
	goto cW
cF:
	if aO == 1 {
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, _consts[57]))
	fD = aO * 24
	fE = fC + fD
	fF = g + fE
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(fF)+6)))
	if 11 < uint32(aV) {
		goto cZ
	}
	if aV == 0 {
		goto d
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	b6 = g + mQ + 8
	b7 = 0
c0:
	mR = *(*int32)(unsafe.Add(a, uint32(b6)))
	if mR == c {
		goto c1
	}
	fG = b7 + 1
	if aV != fG {
		b6 = b6 + 12
		b7 = fG
		goto c0
	}
	goto d
aj:
	mT = *(*int32)(unsafe.Add(a, uint32(g+fI+fD)+8))
	fJ = g + mT + aW*12
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK == base.I32_trunc_sat_f64_u(d) {
		aX = aW
		goto q
	}
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(fJ+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fK)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dh
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i9
	mU = Fn1850(m, b+816, b+800)
	a = m.M
	if mU == 0 {
		goto d
	}
	aX = aW
	goto q
c1:
	aW = b7 + 1
	fI = fC
	goto aj
cZ:
	fH = Fn942(m, fE, aV, c)
	a = m.M
	if fH == 0 {
		goto d
	}
	mS = *(*int32)(unsafe.Add(a, _consts[57]))
	aW = fH
	fI = mS
	goto aj
cB:
	fL = -2147483648
	goto cC
cD:
	fM = 0
	goto cE
a0:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dk
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ji
	fP = base.I32_wrap_i64(dk)
	if fP == 7 {
		goto ak
	}
	if fP != 33 {
		goto c2
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jk
	Fn799(m, b+1680, b+656)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	oA = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bl = jl
	g3 = oA
c3:
	if base.I32_wrap_i64(bl) == 0 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = g3
c4:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jq
	goto a2
K:
	mY = *(*int32)(unsafe.Add(a, _consts[10]))
	oz = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fO = mY + base.I32_trunc_sat_f64_u(oz)
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(fO)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jf
	mZ = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(mZ)
	goto L
a1:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = je
	Fn797(m, b+1696, b+608)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if mX == 7 {
		goto K
	}
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dj
	goto L
al:
	Fn714(m, b+1696, v)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto c4
ak:
	m3 = *(*int32)(unsafe.Add(a, _consts[10]))
	oB = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fQ = m3 + base.I32_trunc_sat_f64_u(oB)
	jo = int64(*(*uint8)(unsafe.Add(a, uint32(fQ)+5)))
	m4 = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	bl = jo
	g3 = base.F64_convert_i32_s(m4)
	goto c3
c2:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jn
	Fn797(m, b+1696, b+640)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if m2 != 7 {
		goto al
	}
	goto ak
a3:
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dl
	dm = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dm
	ju = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dl
	fR = Fn1850(m, b+592, b+576)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if base.I32_wrap_i64(av) != 7 {
		goto c5
	}
	oC = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(oC) == 0 {
		W = av
		goto M
	}
	if fR == 0 {
		W = av
		goto M
	}
c6:
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fS < 6 {
		goto am
	}
	if fS&-129 == 67 {
		goto am
	}
	jw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jz
	Fn801(m, b+1696, b+560, b+544)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
am:
	jA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jB
	goto b
c5:
	if fR == 0 {
		bm = av
		goto a4
	}
	goto c6
cw:
	if fW&8 != 0 {
		aq = ak
		goto ab
	}
	jN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jO
	goto b
cs:
	fU = g + m7 + b9*24 + 8
	goto ct
cu:
	fV = 12
	goto cv
cx:
	fY = ak<<3 + ak&-8 + 8
	goto cy
cz:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(fZ)
	dn = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dn
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jK
	Fn1159(m, b+1696, b+704, b+688, b+672)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jM
	goto b
N:
	L = base.I32_trunc_sat_f64_u(d)
	f1 = 2147483647
	if uint32(L) < uint32(f1) {
		goto c7
	}
	f2 = f1
c8:
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	dp = do
	cA = g5
c9:
	ca = base.I32_trunc_sat_f64_u(cA)
	if ca == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(z)))
	N = e + ca
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if aY != 0 {
		goto da
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cA
	ne = *(*int32)(unsafe.Add(a, uint32(N)))
	cb = ne * 20
	al = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f3 = cb + al
	if base.I32_wrap_i64(u) != 5 {
		goto db
	}
	if cb < 1 {
		goto c
	}
	aZ = al
dc:
	f4 = e + aZ
	nf = *(*int32)(unsafe.Add(a, uint32(f4+4)))
	if nf != f2 {
		goto dd
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(f4+18))))
	if ng&255 == 5 {
		O = aZ
		goto o
	}
dd:
	f5 = aZ + 20
	if f5 < f3 {
		aZ = f5
		goto dc
	}
c:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = du
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ka
	gC = base.I32_wrap_i64(du)
	if gC == 7 {
		goto an
	}
	if gC != 33 {
		goto de
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kc
	Fn799(m, b+1680, b+288)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
ao:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kg
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bn
	gE = base.I32_wrap_i64(bn)
	if gE == 7 {
		bp = bn
		goto ap
	}
	if gE != 33 {
		goto df
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ko
	Fn800(m, b+1696, b+256, b+240, b+224, b+208)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kq
	goto b
a6:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j0
	Fn797(m, b+1600, b+464)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	oF = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	do = j1
	g5 = oF
	goto N
c7:
	f2 = L
	goto c8
aq:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kv
	nM = *(*int32)(unsafe.Add(a, _consts[57]))
	oI = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gH = e + base.I32_trunc_sat_f64_u(oI)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(gH)+6)))
	if cq != 0 {
		goto dg
	}
	gI = gH + 12
dh:
	nN = *(*int32)(unsafe.Add(a, uint32(gI)))
	if cq != 0 {
		goto di
	}
	gJ = 20
dj:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(e+nN+ap*gJ+16))))
	if gK&1 == 0 {
		goto dk
	}
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gL = e + base.I32_trunc_sat_f64_u(oJ)
	nO = *(*int32)(unsafe.Add(a, uint32(gL)+12))
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(gL)+6)))
	if nP != 0 {
		goto dl
	}
	gM = ap*20 + 8
dm:
	gN = *(*int32)(unsafe.Add(a, uint32(e+gM+nO)+4))
	if gN != 0 {
		goto dn
	}
	kw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kx
	goto b
y:
	ap = cp + -1
	goto aq
ar:
	if co != 0 {
		cp = co
		goto y
	}
	goto c
as:
	if base.F64_lt(S, float64(0)) != 0 {
		goto do
	}
	gA = 2147483647
dp:
	if base.F64_ne(S, S) != 0 {
		goto dq
	}
	gB = gA
dr:
	co = gB
	goto ar
da:
	if base.I32_wrap_i64(u) != 5 {
		goto ds
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if gp == 0 {
		goto c
	}
	nw = 0
	nx = *(*int32)(unsafe.Add(a, _consts[57]))
	ny = *(*int32)(unsafe.Add(a, uint32(e+nx+aY*24)+8))
	a4 = e + 17 + ny
	cl = nw
dt:
	nz = *(*int32)(unsafe.Add(a, uint32(a4+-5)))
	if nz != L {
		goto du
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if nA&255 == 5 {
		ap = cl
		goto aq
	}
du:
	gq = cl + 1
	if gp != gq {
		a4 = a4 + 12
		cl = gq
		goto dt
	}
	goto c
o:
	if O == 0 {
		goto c
	}
	nv = *(*int32)(unsafe.Add(a, uint32(N)+12))
	S = base.F64_add(base.F64_div(base.F64_convert_i32_s(O-nv), float64(20)), float64(1))
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto as
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto as
	}
	co = base.I32_trunc_sat_f64_s(S)
	goto ar
db:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if f6&8 != 0 {
		goto dv
	}
	if cb < 1 {
		goto c
	}
	am = al
dw:
	cc = e + am
	nh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if nh != c {
		goto dx
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	if f7 == L {
		O = am
		goto o
	}
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(cc+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(f7)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dq
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j3
	ni = Fn1850(m, b+368, b+352)
	a = m.M
	if ni != 0 {
		O = am
		goto o
	}
dx:
	f8 = am + 20
	if f8 < f3 {
		am = f8
		goto dw
	}
	goto c
dv:
	if f6&32 == 0 {
		goto dy
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j5
	f9 = b + 1696
	nj = 0
	ga = *(*int32)(unsafe.Add(a, _consts[10]))
	oG = *(*float64)(unsafe.Add(a, uint32(b+416)))
	a0 = ga + base.I32_trunc_sat_f64_u(oG)
	nk = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	cd = ga + nk
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+19)))
	a1 = ce & 31
	gb = *(*int32)(unsafe.Add(a, uint32(a0)))
	gc = int32(1) << (uint(ce) % 32)
	if gc < 16 {
		a2 = nj
		goto at
	}
	if 15 < uint32(a1) {
		goto dz
	}
	at = base.F64_convert_i32_u(int32(5) << (uint(a1) % 32))
dA:
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto au
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto au
	}
	a2 = base.I32_trunc_sat_f64_s(at)
at:
	cf = int32(int64(cd) + int64(int32(20)<<(uint(ce)%32)))
	if a2 == 0 {
		goto dB
	}
	base.MemoryFill(m, cf, int32(0), a2)
dB:
	if gb < 1 {
		goto dC
	}
	a3 = 0
dD:
	nm = *(*int32)(unsafe.Add(a, uint32(cd+a3*20)))
	gd = nm
dE:
	an = gd & int32(int64(int32(2)<<(uint(a1)%32))+int64(int32(-1)))
	if gc < 32769 {
		goto dF
	}
	ge = 2
	gf = cf + int32(uint32(an)>>(uint(ge)%32))*20 + an<<(uint(ge)%32)&12
	nn = *(*int32)(unsafe.Add(a, uint32(gf)))
	if nn != 0 {
		goto av
	}
	gg = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	cg = gg
dG:
	if cg != gb {
		a3 = cg
		goto dD
	}
dC:
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(f9))) = dr
	*(*int64)(unsafe.Add(a, uint32(f9)+8)) = dr
	np = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	nq = np & 223
	*(*uint8)(unsafe.Add(a, uint32(a0)+4)) = uint8(nq)
dy:
	gj = e + al
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+19)))
	gk = int32(int64(gj) + int64(int32(20)<<(uint(ch)%32)))
	gl = c
dH:
	ao = gl & int32(int64(int32(2)<<(uint(ch)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ch)%32) < 32769 {
		goto dI
	}
	gm = 2
	nr = *(*int32)(unsafe.Add(a, uint32(gk+int32(uint32(ao)>>(uint(gm)%32))*20+ao<<(uint(gm)%32)&12)))
	ci = nr
dJ:
	if ci == 0 {
		goto c
	}
	cj = al + -20 + ci*20
	ck = e + cj
	nt = *(*int32)(unsafe.Add(a, uint32(ck)))
	if nt != c {
		goto dK
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if gn == L {
		O = cj
		goto o
	}
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(ck)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(gn)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ds
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j7
	nu = Fn1850(m, b+400, b+384)
	a = m.M
	if nu != 0 {
		O = cj
		goto o
	}
dK:
	gl = ao + 1
	goto dH
au:
	nl = Fn1747(m, at)
	a = m.M
	a2 = nl
	goto at
dz:
	at = base.F64_convert_i32_s(int32(10) << (uint(a1) % 32))
	goto dA
dL:
	gi = a3 + 1
	*(*uint16)(unsafe.Add(a, uint32(gh))) = uint16(gi)
	cg = gi
	goto dG
av:
	gd = an + 1
	goto dE
dF:
	gh = cf + an>>3*20 + an<<1&14
	no = int32(*(*uint16)(unsafe.Add(a, uint32(gh))))
	if no == 0 {
		goto dL
	}
	goto av
dI:
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(gk+ao>>3*20+ao<<1&14))))
	ci = ns
	goto dJ
ds:
	if aY == 1 {
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, _consts[57]))
	gs = aY * 24
	gt = gr + gs
	gu = e + gt
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(gu)+6)))
	if 11 < uint32(a5) {
		goto dM
	}
	if a5 == 0 {
		goto c
	}
	nB = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	cm = e + nB + 8
	cn = 0
dN:
	nC = *(*int32)(unsafe.Add(a, uint32(cm)))
	if nC == c {
		goto dO
	}
	gv = cn + 1
	if a5 != gv {
		cm = cm + 12
		cn = gv
		goto dN
	}
	goto c
aw:
	nE = *(*int32)(unsafe.Add(a, uint32(e+gx+gs)+8))
	gy = e + nE + a6*12
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	if gz == L {
		cp = a6
		goto y
	}
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(gy+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(gz)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dt
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j9
	nF = Fn1850(m, b+448, b+432)
	a = m.M
	if nF == 0 {
		goto c
	}
	cp = a6
	goto y
dO:
	a6 = cn + 1
	gx = gr
	goto aw
dM:
	gw = Fn942(m, gt, a5, c)
	a = m.M
	if gw == 0 {
		goto c
	}
	nD = *(*int32)(unsafe.Add(a, _consts[57]))
	a6 = gw
	gx = nD
	goto aw
do:
	gA = -2147483648
	goto dp
dq:
	gB = 0
	goto dr
an:
	oH = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	gD = e + base.I32_trunc_sat_f64_u(oH)
	kf = int64(*(*uint8)(unsafe.Add(a, uint32(gD)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kf
	nJ = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(nJ)
	goto ao
de:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ke
	Fn797(m, b+1696, b+272)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if nI == 7 {
		goto an
	}
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dv
	goto ao
ap:
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	gF = base.I32_trunc_sat_f64_u(g6)
	if gF == ca {
		goto j
	}
	gG = 0
	if base.B2i32(bp == 7)&base.B2i32(gF == gG) == gG {
		dp = bp
		cA = g6
		goto c9
	}
	goto j
df:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ks
	Fn797(m, b+1696, b+192)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bo
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kt
	if bo == 0 {
		goto j
	}
	bp = bo
	goto ap
dk:
	if gK&8 != 0 {
		goto j
	}
	kF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kG
	goto b
dg:
	gI = e + nM + cq*24 + 8
	goto dh
di:
	gJ = 12
	goto dj
dl:
	gM = ap<<3 + ap&-8 + 8
	goto dm
dn:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(gN)
	dw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dw
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kC
	Fn1159(m, b+1696, b+336, b+320, b+304)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kE
	goto b
ad:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kT
	nZ = Fn502(m, b+128, b+112, c, 14)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	aq = nZ
	goto ab
ac:
	nX = *(*int32)(unsafe.Add(a, _consts[10]))
	oK = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(nX+base.I32_trunc_sat_f64_u(oK))+4)))
	bb = base.F64_convert_i32_u(nY & 1)
	goto x
cq:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kN
	Fn797(m, b+1680, b+144)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	nW = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if nW != 7 {
		goto ad
	}
	goto ac
cr:
	if base.B2i32(dy == 0) != 0 {
		bb = base.F64_convert_i32_u(int32(1))
		goto x
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kL
	cr = b + 160
	bq = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	if bq != 1 {
		goto dP
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(cr)))
	ha = float64(0)
	a7 = base.F64_gt(g9, ha) | base.F64_lt(g9, ha)
z:
	bb = base.F64_convert_i32_u(base.B2i32(a7 == 0))
	goto x
dP:
	cB = *(*float64)(unsafe.Add(a, uint32(cr)))
	if bq&-129 == 67 {
		nS = 0
		nT = *(*int32)(unsafe.Add(a, _consts[10]))
		nU = *(*int32)(unsafe.Add(a, uint32(nT+base.I32_trunc_sat_f64_u(cB))))
		a7 = base.B2i32(nU != nS)
		goto z
	}
	if bq == 4 {
		a7 = base.F64_ne(cB, float64(0))
		goto z
	}
	a7 = base.B2i32(base.I32_trunc_sat_f64_u(cB) != 0)
	goto z
ck:
	gS = cs + gQ
	gT = aq << 3
	*(*float64)(unsafe.Add(a, uint32(gS+gT+aq&-8+8))) = hb
	*(*uint8)(unsafe.Add(a, uint32(gS+aq+gT&-64))) = uint8(br)
	goto cl
ax:
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(n2)
	goto g
cp:
	if q&8191 != 0 {
		goto g
	}
	goto ax
co:
	oa = 0
	ob = *(*int32)(unsafe.Add(a, _consts[63]))
	cu = ob + ct*12
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+2)))
	if oc&8 == oa {
		gZ = ct
		goto dQ
	}
	od = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	gZ = od
dQ:
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	of = base.I32_rem_u_s(q-gZ<<13, oe)
	if of == 0 {
		goto ax
	}
	goto g
	goto g
}
func Fn990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, J, j, a8, a9, ba, bb, ah, ai, bc, bd, be, bf, aj, bg, bh int64
	var bi, bj, bk, bl, bm, bn, ak, l, bo, bp, bq, br, al, bs, bt, bu int64
	var K, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, am, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, an, bU, bV, bW, L int64
	var bX, bY, bZ, ao, ap, b0, b1, b2, b3, aq, b4, b5, b6, b7, b8 int64
	var b9, b, N, ca, cb, cc, cd, ce, cf, cg, ch, ci, k, c, cj, x int32
	var ar, as, O, at, au, P, Q, ck, o, cl, cm, av, R, aw, cn, ax int32
	var ay, az, co, aA, aB, S, cp, aC, aD, cq, aE, aF, cr, cs, ct, aG int32
	var cu, cv, T, cw, cx, cy, U, cz, cA, aH, cB, cC, cD, aI, p, y int32
	var V, W, X, aJ, aK, cE, cF, Y, q, aL, aM, z, cG, cH, cI, aN int32
	var r, cJ, cK, cL, aO, cM, cN, cO, aP, A, cP, aQ, B, cQ, aR, s int32
	var C, Z, aa, ab, aS, aT, cR, cS, ac, cT, cU, cV, cW, cX int32
	var cY, n, cZ, c0, t, ad, aU, aV, D, E, aW, g, c1, c2, u, ae float64
	var aX, aY, F, G, aZ, e, af, a0, h, c3, c4, H, v, i, f, c5 float64
	var a1, a2, a3, w, ag, I, c6, a4, a5, a6, a7 float64
	d = 0
	b9 = m.G0
	b = b9 - 672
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == d {
		goto k
	}
	if J != 7 {
		goto F
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		goto k
	}
F:
	N = base.I32_wrap_i64(J)
	if uint32(N+-1) < 2 {
		goto l
	}
	if N == 195 {
		goto l
	}
	if N != 67 {
		goto G
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	Fn896(m, b+496, b+480, b+464, b+448)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
H:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	Fn790(m, b+656, b+432)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+656))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cc != 1 {
		goto I
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = cZ
J:
	ad = float64(0)
	if base.F64_gt(t, ad)|base.F64_lt(t, ad) != 1 {
		E = ad
		goto m
	}
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		D = t
		goto K
	}
	aU = float64(0)
	aV = base.F64_trunc(t)
	if base.F64_eq(aV, aU) != 0 {
		E = aU
		goto m
	}
	D = aV
K:
	if base.F64_lt(D, float64(0)) != 0 {
		goto L
	}
	E = D
m:
	if base.F64_gt(E, n) == 0 {
		g = E
		goto e
	}
	g = n
e:
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = n
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf != 1 {
		goto N
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = c1
O:
	ae = float64(0)
	if base.F64_gt(u, ae)|base.F64_lt(u, ae) != 1 {
		G = ae
		goto n
	}
	if base.F64_eq(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		F = u
		goto P
	}
	aX = float64(0)
	aY = base.F64_trunc(u)
	if base.F64_eq(aY, aX) != 0 {
		G = aX
		goto n
	}
	F = aY
P:
	if base.F64_lt(F, float64(0)) != 0 {
		goto Q
	}
	G = F
n:
	if base.F64_gt(G, n) == 0 {
		e = G
		goto f
	}
M:
	e = n
f:
	af = float64(0)
	a0 = base.F64_sub(e, g)
	if base.F64_lt(a0, af) != 0 {
		goto R
	}
	h = a0
S:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = h
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	Fn513(m, b+592, b+384, b+368)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if ci != 72 {
		goto g
	}
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+600)))
	if bj != 72 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = base.I32_trunc_sat_f64_u(c3)
	cj = *(*int32)(unsafe.Add(a, uint32(k+c)+12))
	if cj != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	x = base.I32_trunc_sat_f64_u(c4)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(x)
	H = base.F64_convert_i32_u(c)
	if base.F64_le(e, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_gt(h, float64(0)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto o
	}
	O = base.I32_trunc_sat_f64_s(g)
T:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto p
	}
	P = base.I32_trunc_sat_f64_s(e)
U:
	if P <= O {
		goto V
	}
	Q = k + x
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = O
W:
	if uint32(ck) <= uint32(o) {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cl) <= uint32(o) {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bk = *(*int64)(unsafe.Add(a, uint32(k+cm+o<<3)))
	if bk == 0 {
		goto c
	}
	av = o + 1
	if av < o {
		goto X
	}
	R = av
Y:
	if R < P {
		o = R
		goto W
	}
V:
	aw = 0
	cn = Fn1833(m, x, aw)
	a = m.M
	if base.F64_gt(h, float64(-2.147483649e+09)) == aw {
		goto q
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto q
	}
	az = base.I32_trunc_sat_f64_s(h)
Z:
	co = Fn1833(m, c, az)
	a = m.M
	v = base.F64_mul(h, float64(8))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	S = base.I32_trunc_sat_f64_s(v)
aa:
	if S == 0 {
		goto ab
	}
	base.MemoryCopy(m, k+co, k+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(g, float64(8)), base.F64_convert_i32_u(cn))), S)
ab:
	if c == 0 {
		goto b
	}
	cp = 0
	aC = *(*int32)(unsafe.Add(a, _consts[59]))
	if aC == cp {
		goto b
	}
	aD = int32(uint32(c) >> 4)
	if uint32(c) < uint32(aC) {
		goto ac
	}
	cq = *(*int32)(unsafe.Add(a, _consts[60]))
	aE = int32(uint32(c) >> 5)
	aF = cq + aE&134217472 + aE&224
	bl = *(*int64)(unsafe.Add(a, uint32(aF)))
	bm = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	if bl&(int64(1)<<(uint(base.I64_extend_i32_u(aD))%64))&(bm^-1) == 0 {
		goto ad
	}
ac:
	cr = *(*int32)(unsafe.Add(a, _consts[61]))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(c)>>9)))) = uint8(cs)
ad:
	ct = *(*int32)(unsafe.Add(a, _consts[16]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ct+aD))))
	if aG == 72 {
		goto b
	}
	if aG == 246 {
		goto b
	}
	cu = 72
	cv = *(*int32)(unsafe.Add(a, _consts[62]))
	T = int32(uint32(c) >> 13)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+T))))
	switch cw + -1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
b:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto s
	}
	p = base.I32_trunc_sat_f64_u(h)
ag:
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	V = y + c
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) <= uint32(p) {
		Y = y
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(X) <= uint32(p) {
		Y = y
		goto t
	}
	if uint32(W) < uint32(X) {
		goto ah
	}
	aJ = X
ai:
	aK = (aJ - p) << 3
	if aK == 0 {
		goto aj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	base.MemoryFill(m, y+cE+p<<3, int32(0), aK)
aj:
	cF = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = cF
t:
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
u:
	m.G0 = b + 672
	return
g:
	if base.F64_lt(g, e) == 0 {
		a7 = af
		goto ak
	}
	ag = float64(0)
	I = g
al:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = I
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = an
	bU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	bW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	Fn791(m, b+656, b+352, b+336)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c6, float64(0)) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = I
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	bX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	Fn792(m, b+656, b+320, b+304)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn793(m, b+656, b+288, b+272, b+256)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
am:
	a4 = float64(1)
	a5 = base.F64_add(ag, a4)
	a6 = base.F64_add(I, a4)
	if base.F64_lt(a6, e) != 0 {
		ag = a5
		I = a6
		goto al
	}
	a7 = a5
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a7
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	Fn991(m, b+656, b+240, b+224)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto u
k:
	Fn1758(m, 42, 5200)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	goto H
a:
	return
I:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	Fn477(m, b+656, b+416)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	t = c0
	goto J
L:
	aW = base.F64_add(n, D)
	if base.F64_lt(aW, float64(0)) == 0 {
		g = aW
		goto e
	}
	g = float64(0)
	goto e
Q:
	aZ = base.F64_add(n, F)
	if base.F64_lt(aZ, float64(0)) == 0 {
		e = aZ
		goto f
	}
	e = float64(0)
	goto f
N:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	Fn477(m, b+656, b+400)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	u = c2
	goto O
R:
	h = af
	goto S
c:
	if base.F64_lt(g, e) == 0 {
		w = float64(0)
		goto an
	}
	q = k + x
	i = float64(0)
	f = g
ao:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto v
	}
	z = base.I32_trunc_sat_f64_s(f)
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cG) <= uint32(z) {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cH) <= uint32(z) {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(k+cI+z<<3)))
	if bn == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = H
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto w
	}
	r = base.I32_trunc_sat_f64_u(f)
aq:
	if 2147483646 < uint32(r) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cJ) <= uint32(r) {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cK) <= uint32(r) {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(k+cL+r<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
j:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
as:
	if base.F64_gt(i, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto y
	}
	B = base.I32_trunc_sat_f64_u(i)
at:
	if 2147483646 < uint32(B) {
		goto z
	}
	if base.F64_ne(i, base.F64_convert_i32_u(B)) != 0 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	Fn1834(m, c, B, b+128)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
d:
	a1 = float64(1)
	a2 = base.F64_add(i, a1)
	a3 = base.F64_add(f, a1)
	if base.F64_lt(a3, e) != 0 {
		i = a2
		f = a3
		goto ao
	}
	w = a2
an:
	if base.F64_gt(w, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto A
	}
	s = base.I32_trunc_sat_f64_u(w)
au:
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = C + c
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aa) <= uint32(s) {
		ac = C
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(ab) <= uint32(s) {
		ac = C
		goto B
	}
	if uint32(aa) < uint32(ab) {
		goto av
	}
	aS = ab
aw:
	aT = (aS - s) << 3
	if aT == 0 {
		goto ax
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	base.MemoryFill(m, C+cR+s<<3, int32(0), aT)
ax:
	cS = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = cS
B:
	*(*int32)(unsafe.Add(a, uint32(ac+c))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
	goto u
o:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ay
	}
	ar = 2147483647
az:
	if base.F64_ne(g, g) != 0 {
		goto aA
	}
	as = ar
aB:
	O = as
	goto T
ay:
	ar = -2147483648
	goto az
aA:
	as = 0
	goto aB
p:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aC
	}
	at = 2147483647
aD:
	if base.F64_ne(e, e) != 0 {
		goto aE
	}
	au = at
aF:
	P = au
	goto U
aC:
	at = -2147483648
	goto aD
aE:
	au = 0
	goto aF
X:
	R = 2147483647
	goto Y
q:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aG
	}
	ax = 2147483647
aH:
	if base.F64_ne(h, h) != 0 {
		goto aI
	}
	ay = ax
aJ:
	az = ay
	goto Z
aG:
	ax = -2147483648
	goto aH
aI:
	ay = 0
	goto aJ
r:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aK
	}
	aA = 2147483647
aL:
	if base.F64_ne(v, v) != 0 {
		goto aM
	}
	aB = aA
aN:
	S = aB
	goto aa
aK:
	aA = -2147483648
	goto aL
aM:
	aB = 0
	goto aN
C:
	cD = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(c)>>4)))) = uint8(cu)
	goto b
af:
	if c&8191 != 0 {
		goto b
	}
	goto C
ae:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[63]))
	U = cy + T*12
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if cz&8 == cx {
		aH = T
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aH = cA
aO:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	cC = base.I32_rem_u_s(c-aH<<13, cB)
	if cC == 0 {
		goto C
	}
	goto b
s:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aP
	}
	aI = 0
aQ:
	p = aI
	goto ag
aP:
	aI = -1
	goto aQ
ah:
	aJ = W
	goto ai
v:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aR
	}
	aL = 2147483647
aS:
	if base.F64_ne(f, f) != 0 {
		goto aT
	}
	aM = aL
aU:
	z = aM
	goto ap
aR:
	aL = -2147483648
	goto aS
aT:
	aM = 0
	goto aU
i:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	goto j
h:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = f
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	Fn791(m, b+656, b+112, b+96)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c5, float64(0)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = H
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = i
	Fn789(m, b+656, b+80, b+64)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bz
	if base.F64_gt(i, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto D
	}
	A = base.I32_trunc_sat_f64_u(i)
aV:
	if 2147483646 < uint32(A) {
		goto E
	}
	if base.F64_ne(i, base.F64_convert_i32_u(A)) != 0 {
		goto E
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn1834(m, c, A, b)
	a = m.M
	goto d
w:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aW
	}
	aN = 0
aX:
	r = aN
	goto aq
aW:
	aN = -1
	goto aX
x:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	Fn789(m, b+528, b+208, b+192)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto as
ar:
	if l&4398046511104 != 0 {
		aO = b + 656
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
D:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aY
	}
	aP = 0
aZ:
	A = aP
	goto aV
aY:
	aP = -1
	goto aZ
E:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	Fn794(m, b+656, b+48, b+32, b+16)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto d
y:
	if base.F64_gt(i, float64(0)) != 0 {
		goto a0
	}
	aQ = 0
a1:
	B = aQ
	goto at
a0:
	aQ = -1
	goto a1
z:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	Fn794(m, b+512, b+176, b+160, b+144)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto d
A:
	if base.F64_gt(w, float64(0)) != 0 {
		goto a2
	}
	aR = 0
a3:
	s = aR
	goto au
a2:
	aR = -1
	goto a3
av:
	aS = aa
	goto aw
}
func Fn1718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var fJ, mx, b, A, fK, fL, al, y, fM, fN, fO, g, j, k, l, e int32
	var fP, aA, fQ, fR, b8, de, my, fS, df, mz, T, dg, b9, fT, mA, mB int32
	var fU, fV, dh, fW, mC, mD, bi, bj, aB, bk, fX, fY, fZ, f0, bl, f1 int32
	var di, dj, f2, f3, f4, L, bm, U, mE, dk, mF, mG, f5, f6, f7, f8 int32
	var mH, dl, dm, ca, f9, ga, aC, aD, cb, cc, mI, dn, mJ, gb, gc, mK int32
	var gd, ge, mL, gf, gg, gh, gi, gj, gk, gl, gm, gn, N, do, mM, gp int32
	var s, h, am, c, mN, gq, mO, dp, mP, gr, gs, gt, gu, gv, gw, gx int32
	var gy, dq, dr, gz, gA, ds, gB, dt, mQ, gC, an, d, O, cd, ce, gD int32
	var n, aE, gE, gF, cf, cg, i, gG, du, gH, B, V, mR, mS, mT, mU int32
	var mV, mW, mX, gI, gJ, ch, bn, dv, dw, gK, gL, ci, mY, mZ, gM, dx int32
	var m0, cj, dy, gN, gO, gP, gQ, gR, bo, bp, gS, dz, m1, dA, ck, gT int32
	var dB, gU, gV, m2, W, X, G, Y, Z, dC, gW, gX, m3, m4, gY, gZ int32
	var g0, g1, g2, m5, m6, m7, g3, g4, bq, g5, cl, dD, cm, m8, g6, br int32
	var dE, g7, g8, m9, na, dF, nb, bs, aF, cn, nc, dG, g9, nd, ne, dH int32
	var ha, nf, ng, hb, dI, dJ, bt, dK, hc, hd, nh, co, dL, C, ni, bu int32
	var aG, cp, nj, dM, he, nk, nl, dN, hf, nm, nn, hg, dO, hh, hi, no int32
	var dP, dQ, np, nq, aa, nr, bv, aH, cq, ns, dR, hj, nt, nu, dS, hk int32
	var nv, nw, hl, nx, dT, hm, ab, cr, aI, hn, ho, hp, hq, hr, aJ, hs int32
	var ht, hu, hv, hw, aK, aL, cs, ny, dU, hx, nz, nA, dV, nB, hy, dW int32
	var nC, nD, bw, nE, nF, hz, hA, hB, hC, hD, nG, aM, ct, nH, dX, hE int32
	var nI, nJ, dY, hF, nK, nL, hG, hH, nM, bx, nN, hI, hJ, hK, hL, by int32
	var cu, nO, bz, hM, nP, hN, bA, hO, hP, hQ, hR, hS, aN, hT, hU, hV int32
	var hW, hX, nQ, hY, hZ, ao, ap, bB, cv, nR, h0, D, dZ, h1, nS, cw int32
	var h2, h3, nT, aq, h4, nU, bC, h5, h6, nV, h7, bD, d0, h8, h9, ia int32
	var ib, ic, aO, id, d1, aP, d2, ie, d3, ig, cx, ih, ii, bE, bF, ij int32
	var nW, nX, cy, d4, d5, d6, nY, ik, ar, aQ, il, im, in, bG, nZ, io int32
	var ip, cz, iq, ir, d7, is, n0, d8, cA, d9, n1, ea, eb, ec, it, ed int32
	var ac, H, iu, iv, iw, ix, iy, iz, aR, iA, n2, iB, ee, iC, iD, iE int32
	var iF, P, ef, iG, iH, iI, iJ, iK, eg, iL, iM, iN, iO, iP, iQ, as int32
	var iR, eh, iS, cB, n3, iT, n4, iU, iV, n5, iW, bH, iX, iY, iZ, i0 int32
	var i1, i2, i3, at, i4, i5, au, cC, i6, ei, n6, i7, bI, ej, i8, i9 int32
	var ja, jb, jc, jd, cD, cE, cF, je, jf, ek, I, z, J, el, n7, jg int32
	var jh, n8, ji, em, jj, jk, bJ, jl, cG, jm, jn, en, n9, jo, jp, jq int32
	var jr, oa, bK, js, eo, jt, ep, ju, eq, jv, er, jw, t, av, bL, es int32
	var jx, et, ob, jy, jz, jA, cH, jB, jC, jD, eu, jE, jF, oc, jG, ev int32
	var cI, ew, jH, cJ, ex, jI, jJ, jK, ey, jL, ad, ez, aS, cK, od, eA int32
	var jM, oe, of, eB, jN, og, oh, oi, oj, aT, cL, ok, eC, jO, ol, om int32
	var eD, jP, on, oo, cM, bM, jQ, cN, bN, jR, jS, op, jT, jU, jV, oq int32
	var eE, eF, jW, bO, jX, aU, or, os, cO, ot, ou, bP, eG, jY, cP, jZ int32
	var j0, j1, bQ, j2, j3, ov, j4, j5, eH, j6, eI, j7, eJ, ow, j8, j9 int32
	var ox, eK, ka, cQ, eL, kb, oy, bR, aV, cR, oz, eM, kc, oA, oB, eN int32
	var kd, oC, oD, ke, bS, cS, kf, cT, kg, eO, eP, kh, oE, oF, aW, ki int32
	var oG, oH, eQ, oI, oJ, aX, eR, oK, kj, oL, cU, kk, eS, eT, kl, oM int32
	var bT, aY, cV, oN, eU, km, oO, oP, eV, kn, oQ, oR, oS, oT, aZ, cW int32
	var oU, eW, ko, oV, oW, eX, kp, oX, oY, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, oZ, kC, o0, kD, bU, kE, o1, kF, bV, kG, o2 int32
	var kH, bW, kI, o3, kJ, bX, cX, kK, cY, kL, eY, eZ, kM, o4, o5, e0 int32
	var kN, e1, o6, kO, bY, o7, cZ, kP, kQ, kR, kS, aw, o8, o9, kT, pa int32
	var bZ, kU, kV, kW, kX, e2, kY, pb, b0, kZ, k0, k1, k2, k3, a0, k4 int32
	var k5, e3, pc, c0, k6, k7, k8, k9, la, a1, lb, lc, ld, b1, le, e4 int32
	var ae, e5, a2, c1, pd, e6, lf, pe, pf, e7, lg, pg, ph, pi, pj, a3 int32
	var c2, pk, e8, lh, pl, pm, e9, li, pn, po, pp, pq, ax, c3, pr, fa int32
	var lj, ps, pt, fb, lk, pu, pv, pw, px, a4, c4, py, fc, ll, pz, pA int32
	var fd, lm, pB, pC, ln, lo, a5, ay, af, ag, a6, a7, b2, c5, ah, Q int32
	var fe, a8, c6, pD, ff, lp, pE, pF, fg, lq, pG, pH, pI, pJ, a9, c7 int32
	var pK, fh, lr, pL, pM, fi, ls, pN, pO, ba, c8, pP, fj, lt, pQ, pR int32
	var fk, lu, pS, pT, pU, pV, bb, c9, pW, fl, lv, pX, pY, fm, lw, pZ int32
	var p0, bc int32
	var p1, p2, p3, lx, fn, ly, lz, fo, lA, da, lB, bd, db, lC, fp, fq int64
	var lD, lE, o, dc, f, be, R, fr, lF, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, lO, p4, lP, p5, lQ, b3, b4, lR, lS, p6, p7, E, u, v, fs int64
	var lT, lU, p8, p9, lV, lW, b5, ft, lX, qa, qb, lY, lZ, qc, qd, qe int64
	var qf, qg, qh, q, az, S, fu, l5, l6, l7, qi, fv, l8, fw, qj, fx int64
	var fy, K, bf, l9, ma, dd, mb, F, fz, qk, ql, bg, ai, fA, mc, fB int64
	var md, me, mf, mg, mh, mi, fC, fD, mj, mk, aj, ak, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, ml, mm, b6, b7, mn, qA int64
	var qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, fE int64
	var fF, bh, fG, mo, mp, qQ, mq, qR, mr, ms, qS, qT, qU, qV, qW, qX int64
	var r, w, p, fH, mt, mu, x, fI, mv, mw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mB, mI, m4, nc, ne, ng, nj, nl, nn, nq, ns, nu, nw, ny, nA, nC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nE, nG, nH, nJ, nL, nO, nR, n7, ob, od, of, oh, oj, ok, om, oo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, ou, ox, oz, oB, oD, oH, oJ, oL, oN, oP, oR, oT, oU, oW, oY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pd, pf, ph, pj, pk, pm, po, pq, pr, pt, pv, px, py, pA, pC, pD
	_, _, _, _, _, _, _, _, _, _, _, _, _ = pF, pH, pJ, pK, pM, pO, pP, pR, pT, pV, pW, pY, p0
	fJ = 0
	mx = m.G0
	b = mx - 8128
	m.G0 = b
	A = b + 448
	fK = b + 447
	fL = A | 8
	al = A | 9
	y = b + 408
	fM = l1
	fN = fJ
	fO = fJ
ay:
	g = fM
	j = fN
	k = fO
	l = 0
a:
	if k^2147483647 < l {
		goto b
	}
	e = l + k
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fP == 0 {
		goto az
	}
	aA = g
	fQ = fP
aA:
	fR = fQ & 255
	if fR == 0 {
		goto aB
	}
	if fR != 37 {
		goto aC
	}
	b8 = aA
	de = aA
aD:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b8+1))))
	if my != 37 {
		T = b8
		dg = de
		goto R
	}
	fS = de + 1
	df = b8 + 2
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if mz == 37 {
		b8 = df
		de = fS
		goto aD
	}
	T = df
	dg = fS
R:
	b9 = dg - g
	fT = e ^ 2147483647
	if fT < b9 {
		goto b
	}
	if l0 == 0 {
		goto S
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mA&32 != 0 {
		goto S
	}
	mB = Fn1710(m, g, b9, l0)
	a = m.M
S:
	if b9 != 0 {
		g = T
		k = e
		l = b9
		goto a
	}
	fU = T + 1
	fV = -1
	dh = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	fW = dh + -48
	if 9 < uint32(fW) {
		bi = j
		bj = fU
		aB = fV
		bk = dh
		goto T
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if mC != 36 {
		bi = j
		bj = fU
		aB = fV
		bk = dh
		goto T
	}
	mD = int32(*(*int8)(unsafe.Add(a, uint32(T)+3)))
	bi = 1
	bj = T + 3
	aB = fW
	bk = mD
T:
	fX = 0
	fY = bk + -32
	if uint32(fY) <= 31 {
		goto aE
	}
	L = bj
	bm = bk
	U = fX
v:
	if bm != 42 {
		goto aF
	}
	mE = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	dk = mE + -48
	if 9 < uint32(dk) {
		goto U
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if mF != 36 {
		goto U
	}
	if l0 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l4+dk<<2))) = 10
	f5 = 0
aH:
	dl = L + 3
	dm = 1
	ca = f5
aI:
	if -1 < ca {
		s = dl
		h = dm
		am = U
		c = ca
		goto p
	}
	s = dl
	h = dm
	am = U | 8192
	c = 0 - ca
p:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if mN == 46 {
		goto aJ
	}
	an = s
	d = -1
	O = 0
e:
	cd = an
	ce = 0
aK:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	if uint32(gD+-123) < 4294967238 {
		goto f
	}
	n = cd + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ce*58+gD)+uint32(_consts[64]))))
	if uint32((aE+-1)&255) < 8 {
		cd = n
		ce = aE
		goto aK
	}
	if aE == 27 {
		goto aL
	}
	if aE == 0 {
		goto f
	}
	if aB < 0 {
		goto aM
	}
	if l0 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aB<<2))) = aE
	fM = n
	fN = h
	fO = e
	goto ay
g:
	m.G0 = b + 8128
	return bc
q:
	bc = -1
	goto g
aO:
	*(*int32)(unsafe.Add(a, _consts[65])) = 61
	goto q
b:
	goto aO
h:
	b2 = a5 - ay
	if b2 < ag {
		goto aP
	}
	c5 = b2
aQ:
	if af^2147483647 < c5 {
		goto b
	}
	ah = af + c5
	if ah < c {
		goto aR
	}
	Q = ah
aS:
	if uint32(fT) < uint32(Q) {
		goto b
	}
	fe = a6 & 73728
	if fe != 0 {
		goto w
	}
	if c <= ah {
		goto w
	}
	a8 = Q - ah
	c6 = 256
	pD = base.B2i32(uint32(a8) < uint32(c6))
	if uint32(a8) < uint32(c6) {
		goto aT
	}
	ff = c6
aU:
	if ff == 0 {
		goto aV
	}
	base.MemoryFill(m, b+496, int32(32), ff)
aV:
	if uint32(a8) < uint32(c6) {
		lq = a8
		goto aW
	}
	lp = a8
aX:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pE&32 != 0 {
		goto aY
	}
	pF = Fn1710(m, b+496, 256, l0)
	a = m.M
aY:
	fg = lp + -256
	if 255 < uint32(fg) {
		lp = fg
		goto aX
	}
	lq = fg
aW:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pG&32 != 0 {
		goto w
	}
	pH = Fn1710(m, b+496, lq, l0)
	a = m.M
w:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pI&32 != 0 {
		goto aZ
	}
	pJ = Fn1710(m, a7, af, l0)
	a = m.M
aZ:
	if fe != 65536 {
		goto x
	}
	if c <= ah {
		goto x
	}
	a9 = Q - ah
	c7 = 256
	pK = base.B2i32(uint32(a9) < uint32(c7))
	if uint32(a9) < uint32(c7) {
		goto a0
	}
	fh = c7
a1:
	if fh == 0 {
		goto a2
	}
	base.MemoryFill(m, b+496, int32(48), fh)
a2:
	if uint32(a9) < uint32(c7) {
		ls = a9
		goto a3
	}
	lr = a9
a4:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pL&32 != 0 {
		goto a5
	}
	pM = Fn1710(m, b+496, 256, l0)
	a = m.M
a5:
	fi = lr + -256
	if 255 < uint32(fi) {
		lr = fi
		goto a4
	}
	ls = fi
a3:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pN&32 != 0 {
		goto x
	}
	pO = Fn1710(m, b+496, ls, l0)
	a = m.M
x:
	if ag <= b2 {
		goto V
	}
	ba = c5 - b2
	c8 = 256
	pP = base.B2i32(uint32(ba) < uint32(c8))
	if uint32(ba) < uint32(c8) {
		goto a6
	}
	fj = c8
a7:
	if fj == 0 {
		goto a8
	}
	base.MemoryFill(m, b+496, int32(48), fj)
a8:
	if uint32(ba) < uint32(c8) {
		lu = ba
		goto a9
	}
	lt = ba
ba:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pQ&32 != 0 {
		goto bb
	}
	pR = Fn1710(m, b+496, 256, l0)
	a = m.M
bb:
	fk = lt + -256
	if 255 < uint32(fk) {
		lt = fk
		goto ba
	}
	lu = fk
a9:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pS&32 != 0 {
		goto V
	}
	pT = Fn1710(m, b+496, lu, l0)
	a = m.M
V:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pU&32 != 0 {
		goto bc
	}
	pV = Fn1710(m, ay, b2, l0)
	a = m.M
bc:
	if fe != 8192 {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	if c <= ah {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	bb = Q - ah
	c9 = 256
	pW = base.B2i32(uint32(bb) < uint32(c9))
	if uint32(bb) < uint32(c9) {
		goto bd
	}
	fl = c9
be:
	if fl == 0 {
		goto bf
	}
	base.MemoryFill(m, b+496, int32(32), fl)
bf:
	if uint32(bb) < uint32(c9) {
		lw = bb
		goto bg
	}
	lv = bb
bh:
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pX&32 != 0 {
		goto bi
	}
	pY = Fn1710(m, b+496, 256, l0)
	a = m.M
bi:
	fm = lv + -256
	if 255 < uint32(fm) {
		lv = fm
		goto bh
	}
	lw = fm
bg:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pZ&32 != 0 {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	p0 = Fn1710(m, b+496, lw, l0)
	a = m.M
	g = n
	j = h
	k = e
	l = Q
	goto a
W:
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(lo)
	a5 = y
	ay = b + 407
	af = 0
	ag = 1
	a6 = cg
	a7 = 33561427
	goto h
X:
	kr = 26
	ks = aI + B<<(uint(kr)%32)>>31&9
	if uint32(kr) < uint32(d) {
		fE = u
		fF = E
		goto Y
	}
	kt = 27 - d
	ku = kt & 7
	if ku != 0 {
		goto bj
	}
	kz = kt
	fC = 4612530443357519872
	fD = 0
bk:
	if 19 < uint32(d) {
		b6 = fC
		b7 = fD
		goto bl
	}
	kA = kz
	mj = fC
	mk = fD
bm:
	aj = 0
	ak = 4612530443357519872
	Fn1908(m, b+224, mk, mj, aj, ak)
	a = m.M
	qm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	Fn1908(m, b+208, qm, qn, aj, ak)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	qp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn1908(m, b+192, qo, qp, aj, ak)
	a = m.M
	qq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn1908(m, b+176, qq, qr, aj, ak)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Fn1908(m, b+160, qs, qt, aj, ak)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	qv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn1908(m, b+144, qu, qv, aj, ak)
	a = m.M
	qw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn1908(m, b+128, qw, qx, aj, ak)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Fn1908(m, b+112, qy, qz, aj, ak)
	a = m.M
	ml = *(*int64)(unsafe.Add(a, uint32(b)+120))
	mm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	kB = kA + -8
	if kB != 0 {
		kA = kB
		mj = ml
		mk = mm
		goto bm
	}
	b6 = ml
	b7 = mm
bl:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	if oZ != 45 {
		goto bn
	}
	kC = b + 64
	mn = int64(-9223372036854775807 - 1)
	o0 = m.G0
	kD = 16
	bU = o0 - kD
	m.G0 = bU
	Fn1910(m, bU, E, u^mn, b7, b6^mn)
	a = m.M
	qA = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	qB = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(kC))) = qB
	*(*int64)(unsafe.Add(a, uint32(kC)+8)) = qA
	m.G0 = bU + kD
	kE = b + 48
	qC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	qD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	o1 = m.G0
	kF = 16
	bV = o1 - kF
	m.G0 = bV
	Fn1910(m, bV, b7, b6, qC, qD)
	a = m.M
	qE = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	qF = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(kE))) = qF
	*(*int64)(unsafe.Add(a, uint32(kE)+8)) = qE
	m.G0 = bV + kF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	qH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	fE = qG ^ int64(-9223372036854775807-1)
	fF = qH
Y:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if cX == 0 {
		goto bo
	}
	kK = cX >> 31
	cY = cX ^ kK - kK
	kL = A
bp:
	eY = kL + -1
	eZ = 10
	kM = base.I32_div_u_s(cY, eZ)
	o4 = cY - kM*eZ | 48
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(o4)
	if base.B2i32(uint32(cY) < uint32(eZ)) == 0 {
		cY = kM
		kL = eY
		goto bp
	}
	e0 = eY
bq:
	kN = ab | 2
	e1 = e0 + -2
	o6 = B + 15
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(o6)
	if cX < 0 {
		goto br
	}
	kO = 43
bs:
	*(*uint8)(unsafe.Add(a, uint32(e0+-1))) = uint8(kO)
	bY = b + 448
	bh = fE
	fG = fF
bt:
	o7 = m.G0
	cZ = o7 - 16
	m.G0 = cZ
	kP = base.I32_wrap_i64(int64(uint64(bh) >> 48))
	kQ = kP & 32767
	if uint32(kQ) < 16383 {
		aw = 0
		goto Z
	}
	if 4294967264 < uint32(kQ+-16414) {
		goto bu
	}
	aw = base.I32_wrap_i64(bh>>63) ^ 2147483647
Z:
	m.G0 = cZ + 16
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[66]))))
	o9 = o8 | B&32
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(o9)
	kT = b + 32
	pa = m.G0
	bZ = pa - 16
	m.G0 = bZ
	if aw != 0 {
		goto bv
	}
	mo = 0
	mr = mo
	ms = mo
bw:
	*(*int64)(unsafe.Add(a, uint32(kT))) = mr
	*(*int64)(unsafe.Add(a, uint32(kT)+8)) = ms
	m.G0 = bZ + 16
	e2 = 16
	kY = b + e2
	qS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	qT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	pb = m.G0
	b0 = pb - e2
	m.G0 = b0
	Fn1910(m, b0, fG, bh, qS, qT^int64(-9223372036854775807-1))
	a = m.M
	qU = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	qV = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(kY))) = qV
	*(*int64)(unsafe.Add(a, uint32(kY)+8)) = qU
	m.G0 = b0 + e2
	qW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	qX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = 0
	Fn1908(m, b, qW, qX, r, 4612530443357519872)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fH = p & 9223372036854775807
	mt = 9223090561878065152
	if fH == mt {
		goto bx
	}
	kZ = base.B2i32(uint64(mt) < uint64(fH))
by:
	if kZ != 0 {
		a0 = 33729488
		goto j
	}
	if base.B2i32(r|w|(0|fH) == 0) == 0 {
		goto bz
	}
	a0 = 33729496
j:
	mu = *(*int64)(unsafe.Add(a, uint32(a0)))
	if mu&4294967296 == 0 {
		goto bA
	}
	k4 = base.I32_wrap_i64(mu)
bB:
	k5 = 1
	e3 = bY + k5
	if e3-(b+448) != k5 {
		c0 = e3
		goto aa
	}
	if base.B2i32(i&8 == 0)&base.B2i32(d < 1)&base.B2i32(k4 == 0) != 0 {
		c0 = e3
		goto aa
	}
	pc = 46
	*(*uint8)(unsafe.Add(a, uint32(bY)+1)) = uint8(pc)
	c0 = bY + 2
aa:
	x = 0
	fI = p & 9223372036854775807
	mv = 9223090561878065152
	if fI == mv {
		goto bC
	}
	k6 = base.B2i32(uint64(mv) < uint64(fI))
bD:
	if k6 != 0 {
		a1 = 33729488
		goto k
	}
	if base.B2i32(x|w|(0|fI) == 0) == 0 {
		goto bE
	}
	a1 = 33729496
k:
	mw = *(*int64)(unsafe.Add(a, uint32(a1)))
	if mw&4294967296 == 0 {
		goto bF
	}
	lb = base.I32_wrap_i64(mw)
bG:
	if lb != 0 {
		bY = c0
		bh = p
		fG = w
		goto bt
	}
	lc = A - e1
	ld = lc + kN
	if 2147483645-ld < d {
		goto b
	}
	b1 = c0 - (b + 448)
	if b1+-2 < d {
		goto bH
	}
	le = b1
bI:
	if d != 0 {
		goto bJ
	}
	e4 = b1
bK:
	ae = e4 + ld
	e5 = i & 73728
	if e5 != 0 {
		goto y
	}
	if c <= ae {
		goto y
	}
	a2 = c - ae
	c1 = 256
	pd = base.B2i32(uint32(a2) < uint32(c1))
	if uint32(a2) < uint32(c1) {
		goto bL
	}
	e6 = c1
bM:
	if e6 == 0 {
		goto bN
	}
	base.MemoryFill(m, b+7872, int32(32), e6)
bN:
	if uint32(a2) < uint32(c1) {
		lg = a2
		goto bO
	}
	lf = a2
bP:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pe&32 != 0 {
		goto bQ
	}
	pf = Fn1710(m, b+7872, 256, l0)
	a = m.M
bQ:
	e7 = lf + -256
	if 255 < uint32(e7) {
		lf = e7
		goto bP
	}
	lg = e7
bO:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pg&32 != 0 {
		goto y
	}
	ph = Fn1710(m, b+7872, lg, l0)
	a = m.M
y:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pi&32 != 0 {
		goto bR
	}
	pj = Fn1710(m, ks, kN, l0)
	a = m.M
bR:
	if e5 != 65536 {
		goto z
	}
	if c <= ae {
		goto z
	}
	a3 = c - ae
	c2 = 256
	pk = base.B2i32(uint32(a3) < uint32(c2))
	if uint32(a3) < uint32(c2) {
		goto bS
	}
	e8 = c2
bT:
	if e8 == 0 {
		goto bU
	}
	base.MemoryFill(m, b+7872, int32(48), e8)
bU:
	if uint32(a3) < uint32(c2) {
		li = a3
		goto bV
	}
	lh = a3
bW:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pl&32 != 0 {
		goto bX
	}
	pm = Fn1710(m, b+7872, 256, l0)
	a = m.M
bX:
	e9 = lh + -256
	if 255 < uint32(e9) {
		lh = e9
		goto bW
	}
	li = e9
bV:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pn&32 != 0 {
		goto z
	}
	po = Fn1710(m, b+7872, li, l0)
	a = m.M
z:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pp&32 != 0 {
		goto bY
	}
	pq = Fn1710(m, b+448, b1, l0)
	a = m.M
bY:
	ax = e4 - b1
	if ax < 1 {
		goto ab
	}
	c3 = 256
	pr = base.B2i32(uint32(ax) < uint32(c3))
	if uint32(ax) < uint32(c3) {
		goto bZ
	}
	fa = c3
b0:
	if fa == 0 {
		goto b1
	}
	base.MemoryFill(m, b+7872, int32(48), fa)
b1:
	if uint32(ax) < uint32(c3) {
		lk = ax
		goto b2
	}
	lj = ax
b3:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ps&32 != 0 {
		goto b4
	}
	pt = Fn1710(m, b+7872, 256, l0)
	a = m.M
b4:
	fb = lj + -256
	if 255 < uint32(fb) {
		lj = fb
		goto b3
	}
	lk = fb
b2:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pu&32 != 0 {
		goto ab
	}
	pv = Fn1710(m, b+7872, lk, l0)
	a = m.M
ab:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pw&32 != 0 {
		goto b5
	}
	px = Fn1710(m, e1, lc, l0)
	a = m.M
b5:
	if e5 != 8192 {
		goto A
	}
	if c <= ae {
		goto A
	}
	a4 = c - ae
	c4 = 256
	py = base.B2i32(uint32(a4) < uint32(c4))
	if uint32(a4) < uint32(c4) {
		goto b6
	}
	fc = c4
b7:
	if fc == 0 {
		goto b8
	}
	base.MemoryFill(m, b+7872, int32(32), fc)
b8:
	if uint32(a4) < uint32(c4) {
		lm = a4
		goto b9
	}
	ll = a4
ca:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pz&32 != 0 {
		goto cb
	}
	pA = Fn1710(m, b+7872, 256, l0)
	a = m.M
cb:
	fd = ll + -256
	if 255 < uint32(fd) {
		ll = fd
		goto ca
	}
	lm = fd
b9:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pB&32 != 0 {
		goto A
	}
	pC = Fn1710(m, b+7872, lm, l0)
	a = m.M
A:
	if ae < c {
		goto cc
	}
	ln = ae
cd:
	g = n
	j = h
	k = e
	l = ln
	goto a
B:
	if ez != 8192 {
		goto C
	}
	if c <= ad {
		goto C
	}
	aZ = c - ad
	cW = 256
	oU = base.B2i32(uint32(aZ) < uint32(cW))
	if uint32(aZ) < uint32(cW) {
		goto ce
	}
	eW = cW
cf:
	if eW == 0 {
		goto cg
	}
	base.MemoryFill(m, b+7872, int32(32), eW)
cg:
	if uint32(aZ) < uint32(cW) {
		kp = aZ
		goto ch
	}
	ko = aZ
ci:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oV&32 != 0 {
		goto cj
	}
	oW = Fn1710(m, b+7872, 256, l0)
	a = m.M
cj:
	eX = ko + -256
	if 255 < uint32(eX) {
		ko = eX
		goto ci
	}
	kp = eX
ch:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oX&32 != 0 {
		goto C
	}
	oY = Fn1710(m, b+7872, kp, l0)
	a = m.M
C:
	if ad < c {
		goto ck
	}
	kq = ad
cl:
	g = n
	j = h
	k = e
	l = kq
	goto a
cm:
	if t < 0 {
		eS = t
		goto ac
	}
	if uint32(I) < uint32(J) {
		goto cn
	}
	ke = I + 4
co:
	bS = t
	cS = I
cp:
	kf = *(*int32)(unsafe.Add(a, uint32(cS)))
	if kf == 0 {
		goto cq
	}
	cT = kf
	kg = al
cr:
	eO = kg + -1
	eP = 10
	kh = base.I32_div_u_s(cT, eP)
	oE = cT - kh*eP | 48
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(oE)
	if base.B2i32(uint32(cT) < uint32(eP)) == 0 {
		cT = kh
		kg = eO
		goto cr
	}
	aW = eO
cs:
	if cS == I {
		goto ct
	}
	if uint32(aW) <= uint32(b+448) {
		aX = aW
		goto r
	}
	ki = aW - (b + 448)
	if ki == 0 {
		goto cu
	}
	base.MemoryFill(m, b+448, int32(48), ki)
cu:
	aX = b + 448
r:
	eR = al - aX
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oK&32 != 0 {
		goto cv
	}
	if eR < bS {
		goto cw
	}
	kj = bS
cx:
	oL = Fn1710(m, aX, kj, l0)
	a = m.M
cv:
	cU = bS - eR
	kk = cS + 4
	if uint32(ke) <= uint32(kk) {
		eS = cU
		goto ac
	}
	if -1 < cU {
		bS = cU
		cS = kk
		goto cp
	}
	eS = cU
ac:
	eT = 18
	kl = eS + eT
	oM = m.G0
	bT = oM - 256
	m.G0 = bT
	if kl <= eT {
		goto ad
	}
	aY = kl - eT
	cV = 256
	oN = base.B2i32(uint32(aY) < uint32(cV))
	if uint32(aY) < uint32(cV) {
		goto cy
	}
	eU = cV
cz:
	if eU == 0 {
		goto cA
	}
	base.MemoryFill(m, bT, int32(48), eU)
cA:
	if uint32(aY) < uint32(cV) {
		kn = aY
		goto cB
	}
	km = aY
cC:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oO&32 != 0 {
		goto cD
	}
	oP = Fn1710(m, bT, 256, l0)
	a = m.M
cD:
	eV = km + -256
	if 255 < uint32(eV) {
		km = eV
		goto cC
	}
	kn = eV
cB:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oQ&32 != 0 {
		goto ad
	}
	oR = Fn1710(m, bT, kn, l0)
	a = m.M
ad:
	m.G0 = bT + 256
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oS&32 != 0 {
		goto B
	}
	oT = Fn1710(m, ey, A-ey, l0)
	a = m.M
	goto B
cE:
	a5 = y
	ay = g
	af = 0
	ag = d
	a6 = i
	a7 = 33561427
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[65])) = 28
	goto q
az:
	if l0 != 0 {
		bc = e
		goto g
	}
	if j != 0 {
		goto cF
	}
	bc = 0
	goto g
aC:
	ge = aA + 1
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	aA = ge
	fQ = mL
	goto aA
aB:
	T = aA
	dg = aA
	goto R
aE:
	fZ = int32(1) << (uint(fY) % 32)
	if fZ&75913 == 0 {
		L = bj
		bm = bk
		U = fX
		goto v
	}
	f0 = fZ
	bl = bj + 1
	f1 = 0
cG:
	di = f0 | f1
	dj = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	f2 = dj + -32
	if 32 <= uint32(f2) {
		L = bl
		bm = dj
		U = di
		goto v
	}
	f3 = 1
	f4 = f3 << (uint(f2) % 32)
	if f4&75913 != 0 {
		f0 = f4
		bl = bl + f3
		f1 = di
		goto cG
	}
	L = bl
	bm = dj
	U = di
	goto v
aF:
	f9 = 0
	ga = bm + -48
	if 9 < uint32(ga) {
		s = L
		h = bi
		am = U
		c = f9
		goto p
	}
	aC = L
	aD = ga
	cb = f9
ae:
	if 214748364 < uint32(cb) {
		goto cH
	}
	cc = cb * 10
	mI = base.B2i32(uint32(cc^2147483647) < uint32(aD))
	if uint32(cc^2147483647) < uint32(aD) {
		goto cI
	}
	dn = cc + aD
cJ:
	mJ = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	gb = aC + 1
	gc = mJ + -48
	if uint32(gc) < 10 {
		aC = gb
		aD = gc
		cb = dn
		goto ae
	}
	if uint32(cc^2147483647) < uint32(aD) {
		goto b
	}
	s = gb
	h = bi
	am = U
	c = dn
	goto p
U:
	if bi != 0 {
		goto f
	}
	f6 = L + 1
	if l0 != 0 {
		goto cK
	}
	f7 = 0
	s = f6
	h = f7
	am = U
	c = f7
	goto p
aG:
	mG = *(*int32)(unsafe.Add(a, uint32(l3+dk<<4)))
	f5 = mG
	goto aH
cK:
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f8 + 4
	mH = *(*int32)(unsafe.Add(a, uint32(f8)))
	dl = f6
	dm = 0
	ca = mH
	goto aI
cH:
	mK = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	gd = mK + -48
	if uint32(gd) < 10 {
		aC = aC + 1
		aD = gd
		cb = -1
		goto ae
	}
	goto b
cI:
	dn = -1
	goto cJ
cF:
	gf = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if gf != 0 {
		goto cL
	}
	N = 1
c:
	do = N << 2
cM:
	mM = *(*int32)(unsafe.Add(a, uint32(l4+do)))
	if mM != 0 {
		goto f
	}
	gp = do + 4
	if gp != 40 {
		do = gp
		goto cM
	}
	bc = 1
	goto g
cL:
	Fn1719(m, l3+16, gf, l2)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gg == 0 {
		N = 2
		goto c
	}
	Fn1719(m, l3+32, gg, l2)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if gh == 0 {
		N = 3
		goto c
	}
	Fn1719(m, l3+48, gh, l2)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if gi == 0 {
		N = 4
		goto c
	}
	Fn1719(m, l3+64, gi, l2)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if gj == 0 {
		N = 5
		goto c
	}
	Fn1719(m, l3+80, gj, l2)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if gk == 0 {
		N = 6
		goto c
	}
	Fn1719(m, l3+96, gk, l2)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if gl == 0 {
		N = 7
		goto c
	}
	Fn1719(m, l3+112, gl, l2)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gm == 0 {
		N = 8
		goto c
	}
	Fn1719(m, l3+128, gm, l2)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gn == 0 {
		N = 9
		goto c
	}
	Fn1719(m, l3+144, gn, l2)
	a = m.M
	bc = 1
	goto g
aJ:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if gq != 42 {
		goto cN
	}
	mO = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	dp = mO + -48
	if 9 < uint32(dp) {
		goto af
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if mP != 36 {
		goto af
	}
	if l0 != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l4+dp<<2))) = 10
	an = s + 4
	d = 0
	O = 1
	goto e
cN:
	gw = s + 1
	gx = gq + -48
	if uint32(gx) <= 9 {
		goto cP
	}
	an = gw
	d = 0
	O = 1
	goto e
af:
	if h != 0 {
		goto f
	}
	gt = s + 2
	if l0 != 0 {
		goto cQ
	}
	an = gt
	d = 0
	O = 1
	goto e
cO:
	gr = 4
	gs = *(*int32)(unsafe.Add(a, uint32(l3+dp<<(uint(gr)%32))))
	an = s + gr
	d = gs
	O = base.B2i32(-1 < gs)
	goto e
cQ:
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gu + 4
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	an = gt
	d = gv
	O = base.B2i32(-1 < gv)
	goto e
cP:
	gy = gw
	dq = 0
	dr = gx
cR:
	if 214748364 < uint32(dq) {
		ds = -1
		goto cS
	}
	gz = dq * 10
	if uint32(gz^2147483647) < uint32(dr) {
		goto cT
	}
	gA = gz + dr
cU:
	ds = gA
cS:
	gB = 1
	dt = gy + gB
	mQ = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	gC = mQ + -48
	if uint32(gC) < 10 {
		gy = dt
		dq = ds
		dr = gC
		goto cR
	}
	an = dt
	d = ds
	O = gB
	goto e
cT:
	gA = -1
	goto cU
D:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cf&32 != 0 {
		goto q
	}
	cg = am & -65537
	if am&8192 != 0 {
		goto cV
	}
	i = am
cW:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cd+0))))
	du = base.I32_extend8_s(gG)
	if gG&15 == 3 {
		goto cX
	}
	gH = du
cY:
	if ce != 0 {
		goto cZ
	}
	B = du
c0:
	switch B + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto c1
	default:
		goto cE
	case 2:
		goto c2
	case 18:
		goto c3
	case 23, 55:
		ch = d
		bn = i
		dv = B
		goto ag
	case 34:
		goto c4
	case 35, 40:
		goto c5
	case 44:
		goto c6
	case 45:
		goto c7
	case 46:
		goto c8
	case 47:
		goto c9
	case 50:
		goto da
	case 52:
		goto db
	}
aL:
	if -1 < aB {
		goto f
	}
	gF = 0
	if l0 == gF {
		g = n
		j = h
		k = e
		l = gF
		goto a
	}
	goto D
aM:
	if l0 != 0 {
		goto dc
	}
	bc = 0
	goto g
aN:
	gE = l3 + aB<<4
	p1 = *(*int64)(unsafe.Add(a, uint32(gE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(gE)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p2
	goto D
dc:
	Fn1719(m, b+416, aE, l2)
	a = m.M
	goto D
cV:
	i = cg
	goto cW
c1:
	nx = base.B2i32(d < 0)
	if O&nx != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+416))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	if -1 < dc {
		goto dd
	}
	f = dc ^ int64(-9223372036854775807-1)
	ab = 1
	cr = 0
	aI = 33561437
ah:
	be = 0
	R = 9223090561878065152
	fr = f & 9223372036854775807
	if fr == R {
		goto de
	}
	hn = base.B2i32(uint64(R) < uint64(fr))
df:
	if hn != 0 {
		aJ = 33729488
		goto l
	}
	if base.B2i32(be|o|(9223090561878065152|fr) == 0) == 0 {
		goto dg
	}
	aJ = 33729496
l:
	lF = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if lF&4294967296 == 0 {
		goto dh
	}
	hs = base.I32_wrap_i64(lF)
di:
	lG = 9223090561878065152
	lH = f & 9223372036854775807
	if lH == lG {
		goto dj
	}
	ht = base.B2i32(uint64(lG) < uint64(lH))
dk:
	hu = 0
	if base.B2i32(ht|0 == hu)&base.B2i32(hs != hu) != 0 {
		goto dl
	}
	lI = f & 9223372036854775807
	lJ = 9223090561878065152
	if lI == lJ {
		goto dm
	}
	hv = base.B2i32(uint64(lJ) < uint64(lI))
dn:
	lK = f & 9223372036854775807
	lL = 9223090561878065152
	if lK == lL {
		goto do
	}
	hw = base.B2i32(uint64(lL) < uint64(lK))
dp:
	aK = ab + 3
	if i&8192 != 0 {
		bw = cf
		goto E
	}
	if uint32(c) <= uint32(aK) {
		bw = cf
		goto E
	}
	aL = c - aK
	cs = 256
	ny = base.B2i32(uint32(aL) < uint32(cs))
	if uint32(aL) < uint32(cs) {
		goto dq
	}
	dU = cs
dr:
	if dU == 0 {
		goto ds
	}
	base.MemoryFill(m, b+7872, int32(32), dU)
ds:
	if uint32(aL) < uint32(cs) {
		hy = aL
		dW = cf
		goto dt
	}
	hx = aL
du:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nz&32 != 0 {
		goto dv
	}
	nA = Fn1710(m, b+7872, 256, l0)
	a = m.M
dv:
	dV = hx + -256
	if 255 < uint32(dV) {
		hx = dV
		goto du
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l0)))
	hy = dV
	dW = nB
dt:
	if dW&32 != 0 {
		bw = dW
		goto E
	}
	nC = Fn1710(m, b+7872, hy, l0)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = nD
E:
	if bw&32 != 0 {
		hz = bw
		goto dw
	}
	nE = Fn1710(m, aI, ab, l0)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	hz = nF
dw:
	if hz&32 != 0 {
		goto dx
	}
	hA = B & 32
	if hA != 0 {
		goto dy
	}
	hB = 33561739
dz:
	if hA != 0 {
		goto dA
	}
	hC = 33561743
dB:
	if hv|hw != 0 {
		goto dC
	}
	hD = hC
dD:
	nG = Fn1710(m, hD, 3, l0)
	a = m.M
dx:
	if i&73728 != 8192 {
		goto F
	}
	if uint32(c) <= uint32(aK) {
		goto F
	}
	aM = c - aK
	ct = 256
	nH = base.B2i32(uint32(aM) < uint32(ct))
	if uint32(aM) < uint32(ct) {
		goto dE
	}
	dX = ct
dF:
	if dX == 0 {
		goto dG
	}
	base.MemoryFill(m, b+7872, int32(32), dX)
dG:
	if uint32(aM) < uint32(ct) {
		hF = aM
		goto dH
	}
	hE = aM
dI:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nI&32 != 0 {
		goto dJ
	}
	nJ = Fn1710(m, b+7872, 256, l0)
	a = m.M
dJ:
	dY = hE + -256
	if 255 < uint32(dY) {
		hE = dY
		goto dI
	}
	hF = dY
dH:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nK&32 != 0 {
		goto F
	}
	nL = Fn1710(m, b+7872, hF, l0)
	a = m.M
F:
	if uint32(aK) < uint32(c) {
		goto dK
	}
	hG = aK
dL:
	g = n
	j = h
	k = e
	l = hG
	goto a
m:
	nr = m.G0
	bv = nr - 256
	m.G0 = bv
	if c <= aa {
		goto G
	}
	if (i^8192)&73728 != 0 {
		goto G
	}
	aH = c - aa
	cq = 256
	ns = base.B2i32(uint32(aH) < uint32(cq))
	if uint32(aH) < uint32(cq) {
		goto dM
	}
	dR = cq
dN:
	if dR == 0 {
		goto dO
	}
	base.MemoryFill(m, bv, int32(32), dR)
dO:
	if uint32(aH) < uint32(cq) {
		hk = aH
		goto dP
	}
	hj = aH
dQ:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nt&32 != 0 {
		goto dR
	}
	nu = Fn1710(m, bv, 256, l0)
	a = m.M
dR:
	dS = hj + -256
	if 255 < uint32(dS) {
		hj = dS
		goto dQ
	}
	hk = dS
dP:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nv&32 != 0 {
		goto G
	}
	nw = Fn1710(m, bv, hk, l0)
	a = m.M
G:
	m.G0 = bv + 256
	if aa < c {
		goto dS
	}
	hl = aa
dT:
	g = n
	j = h
	k = e
	l = hl
	goto a
ai:
	bt = 0
	dK = dI
dU:
	hc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if hc == 0 {
		C = bt
		goto aj
	}
	hd = b + 372
	if hd != 0 {
		goto dV
	}
	co = 0
dW:
	if co < 0 {
		goto q
	}
	if uint32(dJ-bt) < uint32(co) {
		C = bt
		goto aj
	}
	dL = co + bt
	if uint32(dL) < uint32(dJ) {
		bt = dL
		dK = dK + 4
		goto dU
	}
	C = dL
aj:
	if C < 0 {
		goto b
	}
	ni = m.G0
	bu = ni - 256
	m.G0 = bu
	if c <= C {
		goto H
	}
	if i&73728 != 0 {
		goto H
	}
	aG = c - C
	cp = 256
	nj = base.B2i32(uint32(aG) < uint32(cp))
	if uint32(aG) < uint32(cp) {
		goto dX
	}
	dM = cp
dY:
	if dM == 0 {
		goto dZ
	}
	base.MemoryFill(m, bu, int32(32), dM)
dZ:
	if uint32(aG) < uint32(cp) {
		hf = aG
		goto d0
	}
	he = aG
d1:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nk&32 != 0 {
		goto d2
	}
	nl = Fn1710(m, bu, 256, l0)
	a = m.M
d2:
	dN = he + -256
	if 255 < uint32(dN) {
		he = dN
		goto d1
	}
	hf = dN
d0:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nm&32 != 0 {
		goto H
	}
	nn = Fn1710(m, bu, hf, l0)
	a = m.M
H:
	m.G0 = bu + 256
	if C != 0 {
		goto d3
	}
	aa = 0
	goto m
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*uint32)(unsafe.Add(a, uint32(b)+376)) = uint32(lE)
	hb = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hb
	dI = hb
	dJ = -1
	goto ai
c3:
	if d == 0 {
		goto d5
	}
	na = *(*int32)(unsafe.Add(a, uint32(b)+416))
	dI = na
	dJ = d
	goto ai
c2:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if base.B2i32(lE == 0) == 0 {
		goto d4
	}
	lo = 0
	goto W
ak:
	g5 = 2147483647
	if uint32(d) < uint32(g5) {
		goto d6
	}
	cl = g5
d7:
	dD = 0
	if cl == dD {
		br = dD
		goto al
	}
	cm = dD
d8:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+cm))))
	if m8 == 0 {
		br = cm
		goto al
	}
	g6 = cm + 1
	if cl != g6 {
		cm = g6
		goto d8
	}
	br = cl
al:
	dE = bq + br
	g7 = 0
	g8 = 33561427
	if -1 < d {
		a5 = dE
		ay = bq
		af = g7
		ag = br
		a6 = cg
		a7 = g8
		goto h
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if m9 == 0 {
		a5 = dE
		ay = bq
		af = g7
		ag = br
		a6 = cg
		a7 = g8
		goto h
	}
	goto b
da:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if g3 != 0 {
		goto d9
	}
	g4 = 33561753
ea:
	bq = g4
	goto ak
c6:
	m4 = 0
	gY = *(*int32)(unsafe.Add(a, _consts[65]))
	gZ = *(*int32)(unsafe.Add(a, _consts[67]))
	if gZ != 0 {
		g1 = gZ
		goto eb
	}
	g0 = 33729988
	*(*int32)(unsafe.Add(a, _consts[67])) = g0
	g1 = g0
eb:
	if 76 < uint32(gY) {
		goto ec
	}
	g2 = gY
ed:
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(g2<<1)+uint32(_consts[68]))))
	m6 = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	m7 = Fn1713(m, m5+33712568, m6)
	a = m.M
	bq = m7
	goto ak
c4:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+416)))
	lo = m3
	goto W
d:
	if O&base.B2i32(G < 0) != 0 {
		goto b
	}
	if O != 0 {
		goto ee
	}
	dC = Y
ef:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if lD != 0 {
		goto am
	}
	if G != 0 {
		goto am
	}
	a5 = y
	ay = y
	af = X
	ag = 0
	a6 = dC
	a7 = Z
	goto h
s:
	if 4294967296 <= uint64(bd) {
		goto eg
	}
	dA = y
	fq = bd
eh:
	if fq == 0 {
		W = dA
		X = bo
		G = d
		Y = i
		Z = bp
		goto d
	}
	ck = base.I32_wrap_i64(fq)
	gT = dA
ei:
	dB = gT + -1
	gU = 10
	gV = base.I32_div_u_s(ck, gU)
	m2 = ck - gV*gU | 48
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(m2)
	if 9 < uint32(ck) {
		ck = gV
		gT = dB
		goto ei
	}
	W = dB
	X = bo
	G = d
	Y = i
	Z = bp
	goto d
c5:
	da = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if -1 < da {
		goto ej
	}
	lB = 0 - da
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lB
	bo = 1
	bp = 33561427
	bd = lB
	goto s
c8:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if lz == 0 {
		cj = y
		goto ek
	}
	gM = y
	fo = lz
el:
	dx = gM + -1
	m0 = base.I32_wrap_i64(fo)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(m0)
	lA = int64(uint64(fo) >> 3)
	if lA != 0 {
		gM = dx
		fo = lA
		goto el
	}
	cj = dx
ek:
	dy = 0
	gN = 33561427
	if i&8 == dy {
		W = cj
		X = dy
		G = d
		Y = i
		Z = gN
		goto d
	}
	gO = b + 409 - cj
	if gO < d {
		goto em
	}
	gP = gO
en:
	W = cj
	X = dy
	G = gP
	Y = i
	Z = gN
	goto d
ag:
	dw = 0
	gK = 33561427
	lx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if base.B2i32(lx == 0) == dw {
		goto eo
	}
	W = y
	X = dw
	G = ch
	Y = bn
	Z = gK
	goto d
c9:
	gI = 8
	if uint32(gI) < uint32(d) {
		goto ep
	}
	gJ = gI
eq:
	ch = gJ
	bn = i | 8
	dv = 120
	goto ag
c7:
	V = 0
	switch ce {
	case 0:
		goto er
	case 1:
		goto es
	case 2:
		goto et
	case 3:
		goto eu
	case 4:
		goto ev
	default:
		g = n
		j = h
		k = e
		l = V
		goto a
	case 6:
		goto ew
	case 7:
		goto ex
	}
db:
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	bo = 0
	bp = 33561427
	bd = p3
	goto s
cX:
	gH = du & -45
	goto cY
cZ:
	B = gH
	goto c0
ex:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(mX))) = base.I64_extend_i32_s(e)
	g = n
	j = h
	k = e
	l = V
	goto a
ew:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mW))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
ev:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(mV))) = uint8(e)
	g = n
	j = h
	k = e
	l = V
	goto a
eu:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*uint16)(unsafe.Add(a, uint32(mU))) = uint16(e)
	g = n
	j = h
	k = e
	l = V
	goto a
et:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(mT))) = base.I64_extend_i32_s(e)
	g = n
	j = h
	k = e
	l = V
	goto a
es:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mS))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
er:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mR))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
ep:
	gJ = d
	goto eq
eo:
	gL = y
	fn = lx
ey:
	ci = gL + -1
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fn)&15)+uint32(_consts[66]))))
	mZ = mY | dv&32
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(mZ)
	ly = int64(uint64(fn) >> 4)
	if ly != 0 {
		gL = ci
		fn = ly
		goto ey
	}
	if bn&8 == 0 {
		W = ci
		X = dw
		G = ch
		Y = bn
		Z = gK
		goto d
	}
	W = ci
	X = 2
	G = ch
	Y = bn
	Z = int32(uint32(dv)>>4) + 33561427
	goto d
em:
	gP = d
	goto en
ej:
	if i&2048 != 0 {
		bo = 1
		bp = 33561428
		bd = da
		goto s
	}
	gQ = i & 1
	if gQ != 0 {
		goto ez
	}
	gR = 33561427
eA:
	bo = gQ
	bp = gR
	bd = da
	goto s
ez:
	gR = 33561429
	goto eA
eg:
	gS = y
	db = bd
eB:
	dz = gS + -1
	lC = 10
	fp = base.I64_div_u_s(db, lC)
	m1 = base.I32_wrap_i64(db-fp*lC) | 48
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(m1)
	if 42949672959 < uint64(db) {
		gS = dz
		db = fp
		goto eB
	}
	dA = dz
	fq = fp
	goto eh
ee:
	dC = Y & -65537
	goto ef
am:
	gW = y - W + base.B2i32(lD == 0)
	if gW < G {
		goto eC
	}
	gX = gW
eD:
	a5 = y
	ay = W
	af = X
	ag = gX
	a6 = dC
	a7 = Z
	goto h
eC:
	gX = G
	goto eD
ec:
	g2 = 0
	goto ed
d9:
	g4 = g3
	goto ea
d6:
	cl = d
	goto d7
d5:
	dF = 0
	nb = m.G0
	bs = nb - 256
	m.G0 = bs
	if c <= dF {
		goto I
	}
	if i&73728 != 0 {
		goto I
	}
	aF = c - dF
	cn = 256
	nc = base.B2i32(uint32(aF) < uint32(cn))
	if uint32(aF) < uint32(cn) {
		goto eE
	}
	dG = cn
eF:
	if dG == 0 {
		goto eG
	}
	base.MemoryFill(m, bs, int32(32), dG)
eG:
	if uint32(aF) < uint32(cn) {
		ha = aF
		goto eH
	}
	g9 = aF
eI:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nd&32 != 0 {
		goto eJ
	}
	ne = Fn1710(m, bs, 256, l0)
	a = m.M
eJ:
	dH = g9 + -256
	if 255 < uint32(dH) {
		g9 = dH
		goto eI
	}
	ha = dH
eH:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nf&32 != 0 {
		goto I
	}
	ng = Fn1710(m, bs, ha, l0)
	a = m.M
I:
	m.G0 = bs + 256
	aa = dF
	goto m
eE:
	dG = aF
	goto eF
dV:
	nh = Fn1715(m, hd, hc, 0)
	a = m.M
	co = nh
	goto dW
dX:
	dM = aG
	goto dY
d3:
	hg = 0
	dO = dI
eK:
	hh = *(*int32)(unsafe.Add(a, uint32(dO)))
	if hh == 0 {
		aa = C
		goto m
	}
	hi = b + 372
	if hi != 0 {
		goto eL
	}
	dP = 0
eM:
	dQ = dP + hg
	if uint32(C) < uint32(dQ) {
		aa = C
		goto m
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if np&32 != 0 {
		goto eN
	}
	nq = Fn1710(m, b+372, dP, l0)
	a = m.M
eN:
	if uint32(dQ) < uint32(C) {
		hg = dQ
		dO = dO + 4
		goto eK
	}
	aa = C
	goto m
eL:
	no = Fn1715(m, hi, hh, 0)
	a = m.M
	dP = no
	goto eM
dM:
	dR = aH
	goto dN
dS:
	hl = c
	goto dT
dd:
	if i&2048 != 0 {
		f = dc
		ab = 1
		cr = 0
		aI = 33561440
		goto ah
	}
	dT = i & 1
	if dT != 0 {
		goto eO
	}
	hm = 33561438
eP:
	f = dc
	ab = dT
	cr = base.B2i32(dT == 0)
	aI = hm
	goto ah
eO:
	hm = 33561443
	goto eP
de:
	hn = base.B2i32(o != be)
	goto df
dg:
	if R&f < 0 {
		goto eQ
	}
	if f == R {
		goto eR
	}
	ho = base.B2i32(f < R)
eS:
	if ho == 0 {
		goto eT
	}
	aJ = 33729504
	goto l
eU:
	if o^be|(f^R) == 0 {
		goto eV
	}
	hr = 33729512
eW:
	aJ = hr
	goto l
eT:
	if o^be|(f^R) == 0 {
		goto eX
	}
	hq = 33729512
eY:
	aJ = hq
	goto l
eQ:
	if f == R {
		goto eZ
	}
	hp = base.B2i32(R < f)
e0:
	if hp == 0 {
		goto eU
	}
	aJ = 33729504
	goto l
eR:
	ho = base.B2i32(uint64(o) < uint64(be))
	goto eS
eZ:
	hp = base.B2i32(uint64(be) < uint64(o))
	goto e0
eX:
	hq = 33729496
	goto eY
eV:
	hr = 33729496
	goto eW
dh:
	hs = 1
	goto di
dl:
	hH = b + 352
	nM = m.G0
	bx = nM - 16
	m.G0 = bx
	nN = Fn1912(m, o, f, o, f)
	a = m.M
	if nN == 0 {
		goto e1
	}
	b3 = o
	b4 = f
	bz = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b+492))) = bz
	*(*int64)(unsafe.Add(a, uint32(hH)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(hH))) = b3
	m.G0 = bx + 16
	hM = b + 336
	lR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	lS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	nP = m.G0
	hN = 16
	bA = nP - hN
	m.G0 = bA
	Fn1910(m, bA, lR, lS, lR, lS)
	a = m.M
	p6 = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	p7 = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(hM))) = p7
	*(*int64)(unsafe.Add(a, uint32(hM)+8)) = p6
	m.G0 = bA + hN
	E = *(*int64)(unsafe.Add(a, uint32(b)+336))
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	v = 0
	fs = u & 9223372036854775807
	lT = 9223090561878065152
	if fs == lT {
		goto e2
	}
	hO = base.B2i32(uint64(lT) < uint64(fs))
e3:
	if hO != 0 {
		aN = 33729488
		goto n
	}
	if base.B2i32(v|E|(0|fs) == 0) == 0 {
		goto e4
	}
	aN = 33729496
n:
	lU = *(*int64)(unsafe.Add(a, uint32(aN)))
	if lU&4294967296 == 0 {
		goto e5
	}
	hT = base.I32_wrap_i64(lU)
e6:
	if hT == 0 {
		goto e7
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hU + -1
	hV = B | 32
	if hV != 97 {
		goto e8
	}
	goto X
dj:
	ht = base.B2i32(o != 0)
	goto dk
dm:
	hv = base.B2i32(o != 0)
	goto dn
do:
	hw = base.B2i32(o != 0)
	goto dp
dq:
	dU = aL
	goto dr
dy:
	hB = 33561541
	goto dz
dA:
	hC = 33561577
	goto dB
dC:
	hD = hB
	goto dD
dE:
	dX = aM
	goto dF
dK:
	hG = c
	goto dL
e1:
	hI = 0
	hJ = base.I32_wrap_i64(int64(uint64(f) >> 48))
	hK = 32767
	hL = hJ & hK
	if hL == hK {
		b3 = o
		b4 = f
		bz = hI
		goto t
	}
	if hL != 0 {
		goto e9
	}
	if o|f&281474976710655 == 0 {
		b3 = o
		b4 = f
		bz = hI
		goto t
	}
	lM = 16
	lN = f<<(uint(lM)%64) | int64(uint64(o)>>48)
	if lN != 0 {
		goto fa
	}
	lO = base.I64_clz(o<<(uint(lM)%64)) + 64
fb:
	by = base.I32_wrap_i64(lO)
	cu = 127
	Fn1925(m, bx, o, f, (by+1)&cu)
	a = m.M
	p4 = *(*int64)(unsafe.Add(a, uint32(bx)))
	nO = base.B2i32(uint32(by&cu) < 111)
	if uint32(by&cu) < 111 {
		goto fc
	}
	lP = 0
fd:
	p5 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	if uint32(by&cu) < 111 {
		goto fe
	}
	lQ = 0
ff:
	b3 = lP
	b4 = f&int64(-9223372036854775807-1) | lQ | 4611123068473966592
	bz = -16382 - by
	goto t
e9:
	b3 = o
	b4 = f&-9223090561878065153 | 4611123068473966592
	bz = hJ&32767 + -16382
	goto t
fa:
	lO = base.I64_clz(lN)
	goto fb
fc:
	lP = p4
	goto fd
fe:
	lQ = p5 & 281474976710655
	goto ff
an:
	cv = 0
	nR = base.B2i32(ao < cv)
	if ao < cv {
		goto fg
	}
	h0 = 6912
fh:
	D = b + 496 + h0
	dZ = D
	b5 = lV
	ft = lW
fi:
	h1 = 0
	nS = m.G0
	cw = nS - 16
	m.G0 = cw
	if b5 < 0 {
		aq = h1
		goto J
	}
	h2 = base.I32_wrap_i64(int64(uint64(b5) >> 48))
	h3 = h2 & 32767
	if uint32(h3) < 16383 {
		aq = h1
		goto J
	}
	if uint32(h3+-16415) < 4294967264 {
		aq = -1
		goto J
	}
	Fn1924(m, cw, ft, b5&281474976710655|281474976710656, (111-h2)&127)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(cw)))
	aq = nT
J:
	m.G0 = cw + 16
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aq
	h4 = b + 304
	nU = m.G0
	bC = nU - 16
	m.G0 = bC
	if aq != 0 {
		goto fj
	}
	lX = 0
	lY = lX
	lZ = lX
fk:
	*(*int64)(unsafe.Add(a, uint32(h4))) = lY
	*(*int64)(unsafe.Add(a, uint32(h4)+8)) = lZ
	m.G0 = bC + 16
	h6 = b + 288
	qc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	qd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	nV = m.G0
	h7 = 16
	bD = nV - h7
	m.G0 = bD
	Fn1910(m, bD, ft, b5, qc, qd^int64(-9223372036854775807-1))
	a = m.M
	qe = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	qf = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(h6))) = qf
	*(*int64)(unsafe.Add(a, uint32(h6)+8)) = qe
	m.G0 = bD + h7
	qg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	q = 0
	Fn1908(m, b+272, qg, qh, q, 4619810130798575616)
	a = m.M
	d0 = dZ + 4
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	fu = S & 9223372036854775807
	l5 = 9223090561878065152
	if fu == l5 {
		goto fl
	}
	h8 = base.B2i32(uint64(l5) < uint64(fu))
fm:
	if h8 != 0 {
		aO = 33729488
		goto o
	}
	if base.B2i32(q|az|(0|fu) == 0) == 0 {
		goto fn
	}
	aO = 33729496
o:
	l6 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if l6&4294967296 == 0 {
		goto fo
	}
	id = base.I32_wrap_i64(l6)
fp:
	if id != 0 {
		dZ = d0
		b5 = S
		ft = az
		goto fi
	}
	if 1 <= ao {
		goto fq
	}
	d4 = d0
	d5 = D
	d6 = ao
fr:
	if -1 < d6 {
		ac = d4
		H = d5
		goto fs
	}
	nY = base.I32_div_u_s(ap+45, int32(9))
	ik = nY + 1
	ar = d4
	aQ = d5
	il = d6
ft:
	im = 0 - il
	in = 9
	if uint32(im) < uint32(in) {
		goto fu
	}
	bG = in
fv:
	if uint32(aQ) < uint32(ar) {
		goto fw
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if nZ != 0 {
		goto fx
	}
	io = 4
fy:
	cA = ar
	d9 = io
ao:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ea = n1 + bG
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ea
	eb = aQ + d9
	if bB == 102 {
		goto fz
	}
	ec = eb
fA:
	it = 2
	if ik < (cA-ec)>>(uint(it)%32) {
		goto fB
	}
	ed = cA
fC:
	if ea < 0 {
		ar = ed
		aQ = eb
		il = ea
		goto ft
	}
	ac = ed
	H = eb
fs:
	if uint32(ac) <= uint32(H) {
		aR = 0
		goto ap
	}
	iu = (D - H) >> 2 * 9
	iv = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(iv) < 10 {
		aR = iu
		goto ap
	}
	iw = 10
	ix = iu
fD:
	iy = ix + 1
	iz = iw * 10
	if uint32(iz) <= uint32(iv) {
		iw = iz
		ix = iy
		goto fD
	}
	aR = iy
ap:
	if bB == 102 {
		goto fE
	}
	iA = aR
fF:
	n2 = base.B2i32(bB == 103)
	iB = ap - iA - base.B2i32(ap != 0)&n2
	if (ac-D)>>2*9+-9 <= iB {
		ek = ac
		I = H
		z = aR
		goto fG
	}
	if ao < cv {
		goto fH
	}
	ee = -58620
fI:
	iC = iB + 147456
	iD = 9
	iE = base.I32_div_s(iC, iD)
	iF = iE << 2
	P = b + 496 + ee + iF
	ef = iC - iE*iD
	if 7 < ef {
		as = 10
		goto aq
	}
	iG = 8 - ef
	iH = 7
	iI = iG & iH
	if uint32(ef+-1) < uint32(iH) {
		iM = 10
		goto fJ
	}
	iJ = 10
	iK = iG & -8
fK:
	eg = iJ * 100000000
	iL = iK + -8
	if iL != 0 {
		iJ = eg
		iK = iL
		goto fK
	}
	if iI == 0 {
		as = eg
		goto aq
	}
	iM = eg
fJ:
	iN = iM
	iO = iI
fL:
	iP = iN * 10
	iQ = iO + -1
	if iQ != 0 {
		iN = iP
		iO = iQ
		goto fL
	}
	as = iP
aq:
	iR = P + 4
	eh = *(*int32)(unsafe.Add(a, uint32(P)))
	iS = base.I32_div_u_s(eh, as)
	cB = eh - iS*as
	if cB != 0 {
		goto fM
	}
	if iR == ac {
		cD = H
		cE = aR
		cF = P
		goto K
	}
fM:
	if iS&1 != 0 {
		goto fN
	}
	fx = 4643211215818981376
	fy = 0
	if as != 1000000000 {
		K = fy
		bf = fx
		goto L
	}
	if uint32(P) <= uint32(H) {
		K = fy
		bf = fx
		goto L
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(P+-4))))
	if n3&1 == 0 {
		K = fy
		bf = fx
		goto L
	}
fN:
	K = 1
	bf = 4643211215818981376
L:
	if iR == ac {
		goto fO
	}
	l9 = 4611545280939032576
fP:
	iT = int32(uint32(as) >> 1)
	if cB == iT {
		goto fQ
	}
	ma = 4611545280939032576
fR:
	if uint32(cB) < uint32(iT) {
		goto fS
	}
	dd = ma
fT:
	if cr != 0 {
		F = bf
		fz = dd
		goto ar
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if n4 != 45 {
		F = bf
		fz = dd
		goto ar
	}
	mb = int64(-9223372036854775807 - 1)
	F = bf ^ mb
	fz = dd | mb
ar:
	iU = eh - cB
	*(*int32)(unsafe.Add(a, uint32(P))) = iU
	iV = b + 256
	n5 = m.G0
	iW = 16
	bH = n5 - iW
	m.G0 = bH
	Fn1910(m, bH, K, F, 0, fz)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(iV))) = ql
	*(*int64)(unsafe.Add(a, uint32(iV)+8)) = qk
	m.G0 = bH + iW
	bg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	iX = 33729488
	fA = ai & 9223372036854775807
	mc = 9223090561878065152
	if fA == mc {
		goto fU
	}
	iY = base.B2i32(uint64(mc) < uint64(fA))
fV:
	if iY != 0 {
		at = iX
		goto i
	}
	fB = F & 9223372036854775807
	md = 9223090561878065152
	if fB == md {
		goto fW
	}
	iZ = base.B2i32(uint64(md) < uint64(fB))
fX:
	if iZ != 0 {
		at = iX
		goto i
	}
	if base.B2i32(K|bg|(fB|fA) == 0) == 0 {
		goto fY
	}
	at = 33729496
i:
	me = *(*int64)(unsafe.Add(a, uint32(at)))
	if me&4294967296 == 0 {
		goto fZ
	}
	i4 = base.I32_wrap_i64(me)
f0:
	if i4 == 0 {
		cD = H
		cE = aR
		cF = P
		goto K
	}
	i5 = iU + as
	*(*int32)(unsafe.Add(a, uint32(P))) = i5
	if uint32(i5) < 1000000000 {
		bI = H
		ej = P
		goto f1
	}
	au = b + 492 + (ee + iF)
	cC = H
f2:
	*(*int32)(unsafe.Add(a, uint32(au+4))) = 0
	if uint32(cC) <= uint32(au) {
		ei = cC
		goto f3
	}
	i6 = cC + -4
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	ei = i6
f3:
	n6 = *(*int32)(unsafe.Add(a, uint32(au)))
	i7 = n6 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = i7
	if 999999999 < uint32(i7) {
		au = au + -4
		cC = ei
		goto f2
	}
	bI = ei
	ej = au + 0
f1:
	i8 = (D - bI) >> 2 * 9
	i9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(i9) < 10 {
		cD = bI
		cE = i8
		cF = ej
		goto K
	}
	ja = 10
	jb = i8
f4:
	jc = jb + 1
	jd = ja * 10
	if uint32(jd) <= uint32(i9) {
		ja = jd
		jb = jc
		goto f4
	}
	cD = bI
	cE = jc
	cF = ej
K:
	je = cF + 4
	if uint32(je) < uint32(ac) {
		goto f5
	}
	jf = ac
f6:
	ek = jf
	I = cD
	z = cE
fG:
	J = ek
	el = ek - D
f7:
	n7 = base.B2i32(uint32(J) <= uint32(I))
	if uint32(J) <= uint32(I) {
		goto f8
	}
	jg = -4
	jh = J + jg
	n8 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if n8 == 0 {
		J = jh
		el = el + jg
		goto f7
	}
f8:
	if bB == 103 {
		goto f9
	}
	t = ap
	av = B
	bL = i & 8
M:
	es = t | bL
	if es != 0 {
		goto ga
	}
	jx = 2147483646
gb:
	if jx < t {
		goto b
	}
	et = t + base.B2i32(es != 0) + 1
	ob = base.B2i32(av&-33 != 70)
	if av&-33 != 70 {
		goto gc
	}
	if et^2147483647 < z {
		goto b
	}
	jy = 0
	if jy < z {
		goto gd
	}
	jz = jy
ge:
	jK = jz
	ey = cr
gf:
	jL = jK + et
	if ab^2147483647 < jL {
		goto b
	}
	ad = jL + ab
	ez = i & 73728
	if ez != 0 {
		goto N
	}
	if c <= ad {
		goto N
	}
	aS = c - ad
	cK = 256
	od = base.B2i32(uint32(aS) < uint32(cK))
	if uint32(aS) < uint32(cK) {
		goto gg
	}
	eA = cK
gh:
	if eA == 0 {
		goto gi
	}
	base.MemoryFill(m, b+7872, int32(32), eA)
gi:
	if uint32(aS) < uint32(cK) {
		jN = aS
		goto gj
	}
	jM = aS
gk:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oe&32 != 0 {
		goto gl
	}
	of = Fn1710(m, b+7872, 256, l0)
	a = m.M
gl:
	eB = jM + -256
	if 255 < uint32(eB) {
		jM = eB
		goto gk
	}
	jN = eB
gj:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if og&32 != 0 {
		goto N
	}
	oh = Fn1710(m, b+7872, jN, l0)
	a = m.M
N:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oi&32 != 0 {
		goto gm
	}
	oj = Fn1710(m, aI, ab, l0)
	a = m.M
gm:
	if ez != 65536 {
		goto O
	}
	if c <= ad {
		goto O
	}
	aT = c - ad
	cL = 256
	ok = base.B2i32(uint32(aT) < uint32(cL))
	if uint32(aT) < uint32(cL) {
		goto gn
	}
	eC = cL
gp:
	if eC == 0 {
		goto gq
	}
	base.MemoryFill(m, b+7872, int32(48), eC)
gq:
	if uint32(aT) < uint32(cL) {
		jP = aT
		goto gr
	}
	jO = aT
gs:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ol&32 != 0 {
		goto gt
	}
	om = Fn1710(m, b+7872, 256, l0)
	a = m.M
gt:
	eD = jO + -256
	if 255 < uint32(eD) {
		jO = eD
		goto gs
	}
	jP = eD
gr:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if on&32 != 0 {
		goto O
	}
	oo = Fn1710(m, b+7872, jP, l0)
	a = m.M
O:
	if av&-33 != 70 {
		goto cm
	}
	if uint32(D) < uint32(I) {
		goto gu
	}
	cM = I
gv:
	bM = cM
gw:
	jQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if jQ == 0 {
		goto gx
	}
	cN = jQ
	bN = 8
gy:
	jR = 10
	jS = base.I32_div_u_s(cN, jR)
	op = cN - jS*jR | 48
	*(*uint8)(unsafe.Add(a, uint32(b+448+bN))) = uint8(op)
	jT = bN + -1
	if 9 < uint32(cN) {
		cN = jS
		bN = jT
		goto gy
	}
	jU = bN + 0
	jV = jU + (b + 448)
	if bM == cM {
		goto gz
	}
	if bN+1 < 2 {
		aU = jV
		goto u
	}
	eE = jU
gA:
	eF = b + 448
	jW = fK + eE
	if uint32(eF) < uint32(jW) {
		goto gB
	}
	bO = jW
gC:
	jX = eE + eF - bO
	if jX == 0 {
		aU = bO
		goto u
	}
	base.MemoryFill(m, bO, int32(48), jX)
	aU = bO
u:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if or&32 != 0 {
		goto gD
	}
	os = Fn1710(m, aU, al-aU, l0)
	a = m.M
gD:
	cO = bM + 4
	if uint32(cO) <= uint32(D) {
		bM = cO
		goto gw
	}
	if es == 0 {
		goto as
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ot&32 != 0 {
		goto as
	}
	ou = Fn1710(m, 33561751, 1, l0)
	a = m.M
as:
	if 1 <= t {
		goto gE
	}
	cQ = t
P:
	eL = 9
	kb = cQ + eL
	oy = m.G0
	bR = oy - 256
	m.G0 = bR
	if kb <= eL {
		goto at
	}
	aV = kb - eL
	cR = 256
	oz = base.B2i32(uint32(aV) < uint32(cR))
	if uint32(aV) < uint32(cR) {
		goto gF
	}
	eM = cR
gG:
	if eM == 0 {
		goto gH
	}
	base.MemoryFill(m, bR, int32(48), eM)
gH:
	if uint32(aV) < uint32(cR) {
		kd = aV
		goto gI
	}
	kc = aV
gJ:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oA&32 != 0 {
		goto gK
	}
	oB = Fn1710(m, bR, 256, l0)
	a = m.M
gK:
	eN = kc + -256
	if 255 < uint32(eN) {
		kc = eN
		goto gJ
	}
	kd = eN
gI:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oC&32 != 0 {
		goto at
	}
	oD = Fn1710(m, bR, kd, l0)
	a = m.M
at:
	m.G0 = bR + 256
	goto B
e8:
	Fn1908(m, b+320, E, u, 0, 4619285842798575616)
	a = m.M
	hY = hU + -29
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hY
	if d < 0 {
		goto gL
	}
	hZ = d
gM:
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	ao = hY
	ap = hZ
	lV = p8
	lW = p9
	bB = hV
	goto an
e7:
	hW = B | 32
	if hW == 97 {
		goto X
	}
	if d < 0 {
		goto gN
	}
	hX = d
gO:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ao = nQ
	ap = hX
	lV = u
	lW = E
	bB = hW
	goto an
e2:
	hO = base.B2i32(E != v)
	goto e3
e4:
	if v&u < 0 {
		goto gP
	}
	if u == v {
		goto gQ
	}
	hP = base.B2i32(u < v)
gR:
	if hP == 0 {
		goto gS
	}
	aN = 33729504
	goto n
gT:
	if E^v|(u^v) == 0 {
		goto gU
	}
	hS = 33729512
gV:
	aN = hS
	goto n
gS:
	if E^v|(u^v) == 0 {
		goto gW
	}
	hR = 33729512
gX:
	aN = hR
	goto n
gP:
	if u == v {
		goto gY
	}
	hQ = base.B2i32(v < u)
gZ:
	if hQ == 0 {
		goto gT
	}
	aN = 33729504
	goto n
gQ:
	hP = base.B2i32(uint64(E) < uint64(v))
	goto gR
gY:
	hQ = base.B2i32(uint64(v) < uint64(E))
	goto gZ
gW:
	hR = 33729496
	goto gX
gU:
	hS = 33729496
	goto gV
e5:
	hT = 1
	goto e6
gN:
	hX = 6
	goto gO
gL:
	hZ = 6
	goto gM
fg:
	h0 = cv
	goto fh
fj:
	h5 = base.I32_clz(aq) ^ 31
	Fn1925(m, bC, base.I64_extend_i32_u(aq), 0, 112-h5)
	a = m.M
	qa = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	qb = *(*int64)(unsafe.Add(a, uint32(bC)))
	lY = qb
	lZ = base.I64_extend_i32_u(h5)<<48 + (qa ^ 281474976710656) + 4611404543450677248
	goto fk
fl:
	h8 = base.B2i32(az != q)
	goto fm
fn:
	if q&S < 0 {
		goto g0
	}
	if S == q {
		goto g1
	}
	h9 = base.B2i32(S < q)
g2:
	if h9 == 0 {
		goto g3
	}
	aO = 33729504
	goto o
g4:
	if az^q|(S^q) == 0 {
		goto g5
	}
	ic = 33729512
g6:
	aO = ic
	goto o
g3:
	if az^q|(S^q) == 0 {
		goto g7
	}
	ib = 33729512
g8:
	aO = ib
	goto o
g0:
	if S == q {
		goto g9
	}
	ia = base.B2i32(q < S)
ha:
	if ia == 0 {
		goto g4
	}
	aO = 33729504
	goto o
g1:
	h9 = base.B2i32(uint64(az) < uint64(q))
	goto g2
g9:
	ia = base.B2i32(uint64(q) < uint64(az))
	goto ha
g7:
	ib = 33729496
	goto g8
g5:
	ic = 33729496
	goto g6
fo:
	id = 1
	goto fp
fq:
	d1 = d0
	aP = D
	d2 = ao
hb:
	ie = 29
	if uint32(d2) < uint32(ie) {
		goto hc
	}
	d3 = ie
hd:
	ig = d1 + -4
	if uint32(ig) < uint32(aP) {
		bE = aP
		goto au
	}
	cx = ig
	l7 = 0
he:
	qi = int64(*(*uint32)(unsafe.Add(a, uint32(cx))))
	fv = qi<<(uint(base.I64_extend_i32_u(d3))%64) + l7
	l8 = 1000000000
	fw = base.I64_div_u_s(fv, l8)
	qj = fv - fw*l8
	*(*uint32)(unsafe.Add(a, uint32(cx))) = uint32(qj)
	ih = cx + -4
	if uint32(aP) <= uint32(ih) {
		cx = ih
		l7 = fw
		goto he
	}
	if uint64(fv) < 1000000000 {
		bE = aP
		goto au
	}
	ii = aP + -4
	*(*uint32)(unsafe.Add(a, uint32(ii))) = uint32(fw)
	bE = ii
au:
	bF = d1
hf:
	if uint32(bF) <= uint32(bE) {
		goto hg
	}
	ij = bF + -4
	nW = *(*int32)(unsafe.Add(a, uint32(ij)))
	if nW == 0 {
		bF = ij
		goto hf
	}
hg:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+492))
	cy = nX - d3
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cy
	if 0 < cy {
		d1 = bF
		aP = bE
		d2 = cy
		goto hb
	}
	d4 = bF
	d5 = bE
	d6 = cy
	goto fr
hc:
	d3 = d2
	goto hd
fu:
	bG = im
	goto fv
fw:
	ip = -1
	cz = aQ
	iq = 0
hh:
	ir = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = int32(uint32(ir)>>(uint(bG)%32)) + iq
	d7 = ir & int32(int64(ip<<(uint(bG)%32))^int64(ip)) * int32(base.Ui32(int32(1000000000))>>(uint(bG)%32))
	is = cz + 4
	if uint32(is) < uint32(ar) {
		cz = is
		iq = d7
		goto hh
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if n0 != 0 {
		goto hi
	}
	d8 = 4
hj:
	if d7 == 0 {
		cA = ar
		d9 = d8
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	cA = ar + 4
	d9 = d8
	goto ao
fx:
	io = 0
	goto fy
hi:
	d8 = 0
	goto hj
fz:
	ec = D
	goto fA
fB:
	ed = ec + ik<<(uint(it)%32)
	goto fC
fE:
	iA = 0
	goto fF
fH:
	ee = -65532
	goto fI
fO:
	l9 = 4611404543450677248
	goto fP
fQ:
	ma = l9
	goto fR
fS:
	dd = 4611123068473966592
	goto fT
fU:
	iY = base.B2i32(bg != 0)
	goto fV
fW:
	iZ = base.B2i32(K != 0)
	goto fX
fY:
	if F&ai < 0 {
		goto hk
	}
	if ai == F {
		goto hl
	}
	i0 = base.B2i32(ai < F)
hm:
	if i0 == 0 {
		goto hn
	}
	at = 33729504
	goto i
ho:
	if bg^K|(ai^F) == 0 {
		goto hp
	}
	i3 = 33729512
hq:
	at = i3
	goto i
hn:
	if bg^K|(ai^F) == 0 {
		goto hr
	}
	i2 = 33729512
hs:
	at = i2
	goto i
hk:
	if ai == F {
		goto ht
	}
	i1 = base.B2i32(F < ai)
hu:
	if i1 == 0 {
		goto ho
	}
	at = 33729504
	goto i
hl:
	i0 = base.B2i32(uint64(bg) < uint64(K))
	goto hm
ht:
	i1 = base.B2i32(uint64(K) < uint64(bg))
	goto hu
hr:
	i2 = 33729496
	goto hs
hp:
	i3 = 33729496
	goto hq
fZ:
	i4 = 1
	goto f0
f5:
	jf = je
	goto f6
f9:
	ji = -1
	if ap != 0 {
		goto hv
	}
	em = 1
hw:
	jj = base.B2i32(z < em) & base.B2i32(-5 < z)
	if jj != 0 {
		goto hx
	}
	jk = ji
hy:
	bJ = jk + em
	if jj != 0 {
		goto hz
	}
	jl = -2
hA:
	cG = jl + B
	jm = i & 8
	if jm != 0 {
		t = bJ
		av = cG
		bL = jm
		goto M
	}
	jn = -9
	if uint32(J) <= uint32(I) {
		bK = jn
		goto Q
	}
	en = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	if en == 0 {
		bK = jn
		goto Q
	}
	n9 = base.I32_rem_u_s(en, int32(10))
	if n9 != 0 {
		bK = 0
		goto Q
	}
	jo = 0
	jp = 10
hB:
	jq = jo + -1
	jr = jp * 10
	oa = base.I32_rem_u_s(en, jr)
	if oa == 0 {
		jo = jq
		jp = jr
		goto hB
	}
	bK = jq
Q:
	js = el >> 2 * 9
	if cG&-33 != 70 {
		goto hC
	}
	eo = 0
	jt = js + bK + -9
	if eo < jt {
		goto hD
	}
	ep = eo
hE:
	if bJ < ep {
		goto hF
	}
	ju = ep
hG:
	t = ju
	av = cG
	bL = eo
	goto M
hv:
	em = ap
	goto hw
hx:
	jk = z ^ ji
	goto hy
hz:
	jl = -1
	goto hA
hC:
	eq = 0
	jv = z + js + bK + -9
	if eq < jv {
		goto hH
	}
	er = eq
hI:
	if bJ < er {
		goto hJ
	}
	jw = er
hK:
	t = jw
	av = cG
	bL = eq
	goto M
hD:
	ep = jt
	goto hE
hF:
	ju = bJ
	goto hG
hH:
	er = jv
	goto hI
hJ:
	jw = bJ
	goto hK
ga:
	jx = 2147483645
	goto gb
gc:
	if z != 0 {
		goto hL
	}
	ev = A
	cI = A
hM:
	if 1 < A-cI {
		cJ = ev
		goto av
	}
	ew = ev + (b + 446 - cI)
	jH = cI - (b + 436) + -10
	if jH == 0 {
		cJ = ew
		goto av
	}
	base.MemoryFill(m, ew, int32(48), jH)
	cJ = ew
av:
	ex = cJ + -2
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(av)
	if z < 0 {
		goto hN
	}
	jI = 43
hO:
	*(*uint8)(unsafe.Add(a, uint32(cJ+-1))) = uint8(jI)
	jJ = A - ex
	if et^2147483647 < jJ {
		goto b
	}
	jK = jJ
	ey = ex
	goto gf
gd:
	jz = z
	goto ge
hL:
	jA = z >> 31
	cH = z ^ jA - jA
	jB = A
	jC = A
hP:
	jD = -1
	eu = jB + jD
	jE = 10
	jF = base.I32_div_u_s(cH, jE)
	oc = cH - jF*jE | 48
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(oc)
	jG = jC + jD
	if 9 < uint32(cH) {
		cH = jF
		jB = eu
		jC = jG
		goto hP
	}
	ev = eu
	cI = jG
	goto hM
hN:
	jI = 45
	goto hO
gg:
	eA = aS
	goto gh
gn:
	eC = aT
	goto gp
gu:
	cM = D
	goto gv
aw:
	oq = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(oq)
	aU = fL
	goto u
gx:
	if bM != cM {
		eE = 9
		goto gA
	}
	goto aw
gz:
	if jT != 8 {
		aU = jV
		goto u
	}
	goto aw
gB:
	bO = eF
	goto gC
gE:
	if !(uint32(cO) < uint32(J)) {
		cQ = t
		goto P
	}
	bP = t
	eG = cO
hQ:
	jY = *(*int32)(unsafe.Add(a, uint32(eG)))
	if jY != 0 {
		goto hR
	}
	j5 = al
	eH = al
hS:
	j6 = b + 448
	eI = j5 + j6 - eH
	j7 = eH - j6
	if j7 == 0 {
		eJ = eI
		goto ax
	}
	base.MemoryFill(m, eI, int32(48), j7)
	eJ = eI
ax:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ow&32 != 0 {
		goto hT
	}
	j8 = 9
	if uint32(bP) < uint32(j8) {
		goto hU
	}
	j9 = j8
hV:
	ox = Fn1710(m, eJ, j9, l0)
	a = m.M
hT:
	eK = bP + -9
	ka = eG + 4
	if uint32(J) <= uint32(ka) {
		cQ = eK
		goto P
	}
	if 9 < bP {
		bP = eK
		eG = ka
		goto hQ
	}
	cQ = eK
	goto P
hR:
	cP = jY
	jZ = al
	j0 = al
hW:
	j1 = -1
	bQ = jZ + j1
	j2 = 10
	j3 = base.I32_div_u_s(cP, j2)
	ov = cP - j3*j2 | 48
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(ov)
	j4 = j0 + j1
	if 9 < uint32(cP) {
		cP = j3
		jZ = bQ
		j0 = j4
		goto hW
	}
	if uint32(bQ) <= uint32(b+448) {
		eJ = bQ
		goto ax
	}
	j5 = bQ
	eH = j4
	goto hS
hU:
	j9 = bP
	goto hV
gF:
	eM = aV
	goto gG
cn:
	ke = J
	goto co
cq:
	oF = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(oF)
	aW = fL
	goto cs
ct:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oG&32 != 0 {
		goto hX
	}
	oH = Fn1710(m, aW, 1, l0)
	a = m.M
hX:
	eQ = aW + 1
	if bS|bL == 0 {
		aX = eQ
		goto r
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oI&32 != 0 {
		aX = eQ
		goto r
	}
	oJ = Fn1710(m, 33561751, 1, l0)
	a = m.M
	aX = eQ
	goto r
cw:
	kj = eR
	goto cx
cy:
	eU = aY
	goto cz
ce:
	eW = aZ
	goto cf
ck:
	kq = c
	goto cl
bj:
	kv = d + -27
	kw = ku
	mf = 4612530443357519872
	mg = 0
hY:
	Fn1908(m, b+240, mg, mf, 0, 4612530443357519872)
	a = m.M
	kx = kv + 1
	mh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	mi = *(*int64)(unsafe.Add(a, uint32(b)+240))
	ky = kw + -1
	if ky != 0 {
		kv = kx
		kw = ky
		mf = mh
		mg = mi
		goto hY
	}
	kz = 0 - kx
	fC = mh
	fD = mi
	goto bk
bn:
	kG = b + 96
	o2 = m.G0
	kH = 16
	bW = o2 - kH
	m.G0 = bW
	Fn1910(m, bW, E, u, b7, b6)
	a = m.M
	qI = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	qJ = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(kG))) = qJ
	*(*int64)(unsafe.Add(a, uint32(kG)+8)) = qI
	m.G0 = bW + kH
	kI = b + 80
	qK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	qL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	o3 = m.G0
	kJ = 16
	bX = o3 - kJ
	m.G0 = bX
	Fn1910(m, bX, qK, qL, b7, b6^int64(-9223372036854775807-1))
	a = m.M
	qM = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	qN = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(kI))) = qN
	*(*int64)(unsafe.Add(a, uint32(kI)+8)) = qM
	m.G0 = bX + kJ
	qO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	qP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	fE = qO
	fF = qP
	goto Y
bo:
	o5 = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+447)) = uint8(o5)
	e0 = fK
	goto bq
br:
	kO = 45
	goto bs
bu:
	Fn1924(m, cZ, fG, bh&281474976710655|281474976710656, (111-kP)&127)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if -1 < bh {
		goto hZ
	}
	kS = 0 - kR
h0:
	aw = kS
	goto Z
hZ:
	kS = kR
	goto h0
bv:
	kU = 31
	kV = aw >> (uint(kU) % 32)
	kW = aw ^ kV - kV
	mp = 0
	kX = base.I32_clz(kW) ^ kU
	Fn1925(m, bZ, base.I64_extend_i32_u(kW), mp, 112-kX)
	a = m.M
	qQ = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	if aw < 0 {
		goto h1
	}
	mq = mp
h2:
	qR = *(*int64)(unsafe.Add(a, uint32(bZ)))
	mr = qR
	ms = base.I64_extend_i32_u(kX)<<48 + (qQ ^ 281474976710656) + 4611404543450677248 | mq
	goto bw
h1:
	mq = int64(-9223372036854775807 - 1)
	goto h2
bx:
	kZ = base.B2i32(w != r)
	goto by
bz:
	if r&p < 0 {
		goto h3
	}
	if p == r {
		goto h4
	}
	k0 = base.B2i32(p < r)
h5:
	if k0 == 0 {
		goto h6
	}
	a0 = 33729504
	goto j
h7:
	if w^r|(p^r) == 0 {
		goto h8
	}
	k3 = 33729512
h9:
	a0 = k3
	goto j
h6:
	if w^r|(p^r) == 0 {
		goto ia
	}
	k2 = 33729512
ib:
	a0 = k2
	goto j
h3:
	if p == r {
		goto ic
	}
	k1 = base.B2i32(r < p)
id:
	if k1 == 0 {
		goto h7
	}
	a0 = 33729504
	goto j
h4:
	k0 = base.B2i32(uint64(w) < uint64(r))
	goto h5
ic:
	k1 = base.B2i32(uint64(r) < uint64(w))
	goto id
ia:
	k2 = 33729496
	goto ib
h8:
	k3 = 33729496
	goto h9
bA:
	k4 = 1
	goto bB
bC:
	k6 = base.B2i32(w != x)
	goto bD
bE:
	if x&p < 0 {
		goto ie
	}
	if p == x {
		goto ig
	}
	k7 = base.B2i32(p < x)
ih:
	if k7 == 0 {
		goto ii
	}
	a1 = 33729504
	goto k
ij:
	if w^x|(p^x) == 0 {
		goto ik
	}
	la = 33729512
il:
	a1 = la
	goto k
ii:
	if w^x|(p^x) == 0 {
		goto im
	}
	k9 = 33729512
in:
	a1 = k9
	goto k
ie:
	if p == x {
		goto io
	}
	k8 = base.B2i32(x < p)
ip:
	if k8 == 0 {
		goto ij
	}
	a1 = 33729504
	goto k
ig:
	k7 = base.B2i32(uint64(w) < uint64(x))
	goto ih
io:
	k8 = base.B2i32(uint64(x) < uint64(w))
	goto ip
im:
	k9 = 33729496
	goto in
ik:
	la = 33729496
	goto il
bF:
	lb = 1
	goto bG
bH:
	le = d + 2
	goto bI
bJ:
	e4 = le
	goto bK
bL:
	e6 = a2
	goto bM
bS:
	e8 = a3
	goto bT
bZ:
	fa = ax
	goto b0
b6:
	fc = a4
	goto b7
cc:
	ln = c
	goto cd
aP:
	c5 = ag
	goto aQ
aR:
	Q = c
	goto aS
aT:
	ff = a8
	goto aU
a0:
	fh = a9
	goto a1
a6:
	fj = ba
	goto a7
bd:
	fl = bb
	goto be
}

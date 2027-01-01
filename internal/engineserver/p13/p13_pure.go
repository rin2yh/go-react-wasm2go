package p13

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p12"
	"unsafe"
)

func Fn46(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn475(m, b+2208)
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
	cq = Fn471(m, fW, cp*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = cq
	if cq != 0 {
		goto aa
	}
	Fn1129(m)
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
	bP = Fn2073(m, ax, ax)
	a = m.M
	d0 = ax << 3
	if d0 == i6 {
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	i9 = *(*int32)(unsafe.Add(a, uint32(bQ+bP)+4))
	base.MemoryCopy(m, bQ+i9, bQ+104328, d0)
ae:
	if ax < 1 {
		goto af
	}
	ja = 0
	jb = *(*int32)(unsafe.Add(a, _consts[10]))
	bR = 104328
	bS = ja
	bT = jb
ag:
	fN = *(*int64)(unsafe.Add(a, uint32(bT+bR)))
	if fN&-8796093022208 != -1618481116086272 {
		d1 = bT
		goto ah
	}
	jc = Fn2082(m, base.I32_wrap_i64(fN))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(T)+16)) = base.F64_convert_i32_u(jc)
	fO = 72
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = fO
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = fO
	lR = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(T))) = lR
	Fn2079(m, bP, bS, T)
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
	Fn752(m, b+1416, b+64, b+48, b+32, b+16)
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
	Fn2001(m, b)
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
	dM = Fn471(m, iA, dL*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = dM
	if dM != 0 {
		goto ao
	}
	Fn1129(m)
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
	Fn2112(m, b+2064, b+720, 328, 1192752)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fc
	fd = 4679738641361141760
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
	Fn674(m, b+1664, b+704, b+688)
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
	Fn2112(m, b+1632, b+672, 328, 1192824)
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
	do = Fn1983(m, dn, 6)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, _consts[10]))
	dp = do + hC
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(dp))) = l + 252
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
	bx = Fn2073(m, at, at)
	a = m.M
	dx = at << 3
	if dx == hM {
		goto av
	}
	by = *(*int32)(unsafe.Add(a, _consts[10]))
	hP = *(*int32)(unsafe.Add(a, uint32(by+bx)+4))
	base.MemoryCopy(m, by+hP, by+104280, dx)
av:
	if at < 1 {
		goto aw
	}
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[10]))
	bz = 104280
	bA = hQ
	bB = hR
ax:
	fh = *(*int64)(unsafe.Add(a, uint32(bB+bz)))
	if fh&-8796093022208 != -1618481116086272 {
		dy = bB
		goto ay
	}
	hS = Fn2082(m, base.I32_wrap_i64(fh))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(S)+16)) = base.F64_convert_i32_u(hS)
	fi = 72
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = fi
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = fi
	kH = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(S))) = kH
	Fn2079(m, bx, bA, S)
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
	Fn1004(m, b+1600, b+656, 1060128, b+640)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
az:
	fk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fk
	fl = 4679738641361141760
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
	Fn673(m, b+1568, b+624, b+608, b+592)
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
	Fn1041(m, au, w)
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
	Fn2112(m, b+2000, b+544, 328, 1192896)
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
	Fn682(m, b+1520, b+528, b+512)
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
	Fn1337(m, b+1496, b+496, b+480, b+464, 0, b+1512)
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
	Fn2001(m, b+320)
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
	dj = Fn471(m, hw, di*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = dj
	if dj != 0 {
		goto aQ
	}
	Fn1129(m)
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
	Fn1312(m, b+1712, b+752, b+736)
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
	Fn2112(m, b+2192, b+1216, 104120, 1193184)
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
	Fn2112(m, b+1288, b+1200, 104120, 1193256)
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
	Fn2079(m, ai, 0, b+1184)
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
	Fn2112(m, b+1272, b+1168, 104120, 1193328)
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
	Fn2079(m, ai, 1, b+1152)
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
	Fn582(m, b+1760, b+848)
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
	c9 = Fn471(m, g1, c8*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = c9
	if c9 != 0 {
		goto a6
	}
	Fn1129(m)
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
	Fn828(m, b+1792, b+944, b+928, b+912)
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
	Fn828(m, b+1776, b+896, b+880, b+864)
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
	cw = Fn1983(m, cv, 6)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, _consts[10]))
	cx = cw + f3
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cx))) = y + 250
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
	Fn672(m, b+2144, b+1088, b+1072, 132808088)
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
	cz = Fn1983(m, cy, 6)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, _consts[10]))
	cA = cz + f5
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cA))) = y + 251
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
	a6 = Fn2073(m, al, al)
	a = m.M
	cI = al << 3
	if cI == gf {
		goto bl
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
	gi = *(*int32)(unsafe.Add(a, uint32(a7+a6)+4))
	base.MemoryCopy(m, a7+gi, a7+104256, cI)
bl:
	if al < 1 {
		goto bm
	}
	gj = 0
	gk = *(*int32)(unsafe.Add(a, _consts[10]))
	a8 = 104256
	a9 = gj
	ba = gk
bn:
	eL = *(*int64)(unsafe.Add(a, uint32(ba+a8)))
	if eL&-8796093022208 != -1618481116086272 {
		cJ = ba
		goto bo
	}
	gl = Fn2082(m, base.I32_wrap_i64(eL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(J)+16)) = base.F64_convert_i32_u(gl)
	eM = 72
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = eM
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = eM
	jN = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(J))) = jN
	Fn2079(m, a6, a9, J)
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
	Fn1004(m, b+1872, b+1056, 1060056, b+1040)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
bp:
	eO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eO
	eP = 4679738641361141760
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
	Fn673(m, b+1840, b+1024, b+1008, b+992)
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
	gq = Fn983(m)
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
	eU = 4679388446907695104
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
	cS = Fn471(m, gG, cR*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = cS
	if cS != 0 {
		goto bw
	}
	Fn1129(m)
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
	ga = Fn2005(m, cD, 7)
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
	gu = Fn2093(m, cM, bb, cN)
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
	gM = Fn2005(m, cY, 72)
	a = m.M
	ao = gM
	goto a9
bb:
	gU = Fn2005(m, c2, 72)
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
	e0 = 4679704006744866816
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
	Fn672(m, b+1744, b+816, b+800, 1865583036)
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
	Fn1312(m, b+2128, b+784, b+768)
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
	hm = Fn2005(m, df, 72)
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
	hH = Fn2005(m, ds, 7)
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
		Fn1984(m, w+32, ac)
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
	Fn2003(m, 42, 73352)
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
	ie = Fn2005(m, dE, 7)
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
	Fn2112(m, b+1984, b+432, 328, 1192968)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	fw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fw
	fx = 4679738641361141760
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
	Fn673(m, b+1480, b+416, b+400, b+384)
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
	Fn2112(m, b+1984, b+368, 328, 1193040)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fz
	fA = 4679738641361141760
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
	Fn802(m, b+1448, b+352, b+336)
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
	Fn1312(m, b+1336, b+304, b+288)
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
	Fn2112(m, b+2064, b+256, 104296, 1193112)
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
		Fn1984(m, q+32, ad)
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
	Fn1046(m, q+32, q)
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
	iT = Fn2093(m, dV, bL, dW)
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
	Fn2003(m, 42, 73624)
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
	dY = Fn1983(m, dX, 6)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, _consts[10]))
	dZ = dY + iZ
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(dZ))) = iY + 253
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
	Fn1115(m, b+1984, b+128, b+112)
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
	Fn2112(m, b+1920, b+192, 104296, 1266336)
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
	Fn1301(m, b+1984, b+176, b+160, b+144)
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
	Fn23(m, bX, d4)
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
func Fn206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn475(m, b+3488)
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
	Fn204(m, b+3472, l2, b+232)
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
	Fn205(m, b+3152, l2, b+296, b+280)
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
	Fn2112(m, b+3456, b+2024, 75088, 1193904)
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
	Fn205(m, b+3440, l2, b+2008, b+1992)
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
	Fn2112(m, b+3456, b+1912, 73696, 1193976)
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
	Fn205(m, b+3440, l2, b+1896, b+1880)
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
	Fn204(m, b+3376, l2, b+728)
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
	Fn612(m, b+2240, b+760, b+744)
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
	bu = *(*float64)(unsafe.Add(a, uint32(z)+1992))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2000)))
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
	bv = *(*float64)(unsafe.Add(a, uint32(z)+1976))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1984)))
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
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(z)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dw
	mE = *(*float64)(unsafe.Add(a, uint32(z)+2024))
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
	dz = 4679848592523919360
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	Fn204(m, b+3472, l2, b+488)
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
	Fn2112(m, b+2912, b+1768, 320, 1194192)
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
	Fn2112(m, b+3456, b+1752, 320, 1194264)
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
	Fn2112(m, b+2896, b+1736, 104472, 1194336)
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
	Fn2112(m, b+2880, b+1720, 104480, 1194408)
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
		dV = float64(62328)
		goto aB
	}
	fg = Fn955(m)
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
	cF = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cD
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cE
	Fn672(m, b+2864, b+1704, b+1688, 597382131)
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
		dW = float64(62328)
		goto aC
	}
	fk = Fn955(m)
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
	cI = 4681898082198093824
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
	Fn675(m, b+2800, b+1672, b+1656, b+1640, 597382131)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ib
	Fn2112(m, b+3408, b+1624, 104120, 1194480)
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
		dX = float64(62328)
		goto aD
	}
	fp = Fn955(m)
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
	cL = 4681898082198093824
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
	Fn675(m, b+2768, b+1608, b+1592, b+1576, 597382131)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cM
	cN = 4681917873407393792
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cN
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cM
	Fn1303(m, b+3312, b+1560, b+1544)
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
	cS = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cS
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cR
	Fn1315(m, b+2720, b+1480, b+1464)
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
	Fn1330(m, b+2640, b+1384, b+1368)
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
	cY = 4681920622186463232
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cY
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cX
	Fn1315(m, b+2624, b+1352, b+1336)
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
	c2 = 4680989885593550848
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
	Fn1331(m, b+2576, b+1288, b+1272, b+1256)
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
	da = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = da
	jf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c9
	Fn1332(m, b+2496, b+1160, b+1144)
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
	Fn1315(m, b+2400, b+1032, b+1016)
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
	Fn661(m, b+2384, b+968, b+952)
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
	dl = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dl
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jT
	Fn898(m, b+3376, b+936, b+920)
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
	cx = 4681915124628324352
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	Fn204(m, b+2992, l2, b+184)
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
	Fn2112(m, b+3200, b+408, 328, 1192536)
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
		Fn1984(m, d+32, o)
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
	Fn1046(m, d+32, d)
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
	em = Fn2093(m, bB, aj, bC)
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
	Fn2112(m, b+3104, b+2072, 73488, 1193832)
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
	bp = *(*float64)(unsafe.Add(a, uint32(s)+2088))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2096)))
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
	bq = *(*float64)(unsafe.Add(a, uint32(s)+2120))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2128)))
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
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2144)))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cq
	lY = *(*float64)(unsafe.Add(a, uint32(s)+2136))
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
	Fn2112(m, b+3456, b+1800, 73520, 1194048)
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
	Fn2112(m, b+3040, b+1784, 73504, 1194120)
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
	bQ = Fn471(m, eW, bP*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = bQ
	if bQ != 0 {
		goto bq
	}
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	gQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gR
	Fn2112(m, b+3456, b+376, 328, 1192608)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gT
	Fn2112(m, b+3440, b+360, 72888, 1192680)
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
	Fn205(m, b+3184, l2, b+328, b+312)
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
		Fn1984(m, e+32, p)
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
	Fn1046(m, e+32, e)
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
	eE = Fn2093(m, bG, aq, bH)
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
	eM = Fn2095(m, b+2056, b+2040)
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
	eN = Fn2095(m, b+1944, b+1928)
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
		eP = Fn2095(m, f+16, f)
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
	Fn1301(m, b+3024, b+136, b+120, b+104)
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
	e7 = Fn1983(m, e4, 6)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, _consts[10]))
	bV = e7 + e8
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bV))) = e6 + 254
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
	Fn206(m, b+2960, b+88, l2, b+72, b+56, b+40)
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
	Fn1330(m, b+3344, b+1512, b+1496)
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
		fz = Fn2095(m, g+16, g)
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
	Fn612(m, b+2672, b+1416, b+1400)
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
		fE = Fn2095(m, h+16, h)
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
		fH = Fn2095(m, i+16, i)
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
	Fn1318(m, b+2528, b+1208, b+1192, b+1176)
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
		fL = Fn2095(m, j+16, j)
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
	Fn1330(m, b+2432, b+1064, b+1048)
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
	Fn612(m, b+3248, b+1096, b+1080)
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
		fQ = Fn2095(m, k+16, k)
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
	Fn661(m, b+2336, b+888, b+872)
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
	dq = 4681922821209718784
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dq
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j5
	Fn898(m, b+3328, b+856, b+840)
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
	Fn661(m, b+2288, b+824, b+808)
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
	Fn898(m, b+3440, b+792, b+776)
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
	dF = 4681704568151605248
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dF
	Fn204(m, b+3472, l2, b+648)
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
	f1 = Fn2095(m, b+680, b+664)
	a = m.M
	if f1 != 0 {
		goto q
	}
	goto d
r:
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dC
	dD = 4679847493012291584
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dD
	Fn204(m, b+3472, l2, b+568)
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
	f2 = Fn2095(m, b+600, b+584)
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
		f4 = Fn2095(m, l+16, l)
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
	Fn23(m, a4, cb)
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
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fj, b, fk, fl, G, H, fm, fn, e, bb, as, fo, fp, fq, bc, bd int32
	var be, bf, at, fr, au, av, fs, ft, fu, fv, fw, fx, I, bg, h, J int32
	var bh, Q, fy, fz, fA, fB, fC, fD, R, fE, bi, fF, fG, fH, fI, fJ int32
	var fK, bj, aw, bk, S, ax, fL, ay, d, bl, T, w, x, az, fM, fN int32
	var fO, fP, fQ, fR, fS, fT, aA, fU, fV, fW, U, aB, fX, fY, fZ, V int32
	var f0, f1, f2, f3, f4, aC, f5, f6, f7, W, f8, f9, ga, gb, gc, gd int32
	var i, bm, bn, ge, aD, gf, bo, bp, bq, B, br, aE, gg, gh, gi, gj int32
	var gk, gl, gm, aF, bs, X, aG, gn, gp, gq, gr, K, gs, gt, gu, gv int32
	var aH, gw, gx, gy, gz, gA, gB, gC, bt, gD, gE, gF, gG, gH, gI, gJ int32
	var Y, gK, aI, gL, gM, gN, Z, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, bu, bv, aJ, aa, g0, g1, g2, y, ab, bw, g3, bx, g4 int32
	var aK, by, bz, g5, g6, bA, bB, g7, bC, g8, aL, bD, bE, g9, bF, bG int32
	var ha, bH, hb, aM, bI, bJ, hc, bK, bL, hd, bM, he, aN, bN, bO, hf int32
	var bP, hg, hh, hi, bQ, bR, aO, ac, hj, hk, hl, z, ad, bS, hm, bT int32
	var hn, aP, bU, bV, ho, hp, bW, bX, hq, bY, hr, aQ, bZ, b0, hs, b1 int32
	var b2, ht, b3, hu, aR, b4, b5, hv, b6, b7, hw, b8, hx, aS, b9, ca int32
	var hy, cb, hz, hA, hB, cc, hC, cd, ce, cf, cg, aT, ae, hD, hE, hF int32
	var L, af, ch, hG, ci, hH, aU, cj, ck, hI, hJ, cl, hK, hL, cm, hM int32
	var hN, cn, co, cp, aV, ag, hO, hP, hQ, N, ah, cq, hR, cr, hS, aW int32
	var cs, ct, hT, hU, cu, hV, hW, hX int32
	var c, hY, hZ, cv, C, cw, cx, h0, h1, h2, h3, h4, cy, cz, h5, cA int64
	var h6, h7, h8, h9, D, cB, cC, ia, ib, ic, id, ie, ig, cD, ih, ii int64
	var aX, ij, ik, cE, il, im, cF, in, io, aY, cG, cH, ip, cI, cJ, iq int64
	var ir, is, it, iu, cK, cL, iv, cM, cN, iw, ix, iy, iz, iA, cO, cP int64
	var iB, iC, iD, iE, iF, iG, iH, iI, cQ, iJ, iK, aZ, iL, iM, O, cR int64
	var iN, iO, iP, iQ, iR, iS, E, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, i8, i9, cS, cT, ja, cU, jb, jc, jd, je int64
	var jf, jg, jh, ji, F, jj, jk, cV, cW, jl, jm, cX, jn, jo, jp, jq int64
	var jr, cY, js, jt, ju, jv, jw, jx, jy, cZ, c0, jz, jA, jB, jC, jD int64
	var jE, c1, c2, jF, jG, c3, c4, c5, c6, c7, jH, jI, jJ, jK, jL, jM int64
	var jN, c8, jO, jP, jQ, c9, jR, da, db, dc, jS, jT, jU, jV, jW, dd int64
	var de, df, jX, jY, jZ, j0, j1, dg, j2, j3, j4, j5, j6, j7, j8, dh int64
	var di, dj, j9, ka, kb, kc, kd, dk, ke, kf, kg, dl, kh, ki, a0, dm int64
	var dn, do, dp, kj, kk, dq, kl, km, kn, ko, kp, kq, kr, ks, kt, dr int64
	var ds, ku, kv, kw, kx, ky, kz, dt, du, kA, kB, dv, dw, dx, dy, dz int64
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, dA, dB, dC, dD, kL, kM, dE int64
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, dF, dG, k0 int64
	var k1, k2, k3, dH, dI, dJ, dK, dL, ai, dM, k4, k5, dN, dO, dP, dQ int64
	var dR, aj, dS, k6, k7, dT, dU, dV, dW, dX, ak, dY, k8, k9, dZ, d0 int64
	var d1, d2, d3, al, d4, d5, la, lb, lc, ld, le, lf, lg, lh, li, a1 int64
	var a2, d6, d7, d8, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int64
	var d9, lv, lw, lx, ly, ea, eb, ec, ed, ee, am, ef, lz, lA, eg, eh int64
	var ei, ej, ek, an, el, lB, lC, em, en, eo, ep, eq, ao, er, lD, lE int64
	var es, et, eu, ev, ew, ap, ex, ey, lF, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, a3, a4, ez, eA, eB, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int64
	var lY, lZ, l4, l5, l6, eC, eD, eE, eF, eG, aq, eH, eI, l7, l8, l9 int64
	var ma, mb, mc, md, a5, a6, eJ, me, mf, mg, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, ar, eS, A, eT, eU, eV, mh, k, mi, mj, mk, ml int64
	var mm, mn, mo, mp, mq, j, f, eW, eX, eY, eZ, a7, mr, e0, e1, e2 float64
	var e3, a8, e4, e5, e6, e7, a9, ms, mt, mu, e8, mv, P, mw, e9, mx float64
	var my, mz, mA, mB, mC, fa, mD, mE, mF, mG, mH, fb, fc, fd, fe, ba float64
	var mI, mJ, mK, ff, mL, mM, l, n, o, p, mN, mO, mP, mQ, q, r float64
	var s, t, mR, mS, g, fg, fh, fi, mT, u, mU, v float64
	_, _ = fA, fH
	fj = m.G0
	b = fj - 5024
	m.G0 = b
	if 33030144 <= uint32(b+2944) {
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fk-(b+2944)) < 131073 {
		goto E
	}
	Fn475(m, b+2944)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
E:
	c = 0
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
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G != 33 {
		goto am
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hZ
	H = b + 2592
	fm = 0
	fn = m.G0
	e = fn - 48
	m.G0 = e
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	mm = *(*float64)(unsafe.Add(a, uint32(b+2144)))
	as = bb + base.I32_trunc_sat_f64_u(mm)
	fo = *(*int32)(unsafe.Add(a, uint32(as)))
	if fo == fm {
		goto an
	}
	fp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if fp != 0 {
		goto ao
	}
an:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cv
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cv
d:
	cx = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cx
	h0 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h0
	bc = base.I32_wrap_i64(cx)
	if bc == 33 {
		goto ap
	}
	if bc != 6 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(H))) = 4665131079630323712
F:
	m.G0 = e + 48
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h4
	bd = b + 2128
	be = 7664
	bf = 6
	cy = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	if cy&-129 == 67 {
		goto ar
	}
	I = 0
e:
	if I != 0 {
		goto G
	}
H:
	hN = *(*int32)(unsafe.Add(a, _consts[10]))
	cn = 72
	co = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1)+uint32(_consts[13]))))
	aV = co * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	hO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	if uint32(hO) <= uint32(ag) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14]))) = ag + cp
	hP = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(hP+int32(uint32(ag)>>4)))) = uint8(cn)
	N = ag
at:
	ah = hN + N
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	eL = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eL
	eM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eL
	cq = b + 144
	v = *(*float64)(unsafe.Add(a, uint32(cq)))
	eN = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	eO = eN + -1
	if 3 < uint64(eO) {
		goto j
	}
	switch base.I32_wrap_i64(eO) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto au
	}
	eP = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(eP) {
		goto av
	}
	eQ = eP
aw:
	ar = eQ
I:
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[10]))
	cu = hU + N
	*(*int32)(unsafe.Add(a, uint32(cu))) = 1
	if ar == 0 {
		goto ax
	}
	eS = ar
ay:
	*(*int64)(unsafe.Add(a, uint32(cu+hT)+16)) = eS
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = A
	eT = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = A
	eU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eU
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(N)
	eV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eV
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mh
	Fn241(m, b+2912, b+128, b+112, b+96, b+80)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mj
	Fn752(m, b+2496, b+64, b+48, b+32, b+16)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b))) = ml
	Fn2001(m, b)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
G:
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cz
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h5
	bg = 0
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	cA = cz & 4294967295
	if cA != 7 {
		R = bg
		goto k
	}
	mp = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	J = base.I32_trunc_sat_f64_u(mp)
	bh = h + J
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+6)))
	if Q == 0 {
		R = J
		goto k
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h7
	fy = Fn716(m, b+2112)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy != 0 {
		R = J
		goto k
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[10]))
	fC = *(*int32)(unsafe.Add(a, _consts[46]))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fB+fC+Q*24)+22)))
	if fD == 0 {
		goto az
	}
	R = J
k:
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = h9
	Fn858(m, b+2912, b+2096)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	mq = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bi = base.I32_trunc_sat_f64_u(mq)
	fF = *(*int32)(unsafe.Add(a, uint32(h+bi)))
	bj = bg
	aw = R
	bk = bi
	S = 65536
	ax = fF
aA:
	fL = *(*int32)(unsafe.Add(a, _consts[47]))
	if ax != 0 {
		goto aB
	}
	fg = float64(1)
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = fg
	fh = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	fi = float64(0)
	if base.F64_gt(fh, fi)|base.F64_lt(fh, fi) != 1 {
		goto aD
	}
J:
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	*(*int64)(unsafe.Add(a, uint32(l0))) = eK
	m.G0 = b + 5024
	return
am:
	if uint32(G&-5) < 3 {
		goto H
	}
	if G&-129 == 67 {
		goto H
	}
	goto G
ao:
	fq = *(*int32)(unsafe.Add(a, uint32(as)+4))
	C = *(*int64)(unsafe.Add(a, uint32(bb+fq)))
	if C == 0 {
		cw = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cw
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cw
		goto d
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = C
		goto d
	}
	if C&4398046511104 != 0 {
		Fn1984(m, e+32, C)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto d
aq:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(H))) = 4665148671816368128
	goto F
ap:
	h1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h2
	Fn1046(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	mn = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(mn))
	goto F
ar:
	mo = *(*float64)(unsafe.Add(a, uint32(bd)))
	at = base.I32_trunc_sat_f64_u(mo)
	if be == at {
		I = 1
		goto e
	}
	fr = 0
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	av = au + at
	fs = *(*int32)(unsafe.Add(a, uint32(av)))
	if fs != bf {
		goto aE
	}
	if cy == 195 {
		goto aF
	}
	ft = Fn2093(m, be, at, bf)
	a = m.M
	I = ft
	goto e
aE:
	I = fr
	goto e
aF:
	fu = *(*int32)(unsafe.Add(a, uint32(av+4)))
	fv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[31])))
	fw = *(*int32)(unsafe.Add(a, uint32(av+6)))
	fx = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[32])))
	I = base.B2i32(fu == fv) & base.B2i32(fw == fx)
	goto e
az:
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[10]))
	fJ = *(*int32)(unsafe.Add(a, _consts[46]))
	fK = *(*int32)(unsafe.Add(a, uint32(fI+fJ+Q*24)+8))
	bj = fK + 8
	aw = J
	bk = 0
	S = Q
	ax = fG
	goto aA
aB:
	ay = h + bk
	d = h + l1
	bl = h + aw
	T = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	j = base.F64_convert_i32_u(l1)
	w = bj + h + 9
	x = 0
	f = float64(1)
	az = h
aG:
	if S != 65536 {
		goto aH
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(fM) <= uint32(x) {
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(fN) <= uint32(x) {
		goto l
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	D = *(*int64)(unsafe.Add(a, uint32(az+fO)))
	if D == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(D) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = D
m:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ib
aJ:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+6)))
	if S == fR {
		goto f
	}
	if cA != 7 {
		goto aK
	}
	fS = *(*int32)(unsafe.Add(a, _consts[47]))
	if fS == fL {
		goto f
	}
aK:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ig
	Fn633(m, b+2432, b+2080, b+2064)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(cD+-1) {
		goto aL
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	eX = float64(0)
	if base.F64_gt(eW, eX)|base.F64_lt(eW, eX) == 1 {
		goto f
	}
	g = f
b:
	cc = x + 1
	if ax != cc {
		w = w + 12
		x = cc
		f = g
		az = az + 8
		goto aG
	}
	fg = g
	goto aC
l:
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cC
	goto m
aH:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(w+-1))))
	if fP&4 == 0 {
		g = f
		goto b
	}
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cB == 5 {
		g = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cB
	fQ = *(*int32)(unsafe.Add(a, uint32(w+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(fQ)
	goto aJ
aI:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto m
f:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = j
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cE
	mr = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = mr
	if cE != 6 {
		goto aM
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = im
	Fn582(m, b+2416, b+1952)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(cF+-1) {
		goto aN
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) == 1 {
		goto K
	}
L:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cO
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = iB
	Fn1301(m, b+5008, b+1840, b+1824, b+1808)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iG
aO:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = iI
aP:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(cQ+-1) {
		goto aQ
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	e5 = float64(0)
	if base.F64_gt(e4, e5)|base.F64_lt(e4, e5) == 1 {
		goto M
	}
	g = f
	goto b
aL:
	if cD == 0 {
		g = f
		goto b
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ii
	aA = b + 2048
	aX = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if aX != 1 {
		goto aR
	}
	eY = *(*float64)(unsafe.Add(a, uint32(aA)))
	eZ = float64(0)
	U = base.F64_gt(eY, eZ) | base.F64_lt(eY, eZ)
n:
	if U == 0 {
		g = f
		goto b
	}
	goto f
aR:
	a7 = *(*float64)(unsafe.Add(a, uint32(aA)))
	if aX&-129 == 67 {
		fU = 0
		fV = *(*int32)(unsafe.Add(a, _consts[10]))
		fW = *(*int32)(unsafe.Add(a, uint32(fV+base.I32_trunc_sat_f64_u(a7))))
		U = base.B2i32(fW != fU)
		goto n
	}
	if aX == 4 {
		U = base.F64_ne(a7, float64(0))
		goto n
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(a7) != 0)
	goto n
aM:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cK
	Fn2112(m, b+2720, b+2032, 72288, 1252728)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iv
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cN
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iA
	Fn1308(m, b+2832, b+2016, b+2000, b+1984, b+1968)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto aP
K:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cG
	Fn2112(m, b+2784, b+1920, 72288, 1089936)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ip
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cJ
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iu
	Fn1308(m, b+2816, b+1904, b+1888, b+1872, b+1856)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto aO
aN:
	if cF == 0 {
		goto L
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = io
	aB = b + 1936
	aY = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if aY != 1 {
		goto aS
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(aB)))
	e3 = float64(0)
	V = base.F64_gt(e2, e3) | base.F64_lt(e2, e3)
o:
	if V == 0 {
		goto L
	}
	goto K
aS:
	a8 = *(*float64)(unsafe.Add(a, uint32(aB)))
	if aY&-129 == 67 {
		fX = 0
		fY = *(*int32)(unsafe.Add(a, _consts[10]))
		fZ = *(*int32)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(a8))))
		V = base.B2i32(fZ != fX)
		goto o
	}
	if aY == 4 {
		V = base.F64_ne(a8, float64(0))
		goto o
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(a8) != 0)
	goto o
M:
	if G == 72 {
		goto aT
	}
	if G != 7 {
		goto aU
	}
	ms = *(*float64)(unsafe.Add(a, uint32(l3)))
	if aw != base.I32_trunc_sat_f64_u(ms) {
		goto c
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+6)))
	if S != f8 {
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(w+-5)))
	mt = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if f9 != base.I32_trunc_sat_f64_u(mt) {
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ga != gb {
		goto c
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(w+-1))))
	if gc&1 != 0 {
		goto c
	}
	iL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = iM
	gd = m.G0
	i = gd - 48
	m.G0 = i
	bm = *(*int32)(unsafe.Add(a, _consts[10]))
	mu = *(*float64)(unsafe.Add(a, uint32(b+1728)))
	bn = bm + base.I32_trunc_sat_f64_u(mu)
	ge = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aD = bm + ge
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if gf != 0 {
		goto aV
	}
	bo = aD + x*20
	e8 = *(*float64)(unsafe.Add(a, uint32(bo)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+17)))
	if O != 58 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = e8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = O
	cR = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cR
	*(*int64)(unsafe.Add(a, uint32(i))) = cR
	Fn2092(m, i+32, i)
	a = m.M
	iN = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = iO
N:
	m.G0 = i + 48
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iR
aX:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ji
	F = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = F
	if F == 0 {
		g = f
		goto b
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	aF = base.I32_trunc_sat_f64_u(e9)
	if base.B2i32(F != 7)|base.B2i32(aF != 0) != 1 {
		g = f
		goto b
	}
	if F&4294967295 == 2 {
		g = f
		goto b
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jk
	bs = b + 1648
	X = 0
	cV = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	if cV&-129 == 67 {
		goto aY
	}
	K = 0
g:
	if K != 0 {
		g = f
		goto b
	}
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cW
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jm
	cX = 4680749642302881792
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cW
	Fn1315(m, b+2384, b+1632, b+1616)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if jn != 1 {
		goto O
	}
	my = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_ne(my, float64(0)) != 0 {
		goto O
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jp
	Fn366(m, b+5008, l1, b+1600)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jr
	mz = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = mz
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cY
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = js
	Fn2112(m, b+4992, b+1584, 86240, 1089792)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jy
	Fn1301(m, b+2736, b+1568, b+1552, b+1536)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	aH = base.I32_wrap_i64(F)
	if aH < 6 {
		goto p
	}
	if base.B2i32(aF == 0)&base.B2i32(aH == 7) != 0 {
		goto p
	}
	if aH|128 == 195 {
		goto p
	}
	cZ = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c0
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c0
	Fn661(m, b+5008, b+1520, b+1504)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jC
aZ:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c1
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c2
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jG
	Fn898(m, b+5008, b+1488, b+1472)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c3
	Fn1319(m, b+5008, b+1456)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c5
	Fn366(m, b+2768, l1, b+1440)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	mA = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = mA
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c7
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jH
	Fn2112(m, b+4992, b+1424, 86240, 1089792)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jN
	Fn1301(m, b+2752, b+1408, b+1392, b+1376)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
a0:
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ff = float64(0)
	if base.F64_gt(f, ff)|base.F64_lt(f, ff) != 1 {
		goto a1
	}
	if dF != 72 {
		goto a2
	}
	dG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dG
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = j
	k0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = k0
	mL = *(*float64)(unsafe.Add(a, uint32(d)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = mL
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = j
	k1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = k1
	mM = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = mM
	bu = 72
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[13]))))
	aJ = T * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[14])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[15])))
	if uint32(g0) <= uint32(aa) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[14]))) = aa + bv
	g1 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(g1+int32(uint32(aa)>>4)))) = uint8(bu)
	y = aa
a4:
	ab = h + y
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k3
	bw = b + 576
	l = *(*float64)(unsafe.Add(a, uint32(bw)))
	dH = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	dI = dH + -1
	if 3 < uint64(dI) {
		goto q
	}
	switch base.I32_wrap_i64(dI) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto a5
	}
	dJ = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dJ) {
		goto a6
	}
	dK = dJ
a7:
	ai = dK
P:
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[10]))
	bA = g6 + y
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1
	if ai == 0 {
		goto a8
	}
	dM = ai
a9:
	*(*int64)(unsafe.Add(a, uint32(bA+g5)+16)) = dM
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k5
	bB = b + 560
	n = *(*float64)(unsafe.Add(a, uint32(bB)))
	dN = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	dO = dN + -1
	if 3 < uint64(dO) {
		goto r
	}
	switch base.I32_wrap_i64(dO) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto ba
	}
	dP = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(dP) {
		goto bb
	}
	dQ = dP
bc:
	aj = dQ
Q:
	g9 = *(*int32)(unsafe.Add(a, _consts[10]))
	bF = g9 + y
	*(*int32)(unsafe.Add(a, uint32(bF))) = 2
	if aj == 0 {
		goto bd
	}
	dS = aj
be:
	*(*int64)(unsafe.Add(a, uint32(bF+8)+16)) = dS
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k7
	bG = b + 544
	o = *(*float64)(unsafe.Add(a, uint32(bG)))
	dT = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	dU = dT + -1
	if 3 < uint64(dU) {
		goto s
	}
	switch base.I32_wrap_i64(dU) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bf
	}
	dV = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(dV) {
		goto bg
	}
	dW = dV
bh:
	ak = dW
R:
	hc = *(*int32)(unsafe.Add(a, _consts[10]))
	bK = hc + y
	*(*int32)(unsafe.Add(a, uint32(bK))) = 3
	if ak == 0 {
		goto bi
	}
	dY = ak
bj:
	*(*int64)(unsafe.Add(a, uint32(bK+16)+16)) = dY
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k9
	bL = b + 528
	p = *(*float64)(unsafe.Add(a, uint32(bL)))
	dZ = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	d0 = dZ + -1
	if 3 < uint64(d0) {
		goto t
	}
	switch base.I32_wrap_i64(d0) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bk
	}
	d1 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(d1) {
		goto bl
	}
	d2 = d1
bm:
	al = d2
S:
	hf = *(*int32)(unsafe.Add(a, _consts[10]))
	bP = hf + y
	*(*int32)(unsafe.Add(a, uint32(bP))) = 4
	if al == 0 {
		goto bn
	}
	d4 = al
bo:
	*(*int64)(unsafe.Add(a, uint32(bP+24)+16)) = d4
	*(*int32)(unsafe.Add(a, uint32(ab))) = 4
	d5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(y)
	la = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lb = *(*int64)(unsafe.Add(a, uint32(l2)))
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = la
	Fn670(m, b+5008, b+512, b+496)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = le
bp:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = lu
	g = float64(0)
	goto b
aQ:
	if cQ == 0 {
		g = f
		goto b
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iK
	aC = b + 1792
	aZ = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if aZ != 1 {
		goto bq
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(aC)))
	e7 = float64(0)
	W = base.F64_gt(e6, e7) | base.F64_lt(e6, e7)
u:
	if W == 0 {
		g = f
		goto b
	}
	goto M
bq:
	a9 = *(*float64)(unsafe.Add(a, uint32(aC)))
	if aZ&-129 == 67 {
		f5 = 0
		f6 = *(*int32)(unsafe.Add(a, _consts[10]))
		f7 = *(*int32)(unsafe.Add(a, uint32(f6+base.I32_trunc_sat_f64_u(a9))))
		W = base.B2i32(f7 != f5)
		goto u
	}
	if aZ == 4 {
		W = base.F64_ne(a9, float64(0))
		goto u
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(a9) != 0)
	goto u
h:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jh
	goto aX
i:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cT
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ja
	if base.I32_wrap_i64(cT) != 0 {
		goto br
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(br)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cU
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jb
	Fn1096(m, b+5008, b+1744, B)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = jd
br:
	je = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jf
	goto h
v:
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cS
	goto i
c:
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = i7
	Fn1302(m, b+5008, b+1712, b+1696)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = i9
	goto h
aU:
	if G&-129 != 67 {
		goto c
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if iX != 1 {
		goto c
	}
	iY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i1
	Fn698(m, b+5008, b+1680, b+1664)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = i3
	goto h
aT:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if iS != 1 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto T
	}
	B = base.I32_trunc_sat_f64_u(P)
bs:
	if 2147483646 < uint32(B) {
		goto U
	}
	if base.F64_ne(P, base.F64_convert_i32_u(B)) != 0 {
		goto U
	}
	mw = *(*float64)(unsafe.Add(a, uint32(l3)))
	br = base.I32_trunc_sat_f64_u(mw)
	aE = h + br
	gg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(gg) <= uint32(B) {
		goto v
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(gh) <= uint32(B) {
		goto v
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	E = *(*int64)(unsafe.Add(a, uint32(h+gi+B<<3)))
	if E == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(E) {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = E
	goto i
aV:
	bp = x << 3
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(aD+x+bp&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = iP
	mv = *(*float64)(unsafe.Add(a, uint32(aD+bp+x&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = mv
	goto N
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e8
	goto N
T:
	if base.F64_gt(P, float64(0)) != 0 {
		goto bu
	}
	bq = 0
bv:
	B = bq
	goto bs
bu:
	bq = -1
	goto bv
U:
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iW
	Fn1302(m, b+2800, b+1776, b+1760)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto h
bt:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto i
aY:
	mx = *(*float64)(unsafe.Add(a, uint32(bs)))
	aG = base.I32_trunc_sat_f64_u(mx)
	if X == aG {
		K = 1
		goto g
	}
	gn = 0
	gp = *(*int32)(unsafe.Add(a, _consts[10]))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+aG)))
	if gq != X {
		goto bw
	}
	if cV == 195 {
		goto bx
	}
	gr = Fn2093(m, X, aG, X)
	a = m.M
	K = gr
	goto g
bw:
	K = gn
	goto g
bx:
	K = 1
	goto g
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = j
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+528)))
	mB = *(*float64)(unsafe.Add(a, uint32(d)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c8
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jQ
	Fn1299(m, b+5008, b+1360, b+1344)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c9
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jR
	if base.I32_wrap_i64(c9) == 0 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 0
V:
	Y = base.I32_wrap_i64(F)
	if Y != 1 {
		goto bz
	}
	if F != 1 {
		goto bA
	}
	if base.F64_eq(e9, float64(0)) != 0 {
		goto w
	}
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = j
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(d)+576)))
	mH = *(*float64)(unsafe.Add(a, uint32(d)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dk
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kg
	Fn1305(m, b+2272, b+928, b+912)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(dl+-1) {
		goto bB
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	fc = float64(0)
	if base.F64_gt(fb, fc)|base.F64_lt(fb, fc) == 1 {
		goto w
	}
W:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dB
	dC = 4680751291570323456
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dC
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dD
	Fn898(m, b+5008, b+784, b+768)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kM
	mK = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = mK
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dE
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kN
	Fn2112(m, b+4992, b+752, 86240, 1089792)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kT
	Fn1301(m, b+2288, b+736, b+720, b+704)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kV
bC:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kX
bD:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kZ
	goto a0
p:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jE
	goto aZ
by:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 2
	mC = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	bt = base.I32_trunc_sat_f64_u(mC)
	if bt != 0 {
		goto bE
	}
	fa = float64(1)
bF:
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = fa
	if bt != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = j
	da = int64(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	mD = *(*float64)(unsafe.Add(a, uint32(d)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = mD
	db = 4680750192058695680
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = db
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = da
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dc
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jU
	Fn1313(m, b+2704, b+1328, b+1312, b+1296)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jW
	Fn1320(m, b+2688, b+1280)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	mE = *(*float64)(unsafe.Add(a, uint32(d)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = mE
	dd = 4680750741814509568
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dd
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = de
	df = int64(*(*uint8)(unsafe.Add(a, uint32(d)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = df
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = de
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jZ
	Fn1313(m, b+2640, b+1264, b+1248, b+1232)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j1
	Fn366(m, b+2624, l1, b+1216)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	mF = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = mF
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dg
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j2
	Fn2112(m, b+4992, b+1200, 86240, 1089648)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = j8
	Fn1301(m, b+2288, b+1184, b+1168, b+1152)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = di
	mG = *(*float64)(unsafe.Add(a, uint32(d)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = mG
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dj
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = di
	Fn1306(m, b+5008, b+1136, b+1120, b+1104)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = kd
	goto V
bE:
	fa = float64(0)
	goto bF
bz:
	if Y < 6 {
		goto x
	}
	if base.B2i32(Y == 7)&base.B2i32(aF == 0) != 0 {
		goto x
	}
	if Y|128 == 195 {
		goto x
	}
	dr = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dr
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ds
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ds
	Fn661(m, b+5008, b+1088, b+1072)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kx
bG:
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dt
	du = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = du
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kB
	Fn898(m, b+5008, b+1056, b+1040)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dv
	Fn1319(m, b+5008, b+1024)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dx
	Fn366(m, b+2672, l1, b+1008)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	mJ = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = mJ
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dz
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kC
	Fn2112(m, b+4992, b+992, 86240, 1089792)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kI
	Fn1301(m, b+2288, b+976, b+960, b+944)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kK
	goto bD
w:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dn
	do = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = do
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dm
	Fn898(m, b+5008, b+880, b+864)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kk
	mI = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = mI
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dq
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kl
	Fn2112(m, b+4992, b+848, 86240, 1089792)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kr
	Fn1301(m, b+2288, b+832, b+816, b+800)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kt
	goto bC
bB:
	if dl == 0 {
		goto W
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ki
	aI = b + 896
	a0 = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	if a0 != 1 {
		goto bH
	}
	fd = *(*float64)(unsafe.Add(a, uint32(aI)))
	fe = float64(0)
	Z = base.F64_gt(fd, fe) | base.F64_lt(fd, fe)
y:
	if Z == 0 {
		goto W
	}
	goto w
bH:
	ba = *(*float64)(unsafe.Add(a, uint32(aI)))
	if a0&-129 == 67 {
		gL = 0
		gM = *(*int32)(unsafe.Add(a, _consts[10]))
		gN = *(*int32)(unsafe.Add(a, uint32(gM+base.I32_trunc_sat_f64_u(ba))))
		Z = base.B2i32(gN != gL)
		goto y
	}
	if a0 == 4 {
		Z = base.F64_ne(ba, float64(0))
		goto y
	}
	Z = base.B2i32(base.I32_trunc_sat_f64_u(ba) != 0)
	goto y
x:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kz
	goto bG
a1:
	if dF != 72 {
		goto bI
	}
	d9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d9
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = j
	lv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lv
	mP = *(*float64)(unsafe.Add(a, uint32(d)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = mP
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = j
	lw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = lw
	mQ = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = mQ
	bQ = 72
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[13]))))
	aO = T * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[14])))
	hj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[15])))
	if uint32(hj) <= uint32(ac) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[14]))) = ac + bR
	hk = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(ac)>>4)))) = uint8(bQ)
	z = ac
bK:
	ad = h + z
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ly
	bS = b + 368
	q = *(*float64)(unsafe.Add(a, uint32(bS)))
	ea = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	eb = ea + -1
	if 3 < uint64(eb) {
		goto z
	}
	switch base.I32_wrap_i64(eb) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto bL
	}
	ec = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(ec) {
		goto bM
	}
	ed = ec
bN:
	am = ed
X:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[10]))
	bW = hp + z
	*(*int32)(unsafe.Add(a, uint32(bW))) = 1
	if am == 0 {
		goto bO
	}
	ef = am
bP:
	*(*int64)(unsafe.Add(a, uint32(bW+ho)+16)) = ef
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lA
	bX = b + 352
	r = *(*float64)(unsafe.Add(a, uint32(bX)))
	eg = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	eh = eg + -1
	if 3 < uint64(eh) {
		goto A
	}
	switch base.I32_wrap_i64(eh) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto bQ
	}
	ei = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(ei) {
		goto bR
	}
	ej = ei
bS:
	an = ej
Y:
	hs = *(*int32)(unsafe.Add(a, _consts[10]))
	b1 = hs + z
	*(*int32)(unsafe.Add(a, uint32(b1))) = 2
	if an == 0 {
		goto bT
	}
	el = an
bU:
	*(*int64)(unsafe.Add(a, uint32(b1+8)+16)) = el
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lC
	b2 = b + 336
	s = *(*float64)(unsafe.Add(a, uint32(b2)))
	em = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	en = em + -1
	if 3 < uint64(en) {
		goto B
	}
	switch base.I32_wrap_i64(en) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto bV
	}
	eo = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(eo) {
		goto bW
	}
	ep = eo
bX:
	ao = ep
Z:
	hv = *(*int32)(unsafe.Add(a, _consts[10]))
	b6 = hv + z
	*(*int32)(unsafe.Add(a, uint32(b6))) = 3
	if ao == 0 {
		goto bY
	}
	er = ao
bZ:
	*(*int64)(unsafe.Add(a, uint32(b6+16)+16)) = er
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lE
	b7 = b + 320
	t = *(*float64)(unsafe.Add(a, uint32(b7)))
	es = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	et = es + -1
	if 3 < uint64(et) {
		goto C
	}
	switch base.I32_wrap_i64(et) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto b0
	}
	eu = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(eu) {
		goto b1
	}
	ev = eu
b2:
	ap = ev
aa:
	hy = *(*int32)(unsafe.Add(a, _consts[10]))
	cb = hy + z
	*(*int32)(unsafe.Add(a, uint32(cb))) = 4
	if ap == 0 {
		goto b3
	}
	ex = ap
b4:
	*(*int64)(unsafe.Add(a, uint32(cb+24)+16)) = ex
	*(*int32)(unsafe.Add(a, uint32(ad))) = 4
	ey = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ey
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(z)
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lG = *(*int64)(unsafe.Add(a, uint32(l2)))
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lF
	Fn670(m, b+5008, b+304, b+288)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lJ
b5:
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = lZ
	g = f
	goto b
a2:
	lf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = li
	Fn2112(m, b+5008, b+688, 108552, 1252800)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a2
	d6 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d6
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a2
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d7
	mN = *(*float64)(unsafe.Add(a, uint32(d)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d6
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = j
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	mO = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a2
	lj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d7
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d8
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lq
	Fn1942(m, b+5008, b+672, b+656, b+640, b+624, b+608, b+592)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ls
	goto bp
a3:
	g2 = Fn2005(m, bv, bu)
	a = m.M
	y = g2
	goto a4
q:
	ai = dH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto P
a5:
	if base.F64_ge(l, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto q
	}
b6:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	bz = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
b7:
	ai = base.I64_extend_i32_u(bz) | -2212217395085312
	goto P
a6:
	dK = 9221120237041090560
	goto a7
ab:
	g3 = 0
	bx = Fn1983(m, g3, 4)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = bx + g4
	dL = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(l, float64(0))
	if uint64(dL) < 4294967296 {
		goto b8
	}
	by = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = by
	bz = bx
	goto b7
b8:
	by = 1
	goto b9
a8:
	dM = -2243003720663040
	goto a9
r:
	aj = dN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto Q
ba:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto r
	}
ca:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	bE = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cb:
	aj = base.I64_extend_i32_u(bE) | -2212217395085312
	goto Q
bb:
	dQ = 9221120237041090560
	goto bc
ac:
	g7 = 0
	bC = Fn1983(m, g7, 4)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, _consts[10]))
	aL = bC + g8
	dR = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(n, float64(0))
	if uint64(dR) < 4294967296 {
		goto cc
	}
	bD = 2
cd:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bD
	bE = bC
	goto cb
cc:
	bD = 1
	goto cd
bd:
	dS = -2243003720663040
	goto be
s:
	ak = dT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto R
bf:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ce
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto s
	}
ce:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cf:
	ak = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto R
bg:
	dW = 9221120237041090560
	goto bh
ad:
	ha = 0
	bH = Fn1983(m, ha, 4)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, _consts[10]))
	aM = bH + hb
	dX = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(o, float64(0))
	if uint64(dX) < 4294967296 {
		goto cg
	}
	bI = 2
ch:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bI
	bJ = bH
	goto cf
cg:
	bI = 1
	goto ch
bi:
	dY = -2243003720663040
	goto bj
t:
	al = dZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto S
bk:
	if base.F64_ge(p, float64(0)) == 0 {
		goto ci
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto t
	}
ci:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto ae
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto ae
	}
	bO = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cj:
	al = base.I64_extend_i32_u(bO) | -2212217395085312
	goto S
bl:
	d2 = 9221120237041090560
	goto bm
ae:
	hd = 0
	bM = Fn1983(m, hd, 4)
	a = m.M
	he = *(*int32)(unsafe.Add(a, _consts[10]))
	aN = bM + he
	d3 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(aN))) = base.F64_lt(p, float64(0))
	if uint64(d3) < 4294967296 {
		goto ck
	}
	bN = 2
cl:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bN
	bO = bM
	goto cj
ck:
	bN = 1
	goto cl
bn:
	d4 = -2243003720663040
	goto bo
bI:
	lK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lN
	Fn2112(m, b+5008, b+480, 108552, 1252872)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a4
	ez = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ez
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a4
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = eA
	mR = *(*float64)(unsafe.Add(a, uint32(d)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ez
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = j
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	mS = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eA
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eB
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lV
	Fn1942(m, b+5008, b+464, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lX
	goto b5
bJ:
	hl = Fn2005(m, bR, bQ)
	a = m.M
	z = hl
	goto bK
z:
	am = ea<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto X
bL:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto z
	}
cm:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto af
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto af
	}
	bV = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cn:
	am = base.I64_extend_i32_u(bV) | -2212217395085312
	goto X
bM:
	ed = 9221120237041090560
	goto bN
af:
	hm = 0
	bT = Fn1983(m, hm, 4)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, _consts[10]))
	aP = bT + hn
	ee = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(q, float64(0))
	if uint64(ee) < 4294967296 {
		goto co
	}
	bU = 2
cp:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bU
	bV = bT
	goto cn
co:
	bU = 1
	goto cp
bO:
	ef = -2243003720663040
	goto bP
A:
	an = eg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto Y
bQ:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cq
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto A
	}
cq:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto ag
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto ag
	}
	b0 = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cr:
	an = base.I64_extend_i32_u(b0) | -2212217395085312
	goto Y
bR:
	ej = 9221120237041090560
	goto bS
ag:
	hq = 0
	bY = Fn1983(m, hq, 4)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, _consts[10]))
	aQ = bY + hr
	ek = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(r, float64(0))
	if uint64(ek) < 4294967296 {
		goto cs
	}
	bZ = 2
ct:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bZ
	b0 = bY
	goto cr
cs:
	bZ = 1
	goto ct
bT:
	el = -2243003720663040
	goto bU
B:
	ao = em<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto Z
bV:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cu
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto B
	}
cu:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto ah
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto ah
	}
	b5 = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cv:
	ao = base.I64_extend_i32_u(b5) | -2212217395085312
	goto Z
bW:
	ep = 9221120237041090560
	goto bX
ah:
	ht = 0
	b3 = Fn1983(m, ht, 4)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, _consts[10]))
	aR = b3 + hu
	eq = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.F64_lt(s, float64(0))
	if uint64(eq) < 4294967296 {
		goto cw
	}
	b4 = 2
cx:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = b4
	b5 = b3
	goto cv
cw:
	b4 = 1
	goto cx
bY:
	er = -2243003720663040
	goto bZ
C:
	ap = es<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto aa
b0:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cy
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto C
	}
cy:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto ai
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto ai
	}
	ca = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cz:
	ap = base.I64_extend_i32_u(ca) | -2212217395085312
	goto aa
b1:
	ev = 9221120237041090560
	goto b2
ai:
	hw = 0
	b8 = Fn1983(m, hw, 4)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, _consts[10]))
	aS = b8 + hx
	ew = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(t, float64(0))
	if uint64(ew) < 4294967296 {
		goto cA
	}
	b9 = 2
cB:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = b9
	ca = b8
	goto cz
cA:
	b9 = 1
	goto cB
b3:
	ex = -2243003720663040
	goto b4
aD:
	hC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hC != 72 {
		goto cC
	}
	cd = h + l1
	l4 = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = l4
	mT = *(*float64)(unsafe.Add(a, uint32(cd)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = mT
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	cf = 72
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(ce<<1)+uint32(_consts[13]))))
	aT = ce * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[14])))
	hD = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[15])))
	if uint32(hD) <= uint32(ae) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[14]))) = ae + cg
	hE = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(ae)>>4)))) = uint8(cf)
	L = ae
cE:
	af = h + L
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l6
	ch = b + 192
	u = *(*float64)(unsafe.Add(a, uint32(ch)))
	eC = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	eD = eC + -1
	if 3 < uint64(eD) {
		goto D
	}
	switch base.I32_wrap_i64(eD) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto cF
	}
	eE = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(eE) {
		goto cG
	}
	eF = eE
cH:
	aq = eF
aj:
	hI = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[10]))
	cl = hJ + L
	*(*int32)(unsafe.Add(a, uint32(cl))) = 1
	if aq == 0 {
		goto cI
	}
	eH = aq
cJ:
	*(*int64)(unsafe.Add(a, uint32(cl+hI)+16)) = eH
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	eI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eI
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(L)
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l7
	Fn670(m, b+5008, b+176, b+160)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto J
cC:
	ma = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = md
	Fn2112(m, b+5008, b+256, 108552, 1252944)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a6
	cm = h + l1
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cm)+416)))
	mU = *(*float64)(unsafe.Add(a, uint32(cm)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	me = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eJ
	Fn1301(m, b+5008, b+240, b+224, b+208)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto J
cD:
	hF = Fn2005(m, cg, cf)
	a = m.M
	L = hF
	goto cE
D:
	aq = eC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto aj
cF:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cK
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto D
	}
cK:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	ck = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cL:
	aq = base.I64_extend_i32_u(ck) | -2212217395085312
	goto aj
cG:
	eF = 9221120237041090560
	goto cH
ak:
	hG = 0
	ci = Fn1983(m, hG, 4)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, _consts[10]))
	aU = ci + hH
	eG = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(u, float64(0))
	if uint64(eG) < 4294967296 {
		goto cM
	}
	cj = 2
cN:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cj
	ck = ci
	goto cL
cM:
	cj = 1
	goto cN
cI:
	eH = -2243003720663040
	goto cJ
as:
	hQ = Fn2005(m, cp, cn)
	a = m.M
	N = hQ
	goto at
j:
	ar = eN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto I
au:
	if base.F64_ge(v, float64(0)) == 0 {
		goto cO
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto j
	}
cO:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto al
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto al
	}
	ct = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
cP:
	ar = base.I64_extend_i32_u(ct) | -2212217395085312
	goto I
av:
	eQ = 9221120237041090560
	goto aw
al:
	hR = 0
	cr = Fn1983(m, hR, 4)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = cr + hS
	eR = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.F64_lt(v, float64(0))
	if uint64(eR) < 4294967296 {
		goto cQ
	}
	cs = 2
cR:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cs
	ct = cr
	goto cP
cQ:
	cs = 1
	goto cR
ax:
	eS = -2243003720663040
	goto ay
}
func Fn917(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	OA = *(*float64)(unsafe.Add(a, _consts[52]))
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
	PJ = *(*float64)(unsafe.Add(a, _consts[53]))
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
	Fn862(m, hx, po)
	a = m.M
	Gu = *(*int32)(unsafe.Add(a, _consts[10]))
	PK = *(*float64)(unsafe.Add(a, _consts[54]))
	Gv = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(Gu+base.I32_trunc_sat_f64_u(PK)+Gv))) = uint8(Gr)
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(pm))) = uZ
	*(*int64)(unsafe.Add(a, uint32(pm)+8)) = uZ
	Gw = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Gw + po
	m.G0 = hx + pn
	ew = pl
j:
	pv = b + 848
	GJ = 0
	GK = *(*int32)(unsafe.Add(a, _consts[55]))
	pw = GK + 1
	hA = *(*int32)(unsafe.Add(a, _consts[56]))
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
	GM = Fn2005(m, ac, 0)
	a = m.M
	cl = GM
k:
	pz = 2147483647
	if uint32(cl) < uint32(pz) {
		goto cT
	}
	hC = pz
cU:
	wr = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wr, float64(0)) != 0 {
		goto ap
	}
	GU = 0
	pA = *(*int32)(unsafe.Add(a, _consts[55]))
	if pA == GU {
		goto ap
	}
	pB = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, pB+hC, pB+base.I32_trunc_sat_f64_u(wr), pA)
ap:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	GV = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(hC)
	*(*int32)(unsafe.Add(a, _consts[56])) = ac
cN:
	u2 = 0
	*(*int64)(unsafe.Add(a, uint32(pv)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(pv))) = u2
	GW = 0
	PN = *(*float64)(unsafe.Add(a, _consts[54]))
	GX = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PN)+GX))) = uint8(j)
	pC = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = pC + 1
	pD = b + 848
	pE = pC + 3
	hD = *(*int32)(unsafe.Add(a, _consts[56]))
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
	GZ = Fn2005(m, ad, 0)
	a = m.M
	cm = GZ
l:
	pH = 2147483647
	if uint32(cm) < uint32(pH) {
		goto c1
	}
	hF = pH
c2:
	ws = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(ws, float64(0)) != 0 {
		goto ar
	}
	G8 = 0
	pI = *(*int32)(unsafe.Add(a, _consts[55]))
	if pI == G8 {
		goto ar
	}
	pJ = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, pJ+hF, pJ+base.I32_trunc_sat_f64_u(ws), pI)
ar:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	G9 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(hF)
	*(*int32)(unsafe.Add(a, _consts[56])) = ad
cV:
	u3 = 0
	*(*int64)(unsafe.Add(a, uint32(pD)+8)) = u3
	*(*int64)(unsafe.Add(a, uint32(pD))) = u3
	Ha = 0
	pK = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = pK + 2
	PO = *(*float64)(unsafe.Add(a, _consts[54]))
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
	Hc = *(*int32)(unsafe.Add(a, _consts[55]))
	pP = Hc + 2
	hG = *(*int32)(unsafe.Add(a, _consts[56]))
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
	He = Fn2005(m, ae, 0)
	a = m.M
	cn = He
m:
	pS = 2147483647
	if uint32(cn) < uint32(pS) {
		goto dc
	}
	hI = pS
dd:
	wt = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wt, float64(0)) != 0 {
		goto au
	}
	Hm = 0
	pT = *(*int32)(unsafe.Add(a, _consts[55]))
	if pT == Hm {
		goto au
	}
	pU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, pU+hI, pU+base.I32_trunc_sat_f64_u(wt), pT)
au:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Hn = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(hI)
	*(*int32)(unsafe.Add(a, _consts[56])) = ae
c6:
	u4 = 0
	*(*int64)(unsafe.Add(a, uint32(pO)+8)) = u4
	*(*int64)(unsafe.Add(a, uint32(pO))) = u4
	Ho = 0
	pV = *(*int32)(unsafe.Add(a, _consts[55]))
	hJ = pV + 2
	*(*int32)(unsafe.Add(a, _consts[55])) = hJ
	PP = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(pV+(c+base.I32_trunc_sat_f64_u(PP))))) = uint16(pN)
	if ew == Ho {
		goto de
	}
	pW = b + 848
	Hp = 0
	PQ = *(*float64)(unsafe.Add(a, _consts[52]))
	Hq = *(*int32)(unsafe.Add(a, uint32(hp+base.I32_trunc_sat_f64_u(PQ))+4))
	Hr = m.G0
	pX = 16
	hK = Hr - pX
	m.G0 = hK
	pY = 2
	Fn862(m, hK, pY)
	a = m.M
	u5 = 0
	*(*int64)(unsafe.Add(a, uint32(pW))) = u5
	*(*int64)(unsafe.Add(a, uint32(pW)+8)) = u5
	pZ = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = pZ + pY
	Hs = *(*int32)(unsafe.Add(a, _consts[10]))
	PR = *(*float64)(unsafe.Add(a, _consts[54]))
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
	Fn903(m, b, b)
	a = m.M
	NI = m.ExcPending
	if NI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn917(m, b+848, hn, j)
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
	Fn917(m, b+848, hj, 0)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto b
	}
	Pz = *(*float64)(unsafe.Add(a, _consts[52]))
	oy = *(*int32)(unsafe.Add(a, uint32(c+hj*24+base.I32_trunc_sat_f64_u(Pz))+16))
	if oy != -1 {
		hj = oy
		goto dh
	}
	goto a
cF:
	Em = 0
	Pl = *(*float64)(unsafe.Add(a, _consts[58]))
	uI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uI
	uJ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = uI
	nH = base.I32_trunc_sat_f64_u(Pl)
	Fn2087(m, b+848, nH, b+656)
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
	Pm = *(*float64)(unsafe.Add(a, _consts[52]))
	ed = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pm))+12))
	if ed != -1 {
		goto dj
	}
	fp = base.F64_convert_i32_s(cd)
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Py = *(*float64)(unsafe.Add(a, _consts[58]))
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
	FK = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FK)
	uS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = uS
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N7
	Fn2079(m, ov, eo, b+448)
	a = m.M
	goto a
cE:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C2 = 0
	Pc = *(*float64)(unsafe.Add(a, _consts[58]))
	uA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uA
	uB = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uA
	mX = base.I32_trunc_sat_f64_u(Pc)
	Fn2087(m, b+848, mX, b+432)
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
	C5 = *(*int32)(unsafe.Add(a, _consts[55]))
	m1 = C5 + 1
	gL = *(*int32)(unsafe.Add(a, _consts[56]))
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
	C7 = Fn2005(m, R, 0)
	a = m.M
	b8 = C7
n:
	m4 = 2147483647
	if uint32(b8) < uint32(m4) {
		goto dv
	}
	gN = m4
dw:
	wg = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wg, float64(0)) != 0 {
		goto aA
	}
	Df = 0
	m5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if m5 == Df {
		goto aA
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, m6+gN, m6+base.I32_trunc_sat_f64_u(wg), m5)
aA:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Dg = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gN)
	*(*int32)(unsafe.Add(a, _consts[56])) = R
dp:
	uC = 0
	*(*int64)(unsafe.Add(a, uint32(m0)+8)) = uC
	*(*int64)(unsafe.Add(a, uint32(m0))) = uC
	Dh = 0
	Pd = *(*float64)(unsafe.Add(a, _consts[54]))
	Di = *(*int32)(unsafe.Add(a, _consts[55]))
	Dj = 26
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pd)+Di))) = uint8(Dj)
	m7 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = m7 + 1
	m8 = b + 848
	m9 = m7 + 2
	gO = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Dl = Fn2005(m, S, 0)
	a = m.M
	b9 = Dl
o:
	nc = 2147483647
	if uint32(b9) < uint32(nc) {
		goto dD
	}
	gQ = nc
dE:
	wh = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wh, float64(0)) != 0 {
		goto aC
	}
	Dt = 0
	nd = *(*int32)(unsafe.Add(a, _consts[55]))
	if nd == Dt {
		goto aC
	}
	ne = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ne+gQ, ne+base.I32_trunc_sat_f64_u(wh), nd)
aC:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Du = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gQ)
	*(*int32)(unsafe.Add(a, _consts[56])) = S
dx:
	uD = 0
	*(*int64)(unsafe.Add(a, uint32(m8)+8)) = uD
	*(*int64)(unsafe.Add(a, uint32(m8))) = uD
	Dv = 0
	Pe = *(*float64)(unsafe.Add(a, _consts[54]))
	Dw = *(*int32)(unsafe.Add(a, _consts[55]))
	nf = 1
	Dx = mW & nf
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pe)+Dw))) = uint8(Dx)
	ng = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = ng + nf
	nh = b + 848
	ni = ng + 2
	gR = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Dz = Fn2005(m, T, 0)
	a = m.M
	ca = Dz
p:
	nl = 2147483647
	if uint32(ca) < uint32(nl) {
		goto dL
	}
	gT = nl
dM:
	wi = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wi, float64(0)) != 0 {
		goto aE
	}
	DH = 0
	nm = *(*int32)(unsafe.Add(a, _consts[55]))
	if nm == DH {
		goto aE
	}
	nn = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, nn+gT, nn+base.I32_trunc_sat_f64_u(wi), nm)
aE:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	DI = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gT)
	*(*int32)(unsafe.Add(a, _consts[56])) = T
dF:
	uE = 0
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = uE
	*(*int64)(unsafe.Add(a, uint32(nh))) = uE
	DJ = 0
	Pf = *(*float64)(unsafe.Add(a, _consts[54]))
	DK = *(*int32)(unsafe.Add(a, _consts[55]))
	gU = 1
	no = int32(uint32(mW)>>(uint(gU)%32)) & gU
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pf)+DK))) = uint8(no)
	DL = *(*int32)(unsafe.Add(a, _consts[55]))
	np = DL + gU
	*(*int32)(unsafe.Add(a, _consts[55])) = np
	Pg = *(*float64)(unsafe.Add(a, _consts[59]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(np)
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e6
	NR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = NR
	d9 = b + 848
	nq = base.I32_trunc_sat_f64_u(Pg)
	Fn2087(m, d9, nq, b+416)
	a = m.M
	fn = base.F64_convert_i32_s(d5)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e6
	NS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = NS
	Fn2087(m, d9, nq, b+400)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, _consts[55]))
	nr = DM + 4
	gV = *(*int32)(unsafe.Add(a, _consts[56]))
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
	DO = Fn2005(m, U, 0)
	a = m.M
	cb = DO
q:
	nu = 2147483647
	if uint32(cb) < uint32(nu) {
		goto dT
	}
	gX = nu
dU:
	wj = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wj, float64(0)) != 0 {
		goto aG
	}
	DW = 0
	nv = *(*int32)(unsafe.Add(a, _consts[55]))
	if nv == DW {
		goto aG
	}
	nw = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, nw+gX, nw+base.I32_trunc_sat_f64_u(wj), nv)
aG:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	DX = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gX)
	*(*int32)(unsafe.Add(a, _consts[56])) = U
dN:
	uF = 0
	*(*int64)(unsafe.Add(a, uint32(d9)+8)) = uF
	*(*int64)(unsafe.Add(a, uint32(d9))) = uF
	DY = 0
	Ph = *(*float64)(unsafe.Add(a, _consts[54]))
	DZ = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ph)+DZ))) = DY
	D0 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = D0 + 4
	Pi = *(*float64)(unsafe.Add(a, _consts[52]))
	nx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pi))+12))
	if nx == -1 {
		goto dV
	}
	Fn917(m, b+848, nx, no)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto b
	}
dV:
	ny = b + 848
	D2 = 0
	D3 = *(*int32)(unsafe.Add(a, _consts[55]))
	nz = D3 + 1
	gY = *(*int32)(unsafe.Add(a, _consts[56]))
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
	D5 = Fn2005(m, V, 0)
	a = m.M
	cc = D5
r:
	nC = 2147483647
	if uint32(cc) < uint32(nC) {
		goto d2
	}
	g0 = nC
d3:
	wk = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wk, float64(0)) != 0 {
		goto aI
	}
	Ed = 0
	nD = *(*int32)(unsafe.Add(a, _consts[55]))
	if nD == Ed {
		goto aI
	}
	nE = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, nE+g0, nE+base.I32_trunc_sat_f64_u(wk), nD)
aI:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Ee = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(g0)
	*(*int32)(unsafe.Add(a, _consts[56])) = V
dW:
	uG = 0
	*(*int64)(unsafe.Add(a, uint32(ny)+8)) = uG
	*(*int64)(unsafe.Add(a, uint32(ny))) = uG
	Ef = 0
	Pj = *(*float64)(unsafe.Add(a, _consts[54]))
	Eg = *(*int32)(unsafe.Add(a, _consts[55]))
	Eh = 27
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pj)+Eg))) = uint8(Eh)
	Ei = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Ei + 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pk = *(*float64)(unsafe.Add(a, _consts[58]))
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
	Ej = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Ej)
	uH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uH
	NT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = NT
	Fn2079(m, nF, ec, b+336)
	a = m.M
	goto a
cD:
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ma = b + 848
	BC = 0
	BD = *(*int32)(unsafe.Add(a, _consts[55]))
	mb = BD + 1
	gt = *(*int32)(unsafe.Add(a, _consts[56]))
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
	BF = Fn2005(m, K, 0)
	a = m.M
	b2 = BF
s:
	me = 2147483647
	if uint32(b2) < uint32(me) {
		goto ed
	}
	gv = me
ee:
	wa = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wa, float64(0)) != 0 {
		goto aL
	}
	BN = 0
	mf = *(*int32)(unsafe.Add(a, _consts[55]))
	if mf == BN {
		goto aL
	}
	mg = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mg+gv, mg+base.I32_trunc_sat_f64_u(wa), mf)
aL:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	BO = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gv)
	*(*int32)(unsafe.Add(a, _consts[56])) = K
d7:
	uu = 0
	*(*int64)(unsafe.Add(a, uint32(ma)+8)) = uu
	*(*int64)(unsafe.Add(a, uint32(ma))) = uu
	BP = 0
	O5 = *(*float64)(unsafe.Add(a, _consts[54]))
	BQ = *(*int32)(unsafe.Add(a, _consts[55]))
	BR = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O5)+BQ))) = uint8(BR)
	mh = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = mh + 1
	mi = b + 848
	mj = mh + 3
	gw = *(*int32)(unsafe.Add(a, _consts[56]))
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
	BT = Fn2005(m, L, 0)
	a = m.M
	b3 = BT
t:
	mm = 2147483647
	if uint32(b3) < uint32(mm) {
		goto el
	}
	gy = mm
em:
	wb = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wb, float64(0)) != 0 {
		goto aN
	}
	B1 = 0
	mn = *(*int32)(unsafe.Add(a, _consts[55]))
	if mn == B1 {
		goto aN
	}
	mo = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mo+gy, mo+base.I32_trunc_sat_f64_u(wb), mn)
aN:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	B2 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gy)
	*(*int32)(unsafe.Add(a, _consts[56])) = L
ef:
	uv = 0
	*(*int64)(unsafe.Add(a, uint32(mi)+8)) = uv
	*(*int64)(unsafe.Add(a, uint32(mi))) = uv
	B3 = 0
	mp = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = mp + 2
	O6 = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(mp+(c+base.I32_trunc_sat_f64_u(O6))))) = uint16(l9)
	mq = b + 848
	B4 = *(*int32)(unsafe.Add(a, _consts[55]))
	mr = B4 + 1
	gz = *(*int32)(unsafe.Add(a, _consts[56]))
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
	B6 = Fn2005(m, N, 0)
	a = m.M
	b4 = B6
u:
	mu = 2147483647
	if uint32(b4) < uint32(mu) {
		goto et
	}
	gB = mu
eu:
	wc = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wc, float64(0)) != 0 {
		goto aP
	}
	Ce = 0
	mv = *(*int32)(unsafe.Add(a, _consts[55]))
	if mv == Ce {
		goto aP
	}
	mw = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mw+gB, mw+base.I32_trunc_sat_f64_u(wc), mv)
aP:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Cf = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gB)
	*(*int32)(unsafe.Add(a, _consts[56])) = N
en:
	uw = 0
	*(*int64)(unsafe.Add(a, uint32(mq)+8)) = uw
	*(*int64)(unsafe.Add(a, uint32(mq))) = uw
	Cg = 0
	O7 = *(*float64)(unsafe.Add(a, _consts[54]))
	Ch = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O7)+Ch))) = uint8(j)
	Ci = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Ci + 1
	O8 = *(*float64)(unsafe.Add(a, _consts[52]))
	mx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(O8))+12))
	if mx == -1 {
		goto ev
	}
	Fn917(m, b+848, mx, j)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto b
	}
ev:
	my = b + 848
	Ck = 0
	Cl = *(*int32)(unsafe.Add(a, _consts[55]))
	mz = Cl + 1
	gC = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Cn = Fn2005(m, O, 0)
	a = m.M
	b5 = Cn
v:
	mC = 2147483647
	if uint32(b5) < uint32(mC) {
		goto eC
	}
	gE = mC
eD:
	wd = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wd, float64(0)) != 0 {
		goto aR
	}
	Cv = 0
	mD = *(*int32)(unsafe.Add(a, _consts[55]))
	if mD == Cv {
		goto aR
	}
	mE = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mE+gE, mE+base.I32_trunc_sat_f64_u(wd), mD)
aR:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Cw = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gE)
	*(*int32)(unsafe.Add(a, _consts[56])) = O
ew:
	ux = 0
	*(*int64)(unsafe.Add(a, uint32(my)+8)) = ux
	*(*int64)(unsafe.Add(a, uint32(my))) = ux
	Cx = 0
	O9 = *(*float64)(unsafe.Add(a, _consts[54]))
	Cy = *(*int32)(unsafe.Add(a, _consts[55]))
	Cz = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O9)+Cy))) = uint8(Cz)
	mF = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = mF + 1
	mG = b + 848
	mH = mF + 3
	gF = *(*int32)(unsafe.Add(a, _consts[56]))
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
	CB = Fn2005(m, P, 0)
	a = m.M
	b6 = CB
w:
	mK = 2147483647
	if uint32(b6) < uint32(mK) {
		goto eK
	}
	gH = mK
eL:
	we = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(we, float64(0)) != 0 {
		goto aT
	}
	CJ = 0
	mL = *(*int32)(unsafe.Add(a, _consts[55]))
	if mL == CJ {
		goto aT
	}
	mM = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mM+gH, mM+base.I32_trunc_sat_f64_u(we), mL)
aT:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	CK = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gH)
	*(*int32)(unsafe.Add(a, _consts[56])) = P
eE:
	uy = 0
	*(*int64)(unsafe.Add(a, uint32(mG)+8)) = uy
	*(*int64)(unsafe.Add(a, uint32(mG))) = uy
	CL = 0
	mN = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = mN + 2
	Pa = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(mN+(c+base.I32_trunc_sat_f64_u(Pa))))) = uint16(l9)
	mO = b + 848
	CM = *(*int32)(unsafe.Add(a, _consts[55]))
	mP = CM + 1
	gI = *(*int32)(unsafe.Add(a, _consts[56]))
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
	CO = Fn2005(m, Q, 0)
	a = m.M
	b7 = CO
x:
	mS = 2147483647
	if uint32(b7) < uint32(mS) {
		goto eS
	}
	gK = mS
eT:
	wf = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wf, float64(0)) != 0 {
		goto aV
	}
	CW = 0
	mT = *(*int32)(unsafe.Add(a, _consts[55]))
	if mT == CW {
		goto aV
	}
	mU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, mU+gK, mU+base.I32_trunc_sat_f64_u(wf), mT)
aV:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	CX = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gK)
	*(*int32)(unsafe.Add(a, _consts[56])) = Q
eM:
	uz = 0
	*(*int64)(unsafe.Add(a, uint32(mO)+8)) = uz
	*(*int64)(unsafe.Add(a, uint32(mO))) = uz
	CY = 0
	Pb = *(*float64)(unsafe.Add(a, _consts[54]))
	CZ = *(*int32)(unsafe.Add(a, _consts[55]))
	mV = 1
	C0 = mV - j
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pb)+CZ))) = uint8(C0)
	C1 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = C1 + mV
	goto a
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Ad != 1 {
		goto eU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	OW = *(*float64)(unsafe.Add(a, _consts[60]))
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
	OY = *(*float64)(unsafe.Add(a, _consts[52]))
	Aj = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(OY))+8))
	lh = b + 848
	Ak = *(*int32)(unsafe.Add(a, _consts[55]))
	li = Ak + 1
	gb = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Am = Fn2005(m, F, 0)
	a = m.M
	bW = Am
y:
	ll = 2147483647
	if uint32(bW) < uint32(ll) {
		goto e5
	}
	gd = ll
e6:
	v4 = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(v4, float64(0)) != 0 {
		goto aY
	}
	Au = 0
	lm = *(*int32)(unsafe.Add(a, _consts[55]))
	if lm == Au {
		goto aY
	}
	ln = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ln+gd, ln+base.I32_trunc_sat_f64_u(v4), lm)
aY:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Av = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gd)
	*(*int32)(unsafe.Add(a, _consts[56])) = F
eZ:
	uo = 0
	*(*int64)(unsafe.Add(a, uint32(lh)+8)) = uo
	*(*int64)(unsafe.Add(a, uint32(lh))) = uo
	Aw = 0
	OZ = *(*float64)(unsafe.Add(a, _consts[54]))
	Ax = *(*int32)(unsafe.Add(a, _consts[55]))
	if Aj != 0 {
		goto e7
	}
	lo = 21
e8:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OZ)+Ax))) = uint8(lo)
	Ay = 0
	Az = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Az + 1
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
	AB = *(*int32)(unsafe.Add(a, _consts[55]))
	lt = AB + 2
	gf = *(*int32)(unsafe.Add(a, _consts[56]))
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
	AD = Fn2005(m, G, 0)
	a = m.M
	bX = AD
z:
	lw = 2147483647
	if uint32(bX) < uint32(lw) {
		goto fk
	}
	gh = lw
fl:
	v5 = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(v5, float64(0)) != 0 {
		goto a0
	}
	AL = 0
	lx = *(*int32)(unsafe.Add(a, _consts[55]))
	if lx == AL {
		goto a0
	}
	ly = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ly+gh, ly+base.I32_trunc_sat_f64_u(v5), lx)
a0:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	AM = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gh)
	*(*int32)(unsafe.Add(a, _consts[56])) = G
fe:
	up = 0
	*(*int64)(unsafe.Add(a, uint32(ls)+8)) = up
	*(*int64)(unsafe.Add(a, uint32(ls))) = up
	AN = 0
	lz = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = lz + 2
	O0 = *(*float64)(unsafe.Add(a, _consts[54]))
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
	AU = *(*int32)(unsafe.Add(a, _consts[55]))
	lG = AU + 2
	gi = *(*int32)(unsafe.Add(a, _consts[56]))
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
	AW = Fn2005(m, H, 0)
	a = m.M
	bZ = AW
A:
	lJ = 2147483647
	if uint32(bZ) < uint32(lJ) {
		goto fy
	}
	gk = lJ
fz:
	v6 = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(v6, float64(0)) != 0 {
		goto a4
	}
	A4 = 0
	lK = *(*int32)(unsafe.Add(a, _consts[55]))
	if lK == A4 {
		goto a4
	}
	lL = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, lL+gk, lL+base.I32_trunc_sat_f64_u(v6), lK)
a4:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	A5 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gk)
	*(*int32)(unsafe.Add(a, _consts[56])) = H
fs:
	ur = 0
	*(*int64)(unsafe.Add(a, uint32(lF)+8)) = ur
	*(*int64)(unsafe.Add(a, uint32(lF))) = ur
	A6 = 0
	lM = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = lM + 2
	O2 = *(*float64)(unsafe.Add(a, _consts[54]))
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
	Fn2105(m, b+848, b+256, b+240)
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
	zY = *(*int32)(unsafe.Add(a, _consts[55]))
	k7 = zY + 1
	f7 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	z0 = Fn2005(m, E, 0)
	a = m.M
	bV = z0
B:
	la = 2147483647
	if uint32(bV) < uint32(la) {
		goto fL
	}
	f9 = la
fM:
	v3 = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(v3, float64(0)) != 0 {
		goto a7
	}
	z8 = 0
	lb = *(*int32)(unsafe.Add(a, _consts[55]))
	if lb == z8 {
		goto a7
	}
	lc = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, lc+f9, lc+base.I32_trunc_sat_f64_u(v3), lb)
a7:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	z9 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(f9)
	*(*int32)(unsafe.Add(a, _consts[56])) = E
fF:
	um = 0
	*(*int64)(unsafe.Add(a, uint32(k6)+8)) = um
	*(*int64)(unsafe.Add(a, uint32(k6))) = um
	Aa = 0
	OV = *(*float64)(unsafe.Add(a, _consts[54]))
	Ab = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OV)+Ab))) = uint8(k5)
	Ac = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Ac + 1
	goto a
cA:
	kV = b + 848
	zG = 0
	zH = *(*int32)(unsafe.Add(a, _consts[55]))
	kW = zH + 1
	f4 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	zJ = Fn2005(m, D, 0)
	a = m.M
	bU = zJ
C:
	kZ = 2147483647
	if uint32(bU) < uint32(kZ) {
		goto fT
	}
	f6 = kZ
fU:
	v1 = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(v1, float64(0)) != 0 {
		goto a9
	}
	zR = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[55]))
	if k0 == zR {
		goto a9
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, k1+f6, k1+base.I32_trunc_sat_f64_u(v1), k0)
a9:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	zS = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(f6)
	*(*int32)(unsafe.Add(a, _consts[56])) = D
fN:
	ul = 0
	*(*int64)(unsafe.Add(a, uint32(kV)+8)) = ul
	*(*int64)(unsafe.Add(a, uint32(kV))) = ul
	zT = 0
	OU = *(*float64)(unsafe.Add(a, _consts[54]))
	zU = *(*int32)(unsafe.Add(a, _consts[55]))
	zV = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OU)+zU))) = uint8(zV)
	zW = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = zW + 1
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
	OO = *(*float64)(unsafe.Add(a, _consts[53]))
	dL = base.I32_trunc_sat_f64_u(OO)
D:
	kn = dI + dH
	yR = *(*int32)(unsafe.Add(a, uint32(c+dL+kn<<3+-4)))
	if 255 < yR {
		goto fX
	}
	ko = b + 848
	yS = 0
	yT = *(*int32)(unsafe.Add(a, _consts[55]))
	kp = yT + 1
	fS = *(*int32)(unsafe.Add(a, _consts[56]))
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
	yV = Fn2005(m, A, 0)
	a = m.M
	bQ = yV
E:
	ks = 2147483647
	if uint32(bQ) < uint32(ks) {
		goto f4
	}
	fU = ks
f5:
	vW = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(vW, float64(0)) != 0 {
		goto bb
	}
	y3 = 0
	kt = *(*int32)(unsafe.Add(a, _consts[55]))
	if kt == y3 {
		goto bb
	}
	ku = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ku+fU, ku+base.I32_trunc_sat_f64_u(vW), kt)
bb:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	y4 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(fU)
	*(*int32)(unsafe.Add(a, _consts[56])) = A
fY:
	ui = 0
	*(*int64)(unsafe.Add(a, uint32(ko)+8)) = ui
	*(*int64)(unsafe.Add(a, uint32(ko))) = ui
	y5 = 0
	OP = *(*float64)(unsafe.Add(a, _consts[54]))
	y6 = *(*int32)(unsafe.Add(a, _consts[55]))
	y7 = 4
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OP)+y6))) = uint8(y7)
	kv = *(*int32)(unsafe.Add(a, _consts[55]))
	fV = kv + 1
	*(*int32)(unsafe.Add(a, _consts[55])) = fV
	kw = b + 848
	kx = kv + 33
	fW = *(*int32)(unsafe.Add(a, _consts[56]))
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
	y9 = Fn2005(m, B, 0)
	a = m.M
	bR = y9
F:
	kA = 2147483647
	if uint32(bR) < uint32(kA) {
		goto gc
	}
	fY = kA
gd:
	vX = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(vX, float64(0)) != 0 {
		goto bd
	}
	zh = 0
	kB = *(*int32)(unsafe.Add(a, _consts[55]))
	if kB == zh {
		goto bd
	}
	kC = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, kC+fY, kC+base.I32_trunc_sat_f64_u(vX), kB)
bd:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	zi = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(fY)
	*(*int32)(unsafe.Add(a, _consts[56])) = B
f6:
	uj = 0
	*(*int64)(unsafe.Add(a, uint32(kw)+8)) = uj
	*(*int64)(unsafe.Add(a, uint32(kw))) = uj
	zj = 0
	OQ = *(*float64)(unsafe.Add(a, _consts[54]))
	dO = c + base.I32_trunc_sat_f64_u(OQ) + fV
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(dO)+24)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+16)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO))) = e4
	zk = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = zk + 32
	if dI < 1 {
		goto a
	}
	OR = *(*float64)(unsafe.Add(a, _consts[53]))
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
	OS = *(*float64)(unsafe.Add(a, _consts[54]))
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
	vY = *(*float64)(unsafe.Add(a, _consts[53]))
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
	wV = *(*int32)(unsafe.Add(a, _consts[55]))
	jg = wV + 1
	fs = *(*int32)(unsafe.Add(a, _consts[56]))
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
	wX = Fn2005(m, t, 0)
	a = m.M
	bJ = wX
G:
	jj = 2147483647
	if uint32(bJ) < uint32(jj) {
		goto gv
	}
	fu = jj
gw:
	vP = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(vP, float64(0)) != 0 {
		goto bf
	}
	w5 = 0
	jk = *(*int32)(unsafe.Add(a, _consts[55]))
	if jk == w5 {
		goto bf
	}
	jl = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, jl+fu, jl+base.I32_trunc_sat_f64_u(vP), jk)
bf:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	w6 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(fu)
	*(*int32)(unsafe.Add(a, _consts[56])) = t
gp:
	t8 = 0
	*(*int64)(unsafe.Add(a, uint32(jf)+8)) = t8
	*(*int64)(unsafe.Add(a, uint32(jf))) = t8
	w7 = 0
	OB = *(*float64)(unsafe.Add(a, _consts[54]))
	w8 = *(*int32)(unsafe.Add(a, _consts[55]))
	jm = 1
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OB)+w8))) = uint8(jm)
	jn = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = jn + jm
	jo = b + 848
	jp = jn + 2
	fv = *(*int32)(unsafe.Add(a, _consts[56]))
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
	xa = Fn2005(m, u, 0)
	a = m.M
	bK = xa
H:
	js = 2147483647
	if uint32(bK) < uint32(js) {
		goto gD
	}
	fx = js
gE:
	vQ = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(vQ, float64(0)) != 0 {
		goto bh
	}
	xi = 0
	jt = *(*int32)(unsafe.Add(a, _consts[55]))
	if jt == xi {
		goto bh
	}
	ju = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ju+fx, ju+base.I32_trunc_sat_f64_u(vQ), jt)
bh:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	xj = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(fx)
	*(*int32)(unsafe.Add(a, _consts[56])) = u
gx:
	t9 = 0
	*(*int64)(unsafe.Add(a, uint32(jo)+8)) = t9
	*(*int64)(unsafe.Add(a, uint32(jo))) = t9
	xk = 0
	OC = *(*float64)(unsafe.Add(a, _consts[54]))
	xl = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OC)+xl))) = uint8(bI)
	xm = *(*int32)(unsafe.Add(a, _consts[55]))
	fK = xm + 1
bi:
	*(*int32)(unsafe.Add(a, _consts[55])) = fK
	goto a
gn:
	if 65535 < uint32(bI) {
		goto gF
	}
	jv = b + 848
	xn = 0
	xo = *(*int32)(unsafe.Add(a, _consts[55]))
	jw = xo + 1
	fy = *(*int32)(unsafe.Add(a, _consts[56]))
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
	xq = Fn2005(m, v, 0)
	a = m.M
	bL = xq
I:
	jz = 2147483647
	if uint32(bL) < uint32(jz) {
		goto gM
	}
	fA = jz
gN:
	vR = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(vR, float64(0)) != 0 {
		goto bk
	}
	xy = 0
	jA = *(*int32)(unsafe.Add(a, _consts[55]))
	if jA == xy {
		goto bk
	}
	jB = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, jB+fA, jB+base.I32_trunc_sat_f64_u(vR), jA)
bk:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	xz = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(fA)
	*(*int32)(unsafe.Add(a, _consts[56])) = v
gG:
	ua = 0
	*(*int64)(unsafe.Add(a, uint32(jv)+8)) = ua
	*(*int64)(unsafe.Add(a, uint32(jv))) = ua
	xA = 0
	OD = *(*float64)(unsafe.Add(a, _consts[54]))
	xB = *(*int32)(unsafe.Add(a, _consts[55]))
	xC = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OD)+xB))) = uint8(xC)
	jC = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = jC + 1
	jD = b + 848
	jE = jC + 3
	fB = *(*int32)(unsafe.Add(a, _consts[56]))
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
	xE = Fn2005(m, w, 0)
	a = m.M
	bM = xE
J:
	jH = 2147483647
	if uint32(bM) < uint32(jH) {
		goto gU
	}
	fD = jH
gV:
	vS = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(vS, float64(0)) != 0 {
		goto bm
	}
	xM = 0
	jI = *(*int32)(unsafe.Add(a, _consts[55]))
	if jI == xM {
		goto bm
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, jJ+fD, jJ+base.I32_trunc_sat_f64_u(vS), jI)
bm:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	xN = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(fD)
	*(*int32)(unsafe.Add(a, _consts[56])) = w
gO:
	ub = 0
	*(*int64)(unsafe.Add(a, uint32(jD)+8)) = ub
	*(*int64)(unsafe.Add(a, uint32(jD))) = ub
	xO = 0
	OE = *(*float64)(unsafe.Add(a, _consts[54]))
	jK = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OE)+jK))) = uint16(bI)
	fK = jK + 2
	goto bi
be:
	wW = Fn1992(m, cH)
	a = m.M
	jh = wW
	goto gs
gq:
	cH = base.F64_convert_i32_s(fs)
	goto gr
gu:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[61]))))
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
	w4 = Fn2005(m, dB, 0)
	a = m.M
	bJ = w4
	goto G
gv:
	fu = bJ
	goto gw
bg:
	w9 = Fn1992(m, cI)
	a = m.M
	jq = w9
	goto gA
gy:
	cI = base.F64_convert_i32_s(fv)
	goto gz
gC:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[61]))))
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
	xh = Fn2005(m, dC, 0)
	a = m.M
	bK = xh
	goto H
gD:
	fx = bK
	goto gE
gF:
	jL = b + 848
	xP = 0
	xQ = *(*int32)(unsafe.Add(a, _consts[55]))
	jM = xQ + 1
	fE = *(*int32)(unsafe.Add(a, _consts[56]))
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
	xS = Fn2005(m, x, 0)
	a = m.M
	bN = xS
K:
	jP = 2147483647
	if uint32(bN) < uint32(jP) {
		goto g4
	}
	fG = jP
g5:
	vT = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(vT, float64(0)) != 0 {
		goto bo
	}
	x0 = 0
	jQ = *(*int32)(unsafe.Add(a, _consts[55]))
	if jQ == x0 {
		goto bo
	}
	jR = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, jR+fG, jR+base.I32_trunc_sat_f64_u(vT), jQ)
bo:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	x1 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(fG)
	*(*int32)(unsafe.Add(a, _consts[56])) = x
gY:
	uc = 0
	*(*int64)(unsafe.Add(a, uint32(jL)+8)) = uc
	*(*int64)(unsafe.Add(a, uint32(jL))) = uc
	x2 = 0
	OF = *(*float64)(unsafe.Add(a, _consts[54]))
	x3 = *(*int32)(unsafe.Add(a, _consts[55]))
	x4 = 29
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OF)+x3))) = uint8(x4)
	jS = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = jS + 1
	jT = b + 848
	jU = jS + 5
	fH = *(*int32)(unsafe.Add(a, _consts[56]))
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
	x6 = Fn2005(m, y, 0)
	a = m.M
	bO = x6
L:
	jX = 2147483647
	if uint32(bO) < uint32(jX) {
		goto hc
	}
	fJ = jX
hd:
	vU = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(vU, float64(0)) != 0 {
		goto bq
	}
	ye = 0
	jY = *(*int32)(unsafe.Add(a, _consts[55]))
	if jY == ye {
		goto bq
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, jZ+fJ, jZ+base.I32_trunc_sat_f64_u(vU), jY)
bq:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	yf = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(fJ)
	*(*int32)(unsafe.Add(a, _consts[56])) = y
g6:
	ud = 0
	*(*int64)(unsafe.Add(a, uint32(jT)+8)) = ud
	*(*int64)(unsafe.Add(a, uint32(jT))) = ud
	yg = 0
	OG = *(*float64)(unsafe.Add(a, _consts[54]))
	yh = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OG)+yh))) = bI
	yi = *(*int32)(unsafe.Add(a, _consts[55]))
	fK = yi + 4
	goto bi
bj:
	xp = Fn1992(m, cJ)
	a = m.M
	jx = xp
	goto gJ
gH:
	cJ = base.F64_convert_i32_s(fy)
	goto gI
gL:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[61]))))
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
	xx = Fn2005(m, dD, 0)
	a = m.M
	bL = xx
	goto I
gM:
	fA = bL
	goto gN
bl:
	xD = Fn1992(m, cK)
	a = m.M
	jF = xD
	goto gR
gP:
	cK = base.F64_convert_i32_s(fB)
	goto gQ
gT:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[61]))))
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
	xL = Fn2005(m, dE, 0)
	a = m.M
	bM = xL
	goto J
gU:
	fD = bM
	goto gV
bn:
	xR = Fn1992(m, cL)
	a = m.M
	jN = xR
	goto g1
gZ:
	cL = base.F64_convert_i32_s(fE)
	goto g0
g3:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[61]))))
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
	xZ = Fn2005(m, dF, 0)
	a = m.M
	bN = xZ
	goto K
g4:
	fG = bN
	goto g5
bp:
	x5 = Fn1992(m, cM)
	a = m.M
	jV = x5
	goto g9
g7:
	cM = base.F64_convert_i32_s(fH)
	goto g8
hb:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[61]))))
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
	yd = Fn2005(m, dG, 0)
	a = m.M
	bO = yd
	goto L
hc:
	fJ = bO
	goto hd
fW:
	OI = *(*float64)(unsafe.Add(a, _consts[53]))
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
	Fn862(m, fP, ke)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, _consts[10]))
	OJ = *(*float64)(unsafe.Add(a, _consts[54]))
	yH = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(yG+base.I32_trunc_sat_f64_u(OJ)+yH))) = uint8(yD)
	uf = 0
	*(*int64)(unsafe.Add(a, uint32(kc))) = uf
	*(*int64)(unsafe.Add(a, uint32(kc)+8)) = uf
	yI = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = yI + ke
	m.G0 = fP + kd
	kf = b + 848
	yJ = 0
	OK = *(*float64)(unsafe.Add(a, _consts[53]))
	yK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OK)+fO)))
	yL = m.G0
	kg = 16
	fQ = yL - kg
	m.G0 = fQ
	kh = 2
	Fn862(m, fQ, kh)
	a = m.M
	ug = 0
	*(*int64)(unsafe.Add(a, uint32(kf))) = ug
	*(*int64)(unsafe.Add(a, uint32(kf)+8)) = ug
	ki = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = ki + kh
	yM = *(*int32)(unsafe.Add(a, _consts[10]))
	OL = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(ki+(yM+base.I32_trunc_sat_f64_u(OL))))) = uint16(yK)
	m.G0 = fQ + kg
	kj = b + 848
	yN = 0
	OM = *(*float64)(unsafe.Add(a, _consts[53]))
	yO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OM)+j9)))
	yP = m.G0
	kk = 16
	fR = yP - kk
	m.G0 = fR
	kl = 2
	Fn862(m, fR, kl)
	a = m.M
	uh = 0
	*(*int64)(unsafe.Add(a, uint32(kj))) = uh
	*(*int64)(unsafe.Add(a, uint32(kj)+8)) = uh
	km = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = km + kl
	yQ = *(*int32)(unsafe.Add(a, _consts[10]))
	ON = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(km+(yQ+base.I32_trunc_sat_f64_u(ON))))) = uint16(yO)
	m.G0 = fR + kk
	goto a
fV:
	j0 = b + 848
	yj = 0
	yk = *(*int32)(unsafe.Add(a, _consts[55]))
	j1 = yk + 1
	fL = *(*int32)(unsafe.Add(a, _consts[56]))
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
	ym = Fn2005(m, z, 0)
	a = m.M
	bP = ym
M:
	j4 = 2147483647
	if uint32(bP) < uint32(j4) {
		goto ho
	}
	fN = j4
hp:
	vV = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(vV, float64(0)) != 0 {
		goto bs
	}
	yu = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if j5 == yu {
		goto bs
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, j6+fN, j6+base.I32_trunc_sat_f64_u(vV), j5)
bs:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	yv = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(fN)
	*(*int32)(unsafe.Add(a, _consts[56])) = z
hi:
	ue = 0
	*(*int64)(unsafe.Add(a, uint32(j0)+8)) = ue
	*(*int64)(unsafe.Add(a, uint32(j0))) = ue
	yw = 0
	OH = *(*float64)(unsafe.Add(a, _consts[54]))
	yx = *(*int32)(unsafe.Add(a, _consts[55]))
	yy = 28
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OH)+yx))) = uint8(yy)
	yz = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = yz + 1
	goto a
br:
	yl = Fn1992(m, cN)
	a = m.M
	j2 = yl
	goto hl
hj:
	cN = base.F64_convert_i32_s(fL)
	goto hk
hn:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[61]))))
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
	yt = Fn2005(m, dJ, 0)
	a = m.M
	bP = yt
	goto M
ho:
	fN = bP
	goto hp
fX:
	kO = b + 848
	zp = 0
	zq = *(*int32)(unsafe.Add(a, _consts[55]))
	kP = zq + 1
	f1 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	zs = Fn2005(m, C, 0)
	a = m.M
	bT = zs
N:
	kS = 2147483647
	if uint32(bT) < uint32(kS) {
		goto hx
	}
	f3 = kS
hy:
	v0 = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(v0, float64(0)) != 0 {
		goto bu
	}
	zA = 0
	kT = *(*int32)(unsafe.Add(a, _consts[55]))
	if kT == zA {
		goto bu
	}
	kU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, kU+f3, kU+base.I32_trunc_sat_f64_u(v0), kT)
bu:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	zB = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(f3)
	*(*int32)(unsafe.Add(a, _consts[56])) = C
hr:
	uk = 0
	*(*int64)(unsafe.Add(a, uint32(kO)+8)) = uk
	*(*int64)(unsafe.Add(a, uint32(kO))) = uk
	zC = 0
	OT = *(*float64)(unsafe.Add(a, _consts[54]))
	zD = *(*int32)(unsafe.Add(a, _consts[55]))
	zE = 5
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OT)+zD))) = uint8(zE)
	zF = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = zF + 1
	Fn916(m, b+848, dH, dI)
	a = m.M
	goto a
ba:
	yU = Fn1992(m, cO)
	a = m.M
	kq = yU
	goto f1
fZ:
	cO = base.F64_convert_i32_s(fS)
	goto f0
f3:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[61]))))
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
	y2 = Fn2005(m, dM, 0)
	a = m.M
	bQ = y2
	goto E
f4:
	fU = bQ
	goto f5
bc:
	y8 = Fn1992(m, cP)
	a = m.M
	ky = y8
	goto f9
f7:
	cP = base.F64_convert_i32_s(fW)
	goto f8
gb:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[61]))))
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
	zg = Fn2005(m, dN, 0)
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
	zr = Fn1992(m, cQ)
	a = m.M
	kQ = zr
	goto hu
hs:
	cQ = base.F64_convert_i32_s(f1)
	goto ht
hw:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[61]))))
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
	zz = Fn2005(m, dQ, 0)
	a = m.M
	bT = zz
	goto N
hx:
	f3 = bT
	goto hy
a8:
	zI = Fn1992(m, cR)
	a = m.M
	kX = zI
	goto fQ
fO:
	cR = base.F64_convert_i32_s(f4)
	goto fP
fS:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[61]))))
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
	zQ = Fn2005(m, dR, 0)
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
	zZ = Fn1992(m, cS)
	a = m.M
	k8 = zZ
	goto fI
fG:
	cS = base.F64_convert_i32_s(f7)
	goto fH
fK:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[61]))))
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
	z7 = Fn2005(m, dS, 0)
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
	Bb = *(*int32)(unsafe.Add(a, _consts[55]))
	lQ = Bb + 1
	gm = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Bd = Fn2005(m, I, 0)
	a = m.M
	b0 = Bd
O:
	lT = 2147483647
	if uint32(b0) < uint32(lT) {
		goto hO
	}
	gp = lT
hP:
	v8 = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(v8, float64(0)) != 0 {
		goto bw
	}
	Bl = 0
	lU = *(*int32)(unsafe.Add(a, _consts[55]))
	if lU == Bl {
		goto bw
	}
	lV = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, lV+gp, lV+base.I32_trunc_sat_f64_u(v8), lU)
bw:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Bm = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gp)
	*(*int32)(unsafe.Add(a, _consts[56])) = I
hI:
	us = 0
	*(*int64)(unsafe.Add(a, uint32(lP)+8)) = us
	*(*int64)(unsafe.Add(a, uint32(lP))) = us
	Bn = 0
	O3 = *(*float64)(unsafe.Add(a, _consts[54]))
	Bo = *(*int32)(unsafe.Add(a, _consts[55]))
	if A9 != 0 {
		goto hQ
	}
	lW = 20
hR:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O3)+Bo))) = uint8(lW)
	Bp = 0
	lX = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = lX + 1
	lY = b + 848
	lZ = lX + 3
	gq = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Br = Fn2005(m, J, 0)
	a = m.M
	b1 = Br
P:
	l5 = 2147483647
	if uint32(b1) < uint32(l5) {
		goto hY
	}
	gs = l5
hZ:
	v9 = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(v9, float64(0)) != 0 {
		goto by
	}
	Bz = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[55]))
	if l6 == Bz {
		goto by
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, l7+gs, l7+base.I32_trunc_sat_f64_u(v9), l6)
by:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	BA = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(gs)
	*(*int32)(unsafe.Add(a, _consts[56])) = J
hS:
	ut = 0
	*(*int64)(unsafe.Add(a, uint32(lY)+8)) = ut
	*(*int64)(unsafe.Add(a, uint32(lY))) = ut
	BB = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = l8 + 2
	O4 = *(*float64)(unsafe.Add(a, _consts[54]))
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
	Fn657(m, b+848, b+320, b+304)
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
	Al = Fn1992(m, cT)
	a = m.M
	lj = Al
	goto e2
e0:
	cT = base.F64_convert_i32_s(gb)
	goto e1
e4:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[61]))))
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
	At = Fn2005(m, dU, 0)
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
	AC = Fn1992(m, cU)
	a = m.M
	lu = AC
	goto fh
ff:
	cU = base.F64_convert_i32_s(gf)
	goto fg
fj:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[61]))))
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
	AK = Fn2005(m, dV, 0)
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
	Fn657(m, b+848, b+288, b+272)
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
	AV = Fn1992(m, cV)
	a = m.M
	lH = AV
	goto fv
ft:
	cV = base.F64_convert_i32_s(gi)
	goto fu
fx:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[61]))))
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
	A3 = Fn2005(m, dW, 0)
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
	Bc = Fn1992(m, cW)
	a = m.M
	lR = Bc
	goto hL
hJ:
	cW = base.F64_convert_i32_s(gm)
	goto hK
hN:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[61]))))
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
	Bk = Fn2005(m, dX, 0)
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
	Bq = Fn1992(m, cX)
	a = m.M
	l3 = Bq
	goto hV
hT:
	cX = base.F64_convert_i32_s(gq)
	goto hU
hX:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[61]))))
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
	By = Fn2005(m, dY, 0)
	a = m.M
	b1 = By
	goto P
hY:
	gs = b1
	goto hZ
aK:
	BE = Fn1992(m, cY)
	a = m.M
	mc = BE
	goto ea
d8:
	cY = base.F64_convert_i32_s(gt)
	goto d9
ec:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[61]))))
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
	BM = Fn2005(m, dZ, 0)
	a = m.M
	b2 = BM
	goto s
ed:
	gv = b2
	goto ee
aM:
	BS = Fn1992(m, cZ)
	a = m.M
	mk = BS
	goto ei
eg:
	cZ = base.F64_convert_i32_s(gw)
	goto eh
ek:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[61]))))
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
	B0 = Fn2005(m, d0, 0)
	a = m.M
	b3 = B0
	goto t
el:
	gy = b3
	goto em
aO:
	B5 = Fn1992(m, c0)
	a = m.M
	ms = B5
	goto eq
eo:
	c0 = base.F64_convert_i32_s(gz)
	goto ep
es:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[61]))))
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
	Cd = Fn2005(m, d1, 0)
	a = m.M
	b4 = Cd
	goto u
et:
	gB = b4
	goto eu
aQ:
	Cm = Fn1992(m, c1)
	a = m.M
	mA = Cm
	goto ez
ex:
	c1 = base.F64_convert_i32_s(gC)
	goto ey
eB:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[61]))))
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
	Cu = Fn2005(m, d2, 0)
	a = m.M
	b5 = Cu
	goto v
eC:
	gE = b5
	goto eD
aS:
	CA = Fn1992(m, c2)
	a = m.M
	mI = CA
	goto eH
eF:
	c2 = base.F64_convert_i32_s(gF)
	goto eG
eJ:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[61]))))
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
	CI = Fn2005(m, d3, 0)
	a = m.M
	b6 = CI
	goto w
eK:
	gH = b6
	goto eL
aU:
	CN = Fn1992(m, c3)
	a = m.M
	mQ = CN
	goto eP
eN:
	c3 = base.F64_convert_i32_s(gI)
	goto eO
eR:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[61]))))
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
	CV = Fn2005(m, d4, 0)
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
	C6 = Fn1992(m, c4)
	a = m.M
	m2 = C6
	goto ds
dq:
	c4 = base.F64_convert_i32_s(gL)
	goto dr
du:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[61]))))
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
	De = Fn2005(m, d6, 0)
	a = m.M
	b8 = De
	goto n
dv:
	gN = b8
	goto dw
aB:
	Dk = Fn1992(m, c5)
	a = m.M
	na = Dk
	goto dA
dy:
	c5 = base.F64_convert_i32_s(gO)
	goto dz
dC:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[61]))))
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
	Ds = Fn2005(m, d7, 0)
	a = m.M
	b9 = Ds
	goto o
dD:
	gQ = b9
	goto dE
aD:
	Dy = Fn1992(m, c6)
	a = m.M
	nj = Dy
	goto dI
dG:
	c6 = base.F64_convert_i32_s(gR)
	goto dH
dK:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[61]))))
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
	DG = Fn2005(m, d8, 0)
	a = m.M
	ca = DG
	goto p
dL:
	gT = ca
	goto dM
aF:
	DN = Fn1992(m, c7)
	a = m.M
	ns = DN
	goto dQ
dO:
	c7 = base.F64_convert_i32_s(gV)
	goto dP
dS:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[61]))))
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
	DV = Fn2005(m, ea, 0)
	a = m.M
	cb = DV
	goto q
dT:
	gX = cb
	goto dU
aH:
	D4 = Fn1992(m, c8)
	a = m.M
	nA = D4
	goto dZ
dX:
	c8 = base.F64_convert_i32_s(gY)
	goto dY
d1:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[61]))))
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
	Ec = Fn2005(m, eb, 0)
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
	Ek = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn660(m, b+816, b+384, b+368, b+352)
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
	Pn = *(*float64)(unsafe.Add(a, _consts[52]))
	nK = *(*int32)(unsafe.Add(a, uint32(c+ed*24+base.I32_trunc_sat_f64_u(Pn))+16))
	if nK != -1 {
		goto it
	}
	ou = ed
iu:
	Fn917(m, b+848, ou, j)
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
	Po = *(*float64)(unsafe.Add(a, _consts[58]))
	uK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uK
	uL = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = uK
	nM = base.I32_trunc_sat_f64_u(Po)
	Fn2087(m, b+848, nM, b+640)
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
	Er = *(*int32)(unsafe.Add(a, _consts[55]))
	nQ = Er + 1
	g3 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Et = Fn2005(m, W, 0)
	a = m.M
	ce = Et
Q:
	nT = 2147483647
	if uint32(ce) < uint32(nT) {
		goto iD
	}
	g5 = nT
iE:
	wm = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wm, float64(0)) != 0 {
		goto bD
	}
	EB = 0
	nU = *(*int32)(unsafe.Add(a, _consts[55]))
	if nU == EB {
		goto bD
	}
	nV = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, nV+g5, nV+base.I32_trunc_sat_f64_u(wm), nU)
bD:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	EC = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(g5)
	*(*int32)(unsafe.Add(a, _consts[56])) = W
ix:
	uM = 0
	*(*int64)(unsafe.Add(a, uint32(nP)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(nP))) = uM
	ED = 0
	Pp = *(*float64)(unsafe.Add(a, _consts[54]))
	EE = *(*int32)(unsafe.Add(a, _consts[55]))
	EF = 11
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pp)+EE))) = uint8(EF)
	g6 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = g6 + 1
	nW = b + 848
	nX = g6 + 5
	g7 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	EH = Fn2005(m, X, 0)
	a = m.M
	cf = EH
R:
	n0 = 2147483647
	if uint32(cf) < uint32(n0) {
		goto iL
	}
	g9 = n0
iM:
	wn = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wn, float64(0)) != 0 {
		goto bF
	}
	EP = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[55]))
	if n1 == EP {
		goto bF
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, n2+g9, n2+base.I32_trunc_sat_f64_u(wn), n1)
bF:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	EQ = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(g9)
	*(*int32)(unsafe.Add(a, _consts[56])) = X
iF:
	uN = 0
	*(*int64)(unsafe.Add(a, uint32(nW)+8)) = uN
	*(*int64)(unsafe.Add(a, uint32(nW))) = uN
	ER = 0
	Pq = *(*float64)(unsafe.Add(a, _consts[54]))
	ES = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pq)+ES))) = g6 + 9
	ET = *(*int32)(unsafe.Add(a, _consts[55]))
	n3 = 4
	n4 = ET + n3
	*(*int32)(unsafe.Add(a, _consts[55])) = n4
	Pr = *(*float64)(unsafe.Add(a, _consts[59]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(n4)
	e8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e8
	NY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = NY
	ei = b + 848
	n5 = base.I32_trunc_sat_f64_u(Pr)
	Fn2087(m, ei, n5, b+624)
	a = m.M
	fo = base.F64_convert_i32_s(ef)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e8
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = NZ
	Fn2087(m, ei, n5, b+608)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, _consts[55]))
	n6 = EU + n3
	ha = *(*int32)(unsafe.Add(a, _consts[56]))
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
	EW = Fn2005(m, Y, 0)
	a = m.M
	cg = EW
S:
	n9 = 2147483647
	if uint32(cg) < uint32(n9) {
		goto iT
	}
	hc = n9
iU:
	wo = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wo, float64(0)) != 0 {
		goto bH
	}
	E4 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[55]))
	if oa == E4 {
		goto bH
	}
	ob = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ob+hc, ob+base.I32_trunc_sat_f64_u(wo), oa)
bH:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	E5 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(hc)
	*(*int32)(unsafe.Add(a, _consts[56])) = Y
iN:
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = uO
	*(*int64)(unsafe.Add(a, uint32(ei))) = uO
	E6 = 0
	Ps = *(*float64)(unsafe.Add(a, _consts[54]))
	E7 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ps)+E7))) = E6
	E8 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = E8 + 4
	Fn917(m, b+848, nL, j)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto b
	}
	oc = b + 848
	Fa = 0
	Fb = *(*int32)(unsafe.Add(a, _consts[55]))
	od = Fb + 1
	hd = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fd = Fn2005(m, Z, 0)
	a = m.M
	ch = Fd
T:
	og = 2147483647
	if uint32(ch) < uint32(og) {
		goto i1
	}
	hf = og
i2:
	wp = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wp, float64(0)) != 0 {
		goto bJ
	}
	Fl = 0
	oh = *(*int32)(unsafe.Add(a, _consts[55]))
	if oh == Fl {
		goto bJ
	}
	oi = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, oi+hf, oi+base.I32_trunc_sat_f64_u(wp), oh)
bJ:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Fm = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(hf)
	*(*int32)(unsafe.Add(a, _consts[56])) = Z
iV:
	uP = 0
	*(*int64)(unsafe.Add(a, uint32(oc)+8)) = uP
	*(*int64)(unsafe.Add(a, uint32(oc))) = uP
	Fn = 0
	Pt = *(*float64)(unsafe.Add(a, _consts[54]))
	Fo = *(*int32)(unsafe.Add(a, _consts[55]))
	Fp = 12
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pt)+Fo))) = uint8(Fp)
	Fq = *(*int32)(unsafe.Add(a, _consts[55]))
	oj = Fq + 1
	*(*int32)(unsafe.Add(a, _consts[55])) = oj
	Pu = *(*float64)(unsafe.Add(a, _consts[59]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(oj)
	e9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e9
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N0
	el = b + 848
	ok = base.I32_trunc_sat_f64_u(Pu)
	Fn2087(m, el, ok, b+592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e9
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N1
	Fn2087(m, el, ok, b+576)
	a = m.M
	Fr = *(*int32)(unsafe.Add(a, _consts[55]))
	ol = Fr + 4
	hg = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Ft = Fn2005(m, aa, 0)
	a = m.M
	ci = Ft
U:
	oo = 2147483647
	if uint32(ci) < uint32(oo) {
		goto i9
	}
	hi = oo
ja:
	wq = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wq, float64(0)) != 0 {
		goto bL
	}
	FB = 0
	op = *(*int32)(unsafe.Add(a, _consts[55]))
	if op == FB {
		goto bL
	}
	oq = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, oq+hi, oq+base.I32_trunc_sat_f64_u(wq), op)
bL:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	FC = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(hi)
	*(*int32)(unsafe.Add(a, _consts[56])) = aa
i3:
	uQ = 0
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = uQ
	*(*int64)(unsafe.Add(a, uint32(el))) = uQ
	FD = 0
	Pv = *(*float64)(unsafe.Add(a, _consts[54]))
	FE = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pv)+FE))) = FD
	FF = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = FF + 4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pw = *(*float64)(unsafe.Add(a, _consts[58]))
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
	FG = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FG)
	uR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = uR
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N2
	Fn2079(m, or, en, b+512)
	a = m.M
je:
	Px = *(*float64)(unsafe.Add(a, _consts[52]))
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
	Es = Fn1992(m, c9)
	a = m.M
	nR = Es
	goto iA
iy:
	c9 = base.F64_convert_i32_s(g3)
	goto iz
iC:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[61]))))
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
	EA = Fn2005(m, eg, 0)
	a = m.M
	ce = EA
	goto Q
iD:
	g5 = ce
	goto iE
bE:
	EG = Fn1992(m, da)
	a = m.M
	nY = EG
	goto iI
iG:
	da = base.F64_convert_i32_s(g7)
	goto iH
iK:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[61]))))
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
	EO = Fn2005(m, eh, 0)
	a = m.M
	cf = EO
	goto R
iL:
	g9 = cf
	goto iM
bG:
	EV = Fn1992(m, db)
	a = m.M
	n7 = EV
	goto iQ
iO:
	db = base.F64_convert_i32_s(ha)
	goto iP
iS:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[61]))))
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
	E3 = Fn2005(m, ej, 0)
	a = m.M
	cg = E3
	goto S
iT:
	hc = cg
	goto iU
bI:
	Fc = Fn1992(m, dc)
	a = m.M
	oe = Fc
	goto iY
iW:
	dc = base.F64_convert_i32_s(hd)
	goto iX
i0:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[61]))))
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
	Fk = Fn2005(m, ek, 0)
	a = m.M
	ch = Fk
	goto T
i1:
	hf = ch
	goto i2
bK:
	Fs = Fn1992(m, dd)
	a = m.M
	om = Fs
	goto i6
i4:
	dd = base.F64_convert_i32_s(hg)
	goto i5
i8:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[61]))))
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
	FA = Fn2005(m, em, 0)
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
	FH = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn660(m, b+832, b+560, b+544, b+528)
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
	FL = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn660(m, b+816, b+496, b+480, b+464)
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
	PA = *(*float64)(unsafe.Add(a, _consts[52]))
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
	Fn917(m, b+848, oM, j)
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
	PX = *(*float64)(unsafe.Add(a, _consts[58]))
	eD = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	u7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u7
	u8 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u7
	qk = base.I32_trunc_sat_f64_u(PX)
	Fn2087(m, b+848, qk, b+224)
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
	PY = *(*float64)(unsafe.Add(a, _consts[52]))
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
	Fn862(m, hW, qE)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, _consts[10]))
	P2 = *(*float64)(unsafe.Add(a, _consts[54]))
	H3 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(H2+base.I32_trunc_sat_f64_u(P2)+H3))) = uint8(HZ)
	u9 = 0
	*(*int64)(unsafe.Add(a, uint32(qC))) = u9
	*(*int64)(unsafe.Add(a, uint32(qC)+8)) = u9
	H4 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = H4 + qE
	m.G0 = hW + qD
	if et == 0 {
		goto jC
	}
	qF = b + 848
	H5 = 0
	H6 = *(*int32)(unsafe.Add(a, _consts[55]))
	H7 = m.G0
	qG = 16
	hX = H7 - qG
	m.G0 = hX
	qH = 4
	Fn862(m, hX, qH)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, _consts[10]))
	P3 = *(*float64)(unsafe.Add(a, _consts[54]))
	H9 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(H8+base.I32_trunc_sat_f64_u(P3)+H9))) = H6 + 8
	va = 0
	*(*int64)(unsafe.Add(a, uint32(qF))) = va
	*(*int64)(unsafe.Add(a, uint32(qF)+8)) = va
	Ia = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Ia + qH
	m.G0 = hX + qG
	qI = b + 848
	Ib = 0
	Ic = m.G0
	qJ = 64
	e = Ic - qJ
	m.G0 = e
	P4 = *(*float64)(unsafe.Add(a, _consts[59]))
	Id = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(Id)
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fd
	Oc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Oc
	hY = e + 48
	qK = base.I32_trunc_sat_f64_u(P4)
	Fn2087(m, hY, qK, e+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fd
	Od = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = Od
	Fn2087(m, hY, qK, e)
	a = m.M
	qL = 4
	Fn862(m, hY, qL)
	a = m.M
	Ie = *(*int32)(unsafe.Add(a, _consts[10]))
	P5 = *(*float64)(unsafe.Add(a, _consts[54]))
	If = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(Ie+base.I32_trunc_sat_f64_u(P5)+If))) = Ib
	vb = 0
	*(*int64)(unsafe.Add(a, uint32(qI))) = vb
	*(*int64)(unsafe.Add(a, uint32(qI)+8)) = vb
	Ig = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Ig + qL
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
		Fn862(m, h2, qU)
		a = m.M
		Iw = *(*int32)(unsafe.Add(a, _consts[10]))
		P9 = *(*float64)(unsafe.Add(a, _consts[54]))
		Ix = *(*int32)(unsafe.Add(a, _consts[55]))
		*(*uint8)(unsafe.Add(a, uint32(Iw+base.I32_trunc_sat_f64_u(P9)+Ix))) = uint8(It)
		ve = 0
		*(*int64)(unsafe.Add(a, uint32(qS))) = ve
		*(*int64)(unsafe.Add(a, uint32(qS)+8)) = ve
		Iy = *(*int32)(unsafe.Add(a, _consts[55]))
		*(*int32)(unsafe.Add(a, _consts[55])) = Iy + qU
		m.G0 = h2 + qT
		qV = b + 848
		qW = eD & 65535
		Iz = 0
		IA = m.G0
		qX = 16
		h3 = IA - qX
		m.G0 = h3
		qY = 2
		Fn862(m, h3, qY)
		a = m.M
		vf = 0
		*(*int64)(unsafe.Add(a, uint32(qV))) = vf
		*(*int64)(unsafe.Add(a, uint32(qV)+8)) = vf
		qZ = *(*int32)(unsafe.Add(a, _consts[55]))
		*(*int32)(unsafe.Add(a, _consts[55])) = qZ + qY
		IB = *(*int32)(unsafe.Add(a, _consts[10]))
		Qa = *(*float64)(unsafe.Add(a, _consts[54]))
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
		Fn862(m, h4, q2)
		a = m.M
		vg = 0
		*(*int64)(unsafe.Add(a, uint32(q0))) = vg
		*(*int64)(unsafe.Add(a, uint32(q0)+8)) = vg
		q3 = *(*int32)(unsafe.Add(a, _consts[55]))
		*(*int32)(unsafe.Add(a, _consts[55])) = q3 + q2
		IF = *(*int32)(unsafe.Add(a, _consts[10]))
		Qb = *(*float64)(unsafe.Add(a, _consts[54]))
		*(*uint16)(unsafe.Add(a, uint32(q3+(IF+base.I32_trunc_sat_f64_u(Qb))))) = uint16(IC)
		m.G0 = h4 + q1
	}
	Fn917(m, b+848, es, j)
	a = m.M
	IG = m.ExcPending
	if IG != 0 {
		goto b
	}
	Fn1194(m, b+848, l)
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
	Fn862(m, hz, pu)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, _consts[10]))
	PM = *(*float64)(unsafe.Add(a, _consts[54]))
	GH = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(GG+base.I32_trunc_sat_f64_u(PM)+GH))) = uint8(GD)
	u1 = 0
	*(*int64)(unsafe.Add(a, uint32(ps))) = u1
	*(*int64)(unsafe.Add(a, uint32(ps)+8)) = u1
	GI = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = GI + pu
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
	Fn862(m, hw, pk)
	a = m.M
	Gn = *(*int32)(unsafe.Add(a, _consts[10]))
	PI = *(*float64)(unsafe.Add(a, _consts[54]))
	Go = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(Gn+base.I32_trunc_sat_f64_u(PI)+Go))) = uint8(Gk)
	uY = 0
	*(*int64)(unsafe.Add(a, uint32(pi))) = uY
	*(*int64)(unsafe.Add(a, uint32(pi)+8)) = uY
	Gp = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Gp + pk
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
	Fn862(m, hr, oY)
	a = m.M
	F3 = *(*int32)(unsafe.Add(a, _consts[10]))
	PD = *(*float64)(unsafe.Add(a, _consts[54]))
	F4 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(F3+base.I32_trunc_sat_f64_u(PD)+F4))) = uint8(F0)
	uT = 0
	*(*int64)(unsafe.Add(a, uint32(oW))) = uT
	*(*int64)(unsafe.Add(a, uint32(oW)+8)) = uT
	F5 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = F5 + oY
	m.G0 = hr + oX
	oZ = b + 848
	F6 = 0
	F7 = m.G0
	o0 = 16
	hs = F7 - o0
	m.G0 = hs
	o1 = 1
	Fn862(m, hs, o1)
	a = m.M
	F8 = *(*int32)(unsafe.Add(a, _consts[10]))
	PE = *(*float64)(unsafe.Add(a, _consts[54]))
	F9 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(F8+base.I32_trunc_sat_f64_u(PE)+F9))) = uint8(j)
	uU = 0
	*(*int64)(unsafe.Add(a, uint32(oZ))) = uU
	*(*int64)(unsafe.Add(a, uint32(oZ)+8)) = uU
	Ga = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Ga + o1
	m.G0 = hs + o0
	o2 = b + 848
	Gb = 0
	Gc = m.G0
	o3 = 16
	ht = Gc - o3
	m.G0 = ht
	o4 = 2
	Fn862(m, ht, o4)
	a = m.M
	uV = 0
	*(*int64)(unsafe.Add(a, uint32(o2))) = uV
	*(*int64)(unsafe.Add(a, uint32(o2)+8)) = uV
	o5 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = o5 + o4
	Gd = *(*int32)(unsafe.Add(a, _consts[10]))
	PF = *(*float64)(unsafe.Add(a, _consts[54]))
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
	Fn862(m, hu, pb)
	a = m.M
	uW = 0
	*(*int64)(unsafe.Add(a, uint32(o9))) = uW
	*(*int64)(unsafe.Add(a, uint32(o9)+8)) = uW
	pc = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = pc + pb
	Gg = *(*int32)(unsafe.Add(a, _consts[10]))
	PG = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(pc+(Gg+base.I32_trunc_sat_f64_u(PG))))) = uint16(o8)
	m.G0 = hu + pa
	pd = b + 848
	Gh = 0
	Gi = m.G0
	pe = 16
	hv = Gi - pe
	m.G0 = hv
	pf = 2
	Fn862(m, hv, pf)
	a = m.M
	uX = 0
	*(*int64)(unsafe.Add(a, uint32(pd))) = uX
	*(*int64)(unsafe.Add(a, uint32(pd)+8)) = uX
	pg = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = pg + pf
	Gj = *(*int32)(unsafe.Add(a, _consts[10]))
	PH = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(pg+(Gj+base.I32_trunc_sat_f64_u(PH))))) = uint16(ev)
	m.G0 = hv + pe
	goto a
cK:
	PC = *(*float64)(unsafe.Add(a, _consts[53]))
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
	PB = *(*float64)(unsafe.Add(a, _consts[53]))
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
	Fn862(m, hy, pr)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, _consts[10]))
	PL = *(*float64)(unsafe.Add(a, _consts[54]))
	GB = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(GA+base.I32_trunc_sat_f64_u(PL)+GB))) = uint8(Gx)
	u0 = 0
	*(*int64)(unsafe.Add(a, uint32(pp))) = u0
	*(*int64)(unsafe.Add(a, uint32(pp)+8)) = u0
	GC = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = GC + pr
	m.G0 = hy + pq
	ew = pl
	goto j
ao:
	GL = Fn1992(m, de)
	a = m.M
	px = GL
	goto cQ
cO:
	de = base.F64_convert_i32_s(hA)
	goto cP
cS:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[61]))))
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
	GT = Fn2005(m, ex, 0)
	a = m.M
	cl = GT
	goto k
cT:
	hC = cl
	goto cU
aq:
	GY = Fn1992(m, df)
	a = m.M
	pF = GY
	goto cY
cW:
	df = base.F64_convert_i32_s(hD)
	goto cX
c0:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[61]))))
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
	G7 = Fn2005(m, ey, 0)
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
	Hd = Fn1992(m, dg)
	a = m.M
	pQ = Hd
	goto c9
c7:
	dg = base.F64_convert_i32_s(hG)
	goto c8
db:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+7)>>3))+uint32(_consts[61]))))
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
	Hl = Fn2005(m, ez, 0)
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
	PS = *(*float64)(unsafe.Add(a, _consts[53]))
	PT = *(*float64)(unsafe.Add(a, _consts[52]))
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
	Hw = *(*int32)(unsafe.Add(a, _consts[55]))
	p3 = Hw + 32
	hN = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Hy = Fn2005(m, af, 0)
	a = m.M
	co = Hy
V:
	p6 = 2147483647
	if uint32(co) < uint32(p6) {
		goto j3
	}
	hP = p6
j4:
	wu = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wu, float64(0)) != 0 {
		goto bS
	}
	HG = 0
	p7 = *(*int32)(unsafe.Add(a, _consts[55]))
	if p7 == HG {
		goto bS
	}
	p8 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, p8+hP, p8+base.I32_trunc_sat_f64_u(wu), p7)
bS:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	HH = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(hP)
	*(*int32)(unsafe.Add(a, _consts[56])) = af
jX:
	u6 = 0
	*(*int64)(unsafe.Add(a, uint32(p2)+8)) = u6
	*(*int64)(unsafe.Add(a, uint32(p2))) = u6
	HI = 0
	PU = *(*float64)(unsafe.Add(a, _consts[54]))
	eB = c + base.I32_trunc_sat_f64_u(PU) + hJ
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(eB)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+16)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB))) = fc
	HJ = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = HJ + 32
	if hL < 1 {
		goto a
	}
	PV = *(*float64)(unsafe.Add(a, _consts[53]))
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
	PW = *(*float64)(unsafe.Add(a, _consts[54]))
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
	wv = *(*float64)(unsafe.Add(a, _consts[53]))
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
	Fn916(m, b+848, hM, hL)
	a = m.M
	goto a
bR:
	Hx = Fn1992(m, dh)
	a = m.M
	p4 = Hx
	goto j0
jY:
	dh = base.F64_convert_i32_s(hN)
	goto jZ
j2:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+7)>>3))+uint32(_consts[61]))))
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
	HF = Fn2005(m, eA, 0)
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
	Qc = *(*float64)(unsafe.Add(a, _consts[58]))
	vh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vh
	vi = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vh
	q4 = base.I32_trunc_sat_f64_u(Qc)
	Fn2087(m, b+848, q4, b+208)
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
	IN = *(*int32)(unsafe.Add(a, _consts[55]))
	q8 = IN + 1
	h6 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	IP = Fn2005(m, ah, 0)
	a = m.M
	cq = IP
X:
	rb = 2147483647
	if uint32(cq) < uint32(rb) {
		goto kr
	}
	h8 = rb
ks:
	wy = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wy, float64(0)) != 0 {
		goto bV
	}
	IX = 0
	rc = *(*int32)(unsafe.Add(a, _consts[55]))
	if rc == IX {
		goto bV
	}
	rd = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rd+h8, rd+base.I32_trunc_sat_f64_u(wy), rc)
bV:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	IY = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(h8)
	*(*int32)(unsafe.Add(a, _consts[56])) = ah
kl:
	vj = 0
	*(*int64)(unsafe.Add(a, uint32(q7)+8)) = vj
	*(*int64)(unsafe.Add(a, uint32(q7))) = vj
	IZ = 0
	Qd = *(*float64)(unsafe.Add(a, _consts[54]))
	I0 = *(*int32)(unsafe.Add(a, _consts[55]))
	I1 = 15
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qd)+I0))) = uint8(I1)
	re = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = re + 1
	rf = b + 848
	rg = re + 3
	h9 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	I3 = Fn2005(m, ai, 0)
	a = m.M
	cr = I3
Y:
	rj = 2147483647
	if uint32(cr) < uint32(rj) {
		goto kz
	}
	ib = rj
kA:
	wz = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wz, float64(0)) != 0 {
		goto bX
	}
	Jb = 0
	rk = *(*int32)(unsafe.Add(a, _consts[55]))
	if rk == Jb {
		goto bX
	}
	rl = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rl+ib, rl+base.I32_trunc_sat_f64_u(wz), rk)
bX:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Jc = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(ib)
	*(*int32)(unsafe.Add(a, _consts[56])) = ai
kt:
	vk = 0
	*(*int64)(unsafe.Add(a, uint32(rf)+8)) = vk
	*(*int64)(unsafe.Add(a, uint32(rf))) = vk
	Jd = 0
	rm = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = rm + 2
	Qe = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(rm+(c+base.I32_trunc_sat_f64_u(Qe))))) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Qf = *(*float64)(unsafe.Add(a, _consts[58]))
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
	Je = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Je)
	vl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vl
	Og = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Og
	Fn2079(m, rn, eL, b+144)
	a = m.M
kE:
	rp = b + 848
	Jh = 0
	Ji = *(*int32)(unsafe.Add(a, _consts[55]))
	rq = Ji + 1
	ic = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Jk = Fn2005(m, aj, 0)
	a = m.M
	cs = Jk
Z:
	rt = 2147483647
	if uint32(cs) < uint32(rt) {
		goto kL
	}
	ie = rt
kM:
	wA = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wA, float64(0)) != 0 {
		goto b0
	}
	Js = 0
	ru = *(*int32)(unsafe.Add(a, _consts[55]))
	if ru == Js {
		goto b0
	}
	rv = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rv+ie, rv+base.I32_trunc_sat_f64_u(wA), ru)
b0:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Jt = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(ie)
	*(*int32)(unsafe.Add(a, _consts[56])) = aj
kF:
	vm = 0
	*(*int64)(unsafe.Add(a, uint32(rp)+8)) = vm
	*(*int64)(unsafe.Add(a, uint32(rp))) = vm
	Ju = 0
	Qg = *(*float64)(unsafe.Add(a, _consts[54]))
	Jv = *(*int32)(unsafe.Add(a, _consts[55]))
	Jw = 16
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qg)+Jv))) = uint8(Jw)
	rw = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = rw + 1
	rx = b + 848
	ry = rw + 3
	ig = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Jy = Fn2005(m, ak, 0)
	a = m.M
	ct = Jy
aa:
	rB = 2147483647
	if uint32(ct) < uint32(rB) {
		goto kT
	}
	ii = rB
kU:
	wB = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wB, float64(0)) != 0 {
		goto b2
	}
	JG = 0
	rC = *(*int32)(unsafe.Add(a, _consts[55]))
	if rC == JG {
		goto b2
	}
	rD = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rD+ii, rD+base.I32_trunc_sat_f64_u(wB), rC)
b2:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	JH = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(ii)
	*(*int32)(unsafe.Add(a, _consts[56])) = ak
kN:
	vn = 0
	*(*int64)(unsafe.Add(a, uint32(rx)+8)) = vn
	*(*int64)(unsafe.Add(a, uint32(rx))) = vn
	JI = 0
	rE = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = rE + 2
	Qh = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(rE+(c+base.I32_trunc_sat_f64_u(Qh))))) = uint16(p)
	rF = b + 848
	JJ = *(*int32)(unsafe.Add(a, _consts[55]))
	rG = JJ + 1
	ij = *(*int32)(unsafe.Add(a, _consts[56]))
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
	JL = Fn2005(m, al, 0)
	a = m.M
	cu = JL
ab:
	rJ = 2147483647
	if uint32(cu) < uint32(rJ) {
		goto k1
	}
	il = rJ
k2:
	wC = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wC, float64(0)) != 0 {
		goto b4
	}
	JT = 0
	rK = *(*int32)(unsafe.Add(a, _consts[55]))
	if rK == JT {
		goto b4
	}
	rL = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rL+il, rL+base.I32_trunc_sat_f64_u(wC), rK)
b4:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	JU = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(il)
	*(*int32)(unsafe.Add(a, _consts[56])) = al
kV:
	vo = 0
	*(*int64)(unsafe.Add(a, uint32(rF)+8)) = vo
	*(*int64)(unsafe.Add(a, uint32(rF))) = vo
	JV = 0
	Qi = *(*float64)(unsafe.Add(a, _consts[54]))
	JW = *(*int32)(unsafe.Add(a, _consts[55]))
	rM = 1
	JX = et ^ rM
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qi)+JW))) = uint8(JX)
	rN = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = rN + rM
	rO = b + 848
	rP = rN + 3
	im = *(*int32)(unsafe.Add(a, _consts[56]))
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
	JZ = Fn2005(m, am, 0)
	a = m.M
	cv = JZ
ac:
	rS = 2147483647
	if uint32(cv) < uint32(rS) {
		goto k9
	}
	io = rS
la:
	wD = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wD, float64(0)) != 0 {
		goto b6
	}
	J7 = 0
	rT = *(*int32)(unsafe.Add(a, _consts[55]))
	if rT == J7 {
		goto b6
	}
	rU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, rU+io, rU+base.I32_trunc_sat_f64_u(wD), rT)
b6:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	J8 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(io)
	*(*int32)(unsafe.Add(a, _consts[56])) = am
k3:
	vp = 0
	*(*int64)(unsafe.Add(a, uint32(rO)+8)) = vp
	*(*int64)(unsafe.Add(a, uint32(rO))) = vp
	J9 = 0
	rV = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = rV + 2
	Qj = *(*float64)(unsafe.Add(a, _consts[54]))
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
	Kb = *(*int32)(unsafe.Add(a, _consts[55]))
	r2 = Kb + 2
	ip = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Kd = Fn2005(m, an, 0)
	a = m.M
	cw = Kd
ad:
	r5 = 2147483647
	if uint32(cw) < uint32(r5) {
		goto lo
	}
	ir = r5
lp:
	wG = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wG, float64(0)) != 0 {
		goto b9
	}
	Kl = 0
	r6 = *(*int32)(unsafe.Add(a, _consts[55]))
	if r6 == Kl {
		goto b9
	}
	r7 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, r7+ir, r7+base.I32_trunc_sat_f64_u(wG), r6)
b9:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Km = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(ir)
	*(*int32)(unsafe.Add(a, _consts[56])) = an
li:
	vq = 0
	*(*int64)(unsafe.Add(a, uint32(r1)+8)) = vq
	*(*int64)(unsafe.Add(a, uint32(r1))) = vq
	Kn = 0
	Qk = *(*float64)(unsafe.Add(a, _consts[54]))
	r8 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qk)+r8))) = uint16(r0)
	r9 = r8 + 2
	*(*int32)(unsafe.Add(a, _consts[55])) = r9
	Ql = *(*float64)(unsafe.Add(a, _consts[59]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(r9)
	fg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fg
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ol
	eR = b + 848
	sa = base.I32_trunc_sat_f64_u(Ql)
	Fn2087(m, eR, sa, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	Om = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Om
	Fn2087(m, eR, sa, b+112)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, _consts[55]))
	sb = Ko + 4
	is = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Kq = Fn2005(m, ao, 0)
	a = m.M
	cx = Kq
ae:
	se = 2147483647
	if uint32(cx) < uint32(se) {
		goto lw
	}
	iu = se
lx:
	wH = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wH, float64(0)) != 0 {
		goto cb
	}
	Ky = 0
	sf = *(*int32)(unsafe.Add(a, _consts[55]))
	if sf == Ky {
		goto cb
	}
	sg = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, sg+iu, sg+base.I32_trunc_sat_f64_u(wH), sf)
cb:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Kz = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(iu)
	*(*int32)(unsafe.Add(a, _consts[56])) = ao
lq:
	vr = 0
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = vr
	*(*int64)(unsafe.Add(a, uint32(eR))) = vr
	KA = 0
	Qm = *(*float64)(unsafe.Add(a, _consts[54]))
	KB = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qm)+KB))) = KA
	KC = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = KC + 4
cc:
	if eE == 0 {
		goto ly
	}
	sG = b + 848
	Le = 0
	Lf = *(*int32)(unsafe.Add(a, _consts[55]))
	sH = Lf + 1
	iC = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Lh = Fn2005(m, ap, 0)
	a = m.M
	cy = Lh
af:
	sK = 2147483647
	if uint32(cy) < uint32(sK) {
		goto lF
	}
	iE = sK
lG:
	wI = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wI, float64(0)) != 0 {
		goto ce
	}
	Lp = 0
	sL = *(*int32)(unsafe.Add(a, _consts[55]))
	if sL == Lp {
		goto ce
	}
	sM = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, sM+iE, sM+base.I32_trunc_sat_f64_u(wI), sL)
ce:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Lq = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(iE)
	*(*int32)(unsafe.Add(a, _consts[56])) = ap
lz:
	vz = 0
	*(*int64)(unsafe.Add(a, uint32(sG)+8)) = vz
	*(*int64)(unsafe.Add(a, uint32(sG))) = vz
	Lr = 0
	Qw = *(*float64)(unsafe.Add(a, _consts[54]))
	Ls = *(*int32)(unsafe.Add(a, _consts[55]))
	Lt = 19
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qw)+Ls))) = uint8(Lt)
	sN = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = sN + 1
	sO = b + 848
	sP = sN + 3
	iF = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Lv = Fn2005(m, aq, 0)
	a = m.M
	cz = Lv
ag:
	sS = 2147483647
	if uint32(cz) < uint32(sS) {
		goto lN
	}
	iH = sS
lO:
	wJ = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wJ, float64(0)) != 0 {
		goto cg
	}
	LD = 0
	sT = *(*int32)(unsafe.Add(a, _consts[55]))
	if sT == LD {
		goto cg
	}
	sU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, sU+iH, sU+base.I32_trunc_sat_f64_u(wJ), sT)
cg:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	LE = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(iH)
	*(*int32)(unsafe.Add(a, _consts[56])) = aq
lH:
	vA = 0
	*(*int64)(unsafe.Add(a, uint32(sO)+8)) = vA
	*(*int64)(unsafe.Add(a, uint32(sO))) = vA
	LF = 0
	sV = *(*int32)(unsafe.Add(a, _consts[55]))
	sW = 2
	*(*int32)(unsafe.Add(a, _consts[55])) = sV + sW
	Qx = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(sV+(c+base.I32_trunc_sat_f64_u(Qx))))) = uint16(eD)
	sX = b + 848
	LG = *(*int32)(unsafe.Add(a, _consts[55]))
	sY = LG + sW
	iI = *(*int32)(unsafe.Add(a, _consts[56]))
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
	LI = Fn2005(m, ar, 0)
	a = m.M
	cA = LI
ah:
	s1 = 2147483647
	if uint32(cA) < uint32(s1) {
		goto lV
	}
	iK = s1
lW:
	wK = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wK, float64(0)) != 0 {
		goto ci
	}
	LQ = 0
	s2 = *(*int32)(unsafe.Add(a, _consts[55]))
	if s2 == LQ {
		goto ci
	}
	s3 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, s3+iK, s3+base.I32_trunc_sat_f64_u(wK), s2)
ci:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	LR = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(iK)
	*(*int32)(unsafe.Add(a, _consts[56])) = ar
lP:
	vB = 0
	*(*int64)(unsafe.Add(a, uint32(sX)+8)) = vB
	*(*int64)(unsafe.Add(a, uint32(sX))) = vB
	LS = 0
	s4 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = s4 + 2
	Qy = *(*float64)(unsafe.Add(a, _consts[54]))
	LT = eE + eD
	*(*uint16)(unsafe.Add(a, uint32(s4+(c+base.I32_trunc_sat_f64_u(Qy))))) = uint16(LT)
ly:
	Fn917(m, b+848, es, j)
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
	LW = *(*int32)(unsafe.Add(a, _consts[55]))
	s6 = LW + 1
	iL = *(*int32)(unsafe.Add(a, _consts[56]))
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
	LY = Fn2005(m, as, 0)
	a = m.M
	cB = LY
ai:
	s9 = 2147483647
	if uint32(cB) < uint32(s9) {
		goto l4
	}
	iN = s9
l5:
	wL = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wL, float64(0)) != 0 {
		goto ck
	}
	Me = 0
	ta = *(*int32)(unsafe.Add(a, _consts[55]))
	if ta == Me {
		goto ck
	}
	tb = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tb+iN, tb+base.I32_trunc_sat_f64_u(wL), ta)
ck:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Mf = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(iN)
	*(*int32)(unsafe.Add(a, _consts[56])) = as
lY:
	vC = 0
	*(*int64)(unsafe.Add(a, uint32(s5)+8)) = vC
	*(*int64)(unsafe.Add(a, uint32(s5))) = vC
	Mg = 0
	Qz = *(*float64)(unsafe.Add(a, _consts[54]))
	Mh = *(*int32)(unsafe.Add(a, _consts[55]))
	Mi = 17
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qz)+Mh))) = uint8(Mi)
	tc = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = tc + 1
	td = b + 848
	te = tc + 3
	iO = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Mk = Fn2005(m, at, 0)
	a = m.M
	cC = Mk
aj:
	th = 2147483647
	if uint32(cC) < uint32(th) {
		goto mc
	}
	iQ = th
md:
	wM = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wM, float64(0)) != 0 {
		goto cm
	}
	Ms = 0
	ti = *(*int32)(unsafe.Add(a, _consts[55]))
	if ti == Ms {
		goto cm
	}
	tj = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tj+iQ, tj+base.I32_trunc_sat_f64_u(wM), ti)
cm:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Mt = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(iQ)
	*(*int32)(unsafe.Add(a, _consts[56])) = at
l6:
	vD = 0
	*(*int64)(unsafe.Add(a, uint32(td)+8)) = vD
	*(*int64)(unsafe.Add(a, uint32(td))) = vD
	Mu = 0
	tk = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = tk + 2
	QA = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(tk+(c+base.I32_trunc_sat_f64_u(QA))))) = uint16(p)
	tl = b + 848
	Mv = *(*int32)(unsafe.Add(a, _consts[55]))
	tm = Mv + 1
	iR = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Mx = Fn2005(m, au, 0)
	a = m.M
	cD = Mx
ak:
	tp = 2147483647
	if uint32(cD) < uint32(tp) {
		goto mk
	}
	iT = tp
ml:
	wN = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wN, float64(0)) != 0 {
		goto co
	}
	MF = 0
	tq = *(*int32)(unsafe.Add(a, _consts[55]))
	if tq == MF {
		goto co
	}
	tr = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tr+iT, tr+base.I32_trunc_sat_f64_u(wN), tq)
co:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	MG = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(iT)
	*(*int32)(unsafe.Add(a, _consts[56])) = au
me:
	vE = 0
	*(*int64)(unsafe.Add(a, uint32(tl)+8)) = vE
	*(*int64)(unsafe.Add(a, uint32(tl))) = vE
	MH = 0
	QB = *(*float64)(unsafe.Add(a, _consts[54]))
	MI = *(*int32)(unsafe.Add(a, _consts[55]))
	MJ = 30
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QB)+MI))) = uint8(MJ)
	ts = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = ts + 1
	tt = b + 848
	tu = ts + 3
	iU = *(*int32)(unsafe.Add(a, _consts[56]))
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
	ML = Fn2005(m, av, 0)
	a = m.M
	cE = ML
al:
	tx = 2147483647
	if uint32(cE) < uint32(tx) {
		goto ms
	}
	iW = tx
mt:
	wO = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wO, float64(0)) != 0 {
		goto cq
	}
	MT = 0
	ty = *(*int32)(unsafe.Add(a, _consts[55]))
	if ty == MT {
		goto cq
	}
	tz = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tz+iW, tz+base.I32_trunc_sat_f64_u(wO), ty)
cq:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	MU = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(iW)
	*(*int32)(unsafe.Add(a, _consts[56])) = av
mm:
	vF = 0
	*(*int64)(unsafe.Add(a, uint32(tt)+8)) = vF
	*(*int64)(unsafe.Add(a, uint32(tt))) = vF
	MV = 0
	tA = *(*int32)(unsafe.Add(a, _consts[55]))
	tB = 2
	*(*int32)(unsafe.Add(a, _consts[55])) = tA + tB
	QC = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(tA+(c+base.I32_trunc_sat_f64_u(QC))))) = uint16(p)
	tC = b + 848
	MW = *(*int32)(unsafe.Add(a, _consts[55]))
	tD = MW + tB
	iX = *(*int32)(unsafe.Add(a, _consts[56]))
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
	MY = Fn2005(m, aw, 0)
	a = m.M
	cF = MY
am:
	tG = 2147483647
	if uint32(cF) < uint32(tG) {
		goto mA
	}
	iZ = tG
mB:
	wP = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wP, float64(0)) != 0 {
		goto cs
	}
	M6 = 0
	tH = *(*int32)(unsafe.Add(a, _consts[55]))
	if tH == M6 {
		goto cs
	}
	tI = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tI+iZ, tI+base.I32_trunc_sat_f64_u(wP), tH)
cs:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	M7 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(iZ)
	*(*int32)(unsafe.Add(a, _consts[56])) = aw
mu:
	vG = 0
	*(*int64)(unsafe.Add(a, uint32(tC)+8)) = vG
	*(*int64)(unsafe.Add(a, uint32(tC))) = vG
	M8 = 0
	QD = *(*float64)(unsafe.Add(a, _consts[54]))
	tJ = *(*int32)(unsafe.Add(a, _consts[55]))
	tK = 65534
	if o < tK {
		goto mC
	}
	tL = tK
mD:
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QD)+tJ))) = uint16(tL)
	M9 = 0
	tM = tJ + 2
	*(*int32)(unsafe.Add(a, _consts[55])) = tM
	QE = *(*float64)(unsafe.Add(a, _consts[59]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(tM)
	fj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fj
	Or = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Or
	e1 = b + 848
	tN = base.I32_trunc_sat_f64_u(QE)
	Fn2087(m, e1, tN, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	Os = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Os
	Fn2087(m, e1, tN, b+80)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, _consts[55]))
	tO = Na + 4
	i0 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Nc = Fn2005(m, ax, 0)
	a = m.M
	cG = Nc
an:
	tR = 2147483647
	if uint32(cG) < uint32(tR) {
		goto mK
	}
	i2 = tR
mL:
	wQ = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(wQ, float64(0)) != 0 {
		goto cu
	}
	Nk = 0
	tS = *(*int32)(unsafe.Add(a, _consts[55]))
	if tS == Nk {
		goto cu
	}
	tT = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, tT+i2, tT+base.I32_trunc_sat_f64_u(wQ), tS)
cu:
	*(*int64)(unsafe.Add(a, _consts[57])) = 195
	Nl = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(i2)
	*(*int32)(unsafe.Add(a, _consts[56])) = ax
mE:
	vH = 0
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = vH
	*(*int64)(unsafe.Add(a, uint32(e1))) = vH
	Nm = 0
	QF = *(*float64)(unsafe.Add(a, _consts[54]))
	Nn = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QF)+Nn))) = Nm
	No = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = No + 4
mM:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	QK = *(*float64)(unsafe.Add(a, _consts[58]))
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
	NE = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(NE)
	vL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vL
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Ov
	Fn2079(m, t6, e3, b+16)
	a = m.M
	goto a
jx:
	IJ = 0
	eI = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = eI + 1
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
	h5 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = h5 + 1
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
	PZ = *(*float64)(unsafe.Add(a, _consts[53]))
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
	HY = Fn918(m, HX)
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
	HW = Fn918(m, hU)
	a = m.M
	qu = HW + qt
	qv = 65535
	if qu < qv {
		goto m4
	}
	hV = qv
m5:
	P1 = *(*float64)(unsafe.Add(a, _consts[52]))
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
	qq = Fn918(m, hS)
	a = m.M
	if qq < hT {
		goto m7
	}
	eH = hT
m8:
	P0 = *(*float64)(unsafe.Add(a, _consts[52]))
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
	HV = Fn1992(m, di)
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
	P6 = *(*float64)(unsafe.Add(a, _consts[59]))
	Ij = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(Ij)
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fe
	Oe = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Oe
	hZ = f + 48
	qO = base.I32_trunc_sat_f64_u(P6)
	Fn2087(m, hZ, qO, f+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fe
	Of = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = Of
	Fn2087(m, hZ, qO, f)
	a = m.M
	qP = 4
	Fn862(m, hZ, qP)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, _consts[10]))
	P7 = *(*float64)(unsafe.Add(a, _consts[54]))
	Il = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(Ik+base.I32_trunc_sat_f64_u(P7)+Il))) = Ih
	vc = 0
	*(*int64)(unsafe.Add(a, uint32(qM))) = vc
	*(*int64)(unsafe.Add(a, uint32(qM)+8)) = vc
	Im = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Im + qP
	m.G0 = f + qN
	qQ = b + 848
	In = 0
	Io = *(*int32)(unsafe.Add(a, _consts[55]))
	h0 = 4
	Ip = m.G0
	qR = 16
	h1 = Ip - qR
	m.G0 = h1
	Fn862(m, h1, h0)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, _consts[10]))
	P8 = *(*float64)(unsafe.Add(a, _consts[54]))
	Ir = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(Iq+base.I32_trunc_sat_f64_u(P8)+Ir))) = Io + h0
	vd = 0
	*(*int64)(unsafe.Add(a, uint32(qQ))) = vd
	*(*int64)(unsafe.Add(a, uint32(qQ)+8)) = vd
	Is = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Is + h0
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
	Fn1194(m, b+784, ag)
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
	Fn862(m, iv, sj)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, _consts[10]))
	Qn = *(*float64)(unsafe.Add(a, _consts[54]))
	KI = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(KH+base.I32_trunc_sat_f64_u(Qn)+KI))) = uint8(KE)
	vs = 0
	*(*int64)(unsafe.Add(a, uint32(sh))) = vs
	*(*int64)(unsafe.Add(a, uint32(sh)+8)) = vs
	KJ = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = KJ + sj
	m.G0 = iv + si
	sk = b + 848
	KK = 0
	KL = m.G0
	sl = 16
	iw = KL - sl
	m.G0 = iw
	sm = 2
	Fn862(m, iw, sm)
	a = m.M
	vt = 0
	*(*int64)(unsafe.Add(a, uint32(sk))) = vt
	*(*int64)(unsafe.Add(a, uint32(sk)+8)) = vt
	sn = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = sn + sm
	KM = *(*int32)(unsafe.Add(a, _consts[10]))
	Qo = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(sn+(KM+base.I32_trunc_sat_f64_u(Qo))))) = uint16(p)
	m.G0 = iw + sl
	so = b + 848
	KN = 0
	KO = *(*int32)(unsafe.Add(a, _consts[55]))
	KP = m.G0
	sp = 16
	ix = KP - sp
	m.G0 = ix
	sq = 4
	Fn862(m, ix, sq)
	a = m.M
	KQ = *(*int32)(unsafe.Add(a, _consts[10]))
	Qp = *(*float64)(unsafe.Add(a, _consts[54]))
	KR = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(KQ+base.I32_trunc_sat_f64_u(Qp)+KR))) = KO + 8
	vu = 0
	*(*int64)(unsafe.Add(a, uint32(so))) = vu
	*(*int64)(unsafe.Add(a, uint32(so)+8)) = vu
	KS = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = KS + sq
	m.G0 = ix + sp
	sr = b + 848
	KT = 0
	KU = m.G0
	ss = 64
	g = KU - ss
	m.G0 = g
	Qq = *(*float64)(unsafe.Add(a, _consts[59]))
	KV = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(KV)
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fh
	On = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = On
	iy = g + 48
	st = base.I32_trunc_sat_f64_u(Qq)
	Fn2087(m, iy, st, g+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fh
	Oo = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = Oo
	Fn2087(m, iy, st, g)
	a = m.M
	su = 4
	Fn862(m, iy, su)
	a = m.M
	KW = *(*int32)(unsafe.Add(a, _consts[10]))
	Qr = *(*float64)(unsafe.Add(a, _consts[54]))
	KX = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(KW+base.I32_trunc_sat_f64_u(Qr)+KX))) = KT
	vv = 0
	*(*int64)(unsafe.Add(a, uint32(sr))) = vv
	*(*int64)(unsafe.Add(a, uint32(sr)+8)) = vv
	KY = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = KY + su
	m.G0 = g + ss
	goto cc
bU:
	IO = Fn1992(m, dk)
	a = m.M
	q9 = IO
	goto ko
km:
	dk = base.F64_convert_i32_s(h6)
	goto kn
kq:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah+7)>>3))+uint32(_consts[61]))))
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
	IW = Fn2005(m, eJ, 0)
	a = m.M
	cq = IW
	goto X
kr:
	h8 = cq
	goto ks
bW:
	I2 = Fn1992(m, dl)
	a = m.M
	rh = I2
	goto kw
ku:
	dl = base.F64_convert_i32_s(h9)
	goto kv
ky:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[61]))))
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
	Ja = Fn2005(m, eK, 0)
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
	Jf = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn660(m, b+832, b+192, b+176, b+160)
	a = m.M
	Jg = m.ExcPending
	if Jg != 0 {
		goto b
	}
	goto kE
bZ:
	Jj = Fn1992(m, dm)
	a = m.M
	rr = Jj
	goto kI
kG:
	dm = base.F64_convert_i32_s(ic)
	goto kH
kK:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+7)>>3))+uint32(_consts[61]))))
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
	Jr = Fn2005(m, eM, 0)
	a = m.M
	cs = Jr
	goto Z
kL:
	ie = cs
	goto kM
b1:
	Jx = Fn1992(m, dn)
	a = m.M
	rz = Jx
	goto kQ
kO:
	dn = base.F64_convert_i32_s(ig)
	goto kP
kS:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+7)>>3))+uint32(_consts[61]))))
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
	JF = Fn2005(m, eN, 0)
	a = m.M
	ct = JF
	goto aa
kT:
	ii = ct
	goto kU
b3:
	JK = Fn1992(m, do)
	a = m.M
	rH = JK
	goto kY
kW:
	do = base.F64_convert_i32_s(ij)
	goto kX
k0:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+7)>>3))+uint32(_consts[61]))))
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
	JS = Fn2005(m, eO, 0)
	a = m.M
	cu = JS
	goto ab
k1:
	il = cu
	goto k2
b5:
	JY = Fn1992(m, dp)
	a = m.M
	rQ = JY
	goto k6
k4:
	dp = base.F64_convert_i32_s(im)
	goto k5
k8:
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am+7)>>3))+uint32(_consts[61]))))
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
	J6 = Fn2005(m, eP, 0)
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
	Kc = Fn1992(m, dq)
	a = m.M
	r3 = Kc
	goto ll
lj:
	dq = base.F64_convert_i32_s(ip)
	goto lk
ln:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+7)>>3))+uint32(_consts[61]))))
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
	Kk = Fn2005(m, eQ, 0)
	a = m.M
	cw = Kk
	goto ad
lo:
	ir = cw
	goto lp
ca:
	Kp = Fn1992(m, dr)
	a = m.M
	sc = Kp
	goto lt
lr:
	dr = base.F64_convert_i32_s(is)
	goto ls
lv:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao+7)>>3))+uint32(_consts[61]))))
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
	Kx = Fn2005(m, eS, 0)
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
	Fn862(m, iz, sx)
	a = m.M
	K2 = *(*int32)(unsafe.Add(a, _consts[10]))
	Qs = *(*float64)(unsafe.Add(a, _consts[54]))
	K3 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(K2+base.I32_trunc_sat_f64_u(Qs)+K3))) = uint8(KZ)
	vw = 0
	*(*int64)(unsafe.Add(a, uint32(sv))) = vw
	*(*int64)(unsafe.Add(a, uint32(sv)+8)) = vw
	K4 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = K4 + sx
	m.G0 = iz + sw
	sy = b + 848
	K5 = 0
	K6 = m.G0
	sz = 16
	iA = K6 - sz
	m.G0 = iA
	sA = 2
	Fn862(m, iA, sA)
	a = m.M
	vx = 0
	*(*int64)(unsafe.Add(a, uint32(sy))) = vx
	*(*int64)(unsafe.Add(a, uint32(sy)+8)) = vx
	sB = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = sB + sA
	K7 = *(*int32)(unsafe.Add(a, _consts[10]))
	Qt = *(*float64)(unsafe.Add(a, _consts[54]))
	*(*uint16)(unsafe.Add(a, uint32(sB+(K7+base.I32_trunc_sat_f64_u(Qt))))) = uint16(p)
	m.G0 = iA + sz
	sC = b + 848
	K8 = 0
	K9 = m.G0
	sD = 64
	h = K9 - sD
	m.G0 = h
	Qu = *(*float64)(unsafe.Add(a, _consts[59]))
	La = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(La)
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fi
	Op = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Op
	iB = h + 48
	sE = base.I32_trunc_sat_f64_u(Qu)
	Fn2087(m, iB, sE, h+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fi
	Oq = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = Oq
	Fn2087(m, iB, sE, h)
	a = m.M
	sF = 4
	Fn862(m, iB, sF)
	a = m.M
	Lb = *(*int32)(unsafe.Add(a, _consts[10]))
	Qv = *(*float64)(unsafe.Add(a, _consts[54]))
	Lc = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(Lb+base.I32_trunc_sat_f64_u(Qv)+Lc))) = K8
	vy = 0
	*(*int64)(unsafe.Add(a, uint32(sC))) = vy
	*(*int64)(unsafe.Add(a, uint32(sC)+8)) = vy
	Ld = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Ld + sF
	m.G0 = h + sD
	goto cc
cd:
	Lg = Fn1992(m, ds)
	a = m.M
	sI = Lg
	goto lC
lA:
	ds = base.F64_convert_i32_s(iC)
	goto lB
lE:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+7)>>3))+uint32(_consts[61]))))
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
	Lo = Fn2005(m, eT, 0)
	a = m.M
	cy = Lo
	goto af
lF:
	iE = cy
	goto lG
cf:
	Lu = Fn1992(m, dt)
	a = m.M
	sQ = Lu
	goto lK
lI:
	dt = base.F64_convert_i32_s(iF)
	goto lJ
lM:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq+7)>>3))+uint32(_consts[61]))))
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
	LC = Fn2005(m, eU, 0)
	a = m.M
	cz = LC
	goto ag
lN:
	iH = cz
	goto lO
ch:
	LH = Fn1992(m, du)
	a = m.M
	sZ = LH
	goto lS
lQ:
	du = base.F64_convert_i32_s(iI)
	goto lR
lU:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+7)>>3))+uint32(_consts[61]))))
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
	LP = Fn2005(m, eV, 0)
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
	Fn862(m, i3, tW)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, _consts[10]))
	QG = *(*float64)(unsafe.Add(a, _consts[54]))
	Nt = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*uint8)(unsafe.Add(a, uint32(Ns+base.I32_trunc_sat_f64_u(QG)+Nt))) = uint8(Np)
	vI = 0
	*(*int64)(unsafe.Add(a, uint32(tU))) = vI
	*(*int64)(unsafe.Add(a, uint32(tU)+8)) = vI
	Nu = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = Nu + tW
	m.G0 = i3 + tV
	tX = b + 848
	Nv = 0
	Nw = m.G0
	tY = 16
	i4 = Nw - tY
	m.G0 = i4
	tZ = 2
	Fn862(m, i4, tZ)
	a = m.M
	vJ = 0
	*(*int64)(unsafe.Add(a, uint32(tX))) = vJ
	*(*int64)(unsafe.Add(a, uint32(tX)+8)) = vJ
	t0 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = t0 + tZ
	Nx = *(*int32)(unsafe.Add(a, _consts[10]))
	QH = *(*float64)(unsafe.Add(a, _consts[54]))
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
	QI = *(*float64)(unsafe.Add(a, _consts[59]))
	NA = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(NA)
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fk
	Ot = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Ot
	i5 = i + 48
	t4 = base.I32_trunc_sat_f64_u(QI)
	Fn2087(m, i5, t4, i+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(t2)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fk
	Ou = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = Ou
	Fn2087(m, i5, t4, i)
	a = m.M
	t5 = 4
	Fn862(m, i5, t5)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, _consts[10]))
	QJ = *(*float64)(unsafe.Add(a, _consts[54]))
	NC = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(NB+base.I32_trunc_sat_f64_u(QJ)+NC))) = Ny
	vK = 0
	*(*int64)(unsafe.Add(a, uint32(t1))) = vK
	*(*int64)(unsafe.Add(a, uint32(t1)+8)) = vK
	ND = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = ND + t5
	m.G0 = i + t3
	goto mM
cj:
	LX = Fn1992(m, dv)
	a = m.M
	s7 = LX
	goto l1
lZ:
	dv = base.F64_convert_i32_s(iL)
	goto l0
l3:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[61]))))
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
	Md = Fn2005(m, eW, 0)
	a = m.M
	cB = Md
	goto ai
l4:
	iN = cB
	goto l5
cl:
	Mj = Fn1992(m, dw)
	a = m.M
	tf = Mj
	goto l9
l7:
	dw = base.F64_convert_i32_s(iO)
	goto l8
mb:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[61]))))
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
	Mr = Fn2005(m, eX, 0)
	a = m.M
	cC = Mr
	goto aj
mc:
	iQ = cC
	goto md
cn:
	Mw = Fn1992(m, dx)
	a = m.M
	tn = Mw
	goto mh
mf:
	dx = base.F64_convert_i32_s(iR)
	goto mg
mj:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[61]))))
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
	ME = Fn2005(m, eY, 0)
	a = m.M
	cD = ME
	goto ak
mk:
	iT = cD
	goto ml
cp:
	MK = Fn1992(m, dy)
	a = m.M
	tv = MK
	goto mp
mn:
	dy = base.F64_convert_i32_s(iU)
	goto mo
mr:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[61]))))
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
	MS = Fn2005(m, eZ, 0)
	a = m.M
	cE = MS
	goto al
ms:
	iW = cE
	goto mt
cr:
	MX = Fn1992(m, dz)
	a = m.M
	tE = MX
	goto mx
mv:
	dz = base.F64_convert_i32_s(iX)
	goto mw
mz:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[61]))))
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
	M5 = Fn2005(m, e0, 0)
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
	Nb = Fn1992(m, dA)
	a = m.M
	tP = Nb
	goto mH
mF:
	dA = base.F64_convert_i32_s(i0)
	goto mG
mJ:
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[61]))))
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
	Nj = Fn2005(m, e2, 0)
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
	NF = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn660(m, b+832, b+64, b+48, b+32)
	a = m.M
	NG = m.ExcPending
	if NG != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn931(m *base.Module) int32 {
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
	*(*int64)(unsafe.Add(a, _consts[63])) = 1
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[65]))
	Q = *(*int32)(unsafe.Add(a, _consts[66]))
	if Q <= f {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto w
	}
	bK = 0
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	bl = *(*float64)(unsafe.Add(a, _consts[68]))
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
	dw = Fn930(m)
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
	Fn903(m, b, b+112)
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
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	bm = *(*float64)(unsafe.Add(a, _consts[68]))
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
	*(*int32)(unsafe.Add(a, _consts[65])) = B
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
	*(*int32)(unsafe.Add(a, _consts[65])) = f + 3
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[13]))))
	aa = aG * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	if uint32(cx) <= uint32(C) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14]))) = C + aH
	cy = *(*int32)(unsafe.Add(a, _consts[16]))
	cz = 72
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(C)>>4)))) = uint8(cz)
	D = C
F:
	cB = 0
	aI = *(*int32)(unsafe.Add(a, _consts[10]))
	E = aI + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aJ = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	base.MemoryFill(m, aI+aJ, int32(0), int32(32))
	cC = 0
	aK = *(*int32)(unsafe.Add(a, _consts[65]))
	cD = *(*int32)(unsafe.Add(a, _consts[66]))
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
	dC = *(*float64)(unsafe.Add(a, _consts[68]))
	aM = c + base.I32_trunc_sat_f64_u(dC)
	dD = *(*float64)(unsafe.Add(a, _consts[67]))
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
	*(*int32)(unsafe.Add(a, _consts[65])) = G + aN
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
	cO = *(*int32)(unsafe.Add(a, _consts[69]))
	aX = (cO + 1) << 3
	ac = *(*int32)(unsafe.Add(a, _consts[70]))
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
	cQ = Fn2005(m, i, 0)
	a = m.M
	t = cQ
f:
	a0 = 2147483647
	if uint32(t) < uint32(a0) {
		goto W
	}
	ae = a0
X:
	br = *(*float64)(unsafe.Add(a, _consts[53]))
	if base.F64_eq(br, float64(0)) != 0 {
		goto n
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[69]))
	a1 = cZ << 3
	if a1 == cY {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, a2+ae, a2+base.I32_trunc_sat_f64_u(br), a1)
n:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	c0 = 0
	*(*float64)(unsafe.Add(a, _consts[53])) = base.F64_convert_i32_u(ae)
	*(*int32)(unsafe.Add(a, _consts[70])) = i
Q:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(aW))) = bx
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[69]))
	dG = *(*float64)(unsafe.Add(a, _consts[53]))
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
	c4 = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = c4 + 1
o:
	if ab != 125 {
		goto aa
	}
	o = -2
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[65])) = f + 1
	bO = Fn932(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, _consts[52]))
	R = c + bO*24 + base.I32_trunc_sat_f64_u(dz)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bQ != 3 {
		goto ab
	}
	al = b + 208
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[69]))
	am = (bS + 1) << 3
	S = *(*int32)(unsafe.Add(a, _consts[70]))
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
	bU = Fn2005(m, g, 0)
	a = m.M
	r = bU
g:
	ap = 2147483647
	if uint32(r) < uint32(ap) {
		goto ai
	}
	U = ap
aj:
	bo = *(*float64)(unsafe.Add(a, _consts[53]))
	if base.F64_eq(bo, float64(0)) != 0 {
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[69]))
	aq = b3 << 3
	if aq == b2 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ar+U, ar+base.I32_trunc_sat_f64_u(bo), aq)
q:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	b4 = 0
	*(*float64)(unsafe.Add(a, _consts[53])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[70])) = g
ac:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(al))) = bv
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[69]))
	dA = *(*float64)(unsafe.Add(a, _consts[53]))
	as = b6<<3 + base.I32_trunc_sat_f64_u(dA)
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto ak
	}
	au = at
al:
	*(*int64)(unsafe.Add(a, uint32(c+au))) = 4785070309113856
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = b8 + 1
	o = -2
	goto b
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	av = b + 208
	V = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[69]))
	aw = (cb + V) << 3
	W = *(*int32)(unsafe.Add(a, _consts[70]))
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
	cd = Fn2005(m, h, 0)
	a = m.M
	s = cd
h:
	az = 2147483647
	if uint32(s) < uint32(az) {
		goto as
	}
	Y = az
at:
	bp = *(*float64)(unsafe.Add(a, _consts[53]))
	if base.F64_eq(bp, float64(0)) != 0 {
		goto s
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[69]))
	aA = cm << 3
	if aA == cl {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, aB+Y, aB+base.I32_trunc_sat_f64_u(bp), aA)
s:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	cn = 0
	*(*float64)(unsafe.Add(a, _consts[53])) = base.F64_convert_i32_u(Y)
	*(*int32)(unsafe.Add(a, _consts[70])) = h
am:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(av))) = bw
	aC = V << 3
	if aC == 0 {
		goto au
	}
	co = 0
	dB = *(*float64)(unsafe.Add(a, _consts[53]))
	aD = c + base.I32_trunc_sat_f64_u(dB)
	cp = *(*int32)(unsafe.Add(a, _consts[69]))
	aE = 3
	base.MemoryCopy(m, aD+cp<<(uint(aE)%32), aD+b9<<(uint(aE)%32), aC)
au:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = cr + V
	o = -2
	goto b
a:
	return 0
p:
	bT = Fn1992(m, u)
	a = m.M
	an = bT
	goto af
ad:
	u = base.F64_convert_i32_s(S)
	goto ae
ah:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[61]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[13]))))
	T = ao * 12
	j = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	if uint32(bV) <= uint32(j) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14]))) = j + x
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[16]))
	bY = 254
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(j)>>4)))) = uint8(bY)
	if x == bW {
		r = j
		goto g
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, b0+j, bZ, x)
	r = j
	goto g
av:
	b1 = Fn2005(m, x, 0)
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
	cc = Fn1992(m, v)
	a = m.M
	ax = cc
	goto ap
an:
	v = base.F64_convert_i32_s(W)
	goto ao
ar:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[61]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[13]))))
	X = ay * 12
	k = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	if uint32(ce) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14]))) = k + y
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[16]))
	ch = 254
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(k)>>4)))) = uint8(ch)
	if y == cf {
		s = k
		goto h
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, cj+k, ci, y)
	s = k
	goto h
aw:
	ck = Fn2005(m, y, 0)
	a = m.M
	s = ck
	goto h
as:
	Y = s
	goto at
j:
	*(*int32)(unsafe.Add(a, _consts[65])) = z
	dq = Fn1110(m, bk)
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
	cA = Fn2005(m, aH, 72)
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
	Fn903(m, b, b)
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
	dl = Fn930(m)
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
	Fn2087(m, b+208, F, b+96)
	a = m.M
	dn = 0
	bj = *(*int32)(unsafe.Add(a, _consts[65]))
	do = *(*int32)(unsafe.Add(a, _consts[66]))
	if bj < do {
		G = bj
		goto H
	}
	goto ay
L:
	c5 = 0
	by = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	c6 = 8
	bz = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	dH = *(*float64)(unsafe.Add(a, _consts[64]))
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	a7 = Fn2108(m, b+80, b+64)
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
	Fn1202(m, b+128, b+48, b+32)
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
	bs = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_ne(bs, float64(0)) != 0 {
		bu = bs
		goto aA
	}
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[13]))))
	af = ba * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	if uint32(c9) <= uint32(I) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14]))) = I + bb
	da = *(*int32)(unsafe.Add(a, _consts[16]))
	db = 72
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(I)>>4)))) = uint8(db)
	J = I
aC:
	dd = 0
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	K = bc + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	bd = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	base.MemoryFill(m, bc+bd, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[63])) = 72
	bt = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[64])) = bt
	bu = bt
aA:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	Fn2087(m, b+208, base.I32_trunc_sat_f64_u(bu), b+16)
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
	cP = Fn1992(m, w)
	a = m.M
	aY = cP
	goto T
R:
	w = base.F64_convert_i32_s(ac)
	goto S
V:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[61]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[13]))))
	ad = aZ * 12
	n = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	if uint32(cR) <= uint32(n) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14]))) = n + H
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[16]))
	cU = 254
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(n)>>4)))) = uint8(cU)
	if H == cS {
		t = n
		goto f
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, cW+n, cV, H)
	t = n
	goto f
aL:
	cX = Fn2005(m, H, 0)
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
	dc = Fn2005(m, bb, 72)
	a = m.M
	J = dc
	goto aC
aa:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[13]))))
	ag = be * 12
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	if uint32(de) <= uint32(L) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14]))) = L + bf
	df = *(*int32)(unsafe.Add(a, _consts[16]))
	dg = 72
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(L)>>4)))) = uint8(dg)
	N = L
aN:
	di = 0
	bg = *(*int32)(unsafe.Add(a, _consts[10]))
	O = bg + N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	bh = N + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, bg+bh, int32(0), int32(32))
	dj = 0
	bi = *(*int32)(unsafe.Add(a, _consts[65]))
	dk = *(*int32)(unsafe.Add(a, _consts[66]))
	if bi < dk {
		aL = bi
		F = N
		goto G
	}
	goto e
aM:
	dh = Fn2005(m, bf, 72)
	a = m.M
	N = dh
	goto aN
ax:
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = dt + -1
	du = Fn929(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	o = du
	goto b
}
func Fn932(m *base.Module) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	bZ = *(*int32)(unsafe.Add(a, _consts[66]))
	if r < bZ {
		goto M
	}
	s = r
	aJ = 0
n:
	c = *(*int32)(unsafe.Add(a, _consts[69]))
	if bZ <= s {
		goto o
	}
	ju = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(ju, float64(0)) != 0 {
		goto N
	}
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[10]))
	jv = *(*float64)(unsafe.Add(a, _consts[68]))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gT+base.I32_trunc_sat_f64_u(jv)+s<<1)+4)))
	b3 = gU
O:
	if b3 != 93 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[63])) = 1
	b4 = 0
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = s + 1
	ke = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kf
	S = Fn908(m, c, b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[72]))
	if b5&2 == b4 {
		T = S
		goto p
	}
	if S < 1 {
		T = S
		goto p
	}
	gY = Fn907(m, c, S, base.B2i32(b5&144 == 0))
	a = m.M
	T = gY
p:
	jx = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(jx, float64(0)) != 0 {
		goto P
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[10]))
	aL = T
	aM = gZ
Q:
	if aL != 1 {
		goto c
	}
	jz = *(*float64)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	g4 = Fn871(m, 3, g3)
	a = m.M
	ce = g4
R:
	gf = ce
S:
	m.G0 = b + 496
	return gf
M:
	jr = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(jr, float64(0)) != 0 {
		goto T
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[10]))
	js = *(*float64)(unsafe.Add(a, _consts[68]))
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
	*(*int32)(unsafe.Add(a, _consts[65])) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	s = b2
	aJ = b1
	goto n
T:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[10]))
	jt = *(*float64)(unsafe.Add(a, _consts[68]))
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
	Fn903(m, b, b+96)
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
	Fn903(m, b, b+48)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	F = Fn933(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kg
	g7 = 0
	kh = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kh
	f = *(*int32)(unsafe.Add(a, _consts[65]))
	h = *(*int32)(unsafe.Add(a, _consts[66]))
	g8 = base.B2i32(h <= f)
	if h <= f {
		U = -1
		goto r
	}
	jB = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(jB, float64(0)) != 0 {
		goto V
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[10]))
	jC = *(*float64)(unsafe.Add(a, _consts[68]))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(ha+base.I32_trunc_sat_f64_u(jC)+f<<1)+4)))
	U = hb
r:
	aN = f + 1
	if h <= aN {
		goto e
	}
	jE = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(jE, float64(0)) != 0 {
		goto W
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[10]))
	jF = *(*float64)(unsafe.Add(a, _consts[68]))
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
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	k = f
	n = F
	t = h
Y:
	hl = 0
	jH = *(*float64)(unsafe.Add(a, _consts[68]))
	u = V + base.I32_trunc_sat_f64_u(jH)
	jI = *(*float64)(unsafe.Add(a, _consts[67]))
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
	*(*int32)(unsafe.Add(a, _consts[65])) = W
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
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	jJ = *(*float64)(unsafe.Add(a, _consts[53]))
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
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	jK = *(*float64)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = aY
	cO = aY - c
	g = *(*int32)(unsafe.Add(a, _consts[69]))
	aZ = Fn931(m)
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
	hz = *(*int32)(unsafe.Add(a, _consts[69]))
	cQ = (hz + 1) << 3
	a0 = *(*int32)(unsafe.Add(a, _consts[70]))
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
	hB = Fn2005(m, o, 0)
	a = m.M
	H = hB
f:
	cT = 2147483647
	if uint32(H) < uint32(cT) {
		goto aB
	}
	a2 = cT
aC:
	gg = *(*float64)(unsafe.Add(a, _consts[53]))
	if base.F64_eq(gg, float64(0)) != 0 {
		goto x
	}
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[69]))
	cU = hK << 3
	if cU == hJ {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, cV+a2, cV+base.I32_trunc_sat_f64_u(gg), cU)
x:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	hL = 0
	*(*float64)(unsafe.Add(a, _consts[53])) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, _consts[70])) = o
av:
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(cP))) = gp
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[69]))
	jL = *(*float64)(unsafe.Add(a, _consts[53]))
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
	hP = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = hP + 1
au:
	ki = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ki
	kj = *(*int64)(unsafe.Add(a, _consts[63]))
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
	c0 = Fn2108(m, b+176, b+160)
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
	hS = *(*int32)(unsafe.Add(a, _consts[69]))
	a3 = hS - g
	c3 = a3 + g
	if a3 < 2 {
		goto aI
	}
	hT = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	jN = *(*float64)(unsafe.Add(a, _consts[53]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	jO = *(*float64)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = bb
	dz = bb - g
	J = *(*int32)(unsafe.Add(a, _consts[69]))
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
	jP = *(*float64)(unsafe.Add(a, _consts[53]))
	dB = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn873(m, bc, 1)
	a = m.M
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[69]))
	gh = *(*float64)(unsafe.Add(a, _consts[53]))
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
	h3 = *(*int32)(unsafe.Add(a, _consts[69]))
	dN = h3 + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = dN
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
	jQ = *(*float64)(unsafe.Add(a, _consts[53]))
	dR = V + base.I32_trunc_sat_f64_u(jQ)
	base.MemoryCopy(m, dR+c<<3, dR+J<<3, dQ)
a3:
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = ak + c
	bh = *(*int32)(unsafe.Add(a, _consts[65]))
	bi = *(*int32)(unsafe.Add(a, _consts[66]))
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
	j6 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(j6, float64(0)) != 0 {
		goto a4
	}
	ja = 0
	fY = *(*int32)(unsafe.Add(a, _consts[10]))
	j7 = *(*float64)(unsafe.Add(a, _consts[68]))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(j7)+e<<1)+4)))
	f0 = jb
	f1 = fY
a5:
	if f0 != 93 {
		goto q
	}
	je = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = e + 1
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
	f2 = Fn2108(m, b+80, b+64)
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
	aH = Fn908(m, c, i)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, _consts[72]))
	if f5&2 == jg {
		aI = aH
		goto C
	}
	if aH < 1 {
		aI = aH
		goto C
	}
	jh = Fn907(m, c, aH, base.B2i32(f5&144 == 0))
	a = m.M
	aI = jh
C:
	ka = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(ka, float64(0)) != 0 {
		goto a7
	}
	ji = *(*int32)(unsafe.Add(a, _consts[10]))
	bT = aI
	bU = ji
a8:
	if bT != 1 {
		goto i
	}
	kc = *(*float64)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	jn = Fn871(m, 3, jm)
	a = m.M
	ge = jn
a9:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, _consts[63])) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, _consts[64])) = kX
	gf = ge
	goto S
N:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[10]))
	jw = *(*float64)(unsafe.Add(a, _consts[68]))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+base.I32_trunc_sat_f64_u(jw)+s)+4)))
	b3 = gX
	goto O
P:
	g0 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[10]))
	b7 = Fn908(m, c, T)
	a = m.M
	aK = Fn910(m, c, b7, 1114111)
	a = m.M
	b8 = aK << 3
	if b8 == g0 {
		goto ba
	}
	jy = *(*float64)(unsafe.Add(a, _consts[53]))
	b9 = b6 + base.I32_trunc_sat_f64_u(jy)
	ca = 3
	base.MemoryCopy(m, b9+c<<(uint(ca)%32), b9+(b7+c)<<(uint(ca)%32), b8)
ba:
	*(*int32)(unsafe.Add(a, _consts[69])) = aK + c
	aL = aK
	aM = b6
	goto Q
c:
	g5 = 0
	cc = Fn871(m, 2, g5)
	a = m.M
	jA = *(*float64)(unsafe.Add(a, _consts[52]))
	cd = aM + cc*24 + base.I32_trunc_sat_f64_u(jA)
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = c
	ce = cc
	goto R
a:
	return 0
V:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[10]))
	jD = *(*float64)(unsafe.Add(a, _consts[68]))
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
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	l = f
	p = F
	K = h
bc:
	ig = 0
	jU = *(*float64)(unsafe.Add(a, _consts[68]))
	an = am + base.I32_trunc_sat_f64_u(jU)
	jV = *(*float64)(unsafe.Add(a, _consts[67]))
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
	*(*int32)(unsafe.Add(a, _consts[65])) = l + d4
	d5 = p + c
	if p < d4 {
		goto bh
	}
	il = 0
	bl = *(*int32)(unsafe.Add(a, _consts[10]))
	jW = *(*float64)(unsafe.Add(a, _consts[53]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	jX = *(*float64)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = bs
	eB = bs - c
	d = *(*int32)(unsafe.Add(a, _consts[69]))
	bt = Fn931(m)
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
	is = *(*int32)(unsafe.Add(a, _consts[69]))
	eD = (is + 1) << 3
	bu = *(*int32)(unsafe.Add(a, _consts[70]))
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
	iu = Fn2005(m, q, 0)
	a = m.M
	N = iu
j:
	eG = 2147483647
	if uint32(N) < uint32(eG) {
		goto bB
	}
	bw = eG
bC:
	gj = *(*float64)(unsafe.Add(a, _consts[53]))
	if base.F64_eq(gj, float64(0)) != 0 {
		goto H
	}
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[69]))
	eH = iD << 3
	if eH == iC {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, eI+bw, eI+base.I32_trunc_sat_f64_u(gj), eH)
H:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	iE = 0
	*(*float64)(unsafe.Add(a, _consts[53])) = base.F64_convert_i32_u(bw)
	*(*int32)(unsafe.Add(a, _consts[70])) = q
bv:
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = gA
	*(*int64)(unsafe.Add(a, uint32(eC))) = gA
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[69]))
	jY = *(*float64)(unsafe.Add(a, _consts[53]))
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
	iI = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = iI + 1
bu:
	kG = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kG
	kH = *(*int64)(unsafe.Add(a, _consts[63]))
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
	eN = Fn2108(m, b+256, b+240)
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
	iL = *(*int32)(unsafe.Add(a, _consts[69]))
	bx = iL - d
	eQ = bx + d
	if bx < 2 {
		goto bI
	}
	iM = 0
	by = *(*int32)(unsafe.Add(a, _consts[10]))
	j0 = *(*float64)(unsafe.Add(a, _consts[53]))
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
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	j1 = *(*float64)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = bF
	fm = bF - d
	iR = 0
	ax = *(*int32)(unsafe.Add(a, _consts[69]))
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
	fn = *(*int32)(unsafe.Add(a, _consts[10]))
	j2 = *(*float64)(unsafe.Add(a, _consts[53]))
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
	Fn873(m, ay, 1)
	a = m.M
	iU = 0
	iV = *(*int32)(unsafe.Add(a, _consts[69]))
	gk = *(*float64)(unsafe.Add(a, _consts[53]))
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
	iX = *(*int32)(unsafe.Add(a, _consts[69]))
	fw = iX + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = fw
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
	Fn873(m, ay, 1)
	a = m.M
	iY = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[10]))
	i0 = *(*int32)(unsafe.Add(a, _consts[69]))
	j3 = *(*float64)(unsafe.Add(a, _consts[53]))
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
	i2 = *(*int32)(unsafe.Add(a, _consts[69]))
	fD = i2 + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = fD
	fE = fD
bZ:
	m.G0 = ay + 16
	fF = fE - ax
	P = *(*int32)(unsafe.Add(a, _consts[69]))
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
	j4 = *(*float64)(unsafe.Add(a, _consts[53]))
	fH = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn873(m, bL, 1)
	a = m.M
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[69]))
	gm = *(*float64)(unsafe.Add(a, _consts[53]))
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
	i8 = *(*int32)(unsafe.Add(a, _consts[69]))
	fT = i8 + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = fT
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
	j5 = *(*float64)(unsafe.Add(a, _consts[53]))
	fX = am + base.I32_trunc_sat_f64_u(j5)
	base.MemoryCopy(m, fX+c<<3, fX+P<<3, fW)
ca:
	i9 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = aG + c
	bQ = *(*int32)(unsafe.Add(a, _consts[65]))
	bR = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn903(m, b, b+16)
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
	dS = *(*int32)(unsafe.Add(a, _consts[10]))
	al = f
	bj = F
	dT = h
cc:
	h5 = 0
	jR = *(*float64)(unsafe.Add(a, _consts[68]))
	dU = dS + base.I32_trunc_sat_f64_u(jR)
	jS = *(*float64)(unsafe.Add(a, _consts[67]))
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
	h8 = Fn933(m)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ku
	kv = *(*int64)(unsafe.Add(a, _consts[64]))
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
	dW = Fn2108(m, b+336, b+320)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[65]))
	d0 = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn903(m, b, b+272)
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
	hj = *(*int32)(unsafe.Add(a, _consts[10]))
	jG = *(*float64)(unsafe.Add(a, _consts[68]))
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
	hA = Fn1992(m, Q)
	a = m.M
	cR = hA
	goto ay
aw:
	Q = base.F64_convert_i32_s(a0)
	goto ax
aA:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[61]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[13]))))
	a1 = cS * 12
	x = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[14])))
	hC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[15])))
	if uint32(hC) <= uint32(x) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[14]))) = x + ab
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[16]))
	hF = 254
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(x)>>4)))) = uint8(hF)
	if ab == hD {
		H = x
		goto f
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, hH+x, hG, ab)
	H = x
	goto f
ck:
	hI = Fn2005(m, ab, 0)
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
	Fn877(m, b+480, b+144, b+128, b+112)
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
	Fn876(m, b+480, b+304, b+288)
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
	it = Fn1992(m, R)
	a = m.M
	eE = it
	goto by
bw:
	R = base.F64_convert_i32_s(bu)
	goto bx
bA:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[61]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(eF<<1)+uint32(_consts[13]))))
	bv = eF * 12
	C = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	iv = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[15])))
	if uint32(iv) <= uint32(C) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14]))) = C + as
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[16]))
	iy = 254
	*(*uint8)(unsafe.Add(a, uint32(ix+int32(uint32(C)>>4)))) = uint8(iy)
	if as == iw {
		N = C
		goto j
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, iA+C, iz, as)
	N = C
	goto j
cp:
	iB = Fn2005(m, as, 0)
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
	Fn877(m, b+480, b+224, b+208, b+192)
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
	fZ = *(*int32)(unsafe.Add(a, _consts[10]))
	j8 = *(*float64)(unsafe.Add(a, _consts[68]))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+base.I32_trunc_sat_f64_u(j8)+e)+4)))
	f0 = jd
	f1 = fZ
	goto a5
a7:
	jj = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[10]))
	f7 = Fn908(m, c, aI)
	a = m.M
	bS = Fn910(m, c, f7, 1114111)
	a = m.M
	f8 = bS << 3
	if f8 == jj {
		goto cs
	}
	kb = *(*float64)(unsafe.Add(a, _consts[53]))
	f9 = f6 + base.I32_trunc_sat_f64_u(kb)
	ga = 3
	base.MemoryCopy(m, f9+c<<(uint(ga)%32), f9+(f7+c)<<(uint(ga)%32), f8)
cs:
	*(*int32)(unsafe.Add(a, _consts[69])) = bS + c
	bT = bS
	bU = f6
	goto a8
i:
	jo = 0
	gc = Fn871(m, 2, jo)
	a = m.M
	kd = *(*float64)(unsafe.Add(a, _consts[52]))
	gd = bU + gc*24 + base.I32_trunc_sat_f64_u(kd)
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = c
	ge = gc
	goto a9
}
func Fn933(m *base.Module) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	h = Fn931(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if -1 < h {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[69]))
	z = aw
e:
	m.G0 = b + 80
	return z - au
j:
	ax = 0
	o = *(*int32)(unsafe.Add(a, _consts[65]))
	A = *(*int32)(unsafe.Add(a, _consts[66]))
	if o < A {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	j = ay
b:
	V = b + 64
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[69]))
	W = (a3 + 1) << 3
	w = *(*int32)(unsafe.Add(a, _consts[70]))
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
	a5 = Fn2005(m, e, 0)
	a = m.M
	k = a5
c:
	Z = 2147483647
	if uint32(k) < uint32(Z) {
		goto r
	}
	y = Z
s:
	am = *(*float64)(unsafe.Add(a, _consts[53]))
	if base.F64_eq(am, float64(0)) != 0 {
		goto g
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[69]))
	aa = be << 3
	if aa == bd {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, ab+y, ab+base.I32_trunc_sat_f64_u(am), aa)
g:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	bf = 0
	*(*float64)(unsafe.Add(a, _consts[53])) = base.F64_convert_i32_u(y)
	*(*int32)(unsafe.Add(a, _consts[70])) = e
l:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(V))) = as
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[69]))
	bl = *(*float64)(unsafe.Add(a, _consts[53]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[69]))
	ag = bj + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = ag
	z = ag
	goto e
a:
	return 0
k:
	ah = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto v
	}
	az = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = *(*float64)(unsafe.Add(a, _consts[68]))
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
	*(*int32)(unsafe.Add(a, _consts[65])) = p
	s = Fn931(m)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[69]))
	J = (aJ + 1) << 3
	t = *(*int32)(unsafe.Add(a, _consts[70]))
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
	aL = Fn2005(m, d, 0)
	a = m.M
	i = aL
d:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto I
	}
	v = N
J:
	al = *(*float64)(unsafe.Add(a, _consts[53]))
	if base.F64_eq(al, float64(0)) != 0 {
		goto i
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[69]))
	O = aU << 3
	if O == aT {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryCopy(m, P+v, P+base.I32_trunc_sat_f64_u(al), O)
i:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[53])) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, _consts[70])) = d
C:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(I))) = an
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[69]))
	bk = *(*float64)(unsafe.Add(a, _consts[53]))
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
	aZ = *(*int32)(unsafe.Add(a, _consts[69]))
	U = aZ + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = U
	z = U
	goto e
v:
	aB = 0
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = *(*float64)(unsafe.Add(a, _consts[68]))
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
	Fn903(m, b, b+16)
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
	Fn903(m, b, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = Fn1992(m, l)
	a = m.M
	K = aK
	goto F
D:
	l = base.F64_convert_i32_s(t)
	goto E
H:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[61]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[13]))))
	u = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if uint32(aM) <= uint32(f) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = f + q
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[16]))
	aP = 254
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)))) = uint8(aP)
	if q == aN {
		i = f
		goto d
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, aR+f, aQ, q)
	i = f
	goto d
M:
	aS = Fn2005(m, q, 0)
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
	a4 = Fn1992(m, n)
	a = m.M
	X = a4
	goto o
m:
	n = base.F64_convert_i32_s(w)
	goto n
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[61]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[13]))))
	x = Y * 12
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	if uint32(a6) <= uint32(g) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))) = g + r
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[16]))
	a9 = 254
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(g)>>4)))) = uint8(a9)
	if r == a7 {
		k = g
		goto c
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, bb+g, ba, r)
	k = g
	goto c
N:
	bc = Fn2005(m, r, 0)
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
func Fn1010(m *base.Module) int32 {
	b := m.M
	var cz, cA, a, cB, cC, v, cD, j, w, x, cE, y, cF, k, z, A int32
	var cG, cH, cI, cJ, B, C, D, l, h, cK, cL, cM, g, n, E, F int32
	var G, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, H, eV, o, I, J, eW, K, eX, p, L, N int32
	var eY, eZ, e0, e1, e2, e3 int32
	var c, d, e, f float64
	var O, P, Q, R, S, q, T, U, V, W, X, r, Y, Z, aa, e4 int64
	var e5, e6, ab, s, ac, ad, ae, af, ag, ah, e7, e8, ai, aj, ak, al int64
	var e9, fa, am, an, i, fb, fc, ao, ap, fd, fe, ff, fg, aq, ar, fh int64
	var fi, fj, fk, as, at, au, av, fl, fm, fn, fo, fp, aw, ax, fq, fr int64
	var fs, ft, ay, az, fu, fv, fw, fx, aA, aB, fy, fz, fA, fB, aC, aD int64
	var fC, fD, fE, fF, aE, aF, fG, fH, fI, fJ, aG, aH, fK, fL, fM, fN int64
	var aI, aJ, fO, fP, fQ, fR, aK, aL, fS, fT, fU, fV, aM, aN, fW, fX int64
	var fY, fZ, aO, aP, aQ, aR, f0, f1, f2, f3, f4, aS, aT, f5, f6, f7 int64
	var f8, aU, aV, aW, aX, f9, ga, aY, aZ, a0, a1, gb, gc, a2, a3, a4 int64
	var a5, gd, ge, gf, gg, gh, a6, a7, gi, gj, gk, gl, a8, a9, gm, gn int64
	var gp, gq, ba, bb, gr, gs, gt, gu, bc, bd, be, bf, gv, gw, bg, bh int64
	var gx, gy, gz, gA, bi, bj, bk, bl, gB, gC, bm, bn, bo, bp, gD, gE int64
	var bq, br, gF, gG, gH, gI, bs, bt, bu, bv, gJ, gK, bw, bx, by, bz int64
	var gL, gM, bA, bB, bC, bD, gN, gO, bE, bF, bG, bH, gP, gQ, bI, bJ int64
	var bK, bL, gR, gS, bM, bN, bO, bP, gT, gU, gV, gW, bQ, bR, gX, gY int64
	var gZ, g0, bS, bT, g1, g2, g3, g4, bU, bV, g5, g6, g7, g8, bW, bX int64
	var g9, ha, hb, hc, bY, bZ, hd, he, hf, hg, b0, b1, b2, b3, hh, hi int64
	var b4, b5, b6, b7, hj, hk, b8, b9, ca, cb, hl, hm, hn, ho, hp, cc int64
	var cd, hq, hr, hs, ht, ce, cf, cg, ch, hu, hv, hw, hx, hy, ci, cj int64
	var hz, hA, hB, hC, ck, hD, hE, hF, hG, hH, cl, hI, hJ, hK, hL, hM int64
	var cm, cn, co, cp, cq, t, cr, cs, ct, cu, cv, u, cw, cx, cy, hN int64
	var hO, hP, hQ, hR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cG, cS, cW, c6, da, de, di, dm, dq, du, dy, dQ, dU, dZ, d5, eh
	_, _, _, _, _, _, _ = el, ep, et, ex, eY, e1, e2
	cz = 0
	cA = m.G0
	a = cA - 4016
	m.G0 = a
	cB = *(*int32)(unsafe.Add(b, _consts[73]))
	if cB == cz {
		goto o
	}
	c = *(*float64)(unsafe.Add(b, _consts[75]))
	O = *(*int64)(unsafe.Add(b, _consts[76]))
	P = O + -1
	if 3 < uint64(P) {
		goto b
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	Q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Q) {
		goto q
	}
	R = Q
r:
	q = R
f:
	d = *(*float64)(unsafe.Add(b, _consts[77]))
	T = *(*int64)(unsafe.Add(b, _consts[78]))
	U = T + -1
	if 3 < uint64(U) {
		goto c
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	V = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(V) {
		goto t
	}
	W = V
u:
	r = W
g:
	if q == r {
		goto h
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(b, _consts[73]))
	*(*float64)(unsafe.Add(b, uint32(a)+3904)) = base.F64_convert_i32_u(cH)
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = Y
	Z = 4676473641582460928
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aa
	e4 = *(*int64)(unsafe.Add(b, _consts[75]))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = e4
	e5 = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = e6
	Fn693(m, a+4000, a+2480, a+2464, a+2448)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
v:
	e1 = 8
	hQ = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, _consts[78])) = hQ
	e2 = 0
	hR = *(*int64)(unsafe.Add(b, _consts[75]))
	*(*int64)(unsafe.Add(b, _consts[77])) = hR
h:
	e3 = *(*int32)(unsafe.Add(b, _consts[73]))
	m.G0 = a + 4016
	return e3
o:
	cJ = *(*int32)(unsafe.Add(b, _consts[10]))
	B = int32(*(*uint8)(unsafe.Add(b, _consts[74])))
	C = 7
	D = int32(*(*uint16)(unsafe.Add(b, uint32(B<<1)+uint32(_consts[13]))))
	l = B * 12
	h = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[14])))
	cK = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[15])))
	if uint32(cK) <= uint32(h) {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[14]))) = h + D
	cL = *(*int32)(unsafe.Add(b, _consts[16]))
	*(*uint8)(unsafe.Add(b, uint32(cL+int32(uint32(h)>>4)))) = uint8(C)
	g = h
x:
	n = cJ + g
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
	*(*int32)(unsafe.Add(b, _consts[73])) = g
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(g)
	ab = 4676474741094088704
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = ab
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = s
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = s
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ad
	Fn956(m, a+4000, a+2432, a+2416, a+2400, 10)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ae = 4676476940117344256
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = af
	ag = 9218868437227405312
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = ag
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ah
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = e8
	Fn956(m, a+4000, a+2384, a+2368, a+2352, 0)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ai = 4676479139140599808
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aj
	ak = 9221120237041090560
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ak
	al = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = al
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fa
	Fn956(m, a+4000, a+2336, a+2320, a+2304, 0)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	am = 4657900691166068736
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = an
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = i
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fc
	Fn956(m, a+4000, a+2288, a+2272, a+2256, 0)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = 4674593476698963968
	cR = *(*int32)(unsafe.Add(b, _consts[79]))
	if cR != 0 {
		goto A
	}
	cS = Fn958(m)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
A:
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = ao
	ap = 4678794710628696064
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = ap
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ao
	Fn956(m, a+4000, a+2240, a+2224, a+2208, 10)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = 4674663845443141632
	cV = *(*int32)(unsafe.Add(b, _consts[80]))
	if cV != 0 {
		goto B
	}
	cW = Fn963(m)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
B:
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aq
	ar = 4678795810140323840
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ar
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aq
	Fn956(m, a+4000, a+2192, a+2176, a+2160, 10)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = 4674613267908263936
	cZ = *(*int32)(unsafe.Add(b, _consts[81]))
	if cZ != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(b, _consts[81])) = 1
	as = 4678796909651951616
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = as
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = at
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = au
	Fn663(m, a+4000, a+2144)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	c1 = Fn965(m)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(c1)
	av = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = av
	fl = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fp
	Fn725(m, a+3936, a+2128, a+2112, a+2096, 0)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
C:
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aw
	ax = 4678796909651951616
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ax
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aw
	Fn956(m, a+4000, a+2080, a+2064, a+2048, 10)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = 4674626462047797248
	c5 = *(*int32)(unsafe.Add(b, _consts[82]))
	if c5 != 0 {
		goto D
	}
	c6 = Fn966(m)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
D:
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = ay
	az = 4678798009163579392
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = az
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ay
	Fn956(m, a+4000, a+2032, a+2016, a+2000, 10)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = 4674608869861752832
	c9 = *(*int32)(unsafe.Add(b, _consts[39]))
	if c9 != 0 {
		goto E
	}
	da = Fn955(m)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
E:
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = aA
	aB = 4678799108675207168
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = aB
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aA
	Fn956(m, a+4000, a+1984, a+1968, a+1952, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = 4676235047559233536
	dd = *(*int32)(unsafe.Add(b, _consts[83]))
	if dd != 0 {
		goto F
	}
	de = Fn953(m)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
F:
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aC
	aD = 4678793611117068288
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = aD
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fF
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aC
	Fn956(m, a+4000, a+1936, a+1920, a+1904, 10)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = 4676238346094116864
	dh = *(*int32)(unsafe.Add(b, _consts[84]))
	if dh != 0 {
		goto G
	}
	di = Fn994(m)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
G:
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aE
	aF = 4678815601349623808
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = aF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aE
	Fn956(m, a+4000, a+1888, a+1872, a+1856, 10)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = 4676240545117372416
	dl = *(*int32)(unsafe.Add(b, _consts[85]))
	if dl != 0 {
		goto H
	}
	dm = Fn981(m)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
H:
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = aG
	aH = 4678809004279857152
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = aH
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aG
	Fn956(m, a+4000, a+1840, a+1824, a+1808, 10)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = 4676243843652255744
	dp = *(*int32)(unsafe.Add(b, _consts[86]))
	if dp != 0 {
		goto I
	}
	dq = Fn992(m)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
I:
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = aI
	aJ = 4678814501837996032
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = aJ
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aI
	Fn956(m, a+4000, a+1792, a+1776, a+1760, 10)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = 4676246042675511296
	dt = *(*int32)(unsafe.Add(b, _consts[87]))
	if dt != 0 {
		goto J
	}
	du = Fn979(m)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
J:
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aK
	aL = 4678807904768229376
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = aL
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aK
	Fn956(m, a+4000, a+1744, a+1728, a+1712, 10)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = 4676250440722022400
	dx = *(*int32)(unsafe.Add(b, _consts[88]))
	if dx != 0 {
		goto K
	}
	dy = Fn998(m)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
K:
	aM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = aM
	aN = 4678817800372879360
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = aN
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aM
	Fn956(m, a+4000, a+1696, a+1680, a+1664, 10)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = 4674604471815241728
	dB = *(*int32)(unsafe.Add(b, _consts[89]))
	if dB != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(b, _consts[89])) = 1
	aO = 4678800208186834944
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = aO
	aP = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = aQ
	Fn663(m, a+4000, a+1648)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	dD = Fn968(m)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(dD)
	aR = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aR
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = f4
	Fn725(m, a+3936, a+1632, a+1616, a+1600, 0)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
L:
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = aS
	aT = 4678800208186834944
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = aT
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aS
	Fn956(m, a+4000, a+1584, a+1568, a+1552, 10)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	aU = 4676480238652227584
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aV
	aW = 4678716645303123968
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = aW
	aX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aX
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ga
	Fn956(m, a+4000, a+1536, a+1520, a+1504, 10)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aY = 4676483537187110912
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = aZ
	a0 = 4678717744814751744
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a1
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = gc
	Fn956(m, a+4000, a+1488, a+1472, a+1456, 10)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = 4676211957815050240
	dJ = *(*int32)(unsafe.Add(b, _consts[90]))
	if dJ != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(b, _consts[90])) = 1
	a2 = 4678801307698462720
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = a2
	a3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = a3
	a4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = a4
	Fn663(m, a+4000, a+1440)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	dL = Fn969(m)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(dL)
	a5 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = a5
	gd = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gh
	Fn725(m, a+3936, a+1424, a+1408, a+1392, 0)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
M:
	a6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = a6
	a7 = 4678801307698462720
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = a7
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = a6
	Fn956(m, a+4000, a+1376, a+1360, a+1344, 10)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = 4674633059117563904
	dP = *(*int32)(unsafe.Add(b, _consts[91]))
	if dP != 0 {
		goto N
	}
	dQ = Fn970(m)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
N:
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = a8
	a9 = 4678802407210090496
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = a9
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = a8
	Fn956(m, a+4000, a+1328, a+1312, a+1296, 10)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = 4674617665954775040
	dT = *(*int32)(unsafe.Add(b, _consts[92]))
	if dT != 0 {
		goto O
	}
	dU = Fn973(m)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
O:
	ba = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = ba
	bb = 4678803506721718272
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bb
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ba
	Fn956(m, a+4000, a+1280, a+1264, a+1248, 10)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bc = 4676486835721994240
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bd
	be = 4679478057105358848
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = be
	bf = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bf
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gw
	Fn956(m, a+4000, a+1232, a+1216, a+1200, 10)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = 4674589078652452864
	dY = *(*int32)(unsafe.Add(b, _consts[93]))
	if dY != 0 {
		goto P
	}
	dZ = Fn975(m)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
P:
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bg
	bh = 4678804606233346048
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bh
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bg
	Fn956(m, a+4000, a+1184, a+1168, a+1152, 10)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bi = 4676489034745249792
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bi
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bj
	bk = 4678718844326379520
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bk
	bl = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bl
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gC
	Fn956(m, a+4000, a+1136, a+1120, a+1104, 10)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bm = 4676492333280133120
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bm
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bn
	bo = 4678719943838007296
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bo
	bp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bp
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gE
	Fn956(m, a+4000, a+1088, a+1072, a+1056, 10)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = 4674650651303608320
	d4 = *(*int32)(unsafe.Add(b, _consts[94]))
	if d4 != 0 {
		goto Q
	}
	d5 = Fn977(m)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
Q:
	bq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bq
	br = 4678805705744973824
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = br
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gI
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bq
	Fn956(m, a+4000, a+1040, a+1024, a+1008, 10)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bs = 4676495631815016448
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bs
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bt
	bu = 4678721043349635072
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bu
	bv = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bv
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gK
	Fn956(m, a+4000, a+992, a+976, a+960, 10)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bw = 4676498930349899776
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bw
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bx
	by = 4678722142861262848
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = by
	bz = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bz
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gM
	Fn956(m, a+4000, a+944, a+928, a+912, 10)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bA = 4676502228884783104
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bA
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bB
	bC = 4678723242372890624
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bC
	bD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bD
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gO
	Fn956(m, a+4000, a+896, a+880, a+864, 10)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bE = 4676505527419666432
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bE
	bF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bF
	bG = 4678724341884518400
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bG
	bH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bH
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gQ
	Fn956(m, a+4000, a+848, a+832, a+816, 10)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bI = 4676508825954549760
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bJ
	bK = 4678725441396146176
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bK
	bL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bL
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gS
	Fn956(m, a+4000, a+800, a+784, a+768, 10)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = 4676214156838305792
	ed = *(*int32)(unsafe.Add(b, _consts[95]))
	if ed != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(b, _consts[95])) = 1
	bM = 4678806805256601600
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bM
	bN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bN
	Fn663(m, a+4000, a+752)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
R:
	bO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bO
	bP = 4678806805256601600
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bP
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bO
	Fn956(m, a+4000, a+736, a+720, a+704, 10)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = 4674628661071052800
	eg = *(*int32)(unsafe.Add(b, _consts[96]))
	if eg != 0 {
		goto S
	}
	eh = Fn984(m)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
S:
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bQ
	bR = 4678810103791484928
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bR
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bQ
	Fn956(m, a+4000, a+688, a+672, a+656, 10)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = 4674635258140819456
	ek = *(*int32)(unsafe.Add(b, _consts[97]))
	if ek != 0 {
		goto T
	}
	el = Fn986(m)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
T:
	bS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bS
	bT = 4678811203303112704
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bT
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bS
	Fn956(m, a+4000, a+640, a+624, a+608, 10)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = 4674622064001286144
	eo = *(*int32)(unsafe.Add(b, _consts[98]))
	if eo != 0 {
		goto U
	}
	ep = Fn988(m)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
U:
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bU
	bV = 4678812302814740480
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bV
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = g8
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bU
	Fn956(m, a+4000, a+592, a+576, a+560, 10)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4674655049350119424
	es = *(*int32)(unsafe.Add(b, _consts[99]))
	if es != 0 {
		goto V
	}
	et = Fn990(m)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
V:
	bW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bW
	bX = 4678813402326368256
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bX
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bW
	Fn956(m, a+4000, a+544, a+528, a+512, 10)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = 4676295520698761216
	ew = *(*int32)(unsafe.Add(b, _consts[100]))
	if ew != 0 {
		goto W
	}
	ex = Fn1000(m)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
W:
	bY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bY
	bZ = 4678818899884507136
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bZ
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = hg
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bY
	Fn956(m, a+4000, a+496, a+480, a+464, 10)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	b0 = 4676512124489433088
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = b1
	b2 = 4679477507349544960
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = b2
	b3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b3
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = hi
	Fn956(m, a+4000, a+448, a+432, a+416, 10)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	b4 = 4676514323512688640
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = b4
	b5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = b5
	b6 = 4679476957593731072
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = b6
	b7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b7
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hk
	Fn956(m, a+4000, a+400, a+384, a+368, 10)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 4674637457164075008
	eC = *(*int32)(unsafe.Add(b, _consts[101]))
	if eC != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(b, _consts[101])) = 1
	b8 = 4678819999396134912
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = b8
	b9 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b9
	ca = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ca
	Fn663(m, a+4000, a+352)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	eE = Fn1002(m)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(eE)
	cb = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cb
	hl = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = hp
	Fn725(m, a+3936, a+336, a+320, a+304, 0)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
X:
	cc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = cc
	cd = 4678819999396134912
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = cd
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cc
	Fn956(m, a+4000, a+288, a+272, a+256, 10)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 4674646253257097216
	eI = *(*int32)(unsafe.Add(b, _consts[102]))
	if eI != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(b, _consts[102])) = 1
	ce = 4678821098907762688
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = ce
	cf = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cf
	cg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = cg
	Fn663(m, a+4000, a+240)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	eK = Fn1003(m)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(eK)
	ch = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ch
	hu = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hy
	Fn725(m, a+3936, a+224, a+208, a+192, 0)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
Y:
	ci = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ci
	cj = 4678821098907762688
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = cj
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ci
	Fn956(m, a+4000, a+176, a+160, a+144, 10)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = 4674085502326931456
	eO = Fn972(m)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(eO)
	ck = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ck
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hH
	Fn956(m, a+4000, a+128, a+112, a+96, 10)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 4675821631187189760
	eR = Fn983(m)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(eR)
	cl = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cl
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hM
	Fn956(m, a+4000, a+80, a+64, a+48, 10)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, _consts[75]))
	cm = *(*int64)(unsafe.Add(b, _consts[76]))
	cn = cm + -1
	if 3 < uint64(cn) {
		goto d
	}
	switch base.I32_wrap_i64(cn) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Z
	}
	co = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(co) {
		goto aa
	}
	cp = co
ab:
	t = cp
i:
	f = *(*float64)(unsafe.Add(b, _consts[77]))
	cr = *(*int64)(unsafe.Add(b, _consts[78]))
	cs = cr + -1
	if 3 < uint64(cs) {
		goto e
	}
	switch base.I32_wrap_i64(cs) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ac
	}
	ct = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ct) {
		goto ad
	}
	cu = ct
ae:
	u = cu
j:
	if t == u {
		goto h
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(b, _consts[73]))
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(eZ)
	cw = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = cw
	cx = 4676473641582460928
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = cx
	cy = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cy
	hN = *(*int64)(unsafe.Add(b, _consts[75]))
	*(*int64)(unsafe.Add(b, uint32(a))) = hN
	hO = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hP
	Fn693(m, a+4000, a+32, a+16, a)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto v
b:
	q = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
p:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
af:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
ag:
	q = base.I64_extend_i32_u(x) | -2212217395085312
	goto f
q:
	R = 9221120237041090560
	goto r
k:
	cC = 0
	v = Fn1983(m, cC, 4)
	b = m.M
	cD = *(*int32)(unsafe.Add(b, _consts[10]))
	j = v + cD
	S = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(b, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(S) < 4294967296 {
		goto ah
	}
	w = 2
ai:
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = w
	x = v
	goto ag
ah:
	w = 1
	goto ai
c:
	r = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
s:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
aj:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	A = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ak:
	r = base.I64_extend_i32_u(A) | -2212217395085312
	goto g
t:
	W = 9221120237041090560
	goto u
l:
	cE = 0
	y = Fn1983(m, cE, 4)
	b = m.M
	cF = *(*int32)(unsafe.Add(b, _consts[10]))
	k = y + cF
	X = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(b, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(X) < 4294967296 {
		goto al
	}
	z = 2
am:
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = z
	A = y
	goto ak
al:
	z = 1
	goto am
a:
	return 0
w:
	cM = Fn2005(m, D, C)
	b = m.M
	g = cM
	goto x
y:
	G = E
	goto z
d:
	t = cm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
Z:
	if base.F64_ge(e, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
an:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ao:
	t = base.I64_extend_i32_u(J) | -2212217395085312
	goto i
aa:
	cp = 9221120237041090560
	goto ab
m:
	eU = 0
	H = Fn1983(m, eU, 4)
	b = m.M
	eV = *(*int32)(unsafe.Add(b, _consts[10]))
	o = H + eV
	cq = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = cq
	*(*int32)(unsafe.Add(b, uint32(o))) = base.F64_lt(e, float64(0))
	if uint64(cq) < 4294967296 {
		goto ap
	}
	I = 2
aq:
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = I
	J = H
	goto ao
ap:
	I = 1
	goto aq
e:
	u = cr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
ac:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
ar:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
as:
	u = base.I64_extend_i32_u(N) | -2212217395085312
	goto j
ad:
	cu = 9221120237041090560
	goto ae
n:
	eW = 0
	K = Fn1983(m, eW, 4)
	b = m.M
	eX = *(*int32)(unsafe.Add(b, _consts[10]))
	p = K + eX
	cv = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = cv
	*(*int32)(unsafe.Add(b, uint32(p))) = base.F64_lt(f, float64(0))
	if uint64(cv) < 4294967296 {
		goto at
	}
	L = 2
au:
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = L
	N = K
	goto as
at:
	L = 1
	goto au
}
func Fn1963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	mB = Fn1955(m, g, b9, l0)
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ce*58+gD)+uint32(_consts[103]))))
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
	*(*int32)(unsafe.Add(a, _consts[104])) = 61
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
	pF = Fn1955(m, b+496, 256, l0)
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
	pH = Fn1955(m, b+496, lq, l0)
	a = m.M
w:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pI&32 != 0 {
		goto aZ
	}
	pJ = Fn1955(m, a7, af, l0)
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
	pM = Fn1955(m, b+496, 256, l0)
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
	pO = Fn1955(m, b+496, ls, l0)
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
	pR = Fn1955(m, b+496, 256, l0)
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
	pT = Fn1955(m, b+496, lu, l0)
	a = m.M
V:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pU&32 != 0 {
		goto bc
	}
	pV = Fn1955(m, ay, b2, l0)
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
	pY = Fn1955(m, b+496, 256, l0)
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
	p0 = Fn1955(m, b+496, lw, l0)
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
	Fn2153(m, b+224, mk, mj, aj, ak)
	a = m.M
	qm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	Fn2153(m, b+208, qm, qn, aj, ak)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	qp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn2153(m, b+192, qo, qp, aj, ak)
	a = m.M
	qq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn2153(m, b+176, qq, qr, aj, ak)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Fn2153(m, b+160, qs, qt, aj, ak)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	qv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn2153(m, b+144, qu, qv, aj, ak)
	a = m.M
	qw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn2153(m, b+128, qw, qx, aj, ak)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Fn2153(m, b+112, qy, qz, aj, ak)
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
	Fn2155(m, bU, E, u^mn, b7, b6^mn)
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
	Fn2155(m, bV, b7, b6, qC, qD)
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
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[105]))))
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
	Fn2155(m, b0, fG, bh, qS, qT^int64(-9223372036854775807-1))
	a = m.M
	qU = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	qV = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(kY))) = qV
	*(*int64)(unsafe.Add(a, uint32(kY)+8)) = qU
	m.G0 = b0 + e2
	qW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	qX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = 0
	Fn2153(m, b, qW, qX, r, 4612530443357519872)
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
		a0 = 33739696
		goto j
	}
	if base.B2i32(r|w|(0|fH) == 0) == 0 {
		goto bz
	}
	a0 = 33739704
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
		a1 = 33739696
		goto k
	}
	if base.B2i32(x|w|(0|fI) == 0) == 0 {
		goto bE
	}
	a1 = 33739704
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
	pf = Fn1955(m, b+7872, 256, l0)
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
	ph = Fn1955(m, b+7872, lg, l0)
	a = m.M
y:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pi&32 != 0 {
		goto bR
	}
	pj = Fn1955(m, ks, kN, l0)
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
	pm = Fn1955(m, b+7872, 256, l0)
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
	po = Fn1955(m, b+7872, li, l0)
	a = m.M
z:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pp&32 != 0 {
		goto bY
	}
	pq = Fn1955(m, b+448, b1, l0)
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
	pt = Fn1955(m, b+7872, 256, l0)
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
	pv = Fn1955(m, b+7872, lk, l0)
	a = m.M
ab:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pw&32 != 0 {
		goto b5
	}
	px = Fn1955(m, e1, lc, l0)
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
	pA = Fn1955(m, b+7872, 256, l0)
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
	pC = Fn1955(m, b+7872, lm, l0)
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
	oW = Fn1955(m, b+7872, 256, l0)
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
	oY = Fn1955(m, b+7872, kp, l0)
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
	oL = Fn1955(m, aX, kj, l0)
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
	oP = Fn1955(m, bT, 256, l0)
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
	oR = Fn1955(m, bT, kn, l0)
	a = m.M
ad:
	m.G0 = bT + 256
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oS&32 != 0 {
		goto B
	}
	oT = Fn1955(m, ey, A-ey, l0)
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
	*(*int32)(unsafe.Add(a, _consts[104])) = 28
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
	Fn1964(m, l3+16, gf, l2)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gg == 0 {
		N = 2
		goto c
	}
	Fn1964(m, l3+32, gg, l2)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if gh == 0 {
		N = 3
		goto c
	}
	Fn1964(m, l3+48, gh, l2)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if gi == 0 {
		N = 4
		goto c
	}
	Fn1964(m, l3+64, gi, l2)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if gj == 0 {
		N = 5
		goto c
	}
	Fn1964(m, l3+80, gj, l2)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if gk == 0 {
		N = 6
		goto c
	}
	Fn1964(m, l3+96, gk, l2)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if gl == 0 {
		N = 7
		goto c
	}
	Fn1964(m, l3+112, gl, l2)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gm == 0 {
		N = 8
		goto c
	}
	Fn1964(m, l3+128, gm, l2)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gn == 0 {
		N = 9
		goto c
	}
	Fn1964(m, l3+144, gn, l2)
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
	Fn1964(m, b+416, aE, l2)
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
		aJ = 33739696
		goto l
	}
	if base.B2i32(be|o|(9223090561878065152|fr) == 0) == 0 {
		goto dg
	}
	aJ = 33739704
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
	nA = Fn1955(m, b+7872, 256, l0)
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
	nC = Fn1955(m, b+7872, hy, l0)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = nD
E:
	if bw&32 != 0 {
		hz = bw
		goto dw
	}
	nE = Fn1955(m, aI, ab, l0)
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
	nG = Fn1955(m, hD, 3, l0)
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
	nJ = Fn1955(m, b+7872, 256, l0)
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
	nL = Fn1955(m, b+7872, hF, l0)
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
	nu = Fn1955(m, bv, 256, l0)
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
	nw = Fn1955(m, bv, hk, l0)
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
	nl = Fn1955(m, bu, 256, l0)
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
	nn = Fn1955(m, bu, hf, l0)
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
	gY = *(*int32)(unsafe.Add(a, _consts[104]))
	gZ = *(*int32)(unsafe.Add(a, _consts[106]))
	if gZ != 0 {
		g1 = gZ
		goto eb
	}
	g0 = 33740196
	*(*int32)(unsafe.Add(a, _consts[106])) = g0
	g1 = g0
eb:
	if 76 < uint32(gY) {
		goto ec
	}
	g2 = gY
ed:
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(g2<<1)+uint32(_consts[107]))))
	m6 = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	m7 = Fn1958(m, m5+33722784, m6)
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
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fn)&15)+uint32(_consts[105]))))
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
	ne = Fn1955(m, bs, 256, l0)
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
	ng = Fn1955(m, bs, ha, l0)
	a = m.M
I:
	m.G0 = bs + 256
	aa = dF
	goto m
eE:
	dG = aF
	goto eF
dV:
	nh = Fn1960(m, hd, hc, 0)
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
	nq = Fn1955(m, b+372, dP, l0)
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
	no = Fn1960(m, hi, hh, 0)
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
	aJ = 33739712
	goto l
eU:
	if o^be|(f^R) == 0 {
		goto eV
	}
	hr = 33739720
eW:
	aJ = hr
	goto l
eT:
	if o^be|(f^R) == 0 {
		goto eX
	}
	hq = 33739720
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
	aJ = 33739712
	goto l
eR:
	ho = base.B2i32(uint64(o) < uint64(be))
	goto eS
eZ:
	hp = base.B2i32(uint64(be) < uint64(o))
	goto e0
eX:
	hq = 33739704
	goto eY
eV:
	hr = 33739704
	goto eW
dh:
	hs = 1
	goto di
dl:
	hH = b + 352
	nM = m.G0
	bx = nM - 16
	m.G0 = bx
	nN = Fn2157(m, o, f, o, f)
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
	Fn2155(m, bA, lR, lS, lR, lS)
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
		aN = 33739696
		goto n
	}
	if base.B2i32(v|E|(0|fs) == 0) == 0 {
		goto e4
	}
	aN = 33739704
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
	Fn2170(m, bx, o, f, (by+1)&cu)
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
	Fn2169(m, cw, ft, b5&281474976710655|281474976710656, (111-h2)&127)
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
	Fn2155(m, bD, ft, b5, qc, qd^int64(-9223372036854775807-1))
	a = m.M
	qe = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	qf = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(h6))) = qf
	*(*int64)(unsafe.Add(a, uint32(h6)+8)) = qe
	m.G0 = bD + h7
	qg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	q = 0
	Fn2153(m, b+272, qg, qh, q, 4619810130798575616)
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
		aO = 33739696
		goto o
	}
	if base.B2i32(q|az|(0|fu) == 0) == 0 {
		goto fn
	}
	aO = 33739704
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
	Fn2155(m, bH, K, F, 0, fz)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(iV))) = ql
	*(*int64)(unsafe.Add(a, uint32(iV)+8)) = qk
	m.G0 = bH + iW
	bg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	iX = 33739696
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
	at = 33739704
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
	of = Fn1955(m, b+7872, 256, l0)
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
	oh = Fn1955(m, b+7872, jN, l0)
	a = m.M
N:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oi&32 != 0 {
		goto gm
	}
	oj = Fn1955(m, aI, ab, l0)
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
	om = Fn1955(m, b+7872, 256, l0)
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
	oo = Fn1955(m, b+7872, jP, l0)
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
	os = Fn1955(m, aU, al-aU, l0)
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
	ou = Fn1955(m, 33561751, 1, l0)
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
	oB = Fn1955(m, bR, 256, l0)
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
	oD = Fn1955(m, bR, kd, l0)
	a = m.M
at:
	m.G0 = bR + 256
	goto B
e8:
	Fn2153(m, b+320, E, u, 0, 4619285842798575616)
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
	aN = 33739712
	goto n
gT:
	if E^v|(u^v) == 0 {
		goto gU
	}
	hS = 33739720
gV:
	aN = hS
	goto n
gS:
	if E^v|(u^v) == 0 {
		goto gW
	}
	hR = 33739720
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
	aN = 33739712
	goto n
gQ:
	hP = base.B2i32(uint64(E) < uint64(v))
	goto gR
gY:
	hQ = base.B2i32(uint64(v) < uint64(E))
	goto gZ
gW:
	hR = 33739704
	goto gX
gU:
	hS = 33739704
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
	Fn2170(m, bC, base.I64_extend_i32_u(aq), 0, 112-h5)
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
	aO = 33739712
	goto o
g4:
	if az^q|(S^q) == 0 {
		goto g5
	}
	ic = 33739720
g6:
	aO = ic
	goto o
g3:
	if az^q|(S^q) == 0 {
		goto g7
	}
	ib = 33739720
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
	aO = 33739712
	goto o
g1:
	h9 = base.B2i32(uint64(az) < uint64(q))
	goto g2
g9:
	ia = base.B2i32(uint64(q) < uint64(az))
	goto ha
g7:
	ib = 33739704
	goto g8
g5:
	ic = 33739704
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
	at = 33739712
	goto i
ho:
	if bg^K|(ai^F) == 0 {
		goto hp
	}
	i3 = 33739720
hq:
	at = i3
	goto i
hn:
	if bg^K|(ai^F) == 0 {
		goto hr
	}
	i2 = 33739720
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
	at = 33739712
	goto i
hl:
	i0 = base.B2i32(uint64(bg) < uint64(K))
	goto hm
ht:
	i1 = base.B2i32(uint64(K) < uint64(bg))
	goto hu
hr:
	i2 = 33739704
	goto hs
hp:
	i3 = 33739704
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
	ox = Fn1955(m, eJ, j9, l0)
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
	oH = Fn1955(m, aW, 1, l0)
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
	oJ = Fn1955(m, 33561751, 1, l0)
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
	Fn2153(m, b+240, mg, mf, 0, 4612530443357519872)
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
	Fn2155(m, bW, E, u, b7, b6)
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
	Fn2155(m, bX, qK, qL, b7, b6^int64(-9223372036854775807-1))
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
	Fn2169(m, cZ, fG, bh&281474976710655|281474976710656, (111-kP)&127)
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
	Fn2170(m, bZ, base.I64_extend_i32_u(kW), mp, 112-kX)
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
	a0 = 33739712
	goto j
h7:
	if w^r|(p^r) == 0 {
		goto h8
	}
	k3 = 33739720
h9:
	a0 = k3
	goto j
h6:
	if w^r|(p^r) == 0 {
		goto ia
	}
	k2 = 33739720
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
	a0 = 33739712
	goto j
h4:
	k0 = base.B2i32(uint64(w) < uint64(r))
	goto h5
ic:
	k1 = base.B2i32(uint64(r) < uint64(w))
	goto id
ia:
	k2 = 33739704
	goto ib
h8:
	k3 = 33739704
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
	a1 = 33739712
	goto k
ij:
	if w^x|(p^x) == 0 {
		goto ik
	}
	la = 33739720
il:
	a1 = la
	goto k
ii:
	if w^x|(p^x) == 0 {
		goto im
	}
	k9 = 33739720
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
	a1 = 33739712
	goto k
ig:
	k7 = base.B2i32(uint64(w) < uint64(x))
	goto ih
io:
	k8 = base.B2i32(uint64(x) < uint64(w))
	goto ip
im:
	k9 = 33739704
	goto in
ik:
	la = 33739704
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
func Fn2149(m *base.Module, l0 float64, l1 float64) float64 {
	var a int64
	var b, c, d float64
	if base.F64_ne(l0, l0) != 0 {
		d = l1
		goto a
	}
	if base.F64_eq(l1, l1) != 0 {
		goto b
	}
	return l0
a:
	return d
b:
	a = base.I64_reinterpret_f64(l0)
	if -1 < base.I64_reinterpret_f64(l1)^a {
		goto c
	}
	if a < 0 {
		goto d
	}
	b = l0
e:
	return b
c:
	if base.F64_lt(l0, l1) != 0 {
		goto f
	}
	c = l0
g:
	d = c
	goto a
d:
	b = l1
	goto e
f:
	c = l1
	goto g
}

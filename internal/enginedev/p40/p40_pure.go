package p40

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p39"
	"unsafe"
)

func Fn63(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, c, d, e int64
	var x float64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+96)) < 131073 {
		goto b
	}
	Fn1437(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn3826(m, b+80, b+48, 145080, 1280600)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = q
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 7 {
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto e
	}
d:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn500(m, b+64, l1, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn3826(m, b+64, b, 148128, 1282256)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
		d = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l2))) = d
		goto c
	}
a:
	return
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2144
	return
}
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bz, a, bA, bB, bC, bD, bE, bF, e, q, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, L, b0 int32
	var b1, b2, b3, b4, b5, b6, v, b7, b8, b9, w, ca, cb, cc, x, cd int32
	var ce, y, cf, cg, ch, f, ci, cj, ck, cl, cm, N, r, cn, co, cp int32
	var cq, cr, O, g, cs, ct, cu, P, cv, cw, cx, cy, cz, cA, Q, R int32
	var cB, s, cC, cD, S, h, T, z, cE, cF, cG, U, cH, cI, cJ, cK int32
	var V, W, cL, cM, cN, X, Y, cO, A, Z, aa, i, ab, B, cP, cQ int32
	var cR, ac, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7 int32
	var c, c8, c9, ad, da, db, dc, dd, C, de, df, ae, dg, dh, di, af int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, t, ag, dA, dB, D, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, ah, ai, el, em, aj, ak, E, en, eo, ep, eq, F, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, al, am int64
	var eG, eH, eI, eJ, eK, eL, u, an, eM, eN, eO, eP, eQ, ao, ap, eR int64
	var eS, aq, ar, as, at, au, eT, eU, av, eV, eW, aw, ax, eX, eY, ay int64
	var az, aA, aB, eZ, e0, e1, e2, e3, e4, aC, aD, e5, e6, aE, aF, e7 int64
	var e8, e9, fa, fb, fc, aG, fd, fe, aH, ff, fg, fh, fi, fj, fk, aI int64
	var fl, aJ, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, aK, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, j, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, aL, aM, f0, aN int64
	var f1, f2, f3, f4, f5, f6, f7, aO, aP, f8, f9, G, ga, aQ, gb, gc int64
	var gd, ge, aR, gf, gg, gh, gi, gj, gk, gl, gm, k, gn, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, aS, aT int64
	var gG, aU, gH, gI, gJ, gK, gL, H, gM, aV, gN, gO, gP, gQ, gR, gS int64
	var aW, aX, gT, gU, I, gV, aY, gW, gX, gY, gZ, l, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, aZ, a0 int64
	var hi, a1, hj, hk, hl, hm, hn, J, ho, hp, hq, K, hr, hs, ht, hu int64
	var hv, a2, a3, hw, hx, a4, a5, hy, hz, a6, a7, hA, hB, a8, a9, hC int64
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, ba, d, bb, bc, h4 int64
	var h5 int64
	var bd, be, h6, bf, bg, h7, bh, bi, h8, h9, bj, bk, ia, bl, bm, ib float64
	var ic, n, id, ie, ig, ih, o, ii, ij, bn, bo, bp, bq, ik, il, br float64
	var bs, bt, bu, p, im, bv, bw, bx, by, in float64
	_, _ = ci, cn
	bz = m.G0
	a = bz - 4624
	m.G0 = a
	if 33030144 <= uint32(a+2576) {
		goto y
	}
	bA = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bA-(a+2576)) < 131073 {
		goto y
	}
	Fn1437(m, a+2576)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
y:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = c
	c8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c9
	Fn595(m, a+2560, l1, a+1984)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	if 1 < uint64(ad+-1) {
		goto Q
	}
	bd = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto z
	}
b:
	ba = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(b, uint32(l0))) = ba
	m.G0 = a + 4624
	return
a:
	return
e:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = d
	bb = 4684567421552427008
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bb
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	Fn1519(m, a+2096, a+288, a+272, a+256, a+240)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = h5
	Fn3712(m, a+224)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dd
	Fn3826(m, a+2256, a+1952, 146200, 1190024)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	h6 = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	C = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = C
	*(*float64)(unsafe.Add(b, uint32(l2))) = h6
	if 1 < uint64(C+-1) {
		goto R
	}
	bf = *(*float64)(unsafe.Add(b, uint32(l2)))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto A
	}
	goto b
Q:
	if ad == 0 {
		goto b
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = db
	bD = Fn3700(m, a+1968)
	b = m.M
	if bD == 0 {
		goto b
	}
	goto z
A:
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	q = e + l1
	ae = int64(*(*uint8)(unsafe.Add(b, uint32(q)+1232)))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = ae
	h7 = *(*float64)(unsafe.Add(b, uint32(q)+1224))
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = h7
	dg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ae
	Fn2481(m, a+2512, a+1920, a+1904)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	if 1 < uint64(af+-1) {
		goto S
	}
	bh = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto f
	}
B:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = do
	Fn3826(m, a+2256, a+1872, 146200, 1190096)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	h8 = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = dp
	*(*float64)(unsafe.Add(b, uint32(l2))) = h8
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dr
	Fn3826(m, a+2528, a+1856, 86568, 1190168)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dt
	bK = Fn3806(m, a+1840, 46760, 5)
	b = m.M
	if bK != 0 {
		goto T
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dv
	bL = Fn3806(m, a+208, 149792, 8)
	b = m.M
	if bL != 0 {
		goto U
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dx
	bM = Fn3806(m, a+112, 148976, 6)
	b = m.M
	if bM == 0 {
		goto b
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dz
	Fn3826(m, a+2256, a+96, 3152, 1194344)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = t
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = ag
	if t == 0 {
		goto b
	}
	if t != 7 {
		goto V
	}
	h9 = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	if base.I32_trunc_sat_f64_u(h9) == 0 {
		goto b
	}
V:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dB
	Fn3826(m, a+2256, a+80, 120408, 1195064)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = D
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = dC
	if 1 < uint64(D+-1) {
		goto W
	}
	bj = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	bk = float64(0)
	v = base.F64_gt(bj, bk) | base.F64_lt(bj, bk)
C:
	u = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_s(v)
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = u
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = an
	eM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	eN = *(*int64)(unsafe.Add(b, uint32(l2)))
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eQ
	*(*int64)(unsafe.Add(b, uint32(a))) = an
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eM
	Fn445(m, a+2256, l1, a+48, a+32, a+16, a)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
R:
	if C == 0 {
		goto b
	}
	de = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = de
	df = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = df
	bF = Fn3700(m, a+1936)
	b = m.M
	if bF == 0 {
		goto b
	}
	goto A
f:
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = 0
	goto B
S:
	if af == 0 {
		goto f
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dk
	bH = Fn3700(m, a+1888)
	b = m.M
	if bH != 0 {
		goto B
	}
	goto f
g:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ao
	ap = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ap
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ao
	Fn428(m, a+2256, l1, a+1488, a+1472)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ar
	Fn3826(m, a+2256, a+1456, 154976, 1192472)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = as
	w = base.I32_wrap_i64(E)
	if w < 6 {
		goto h
	}
	if base.B2i32(L == 0)&base.B2i32(w == 7) != 0 {
		goto h
	}
	if w|128 == 195 {
		goto h
	}
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = au
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = eU
	av = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = au
	Fn1775(m, a+2448, a+1440, a+1424)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
X:
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ax
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = eY
	Fn1720(m, a+2256, a+1408, a+1392)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ay
	Fn330(m, a+2416, l1, a+1376)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+2424))
	if x < 6 {
		goto i
	}
	ib = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ib) == 0) != 0 {
		goto i
	}
	if x|128 == 195 {
		goto i
	}
	aA = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aB
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = e0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aB
	Fn1775(m, a+2256, a+1360, a+1344)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = e2
Y:
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aC
	aD = 4684565772284985344
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aC
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = e6
	Fn1720(m, a+2384, a+1328, a+1312)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(a)+2392))
	if y < 6 {
		goto j
	}
	ic = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ic) == 0) != 0 {
		goto j
	}
	if y|128 == 195 {
		goto j
	}
	aE = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aE
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aF
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aF
	Fn1775(m, a+2256, a+1296, a+1280)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fa
Z:
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aG
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fe
	aH = 4684566596918706176
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aG
	Fn1720(m, a+2352, a+1264, a+1248)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fk
	Fn2474(m, a+2256, a+1232, a+1216, a+1200)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aI
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fl
	f = base.I32_wrap_i64(aI)
	ci = base.B2i32(f != 72)
	n = float64(0)
aa:
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = n
	aJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aJ
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = fm
	if f != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = 1
	id = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	cj = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(id))))
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(cj)
ac:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	if fr != 1 {
		goto D
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	if fs != 1 {
		goto D
	}
	ie = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	ig = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	if base.F64_lt(ie, ig) == 0 {
		goto E
	}
ad:
	if f != 72 {
		goto ae
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto F
	}
	h = base.I32_trunc_sat_f64_u(n)
af:
	if 2147483646 < uint32(h) {
		goto G
	}
	if base.F64_ne(n, base.F64_convert_i32_u(h)) != 0 {
		goto G
	}
	il = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	T = base.I32_trunc_sat_f64_u(il)
	z = e + T
	cE = *(*int32)(unsafe.Add(b, uint32(z)))
	if uint32(cE) <= uint32(h) {
		goto k
	}
	cF = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(cF) <= uint32(h) {
		goto k
	}
	cG = *(*int32)(unsafe.Add(b, uint32(z)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+cG+h<<3)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = k
l:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aT
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = gG
	if base.I32_wrap_i64(aT) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(T)
	aU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aU
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gH
	Fn2167(m, a+2256, a+784, h)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = gJ
ah:
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gL
m:
	H = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = H
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = gM
	aV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	br = *(*float64)(unsafe.Add(b, uint32(l2)))
	bs = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	if H != 1 {
		goto ai
	}
	if aV != 1 {
		goto d
	}
	if base.F64_ne(bs, br) != 0 {
		goto d
	}
c:
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = h3
	in = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	n = base.F64_add(in, float64(1))
	goto aa
W:
	if base.B2i32(D == 0) == 0 {
		goto aj
	}
	v = 0
	goto C
U:
	ey = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eB
	Fn3826(m, a+2256, a+192, 3152, 1194200)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eF
	Fn3826(m, a+2256, a+176, 101232, 1194272)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = am
	eG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = al
	Fn446(m, a+2256, l1, a+160, a+144, a+128)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
T:
	dD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = dG
	Fn3826(m, a+2496, a+1824, 3152, 1191680)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dK
	Fn3826(m, a+2464, a+1808, 101232, 1191752)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dO
	Fn3826(m, a+2432, a+1792, 101232, 1191824)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dS
	Fn3826(m, a+2400, a+1776, 119456, 1191896)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dW
	Fn3826(m, a+2368, a+1760, 119712, 1191968)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = d0
	Fn3826(m, a+2336, a+1744, 86568, 1192040)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d2
	Fn3826(m, a+2320, a+1728, 368, 1192112)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ei
	Fn442(m, a+2256, l1, a+1712, a+1696, a+1680, a+1664, a+1648, a+1632, a+1616, a+1600)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ek
	Fn3826(m, a+2256, a+1584, 368, 1192184)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ah
	el = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = em
	Fn3826(m, a+2256, a+1568, 86568, 1192256)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aj
	bZ = Fn3806(m, a+1552, 100744, 5)
	b = m.M
	if bZ == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	if E == 0 {
		goto b
	}
	ia = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	L = base.I32_trunc_sat_f64_u(ia)
	if E != 7 {
		goto ak
	}
	if L == 0 {
		goto b
	}
ak:
	en = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = eo
al:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eq
	Fn3826(m, a+2256, a+1536, 148168, 1192328)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = F
	er = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = er
	if 1 < uint64(F+-1) {
		goto am
	}
	bl = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto g
	}
an:
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ev
	Fn3826(m, a+2480, a+1504, 148168, 1192400)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ex
	goto al
am:
	if F == 0 {
		goto g
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = et
	b1 = Fn3700(m, a+1520)
	b = m.M
	if b1 == 0 {
		goto g
	}
	goto an
aj:
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eL
	b6 = Fn3700(m, a+64)
	b = m.M
	v = b6
	goto C
h:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = eW
	goto X
i:
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = e4
	goto Y
j:
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fc
	goto Z
ab:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fo
	Fn2475(m, a+2256, a+1184)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = fq
	goto ac
E:
	ih = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	N = base.I32_trunc_sat_f64_u(ih)
	r = e + N
	cn = base.B2i32(f != 72)
	o = float64(0)
ao:
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = o
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aK
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = fx
	if f != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = 1
	co = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(co)
aq:
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	if fC != 1 {
		goto H
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	if fD != 1 {
		goto H
	}
	ii = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	ij = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	if base.F64_lt(ii, ij) != 0 {
		goto I
	}
	goto b
D:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fw
	cl = Fn3820(m, a+1168, a+1152)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == -1 {
		goto ad
	}
	goto E
ap:
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fz
	Fn2475(m, a+2256, a+1136)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = fB
	goto aq
I:
	if f != 72 {
		goto ar
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto J
	}
	g = base.I32_trunc_sat_f64_u(o)
as:
	if 2147483646 < uint32(g) {
		goto K
	}
	if base.F64_ne(o, base.F64_convert_i32_u(g)) != 0 {
		goto K
	}
	cs = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(cs) <= uint32(g) {
		goto n
	}
	ct = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(ct) <= uint32(g) {
		goto n
	}
	cu = *(*int32)(unsafe.Add(b, uint32(r)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+cu+g<<3)))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = j
o:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aM
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = f0
	if base.I32_wrap_i64(aM) != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_u(N)
	aN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aN
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = f1
	Fn2167(m, a+2256, a+992, g)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = f3
au:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = f5
p:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = f7
	Fn3826(m, a+2256, a+976, 119904, 1193192)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aO
	f8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = f9
	Fn3826(m, a+2256, a+960, 119904, 1193264)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = G
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ga
	bn = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	bo = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	if aQ != 1 {
		goto av
	}
	s = base.B2i32(G == 1) & base.F64_eq(bn, bo)
L:
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_s(s)
	if s == 0 {
		goto M
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if 1 < uint64(aR+-1) {
		goto aw
	}
	bp = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		goto q
	}
ax:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gi
	Fn441(m, a+2256, l1, a+896)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
ay:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = gk
M:
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gm
	ik = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	o = base.F64_add(ik, float64(1))
	goto ao
H:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fH
	cq = Fn3820(m, a+1120, a+1104)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != -1 {
		goto b
	}
	goto I
n:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aL
	goto o
ar:
	if f&-129 != 67 {
		goto az
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fR
	Fn1689(m, a+2256, a+1056, a+1040)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fT
	goto p
J:
	if base.F64_gt(o, float64(0)) != 0 {
		goto aA
	}
	O = 0
aB:
	g = O
	goto as
aA:
	O = -1
	goto aB
K:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fL
	Fn2481(m, a+2256, a+1024, a+1008)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fN
	goto p
at:
	if j&4398046511104 != 0 {
		P = a + 2256
		*(*int64)(unsafe.Add(b, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
az:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fX
	Fn2481(m, a+2256, a+1088, a+1072)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fZ
	goto p
av:
	Q = base.I32_wrap_i64(G)
	R = base.I32_wrap_i64(aQ)
	if R&-129 != 67 {
		goto aC
	}
	if Q&-129 == 67 {
		gb = *(*int64)(unsafe.Add(b, uint32(a)+2456))
		*(*int64)(unsafe.Add(b, uint32(a)+952)) = gb
		gc = *(*int64)(unsafe.Add(b, uint32(a)+2448))
		*(*int64)(unsafe.Add(b, uint32(a)+944)) = gc
		gd = *(*int64)(unsafe.Add(b, uint32(a)+2416))
		*(*int64)(unsafe.Add(b, uint32(a)+928)) = gd
		ge = *(*int64)(unsafe.Add(b, uint32(a)+2424))
		*(*int64)(unsafe.Add(b, uint32(a)+936)) = ge
		cB = Fn3807(m, a+944, a+928)
		b = m.M
		s = cB
		goto L
	}
aC:
	if R != Q {
		*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 2
		*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 0
		goto M
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(bn) == base.I32_trunc_sat_f64_u(bo))
	goto L
q:
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 0
	goto ay
aw:
	if aR == 0 {
		goto q
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gg
	cC = Fn3700(m, a+912)
	b = m.M
	if cC != 0 {
		goto ax
	}
	goto q
k:
	aS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aS
	goto l
ae:
	if f&-129 != 67 {
		goto aD
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = gx
	Fn1689(m, a+2256, a+848, a+832)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gz
	goto m
F:
	if base.F64_gt(n, float64(0)) != 0 {
		goto aE
	}
	S = 0
aF:
	h = S
	goto af
aE:
	S = -1
	goto aF
G:
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gr
	Fn2481(m, a+2256, a+816, a+800)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gt
	goto m
ag:
	if k&4398046511104 != 0 {
		U = a + 2256
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
aD:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gD
	Fn2481(m, a+2256, a+880, a+864)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gF
	goto m
d:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gS
	Fn3826(m, a+2256, a+736, 119904, 1192544)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aW
	gT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gU
	Fn3826(m, a+2256, a+720, 119904, 1192616)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = I
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = gV
	bt = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	bu = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if aY != 1 {
		goto aG
	}
	if I != 1 {
		goto c
	}
	if base.F64_eq(bt, bu) != 0 {
		goto r
	}
	goto c
ai:
	V = base.I32_wrap_i64(aV)
	W = base.I32_wrap_i64(H)
	if W&-129 != 67 {
		goto aH
	}
	if V&-129 == 67 {
		goto aI
	}
aH:
	if W != V {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bs) != base.I32_trunc_sat_f64_u(br) {
		goto d
	}
	goto c
aI:
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gQ
	cL = Fn3807(m, a+768, a+752)
	b = m.M
	if cL != 0 {
		goto c
	}
	goto d
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = base.F64_convert_i32_u(l1)
	A = int32(*(*uint8)(unsafe.Add(b, uint32(q)+1232)))
	p = *(*float64)(unsafe.Add(b, uint32(q)+1224))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = base.I64_extend_i32_u(A) & 255
	Z = *(*int32)(unsafe.Add(b, uint32(a)+2312))
	if Z != 72 {
		goto aJ
	}
	if A&255 != 1 {
		goto s
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto N
	}
	i = base.I32_trunc_sat_f64_u(p)
aK:
	if 2147483646 < uint32(i) {
		goto O
	}
	if base.F64_ne(p, base.F64_convert_i32_u(i)) != 0 {
		goto O
	}
	im = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	ab = base.I32_trunc_sat_f64_u(im)
	B = e + ab
	cP = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(cP) <= uint32(i) {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(cQ) <= uint32(i) {
		goto t
	}
	cR = *(*int32)(unsafe.Add(b, uint32(B)+4))
	l = *(*int64)(unsafe.Add(b, uint32(e+cR+i<<3)))
	if l == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(l) {
		goto aL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = l
u:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = a0
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = hi
	if base.I32_wrap_i64(a0) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = base.F64_convert_i32_u(ab)
	a1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a1
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = hj
	Fn2167(m, a+2256, a+576, i)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = hl
aM:
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = hn
v:
	J = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = J
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ho
	if 1 < uint64(J+-1) {
		goto aN
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto w
	}
P:
	K = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = K
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = hr
	if 1 < uint64(K+-1) {
		goto aO
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto x
	}
	goto e
aG:
	X = base.I32_wrap_i64(I)
	Y = base.I32_wrap_i64(aY)
	if Y&-129 != 67 {
		goto aP
	}
	if X&-129 == 67 {
		goto aQ
	}
aP:
	if Y != X {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bt) == base.I32_trunc_sat_f64_u(bu) {
		goto r
	}
	goto c
aQ:
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gZ
	cO = Fn3807(m, a+704, a+688)
	b = m.M
	if cO == 0 {
		goto c
	}
	goto r
t:
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aZ
	goto u
s:
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = hf
	Fn2481(m, a+2256, a+640, a+624)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = hh
	goto v
aJ:
	if Z&-129 != 67 {
		goto s
	}
	if A&255 != 1 {
		goto s
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = g9
	Fn1689(m, a+2256, a+672, a+656)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = hb
	goto v
N:
	if base.F64_gt(p, float64(0)) != 0 {
		goto aR
	}
	aa = 0
aS:
	i = aa
	goto aK
aR:
	aa = -1
	goto aS
O:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g3
	Fn2481(m, a+2256, a+608, a+592)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = g5
	goto v
aL:
	if l&4398046511104 != 0 {
		ac = a + 2256
		*(*int64)(unsafe.Add(b, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto u
w:
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = 0
	goto P
aN:
	if J == 0 {
		goto w
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = hq
	cW = Fn3700(m, a+560)
	b = m.M
	if cW != 0 {
		goto P
	}
	goto w
x:
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = hv
	Fn3826(m, a+2256, a+528, 3152, 1192688)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = a2
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = hx
	Fn3826(m, a+2256, a+512, 101232, 1192760)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = a4
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = hz
	Fn3826(m, a+2256, a+496, 101232, 1192832)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a6
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = hB
	Fn3826(m, a+2256, a+480, 119456, 1192904)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = a8
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = hD
	Fn3826(m, a+2256, a+464, 119712, 1192976)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = hH
	Fn3826(m, a+2256, a+448, 86568, 1193048)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = hL
	Fn3826(m, a+2272, a+432, 368, 1193120)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h1
	Fn442(m, a+2256, l1, a+416, a+400, a+384, a+368, a+352, a+336, a+320, a+304)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto c
aO:
	if K == 0 {
		goto e
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ht
	cX = Fn3700(m, a+544)
	b = m.M
	if cX == 0 {
		goto e
	}
	goto x
	goto x
}
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b8, b, b9, ca, cb, c, s, cc, t, f, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, P, cu, Q, cv, cw int32
	var u, l, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, R, cO, cP, cQ, cR, S, cS, T, U, V, cT, W, X int32
	var Y, cU, cV, cW, cX, cY, cZ, c0, Z, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, aa, dk, dl, dm int32
	var dn, do, ab, ac, ad, ae, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, af, dA, ag, ah, ai, dB, aj, ak, dC, al, am, dD, dE, an, dF int32
	var dG, dH, ao, dI, y, dJ, ap, g, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, aq, d2, h, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep int32
	var d, ar, as, eq, er, at, au, es, et, av, aw, eu, ev, ax, ay, ew int64
	var ex, az, aA, ey, ez, aB, aC, eA, eB, aD, aE, eC, eD, aF, aG, eE int64
	var eF, aH, aI, eG, eH, aJ, eI, eJ, eK, eL, aK, aL, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, aM, aN, eW, eX, eY, eZ, aO, aP, aQ, e0 int64
	var e1, e2, e3, e4, e5, aR, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, aS, fk, fl, fm, fn, fo, aT, aU, fp, fq, fr, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, i, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, aV, aW, fR, fS, fT, fU, aX int64
	var aY, aZ, a0, fV, fW, a1, a2, fX, fY, z, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, a3, a4, ge, gf, gg, gh, a5 int64
	var a6, gi, gj, a7, a8, a9, ba, bb, bc, gk, gl, A, gm, gn, gp, gq int64
	var B, gr, gs, gt, gu, gv, C, D, bd, be, gw, gx, gy, gz, gA, gB int64
	var gC, gD, gE, gF, bf, bg, bh, bi, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, bj, bk, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, bl, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, bm, bn, hq, hr, bo, hs, bp int64
	var ht, hu, hv, hw, bq, br, hx, hy, hz, hA, E, hB, hC, hD, bs, bt int64
	var hE, hF, hG, hH, F, hI, hJ, hK, hL, hM, bu, bv, hN, hO, hP, hQ int64
	var hR, hS, G, hT, hU, hV, bw, hW, hX, H, bx, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, by int64
	var v, q, ie, ig, r, bz, bA, ih, I, bB, n, bC, J, bD, ii, j float64
	var bE, K, bF, ij, bG, ik, il, bH, bI, bJ, bK, w, bL, bM, bN, im float64
	var bO, bP, o, bQ, L, bR, in, io, e, bS, p, bT, N, bU, ip, k float64
	var bV, O, bW, iq, bX, bY, bZ, b0, b1, b2, ir, b3, b4, x, b5, b6 float64
	var is, it, b7, iu float64
	_, _ = cx, cy
	b8 = m.G0
	b = b8 - 4624
	m.G0 = b
	if 33030144 <= uint32(b+2528) {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b9-(b+2528)) < 131073 {
		goto o
	}
	Fn1437(m, b+2528)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
o:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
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
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	c = cb + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = -4615739258092021350
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = uint8(cc)
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	ar = base.I64_extend_i32_u(t)
	if ar&127 != 67 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(q)
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	if cd != f {
		goto y
	}
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = ce
y:
	cf = *(*int32)(unsafe.Add(a, _consts[8]))
	if cf != f {
		goto z
	}
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = cg
z:
	ch = *(*int32)(unsafe.Add(a, _consts[10]))
	if ch != f {
		goto A
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = ci
A:
	cj = *(*int32)(unsafe.Add(a, _consts[12]))
	if cj != f {
		goto B
	}
	ck = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = ck
B:
	cl = *(*int32)(unsafe.Add(a, _consts[14]))
	if cl != f {
		goto C
	}
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = cm
C:
	cn = *(*int32)(unsafe.Add(a, _consts[16]))
	if cn != f {
		goto D
	}
	co = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = co
D:
	cp = *(*int32)(unsafe.Add(a, _consts[18]))
	if cp != f {
		goto E
	}
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = cq
E:
	cr = *(*int32)(unsafe.Add(a, _consts[20]))
	if cr != f {
		goto p
	}
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = cs
p:
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = uint8(ct)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = int64(-9223372036854775807 - 1)
	ie = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	as = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = as
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	cu = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(cu)
	Fn3743(m, l1)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	cv = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(cv)
	ig = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = as
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = er
	Fn3826(m, b+2512, b+1984, 86328, 1280672)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	at = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if at != 1 {
		goto F
	}
	if base.F64_eq(r, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(r, float64(11)) != 0 {
		goto c
	}
	if base.F64_eq(r, float64(14)) != 0 {
		goto c
	}
	if base.F64_ne(r, float64(15)) != 0 {
		goto f
	}
c:
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ha
	Fn3826(m, b+2480, b+464, 5712, 1280744)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	in = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = in
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bl
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	Fn57(m, b+4608, l1, b+448, b+432, b+416)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hh
	Fn3826(m, b+4608, b+400, 145080, 1280600)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = hj
G:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if dw != 7 {
		goto H
	}
	io = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if base.I32_trunc_sat_f64_u(io) == 0 {
		goto b
	}
H:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hn
	Fn500(m, b+4592, l1, b+384, b+368)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hp
	Fn3826(m, b+4592, b+352, 148128, 1282256)
	a = m.M
	dy = m.ExcPending
	if dy == 0 {
		bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
		bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bn
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bn
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bm
		goto G
	}
a:
	return
b:
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hr
	Fn3826(m, b+4608, b+336, 122232, 1282184)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bo
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hs
	bp = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bp
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = e
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bp
	bS = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = base.I64_extend_i32_u(af) & 255
	if bo == 1 {
		ag = b + 2512
		goto I
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hu
	Fn1533(m, b+4608, b+320)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ag = b + 4608
I:
	p = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
K:
	if af&255 == 1 {
		k = bS
		goto L
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hw
	Fn1533(m, b+4592, b+304)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ip = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	k = ip
L:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	al = 1
	iq = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	am = base.B2i32(dC != al) | base.F64_ne(iq, base.F64_convert_i32_s(ak&ai))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(am)
	if am != al {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	bX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bX
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = br
	if bq != br {
		goto P
	}
	an = base.F64_ge(bX, float64(0))
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(an)
O:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = E
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hB
	if 1 < uint64(E+-1) {
		goto R
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto q
	}
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = F
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hI
	if 1 < uint64(F+-1) {
		goto S
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto r
	}
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = G
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hT
	if 1 < uint64(G+-1) {
		goto T
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto s
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.I64_extend_i32_u(s) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 0
	if s&255 != 1 {
		goto U
	}
	if base.F64_ge(v, float64(0)) == 0 {
		goto d
	}
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = uint8(ek)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = v
d:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ar & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 0
	if t&255 != 1 {
		goto V
	}
	if base.F64_ge(q, float64(0)) == 0 {
		goto e
	}
	en = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = uint8(en)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = q
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = ie
	if uint32(P&255) < 3 {
		goto W
	}
	Fn3743(m, l1)
	a = m.M
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = ig
	if uint32(Q&255) < 3 {
		goto X
	}
	Fn3743(m, l1)
	a = m.M
X:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	m.G0 = b + 4624
	return
f:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = au
	es = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = et
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = au
	cz = Fn3824(m, b+1968, b+1952)
	a = m.M
	if cz != 0 {
		goto Y
	}
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aw
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ev
	ax = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aw
	cA = Fn3824(m, b+1728, b+1712)
	a = m.M
	if cA != 0 {
		goto Z
	}
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ay
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ex
	az = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ay
	cB = Fn3824(m, b+1472, b+1456)
	a = m.M
	if cB != 0 {
		goto j
	}
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aA
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ez
	aB = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aA
	cC = Fn3824(m, b+1232, b+1216)
	a = m.M
	if cC != 0 {
		goto aa
	}
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aC
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eB
	aD = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aC
	cD = Fn3824(m, b+1184, b+1168)
	a = m.M
	if cD != 0 {
		goto ab
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aE
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eD
	aF = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aE
	cE = Fn3824(m, b+864, b+848)
	a = m.M
	if cE != 0 {
		goto ac
	}
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aG
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eF
	aH = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aG
	cF = Fn3824(m, b+752, b+736)
	a = m.M
	if cF != 0 {
		goto ad
	}
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aI
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eH
	aJ = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aI
	cG = Fn3824(m, b+576, b+560)
	a = m.M
	if cG == 0 {
		goto ae
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eL
	Fn3826(m, b+4608, b+544, 5712, 1282112)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	Fn484(m, b+4608, l1, b+528, b+512)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
ae:
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eR
	Fn63(m, b+4608, l1, b+496, b+480)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
F:
	u = base.I32_trunc_sat_f64_u(r)
	l = base.I32_wrap_i64(at)
	cx = base.B2i32(l != 1)
	if l != 1 {
		goto af
	}
	if u == 0 {
		goto c
	}
af:
	if l != 1 {
		goto ag
	}
	if u == 11 {
		goto c
	}
ag:
	cy = base.B2i32(l != 1)
	if l != 1 {
		goto ah
	}
	if u == 14 {
		goto c
	}
ah:
	if l != 1 {
		goto f
	}
	if u == 15 {
		goto c
	}
	goto f
ad:
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dl != 9 {
		goto ai
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gL
	Fn2006(m, b+4608, b+704)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gN
aj:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if gS == 1 {
		ab = b + 2496
		goto ak
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gU
	Fn1533(m, b+4608, b+688)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	ab = b + 4608
ak:
	o = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	ae = ad & 18874368
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(ae)
	if ae == 0 {
		goto an
	}
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gW
	Fn494(m, b+4608, l1, b+672)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
an:
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g0
	Fn3826(m, b+4608, b+656, 5712, 1282040)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bk
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	Fn484(m, b+4608, l1, b+640, b+624)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g6
	Fn63(m, b+4608, l1, b+608, b+592)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
ac:
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gF
	Fn3826(m, b+4608, b+832, 148144, 1281896)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bg
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bh
	bi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bf
	aa = Fn3824(m, b+816, b+800)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_s(aa)
	if aa == 0 {
		goto b
	}
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gJ
	Fn63(m, b+4608, l1, b+784, b+768)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
ab:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gd
	Fn3826(m, b+4608, b+1152, 5712, 1281536)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = a4
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a3
	Fn484(m, b+4608, l1, b+1136, b+1120)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gh
	Fn3826(m, b+4608, b+1104, 146200, 1281608)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a5
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gj
	Fn3826(m, b+4608, b+1088, 148144, 1281680)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = a8
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a9
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a7
	db = Fn3824(m, b+1072, b+1056)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	if db != 0 {
		goto ao
	}
	w = float64(1)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = w
	bL = float64(0)
	if base.F64_gt(w, bL)|base.F64_lt(w, bL) != 0 {
		goto aq
	}
	bb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bb
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bb
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gl
	dc = Fn3824(m, b+1040, b+1024)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_s(dc)
aq:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = A
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gm
	if 1 < uint64(A+-1) {
		goto ar
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto k
	}
t:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = B
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gr
	if 1 < uint64(B+-1) {
		goto as
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto l
	}
u:
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gD
	Fn63(m, b+4608, l1, b+896, b+880)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto b
aa:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f9
	Fn488(m, b+4608, l1, b+1200)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
j:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fQ
	Fn3826(m, b+4608, b+1440, 5712, 1281320)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aW
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aV
	Fn484(m, b+4608, l1, b+1424, b+1408)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fU
	Fn3826(m, b+4608, b+1392, 86328, 1281392)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aY
	aZ = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aX
	Z = Fn3824(m, b+1376, b+1360)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	if Z != 0 {
		goto at
	}
	bH = float64(1)
au:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bH
	if Z != 0 {
		goto av
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fW
	Fn3826(m, b+2464, b+1344, 86328, 1281464)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a1
	a2 = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a1
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fY
	c2 = Fn3824(m, b+1328, b+1312)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	if c2 != 0 {
		goto aw
	}
	bI = float64(1)
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bI
av:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = z
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fZ
	if 1 < uint64(z+-1) {
		goto ay
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		goto m
	}
v:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f7
	Fn63(m, b+4608, l1, b+1264, b+1248)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
Z:
	aS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aS
	I = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = I
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	bB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = base.I64_extend_i32_u(S) & 255
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fk == 1 {
		T = l3
		goto az
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fm
	Fn1533(m, b+4608, b+1696)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	T = b + 4608
az:
	n = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aB:
	if S&255 == 1 {
		j = bB
		goto aC
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fo
	Fn1533(m, b+4592, b+1680)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ii = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	j = ii
aC:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aE:
	ij = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ij
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_s(X & V)
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aT
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aU
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fq
	Y = Fn3824(m, b+1664, b+1648)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	if Y != 0 {
		goto aF
	}
	bG = float64(1)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bG
	if Y != 0 {
		goto j
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = I
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	ik = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fv
	Fn3826(m, b+2368, b+1632, 146200, 1281104)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fz
	Fn3826(m, b+4608, b+1616, 86568, 1281176)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fA
	il = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = il
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fC
	Fn3826(m, b+2320, b+1600, 158616, 1281248)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = i
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i
	Fn467(m, b+4608, l1, b+1584, b+1568, b+1552, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto j
Y:
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eV
	Fn3826(m, b+4608, b+1936, 5712, 1280816)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aN
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aM
	Fn484(m, b+4608, l1, b+1920, b+1904)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eZ
	Fn3826(m, b+2496, b+1888, 146200, 1280888)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aO
	Fn3826(m, b+4608, b+1872, 161176, 1280960)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aQ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = e0
	R = base.I32_wrap_i64(aQ)
	if R != 33 {
		goto aH
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e2
	Fn1906(m, b+2144, b+1856)
	a = m.M
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e4
	cO = Fn3806(m, b+1840, 26696, 8)
	a = m.M
	bA = base.F64_convert_i32_s(cO)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bA
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e5
	aR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aR
	ih = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.F64_eq(ih, float64(0)) != 0 {
		goto aJ
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e9
	Fn3826(m, b+2416, b+1824, 5712, 1281032)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ff
	Fn483(m, b+4608, l1, b+1808, b+1792, b+1776)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
aJ:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fj
	Fn63(m, b+4608, l1, b+1760, b+1744)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
aH:
	if R == 6 {
		goto aK
	}
	bz = float64(0)
aL:
	bA = bz
	goto aI
aK:
	bz = float64(1)
	goto aL
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		U = 0
		goto aM
	}
	bC = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bC)), n)
	if base.F64_lt(J, float64(0)) != 0 {
		goto aN
	}
	bD = J
aO:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bD))
aM:
	V = U
	goto aB
aN:
	bD = base.F64_add(J, bC)
	goto aO
aD:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		W = 0
		goto aP
	}
	bE = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bE)), j)
	if base.F64_lt(K, float64(0)) != 0 {
		goto aQ
	}
	bF = K
aR:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bF))
aP:
	X = W
	goto aE
aQ:
	bF = base.F64_add(K, bE)
	goto aR
aF:
	bG = float64(0)
	goto aG
at:
	bH = float64(0)
	goto au
aw:
	bI = float64(0)
	goto ax
m:
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f3
	Fn488(m, b+4608, l1, b+1280)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto v
ay:
	if z == 0 {
		goto m
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f1
	c3 = Fn3700(m, b+1296)
	a = m.M
	if c3 != 0 {
		goto v
	}
	goto m
ao:
	w = float64(0)
	goto ap
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(l1)
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	im = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gq
	goto t
ar:
	if A == 0 {
		goto k
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gp
	dd = Fn3700(m, b+1008)
	a = m.M
	if dd != 0 {
		goto t
	}
	goto k
l:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gv
	Fn3826(m, b+4608, b+976, 148168, 1281752)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = C
	Fn3826(m, b+2384, b+960, 148184, 1281824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bd
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gz
	Fn2474(m, b+4608, b+944, b+928, b+912)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto u
as:
	if B == 0 {
		goto l
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gt
	de = Fn3700(m, b+992)
	a = m.M
	if de != 0 {
		goto u
	}
	goto l
ai:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gP
	Fn3826(m, b+4608, b+720, 48512, 1281968)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gR
	goto aj
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ac = 0
		goto aS
	}
	bQ = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bQ)), o)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aT
	}
	bR = L
aU:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bR))
aS:
	ad = ac
	goto am
aT:
	bR = base.F64_add(L, bQ)
	goto aU
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ah = 0
		goto aV
	}
	bT = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bT)), p)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aW
	}
	bU = N
aX:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
aV:
	ai = ah
	goto K
aW:
	bU = base.F64_add(N, bT)
	goto aX
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aj = 0
		goto aY
	}
	bV = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bV)), k)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aZ
	}
	bW = O
a0:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
aY:
	ak = aj
	goto N
aZ:
	bW = base.F64_add(O, bV)
	goto a0
P:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hA
	dD = Fn3820(m, b+288, b+272)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	an = base.B2i32(dD < 1)
	goto Q
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = e
	b0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b0
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bt
	if bs != bt {
		goto a1
	}
	ao = base.F64_ge(b0, float64(0))
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(ao)
	goto g
R:
	if E == 0 {
		goto g
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hD
	dF = Fn3700(m, b+256)
	a = m.M
	if dF == 0 {
		goto g
	}
	goto q
a1:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hH
	dG = Fn3820(m, b+240, b+224)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ao = base.B2i32(dG < 1)
	goto a2
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	ir = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(y) & 255
	if 1 < uint32((y+-1)&255) {
		goto a3
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		goto n
	}
w:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hS
	goto h
S:
	if F == 0 {
		goto h
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hK
	dI = Fn3700(m, b+208)
	a = m.M
	if dI == 0 {
		goto h
	}
	goto r
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = e
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	bu = base.I64_extend_i32_u(ap)
	bv = bu & 255
	x = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if bu&127 != 67 {
		goto a4
	}
	g = base.I32_trunc_sat_f64_u(x)
	dK = *(*int32)(unsafe.Add(a, _consts[6]))
	if dK != g {
		goto a5
	}
	dL = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dL
a5:
	dM = *(*int32)(unsafe.Add(a, _consts[8]))
	if dM != g {
		goto a6
	}
	dN = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = dN
a6:
	dO = *(*int32)(unsafe.Add(a, _consts[10]))
	if dO != g {
		goto a7
	}
	dP = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dP
a7:
	dQ = *(*int32)(unsafe.Add(a, _consts[12]))
	if dQ != g {
		goto a8
	}
	dR = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dR
a8:
	dS = *(*int32)(unsafe.Add(a, _consts[14]))
	if dS != g {
		goto a9
	}
	dT = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dT
a9:
	dU = *(*int32)(unsafe.Add(a, _consts[16]))
	if dU != g {
		goto ba
	}
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = dV
ba:
	dW = *(*int32)(unsafe.Add(a, _consts[18]))
	if dW != g {
		goto bb
	}
	dX = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = dX
bb:
	dY = *(*int32)(unsafe.Add(a, _consts[20]))
	if dY != g {
		goto bc
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dZ
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = x
bd:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hQ
	d0 = Fn3820(m, b+176, b+160)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aq = base.B2i32(d0 == -1)
be:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(aq)
	goto w
a3:
	if y&255 == 0 {
		goto n
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hM
	dJ = Fn3700(m, b+192)
	a = m.M
	if dJ != 0 {
		goto w
	}
	goto n
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = x
	if ap&255 != 1 {
		goto bd
	}
	aq = base.F64_gt(x, float64(0.05))
	goto be
s:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = e
	bw = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bw
	is = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	it = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	hX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hX
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hW
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = is
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	if H&127 != 67 {
		goto x
	}
	h = base.I32_trunc_sat_f64_u(b7)
	d3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if d3 != h {
		goto bf
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = d4
bf:
	d5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if d5 != h {
		goto bg
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = d6
bg:
	d7 = *(*int32)(unsafe.Add(a, _consts[10]))
	if d7 != h {
		goto bh
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = d8
bh:
	d9 = *(*int32)(unsafe.Add(a, _consts[12]))
	if d9 != h {
		goto bi
	}
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = ea
bi:
	eb = *(*int32)(unsafe.Add(a, _consts[14]))
	if eb != h {
		goto bj
	}
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = ec
bj:
	ed = *(*int32)(unsafe.Add(a, _consts[16]))
	if ed != h {
		goto bk
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ee
bk:
	ef = *(*int32)(unsafe.Add(a, _consts[18]))
	if ef != h {
		goto bl
	}
	eg = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = eg
bl:
	eh = *(*int32)(unsafe.Add(a, _consts[20]))
	if eh != h {
		goto x
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ei
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = b7
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bx
	iu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = iu
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h5
	Fn362(m, b+4608, l1, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto i
T:
	if G == 0 {
		goto i
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hV
	d2 = Fn3700(m, b+144)
	a = m.M
	if d2 == 0 {
		goto i
	}
	goto s
U:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h9
	el = Fn3820(m, b+48, b+32)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if 0 < el {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = v
	if uint32(s&255) < 3 {
		goto d
	}
	Fn3743(m, l1)
	a = m.M
	goto d
V:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = id
	eo = Fn3820(m, b+16, b)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if 0 < eo {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = q
	if uint32(t&255) < 3 {
		goto e
	}
	Fn3743(m, l1)
	a = m.M
	goto e
}
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var T, b3, a, U, o, V, b4, b5, b6, W, p, b7, q, r, s, b8 int32
	var X, Y, b9, ca, Z, t, u, i, aa, cb, cc, ab, cd, ac, ce, ad int32
	var ae, c, af, cf, ag, cg, ch, ah, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, f, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, ai, cT int32
	var cU, cV, cW, aj, cX, cY, g, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, ak, df, dg, dh, di, dj, al, dk, dl int32
	var dm, dn, do, v, dp, dq, w, dr, ds, dt, du, dv, dw, dx, e, dy int32
	var dz, dA, dB, dC, dD, dE, dF, am, an, x, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, y, dP, dQ, dR, h, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, z, A, B, eb, ao int32
	var ap, C, aq, ar, ec, D, ed, ee int32
	var d, E, as, at, ef, eg, eh, ei, ej, ek, el, em, en, au, av, eo int64
	var ep, j, eq, aw, ax, er, es, ay, az, et, eu, aA, aB, ev, ew, aC int64
	var aD, ex, ey, aE, aF, ez, eA, aG, aH, eB, eC, aI, aJ, eD, eE, aK int64
	var aL, eF, eG, aM, aN, eH, eI, eJ, eK, l, aO, aP, aQ, aR, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aS, aT, aU, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, aV, aW, aX, fb, fc int64
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, aY, aZ, a0, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, n, a1, fD int64
	var fE, a2, a3, F, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, fW, fX, fY, a4, a5, G, fZ, f0, f1, f2, f3 int64
	var a6, a7, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, a8, a9, gn, gp, gq, gr, gs, gt, ba, bb, gu int64
	var gv, bc, gw, bd, be, gx, gy, gz, gA, gB, gC, bf, bg, gD, gE, gF int64
	var gG, gH, gI, bh, gJ, gK, bi, gL, gM, gN, gO, gP, gQ, gR, gS, bj int64
	var bk, bl, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, bm, g8, g9, ha, hb, hc, hd, bn, bo, bp, bq, he, hf, br, bs int64
	var bt, hg, hh, bu, hi, hj, hk, hl, hm, hn, bv, bw, ho, hp, hq, hr int64
	var hs, ht, bx, by, hu, hv, H, hw, bz, hx, hy, hz, hA, hB, hC, hD int64
	var hE, hF, hG, hH, hI, hJ, hK, hL, hM, I, hN, hO, hP, bA, bB, hQ int64
	var hR, J, k, hS, hT, hU, hV, K, hW, hX, hY, hZ, h0, bC, bD, h1 int64
	var h2, h3, h4, h5, h6, bE, bF, h7, h8, L, h9, bG, ia, ib, ic, id int64
	var ie, ig, ih, ii, ij, ik, N, O, il, im, in, io, ip, iq, ir, is int64
	var it int64
	var P, iu, iv, Q, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, iw, ix float64
	var iy, iz, bR, bS, bT, bU, bV, bW, bX, bY, iA, iB, iC, iD, bZ, b0 float64
	var b1, b2, iE, iF, iG, iH, iI, R, S, iJ float64
	_, _, _, _, _, _, _ = b8, ca, cb, ci, dl, dn, d8
	T = 0
	b3 = m.G0
	a = b3 - 5264
	m.G0 = a
	U = -1
	o = T
	V = T
J:
	if U == 1 {
		c = o
		af = V
		goto t
	}
	if 33030144 <= uint32(a+3200) {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(b4-(a+3200)) < 131073 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = o
	Fn1437(m, a+3200)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
u:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 37
	b6 = *(*int32)(unsafe.Add(b, _consts[1]))
	W = b6 + l1
	P = *(*float64)(unsafe.Add(b, uint32(W)+920))
	p = a + 3192
	E = int64(*(*uint8)(unsafe.Add(b, uint32(W)+928)))
	if E != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto v
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if b7 == 0 {
		goto K
	}
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = as
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = at
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = at
	ef = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = eg
	q = a + 1816
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if r < 6 {
		goto w
	}
	if r&2147483519 == 67 {
		goto w
	}
	iu = *(*float64)(unsafe.Add(b, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iu) != 0) != 0 {
		s = q
		goto L
	}
w:
	s = a + 1800
L:
	eh = *(*int64)(unsafe.Add(b, uint32(s)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(s)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ei
f:
	m.G0 = a + 5264
	return
M:
	is = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(l0))) = it
	goto f
a:
	eb = int32(m.ExcTag)
	ir = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eb == 0 {
		goto N
	}
	m.ExcPending = 1
O:
	return
t:
	if af != 0 {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ek
	Fn3826(m, a+3184, a+1592, 86328, 1151864)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 2
	iv = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	ag = base.B2i32(el == 1) & base.F64_eq(iv, float64(6))
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(ag)
	if ag != 1 {
		goto Q
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	em = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = en
	Fn3826(m, a+2896, a+1576, 5712, 1151936)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = av
Q:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ep
	Fn3826(m, a+2880, a+1560, 86328, 1152008)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = j
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = eq
	Q = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	if j != 1 {
		goto R
	}
	if base.F64_eq(Q, float64(26)) != 0 {
		goto d
	}
	if base.F64_ne(Q, float64(27)) != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gS
	Fn3826(m, a+2720, a+600, 86568, 1152296)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bk
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bk
	Fn777(m, a+2704, l1, a+584)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bl
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = gT
	if bl&4294967167 != 67 {
		goto S
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gX
	Fn3800(m, a+2688, a+536, a+520)
	b = m.M
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = gZ
	e = a + 3104
c:
	g6 = *(*int64)(unsafe.Add(b, uint32(e)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = g7
b:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if 1 < uint64(bm+-1) {
		goto T
	}
	bS = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto x
	}
e:
	S = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	O = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if O&-129 != 67 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	h = base.I32_trunc_sat_f64_u(S)
	dS = *(*int32)(unsafe.Add(b, _consts[6]))
	if dS != h {
		goto U
	}
	dT = 0
	*(*int32)(unsafe.Add(b, _consts[7])) = dT
U:
	dU = *(*int32)(unsafe.Add(b, _consts[8]))
	if dU != h {
		goto V
	}
	dV = 0
	*(*int32)(unsafe.Add(b, _consts[9])) = dV
V:
	dW = *(*int32)(unsafe.Add(b, _consts[10]))
	if dW != h {
		goto W
	}
	dX = 0
	*(*int32)(unsafe.Add(b, _consts[11])) = dX
W:
	dY = *(*int32)(unsafe.Add(b, _consts[12]))
	if dY != h {
		goto X
	}
	dZ = 0
	*(*int32)(unsafe.Add(b, _consts[13])) = dZ
X:
	d0 = *(*int32)(unsafe.Add(b, _consts[14]))
	if d0 != h {
		goto Y
	}
	d1 = 0
	*(*int32)(unsafe.Add(b, _consts[15])) = d1
Y:
	d2 = *(*int32)(unsafe.Add(b, _consts[16]))
	if d2 != h {
		goto Z
	}
	d3 = 0
	*(*int32)(unsafe.Add(b, _consts[17])) = d3
Z:
	d4 = *(*int32)(unsafe.Add(b, _consts[18]))
	if d4 != h {
		goto aa
	}
	d5 = 0
	*(*int32)(unsafe.Add(b, _consts[19])) = d5
aa:
	d6 = *(*int32)(unsafe.Add(b, _consts[20]))
	if d6 != h {
		goto y
	}
	d7 = 0
	*(*int32)(unsafe.Add(b, _consts[21])) = d7
y:
	d8 = 0
	d9 = *(*int32)(unsafe.Add(b, _consts[45]))
	*(*int32)(unsafe.Add(b, _consts[45])) = d9 + -1
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = O
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = O
z:
	ea = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ea == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	il = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = im
	in = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = in
	io = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = io
	z = a + 24
	A = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if A < 6 {
		goto A
	}
	if A&2147483519 == 67 {
		goto A
	}
	iJ = *(*float64)(unsafe.Add(b, uint32(z)))
	if base.B2i32(A != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iJ) != 0) != 0 {
		B = z
		goto ab
	}
A:
	B = a + 8
ab:
	ip = *(*int64)(unsafe.Add(b, uint32(B)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(B)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = iq
	goto f
v:
	b8 = 0
	X = *(*int32)(unsafe.Add(b, _consts[45]))
	Y = X + 1
	*(*int32)(unsafe.Add(b, _consts[45])) = Y
	*(*float64)(unsafe.Add(b, uint32(a)+2920)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = E
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = E
	b9 = *(*int32)(unsafe.Add(b, _consts[46]))
	if X < b9 {
		ac = Y
		goto B
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = p
	ca = 0
	Z = *(*int32)(unsafe.Add(b, _consts[45]))
	t = *(*int32)(unsafe.Add(b, _consts[46]))
	if Z <= t {
		aa = t
		goto ac
	}
	u = t
ad:
	if u != 0 {
		goto ae
	}
	i = 8
af:
	if i < Z {
		u = i
		goto ad
	}
	*(*int32)(unsafe.Add(b, _consts[46])) = i
	aa = i
ac:
	cb = 0
	cc = *(*int32)(unsafe.Add(b, _consts[47]))
	ab = Fn1433(m, cc, aa*164)
	b = m.M
	*(*int32)(unsafe.Add(b, _consts[47])) = ab
	if ab != 0 {
		goto ag
	}
	Fn2099(m)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto f
B:
	ce = *(*int32)(unsafe.Add(b, _consts[47]))
	ad = ce + ac*164 + -164
	ae = a + 1836
	if ae == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(ad))) = ae
	c = p
	af = 0
	goto t
ag:
	cd = *(*int32)(unsafe.Add(b, _consts[45]))
	ac = cd
	goto B
ae:
	i = u << 1
	goto af
ah:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dl = 0
	dm = *(*int32)(unsafe.Add(b, _consts[45]))
	*(*int32)(unsafe.Add(b, _consts[45])) = dm + -1
	gh = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = gh
	dn = 8
	gi = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = gi
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	gj = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gj
	gk = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = gk
	Fn3826(m, a+2000, a+1784, 392, 1153376)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = gm
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	if v < 6 {
		goto h
	}
	iw = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iw) == 0) != 0 {
		goto h
	}
	if v|128 == 195 {
		goto h
	}
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a8
	a9 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = a9
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = a8
	Fn1775(m, a+1984, a+1768, a+1752)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = gr
ai:
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ba
	bb = 4684207331494330368
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bb
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bb
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gv
	Fn1720(m, a+1952, a+1736, a+1720)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bc
	gw = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = gw
	w = base.I32_wrap_i64(bc)
	if w < 6 {
		goto i
	}
	ix = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ix) == 0) != 0 {
		goto i
	}
	if w|128 == 195 {
		goto i
	}
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bd
	be = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = be
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bd
	Fn1775(m, a+1920, a+1704, a+1688)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = gA
aj:
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bf
	bg = 4684204307837353984
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bg
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bf
	Fn1720(m, a+1888, a+1672, a+1656)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gG
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gI
	Fn3826(m, a+1856, a+1640, 144384, 1153448)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bh
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	if gK != 1 {
		goto C
	}
	if bh != 1 {
		goto C
	}
	iy = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	iz = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	bR = base.F64_add(iy, iz)
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = bR
	bi = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bi
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bi
	goto z
g:
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aw
	ax = 4617315517961601024
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ax
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	er = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = es
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aw
	cj = Fn3824(m, a+1544, a+1528)
	b = m.M
	if cj != 0 {
		goto d
	}
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = ay
	az = 4623507967449235456
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = az
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	et = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ay
	ck = Fn3824(m, a+1512, a+1496)
	b = m.M
	if ck != 0 {
		goto ak
	}
	aA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = aA
	aB = 4626041242239631360
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = aB
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aA
	cl = Fn3824(m, a+1400, a+1384)
	b = m.M
	if cl != 0 {
		goto al
	}
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = aC
	aD = 4629418941960159232
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = aD
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aC
	cm = Fn3824(m, a+1288, a+1272)
	b = m.M
	if cm != 0 {
		goto am
	}
	aE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aE
	aF = 4629137466983448576
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = aF
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aE
	cn = Fn3824(m, a+1176, a+1160)
	b = m.M
	if cn != 0 {
		goto an
	}
	aG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aG
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = aH
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aG
	co = Fn3824(m, a+1064, a+1048)
	b = m.M
	if co != 0 {
		goto j
	}
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aI
	aJ = 4624633867356078080
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = aJ
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aI
	cp = Fn3824(m, a+1032, a+1016)
	b = m.M
	if cp != 0 {
		goto j
	}
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aK
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aL
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aK
	cq = Fn3824(m, a+1000, a+984)
	b = m.M
	if cq != 0 {
		goto j
	}
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aM
	aN = 4622382067542392832
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = aN
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aM
	cr = Fn3824(m, a+808, a+792)
	b = m.M
	if cr == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eK
	Fn3826(m, a+2352, a+776, 144488, 1152656)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = l
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = l
	if 1 < uint64(l+-1) {
		goto ao
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) != 1 {
		goto k
	}
D:
	G = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = G
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = fZ
	if 1 < uint64(G+-1) {
		goto ap
	}
	bP = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) != 1 {
		goto l
	}
	goto b
R:
	ah = base.I32_trunc_sat_f64_u(Q)
	ci = base.B2i32(base.I32_wrap_i64(j) != 1)
	if base.I32_wrap_i64(j) != 1 {
		goto aq
	}
	if ah == 26 {
		goto d
	}
aq:
	if base.I32_wrap_i64(j) != 1 {
		goto g
	}
	if ah == 27 {
		goto d
	}
	goto g
k:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	g = 0
	cZ = *(*int32)(unsafe.Add(b, _consts[6]))
	if cZ != g {
		goto ar
	}
	c0 = 0
	*(*int32)(unsafe.Add(b, _consts[7])) = c0
ar:
	c1 = *(*int32)(unsafe.Add(b, _consts[8]))
	if c1 != g {
		goto as
	}
	c2 = 0
	*(*int32)(unsafe.Add(b, _consts[9])) = c2
as:
	c3 = *(*int32)(unsafe.Add(b, _consts[10]))
	if c3 != g {
		goto at
	}
	c4 = 0
	*(*int32)(unsafe.Add(b, _consts[11])) = c4
at:
	c5 = *(*int32)(unsafe.Add(b, _consts[12]))
	if c5 != g {
		goto au
	}
	c6 = 0
	*(*int32)(unsafe.Add(b, _consts[13])) = c6
au:
	c7 = *(*int32)(unsafe.Add(b, _consts[14]))
	if c7 != g {
		goto av
	}
	c8 = 0
	*(*int32)(unsafe.Add(b, _consts[15])) = c8
av:
	c9 = *(*int32)(unsafe.Add(b, _consts[16]))
	if c9 != g {
		goto aw
	}
	da = 0
	*(*int32)(unsafe.Add(b, _consts[17])) = da
aw:
	db = *(*int32)(unsafe.Add(b, _consts[18]))
	if db != g {
		goto ax
	}
	dc = 0
	*(*int32)(unsafe.Add(b, _consts[19])) = dc
ax:
	dd = *(*int32)(unsafe.Add(b, _consts[20]))
	if dd != g {
		goto ay
	}
	de = 0
	*(*int32)(unsafe.Add(b, _consts[21])) = de
ay:
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = a4
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = a5
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a5
	ak = 0
	df = Fn3806(m, a+744, ak, ak)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 2
	if df != 0 {
		goto az
	}
	bO = float64(1)
aA:
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = bO
	goto D
ao:
	if l == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fY
	cY = Fn3700(m, a+760)
	b = m.M
	if cY != 0 {
		goto D
	}
	goto k
j:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fC
	Fn3826(m, a+2400, a+968, 144488, 1152368)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = n
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = n
	if 1 < uint64(n+-1) {
		goto aB
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		goto m
	}
E:
	F = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = F
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = fF
	if 1 < uint64(F+-1) {
		goto aC
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto n
	}
	goto b
an:
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aY
	aZ = 4680667178930798592
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aZ
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aZ
	Fn777(m, a+2464, l1, a+1144)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = a0
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = fo
	if a0&4294967167 != 67 {
		goto aD
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fs
	Fn3800(m, a+2432, a+1096, a+1080)
	b = m.M
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = fu
	e = a + 3120
	goto c
am:
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aV
	aW = 4680666079419170816
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aW
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aW
	Fn777(m, a+2528, l1, a+1256)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aX
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = fb
	if aX&4294967167 != 67 {
		goto aE
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ff
	Fn3800(m, a+2496, a+1208, a+1192)
	b = m.M
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = fh
	e = a + 3120
	goto c
al:
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aS
	aT = 4680664979907543040
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aT
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aT
	Fn777(m, a+2592, l1, a+1368)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aU
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = eY
	if aU&4294967167 != 67 {
		goto aF
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = e2
	Fn3800(m, a+2560, a+1320, a+1304)
	b = m.M
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = e4
	e = a + 3120
	goto c
ak:
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aP
	aQ = 4680663880395915264
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aQ
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aQ
	Fn777(m, a+2656, l1, a+1480)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aR
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = eL
	if aR&4294967167 == 67 {
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
		eM = *(*int64)(unsafe.Add(b, uint32(a)+3160))
		*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eM
		eN = *(*int64)(unsafe.Add(b, uint32(a)+3152))
		*(*int64)(unsafe.Add(b, uint32(a)+1432)) = eN
		eO = *(*int64)(unsafe.Add(b, uint32(a)+3136))
		*(*int64)(unsafe.Add(b, uint32(a)+1416)) = eO
		eP = *(*int64)(unsafe.Add(b, uint32(a)+3144))
		*(*int64)(unsafe.Add(b, uint32(a)+1424)) = eP
		Fn3800(m, a+2624, a+1432, a+1416)
		b = m.M
		eQ = *(*int64)(unsafe.Add(b, uint32(a)+2632))
		*(*int64)(unsafe.Add(b, uint32(a)+3128)) = eQ
		eR = *(*int64)(unsafe.Add(b, uint32(a)+2624))
		*(*int64)(unsafe.Add(b, uint32(a)+3120)) = eR
		e = a + 3120
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eV
	Fn1603(m, a+2608, a+1464, a+1448)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = eX
	e = a + 3120
	goto c
aF:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = e8
	Fn1603(m, a+2544, a+1352, a+1336)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = fa
	e = a + 3120
	goto c
aE:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fl
	Fn1603(m, a+2480, a+1240, a+1224)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = fn
	e = a + 3120
	goto c
aD:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fy
	Fn1603(m, a+2416, a+1128, a+1112)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = fA
	e = a + 3120
	goto c
m:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	f = 0
	cD = *(*int32)(unsafe.Add(b, _consts[6]))
	if cD != f {
		goto aG
	}
	cE = 0
	*(*int32)(unsafe.Add(b, _consts[7])) = cE
aG:
	cF = *(*int32)(unsafe.Add(b, _consts[8]))
	if cF != f {
		goto aH
	}
	cG = 0
	*(*int32)(unsafe.Add(b, _consts[9])) = cG
aH:
	cH = *(*int32)(unsafe.Add(b, _consts[10]))
	if cH != f {
		goto aI
	}
	cI = 0
	*(*int32)(unsafe.Add(b, _consts[11])) = cI
aI:
	cJ = *(*int32)(unsafe.Add(b, _consts[12]))
	if cJ != f {
		goto aJ
	}
	cK = 0
	*(*int32)(unsafe.Add(b, _consts[13])) = cK
aJ:
	cL = *(*int32)(unsafe.Add(b, _consts[14]))
	if cL != f {
		goto aK
	}
	cM = 0
	*(*int32)(unsafe.Add(b, _consts[15])) = cM
aK:
	cN = *(*int32)(unsafe.Add(b, _consts[16]))
	if cN != f {
		goto aL
	}
	cO = 0
	*(*int32)(unsafe.Add(b, _consts[17])) = cO
aL:
	cP = *(*int32)(unsafe.Add(b, _consts[18]))
	if cP != f {
		goto aM
	}
	cQ = 0
	*(*int32)(unsafe.Add(b, _consts[19])) = cQ
aM:
	cR = *(*int32)(unsafe.Add(b, _consts[20]))
	if cR != f {
		goto aN
	}
	cS = 0
	*(*int32)(unsafe.Add(b, _consts[21])) = cS
aN:
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = a3
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = a3
	ai = 0
	cT = Fn3806(m, a+936, ai, ai)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 2
	if cT != 0 {
		goto aO
	}
	bL = float64(1)
aP:
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = bL
	goto E
aB:
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fE
	cC = Fn3700(m, a+952)
	b = m.M
	if cC != 0 {
		goto E
	}
	goto m
aO:
	bL = float64(0)
	goto aP
n:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fJ
	Fn3826(m, a+3088, a+904, 86568, 1152584)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fL
	Fn781(m, a+3072, l1, a+888)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if fM&4294967167 != 67 {
		goto aQ
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fQ
	aj = a + 3056
	Fn3800(m, aj, a+840, a+824)
	b = m.M
	e = aj
	goto c
aC:
	if F == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fH
	cU = Fn3700(m, a+920)
	b = m.M
	if cU != 0 {
		goto b
	}
	goto n
aQ:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fU
	Fn1603(m, a+2368, a+872, a+856)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = fW
	e = a + 3056
	goto c
az:
	bO = float64(0)
	goto aA
l:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = f3
	Fn3826(m, a+2320, a+712, 86568, 1152728)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = a7
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a7
	Fn3826(m, a+3072, a+696, 86520, 1152800)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f5
	Fn781(m, a+3056, l1, a+680)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	if f6&4294967167 != 67 {
		goto aR
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ga
	al = a + 3040
	Fn3800(m, al, a+632, a+616)
	b = m.M
	e = al
	goto c
ap:
	if G == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = f1
	dg = Fn3700(m, a+728)
	b = m.M
	if dg != 0 {
		goto b
	}
	goto l
aR:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ge
	Fn1603(m, a+2304, a+664, a+648)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gg
	e = a + 3040
	goto c
h:
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = gt
	goto ai
i:
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = gC
	goto aj
C:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gO
	Fn1984(m, a+1840, a+1624, a+1608)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gQ
	goto z
S:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = g3
	Fn1603(m, a+2672, a+568, a+552)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = g5
	e = a + 3104
	goto c
x:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = hb
	Fn3826(m, a+2288, a+488, 86328, 1152872)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = hd
	dA = *(*int32)(unsafe.Add(b, uint32(c)))
	if dA != 1 {
		goto aS
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bo
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bo
	Fn3826(m, a+2272, a+248, 144488, 1152944)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bq
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	he = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hf
	Fn3826(m, a+2256, a+232, 88432, 1153016)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = br
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if 1 < uint64(bt+-1) {
		goto aT
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) != 1 {
		goto b
	}
aU:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	if 1 < uint64(bu+-1) {
		goto aV
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) != 1 {
		goto b
	}
aW:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hl
	Fn776(m, a+2992, a+184)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hn
	am = 0
	an = Fn3806(m, a+168, am, am)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 2
	if an != 0 {
		goto aX
	}
	bY = float64(1)
aY:
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = bY
	if an != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+3000))
	if x < 6 {
		goto o
	}
	iA = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iA) == 0) != 0 {
		goto o
	}
	if x|128 == 195 {
		goto o
	}
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bv
	bw = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bw
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bv
	Fn1775(m, a+2240, a+152, a+136)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = hr
aZ:
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bx
	by = 4684204307837353984
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = by
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = by
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hv
	Fn1720(m, a+2208, a+120, a+104)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = H
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = hw
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if bz&4294967167 != 67 {
		goto a0
	}
	if H&4294967167 != 67 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hA
	Fn3800(m, a+2176, a+56, a+40)
	b = m.M
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = hC
F:
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = hK
	goto b
T:
	if bm == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g9
	dy = Fn3700(m, a+504)
	b = m.M
	if dy == 0 {
		goto e
	}
	goto x
aS:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = hM
	Fn3826(m, a+2144, a+472, 92832, 1153160)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = I
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = hN
	if I == 0 {
		goto e
	}
	if I != 7 {
		goto a1
	}
	iD = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	if base.I32_trunc_sat_f64_u(iD) == 0 {
		goto e
	}
a1:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = hP
	Fn3826(m, a+2128, a+456, 92832, 1153232)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bA
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = hR
	Fn3826(m, a+2112, a+440, 92816, 1153304)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = J
	k = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = J
	if 1 < uint64(k+-1) {
		goto a2
	}
	bZ = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto G
	}
q:
	K = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = K
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = hW
	if 1 < uint64(K+-1) {
		goto a3
	}
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) != 1 {
		goto b
	}
a4:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = h0
	Fn776(m, a+3072, a+392)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(a)+3080))
	if y < 6 {
		goto r
	}
	iE = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iE) == 0) != 0 {
		goto r
	}
	if y|128 == 195 {
		goto r
	}
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bC
	bD = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bD
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = h2
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bC
	Fn1775(m, a+2096, a+376, a+360)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = h4
a5:
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bE
	bF = 4684204307837353984
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bF
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bF
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = h8
	Fn1720(m, a+2064, a+344, a+328)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = L
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = h9
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if bG&4294967167 != 67 {
		goto a6
	}
	if L&4294967167 != 67 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = id
	Fn3800(m, a+2032, a+280, a+264)
	b = m.M
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	iF = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	R = iF
	N = ie
H:
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = N
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = R
	goto b
aT:
	if bt == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hh
	dD = Fn3700(m, a+216)
	b = m.M
	if dD == 0 {
		goto b
	}
	goto aU
aV:
	if bu == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = hj
	dE = Fn3700(m, a+200)
	b = m.M
	if dE == 0 {
		goto b
	}
	goto aW
aX:
	bY = float64(0)
	goto aY
o:
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = ht
	goto aZ
p:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hG
	Fn1603(m, a+2160, a+88, a+72)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = hI
	goto F
a0:
	if bz != 1 {
		goto p
	}
	if H != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 1
	iB = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	iC = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = base.F64_add(iB, iC)
	goto F
G:
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = hV
	goto q
a2:
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = hT
	dM = Fn3700(m, a+424)
	b = m.M
	if dM == 0 {
		goto q
	}
	goto G
a3:
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hY
	dN = Fn3700(m, a+408)
	b = m.M
	if dN == 0 {
		goto b
	}
	goto a4
r:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = h6
	goto a5
s:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ij
	Fn1603(m, a+2016, a+312, a+296)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	iI = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	R = iI
	N = ik
	goto H
a6:
	if bG != 1 {
		goto s
	}
	if L != 1 {
		goto s
	}
	iG = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	iH = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	R = base.F64_add(iG, iH)
	N = 1
	goto H
N:
	ao = int32(ir)
	m.G0 = a
	ap = *(*int32)(unsafe.Add(b, uint32(ao+4)))
	C = *(*int32)(unsafe.Add(b, uint32(ao)))
	aq = a + 1836
	ar = *(*int32)(unsafe.Add(b, uint32(C)+4))
	if ar == 0 {
		goto I
	}
	if aq == 0 {
		goto I
	}
	ec = *(*int32)(unsafe.Add(b, uint32(C)))
	if ec == aq {
		goto a7
	}
	D = 0
a8:
	if D != 0 {
		ed = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
		U = D
		o = ed
		V = ap
		goto J
	}
	Fn21(m, C, ap)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	D = ar
	goto a8
}
func Fn1099(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var do, b, dp, dq, dr, ds, az, dt, du, dv, aA, aB, dw, P, dx, dy int32
	var Q, aC, dz, aD, aE, aF, dA, aG, aH, dB, dC, dD, aI, V, W, c int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, aJ, et, eu, aK, aL, aM, ev, aN, aO, aP, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aQ int32
	var aR, aS, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, aT, aU, aV, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, l, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, n, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var aW, X, Y, d, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, aX, aY, aZ, g7, a0, a1, a2 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, a3, a4, a5, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int32
	var hB, hC, hD, hE, hF, a6, hG, hH, hI, a7, a8, a9, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int32
	var R, ba, ik, bb, bc, bd, il, be, bf, im, in, io, ip, bg, Z, aa int32
	var iq, ir, is, bh, bi, bj, it, bk, bl, bm, iu, iv, bn, bo, bp, iw int32
	var ix, iy, bq, br, bs, iz, iA, o, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, p, iT, iU, iV, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, q, ja, jb, jc int32
	var jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, r int32
	var js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, bt, ab, ac, e, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int32
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, bu, bv, bw, kB, bx int32
	var by, bz, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, bA, bB, bC, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, bD, la, lb, lc, bE, bF, bG, ld, le int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int32
	var lL, lM, lN, lO, S, T, lP, lQ, lR, bH, bI, bJ, lS, lT, lU int32
	var f, lV, lW, lX, lY, lZ, l3, l4, l5, l6, bK, bL, l7, l8, l9, ma int64
	var mb, mc, bM, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, bN, bO int64
	var i, mo, bP, bQ, bR, mp, bS, bT, mq, mr, ms, mt, mu, mv, mw, mx int64
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, bU, bV, mL int64
	var mM, mN, mO, mP, mQ, mR, mS, mT, mU, bW, mV, mW, mX, mY, bX, mZ int64
	var m0, m1, m2, m3, m4, m5, m6, bY, bZ, g, m7, b0, b1, m8, b2, b3 int64
	var m9, na, nb, nc, nd, ne, nf, ng, nh, ni, b4, nj, nk, nl, nm, nn int64
	var no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD int64
	var nE, nF, nG, nH, b5, nI, nJ, nK, nL, nM, nN, nO, b6, b7, nP, nQ int64
	var b8, b9, nR, nS, ca, cb, cc, nT, nU, cd, ce, nV, nW, nX, nY, nZ int64
	var n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of int64
	var og, oh, oi, oj, ok, cf, cg, ol, om, on, oo, op, oq, or, os, ot int64
	var ou, ov, ow, ch, ox, oy, oz, ci, cj, oA, oB, oC, oD, oE, oF, oG int64
	var oH, oI, oJ, oK, oL, ck, oM, oN, oO, oP, oQ, cl, oR, oS, oT, oU int64
	var oV, oW, ad, oX, oY, oZ, o0, o1, o2, o3, cm, cn, h, o4, co, cp int64
	var o5, cq, cr, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, cs, pg, ph int64
	var pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px int64
	var py, pz, pA, ct, cu, cv, cw, pB, pC, pD, pE, pF, cx, pG, pH, pI int64
	var pJ, pK, cy, pL, pM, pN int64
	var pO, cz, pP, cA, cB, U, cC, cD, v, cE, ae, cF, pQ, t, cG, af float64
	var cH, pR, s, w, cI, ag, cJ, x, cK, ah, cL, y, cM, ai, cN, z float64
	var cO, aj, cP, pS, pT, pU, cQ, j, A, cR, ak, cS, B, cT, al, cU float64
	var C, cV, am, cW, D, cX, an, cY, cZ, E, c0, ao, c1, pV, u, c2 float64
	var ap, c3, pW, pX, F, c4, aq, c5, G, c6, ar, c7, H, c8, as, c9 float64
	var I, da, at, db, pY, pZ, p0, p1, p2, p3, dc, dd, k, J, de, au float64
	var df, K, dg, av, dh, L, di, aw, dj, N, dk, ax, dl, O, dm, ay float64
	var dn float64
	_, _, _ = dE, gf, jK
	do = m.G0
	b = do - 3952
	m.G0 = b
	if 33030144 <= uint32(b+1904) {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dp-(b+1904)) < 131073 {
		goto g
	}
	Fn1437(m, b+1904)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f
	lV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lW
	Fn3826(m, b+1888, b+1488, 146928, 1535264)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if ds != 7 {
		goto h
	}
	pO = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	az = base.I32_trunc_sat_f64_u(pO)
	if az != 0 {
		goto h
	}
	if az != 0 {
		goto D
	}
	cz = float64(0)
E:
	U = cz
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
	cC = float64(0)
	if base.F64_gt(U, cC)|base.F64_lt(U, cC) != 1 {
		goto G
	}
	mb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mc
	Fn3826(m, b+1568, b+1392, 122232, 1535552)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bM
	md = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = md
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = dy + l1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3376)))
	cD = *(*float64)(unsafe.Add(a, uint32(Q)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = base.I64_extend_i32_u(aC) & 255
	if bM == 1 {
		aD = b + 1888
		goto H
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = mf
	Fn1533(m, b+1568, b+1376)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aD = b + 1568
H:
	v = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
J:
	if aC&255 == 1 {
		t = cD
		goto K
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = mh
	Fn1533(m, b+1552, b+1360)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	pQ = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	t = pQ
K:
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
M:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3424)))
	if dB != 1 {
		goto N
	}
	pR = *(*float64)(unsafe.Add(a, uint32(Q)+3416))
	if base.F64_eq(pR, base.F64_convert_i32_s(aH&aF)) != 0 {
		goto O
	}
N:
	mi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mj
	Fn3826(m, b+1856, b+1120, 158736, 1535624)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = mn
	Fn3826(m, b+1568, b+1104, 145080, 1535696)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bN
	aI = 0
	V = aI
	W = aI
P:
	s = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	c = base.I32_trunc_sat_f64_u(s)
	i = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	dE = base.B2i32(i&-129 != 67)
	if i&-129 != 67 {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, _consts[6]))
	if dF != c {
		goto R
	}
	dG = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dG
R:
	dH = *(*int32)(unsafe.Add(a, _consts[8]))
	if dH != c {
		goto S
	}
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = dI
S:
	dJ = *(*int32)(unsafe.Add(a, _consts[10]))
	if dJ != c {
		goto T
	}
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dK
T:
	dL = *(*int32)(unsafe.Add(a, _consts[12]))
	if dL != c {
		goto U
	}
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dM
U:
	dN = *(*int32)(unsafe.Add(a, _consts[14]))
	if dN != c {
		goto V
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dO
V:
	dP = *(*int32)(unsafe.Add(a, _consts[16]))
	if dP != c {
		goto W
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = dQ
W:
	dR = *(*int32)(unsafe.Add(a, _consts[18]))
	if dR != c {
		goto X
	}
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = dS
X:
	dT = *(*int32)(unsafe.Add(a, _consts[20]))
	if dT != c {
		goto Y
	}
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dU
Y:
	dV = *(*int32)(unsafe.Add(a, _consts[6]))
	if dV != c {
		goto Z
	}
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dW
Z:
	dX = *(*int32)(unsafe.Add(a, _consts[8]))
	if dX != c {
		goto aa
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = dY
aa:
	dZ = *(*int32)(unsafe.Add(a, _consts[10]))
	if dZ != c {
		goto ab
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = d0
ab:
	d1 = *(*int32)(unsafe.Add(a, _consts[12]))
	if d1 != c {
		goto ac
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = d2
ac:
	d3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if d3 != c {
		goto ad
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = d4
ad:
	d5 = *(*int32)(unsafe.Add(a, _consts[16]))
	if d5 != c {
		goto ae
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = d6
ae:
	d7 = *(*int32)(unsafe.Add(a, _consts[18]))
	if d7 != c {
		goto af
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = d8
af:
	d9 = *(*int32)(unsafe.Add(a, _consts[20]))
	if d9 != c {
		goto ag
	}
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ea
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i
	mo = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mo
	Fn3826(m, b+1568, b+1040, 147208, 1535768)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bP
	ec = *(*int32)(unsafe.Add(a, _consts[6]))
	if ec != c {
		goto ah
	}
	ed = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = ed
ah:
	ee = *(*int32)(unsafe.Add(a, _consts[8]))
	if ee != c {
		goto ai
	}
	ef = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = ef
ai:
	eg = *(*int32)(unsafe.Add(a, _consts[10]))
	if eg != c {
		goto aj
	}
	eh = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = eh
aj:
	ei = *(*int32)(unsafe.Add(a, _consts[12]))
	if ei != c {
		goto ak
	}
	ej = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = ej
ak:
	ek = *(*int32)(unsafe.Add(a, _consts[14]))
	if ek != c {
		goto al
	}
	el = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = el
al:
	em = *(*int32)(unsafe.Add(a, _consts[16]))
	if em != c {
		goto am
	}
	en = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = en
am:
	eo = *(*int32)(unsafe.Add(a, _consts[18]))
	if eo != c {
		goto an
	}
	ep = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = ep
an:
	eq = *(*int32)(unsafe.Add(a, _consts[20]))
	if eq != c {
		goto ao
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = er
ao:
	aJ = 0
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i
	mq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mq
	Fn3826(m, b+1760, b+1024, 147224, 1535840)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if mr == 1 {
		aK = b + 1792
		goto aq
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mt
	Fn1533(m, b+1568, b+1008)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	aK = b + 1568
aq:
	w = *(*float64)(unsafe.Add(a, uint32(aK)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto ar
	}
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
as:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if mu == 1 {
		aN = b + 1760
		goto at
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = mw
	Fn1533(m, b+1552, b+992)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	aN = b + 1552
at:
	x = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
av:
	if i&-129 != 67 {
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, _consts[6]))
	if ew != c {
		goto aw
	}
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = ex
aw:
	ey = *(*int32)(unsafe.Add(a, _consts[8]))
	if ey != c {
		goto ax
	}
	ez = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = ez
ax:
	eA = *(*int32)(unsafe.Add(a, _consts[10]))
	if eA != c {
		goto ay
	}
	eB = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = eB
ay:
	eC = *(*int32)(unsafe.Add(a, _consts[12]))
	if eC != c {
		goto az
	}
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = eD
az:
	eE = *(*int32)(unsafe.Add(a, _consts[14]))
	if eE != c {
		goto aA
	}
	eF = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = eF
aA:
	eG = *(*int32)(unsafe.Add(a, _consts[16]))
	if eG != c {
		goto aB
	}
	eH = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = eH
aB:
	eI = *(*int32)(unsafe.Add(a, _consts[18]))
	if eI != c {
		goto aC
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = eJ
aC:
	eK = *(*int32)(unsafe.Add(a, _consts[20]))
	if eK != c {
		goto i
	}
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = eL
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i
	mx = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mx
	Fn3826(m, b+1728, b+976, 147848, 1535912)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if my == 1 {
		aQ = b + 1728
		goto aD
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mA
	Fn1533(m, b+1568, b+960)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aQ = b + 1568
aD:
	y = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
aF:
	if i&-129 != 67 {
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, _consts[6]))
	if eO != c {
		goto aG
	}
	eP = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = eP
aG:
	eQ = *(*int32)(unsafe.Add(a, _consts[8]))
	if eQ != c {
		goto aH
	}
	eR = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = eR
aH:
	eS = *(*int32)(unsafe.Add(a, _consts[10]))
	if eS != c {
		goto aI
	}
	eT = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = eT
aI:
	eU = *(*int32)(unsafe.Add(a, _consts[12]))
	if eU != c {
		goto aJ
	}
	eV = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = eV
aJ:
	eW = *(*int32)(unsafe.Add(a, _consts[14]))
	if eW != c {
		goto aK
	}
	eX = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = eX
aK:
	eY = *(*int32)(unsafe.Add(a, _consts[16]))
	if eY != c {
		goto aL
	}
	eZ = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = eZ
aL:
	e0 = *(*int32)(unsafe.Add(a, _consts[18]))
	if e0 != c {
		goto aM
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = e1
aM:
	e2 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e2 != c {
		goto j
	}
	e3 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = e3
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = s
	if aJ == 0 {
		goto aN
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mC
	Fn2006(m, b+1696, b+928)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
aO:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if mH == 1 {
		aT = b + 1696
		goto aP
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mJ
	Fn1533(m, b+1568, b+912)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aT = b + 1568
aP:
	z = *(*float64)(unsafe.Add(a, uint32(aT)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto aQ
	}
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
aR:
	if i&-129 != 67 {
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if e7 != c {
		goto aS
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = e8
aS:
	e9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if e9 != c {
		goto aT
	}
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = fa
aT:
	fb = *(*int32)(unsafe.Add(a, _consts[10]))
	if fb != c {
		goto aU
	}
	fc = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = fc
aU:
	fd = *(*int32)(unsafe.Add(a, _consts[12]))
	if fd != c {
		goto aV
	}
	fe = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = fe
aV:
	ff = *(*int32)(unsafe.Add(a, _consts[14]))
	if ff != c {
		goto aW
	}
	fg = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = fg
aW:
	fh = *(*int32)(unsafe.Add(a, _consts[16]))
	if fh != c {
		goto aX
	}
	fi = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = fi
aX:
	fj = *(*int32)(unsafe.Add(a, _consts[18]))
	if fj != c {
		goto aY
	}
	fk = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = fk
aY:
	fl = *(*int32)(unsafe.Add(a, _consts[20]))
	if fl != c {
		goto k
	}
	fm = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = fm
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	mK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mK
	Fn3826(m, b+1664, b+896, 158760, 1536056)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if bV&4294967167 != 67 {
		goto aZ
	}
	if bU&4294967167 != 67 {
		goto c
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mO
	Fn3800(m, b+1648, b+848, b+832)
	a = m.M
l:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bW
	mV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = mV
	if bW&-129 != 67 {
		goto m
	}
	pU = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	l = base.I32_trunc_sat_f64_u(pU)
	fp = *(*int32)(unsafe.Add(a, _consts[6]))
	if fp != l {
		goto a0
	}
	fq = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = fq
a0:
	fr = *(*int32)(unsafe.Add(a, _consts[8]))
	if fr != l {
		goto a1
	}
	fs = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = fs
a1:
	ft = *(*int32)(unsafe.Add(a, _consts[10]))
	if ft != l {
		goto a2
	}
	fu = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = fu
a2:
	fv = *(*int32)(unsafe.Add(a, _consts[12]))
	if fv != l {
		goto a3
	}
	fw = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = fw
a3:
	fx = *(*int32)(unsafe.Add(a, _consts[14]))
	if fx != l {
		goto a4
	}
	fy = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = fy
a4:
	fz = *(*int32)(unsafe.Add(a, _consts[16]))
	if fz != l {
		goto a5
	}
	fA = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = fA
a5:
	fB = *(*int32)(unsafe.Add(a, _consts[18]))
	if fB != l {
		goto a6
	}
	fC = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = fC
a6:
	fD = *(*int32)(unsafe.Add(a, _consts[20]))
	if fD != l {
		goto m
	}
	fE = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = fE
m:
	if i&-129 != 67 {
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, _consts[6]))
	if fF != c {
		goto a7
	}
	fG = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = fG
a7:
	fH = *(*int32)(unsafe.Add(a, _consts[8]))
	if fH != c {
		goto a8
	}
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = fI
a8:
	fJ = *(*int32)(unsafe.Add(a, _consts[10]))
	if fJ != c {
		goto a9
	}
	fK = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = fK
a9:
	fL = *(*int32)(unsafe.Add(a, _consts[12]))
	if fL != c {
		goto ba
	}
	fM = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = fM
ba:
	fN = *(*int32)(unsafe.Add(a, _consts[14]))
	if fN != c {
		goto bb
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = fO
bb:
	fP = *(*int32)(unsafe.Add(a, _consts[16]))
	if fP != c {
		goto bc
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = fQ
bc:
	fR = *(*int32)(unsafe.Add(a, _consts[18]))
	if fR != c {
		goto bd
	}
	fS = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = fS
bd:
	fT = *(*int32)(unsafe.Add(a, _consts[20]))
	if fT != c {
		goto n
	}
	fU = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = fU
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	mW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mW
	Fn3826(m, b+1616, b+816, 148128, 1536128)
	a = m.M
	fV = m.ExcPending
	if fV == 0 {
		mX = *(*int64)(unsafe.Add(a, uint32(b)+1624))
		*(*int64)(unsafe.Add(a, uint32(b)+1816)) = mX
		mY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
		*(*int64)(unsafe.Add(a, uint32(b)+1808)) = mY
		V = aM | aP | V
		W = (aV|aS)&1206910976 | W
		goto P
	}
a:
	return
h:
	lX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lY
	Fn3826(m, b+1872, b+1472, 146928, 1535336)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lZ
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = l3
	Fn3826(m, b+1568, b+1456, 145080, 1535408)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = l4
	pP = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = pP
	l5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = l6
	Fn3826(m, b+1840, b+1440, 145080, 1535480)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if bL != 1 {
		goto be
	}
	P = base.B2i32(bK == 1) & base.F64_eq(cA, cB)
d:
	U = base.F64_convert_i32_s(P)
	goto F
D:
	cz = float64(1)
	goto E
be:
	aA = base.I32_wrap_i64(bK)
	aB = base.I32_wrap_i64(bL)
	if aB&-129 != 67 {
		goto bf
	}
	if aA&-129 == 67 {
		l7 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
		*(*int64)(unsafe.Add(a, uint32(b)+1432)) = l7
		l8 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
		*(*int64)(unsafe.Add(a, uint32(b)+1424)) = l8
		l9 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
		*(*int64)(unsafe.Add(a, uint32(b)+1408)) = l9
		ma = *(*int64)(unsafe.Add(a, uint32(b)+1848))
		*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ma
		dw = Fn3807(m, b+1424, b+1408)
		a = m.M
		P = dw
		goto d
	}
bf:
	if aB != aA {
		P = 0
		goto d
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(cA) == base.I32_trunc_sat_f64_u(cB))
	goto d
b:
	lP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lP == 0 {
		goto bg
	}
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cv
	cw = 4684320031436177408
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cw
	pB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	Fn1787(m, b+1584, b+96, b+80, 1568779969)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	pD = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if pD == 1 {
		bH = b + 1584
		goto bh
	}
	pE = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pF
	Fn1533(m, b+1552, b+64)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	bH = b + 1552
bh:
	O = *(*float64)(unsafe.Add(a, uint32(bH)))
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto bi
	}
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
bj:
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_s(bJ | T)
	pG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	Fn1569(m, b+1568, b+48, 147848, b+32, 1538216, 1)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = pK
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_s(S)
	pL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	pM = *(*int64)(unsafe.Add(a, uint32(l2)))
	pN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b))) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = pM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = pL
	Fn1569(m, b+1568, b+16, 147224, b, 1538288, 1)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	m.G0 = b + 3952
	return
bk:
	Fn3714(m, 42, 85048)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn3714(m, 42, 85048)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn3714(m, 42, 85048)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn3714(m, 42, 85048)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	nG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = nH
	Fn3826(m, b+1568, b+800, 122232, 1536776)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b5
	nI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = nI
	ij = *(*int32)(unsafe.Add(a, _consts[1]))
	R = ij + l1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3376)))
	cZ = *(*float64)(unsafe.Add(a, uint32(R)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = base.I64_extend_i32_u(ba) & 255
	if b5 == 1 {
		bb = b + 1888
		goto bo
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nK
	Fn1533(m, b+1568, b+784)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	bb = b + 1568
bo:
	E = *(*float64)(unsafe.Add(a, uint32(bb)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto bp
	}
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
bq:
	if ba&255 == 1 {
		u = cZ
		goto br
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nM
	Fn1533(m, b+1552, b+768)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	pV = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	u = pV
br:
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bs
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bt:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3424)))
	if im != 1 {
		goto bu
	}
	pW = *(*float64)(unsafe.Add(a, uint32(R)+3416))
	if base.F64_eq(pW, base.F64_convert_i32_s(bf&bd)) != 0 {
		goto bv
	}
bu:
	nN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nO
	Fn3826(m, b+1568, b+528, 158568, 1536848)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b6
	nP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = nQ
	Fn3826(m, b+1568, b+512, 158736, 1536920)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b8
	nR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nS
	Fn3826(m, b+1568, b+496, 145080, 1536992)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ca
	bg = 0
	Z = bg
	aa = bg
bw:
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1608)))
	if cc != 7 {
		goto bx
	}
	pX = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(pX) == 0 {
		goto by
	}
bx:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nU
	Fn3826(m, b+1568, b+480, 147208, 1537064)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cd
	nV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nW
	Fn3826(m, b+1792, b+464, 147224, 1537136)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if nX == 1 {
		bh = b + 1840
		goto bz
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nZ
	Fn1533(m, b+1568, b+448)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	bh = b + 1568
bz:
	F = *(*float64)(unsafe.Add(a, uint32(bh)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto bA
	}
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
bB:
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if n0 == 1 {
		bk = b + 1792
		goto bC
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n2
	Fn1533(m, b+1552, b+432)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	bk = b + 1552
bC:
	G = *(*float64)(unsafe.Add(a, uint32(bk)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto bD
	}
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
bE:
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n4
	Fn3826(m, b+1776, b+416, 147848, 1537208)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if n5 == 1 {
		bn = b + 1776
		goto bF
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n7
	Fn1533(m, b+1568, b+400)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	bn = b + 1568
bF:
	H = *(*float64)(unsafe.Add(a, uint32(bn)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto bG
	}
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
bH:
	if cc != 9 {
		goto bI
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n9
	Fn2006(m, b+1568, b+368)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	oa = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ob
bJ:
	og = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if og == 1 {
		bq = b + 1760
		goto bK
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = oi
	Fn1533(m, b+1568, b+352)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	bq = b + 1568
bK:
	I = *(*float64)(unsafe.Add(a, uint32(bq)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto bL
	}
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
bM:
	oj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ok
	Fn3826(m, b+1744, b+336, 158568, 1537352)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if cg&4294967167 != 67 {
		goto bN
	}
	if cf&4294967167 != 67 {
		goto e
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oo
	Fn3800(m, b+1568, b+288, b+272)
	a = m.M
	op = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oq
o:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ch
	ox = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ox
	if ch&-129 != 67 {
		goto p
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	o = base.I32_trunc_sat_f64_u(p0)
	iB = *(*int32)(unsafe.Add(a, _consts[6]))
	if iB != o {
		goto bO
	}
	iC = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = iC
bO:
	iD = *(*int32)(unsafe.Add(a, _consts[8]))
	if iD != o {
		goto bP
	}
	iE = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = iE
bP:
	iF = *(*int32)(unsafe.Add(a, _consts[10]))
	if iF != o {
		goto bQ
	}
	iG = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = iG
bQ:
	iH = *(*int32)(unsafe.Add(a, _consts[12]))
	if iH != o {
		goto bR
	}
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = iI
bR:
	iJ = *(*int32)(unsafe.Add(a, _consts[14]))
	if iJ != o {
		goto bS
	}
	iK = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = iK
bS:
	iL = *(*int32)(unsafe.Add(a, _consts[16]))
	if iL != o {
		goto bT
	}
	iM = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = iM
bT:
	iN = *(*int32)(unsafe.Add(a, _consts[18]))
	if iN != o {
		goto bU
	}
	iO = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = iO
bU:
	iP = *(*int32)(unsafe.Add(a, _consts[20]))
	if iP != o {
		goto p
	}
	iQ = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = iQ
p:
	oy = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oz
	Fn3826(m, b+1712, b+256, 158760, 1537424)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if cj&4294967167 != 67 {
		goto bV
	}
	if ci&4294967167 != 67 {
		goto f
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oD
	Fn3800(m, b+1568, b+208, b+192)
	a = m.M
	oE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oF
q:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ck
	oM = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = oM
	if ck&-129 != 67 {
		goto r
	}
	p3 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	p = base.I32_trunc_sat_f64_u(p3)
	iT = *(*int32)(unsafe.Add(a, _consts[6]))
	if iT != p {
		goto bW
	}
	iU = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = iU
bW:
	iV = *(*int32)(unsafe.Add(a, _consts[8]))
	if iV != p {
		goto bX
	}
	iW = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = iW
bX:
	iX = *(*int32)(unsafe.Add(a, _consts[10]))
	if iX != p {
		goto bY
	}
	iY = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = iY
bY:
	iZ = *(*int32)(unsafe.Add(a, _consts[12]))
	if iZ != p {
		goto bZ
	}
	i0 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = i0
bZ:
	i1 = *(*int32)(unsafe.Add(a, _consts[14]))
	if i1 != p {
		goto b0
	}
	i2 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = i2
b0:
	i3 = *(*int32)(unsafe.Add(a, _consts[16]))
	if i3 != p {
		goto b1
	}
	i4 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = i4
b1:
	i5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if i5 != p {
		goto b2
	}
	i6 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = i6
b2:
	i7 = *(*int32)(unsafe.Add(a, _consts[20]))
	if i7 != p {
		goto r
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = i8
r:
	oN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oO
	Fn3826(m, b+1680, b+176, 148128, 1537496)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = oQ
	Z = bj | bm | Z
	aa = bp | bs | aa
	goto bw
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aE = 0
		goto b3
	}
	cE = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cE)), v)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto b4
	}
	cF = ae
b5:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cF))
b3:
	aF = aE
	goto J
b4:
	cF = base.F64_add(ae, cE)
	goto b5
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aG = 0
		goto b6
	}
	cG = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cG)), t)
	if base.F64_lt(af, float64(0)) != 0 {
		goto b7
	}
	cH = af
b8:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
b6:
	aH = aG
	goto M
b7:
	cH = base.F64_add(af, cG)
	goto b8
O:
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = m6
	Fn3826(m, b+1568, b+1344, 145080, 1536272)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bY
	aW = 0
	X = aW
	Y = aW
b9:
	j = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	d = base.I32_trunc_sat_f64_u(j)
	g = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	gf = base.B2i32(g&-129 != 67)
	if g&-129 != 67 {
		goto ca
	}
	gg = *(*int32)(unsafe.Add(a, _consts[6]))
	if gg != d {
		goto cb
	}
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = gh
cb:
	gi = *(*int32)(unsafe.Add(a, _consts[8]))
	if gi != d {
		goto cc
	}
	gj = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = gj
cc:
	gk = *(*int32)(unsafe.Add(a, _consts[10]))
	if gk != d {
		goto cd
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = gl
cd:
	gm = *(*int32)(unsafe.Add(a, _consts[12]))
	if gm != d {
		goto ce
	}
	gn = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = gn
ce:
	gp = *(*int32)(unsafe.Add(a, _consts[14]))
	if gp != d {
		goto cf
	}
	gq = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = gq
cf:
	gr = *(*int32)(unsafe.Add(a, _consts[16]))
	if gr != d {
		goto cg
	}
	gs = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = gs
cg:
	gt = *(*int32)(unsafe.Add(a, _consts[18]))
	if gt != d {
		goto ch
	}
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = gu
ch:
	gv = *(*int32)(unsafe.Add(a, _consts[20]))
	if gv != d {
		goto ci
	}
	gw = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = gw
ci:
	gx = *(*int32)(unsafe.Add(a, _consts[6]))
	if gx != d {
		goto cj
	}
	gy = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = gy
cj:
	gz = *(*int32)(unsafe.Add(a, _consts[8]))
	if gz != d {
		goto ck
	}
	gA = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = gA
ck:
	gB = *(*int32)(unsafe.Add(a, _consts[10]))
	if gB != d {
		goto cl
	}
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = gC
cl:
	gD = *(*int32)(unsafe.Add(a, _consts[12]))
	if gD != d {
		goto cm
	}
	gE = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = gE
cm:
	gF = *(*int32)(unsafe.Add(a, _consts[14]))
	if gF != d {
		goto cn
	}
	gG = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = gG
cn:
	gH = *(*int32)(unsafe.Add(a, _consts[16]))
	if gH != d {
		goto co
	}
	gI = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = gI
co:
	gJ = *(*int32)(unsafe.Add(a, _consts[18]))
	if gJ != d {
		goto cp
	}
	gK = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = gK
cp:
	gL = *(*int32)(unsafe.Add(a, _consts[20]))
	if gL != d {
		goto cq
	}
	gM = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = gM
cq:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = m7
	Fn3826(m, b+1568, b+1312, 147208, 1536344)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b0
	gO = *(*int32)(unsafe.Add(a, _consts[6]))
	if gO != d {
		goto cr
	}
	gP = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = gP
cr:
	gQ = *(*int32)(unsafe.Add(a, _consts[8]))
	if gQ != d {
		goto cs
	}
	gR = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = gR
cs:
	gS = *(*int32)(unsafe.Add(a, _consts[10]))
	if gS != d {
		goto ct
	}
	gT = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = gT
ct:
	gU = *(*int32)(unsafe.Add(a, _consts[12]))
	if gU != d {
		goto cu
	}
	gV = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = gV
cu:
	gW = *(*int32)(unsafe.Add(a, _consts[14]))
	if gW != d {
		goto cv
	}
	gX = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = gX
cv:
	gY = *(*int32)(unsafe.Add(a, _consts[16]))
	if gY != d {
		goto cw
	}
	gZ = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = gZ
cw:
	g0 = *(*int32)(unsafe.Add(a, _consts[18]))
	if g0 != d {
		goto cx
	}
	g1 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = g1
cx:
	g2 = *(*int32)(unsafe.Add(a, _consts[20]))
	if g2 != d {
		goto s
	}
	g3 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = g3
s:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = m9
	Fn3826(m, b+1568, b+1296, 147224, 1536416)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if nc == 1 {
		aX = b + 1792
		goto cy
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ne
	Fn1533(m, b+1568, b+1280)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	aX = b + 1568
cy:
	A = *(*float64)(unsafe.Add(a, uint32(aX)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto cz
	}
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
cA:
	nf = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if nf == 1 {
		a0 = b + 1760
		goto cB
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = nh
	Fn1533(m, b+1552, b+1264)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	a0 = b + 1552
cB:
	B = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto cC
	}
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
cD:
	if g&-129 != 67 {
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[6]))
	if g8 != d {
		goto cE
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = g9
cE:
	ha = *(*int32)(unsafe.Add(a, _consts[8]))
	if ha != d {
		goto cF
	}
	hb = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = hb
cF:
	hc = *(*int32)(unsafe.Add(a, _consts[10]))
	if hc != d {
		goto cG
	}
	hd = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = hd
cG:
	he = *(*int32)(unsafe.Add(a, _consts[12]))
	if he != d {
		goto cH
	}
	hf = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = hf
cH:
	hg = *(*int32)(unsafe.Add(a, _consts[14]))
	if hg != d {
		goto cI
	}
	hh = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = hh
cI:
	hi = *(*int32)(unsafe.Add(a, _consts[16]))
	if hi != d {
		goto cJ
	}
	hj = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = hj
cJ:
	hk = *(*int32)(unsafe.Add(a, _consts[18]))
	if hk != d {
		goto cK
	}
	hl = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = hl
cK:
	hm = *(*int32)(unsafe.Add(a, _consts[20]))
	if hm != d {
		goto t
	}
	hn = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = hn
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g
	ni = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ni
	Fn3826(m, b+1568, b+1248, 147848, 1536488)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b4
	nj = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = nj
	if b4 == 1 {
		a3 = b + 1728
		goto cL
	}
	nk = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = nl
	Fn1533(m, b+1568, b+1232)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	a3 = b + 1568
cL:
	C = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto cM
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
cN:
	if g&-129 != 67 {
		goto u
	}
	hq = *(*int32)(unsafe.Add(a, _consts[6]))
	if hq != d {
		goto cO
	}
	hr = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = hr
cO:
	hs = *(*int32)(unsafe.Add(a, _consts[8]))
	if hs != d {
		goto cP
	}
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = ht
cP:
	hu = *(*int32)(unsafe.Add(a, _consts[10]))
	if hu != d {
		goto cQ
	}
	hv = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = hv
cQ:
	hw = *(*int32)(unsafe.Add(a, _consts[12]))
	if hw != d {
		goto cR
	}
	hx = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = hx
cR:
	hy = *(*int32)(unsafe.Add(a, _consts[14]))
	if hy != d {
		goto cS
	}
	hz = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = hz
cS:
	hA = *(*int32)(unsafe.Add(a, _consts[16]))
	if hA != d {
		goto cT
	}
	hB = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = hB
cT:
	hC = *(*int32)(unsafe.Add(a, _consts[18]))
	if hC != d {
		goto cU
	}
	hD = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = hD
cU:
	hE = *(*int32)(unsafe.Add(a, _consts[20]))
	if hE != d {
		goto u
	}
	hF = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = hF
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g
	a6 = base.I32_wrap_i64(g)
	if a6 != 9 {
		goto cV
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = nn
	Fn2006(m, b+1568, b+1200)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = np
cW:
	nu = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if nu == 1 {
		a7 = b + 1696
		goto cX
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = nw
	Fn1533(m, b+1568, b+1184)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	a7 = b + 1568
cX:
	D = *(*float64)(unsafe.Add(a, uint32(a7)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto cY
	}
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
cZ:
	if g&-129 != 67 {
		goto c0
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if hJ != d {
		goto c1
	}
	hK = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = hK
c1:
	hL = *(*int32)(unsafe.Add(a, _consts[8]))
	if hL != d {
		goto c2
	}
	hM = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = hM
c2:
	hN = *(*int32)(unsafe.Add(a, _consts[10]))
	if hN != d {
		goto c3
	}
	hO = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = hO
c3:
	hP = *(*int32)(unsafe.Add(a, _consts[12]))
	if hP != d {
		goto c4
	}
	hQ = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = hQ
c4:
	hR = *(*int32)(unsafe.Add(a, _consts[14]))
	if hR != d {
		goto c5
	}
	hS = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = hS
c5:
	hT = *(*int32)(unsafe.Add(a, _consts[16]))
	if hT != d {
		goto c6
	}
	hU = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = hU
c6:
	hV = *(*int32)(unsafe.Add(a, _consts[18]))
	if hV != d {
		goto c7
	}
	hW = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = hW
c7:
	hX = *(*int32)(unsafe.Add(a, _consts[20]))
	if hX != d {
		goto c8
	}
	hY = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = hY
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = j
c9:
	nx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nA
	Fn1569(m, b+1568, b+1168, 5712, b+1152, 1536632, 1)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = nC
	if g&-129 != 67 {
		goto v
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if h0 != d {
		goto da
	}
	h1 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = h1
da:
	h2 = *(*int32)(unsafe.Add(a, _consts[8]))
	if h2 != d {
		goto db
	}
	h3 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = h3
db:
	h4 = *(*int32)(unsafe.Add(a, _consts[10]))
	if h4 != d {
		goto dc
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = h5
dc:
	h6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if h6 != d {
		goto dd
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = h7
dd:
	h8 = *(*int32)(unsafe.Add(a, _consts[14]))
	if h8 != d {
		goto de
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = h9
de:
	ia = *(*int32)(unsafe.Add(a, _consts[16]))
	if ia != d {
		goto df
	}
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ib
df:
	ic = *(*int32)(unsafe.Add(a, _consts[18]))
	if ic != d {
		goto dg
	}
	id = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = id
dg:
	ie = *(*int32)(unsafe.Add(a, _consts[20]))
	if ie != d {
		goto v
	}
	ig = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ig
v:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = g
	nD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nD
	Fn3826(m, b+1632, b+1136, 148128, 1536704)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = nF
	X = aZ | a2 | X
	Y = (a9|a5)&1206910976 | Y
	goto b9
dh:
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if bX&-129 != 67 {
		goto w
	}
	n = base.I32_trunc_sat_f64_u(cQ)
	fW = *(*int32)(unsafe.Add(a, _consts[6]))
	if fW != n {
		goto di
	}
	fX = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = fX
di:
	fY = *(*int32)(unsafe.Add(a, _consts[8]))
	if fY != n {
		goto dj
	}
	fZ = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = fZ
dj:
	f0 = *(*int32)(unsafe.Add(a, _consts[10]))
	if f0 != n {
		goto dk
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = f1
dk:
	f2 = *(*int32)(unsafe.Add(a, _consts[12]))
	if f2 != n {
		goto dl
	}
	f3 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = f3
dl:
	f4 = *(*int32)(unsafe.Add(a, _consts[14]))
	if f4 != n {
		goto dm
	}
	f5 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = f5
dm:
	f6 = *(*int32)(unsafe.Add(a, _consts[16]))
	if f6 != n {
		goto dn
	}
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = f7
dn:
	f8 = *(*int32)(unsafe.Add(a, _consts[18]))
	if f8 != n {
		goto do
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = f9
do:
	ga = *(*int32)(unsafe.Add(a, _consts[20]))
	if ga != n {
		goto w
	}
	gb = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = gb
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = cQ
	gc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gc == 0 {
		goto bn
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = m2
	Fn1569(m, b+1568, b+1072, 158760, b+1056, 1536200, 1)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = m4
	S = V
	T = W
	goto b
Q:
	bR = i & 4294967295
	if bR != 7 {
		goto dp
	}
	if c == 0 {
		goto dh
	}
dp:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	mp = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mp
	Fn3826(m, b+1568, b+1088, 147208, 1535768)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bS
	aJ = base.B2i32(bR == 9)
	goto ap
ar:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		aL = 0
		goto dq
	}
	cI = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), cI)), w)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto dr
	}
	cJ = ag
ds:
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cJ))
dq:
	aM = aL
	goto as
dr:
	cJ = base.F64_add(ag, cI)
	goto ds
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		aO = 0
		goto dt
	}
	cK = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), cK)), x)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto du
	}
	cL = ah
dv:
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
dt:
	aP = aO
	goto av
du:
	cL = base.F64_add(ah, cK)
	goto dv
aE:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		aR = 0
		goto dw
	}
	cM = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), cM)), y)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto dx
	}
	cN = ai
dy:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cN))
dw:
	aS = aR
	goto aF
dx:
	cN = base.F64_add(ai, cM)
	goto dy
aN:
	mD = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = mE
	Fn3826(m, b+1568, b+944, 48512, 1535984)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mG
	goto aO
aQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		aU = 0
		goto dz
	}
	cO = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), cO)), z)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto dA
	}
	cP = aj
dB:
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
dz:
	aV = aU
	goto aR
dA:
	cP = base.F64_add(aj, cO)
	goto dB
c:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = mS
	Fn1603(m, b+1568, b+880, b+864)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mU
	goto l
aZ:
	if bV != 1 {
		goto c
	}
	if bU != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	pS = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	pT = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_add(pS, pT)
	goto l
ca:
	if base.I32_wrap_i64(g) != 7 {
		goto dC
	}
	if d == 0 {
		S = X
		T = Y
		goto b
	}
dC:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = m8
	Fn3826(m, b+1568, b+1328, 147208, 1536344)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b2
	goto s
cz:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		aY = 0
		goto dD
	}
	cR = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), cR)), A)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto dE
	}
	cS = ak
dF:
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cS))
dD:
	aZ = aY
	goto cA
dE:
	cS = base.F64_add(ak, cR)
	goto dF
cC:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		a1 = 0
		goto dG
	}
	cT = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), cT)), B)
	if base.F64_lt(al, float64(0)) != 0 {
		goto dH
	}
	cU = al
dI:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
dG:
	a2 = a1
	goto cD
dH:
	cU = base.F64_add(al, cT)
	goto dI
cM:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		a4 = 0
		goto dJ
	}
	cV = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), cV)), C)
	if base.F64_lt(am, float64(0)) != 0 {
		goto dK
	}
	cW = am
dL:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cW))
dJ:
	a5 = a4
	goto cN
dK:
	cW = base.F64_add(am, cV)
	goto dL
cV:
	nq = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = nr
	Fn3826(m, b+1568, b+1216, 48512, 1536560)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = nt
	goto cW
cY:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		a8 = 0
		goto dM
	}
	cX = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), cX)), D)
	if base.F64_lt(an, float64(0)) != 0 {
		goto dN
	}
	cY = an
dO:
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cY))
dM:
	a9 = a8
	goto cZ
dN:
	cY = base.F64_add(an, cX)
	goto dO
c0:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = j
	if a6 == 0 {
		goto bm
	}
	goto c9
bp:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		bc = 0
		goto dP
	}
	c0 = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), c0)), E)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto dQ
	}
	c1 = ao
dR:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
dP:
	bd = bc
	goto bq
dQ:
	c1 = base.F64_add(ao, c0)
	goto dR
bs:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		be = 0
		goto dS
	}
	c2 = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), c2)), u)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto dT
	}
	c3 = ap
dU:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c3))
dS:
	bf = be
	goto bt
dT:
	c3 = base.F64_add(ap, c2)
	goto dU
bv:
	o2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o3
	Fn3826(m, b+1568, b+752, 145080, 1537712)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cm
	bt = 0
	ab = bt
	ac = bt
dV:
	k = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	e = base.I32_trunc_sat_f64_u(k)
	h = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	jK = base.B2i32(h&-129 != 67)
	if h&-129 != 67 {
		goto dW
	}
	jL = *(*int32)(unsafe.Add(a, _consts[6]))
	if jL != e {
		goto dX
	}
	jM = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = jM
dX:
	jN = *(*int32)(unsafe.Add(a, _consts[8]))
	if jN != e {
		goto dY
	}
	jO = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = jO
dY:
	jP = *(*int32)(unsafe.Add(a, _consts[10]))
	if jP != e {
		goto dZ
	}
	jQ = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = jQ
dZ:
	jR = *(*int32)(unsafe.Add(a, _consts[12]))
	if jR != e {
		goto d0
	}
	jS = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = jS
d0:
	jT = *(*int32)(unsafe.Add(a, _consts[14]))
	if jT != e {
		goto d1
	}
	jU = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = jU
d1:
	jV = *(*int32)(unsafe.Add(a, _consts[16]))
	if jV != e {
		goto d2
	}
	jW = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = jW
d2:
	jX = *(*int32)(unsafe.Add(a, _consts[18]))
	if jX != e {
		goto d3
	}
	jY = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = jY
d3:
	jZ = *(*int32)(unsafe.Add(a, _consts[20]))
	if jZ != e {
		goto d4
	}
	j0 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = j0
d4:
	j1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if j1 != e {
		goto d5
	}
	j2 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = j2
d5:
	j3 = *(*int32)(unsafe.Add(a, _consts[8]))
	if j3 != e {
		goto d6
	}
	j4 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = j4
d6:
	j5 = *(*int32)(unsafe.Add(a, _consts[10]))
	if j5 != e {
		goto d7
	}
	j6 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = j6
d7:
	j7 = *(*int32)(unsafe.Add(a, _consts[12]))
	if j7 != e {
		goto d8
	}
	j8 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = j8
d8:
	j9 = *(*int32)(unsafe.Add(a, _consts[14]))
	if j9 != e {
		goto d9
	}
	ka = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = ka
d9:
	kb = *(*int32)(unsafe.Add(a, _consts[16]))
	if kb != e {
		goto ea
	}
	kc = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = kc
ea:
	kd = *(*int32)(unsafe.Add(a, _consts[18]))
	if kd != e {
		goto eb
	}
	ke = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = ke
eb:
	kf = *(*int32)(unsafe.Add(a, _consts[20]))
	if kf != e {
		goto ec
	}
	kg = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = kg
ec:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = o4
	Fn3826(m, b+1568, b+720, 147208, 1537784)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = co
	ki = *(*int32)(unsafe.Add(a, _consts[6]))
	if ki != e {
		goto ed
	}
	kj = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = kj
ed:
	kk = *(*int32)(unsafe.Add(a, _consts[8]))
	if kk != e {
		goto ee
	}
	kl = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = kl
ee:
	km = *(*int32)(unsafe.Add(a, _consts[10]))
	if km != e {
		goto ef
	}
	kn = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = kn
ef:
	ko = *(*int32)(unsafe.Add(a, _consts[12]))
	if ko != e {
		goto eg
	}
	kp = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = kp
eg:
	kq = *(*int32)(unsafe.Add(a, _consts[14]))
	if kq != e {
		goto eh
	}
	kr = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = kr
eh:
	ks = *(*int32)(unsafe.Add(a, _consts[16]))
	if ks != e {
		goto ei
	}
	kt = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = kt
ei:
	ku = *(*int32)(unsafe.Add(a, _consts[18]))
	if ku != e {
		goto ej
	}
	kv = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = kv
ej:
	kw = *(*int32)(unsafe.Add(a, _consts[20]))
	if kw != e {
		goto x
	}
	kx = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = kx
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o6
	Fn3826(m, b+1568, b+704, 147224, 1537856)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if o9 == 1 {
		bu = b + 1792
		goto ek
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pb
	Fn1533(m, b+1568, b+688)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	bu = b + 1568
ek:
	J = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto el
	}
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
em:
	pc = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if pc == 1 {
		bx = b + 1760
		goto en
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = pe
	Fn1533(m, b+1552, b+672)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	bx = b + 1552
en:
	K = *(*float64)(unsafe.Add(a, uint32(bx)))
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto eo
	}
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
ep:
	if h&-129 != 67 {
		goto y
	}
	kC = *(*int32)(unsafe.Add(a, _consts[6]))
	if kC != e {
		goto eq
	}
	kD = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = kD
eq:
	kE = *(*int32)(unsafe.Add(a, _consts[8]))
	if kE != e {
		goto er
	}
	kF = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = kF
er:
	kG = *(*int32)(unsafe.Add(a, _consts[10]))
	if kG != e {
		goto es
	}
	kH = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = kH
es:
	kI = *(*int32)(unsafe.Add(a, _consts[12]))
	if kI != e {
		goto et
	}
	kJ = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = kJ
et:
	kK = *(*int32)(unsafe.Add(a, _consts[14]))
	if kK != e {
		goto eu
	}
	kL = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = kL
eu:
	kM = *(*int32)(unsafe.Add(a, _consts[16]))
	if kM != e {
		goto ev
	}
	kN = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = kN
ev:
	kO = *(*int32)(unsafe.Add(a, _consts[18]))
	if kO != e {
		goto ew
	}
	kP = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = kP
ew:
	kQ = *(*int32)(unsafe.Add(a, _consts[20]))
	if kQ != e {
		goto y
	}
	kR = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = kR
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	pf = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pf
	Fn3826(m, b+1568, b+656, 147848, 1537928)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cs
	pg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = pg
	if cs == 1 {
		bA = b + 1728
		goto ex
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pi
	Fn1533(m, b+1568, b+640)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	bA = b + 1568
ex:
	L = *(*float64)(unsafe.Add(a, uint32(bA)))
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto ey
	}
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
ez:
	if h&-129 != 67 {
		goto z
	}
	kU = *(*int32)(unsafe.Add(a, _consts[6]))
	if kU != e {
		goto eA
	}
	kV = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = kV
eA:
	kW = *(*int32)(unsafe.Add(a, _consts[8]))
	if kW != e {
		goto eB
	}
	kX = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = kX
eB:
	kY = *(*int32)(unsafe.Add(a, _consts[10]))
	if kY != e {
		goto eC
	}
	kZ = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = kZ
eC:
	k0 = *(*int32)(unsafe.Add(a, _consts[12]))
	if k0 != e {
		goto eD
	}
	k1 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = k1
eD:
	k2 = *(*int32)(unsafe.Add(a, _consts[14]))
	if k2 != e {
		goto eE
	}
	k3 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = k3
eE:
	k4 = *(*int32)(unsafe.Add(a, _consts[16]))
	if k4 != e {
		goto eF
	}
	k5 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = k5
eF:
	k6 = *(*int32)(unsafe.Add(a, _consts[18]))
	if k6 != e {
		goto eG
	}
	k7 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = k7
eG:
	k8 = *(*int32)(unsafe.Add(a, _consts[20]))
	if k8 != e {
		goto z
	}
	k9 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = k9
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = h
	bD = base.I32_wrap_i64(h)
	if bD != 9 {
		goto eH
	}
	pj = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pk
	Fn2006(m, b+1568, b+608)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = pm
eI:
	pr = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if pr == 1 {
		bE = b + 1696
		goto eJ
	}
	ps = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pt
	Fn1533(m, b+1568, b+592)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	bE = b + 1568
eJ:
	N = *(*float64)(unsafe.Add(a, uint32(bE)))
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) == 0 {
		goto eK
	}
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
eL:
	if h&-129 != 67 {
		goto eM
	}
	ld = *(*int32)(unsafe.Add(a, _consts[6]))
	if ld != e {
		goto eN
	}
	le = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = le
eN:
	lf = *(*int32)(unsafe.Add(a, _consts[8]))
	if lf != e {
		goto eO
	}
	lg = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = lg
eO:
	lh = *(*int32)(unsafe.Add(a, _consts[10]))
	if lh != e {
		goto eP
	}
	li = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = li
eP:
	lj = *(*int32)(unsafe.Add(a, _consts[12]))
	if lj != e {
		goto eQ
	}
	lk = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = lk
eQ:
	ll = *(*int32)(unsafe.Add(a, _consts[14]))
	if ll != e {
		goto eR
	}
	lm = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = lm
eR:
	ln = *(*int32)(unsafe.Add(a, _consts[16]))
	if ln != e {
		goto eS
	}
	lo = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = lo
eS:
	lp = *(*int32)(unsafe.Add(a, _consts[18]))
	if lp != e {
		goto eT
	}
	lq = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = lq
eT:
	lr = *(*int32)(unsafe.Add(a, _consts[20]))
	if lr != e {
		goto eU
	}
	ls = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ls
eU:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = k
eV:
	pu = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = px
	Fn1569(m, b+1568, b+576, 5712, b+560, 1538072, 1)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = pz
	if h&-129 != 67 {
		goto A
	}
	lu = *(*int32)(unsafe.Add(a, _consts[6]))
	if lu != e {
		goto eW
	}
	lv = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = lv
eW:
	lw = *(*int32)(unsafe.Add(a, _consts[8]))
	if lw != e {
		goto eX
	}
	lx = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = lx
eX:
	ly = *(*int32)(unsafe.Add(a, _consts[10]))
	if ly != e {
		goto eY
	}
	lz = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = lz
eY:
	lA = *(*int32)(unsafe.Add(a, _consts[12]))
	if lA != e {
		goto eZ
	}
	lB = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = lB
eZ:
	lC = *(*int32)(unsafe.Add(a, _consts[14]))
	if lC != e {
		goto e0
	}
	lD = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = lD
e0:
	lE = *(*int32)(unsafe.Add(a, _consts[16]))
	if lE != e {
		goto e1
	}
	lF = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = lF
e1:
	lG = *(*int32)(unsafe.Add(a, _consts[18]))
	if lG != e {
		goto e2
	}
	lH = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = lH
e2:
	lI = *(*int32)(unsafe.Add(a, _consts[20]))
	if lI != e {
		goto A
	}
	lJ = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = lJ
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	pA = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pA
	Fn3826(m, b+1568, b+544, 148128, 1538144)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ct
	ab = bw | bz | ab
	ac = bC | bG | ac
	goto dV
by:
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if cl&-129 != 67 {
		goto B
	}
	q = base.I32_trunc_sat_f64_u(dc)
	ja = *(*int32)(unsafe.Add(a, _consts[6]))
	if ja != q {
		goto e3
	}
	jb = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = jb
e3:
	jc = *(*int32)(unsafe.Add(a, _consts[8]))
	if jc != q {
		goto e4
	}
	jd = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = jd
e4:
	je = *(*int32)(unsafe.Add(a, _consts[10]))
	if je != q {
		goto e5
	}
	jf = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = jf
e5:
	jg = *(*int32)(unsafe.Add(a, _consts[12]))
	if jg != q {
		goto e6
	}
	jh = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = jh
e6:
	ji = *(*int32)(unsafe.Add(a, _consts[14]))
	if ji != q {
		goto e7
	}
	jj = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = jj
e7:
	jk = *(*int32)(unsafe.Add(a, _consts[16]))
	if jk != q {
		goto e8
	}
	jl = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = jl
e8:
	jm = *(*int32)(unsafe.Add(a, _consts[18]))
	if jm != q {
		goto e9
	}
	jn = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = jn
e9:
	jo = *(*int32)(unsafe.Add(a, _consts[20]))
	if jo != q {
		goto B
	}
	jp = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jp
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = dc
	jq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jq == 0 {
		goto bl
	}
	oR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oU
	Fn1569(m, b+1568, b+160, 158568, b+144, 1537568, 1)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = oW
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if ad&-129 != 67 {
		goto C
	}
	r = base.I32_trunc_sat_f64_u(dd)
	js = *(*int32)(unsafe.Add(a, _consts[6]))
	if js != r {
		goto fa
	}
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = jt
fa:
	ju = *(*int32)(unsafe.Add(a, _consts[8]))
	if ju != r {
		goto fb
	}
	jv = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = jv
fb:
	jw = *(*int32)(unsafe.Add(a, _consts[10]))
	if jw != r {
		goto fc
	}
	jx = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = jx
fc:
	jy = *(*int32)(unsafe.Add(a, _consts[12]))
	if jy != r {
		goto fd
	}
	jz = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = jz
fd:
	jA = *(*int32)(unsafe.Add(a, _consts[14]))
	if jA != r {
		goto fe
	}
	jB = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = jB
fe:
	jC = *(*int32)(unsafe.Add(a, _consts[16]))
	if jC != r {
		goto ff
	}
	jD = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = jD
ff:
	jE = *(*int32)(unsafe.Add(a, _consts[18]))
	if jE != r {
		goto fg
	}
	jF = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = jF
fg:
	jG = *(*int32)(unsafe.Add(a, _consts[20]))
	if jG != r {
		goto C
	}
	jH = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jH
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = dd
	oX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn1569(m, b+1568, b+128, 158760, b+112, 1537640, 1)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = o1
	S = Z
	T = aa
	goto b
bA:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		bi = 0
		goto fh
	}
	c4 = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), c4)), F)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto fi
	}
	c5 = aq
fj:
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c5))
fh:
	bj = bi
	goto bB
fi:
	c5 = base.F64_add(aq, c4)
	goto fj
bD:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		bl = 0
		goto fk
	}
	c6 = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), c6)), G)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto fl
	}
	c7 = ar
fm:
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c7))
fk:
	bm = bl
	goto bE
fl:
	c7 = base.F64_add(ar, c6)
	goto fm
bG:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		bo = 0
		goto fn
	}
	c8 = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), c8)), H)
	if base.F64_lt(as, float64(0)) != 0 {
		goto fo
	}
	c9 = as
fp:
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c9))
fn:
	bp = bo
	goto bH
fo:
	c9 = base.F64_add(as, c8)
	goto fp
bI:
	oc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = od
	Fn3826(m, b+1568, b+384, 48512, 1537280)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = of
	goto bJ
bL:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		br = 0
		goto fq
	}
	da = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), da)), I)
	if base.F64_lt(at, float64(0)) != 0 {
		goto fr
	}
	db = at
fs:
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(db))
fq:
	bs = br
	goto bM
fr:
	db = base.F64_add(at, da)
	goto fs
e:
	or = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ou
	Fn1603(m, b+1568, b+320, b+304)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ow
	goto o
bN:
	if cg != 1 {
		goto e
	}
	if cf != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	pY = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	pZ = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_add(pY, pZ)
	goto o
f:
	oG = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oJ
	Fn1603(m, b+1568, b+240, b+224)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = oL
	goto q
bV:
	if cj != 1 {
		goto f
	}
	if ci != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
	p1 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	p2 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_add(p1, p2)
	goto q
dW:
	if base.I32_wrap_i64(h) != 7 {
		goto ft
	}
	if e == 0 {
		S = ab
		T = ac
		goto b
	}
ft:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o5
	Fn3826(m, b+1568, b+736, 147208, 1537784)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cq
	goto x
el:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		bv = 0
		goto fu
	}
	de = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), de)), J)
	if base.F64_lt(au, float64(0)) != 0 {
		goto fv
	}
	df = au
fw:
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(df))
fu:
	bw = bv
	goto em
fv:
	df = base.F64_add(au, de)
	goto fw
eo:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		by = 0
		goto fx
	}
	dg = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), dg)), K)
	if base.F64_lt(av, float64(0)) != 0 {
		goto fy
	}
	dh = av
fz:
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dh))
fx:
	bz = by
	goto ep
fy:
	dh = base.F64_add(av, dg)
	goto fz
ey:
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		bB = 0
		goto fA
	}
	di = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), di)), L)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto fB
	}
	dj = aw
fC:
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dj))
fA:
	bC = bB
	goto ez
fB:
	dj = base.F64_add(aw, di)
	goto fC
eH:
	pn = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = po
	Fn3826(m, b+1568, b+624, 48512, 1538000)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = pq
	goto eI
eK:
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		bF = 0
		goto fD
	}
	dk = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), dk)), N)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto fE
	}
	dl = ax
fF:
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dl))
fD:
	bG = bF
	goto eL
fE:
	dl = base.F64_add(ax, dk)
	goto fF
eM:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = k
	if bD == 0 {
		goto bk
	}
	goto eV
bg:
	Fn3714(m, 42, 85048)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		bI = 0
		goto fG
	}
	dm = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), dm)), O)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto fH
	}
	dn = ay
fI:
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dn))
fG:
	bJ = bI
	goto bj
fH:
	dn = base.F64_add(ay, dm)
	goto fI
}
func Fn1354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dl, b, dm, dn, g, c, P, do, dp, Q, dq, R, dr, ds, dt, du int32
	var z, az, dv, dw, dx, dy, dz, dA, dB, dC, dD, A, aA, dE, B, aB int32
	var aC, aD, S, C, dF, dG, dH, x, D, aE, dI, dJ, dK, dL, dM, dN int32
	var dO, aF, aG, f, dP, dQ, aH, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, aI, aJ, aK, T, E, d1, d2, d3, u, F, aL, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, aM, aN, aO, U, G, ef, eg, eh, v int32
	var w, aP, aQ, ei, ej, aR, h, aS, aT, ek, el, em, en, eo, ep, aU int32
	var eq, aV, er, V, aW, aX, es, aY, et, W, aZ, a0, eu, a1, ev, X int32
	var a2, a3, ew, a4, ex, Y, a5, a6, ey, ez, a7, eA, a8, eB, Z, a9 int32
	var ba, eC, bb, eD, aa, bc, bd, eE, be, eF, ab, bf, bg, eG, bh, eH int32
	var ac, bi, bj, eI, eJ, bk, bl, bm, ad, H, eK, eL, eM, r, I, bn int32
	var eN, eO, eP, eQ, bo, bp, ae, J, eR, eS, eT, eU, t, bq, eV, K int32
	var br int32
	var d, eW, eX, bs, eY, bt, eZ, bu, e0, e1, e2, e3, e4, bv, e5, af int64
	var e6, e7, bw, e8, e9, fa, fb, fc, bx, L, fd, fe, ff, fg, by, fh int64
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, bz, fs, ft, fu, fv, bA int64
	var bB, bC, fw, fx, ag, fy, fz, fA, fB, fC, fD, fE, s, bD, fF, fG int64
	var fH, bE, fI, bF, fJ, fK, bG, fL, fM, fN, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, ah, fZ, bH, f0, f1, f2, bI, bJ, f3, f4, bK int64
	var f5, f6, bL, f7, f8, bM, bN, ai, aj, bO, bP, bQ, f9, ga, gb, gc int64
	var gd, ge, gf, bR, bS, bT, bU, bV, bW, gg, gh, gi, gj, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, bX, bY, bZ, gu, gv, gw, gx, gy, gz, gA int64
	var b0, b1, gB, gC, b2, b3, b4, gD, gE, b5, gF, gG, b6, b7, b8, b9 int64
	var gH, gI, gJ, N, ca, cb, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var cc, cd, gU, gV, gW, O, ce, cf, gX, gY, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, cg, ch, ci, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, cj, hu, ck, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, cl, hE, hF, cm, hG, hH, cn, co int64
	var cp, cq, cr, cs, ct, cu, ak, cv, cw, cx, cy, cz, al, cA, cB, cC int64
	var cD, cE, am, cF, cG, cH, cI, cJ, an, hI, hJ, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, cK, cL, cM, cN, ao, cO, cP, cQ, cR, cS, ap int64
	var cT, cU, cV, cW, cX, aq, cY, cZ, c0, c1, c2, ar, hU, hV, hW, hX int64
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, c3, c4, c5 int64
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw int64
	var e, as, c6, ix, iy, iz, at, au, av, c7, iA, aw, iB, c8, ax, c9 float64
	var iC, iD, da, db, iE, ay, dc, y, dd, de, iF, iG, iH, df, dg, iI float64
	var iJ, iK, iL, iM, dh, di, iN, iO, iP, iQ, iR, iS, iT, dj, dk, i float64
	var j, k, l, n, o, p, q, iU float64
	dl = m.G0
	b = dl - 4528
	m.G0 = b
	if 33030144 <= uint32(b+2464) {
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dm-(b+2464)) < 131073 {
		goto o
	}
	Fn1437(m, b+2464)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
o:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = g + l1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	as = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.I64_extend_i32_u(P) & 255
	if 1 < uint32((P+-1)&255) {
		goto R
	}
	c6 = float64(0)
	if base.F64_gt(as, c6)|base.F64_lt(as, c6) == 1 {
		goto p
	}
b:
	Fn1344(m, b+2432, l1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fM
	dL = *(*int32)(unsafe.Add(a, uint32(b)+2440))
	if dL == 0 {
		goto S
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fQ
	Fn1569(m, b+2416, b+1280, 157224, b+1264, 1396880, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if dN == 0 {
		goto T
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fU
	Fn1569(m, b+2400, b+1248, 148144, b+1232, 1396952, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = e
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	de = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = de
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(aF) & 255
	aG = 5
	Fn1521(m, b+4512, aG)
	a = m.M
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fY
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	f = g + base.I32_trunc_sat_f64_u(iF)
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ah
	dP = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ah
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = de
	dQ = 1793
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(dQ)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aF)
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = iG
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fZ)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	if aH != 0 {
		goto U
	}
	dR = Fn3794(m, 189016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(dR)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bH
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f2
	Fn2030(m, b+4512, b+1216, 1072088, b+1200)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
V:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bJ
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bI
	Fn1569(m, b+2448, b+1184, 157256, b+1168, 1397024, 1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = e
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bK
	iH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = iH
	if bK != 6 {
		goto W
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f6
	Fn1937(m, b+2080, b+1056)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(bL+-1) {
		goto X
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) == 1 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = e
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gp
	iL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = iL
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	aJ = 72
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[60]))))
	T = aI * 12
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61])))
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[62])))
	if uint32(d1) <= uint32(E) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61]))) = E + aK
	d2 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*uint8)(unsafe.Add(a, uint32(d2+int32(uint32(E)>>4)))) = uint8(aJ)
	u = E
Z:
	F = g + u
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = u + 16
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aL
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gr
	Fn3788(m, u, aL, b+928)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gt
	Fn3788(m, u, 1, b+912)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 2
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(u)
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bY
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bZ
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bX
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gw
	Fn1786(m, b+4512, b+896, b+880, b+864)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gy
aa:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gA
ab:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = b1
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b0
	Fn1569(m, b+4512, b+848, 157104, b+832, 1072160, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b2
	b3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b3
	Fn1352(m, b+2368, l1, b+816)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = e
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b4
	iM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = iM
	if b4 != 6 {
		goto ac
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gE
	Fn1937(m, b+1984, b+672)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(b5+-1) {
		goto ad
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = e
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = g7
	iP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = iP
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g9
	Fn3826(m, b+2288, b+512, 157256, 1397672)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	aN = 72
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[60]))))
	U = aM * 12
	G = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	ef = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	if uint32(ef) <= uint32(G) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[61]))) = G + aO
	eg = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*uint8)(unsafe.Add(a, uint32(eg+int32(uint32(G)>>4)))) = uint8(aN)
	v = G
af:
	w = g + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hb
	Fn3788(m, v, aP, b+496)
	a = m.M
	aQ = 2
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = -2234207627640832
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hd
	Fn3788(m, v, aQ, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 3
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(v)
	ch = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ch
	ci = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ci
	he = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hg
	Fn1786(m, b+4512, b+464, b+448, b+432)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hi
ag:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hk
ah:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hm
	Fn1344(m, b+2368, l1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hq
	aR = 4
	Fn1521(m, b+4512, aR)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hs
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	h = g + base.I32_trunc_sat_f64_u(iQ)
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = iR
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cj
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ht)
	aS = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aS)
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = iS
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(hu)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = cj
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aR)
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	if aT != 0 {
		goto ai
	}
	ek = Fn3794(m, 189416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(ek)
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ck
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hx
	Fn2030(m, b+4512, b+416, 1072304, b+400)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
aj:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hz
	em = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if em == 0 {
		goto ak
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hD
	Fn1569(m, b+4512, b+384, 157256, b+368, 1397744, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = e
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cl
	iT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = iT
	if cl != 6 {
		goto al
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hF
	Fn1937(m, b+1856, b+288)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(cm+-1) {
		goto am
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) == 1 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = e
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h2
	iU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = iU
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	bl = 72
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[60]))))
	ad = bk * 12
	H = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[61])))
	eK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[62])))
	if uint32(eK) <= uint32(H) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[61]))) = H + bm
	eL = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*uint8)(unsafe.Add(a, uint32(eL+int32(uint32(H)>>4)))) = uint8(bl)
	r = H
ao:
	I = g + r
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = r + 16
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h4
	Fn3788(m, r, bn, b+192)
	a = m.M
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h6
	Fn3788(m, r, 1, b+176)
	a = m.M
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h8
	Fn3788(m, r, 2, b+160)
	a = m.M
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ia
	Fn3788(m, r, 3, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 4
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c3
	*(*float64)(unsafe.Add(a, uint32(b)+1768)) = base.F64_convert_i32_u(r)
	c4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c4
	c5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c5
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	id = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = id
	Fn1786(m, b+4512, b+128, b+112, b+96)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ig
ap:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ii
aq:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	Fn1569(m, b+4512, b+80, 157104, b+64, 1073168, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iq
	Fn1569(m, b+4512, b+48, 148144, b+32, 1401560, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = is
	eQ = 3
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[60]))))
	ae = bo * 12
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[61])))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[62])))
	if uint32(eR) <= uint32(J) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[61]))) = J + bp
	eS = *(*int32)(unsafe.Add(a, _consts[63]))
	eT = 72
	*(*uint8)(unsafe.Add(a, uint32(eS+int32(uint32(J)>>4)))) = uint8(eT)
	t = J
as:
	bq = 0
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	K = eV + t
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iu
	Fn3788(m, t, 0, b+16)
	a = m.M
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b))) = iw
	Fn3788(m, t, 1, b)
	a = m.M
	br = g + t
	*(*int32)(unsafe.Add(a, uint32(br))) = 3
	*(*int64)(unsafe.Add(a, uint32(br)+32)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	m.G0 = b + 4528
	return
a:
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	ix = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bs
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eY
	Fn3826(m, b+2384, b+1680, 188312, 1396160)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bt
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = eZ
	if base.I32_wrap_i64(bt) != 7 {
		goto at
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.I32_trunc_sat_f64_u(iy) == 0 {
		goto b
	}
at:
	bu = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bu
	iz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e0
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = iz
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	at = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.I64_extend_i32_u(Q) & 255
	if 1 < uint32((Q+-1)&255) {
		goto au
	}
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto w
	}
	y = au
x:
	bE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = y
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fI
	dd = float64(0)
	if base.F64_gt(y, dd)|base.F64_lt(y, dd) != 1 {
		goto b
	}
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bF
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fK
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bF
	Fn2481(m, l3, b+1312, b+1296)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto b
R:
	if P&255 == 0 {
		goto b
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eX
	do = Fn3700(m, b+1696)
	a = m.M
	if do == 0 {
		goto b
	}
	goto p
e:
	y = float64(0)
	goto x
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3760)))
	av = *(*float64)(unsafe.Add(a, uint32(c)+3752))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.I64_extend_i32_u(R) & 255
	if 1 < uint32((R+-1)&255) {
		goto av
	}
	c7 = float64(0)
	if base.F64_gt(av, c7)|base.F64_lt(av, c7) == 1 {
		goto y
	}
c:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	aC = 72
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[60]))))
	S = aB * 12
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[61])))
	dF = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[62])))
	if uint32(dF) <= uint32(C) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[61]))) = C + aD
	dG = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(C)>>4)))) = uint8(aC)
	x = C
ax:
	D = g + x
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = x + 16
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fE
	Fn3788(m, x, aE, b+1392)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(x)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = s
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bD
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fH
	Fn230(m, b+4512, l1, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto e
au:
	if Q&255 == 0 {
		goto e
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e2
	dq = Fn3700(m, b+1664)
	a = m.M
	if dq == 0 {
		goto e
	}
	goto w
y:
	bv = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	e5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3760)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e5
	iA = *(*float64)(unsafe.Add(a, uint32(c)+3752))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = iA
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = af
	aw = *(*float64)(unsafe.Add(a, uint32(c)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aw
z:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e7
	Fn3826(m, b+4512, b+1632, 94944, 1396232)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bw
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e8
	if bw != 1 {
		goto ay
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_eq(iB, float64(8)) != 0 {
		goto az
	}
ay:
	if 1 < uint64(af+-1) {
		goto aA
	}
	c8 = float64(0)
	if base.F64_gt(aw, c8)|base.F64_lt(aw, c8) != 1 {
		goto f
	}
aB:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fp
	Fn3826(m, b+2320, b+1520, 160648, 1396520)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fr
	Fn462(m, b+2352, l1, b+1504)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if dz != 7 {
		goto z
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.I32_trunc_sat_f64_u(iD) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 0
A:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(bz+-1) {
		goto aC
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) != 1 {
		goto c
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fv
	Fn3826(m, b+4512, b+1472, 160648, 1396664)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bA
	Fn462(m, b+2304, l1, b+1456)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(c)+3752)) = iE
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(bC)
	if uint32(base.I32_wrap_i64(bC)) < 3 {
		goto aE
	}
	Fn3743(m, l1)
	a = m.M
aE:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fx
	Fn3826(m, b+4512, b+1440, 100296, 1396736)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ag
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fy
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	ay = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.I64_extend_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ay
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if ag != 1 {
		goto aF
	}
	B = base.B2i32(A == 1) & base.F64_eq(dc, ay)
g:
	y = base.F64_convert_i32_s(B)
	goto x
av:
	if R&255 == 0 {
		goto c
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e4
	dr = Fn3700(m, b+1648)
	a = m.M
	if dr == 0 {
		goto c
	}
	goto y
az:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fc
	Fn3826(m, b+4512, b+1616, 100296, 1396592)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bx
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bx
	ax = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.I64_extend_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ax
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if L != 1 {
		goto aG
	}
	if z != 1 {
		goto d
	}
	if base.F64_ne(c9, ax) != 0 {
		goto d
	}
h:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fl
aH:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fn
	goto A
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 0
	goto A
aA:
	if af == 0 {
		goto f
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fa
	dt = Fn3700(m, b+1536)
	a = m.M
	if dt != 0 {
		goto aB
	}
	goto f
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	goto aH
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	iC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = iC
	by = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = by
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = by
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fj
	dw = Fn3824(m, b+1568, b+1552)
	a = m.M
	if dw == 0 {
		goto aI
	}
	goto h
aG:
	az = base.I32_wrap_i64(L)
	if az&-129 != 67 {
		goto aJ
	}
	if z&127 == 67 {
		goto aK
	}
aJ:
	if az != z {
		goto d
	}
	if base.I32_trunc_sat_f64_u(c9) != base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
	goto h
aK:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fg
	dv = Fn3807(m, b+1600, b+1584)
	a = m.M
	if dv != 0 {
		goto h
	}
	goto d
aC:
	if bz == 0 {
		goto c
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ft
	dA = Fn3700(m, b+1488)
	a = m.M
	if dA == 0 {
		goto c
	}
	goto aD
aF:
	aA = base.I32_wrap_i64(ag)
	if aA&-129 != 67 {
		goto aL
	}
	if A&127 == 67 {
		fz = *(*int64)(unsafe.Add(a, uint32(b)+2392))
		*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fz
		fA = *(*int64)(unsafe.Add(a, uint32(b)+2384))
		*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fA
		fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
		*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
		*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fC
		dE = Fn3807(m, b+1424, b+1408)
		a = m.M
		B = dE
		goto g
	}
aL:
	if aA != A {
		B = 0
		goto g
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(dc) == base.I32_trunc_sat_f64_u(ay))
	goto g
aw:
	dH = Fn3716(m, aD, aC)
	a = m.M
	x = dH
	goto ax
T:
	Fn3714(m, 42, 85048)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn3714(m, 42, 85048)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aH)
	goto V
W:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bR
	Fn3826(m, b+4512, b+1152, 86128, 1690640)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 37
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = iJ
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	iK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bT
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bU
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bV
	bW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bW
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bW
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gl
	Fn3653(m, b+4512, b+1136, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gn
	goto ab
q:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bM
	Fn3826(m, b+4512, b+1024, 86128, 1397096)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ai
	iI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = iI
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bO
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bP
	bQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bQ
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gd
	Fn3653(m, b+4512, b+1008, b+992, b+976, b+960, b+944)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gf
	goto aa
X:
	if bL == 0 {
		goto r
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f8
	dU = Fn3700(m, b+1040)
	a = m.M
	if dU == 0 {
		goto r
	}
	goto q
Y:
	d3 = Fn3716(m, aK, aJ)
	a = m.M
	u = d3
	goto Z
ac:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cc
	Fn3826(m, b+2224, b+800, 86128, 1690712)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gU
	iO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = iO
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gW
	Fn3826(m, b+2192, b+784, 157256, 1690784)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = O
	ce = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = O
	cf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = O
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g4
	Fn2517(m, b+4512, b+768, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = g6
	goto ah
s:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b6
	Fn3826(m, b+4512, b+640, 86128, 1397528)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b8
	iN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gH
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = iN
	Fn3826(m, b+2256, b+624, 157256, 1397600)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = N
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = N
	cb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ca
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gR
	Fn2517(m, b+4512, b+608, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gT
	goto ag
ad:
	if b5 == 0 {
		goto t
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gG
	d7 = Fn3700(m, b+656)
	a = m.M
	if d7 == 0 {
		goto t
	}
	goto s
ae:
	eh = Fn3716(m, aO, aN)
	a = m.M
	v = eh
	goto af
ai:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aT)
	goto aj
ak:
	Fn3714(m, 42, 85048)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hR
	Fn3826(m, b+4512, b+352, 86128, 1691072)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hT
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cK
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = -2190227162529792
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	switch a7 + -1 {
	case 0:
		goto aM
	default:
	case 3:
		goto aN
	}
aO:
	ao = base.I64_extend_i32_u(a7)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ao
	o = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	cP = cO + -1
	if 3 < uint64(cP) {
		goto i
	}
	switch base.I32_wrap_i64(cP) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aP
	}
	cQ = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(cQ) {
		goto aQ
	}
	cR = cQ
aR:
	ap = cR
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ap
	p = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	cU = cT + -1
	if 3 < uint64(cU) {
		goto j
	}
	switch base.I32_wrap_i64(cU) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aS
	}
	cV = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(cV) {
		goto aT
	}
	cW = cV
aU:
	aq = cW
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aq
	q = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	cZ = cY + -1
	if 3 < uint64(cZ) {
		goto k
	}
	switch base.I32_wrap_i64(cZ) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aV
	}
	c0 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(c0) {
		goto aW
	}
	c1 = c0
aX:
	ar = c1
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ar
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hZ
	Fn2523(m, b+4512, b+336, b+320, b+304, 5, b+1712)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h1
	goto aq
u:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cn
	Fn3826(m, b+4512, b+256, 86128, 1401488)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cp
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cr
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = -2190227162529792
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	switch aU + -1 {
	case 0:
		goto aY
	default:
	case 3:
		goto aZ
	}
a0:
	ak = base.I64_extend_i32_u(aU)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ak
	j = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	cw = cv + -1
	if 3 < uint64(cw) {
		goto l
	}
	switch base.I32_wrap_i64(cw) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto a1
	}
	cx = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cx) {
		goto a2
	}
	cy = cx
a3:
	al = cy
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = al
	k = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	cB = cA + -1
	if 3 < uint64(cB) {
		goto m
	}
	switch base.I32_wrap_i64(cB) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a4
	}
	cC = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cC) {
		goto a5
	}
	cD = cC
a6:
	am = cD
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = am
	l = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	cG = cF + -1
	if 3 < uint64(cG) {
		goto n
	}
	switch base.I32_wrap_i64(cG) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto a7
	}
	cH = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cH) {
		goto a8
	}
	cI = cH
a9:
	an = cI
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = an
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hN
	Fn2523(m, b+4512, b+240, b+224, b+208, 5, b+1800)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hP
	goto ap
am:
	if cm == 0 {
		goto v
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hH
	eo = Fn3700(m, b+272)
	a = m.M
	if eo == 0 {
		goto v
	}
	goto u
aZ:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto a0
	}
ba:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	aX = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bb:
	ak = base.I64_extend_i32_u(aX) | -2212217395085312
	goto F
aY:
	cs = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cs) {
		goto bc
	}
	ct = cs
bd:
	ak = ct
	goto F
bc:
	ct = 9221120237041090560
	goto bd
J:
	eq = 0
	aV = Fn3694(m, eq, 4)
	a = m.M
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	V = aV + er
	cu = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(i, float64(0))
	if uint64(cu) < 4294967296 {
		goto be
	}
	aW = 2
bf:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aW
	aX = aV
	goto bb
be:
	aW = 1
	goto bf
l:
	al = cv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto G
a1:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto l
	}
bg:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bh:
	al = base.I64_extend_i32_u(a0) | -2212217395085312
	goto G
a2:
	cy = 9221120237041090560
	goto a3
K:
	es = 0
	aY = Fn3694(m, es, 4)
	a = m.M
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	W = aY + et
	cz = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(W))) = base.F64_lt(j, float64(0))
	if uint64(cz) < 4294967296 {
		goto bi
	}
	aZ = 2
bj:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aZ
	a0 = aY
	goto bh
bi:
	aZ = 1
	goto bj
m:
	am = cA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto H
a4:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto m
	}
bk:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	a3 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bl:
	am = base.I64_extend_i32_u(a3) | -2212217395085312
	goto H
a5:
	cD = 9221120237041090560
	goto a6
L:
	eu = 0
	a1 = Fn3694(m, eu, 4)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	X = a1 + ev
	cE = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(k, float64(0))
	if uint64(cE) < 4294967296 {
		goto bm
	}
	a2 = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a2
	a3 = a1
	goto bl
bm:
	a2 = 1
	goto bn
n:
	an = cF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto I
a7:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto n
	}
bo:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	a6 = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bp:
	an = base.I64_extend_i32_u(a6) | -2212217395085312
	goto I
a8:
	cI = 9221120237041090560
	goto a9
M:
	ew = 0
	a4 = Fn3694(m, ew, 4)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = a4 + ex
	cJ = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(l, float64(0))
	if uint64(cJ) < 4294967296 {
		goto bq
	}
	a5 = 2
br:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a5
	a6 = a4
	goto bp
bq:
	a5 = 1
	goto br
aN:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bs
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto aO
	}
bs:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	ba = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bt:
	ao = base.I64_extend_i32_u(ba) | -2212217395085312
	goto B
aM:
	cL = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(cL) {
		goto bu
	}
	cM = cL
bv:
	ao = cM
	goto B
bu:
	cM = 9221120237041090560
	goto bv
N:
	eA = 0
	a8 = Fn3694(m, eA, 4)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = a8 + eB
	cN = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(n, float64(0))
	if uint64(cN) < 4294967296 {
		goto bw
	}
	a9 = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a9
	ba = a8
	goto bt
bw:
	a9 = 1
	goto bx
i:
	ap = cO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto C
aP:
	if base.F64_ge(o, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto i
	}
by:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bz:
	ap = base.I64_extend_i32_u(bd) | -2212217395085312
	goto C
aQ:
	cR = 9221120237041090560
	goto aR
O:
	eC = 0
	bb = Fn3694(m, eC, 4)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = bb + eD
	cS = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(o, float64(0))
	if uint64(cS) < 4294967296 {
		goto bA
	}
	bc = 2
bB:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bc
	bd = bb
	goto bz
bA:
	bc = 1
	goto bB
j:
	aq = cT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto D
aS:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bC
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto j
	}
bC:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	bg = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bD:
	aq = base.I64_extend_i32_u(bg) | -2212217395085312
	goto D
aT:
	cW = 9221120237041090560
	goto aU
P:
	eE = 0
	be = Fn3694(m, eE, 4)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = be + eF
	cX = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(p, float64(0))
	if uint64(cX) < 4294967296 {
		goto bE
	}
	bf = 2
bF:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bf
	bg = be
	goto bD
bE:
	bf = 1
	goto bF
k:
	ar = cY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto E
aV:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bG
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto k
	}
bG:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	bj = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bH:
	ar = base.I64_extend_i32_u(bj) | -2212217395085312
	goto E
aW:
	c1 = 9221120237041090560
	goto aX
Q:
	eG = 0
	bh = Fn3694(m, eG, 4)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = bh + eH
	c2 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(q, float64(0))
	if uint64(c2) < 4294967296 {
		goto bI
	}
	bi = 2
bJ:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bi
	bj = bh
	goto bH
bI:
	bi = 1
	goto bJ
an:
	eM = Fn3716(m, bm, bl)
	a = m.M
	r = eM
	goto ao
ar:
	eU = Fn3716(m, bp, 72)
	a = m.M
	t = eU
	goto as
}
func Fn1836(m *base.Module) int32 {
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
	g = *(*int32)(unsafe.Add(b, _consts[76]))
	if g != 0 {
		o = g
		goto b
	}
	cy = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[60]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[61])))
	cz = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[62])))
	if uint32(cz) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[61]))) = d + j
	cA = *(*int32)(unsafe.Add(b, _consts[63]))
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
	*(*int32)(unsafe.Add(b, _consts[76])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(c)
	p = 4676514323512688640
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
	Fn1821(m, a+3632, a+2192, a+2176, a+2160, cC)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	u = 4676515423024316416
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
	Fn1821(m, a+3632, a+2144, a+2128, a+2112, 0)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	y = 4676516522535944192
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
	Fn1821(m, a+3632, a+2096, a+2080, a+2064, 0)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	C = 4676517622047571968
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
	Fn1821(m, a+3632, a+2048, a+2032, a+2016, 0)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	G = 4676519821070827520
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
	Fn1821(m, a+3632, a+2000, a+1984, a+1968, 0)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	K = 4676522020094083072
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
	Fn1821(m, a+3632, a+1952, a+1936, a+1920, 0)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	P = 4676523119605710848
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
	Fn1821(m, a+3632, a+1904, a+1888, a+1872, 0)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	T = 4676525318628966400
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
	Fn1821(m, a+3632, a+1856, a+1840, a+1824, 0)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	X = 4676527517652221952
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = Y
	Z = 4679876630070427648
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
	Fn1821(m, a+3632, a+1808, a+1792, a+1776, 10)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ab = 4676528617163849728
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ac
	ad = 4679882127628566528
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
	Fn1821(m, a+3632, a+1760, a+1744, a+1728, 10)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	af = 4676529716675477504
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = ag
	ah = 4679880478361124864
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
	Fn1821(m, a+3632, a+1712, a+1696, a+1680, 10)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aj = 4676530816187105280
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ak
	al = 4679881028116938752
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
	Fn1821(m, a+3632, a+1664, a+1648, a+1632, 10)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	an = 4676533015210360832
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ao
	ap = 4679877179826241536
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
	Fn1821(m, a+3632, a+1616, a+1600, a+1584, 10)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ar = 4676535214233616384
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = as
	at = 4679881577872752640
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
	Fn1821(m, a+3632, a+1568, a+1552, a+1536, 10)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	av = 4676537413256871936
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aw
	ax = 4679887075430891520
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
	Fn1821(m, a+3632, a+1520, a+1504, a+1488, 10)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	az = 4676538512768499712
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aA
	aB = 4679873881291358208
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
	Fn1821(m, a+3632, a+1472, a+1456, a+1440, 10)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aD = 4676539612280127488
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aE
	aF = 4679885975919263744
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
	Fn1821(m, a+3632, a+1424, a+1408, a+1392, 10)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aH = 4676540711791755264
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aI
	aJ = 4679875530558799872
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
	Fn1821(m, a+3632, a+1376, a+1360, a+1344, 10)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aL = 4676541811303383040
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aM
	aN = 4679888174942519296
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
	Fn1821(m, a+3632, a+1328, a+1312, a+1296, 10)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aP = 4676542910815010816
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aQ
	aR = 4679886525675077632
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
	Fn1821(m, a+3632, a+1280, a+1264, a+1248, 10)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aT = 4676544010326638592
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aU
	aV = 4679876080314613760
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
	Fn1821(m, a+3632, a+1232, a+1216, a+1200, 10)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aX = 4676545109838266368
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aY
	aZ = 4679888724698333184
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
	Fn1821(m, a+3632, a+1184, a+1168, a+1152, 10)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a1 = 4676546209349894144
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = a2
	a3 = 4679871682268102656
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
	Fn1821(m, a+3632, a+1136, a+1120, a+1104, 10)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a5 = 4676548408373149696
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = a6
	a7 = 4679870582756474880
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
	Fn1821(m, a+3632, a+1088, a+1072, a+1056, 10)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a9 = 4676550607396405248
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = a9
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = ba
	bb = 4679873331535544320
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
	Fn1821(m, a+3632, a+1040, a+1024, a+1008, 10)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bd = 4676552806419660800
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = be
	bf = 4679871132512288768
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
	Fn1821(m, a+3632, a+992, a+976, a+960, 10)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bh = 4676553905931288576
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bi
	bj = 4679870033000660992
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
	Fn1821(m, a+3632, a+944, a+928, a+912, 10)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bl = 4676555005442916352
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bm
	bn = 4679872232023916544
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
	Fn1821(m, a+3632, a+896, a+880, a+864, 10)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bp = 4676556104954544128
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bp
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bq
	br = 4679872781779730432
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
	Fn1821(m, a+3632, a+848, a+832, a+816, 10)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bt = 4676558303977799680
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bt
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bu
	bv = 4679883776896008192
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
	Fn1821(m, a+3632, a+800, a+784, a+768, 10)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bx = 4676559403489427456
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bx
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = by
	bz = 4679869483244847104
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
	Fn1821(m, a+3632, a+752, a+736, a+720, 10)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bB = 4676560503001055232
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bB
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bC
	bD = 4679878279337869312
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
	Fn1821(m, a+3632, a+704, a+688, a+672, 10)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bF = 4676562702024310784
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bG
	bH = 4679874431047172096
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
	Fn1821(m, a+3632, a+656, a+640, a+624, 10)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bJ = 4676563801535938560
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bK
	bL = 4679884876407635968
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
	Fn1821(m, a+3632, a+608, a+592, a+576, 10)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bN = 4676566000559194112
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bN
	bO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bO
	bP = 4679889274454147072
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
	Fn1821(m, a+3632, a+560, a+544, a+528, 10)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bR = 4676568199582449664
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bR
	bS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bS
	bT = 4679885426163449856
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
	Fn1821(m, a+3632, a+512, a+496, a+480, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bV = 4676569299094077440
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bV
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bW
	bX = 4679874980802985984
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
	Fn1821(m, a+3632, a+464, a+448, a+432, 10)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bZ = 4676571498117332992
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = b0
	b1 = 4679878829093683200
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
	Fn1821(m, a+3632, a+416, a+400, a+384, 10)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	b3 = 4676573697140588544
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = b4
	b5 = 4679877729582055424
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
	Fn1821(m, a+3632, a+368, a+352, a+336, 10)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	b7 = 4676575896163844096
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = b8
	b9 = 4679879928605310976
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
	Fn1821(m, a+3632, a+320, a+304, a+288, 10)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	cb = 4676576995675471872
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cb
	cc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cc
	cd = 4679884326651822080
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
	Fn1821(m, a+3632, a+272, a+256, a+240, 10)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	cf = 4676579194698727424
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = cf
	cg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cg
	ch = 4679879378849497088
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
	Fn1821(m, a+3632, a+224, a+208, a+192, 10)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	cj = 4676589090303377408
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cj
	ck = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ck
	cl = 4679887625186705408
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
	Fn1821(m, a+3632, a+176, a+160, a+144, 10)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	cn = 4676591289326632960
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = cn
	co = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = co
	cp = 4679882677384380416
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
	Fn1821(m, a+3632, a+128, a+112, a+96, 10)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	cr = 4676592388838260736
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cr
	cs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cs
	ct = 4679883227140194304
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
	Fn1821(m, a+3632, a+80, a+64, a+48, 10)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	cv = 4676593488349888512
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cv
	cw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cw
	*(*int64)(unsafe.Add(b, uint32(a))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cw
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eQ
	eR = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eR
	eS = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eS
	Fn1821(m, a+3632, a+32, a+16, a, 2)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(b, _consts[76]))
	o = dn
b:
	m.G0 = a + 3696
	return o
c:
	cB = Fn3716(m, j, i)
	b = m.M
	c = cB
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	mB = Fn3666(m, g, b9, l0)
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ce*58+gD)+uint32(_consts[80]))))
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
	*(*int32)(unsafe.Add(a, _consts[81])) = 61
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
	pF = Fn3666(m, b+496, 256, l0)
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
	pH = Fn3666(m, b+496, lq, l0)
	a = m.M
w:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pI&32 != 0 {
		goto aZ
	}
	pJ = Fn3666(m, a7, af, l0)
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
	pM = Fn3666(m, b+496, 256, l0)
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
	pO = Fn3666(m, b+496, ls, l0)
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
	pR = Fn3666(m, b+496, 256, l0)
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
	pT = Fn3666(m, b+496, lu, l0)
	a = m.M
V:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pU&32 != 0 {
		goto bc
	}
	pV = Fn3666(m, ay, b2, l0)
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
	pY = Fn3666(m, b+496, 256, l0)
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
	p0 = Fn3666(m, b+496, lw, l0)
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
	a7 = 33561507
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
	Fn3868(m, b+224, mk, mj, aj, ak)
	a = m.M
	qm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	Fn3868(m, b+208, qm, qn, aj, ak)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	qp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn3868(m, b+192, qo, qp, aj, ak)
	a = m.M
	qq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn3868(m, b+176, qq, qr, aj, ak)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Fn3868(m, b+160, qs, qt, aj, ak)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	qv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn3868(m, b+144, qu, qv, aj, ak)
	a = m.M
	qw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn3868(m, b+128, qw, qx, aj, ak)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Fn3868(m, b+112, qy, qz, aj, ak)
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
	Fn3870(m, bU, E, u^mn, b7, b6^mn)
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
	Fn3870(m, bV, b7, b6, qC, qD)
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
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[82]))))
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
	Fn3870(m, b0, fG, bh, qS, qT^int64(-9223372036854775807-1))
	a = m.M
	qU = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	qV = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(kY))) = qV
	*(*int64)(unsafe.Add(a, uint32(kY)+8)) = qU
	m.G0 = b0 + e2
	qW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	qX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = 0
	Fn3868(m, b, qW, qX, r, 4612530443357519872)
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
		a0 = 34165360
		goto j
	}
	if base.B2i32(r|w|(0|fH) == 0) == 0 {
		goto bz
	}
	a0 = 34165368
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
		a1 = 34165360
		goto k
	}
	if base.B2i32(x|w|(0|fI) == 0) == 0 {
		goto bE
	}
	a1 = 34165368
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
	pf = Fn3666(m, b+7872, 256, l0)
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
	ph = Fn3666(m, b+7872, lg, l0)
	a = m.M
y:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pi&32 != 0 {
		goto bR
	}
	pj = Fn3666(m, ks, kN, l0)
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
	pm = Fn3666(m, b+7872, 256, l0)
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
	po = Fn3666(m, b+7872, li, l0)
	a = m.M
z:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pp&32 != 0 {
		goto bY
	}
	pq = Fn3666(m, b+448, b1, l0)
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
	pt = Fn3666(m, b+7872, 256, l0)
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
	pv = Fn3666(m, b+7872, lk, l0)
	a = m.M
ab:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pw&32 != 0 {
		goto b5
	}
	px = Fn3666(m, e1, lc, l0)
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
	pA = Fn3666(m, b+7872, 256, l0)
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
	pC = Fn3666(m, b+7872, lm, l0)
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
	oW = Fn3666(m, b+7872, 256, l0)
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
	oY = Fn3666(m, b+7872, kp, l0)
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
	oL = Fn3666(m, aX, kj, l0)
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
	oP = Fn3666(m, bT, 256, l0)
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
	oR = Fn3666(m, bT, kn, l0)
	a = m.M
ad:
	m.G0 = bT + 256
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oS&32 != 0 {
		goto B
	}
	oT = Fn3666(m, ey, A-ey, l0)
	a = m.M
	goto B
cE:
	a5 = y
	ay = g
	af = 0
	ag = d
	a6 = i
	a7 = 33561507
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[81])) = 28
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
	Fn3675(m, l3+16, gf, l2)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gg == 0 {
		N = 2
		goto c
	}
	Fn3675(m, l3+32, gg, l2)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if gh == 0 {
		N = 3
		goto c
	}
	Fn3675(m, l3+48, gh, l2)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if gi == 0 {
		N = 4
		goto c
	}
	Fn3675(m, l3+64, gi, l2)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if gj == 0 {
		N = 5
		goto c
	}
	Fn3675(m, l3+80, gj, l2)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if gk == 0 {
		N = 6
		goto c
	}
	Fn3675(m, l3+96, gk, l2)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if gl == 0 {
		N = 7
		goto c
	}
	Fn3675(m, l3+112, gl, l2)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gm == 0 {
		N = 8
		goto c
	}
	Fn3675(m, l3+128, gm, l2)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gn == 0 {
		N = 9
		goto c
	}
	Fn3675(m, l3+144, gn, l2)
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
	Fn3675(m, b+416, aE, l2)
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
	aI = 33561517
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
		aJ = 34165360
		goto l
	}
	if base.B2i32(be|o|(9223090561878065152|fr) == 0) == 0 {
		goto dg
	}
	aJ = 34165368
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
	nA = Fn3666(m, b+7872, 256, l0)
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
	nC = Fn3666(m, b+7872, hy, l0)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = nD
E:
	if bw&32 != 0 {
		hz = bw
		goto dw
	}
	nE = Fn3666(m, aI, ab, l0)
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
	hB = 33561819
dz:
	if hA != 0 {
		goto dA
	}
	hC = 33561823
dB:
	if hv|hw != 0 {
		goto dC
	}
	hD = hC
dD:
	nG = Fn3666(m, hD, 3, l0)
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
	nJ = Fn3666(m, b+7872, 256, l0)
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
	nL = Fn3666(m, b+7872, hF, l0)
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
	nu = Fn3666(m, bv, 256, l0)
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
	nw = Fn3666(m, bv, hk, l0)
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
	nl = Fn3666(m, bu, 256, l0)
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
	nn = Fn3666(m, bu, hf, l0)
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
	g8 = 33561507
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
	g4 = 33561833
ea:
	bq = g4
	goto ak
c6:
	m4 = 0
	gY = *(*int32)(unsafe.Add(a, _consts[81]))
	gZ = *(*int32)(unsafe.Add(a, _consts[83]))
	if gZ != 0 {
		g1 = gZ
		goto eb
	}
	g0 = 34165860
	*(*int32)(unsafe.Add(a, _consts[83])) = g0
	g1 = g0
eb:
	if 76 < uint32(gY) {
		goto ec
	}
	g2 = gY
ed:
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(g2<<1)+uint32(_consts[84]))))
	m6 = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	m7 = Fn3669(m, m5+34148448, m6)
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
	bp = 33561507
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
	gN = 33561507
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
	gK = 33561507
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
	bp = 33561507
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
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fn)&15)+uint32(_consts[82]))))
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
	Z = int32(uint32(dv)>>4) + 33561507
	goto d
em:
	gP = d
	goto en
ej:
	if i&2048 != 0 {
		bo = 1
		bp = 33561508
		bd = da
		goto s
	}
	gQ = i & 1
	if gQ != 0 {
		goto ez
	}
	gR = 33561507
eA:
	bo = gQ
	bp = gR
	bd = da
	goto s
ez:
	gR = 33561509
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
	ne = Fn3666(m, bs, 256, l0)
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
	ng = Fn3666(m, bs, ha, l0)
	a = m.M
I:
	m.G0 = bs + 256
	aa = dF
	goto m
eE:
	dG = aF
	goto eF
dV:
	nh = Fn3671(m, hd, hc, 0)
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
	nq = Fn3666(m, b+372, dP, l0)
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
	no = Fn3671(m, hi, hh, 0)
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
		aI = 33561520
		goto ah
	}
	dT = i & 1
	if dT != 0 {
		goto eO
	}
	hm = 33561518
eP:
	f = dc
	ab = dT
	cr = base.B2i32(dT == 0)
	aI = hm
	goto ah
eO:
	hm = 33561523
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
	aJ = 34165376
	goto l
eU:
	if o^be|(f^R) == 0 {
		goto eV
	}
	hr = 34165384
eW:
	aJ = hr
	goto l
eT:
	if o^be|(f^R) == 0 {
		goto eX
	}
	hq = 34165384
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
	aJ = 34165376
	goto l
eR:
	ho = base.B2i32(uint64(o) < uint64(be))
	goto eS
eZ:
	hp = base.B2i32(uint64(be) < uint64(o))
	goto e0
eX:
	hq = 34165368
	goto eY
eV:
	hr = 34165368
	goto eW
dh:
	hs = 1
	goto di
dl:
	hH = b + 352
	nM = m.G0
	bx = nM - 16
	m.G0 = bx
	nN = Fn3872(m, o, f, o, f)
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
	Fn3870(m, bA, lR, lS, lR, lS)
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
		aN = 34165360
		goto n
	}
	if base.B2i32(v|E|(0|fs) == 0) == 0 {
		goto e4
	}
	aN = 34165368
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
	hB = 33561621
	goto dz
dA:
	hC = 33561657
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
	Fn3885(m, bx, o, f, (by+1)&cu)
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
	Fn3884(m, cw, ft, b5&281474976710655|281474976710656, (111-h2)&127)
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
	Fn3870(m, bD, ft, b5, qc, qd^int64(-9223372036854775807-1))
	a = m.M
	qe = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	qf = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(h6))) = qf
	*(*int64)(unsafe.Add(a, uint32(h6)+8)) = qe
	m.G0 = bD + h7
	qg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	q = 0
	Fn3868(m, b+272, qg, qh, q, 4619810130798575616)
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
		aO = 34165360
		goto o
	}
	if base.B2i32(q|az|(0|fu) == 0) == 0 {
		goto fn
	}
	aO = 34165368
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
	Fn3870(m, bH, K, F, 0, fz)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(iV))) = ql
	*(*int64)(unsafe.Add(a, uint32(iV)+8)) = qk
	m.G0 = bH + iW
	bg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	iX = 34165360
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
	at = 34165368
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
	of = Fn3666(m, b+7872, 256, l0)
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
	oh = Fn3666(m, b+7872, jN, l0)
	a = m.M
N:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oi&32 != 0 {
		goto gm
	}
	oj = Fn3666(m, aI, ab, l0)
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
	om = Fn3666(m, b+7872, 256, l0)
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
	oo = Fn3666(m, b+7872, jP, l0)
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
	os = Fn3666(m, aU, al-aU, l0)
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
	ou = Fn3666(m, 33561831, 1, l0)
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
	oB = Fn3666(m, bR, 256, l0)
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
	oD = Fn3666(m, bR, kd, l0)
	a = m.M
at:
	m.G0 = bR + 256
	goto B
e8:
	Fn3868(m, b+320, E, u, 0, 4619285842798575616)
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
	aN = 34165376
	goto n
gT:
	if E^v|(u^v) == 0 {
		goto gU
	}
	hS = 34165384
gV:
	aN = hS
	goto n
gS:
	if E^v|(u^v) == 0 {
		goto gW
	}
	hR = 34165384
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
	aN = 34165376
	goto n
gQ:
	hP = base.B2i32(uint64(E) < uint64(v))
	goto gR
gY:
	hQ = base.B2i32(uint64(v) < uint64(E))
	goto gZ
gW:
	hR = 34165368
	goto gX
gU:
	hS = 34165368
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
	Fn3885(m, bC, base.I64_extend_i32_u(aq), 0, 112-h5)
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
	aO = 34165376
	goto o
g4:
	if az^q|(S^q) == 0 {
		goto g5
	}
	ic = 34165384
g6:
	aO = ic
	goto o
g3:
	if az^q|(S^q) == 0 {
		goto g7
	}
	ib = 34165384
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
	aO = 34165376
	goto o
g1:
	h9 = base.B2i32(uint64(az) < uint64(q))
	goto g2
g9:
	ia = base.B2i32(uint64(q) < uint64(az))
	goto ha
g7:
	ib = 34165368
	goto g8
g5:
	ic = 34165368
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
	at = 34165376
	goto i
ho:
	if bg^K|(ai^F) == 0 {
		goto hp
	}
	i3 = 34165384
hq:
	at = i3
	goto i
hn:
	if bg^K|(ai^F) == 0 {
		goto hr
	}
	i2 = 34165384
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
	at = 34165376
	goto i
hl:
	i0 = base.B2i32(uint64(bg) < uint64(K))
	goto hm
ht:
	i1 = base.B2i32(uint64(K) < uint64(bg))
	goto hu
hr:
	i2 = 34165368
	goto hs
hp:
	i3 = 34165368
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
	ox = Fn3666(m, eJ, j9, l0)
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
	oH = Fn3666(m, aW, 1, l0)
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
	oJ = Fn3666(m, 33561831, 1, l0)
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
	Fn3868(m, b+240, mg, mf, 0, 4612530443357519872)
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
	Fn3870(m, bW, E, u, b7, b6)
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
	Fn3870(m, bX, qK, qL, b7, b6^int64(-9223372036854775807-1))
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
	Fn3884(m, cZ, fG, bh&281474976710655|281474976710656, (111-kP)&127)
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
	Fn3885(m, bZ, base.I64_extend_i32_u(kW), mp, 112-kX)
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
	a0 = 34165376
	goto j
h7:
	if w^r|(p^r) == 0 {
		goto h8
	}
	k3 = 34165384
h9:
	a0 = k3
	goto j
h6:
	if w^r|(p^r) == 0 {
		goto ia
	}
	k2 = 34165384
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
	a0 = 34165376
	goto j
h4:
	k0 = base.B2i32(uint64(w) < uint64(r))
	goto h5
ic:
	k1 = base.B2i32(uint64(r) < uint64(w))
	goto id
ia:
	k2 = 34165368
	goto ib
h8:
	k3 = 34165368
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
	a1 = 34165376
	goto k
ij:
	if w^x|(p^x) == 0 {
		goto ik
	}
	la = 34165384
il:
	a1 = la
	goto k
ii:
	if w^x|(p^x) == 0 {
		goto im
	}
	k9 = 34165384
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
	a1 = 34165376
	goto k
ig:
	k7 = base.B2i32(uint64(w) < uint64(x))
	goto ih
io:
	k8 = base.B2i32(uint64(x) < uint64(w))
	goto ip
im:
	k9 = 34165368
	goto in
ik:
	la = 34165368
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
func Fn3711(m *base.Module) {
	a := m.M
	var h, e, c, d, b, f, i, j, g int32
	_, _ = h, i
	h = 0
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	c = *(*int32)(unsafe.Add(a, _consts[46]))
	if e <= c {
		f = c
	} else {
		d = c
		for {
			if d != 0 {
				b = d << 1
			} else {
				b = 8
			}
			if b < e {
				d = b
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, _consts[46])) = b
		f = b
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	g = Fn1433(m, j, f*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = g
	if g != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}

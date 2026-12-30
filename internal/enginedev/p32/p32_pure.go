package p32

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p31"
	"math"
	"unsafe"
)

func Fn83(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cT, b, cU, cV, cW, c, A, cX, B, f, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, ae, df, af, dg, dh int32
	var C, r, di, dj, dk, dl, dm, dn, do, dp, ag, dq, ah, dr, ds, dt int32
	var du, dv, ai, aj, ak, al, dw, am, dx, an, ao, dy, ap, aq, dz, dA int32
	var dB, dC, dD, dE, ar, dF, dG, dH, dI, dJ, as, at, dK, au, av, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, aw, ax, ay, dT, az, aA, dU, dV, dW int32
	var aB, dX, aC, aD, aE, dY, aF, aG, aH, dZ, d0, aI, d1, d2, d3, aJ int32
	var d4, aK, d5, d6, d7, d8, d9, ea, eb, ec, F, g, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int32
	var aL, h, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, aM, eN, eO, eP, eQ, eR, eS, aN, eT, aO, aP, aQ, eU, aR int32
	var aS, eV, aT, aU, eW, eX, aV, eY, eZ, e0, aW, e1, G, e2, aX, i int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, aY, fm, j, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var d, aZ, a0, fK, fL, a1, a2, fM, fN, a3, a4, fO, fP, a5, fQ, fR int64
	var a6, a7, fS, fT, a8, a9, ba, bb, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bc, ge, gf, bd int64
	var gg, gh, gi, gj, be, gk, gl, gm, gn, gp, gq, gr, gs, gt, H, bf int64
	var bg, bh, gu, gv, gw, gx, gy, gz, bi, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, bj, bk, gN, gO, gP, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, bl, bm, bn, bo, g5, g6 int64
	var g7, g8, bp, bq, br, bs, bt, bu, g9, ha, bv, hb, hc, hd, he, hf int64
	var hg, bw, hh, hi, hj, hk, hl, hm, hn, ho, hp, bx, hq, by, hr, hs int64
	var ht, hu, bz, bA, hv, hw, bB, bC, hx, hy, hz, hA, I, hB, hC, hD int64
	var bD, bE, hE, hF, hG, hH, J, hI, hJ, hK, bF, hL, hM, hN, hO, K int64
	var hP, hQ, hR, bG, bH, bI, bJ, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, bK, h4, h5, h6, h7, L, bL, bM, h8, h9, bN, bO, bP int64
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, bQ, il, im, bR, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, bS, iz, bT, iA, iB, iC int64
	var iD, bU, bV, iE, iF, iG, iH, N, iI, iJ, iK, bW, bX, iL, iM, iN int64
	var iO, O, iP, iQ, iR, iS, iT, bY, bZ, iU, iV, iW, iX, iY, iZ, P int64
	var i0, i1, i2, i3, i4, Q, b0, i5, i6, i7, i8, i9, ja, jb, jc, jd int64
	var je, jf, jg, jh, ji, jj, jk, b1 int64
	var D, y, jl, jm, z, k, b2, s, t, b3, R, b4, b5, b6, b7, jn float64
	var l, b8, S, b9, jo, n, ca, T, cb, jp, jq, cc, U, cd, jr, o float64
	var ce, V, cf, js, u, cg, W, ch, v, ci, X, cj, ck, w, cl, Y float64
	var cm, jt, p, cn, Z, co, ju, cp, cq, cr, cs, ct, cu, cv, cw, cx float64
	var jv, cy, jw, cz, cA, cB, cC, jx, jy, aa, ab, jz, e, cD, x, cE float64
	var ac, cF, jA, q, cG, ad, cH, jB, cI, cJ, cK, cL, cM, cN, jC, cO float64
	var cP, E, cQ, cR, jD, jE, cS, jF float64
	_, _ = di, dj
	cT = m.G0
	b = cT - 4256
	m.G0 = b
	if 33030144 <= uint32(b+2176) {
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(cU-(b+2176)) < 131073 {
		goto p
	}
	Fn1427(m, b+2176)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
p:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	c = cW + l1
	D = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = -4615739258092021350
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(cX)
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	aZ = base.I64_extend_i32_u(B)
	if aZ&127 != 67 {
		goto q
	}
	f = base.I32_trunc_sat_f64_u(y)
	cY = *(*int32)(unsafe.Add(a, _consts[5]))
	if cY != f {
		goto H
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = cZ
H:
	c0 = *(*int32)(unsafe.Add(a, _consts[7]))
	if c0 != f {
		goto I
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = c1
I:
	c2 = *(*int32)(unsafe.Add(a, _consts[9]))
	if c2 != f {
		goto J
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = c3
J:
	c4 = *(*int32)(unsafe.Add(a, _consts[11]))
	if c4 != f {
		goto K
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = c5
K:
	c6 = *(*int32)(unsafe.Add(a, _consts[13]))
	if c6 != f {
		goto L
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = c7
L:
	c8 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c8 != f {
		goto M
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = c9
M:
	da = *(*int32)(unsafe.Add(a, _consts[17]))
	if da != f {
		goto N
	}
	db = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = db
N:
	dc = *(*int32)(unsafe.Add(a, _consts[19]))
	if dc != f {
		goto q
	}
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = dd
q:
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(de)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = int64(-9223372036854775807 - 1)
	jl = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = a0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	df = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(df)
	Fn3723(m, l1)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	dg = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(dg)
	jm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = a0
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fL
	Fn3806(m, b+2160, b+1664, 86328, 1338272)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if a1 != 1 {
		goto O
	}
	if base.F64_eq(z, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(z, float64(11)) != 0 {
		goto b
	}
	if base.F64_eq(z, float64(15)) != 0 {
		goto b
	}
	if base.F64_ne(z, float64(3)) != 0 {
		goto f
	}
P:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	bK = base.I64_extend_i32_u(F)
	aa = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if bK&127 != 67 {
		goto r
	}
	g = base.I32_trunc_sat_f64_u(aa)
	ed = *(*int32)(unsafe.Add(a, _consts[5]))
	if ed != g {
		goto Q
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = ee
Q:
	ef = *(*int32)(unsafe.Add(a, _consts[7]))
	if ef != g {
		goto R
	}
	eg = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = eg
R:
	eh = *(*int32)(unsafe.Add(a, _consts[9]))
	if eh != g {
		goto S
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ei
S:
	ej = *(*int32)(unsafe.Add(a, _consts[11]))
	if ej != g {
		goto T
	}
	ek = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = ek
T:
	el = *(*int32)(unsafe.Add(a, _consts[13]))
	if el != g {
		goto U
	}
	em = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = em
U:
	en = *(*int32)(unsafe.Add(a, _consts[15]))
	if en != g {
		goto V
	}
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = eo
V:
	ep = *(*int32)(unsafe.Add(a, _consts[17]))
	if ep != g {
		goto W
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = eq
W:
	er = *(*int32)(unsafe.Add(a, _consts[19]))
	if er != g {
		goto r
	}
	es = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = es
r:
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint8(et)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bK & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = aa
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h5
	Fn1074(m, b+4240, l1, b+704)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h7
	Fn3806(m, b+4240, b+688, 147208, 1338920)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = L
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bL
	if base.I32_wrap_i64(L) == 0 {
		goto X
	}
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bM
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h9
	bN = 4685331582133731328
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bM
	Fn2160(m, b+2080, b+672, b+656, 1405222757, 1338992)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	bO = base.I64_extend_i32_u(aL)
	if bO&127 != 67 {
		goto s
	}
	h = base.I32_trunc_sat_f64_u(ab)
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	if ex != h {
		goto Y
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = ey
Y:
	ez = *(*int32)(unsafe.Add(a, _consts[7]))
	if ez != h {
		goto Z
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = eA
Z:
	eB = *(*int32)(unsafe.Add(a, _consts[9]))
	if eB != h {
		goto aa
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = eC
aa:
	eD = *(*int32)(unsafe.Add(a, _consts[11]))
	if eD != h {
		goto ab
	}
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = eE
ab:
	eF = *(*int32)(unsafe.Add(a, _consts[13]))
	if eF != h {
		goto ac
	}
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = eG
ac:
	eH = *(*int32)(unsafe.Add(a, _consts[15]))
	if eH != h {
		goto ad
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = eI
ad:
	eJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if eJ != h {
		goto ae
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = eK
ae:
	eL = *(*int32)(unsafe.Add(a, _consts[19]))
	if eL != h {
		goto s
	}
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = eM
s:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = aa
	if uint32(F&255) < 3 {
		goto af
	}
	Fn3723(m, l1)
	a = m.M
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bO & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = ab
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	aM = base.I32_wrap_i64(bP)
	switch aM + -58 {
	case 0, 9:
		goto ag
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto t
	default:
	}
	if aM != 195 {
		goto t
	}
ag:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = id
	Fn1990(m, b+2048, b+640, b+624)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
u:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if eP != 58 {
		goto ah
	}
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bQ
	il = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = im
	bR = 4685331582133731328
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bQ
	in = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = io
	Fn1983(m, b+2032, b+544, b+528, 1405222757, b+512, 1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
ai:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iw
c:
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iy
	Fn3806(m, b+4240, b+336, 123240, 1339928)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bS
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iz
	bT = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bT
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bT
	cD = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = base.I64_extend_i32_u(aN) & 255
	if bS == 1 {
		aO = b + 2160
		goto aj
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iB
	Fn1523(m, b+4240, b+320)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	aO = b + 4240
aj:
	x = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
al:
	if aN&255 == 1 {
		q = cD
		goto am
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iD
	Fn1523(m, b+4224, b+304)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	q = jA
am:
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
ao:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	aT = 1
	jB = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	aU = base.B2i32(eV != aT) | base.F64_ne(jB, base.F64_convert_i32_s(aS&aQ))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aU)
	if aU != aT {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	cI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cI
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bV
	if bU != bV {
		goto aq
	}
	aV = base.F64_ge(cI, float64(0))
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aV)
ap:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = N
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iI
	if 1 < uint64(N+-1) {
		goto as
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) == 1 {
		goto v
	}
g:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = O
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iP
	if 1 < uint64(O+-1) {
		goto at
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto w
	}
h:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = P
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = i0
	if 1 < uint64(P+-1) {
		goto au
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto x
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.I64_extend_i32_u(A) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 0
	if A&255 != 1 {
		goto av
	}
	if base.F64_ge(D, float64(0)) == 0 {
		goto d
	}
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(fE)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = D
d:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aZ & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 0
	if B&255 != 1 {
		goto aw
	}
	if base.F64_ge(y, float64(0)) == 0 {
		goto e
	}
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(fH)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = y
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = jm
	if uint32(af&255) < 3 {
		goto ax
	}
	Fn3723(m, l1)
	a = m.M
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = jl
	if uint32(ae&255) < 3 {
		goto ay
	}
	Fn3723(m, l1)
	a = m.M
ay:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	m.G0 = b + 4256
	return
a:
	return
j:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iZ
	goto h
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(aY)
	goto j
z:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iX
	fk = Fn3800(m, b+176, b+160)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	aY = base.B2i32(fk == -1)
	goto y
X:
	Fn3694(m, 42, 85048)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn3694(m, 42, 85048)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn3694(m, 42, 85048)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h3
	Fn1074(m, b+4240, l1, b+720)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto c
k:
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hZ
	Fn1074(m, b+4240, l1, b+736)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h1
	goto c
A:
	if ag&255 == 1 {
		o = b2
		goto aC
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = g2
	Fn1523(m, b+4224, b+1264)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	o = jr
aC:
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aE:
	if av&at == 0 {
		goto k
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g4
	Fn3806(m, b+4240, b+1248, 5712, 1339568)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bm
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bn
	bo = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bl
	dM = Fn3804(m, b+1232, b+1216)
	a = m.M
	if dM != 0 {
		goto aF
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g6
	Fn3806(m, b+2112, b+1200, 5712, 1339640)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g8
	Fn3806(m, b+4240, b+1184, 86328, 1339712)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bq
	br = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = br
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bp
	dP = Fn3804(m, b+1168, b+1152)
	a = m.M
	if dP != 0 {
		goto k
	}
aF:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if dQ == 0 {
		goto az
	}
	bt = 4684333775331524608
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bu
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bu
	Fn1777(m, b+4240, b+1136, b+1120, 1683317157)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bv
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = k
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hc
	js = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = js
	if bv == 1 {
		aw = b + 2080
		goto aG
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = he
	Fn1523(m, b+4224, b+1104)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aw = b + 4224
aG:
	u = *(*float64)(unsafe.Add(a, uint32(aw)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
aI:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hg
	Fn1523(m, b+1728, b+1088)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(ay & (aA ^ -1))
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bw
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bw
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hj
	Fn1559(m, b+4240, b+1072, 148248, b+1056, 1339784, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hn
	Fn1075(m, b+4240, l1, b+1040)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hp
	Fn3806(m, b+4240, b+1024, 123240, 1339856)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bx
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hq
	by = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = k
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = by
	ck = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = ck
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(aB) & 255
	if bx == 1 {
		aC = b + 2096
		goto aL
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hs
	Fn1523(m, b+4240, b+1008)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aC = b + 4240
aL:
	w = *(*float64)(unsafe.Add(a, uint32(aC)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto aM
	}
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
aN:
	if aB&255 == 1 {
		p = ck
		goto aO
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hu
	Fn1523(m, b+4224, b+992)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	jt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	p = jt
aO:
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aQ:
	ju = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ju
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(aG & aE)
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bz
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bA
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hw
	aH = Fn3804(m, b+976, b+960)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 2
	if aH != 0 {
		goto aR
	}
	cp = float64(1)
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = cp
	if aH != 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = k
	cq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cq
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bC
	if bB != bC {
		goto aU
	}
	aI = base.F64_ge(cq, float64(0))
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(aI)
aT:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = I
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hB
	if 1 < uint64(I+-1) {
		goto aW
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto B
	}
l:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = J
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hI
	if 1 < uint64(J+-1) {
		goto aX
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto C
	}
m:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = K
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hP
	if 1 < uint64(K+-1) {
		goto aY
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) == 1 {
		goto D
	}
n:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hX
	goto c
aZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		as = 0
		goto a0
	}
	cc = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cc)), s)
	if base.F64_lt(U, float64(0)) != 0 {
		goto a1
	}
	cd = U
a2:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cd))
a0:
	at = as
	goto A
a3:
	Fn64(m, b+1984, l1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gr
	Fn1074(m, b+4240, l1, b+1616)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gt
	Fn3806(m, b+4240, b+1600, 147208, 1339136)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = H
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bf
	if base.I32_wrap_i64(H) == 0 {
		goto aA
	}
	bg = 4685331582133731328
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bh
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bh
	Fn2160(m, b+4240, b+1584, b+1568, 1405222757, 1339208)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gz
	Fn817(m, b+2064, l1, b+1552)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	ar = base.I32_wrap_i64(bi)
	switch ar + -58 {
	case 0, 9:
		goto a4
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto E
	default:
	}
	if ar != 195 {
		goto E
	}
a4:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gD
	Fn1990(m, b+4240, b+1536, b+1520)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gF
F:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if dH != 58 {
		goto a5
	}
	bj = 4685331582133731328
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bk
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bk
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gQ
	Fn1983(m, b+4240, b+1440, b+1424, 1405222757, b+1408, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gS
a6:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g0
	goto c
b:
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f0
	Fn1074(m, b+4240, l1, b+496)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ds != 9 {
		goto a7
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f2
	Fn1996(m, b+2144, b+464)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
a8:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if f7 == 1 {
		ai = b + 2144
		goto a9
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f9
	Fn1523(m, b+4240, b+448)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ai = b + 4240
a9:
	t = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto ba
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	al = ak & 2048
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(al)
	if al == 0 {
		goto c
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gd
	Fn3806(m, b+2096, b+432, 5712, 1338848)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bc
	b5 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = b5
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gf
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	b6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bd
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = b7
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = base.I64_extend_i32_u(am) & 255
	if bd == 1 {
		l = b6
		goto bc
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gh
	Fn1523(m, b+4240, b+416)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	l = jn
bc:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto bd
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
be:
	if am&255 == 1 {
		n = b7
		goto bf
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gj
	Fn1523(m, b+4224, b+400)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	jo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	n = jo
bf:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto bg
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
bh:
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_s(aq | ao)
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	Fn78(m, b+4240, l1, b+384, b+368, b+352)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
f:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a2
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fN
	a3 = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a2
	dk = Fn3804(m, b+1648, b+1632)
	a = m.M
	if dk != 0 {
		goto a3
	}
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a4
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fP
	a5 = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a4
	dl = Fn3804(m, b+1392, b+1376)
	a = m.M
	if dl == 0 {
		goto aB
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fR
	Fn3806(m, b+4240, b+1360, 147208, 1339352)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a6
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fT
	Fn3806(m, b+4240, b+1344, 149152, 1339424)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a9
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ba
	bb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a8
	do = Fn3804(m, b+1328, b+1312)
	a = m.M
	if do != 0 {
		goto k
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fV
	Fn3806(m, b+2128, b+1296, 148248, 1339496)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = base.I64_extend_i32_u(ag) & 255
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if fW == 1 {
		ah = b + 2128
		goto bi
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fY
	Fn1523(m, b+4240, b+1280)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ah = b + 4240
bi:
	s = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aZ
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
	goto A
O:
	C = base.I32_trunc_sat_f64_u(z)
	r = base.I32_wrap_i64(a1)
	di = base.B2i32(r != 1)
	if r != 1 {
		goto bj
	}
	if C == 0 {
		goto b
	}
bj:
	if r != 1 {
		goto bk
	}
	if C == 11 {
		goto b
	}
bk:
	dj = base.B2i32(r != 1)
	if r != 1 {
		goto bl
	}
	if C == 15 {
		goto b
	}
bl:
	if r != 1 {
		goto f
	}
	if C == 3 {
		goto P
	}
	goto f
a7:
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f4
	Fn3806(m, b+4240, b+480, 48512, 1338776)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f6
	goto a8
ba:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aj = 0
		goto bm
	}
	b3 = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), b3)), t)
	if base.F64_lt(R, float64(0)) != 0 {
		goto bn
	}
	b4 = R
bo:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b4))
bm:
	ak = aj
	goto bb
bn:
	b4 = base.F64_add(R, b3)
	goto bo
bd:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		an = 0
		goto bp
	}
	b8 = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), b8)), l)
	if base.F64_lt(S, float64(0)) != 0 {
		goto bq
	}
	b9 = S
br:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b9))
bp:
	ao = an
	goto be
bq:
	b9 = base.F64_add(S, b8)
	goto br
bg:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ap = 0
		goto bs
	}
	ca = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), ca)), n)
	if base.F64_lt(T, float64(0)) != 0 {
		goto bt
	}
	cb = T
bu:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
bs:
	aq = ap
	goto bh
bt:
	cb = base.F64_add(T, ca)
	goto bu
E:
	if bi != 1 {
		goto bv
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if gG == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
		jp = *(*float64)(unsafe.Add(a, uint32(b)+2080))
		jq = *(*float64)(unsafe.Add(a, uint32(b)+2064))
		*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_add(jp, jq)
		goto F
	}
bv:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gK
	Fn1974(m, b+4240, b+1504, b+1488)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gM
	goto F
a5:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gW
	Fn1559(m, b+4240, b+1472, 177288, b+1456, 1339280, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gY
	goto a6
a1:
	cd = base.F64_add(U, cc)
	goto a2
aD:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		au = 0
		goto bw
	}
	ce = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), ce)), o)
	if base.F64_lt(V, float64(0)) != 0 {
		goto bx
	}
	cf = V
by:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cf))
bw:
	av = au
	goto aE
bx:
	cf = base.F64_add(V, ce)
	goto by
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		ax = 0
		goto bz
	}
	cg = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cg)), u)
	if base.F64_lt(W, float64(0)) != 0 {
		goto bA
	}
	ch = W
bB:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ch))
bz:
	ay = ax
	goto aI
bA:
	ch = base.F64_add(W, cg)
	goto bB
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		az = 0
		goto bC
	}
	ci = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), ci)), v)
	if base.F64_lt(X, float64(0)) != 0 {
		goto bD
	}
	cj = X
bE:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cj))
bC:
	aA = az
	goto aK
bD:
	cj = base.F64_add(X, ci)
	goto bE
aM:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		aD = 0
		goto bF
	}
	cl = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), cl)), w)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto bG
	}
	cm = Y
bH:
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cm))
bF:
	aE = aD
	goto aN
bG:
	cm = base.F64_add(Y, cl)
	goto bH
aP:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aF = 0
		goto bI
	}
	cn = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cn)), p)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto bJ
	}
	co = Z
bK:
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(co))
bI:
	aG = aF
	goto aQ
bJ:
	co = base.F64_add(Z, cn)
	goto bK
aR:
	cp = float64(0)
	goto aS
aU:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hA
	dZ = Fn3800(m, b+944, b+928)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aI = base.B2i32(dZ < 1)
	goto aV
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = k
	ct = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ct
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bE
	if bD != bE {
		goto bL
	}
	aJ = base.F64_ge(ct, float64(0))
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aJ)
	goto l
aW:
	if I == 0 {
		goto l
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hD
	d1 = Fn3680(m, b+912)
	a = m.M
	if d1 == 0 {
		goto l
	}
	goto B
bL:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hH
	d2 = Fn3800(m, b+896, b+880)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aJ = base.B2i32(d2 < 1)
	goto bM
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = k
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bF
	cw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = cw
	cx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = cx
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = base.I64_extend_i32_u(aK) & 255
	if bF == 1 {
		cy = cw
		goto bN
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hM
	Fn1523(m, b+4240, b+848)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	jv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	cy = jv
bN:
	if aK&255 == 1 {
		cz = cx
		goto bO
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hO
	Fn1523(m, b+4224, b+832)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	jw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	cz = jw
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 2
	if base.F64_gt(base.F64_sub(cy, cz), float64(0.05)) != 0 {
		goto bP
	}
	cA = float64(0)
bQ:
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = cA
	goto m
aX:
	if J == 0 {
		goto m
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hK
	d4 = Fn3680(m, b+864)
	a = m.M
	if d4 == 0 {
		goto m
	}
	goto C
bP:
	cA = float64(1)
	goto bQ
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = k
	bG = 4685169129290727424
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bH
	jx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = jx
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bI
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bJ
	jy = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = jy
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bJ
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hT
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hV
	Fn1060(m, b+1968, l1, b+800, b+784, b+768, b+752)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto n
aY:
	if K == 0 {
		goto n
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hR
	d7 = Fn3680(m, b+816)
	a = m.M
	if d7 == 0 {
		goto n
	}
	goto D
t:
	if aL&255 != 1 {
		goto bR
	}
	if bP == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
		jz = *(*float64)(unsafe.Add(a, uint32(b)+2080))
		*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_add(ab, jz)
		goto u
	}
bR:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ii
	Fn1974(m, b+4240, b+608, b+592)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ik
	goto u
ah:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = is
	Fn1559(m, b+4240, b+576, 177288, b+560, 1339064, 1)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iu
	goto ai
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		aP = 0
		goto bS
	}
	cE = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), cE)), x)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bT
	}
	cF = ac
bU:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cF))
bS:
	aQ = aP
	goto al
bT:
	cF = base.F64_add(ac, cE)
	goto bU
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aR = 0
		goto bV
	}
	cG = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cG)), q)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bW
	}
	cH = ad
bX:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
bV:
	aS = aR
	goto ao
bW:
	cH = base.F64_add(ad, cG)
	goto bX
aq:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iH
	eW = Fn3800(m, b+288, b+272)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aV = base.B2i32(eW < 1)
	goto ar
v:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	cL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cL
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bX
	if bW != bX {
		goto bY
	}
	aW = base.F64_ge(cL, float64(0))
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aW)
	goto g
as:
	if N == 0 {
		goto g
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iK
	eY = Fn3680(m, b+256)
	a = m.M
	if eY == 0 {
		goto g
	}
	goto v
bY:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iO
	eZ = Fn3800(m, b+240, b+224)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aW = base.B2i32(eZ < 1)
	goto bZ
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	jC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = base.I64_extend_i32_u(G) & 255
	if 1 < uint32((G+-1)&255) {
		goto b0
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) != 1 {
		goto o
	}
	goto j
at:
	if O == 0 {
		goto h
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iR
	e1 = Fn3680(m, b+208)
	a = m.M
	if e1 == 0 {
		goto h
	}
	goto w
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = e
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	bY = base.I64_extend_i32_u(aX)
	bZ = bY & 255
	E = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if bY&127 != 67 {
		goto b1
	}
	i = base.I32_trunc_sat_f64_u(E)
	e3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if e3 != i {
		goto b2
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = e4
b2:
	e5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if e5 != i {
		goto b3
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = e6
b3:
	e7 = *(*int32)(unsafe.Add(a, _consts[9]))
	if e7 != i {
		goto b4
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = e8
b4:
	e9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if e9 != i {
		goto b5
	}
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fa
b5:
	fb = *(*int32)(unsafe.Add(a, _consts[13]))
	if fb != i {
		goto b6
	}
	fc = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = fc
b6:
	fd = *(*int32)(unsafe.Add(a, _consts[15]))
	if fd != i {
		goto b7
	}
	fe = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fe
b7:
	ff = *(*int32)(unsafe.Add(a, _consts[17]))
	if ff != i {
		goto b8
	}
	fg = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fg
b8:
	fh = *(*int32)(unsafe.Add(a, _consts[19]))
	if fh != i {
		goto b9
	}
	fi = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = fi
b9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = E
	goto z
b0:
	if G&255 == 0 {
		goto o
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iT
	e2 = Fn3680(m, b+192)
	a = m.M
	if e2 != 0 {
		goto j
	}
	goto o
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = E
	if aX&255 != 1 {
		goto z
	}
	aY = base.F64_gt(E, float64(0.05))
	goto y
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	jD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	jE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = i3
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = jD
	cS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	if Q&127 != 67 {
		goto G
	}
	j = base.I32_trunc_sat_f64_u(cS)
	fn = *(*int32)(unsafe.Add(a, _consts[5]))
	if fn != j {
		goto ca
	}
	fo = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = fo
ca:
	fp = *(*int32)(unsafe.Add(a, _consts[7]))
	if fp != j {
		goto cb
	}
	fq = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = fq
cb:
	fr = *(*int32)(unsafe.Add(a, _consts[9]))
	if fr != j {
		goto cc
	}
	fs = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fs
cc:
	ft = *(*int32)(unsafe.Add(a, _consts[11]))
	if ft != j {
		goto cd
	}
	fu = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fu
cd:
	fv = *(*int32)(unsafe.Add(a, _consts[13]))
	if fv != j {
		goto ce
	}
	fw = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = fw
ce:
	fx = *(*int32)(unsafe.Add(a, _consts[15]))
	if fx != j {
		goto cf
	}
	fy = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fy
cf:
	fz = *(*int32)(unsafe.Add(a, _consts[17]))
	if fz != j {
		goto cg
	}
	fA = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fA
cg:
	fB = *(*int32)(unsafe.Add(a, _consts[19]))
	if fB != j {
		goto G
	}
	fC = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = fC
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = cS
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b0
	jF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = jF
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jc
	Fn362(m, b+4240, l1, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto i
au:
	if P == 0 {
		goto i
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i2
	fm = Fn3680(m, b+144)
	a = m.M
	if fm == 0 {
		goto i
	}
	goto x
av:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jg
	fF = Fn3800(m, b+48, b+32)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if 0 < fF {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = D
	if uint32(A&255) < 3 {
		goto d
	}
	Fn3723(m, l1)
	a = m.M
	goto d
aw:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b))) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jk
	fI = Fn3800(m, b+16, b)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if 0 < fI {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = y
	if uint32(B&255) < 3 {
		goto e
	}
	Fn3723(m, l1)
	a = m.M
	goto e
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var dI, b, dJ, dK, dL, R, dM, S, aC, dN, dO, F, G, dP, dQ, dR int32
	var dS, dT, aD, o, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, f, u, d8, d9, ea, eb, ec, ed, ee, ef, aE, aF, eg, aG int32
	var eh, ei, aH, aI, ej, aJ, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, T, ev, ew, U, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, V, eJ, eK, W, eL, eM, eN, eO, eP, aK, eQ, X, aL, aM, eR int32
	var aN, eS, Y, aO, aP, eT, aQ, eU, Z, aR, aS, eV, aT, eW, aa, aU int32
	var aV, eX, eY, eZ, aW, e0, ab, e1, e2, e3, e4, e5, e6, e7, ac, e8 int32
	var e9, fa, aX, A, aY, H, fb, fc, fd, fe, ff, fg, I, fh, fi, fj int32
	var fk, fl, fm, fn, aZ, ad, ae, J, fo, a0, af, ag, ah, k, l, ai int32
	var aj, fp, fq, fr, fs, ft, fu, fv, fw, fx, a1, fy, fz, fA, fB, fC int32
	var e, a2, a3, fD, ak, fE, a4, a5, a6, p, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, a7, fN, a8, K, fO, fP, fQ, a9, fR, fS, ba, fT, fU, fV int32
	var fW, fX, B, fY, fZ, f0 int32
	var c, f1, f2, f3, bb, bc, bd, f4, f5, be, L, f6, f7, f8, bf, f9 int64
	var ga, bg, gb, gc, gd, ge, gf, gg, gh, gi, q, gj, gk, gl, gm, gn int64
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, bh, bi, gA, bj, gB int64
	var gC, gD, gE, gF, gG, gH, bk, bl, gI, gJ, gK, gL, bm, bn, al, am int64
	var bo, bp, gM, gN, gO, gP, bq, gQ, gR, br, gS, gT, bs, bt, an, ao int64
	var bu, bv, gU, gV, gW, gX, gY, gZ, bw, bx, by, bz, bA, bB, g0, g1 int64
	var g2, g3, g4, g5, bC, bD, bE, bF, g6, g7, g8, g9, ha, hb, bG, hc int64
	var hd, n, bH, he, hf, hg, hh, hi, hj, hk, bI, bJ, ap, aq, hl, hm int64
	var hn, ho, hp, hq, N, hr, hs, ht, hu, hv, hw, bK, hx, O, hy, hz int64
	var hA, hB, bL, hC, hD, hE, hF, hG, bM, bN, hH, hI, hJ, hK, bO, bP int64
	var bQ, bR, bS, bT, hL, hM, hN, hO, bU, hP, hQ, bV, hR, hS, bW, bX int64
	var hT, hU, bY, hV, bZ, hW, hX, b0, hY, hZ, b1, b2, h0, h1, h2, h3 int64
	var C, h4, h5, v, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ar, ih int64
	var ii, ij, ik, il, im, in, b3, io, ip, iq, ir, is, b4, b5, it, iu int64
	var iv, iw, b6, b7, b8, b9, ca, cb, ix, iy, iz, iA, cc, iB, iC, cd int64
	var iD, iE, ce, cf, iF, iG, cg, iH, ch, iI, iJ, ci, iK, iL, cj, ck int64
	var iM, iN, iO, iP, iQ, iR, iS, iT, as, at, cl, cm, cn, co, cp, cq int64
	var cr, au, cs, ct, cu, cv, av, cw, cx, cy, cz, cA, aw, cB, cC, cD int64
	var cE, ax, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, cF, cG, i5 int64
	var i6, i7, i8, cH, cI, i9, ja, cJ, cK, jb, jc, jd, je, cL, cM, jf int64
	var jg, jh, ji, jj, jk, cN, jl, jm, jn, jo, cO, cP, jp, jq, cQ, jr int64
	var cR, cS, js, jt, ju, jv, jw, jx, cT, cU, jy, jz, jA, jB, cV, cW int64
	var jC, jD, cX, cY, cZ, jE, c0, jF, jG, jH, jI, jJ, jK, jL, w, r int64
	var c1, c2, jM, jN, jO, jP, jQ, jR, c3, jS, jT, jU, P, ay, jV, jW int64
	var jX, jY, jZ, j0, D, c4, j1, j2, j3, j4, j5, s, j6, j7, j8, j9 int64
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, c5, c6 int64
	var ko, c7, kp, kq, kr, ks, kt, ku, kv, c8, kw, kx, ky, kz, kA, kB int64
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int64
	var kS, kT, kU, kV, kW, kX, kY, kZ, c9, da, h, k0, k1, az, k2, k3 int64
	var k4, k5, k6, k7, k8, k9, la, lb, lc, Q, db, ld, le, lf, lg, dc int64
	var dd, aA, lh, li, lj, de, df, lk, ll, lm, ln, lo, lp, lq, lr, ls int64
	var lt, lu, lv, lw, lx, ly, lz, lA, lB int64
	var lC, dg, dh, lD, di, dj, t, lE, lF, dk, dl, lG, dm, dn, do, dp float64
	var lH, lI, lJ, lK, lL, lM, lN, lO, dq, dr, lP, lQ, lR, lS, g, d float64
	var i, lT, ds, dt, du, dv, lU, lV, lW, lX, dw, lY, x, lZ, dx, dy float64
	var y, z, l8, dz, l9, ma, E, j, dA, dB, dC, dD, aB, dE, dF, dG float64
	var dH float64
	_, _, _ = dP, fd, fk
	dI = m.G0
	b = dI - 5440
	m.G0 = b
	if 33030144 <= uint32(b+3376) {
		goto F
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(dJ-(b+3376)) < 131073 {
		goto F
	}
	Fn1427(m, b+3376)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
F:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = f2
	Fn3806(m, b+3344, b+2504, 90728, 1119608)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = f3
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bb
	lC = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	R = base.I32_trunc_sat_f64_u(lC)
	bc = bb & 4294967295
	if bc != 0 {
		goto al
	}
	if R == 0 {
		goto e
	}
al:
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bd+-1) {
		goto am
	}
	dg = *(*float64)(unsafe.Add(a, uint32(l5)))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto G
	}
H:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gP
	Fn724(m, b+5424, l1, b+2120)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 37
	dl = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = dl
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	u = f + l1
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(u)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bq
	lG = *(*float64)(unsafe.Add(a, uint32(u)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = lG
	if bq != 6 {
		goto an
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gR
	Fn1927(m, b+3008, b+2024)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(br+-1) {
		goto ao
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) == 1 {
		goto I
	}
J:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bE
	bF = 4680765585221484544
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bC
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g6
	Fn2464(m, b+5424, b+1912, b+1896, b+1880)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = g9
ap:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hb
aq:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(bG+-1) {
		goto ar
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) == 1 {
		goto K
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 7
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cH
	ds = *(*float64)(unsafe.Add(a, uint32(l4)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if cI == cH {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = 4607182418800017408
at:
	i9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ja
	Fn717(m, b+5424, b, b+872)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ab = base.I32_wrap_i64(cI)
	if ab < 6 {
		goto i
	}
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ds) == 0) != 0 {
		goto i
	}
	if ab|128 == 195 {
		goto i
	}
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cJ
	cK = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cK
	jb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cJ
	Fn1765(m, b+3328, b+856, b+840)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
au:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cL
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cM
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jg
	Fn1710(m, b+5424, b+824, b+808)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ji
av:
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jk
	Fn719(m, b+3344, l1, b+792)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(cN+-1) {
		goto aw
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) == 1 {
		goto L
	}
j:
	cV = 4680765585221484544
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cV
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cW
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cW
	Fn1878(m, b+5424, b+648, b+632)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	lV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if base.F64_eq(lV, float64(0)) != 0 {
		goto ax
	}
	Fn1511(m, b+5424, 2)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cY
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cX
	*(*int64)(unsafe.Add(a, uint32(l4))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cZ
	jE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jE
	aX = 0
	c0 = cZ & 4294967295
	if c0 != 7 {
		I = aX
		goto k
	}
	lW = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	A = base.I32_trunc_sat_f64_u(lW)
	aY = f + A
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+6)))
	if H == 0 {
		I = A
		goto k
	}
	jF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jG
	fb = Fn1796(m, b+616)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 0 {
		I = A
		goto k
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	ff = *(*int32)(unsafe.Add(a, _consts[42]))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(fe+ff+H*24)+22)))
	if fg == 0 {
		goto ay
	}
	I = A
k:
	jH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jI
	Fn1594(m, b+5424, b+600)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jK
	lX = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	fi = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(lX))))
	aZ = aX
	ad = fi
	ae = I
	J = 65536
az:
	fo = *(*int32)(unsafe.Add(a, _consts[43]))
	dw = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if ad == 0 {
		dA = dw
		goto aA
	}
	a0 = f + ae
	lY = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = base.I32_trunc_sat_f64_u(lY)
	ag = f + af
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = aZ + f + 9
	l = 0
	w = jL
	ai = f
	x = dw
aB:
	if J != 65536 {
		goto aC
	}
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	aj = f + base.I32_trunc_sat_f64_u(lZ)
	fp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(fp) <= uint32(l) {
		goto l
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(fq) <= uint32(l) {
		goto l
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	r = *(*int64)(unsafe.Add(a, uint32(ai+fr)))
	if r == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(r) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = r
m:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jN
aE:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+6)))
	if J == fu {
		goto f
	}
	if c0 != 7 {
		goto aF
	}
	fv = *(*int32)(unsafe.Add(a, _consts[43]))
	if fv == fo {
		goto f
	}
aF:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jR
	Fn1877(m, b+2552, b+584, b+568)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	if 1 < uint64(c3+-1) {
		goto aG
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2552))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto f
	}
	h = w
	j = x
c:
	a9 = l + 1
	if ad != a9 {
		k = k + 12
		l = a9
		w = h
		ai = ai + 8
		x = j
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = h
	dA = j
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = dA
aH:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = az
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = k2
	if 1 < uint64(az+-1) {
		goto aI
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto M
	}
n:
	lm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lp
	Fn718(m, b+3312, l1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(l2)))
	lr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lq
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lB
	Fn722(m, l0, l1, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	f0 = m.ExcPending
	if f0 == 0 {
		m.G0 = b + 5440
		return
	}
a:
	return
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = S + l1
	be = int64(*(*uint8)(unsafe.Add(a, uint32(aC)+352)))
	lD = *(*float64)(unsafe.Add(a, uint32(aC)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = lD
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = L
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f8
	Fn2464(m, b+3072, b+2472, b+2456, b+2440)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if 1 < uint64(bf+-1) {
		goto aJ
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto N
	}
O:
	gK = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gK
	gL = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gL
	Fn3806(m, b+3312, b+2200, 84560, 1121048)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bm
	Fn3806(m, b+5424, b+2184, 84576, 1121120)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = am
	bo = 4681218034256314368
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = al
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gN
	Fn2464(m, b+5424, b+2168, b+2152, b+2136)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto e
am:
	if bd == 0 {
		goto H
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = f5
	dM = Fn3680(m, b+2488)
	a = m.M
	if dM == 0 {
		goto H
	}
	goto G
N:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	F = S + R
	G = base.I32_wrap_i64(bc)
	dP = base.B2i32(G != 72)
	t = float64(0)
aK:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bg
	gb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = gb
	if G != 72 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(dQ)
aM:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if ge != 1 {
		goto aN
	}
	lE = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if base.F64_lt(t, lE) != 0 {
		goto P
	}
aO:
	bk = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bk
	bl = 4679895321768099840
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bk
	d2 = Fn3680(m, b+2360)
	a = m.M
	if d2 == 0 {
		goto e
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gJ
	Fn1868(m, b+5424, b+2344)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto e
aJ:
	if bf == 0 {
		goto O
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ga
	dO = Fn3680(m, b+2424)
	a = m.M
	if dO == 0 {
		goto O
	}
	goto N
aL:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gd
	Fn2465(m, b+3296, b+2408)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto aM
P:
	if G != 72 {
		goto aP
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	o = base.I32_trunc_sat_f64_u(t)
aQ:
	if 2147483646 < uint32(o) {
		goto R
	}
	if base.F64_ne(t, base.F64_convert_i32_u(o)) != 0 {
		goto R
	}
	dU = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(dU) <= uint32(o) {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(dV) <= uint32(o) {
		goto o
	}
	dW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = *(*int64)(unsafe.Add(a, uint32(S+dW+o<<3)))
	if q == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(q) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = q
p:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bi
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = gA
	if base.I32_wrap_i64(bi) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(R)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bj
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gB
	Fn2157(m, b+3264, b+2232, o)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
aS:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = gD
q:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gF
	Fn724(m, b+5424, l1, b+2216)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = gG
	lF = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	dk = base.F64_add(lF, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l5))) = dk
	gH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = gH
	t = dk
	goto aK
aN:
	gf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gi
	dS = Fn3800(m, b+2392, b+2376)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != -1 {
		goto aO
	}
	goto P
o:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bh
	goto p
aP:
	if G&-129 != 67 {
		goto aT
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gr
	Fn1679(m, b+5424, b+2296, b+2280)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = gt
	goto q
Q:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aU
	}
	aD = 0
aV:
	o = aD
	goto aQ
aU:
	aD = -1
	goto aV
R:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gm
	Fn2471(m, b+3280, b+2264, b+2248)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto q
aR:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto p
aT:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gx
	Fn2471(m, b+5424, b+2328, b+2312)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = gz
	goto q
an:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bw
	Fn3806(m, b+3200, b+2104, 84024, 1670840)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bA
	bB = 4680765585221484544
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = by
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = g2
	Fn2469(m, b+5424, b+2088, b+2072, b+2056, b+2040)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = g5
	goto aq
I:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bs
	Fn3806(m, b+5424, b+1992, 84024, 1121192)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = an
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bu
	bv = 4680765585221484544
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bv
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = an
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bv
	Fn2469(m, b+5424, b+1976, b+1960, b+1944, b+1928)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gZ
	goto ap
ao:
	if br == 0 {
		goto J
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gT
	d8 = Fn3680(m, b+2008)
	a = m.M
	if d8 == 0 {
		goto J
	}
	goto I
K:
	ef = 0
	aE = *(*int32)(unsafe.Add(a, _consts[46]))
	aF = Fn3674(m, ef, 6)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = aF + eg
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aE + 122
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(aF)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = n
	bH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = n
	he = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hg
	Fn716(m, b+3360, b+1848, l1, b+1832, b+1816, b+1800)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hi
	Fn2040(m, b+5424, b+1784)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hk
	aH = 0
	aI = Fn3674(m, aH, 6)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = aI + ej
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aE + 134
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(aI)
	lH = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	ek = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(lH))+12))
	if ek == 0 {
		goto aW
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bI
	Fn3806(m, b+5424, b+1768, 94472, 1121264)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ap
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ho
	Fn2464(m, b+5424, b+1752, b+1736, b+1720)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = hq
aX:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bK
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hx
	O = bK & 4294967295
	if O != 72 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	lI = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	eo = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(lI))))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(eo)
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 0
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bL
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if hC != bL {
		goto a0
	}
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if base.F64_gt(lJ, float64(0)) != 0 {
		goto S
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = 4681233427419103232
a2:
	C = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = C
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(l5))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = dl
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(u)+368)))
	lM = *(*float64)(unsafe.Add(a, uint32(u)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = h5
	v = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if v != 1 {
		goto T
	}
	if C != 1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	lN = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	lO = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_add(lN, lO)
a3:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ig
	Fn2471(m, b+5424, b+1352, b+1336)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ar
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ih
	if 1 < uint64(ar+-1) {
		goto a4
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) != 1 {
		goto r
	}
	goto d
ar:
	if bG == 0 {
		goto d
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hd
	ee = Fn3680(m, b+1864)
	a = m.M
	if ee == 0 {
		goto d
	}
	goto K
aW:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = N
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = N
	Fn1917(m, b+5424, b+1704, b+1688, b+1672)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = hw
	goto aX
aY:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hz
	Fn2465(m, b+5424, b+1656)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hB
	goto aZ
S:
	if O != 72 {
		goto a5
	}
	bM = 4681231228395847680
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bN
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bN
	Fn1660(m, b+5424, b+1544, b+1528)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = hK
a6:
	T = *(*int32)(unsafe.Add(a, uint32(b)+3272))
	if T < 6 {
		goto s
	}
	lK = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	if base.B2i32(T == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lK) == 0) != 0 {
		goto s
	}
	if T|128 == 195 {
		goto s
	}
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bU
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hQ
	bV = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bU
	Fn1765(m, b+3248, b+1512, b+1496)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
a7:
	bW = 4681229579128406016
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bX
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hU
	Fn1710(m, b+5424, b+1480, b+1464)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bY
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hV
	U = base.I32_wrap_i64(bY)
	if U < 6 {
		goto t
	}
	lL = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lL) == 0) != 0 {
		goto t
	}
	if U|128 == 195 {
		goto t
	}
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bZ
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hX
	b0 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bZ
	Fn1765(m, b+3184, b+1448, b+1432)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
a8:
	b1 = 4681232327907475456
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = b1
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b2
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b2
	Fn1710(m, b+5424, b+1416, b+1400)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = h3
	goto a2
a0:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hG
	eq = Fn3800(m, b+1640, b+1624)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != -1 {
		goto a1
	}
	goto S
a5:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bO
	Fn3806(m, b+3168, b+1608, 48888, 1670912)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bR
	bS = 4681231228395847680
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bQ
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hM
	Fn2464(m, b+5424, b+1592, b+1576, b+1560)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = hO
	goto a6
s:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = hS
	goto a7
t:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hZ
	goto a8
T:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h9
	Fn1974(m, b+5424, b+1384, b+1368)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ib
	goto a3
r:
	if O != 72 {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
	lP = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	eC = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(lP))))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(eC)
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 0
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = b3
	io = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if io != b3 {
		goto bb
	}
	lQ = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_gt(lQ, float64(0)) != 0 {
		goto U
	}
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4681235626442358784
bd:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = iR
	iS = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iS
	iT = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iT
	Fn3806(m, b+5424, b+1032, 84560, 1121336)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = as
	Fn3806(m, b+5424, b+1016, 84576, 1121408)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cm
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = -536561674260104
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cl
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	co = C + -1
	if 3 < uint64(co) {
		goto u
	}
	switch base.I32_wrap_i64(co) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto be
	}
	cp = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cp) {
		goto bf
	}
	cq = cp
bg:
	au = cq
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = au
	d = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	cs = v + -1
	if 3 < uint64(cs) {
		goto v
	}
	switch base.I32_wrap_i64(cs) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto bh
	}
	ct = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ct) {
		goto bi
	}
	cu = ct
bj:
	av = cu
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = av
	i = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	cx = cw + -1
	if 3 < uint64(cx) {
		goto w
	}
	switch base.I32_wrap_i64(cx) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto bk
	}
	cy = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cy) {
		goto bl
	}
	cz = cy
bm:
	aw = cz
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aw
	cB = v + -1
	if 3 < uint64(cB) {
		goto x
	}
	switch base.I32_wrap_i64(cB) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto bn
	}
	cC = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(cC) {
		goto bo
	}
	cD = cC
bp:
	ax = cD
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ax
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iZ
	Fn2513(m, b+5424, b+1000, b+984, b+968, 5, b+2664)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	i0 = int64(*(*uint8)(unsafe.Add(a, uint32(u)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = i0
	lT = *(*float64)(unsafe.Add(a, uint32(u)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = lT
	if C != 1 {
		goto Z
	}
	if v != 1 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_add(g, d)
bq:
	cF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cF
	cG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cG
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cF
	Fn2466(m, b+5424, b+920, b+904, b+888)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto d
a4:
	if ar == 0 {
		goto r
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ij
	eB = Fn3680(m, b+1320)
	a = m.M
	if eB != 0 {
		goto d
	}
	goto r
a9:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = il
	Fn2465(m, b+5424, b+1304)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = in
	goto ba
U:
	if O != 72 {
		goto br
	}
	b4 = 4681231228395847680
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = b4
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = b5
	it = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b5
	Fn1660(m, b+5424, b+1192, b+1176)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = iw
bs:
	V = *(*int32)(unsafe.Add(a, uint32(b)+3176))
	if V < 6 {
		goto y
	}
	lR = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lR) == 0) != 0 {
		goto y
	}
	if V|128 == 195 {
		goto y
	}
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cc
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iC
	cd = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cc
	Fn1765(m, b+3152, b+1160, b+1144)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
bt:
	ce = 4681235076686544896
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cf
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iG
	Fn1710(m, b+5424, b+1128, b+1112)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cg
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iH
	W = base.I32_wrap_i64(cg)
	if W < 6 {
		goto z
	}
	lS = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lS) == 0) != 0 {
		goto z
	}
	if W|128 == 195 {
		goto z
	}
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ch
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iJ
	ci = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ch
	Fn1765(m, b+3120, b+1096, b+1080)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
bu:
	cj = 4681232327907475456
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ck
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ck
	Fn1710(m, b+5424, b+1064, b+1048)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = iP
	goto bd
bb:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = is
	eE = Fn3800(m, b+1288, b+1272)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE != -1 {
		goto bc
	}
	goto U
br:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b6
	Fn3806(m, b+3136, b+1256, 48888, 1670984)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = b9
	ca = 4681231228395847680
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ca
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b8
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iy
	Fn2464(m, b+5424, b+1240, b+1224, b+1208)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = iA
	goto bs
y:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iE
	goto bt
z:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iL
	goto bu
u:
	au = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto V
be:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bv
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto u
	}
bv:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	aM = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bw:
	au = base.I64_extend_i32_u(aM) | -2212217395085312
	goto V
bf:
	cq = 9221120237041090560
	goto bg
aa:
	eP = 0
	aK = Fn3674(m, eP, 4)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aK + eQ
	cr = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(g, float64(0))
	if uint64(cr) < 4294967296 {
		goto bx
	}
	aL = 2
by:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aL
	aM = aK
	goto bw
bx:
	aL = 1
	goto by
v:
	av = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto W
bh:
	if base.F64_ge(d, float64(0)) == 0 {
		goto bz
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto v
	}
bz:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	aP = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
bA:
	av = base.I64_extend_i32_u(aP) | -2212217395085312
	goto W
bi:
	cu = 9221120237041090560
	goto bj
ab:
	eR = 0
	aN = Fn3674(m, eR, 4)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aN + eS
	cv = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(d, float64(0))
	if uint64(cv) < 4294967296 {
		goto bB
	}
	aO = 2
bC:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aO
	aP = aN
	goto bA
bB:
	aO = 1
	goto bC
w:
	aw = cw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto X
bk:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bD
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto w
	}
bD:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	aS = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bE:
	aw = base.I64_extend_i32_u(aS) | -2212217395085312
	goto X
bl:
	cz = 9221120237041090560
	goto bm
ac:
	eT = 0
	aQ = Fn3674(m, eT, 4)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = aQ + eU
	cA = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(i, float64(0))
	if uint64(cA) < 4294967296 {
		goto bF
	}
	aR = 2
bG:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aR
	aS = aQ
	goto bE
bF:
	aR = 1
	goto bG
x:
	ax = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto Y
bn:
	if base.F64_ge(d, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto x
	}
bH:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	aV = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
bI:
	ax = base.I64_extend_i32_u(aV) | -2212217395085312
	goto Y
bo:
	cD = 9221120237041090560
	goto bp
ad:
	eV = 0
	aT = Fn3674(m, eV, 4)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = aT + eW
	cE = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(d, float64(0))
	if uint64(cE) < 4294967296 {
		goto bJ
	}
	aU = 2
bK:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aU
	aV = aT
	goto bI
bJ:
	aU = 1
	goto bK
Z:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i4
	Fn1974(m, b+3088, b+952, b+936)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto bq
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 2
	aW = base.I32_trunc_sat_f64_u(ds)
	if aW != 0 {
		goto bL
	}
	dt = float64(0)
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = dt
	if aW == 0 {
		goto av
	}
	goto at
bL:
	dt = float64(1)
	goto bM
i:
	jd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = je
	goto au
L:
	jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jo
	Fn3806(m, b+5424, b+760, 87736, 1122128)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cO
	Fn717(m, b+5424, b, b+744)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jq
	Fn3806(m, b+5424, b+728, 87736, 1122200)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cQ
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jr
	ac = base.I32_wrap_i64(cQ)
	if ac < 6 {
		goto A
	}
	lU = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if base.B2i32(ac == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lU) == 0) != 0 {
		goto A
	}
	if ac|128 == 195 {
		goto A
	}
	cR = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cR
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cS
	js = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cS
	Fn1765(m, b+5424, b+712, b+696)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jv
bN:
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cT
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cU
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jz
	Fn1710(m, b+5424, b+680, b+664)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jB
	goto j
aw:
	if cN == 0 {
		goto j
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jm
	e4 = Fn3680(m, b+776)
	a = m.M
	if e4 == 0 {
		goto j
	}
	goto L
A:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jx
	goto bN
ax:
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = k1
	goto aH
ay:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[0]))
	fm = *(*int32)(unsafe.Add(a, _consts[42]))
	fn = *(*int32)(unsafe.Add(a, uint32(fl+fm+H*24)+8))
	aZ = fn + 8
	ad = fj
	ae = A
	J = H
	goto az
bO:
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 2
	Fn3694(m, 42, 85048)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c2
	goto m
aC:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1))))
	if fs&4 == 0 {
		h = w
		j = x
		goto c
	}
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c1 == 5 {
		h = w
		j = x
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c1
	ft = *(*int32)(unsafe.Add(a, uint32(k+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(ft)
	goto aE
aD:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
f:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jU
	P = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = P
	y = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	a1 = Fn3786(m, b+536, 87736, 3)
	a = m.M
	if a1 != 0 {
		goto bP
	}
	z = float64(1)
bQ:
	ay = 2
	if a1 != 0 {
		h = ay
		j = z
		goto c
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = jY
	if ah == 72 {
		goto bR
	}
	if ah != 7 {
		goto bS
	}
	if ae != af {
		goto b
	}
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+6)))
	if J != fy {
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(k+-5)))
	if fz != base.I32_trunc_sat_f64_u(y) {
		goto b
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.I32_wrap_i64(P) != fA {
		goto b
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1))))
	if fB&1 != 0 {
		goto b
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j0
	fC = m.G0
	e = fC - 48
	m.G0 = e
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	l8 = *(*float64)(unsafe.Add(a, uint32(b+472)))
	a3 = a2 + base.I32_trunc_sat_f64_u(l8)
	fD = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ak = a2 + fD
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+6)))
	if fE != 0 {
		goto bT
	}
	a4 = ak + l*20
	dz = *(*float64)(unsafe.Add(a, uint32(a4)+8))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+17)))
	if D != 58 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = D
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = dz
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = D
	c4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = c4
	*(*int64)(unsafe.Add(a, uint32(e))) = c4
	Fn3784(m, e+32, e)
	a = m.M
	j1 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = j2
ae:
	m.G0 = e + 48
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j5
bV:
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3288)))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+3272))
	if fM != 1 {
		goto bW
	}
	a7 = base.I32_wrap_i64(c8)
	if a7 == 72 {
		goto bX
	}
	if a7 != 0 {
		goto bY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 2
	Fn3694(m, 42, 85048)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if c3 == 0 {
		h = w
		j = x
		goto c
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jT
	fx = Fn3680(m, b+552)
	a = m.M
	if fx == 0 {
		h = w
		j = x
		goto c
	}
	goto f
bP:
	z = float64(0)
	goto bQ
g:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = kv
	goto bV
h:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c6
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ko
	if base.I32_wrap_i64(c6) != 0 {
		goto bZ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2536)) = base.F64_convert_i32_u(af)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c7
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kp
	Fn2157(m, b+5424, b+488, p)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kr
bZ:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kt
	goto g
B:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c5
	goto h
b:
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kl
	Fn2471(m, b+5424, b+456, b+440)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kn
	goto g
bS:
	if ah&-129 != 67 {
		goto b
	}
	if P != 1 {
		goto b
	}
	kc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kf
	Fn1679(m, b+5424, b+424, b+408)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kh
	goto g
bR:
	if P != 1 {
		goto b
	}
	if base.F64_gt(y, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto af
	}
	p = base.I32_trunc_sat_f64_u(y)
b0:
	if 2147483646 < uint32(p) {
		goto ag
	}
	if base.F64_ne(y, base.F64_convert_i32_u(p)) != 0 {
		goto ag
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(fF) <= uint32(p) {
		goto B
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(fG) <= uint32(p) {
		goto B
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	s = *(*int64)(unsafe.Add(a, uint32(f+fH+p<<3)))
	if s == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(s) {
		goto b1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = s
	goto h
bT:
	a5 = l << 3
	j3 = int64(*(*uint8)(unsafe.Add(a, uint32(ak+l+a5&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = j3
	l9 = *(*float64)(unsafe.Add(a, uint32(ak+a5+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l9
	goto ae
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dz
	goto ae
af:
	if base.F64_gt(y, float64(0)) != 0 {
		goto b2
	}
	a6 = 0
b3:
	p = a6
	goto b0
b2:
	a6 = -1
	goto b3
ag:
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j9
	Fn2471(m, b+5424, b+520, b+504)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kb
	goto g
b1:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto h
bW:
	if c8 == 0 {
		goto bO
	}
	kU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kZ
	Fn1764(m, b+5424, b+392, b+376, b+360)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c9
	h = ay
	j = z
	goto c
ah:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kT
	h = ay
	j = z
	goto c
bY:
	kK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kP
	Fn1764(m, b+5424, b+280, b+264, b+248)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kR
	goto ah
bX:
	ma = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	E = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	K = base.I32_trunc_sat_f64_u(E)
b4:
	if 2147483646 < uint32(K) {
		goto aj
	}
	if base.F64_ne(E, base.F64_convert_i32_u(K)) != 0 {
		goto aj
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kx
	Fn3771(m, base.I32_trunc_sat_f64_u(ma), K, b+296)
	a = m.M
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kz
b5:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kJ
	goto ah
ai:
	if base.F64_gt(E, float64(0)) != 0 {
		goto b6
	}
	a8 = 0
b7:
	K = a8
	goto b4
b6:
	a8 = -1
	goto b7
aj:
	kA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kF
	Fn1764(m, b+5424, b+344, b+328, b+312)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kH
	goto b5
M:
	k5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = k6
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ba != 33 {
		goto b8
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k8
	Fn1896(m, b+2520, b+216)
	a = m.M
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = la
	fT = Fn3786(m, b+200, 26696, 8)
	a = m.M
	aB = base.F64_convert_i32_s(fT)
b9:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = aB
	if base.F64_eq(aB, float64(0)) != 0 {
		B = l2
		goto C
	}
	lb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lc
	Fn3806(m, b+5424, b+184, 84520, 1122416)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Q
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = Q
	if 1 < uint64(Q+-1) {
		goto ca
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) != 1 {
		goto D
	}
ak:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aA
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lh
	if 1 < uint64(aA+-1) {
		goto cb
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	dH = float64(0)
	if base.F64_gt(dG, dH)|base.F64_lt(dG, dH) != 1 {
		goto E
	}
	B = b + 3248
C:
	de = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = de
	df = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = df
	lk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = de
	Fn720(m, b+5424, l1, b+120, b+104)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto n
aI:
	if az == 0 {
		goto n
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k4
	fS = Fn3680(m, b+232)
	a = m.M
	if fS == 0 {
		goto n
	}
	goto M
b8:
	if ba == 6 {
		goto cc
	}
	dD = float64(0)
cd:
	aB = dD
	goto b9
cc:
	dD = float64(1)
	goto cd
D:
	lf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lg
	Fn3806(m, b+5424, b+152, 368, 1122488)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dc
	goto ak
ca:
	if Q == 0 {
		goto D
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = le
	fV = Fn3680(m, b+168)
	a = m.M
	if fV != 0 {
		goto ak
	}
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = 4681024520209825792
	B = b + 3248
	goto C
cb:
	if aA == 0 {
		goto E
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lj
	fX = Fn3680(m, b+136)
	a = m.M
	if fX == 0 {
		goto E
	}
	B = b + 3248
	goto C
}
func Fn1074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, b, aD, aE, aF, aG, aH, aI, aJ, y, z, A, p, q, l, c int32
	var B, aK, aL, aM, aN, aO, aP, C, f, aQ, aR, aS, D, aT, aU, r int32
	var aV, aW, aX, E, aY, F, G, H, aZ, I, J, a0, a1, a2, a3, a4 int32
	var K, a5, a6, a7, L, a8, a9, ba, bb, bc, bd, N, O, P, be, bf int32
	var bg int32
	var e, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var Q, bw, bx, R, S, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, g, bK, bL, bM, bN, bO, T, s, bP, U, bQ, bR, V, n, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, W, X, b3, b4, b5, b6 int64
	var Y, Z, b7, b8, b9, ca, aa, cb, cc, cd, ce, ab, ac, ad, ae, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, af, cr, cs, ct, cu int64
	var cv, ag, cw, cx, cy, cz, ah, ai int64
	var i, aj, t, ak, cA, al, d, am, cB, cC, u, o, an, j, ao, v float64
	var ap, cD, h, aq, w, ar, cE, as, at, au, av, cF, aw, cG, ax, cH float64
	var cI, k, ay, x, az, aA, aB float64
	aC = m.G0
	b = aC - 2832
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(aD-(b+752)) < 131073 {
		goto i
	}
	Fn1427(m, b+752)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bi
	Fn3806(m, b+720, b+576, 148912, 1338344)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bk
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG != 9 {
		goto r
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	Fn1996(m, b+2816, b+544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bo
s:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bt == 1 {
		y = b + 720
		goto t
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	Fn1523(m, b+2816, b+528)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	y = b + 2816
t:
	i = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
v:
	if A&16 == 0 {
		goto w
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+736))
	p = base.I32_trunc_sat_f64_u(cA)
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+744)))
	if Q != 7 {
		goto x
	}
	if p == 0 {
		goto e
	}
x:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	l = q + p
	c = q + l1
	al = base.F64_convert_i32_u(l1)
	B = base.I32_wrap_i64(Q)
	d = float64(0)
j:
	if B == 72 {
		goto y
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	Fn2465(m, b+2816, b+512)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	R = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = am
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = S
	if R != S {
		goto z
	}
	if base.F64_lt(d, am) != 0 {
		goto k
	}
e:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	Fn1073(m, b+2816, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
w:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	Fn3806(m, b+2816, b+64, 148856, 1338560)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cr
	if af == 1 {
		N = b + 720
		goto A
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	Fn1523(m, b+2816, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	N = b + 2816
A:
	k = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
C:
	if P&10256 == 0 {
		goto l
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	Fn3806(m, b+2816, b+32, 146088, 1338632)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ag
	*(*float64)(unsafe.Add(a, uint32(l2))) = aA
	if base.I32_wrap_i64(ag) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		goto l
	}
f:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	Fn83(m, b+2816, l1, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	Fn3806(m, b+2816, b, 149136, 1338704)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ah
	*(*float64)(unsafe.Add(a, uint32(l2))) = aB
	if base.I32_wrap_i64(ah) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aB) != 0 {
		goto f
	}
l:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2832
	return
a:
	return
r:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	Fn3806(m, b+2816, b+560, 48512, 1338416)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bs
	goto s
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		z = 0
		goto D
	}
	aj = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aj)), i)
	if base.F64_lt(t, float64(0)) != 0 {
		goto E
	}
	ak = t
F:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
D:
	A = z
	goto v
E:
	ak = base.F64_add(t, aj)
	goto F
m:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(aV)
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = al
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = u
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto G
	}
	Fn3723(m, l1)
	a = m.M
G:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	Fn85(m, b+2816, l1, b+352, b+336)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bX
	Fn3806(m, b+688, b+320, 123240, 1338488)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	an = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = base.I64_extend_i32_u(E) & 255
	bY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if bY == 1 {
		F = b + 688
		goto H
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b0
	Fn1523(m, b+2816, b+304)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	F = b + 2816
H:
	j = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
J:
	if E&255 == 1 {
		h = an
		goto K
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b2
	Fn1523(m, b+2800, b+288)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	h = cD
K:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
M:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	if a0 != 1 {
		goto N
	}
	cE = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	if base.F64_eq(cE, base.F64_convert_i32_s(J&H)) != 0 {
		goto b
	}
N:
	as = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = as
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = X
	if W != X {
		goto O
	}
	if base.F64_ge(as, float64(0)) != 0 {
		goto n
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = base.I64_extend_i32_u(r) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	L = r & 255
	if L != 1 {
		goto P
	}
	if base.F64_ge(o, float64(0)) == 0 {
		goto c
	}
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = o
	d = base.F64_add(d, float64(1))
	goto j
d:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bP
	if base.I32_wrap_i64(s) != 0 {
		V = s
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(p)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	Fn2157(m, b+672, b+368, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	V = bR
Q:
	cC = *(*float64)(unsafe.Add(a, uint32(b)+672))
	n = V
	u = cC
	goto m
g:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = T
	goto d
h:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	n = bO
	u = cB
	goto m
y:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(d, base.F64_convert_i32_u(aP)) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto o
	}
	f = base.I32_trunc_sat_f64_u(d)
R:
	if 2147483646 < uint32(f) {
		goto p
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aQ) <= uint32(f) {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aR) <= uint32(f) {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = *(*int64)(unsafe.Add(a, uint32(q+aS+f<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	if B&-129 != 67 {
		goto T
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	Fn1679(m, b+2816, b+432, b+416)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto h
z:
	by = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bB
	aL = Fn3800(m, b+496, b+480)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != -1 {
		goto e
	}
	goto k
T:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	Fn2471(m, b+2816, b+464, b+448)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto h
o:
	if base.F64_gt(d, float64(0)) != 0 {
		goto U
	}
	C = 0
V:
	f = C
	goto R
U:
	C = -1
	goto V
p:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	Fn2471(m, b+2816, b+400, b+384)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto h
S:
	if g&4398046511104 != 0 {
		D = b + 2816
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		G = 0
		goto W
	}
	ao = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ao)), j)
	if base.F64_lt(v, float64(0)) != 0 {
		goto X
	}
	ap = v
Y:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
W:
	H = G
	goto J
X:
	ap = base.F64_add(v, ao)
	goto Y
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		I = 0
		goto Z
	}
	aq = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aq)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto aa
	}
	ar = w
ab:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
Z:
	J = I
	goto M
aa:
	ar = base.F64_add(w, aq)
	goto ab
n:
	at = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = at
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = Z
	if Y != Z {
		goto ac
	}
	if base.F64_ge(at, float64(0)) != 0 {
		goto q
	}
	goto b
O:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b6
	a1 = Fn3800(m, b+272, b+256)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if 0 < a1 {
		goto b
	}
	goto n
q:
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	au = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = au
	av = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = av
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = base.I64_extend_i32_u(K) & 255
	if aa == 1 {
		aw = au
		goto ad
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	Fn1523(m, b+2816, b+208)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	aw = cF
ad:
	if K&255 == 1 {
		ax = av
		goto ae
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	Fn1523(m, b+2800, b+192)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	ax = cG
ae:
	if base.F64_gt(base.F64_sub(aw, ax), float64(0.05)) == 0 {
		goto b
	}
	cH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cH
	cI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = al
	ab = 4684828555564023808
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ae
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	ch = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	Fn1060(m, b+2816, l1, b+176, b+160, b+144, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
ac:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ca
	a3 = Fn3800(m, b+240, b+224)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 0 < a3 {
		goto b
	}
	goto q
c:
	d = base.F64_add(d, float64(1))
	goto j
P:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	a9 = Fn3800(m, b+112, b+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if 0 < a9 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = o
	if uint32(L) < 3 {
		goto c
	}
	Fn3723(m, l1)
	a = m.M
	goto c
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		O = 0
		goto af
	}
	ay = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ay)), k)
	if base.F64_lt(x, float64(0)) != 0 {
		goto ag
	}
	az = x
ah:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
af:
	P = O
	goto C
ag:
	az = base.F64_add(x, ay)
	goto ah
}
func Fn1759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, aP, dp, iI, iJ, dq, iK, iL, dr, iM, iN, iO, iP, ds, iQ int64
	var iR, iS, iT, ai, dt, iU, iV, iW, du, dv, iX, iY, iZ, i0, dw, dx int64
	var i1, i2, dy, i3, i4, dz, i5, i6, i7, i8, aj, dA, i9, ja, jb, dB int64
	var dC, dD, jc, jd, ak, je, jf, jg, jh, dE, dF, ji, jj, jk, jl, dG int64
	var dH, jm, jn, jo, jp, jq, jr, js, B, dI, dJ, jt, ju, al, jv, jw int64
	var jx, jy, jz, jA, jB, dK, jC, jD, aQ, jE, jF, jG, dL, C, dM, jH int64
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, dN, jR, jS, jT, dO, D, dP int64
	var jU, jV, dQ, jW, jX, jY, jZ, j0, j1, j2, dR, dS, j3, j4, dT, j5 int64
	var j6, dU, dV, dW, j7, j8, dX, dY, j9, ka, dZ, kb, kc, d0, d1, d2 int64
	var kd, ke, kf, kg, aR, kh, w, d3, ki, kj, kk, kl, d4, d5, km, kn int64
	var d6, ko, kp, d7, kq, kr, ks, kt, ku, d8, kv, kw, bJ, d9, kx, ky int64
	var kz, kA, kB, kC, kD, bK, kE, kF, ea, am, eb, ec, kG, kH, ed, kI int64
	var kJ, bL, kK, kL, kM, ee, E, ef, eg, kN, kO, kP, kQ, kR, kS, kT int64
	var eh, ei, kU, kV, kW, bM, kX, ej, kY, kZ, ek, el, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, bN, k8, bO, x, em, k9, la, lb, lc, en, eo, ld int64
	var le, ep, lf, lg, eq, lh, li, lj, lk, ll, er, lm, ln, bP, lo, lp int64
	var lq, bQ, lr, ls, lt, lu, lv, lw, es, et, lx, ly, eu, lz, lA, lB int64
	var lC, an, ev, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT int64
	var lU, b, aS, j, e, r, ew, P, c, bR, ex, ey, ez, eA, eB, bS int32
	var bT, ao, eC, eD, eE, eF, bU, aT, ap, eG, eH, eI, bV, bW, eJ, eK int32
	var eL, eM, eN, bX, aU, eO, eP, lV, eQ, aV, bY, lW, eR, F, eS, eT int32
	var k, s, eU, bZ, aq, eV, eW, ar, b0, lX, eX, lY, eY, b1, b2, aW int32
	var eZ, e0, e1, aX, b3, aY, lZ, e2, as, e3, e4, l3, e5, e6, l4, e7 int32
	var b4, l5, l6, e8, b5, e9, fa, at, fb, l7, l8, b6, b7, b8, l9, fc int32
	var ma, au, mb, fd, fe, ff, fg, aZ, mc, b9, ca, md, fh, fi, me, a0 int32
	var fj, mf, fk, fl, mg, fm, fn, cb, cc, G, a1, fo, fp, fq, cd, mh int32
	var mi, mj, mk, ml, mm, fr, fs, ft, mn, mo, fu, fv, fw, mp, ce, mq int32
	var av, fx, a2, fy, mr, fz, aw, cf, ms, fA, mt, fB, fC, mu, fD, a3 int32
	var mv, cg, ch, a4, fE, fF, mw, a5, ci, a6, mx, fG, ax, fH, fI, my int32
	var fJ, fK, mz, fL, cj, mA, mB, fM, ck, fN, fO, ay, fP, mC, mD, cl int32
	var cm, cn, mE, fQ, mF, az, mG, fR, fS, fT, fU, a7, mH, co, cp, mI int32
	var fV, fW, mJ, a8, fX, mK, fY, fZ, mL, f0, f1, cq, cr, H, mM, mN int32
	var a9, f2, cs, ct, mO, mP, mQ, mR, mS, mT, f3, f4, f5, mU, mV, g int32
	var mW, f6, mX, f7, f8, mY, mZ, m0, m1, m2, m3, m4, f9, m5, m6, m7 int32
	var ga, m8, m9, na, nb, nc, nd, gb, ne, nf, ng, nh, gc, ba, ni, bb int32
	var bc, gd, ge, gf, aA, cu, gg, gh, cv, cw, gi, gj, gk, gl, gm, Q int32
	var t, gn, cx, nj, nk, nl, nm, nn, I, no, cy, R, np, nq, nr, gp int32
	var S, ns, nt, nu, gq, nv, nw, T, bd, nx, o, ny, nz, nA, nB, nC int32
	var nD, gr, gs, cz, nE, nF, nG, nH, nI, nJ, gt, cA, gu, U, be, cB int32
	var gv, gw, gx, gy, gz, cC, aB, cD, gA, gB, gC, gD, cE, bf, aC, gE int32
	var gF, gG, cF, cG, gH, gI, gJ, gK, gL, cH, bg, gM, gN, nK, gO, bh int32
	var cI, nL, gP, cJ, gQ, gR, aD, gS, gT, h, cK, gU, l, V, bi, nM int32
	var cL, aE, gV, gW, gX, gY, bj, gZ, nN, nO, g0, g1, aF, cM, nP, g2 int32
	var nQ, g3, g4, nR, g5, bk, nS, cN, cO, bl, g6, g7, nT, bm, cP, bn int32
	var nU, g8, aG, g9, ha, nV, hb, hc, nW, hd, cQ, nX, nY, he, cR, hf int32
	var hg, aH, hh, nZ, n0, cS, cT, cU, n1, hi, n2, W, n3, hj, n4, n5 int32
	var n6, bo, cV, n7, n8, hk, hl, hm, hn, ho, bp, n9, cW, cX, oa, hp int32
	var hq, ob, hr, bq, oc, hs, ht, od, hu, hv, cY, hw, oe, of, og, oh int32
	var hx, oi, oj, ok, ol, hy, om, on, oo, op, hz, oq, or, os, f, br int32
	var J, ot, cZ, c0, ou, ov, ow, hA, X, u, hB, c1, ox, oy, oz, oA int32
	var oB, Y, bs, oC, p, oD, oE, oF, oG, oH, hC, hD, c2, oI, oJ, oK int32
	var c3, oL, oM, oN, c4, Z, bt, oO, c5, aI, hE, hF, hG, hH, bu, hI int32
	var oP, oQ, hJ, hK, aJ, c6, oR, hL, oS, hM, hN, oT, hO, bv, oU, c7 int32
	var c8, bw, hP, hQ, oV, bx, c9, by, oW, hR, aK, hS, hT, oX, hU, hV int32
	var oY, hW, da, oZ, o0, hX, db, hY, hZ, aL, h0, o1, o2, dc, dd, de int32
	var o3, h1, o4, aa, o5, h2, o6, o7, o8, bz, df, o9, pa, h3, h4, h5 int32
	var h6, h7, bA, pb, dg, dh, pc, h8, h9, pd, ia, bB, pe, ib, ic, pf int32
	var id, ie, di, ig, pg, ph, pi, ih, pj, pk, ii, pl, pm, pn, ij, y int32
	var K, ab, bC, ik, dj, dk, po, pp, pq, pr, ps, pt, il, im, in, pu int32
	var pv, i, pw, io, px, ip, iq, py, pz int32
	var bD, L, N, ac, pA, ir, pB, is, pC, aM, ad, it, pD, bE, pE, bF float64
	var pF, iu, bG, pG, bH, v, pH, O, bI, ae, q, dl, pI, iv, pJ, iw float64
	var ix, iy, pK, iz, z, pL, aN, af, pM, pN, pO, pP, iA, iB, ag, dm float64
	var pQ, iC, pR, iD, pS, iE, pT, iF, pU, dn, A, pV, aO, ah, pW, pX float64
	var pY, iG, do, pZ, iH, p0 float64
	n = 0
	lU = m.G0
	b = lU - 1712
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = n
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = base.I32_wrap_i64(d)
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(bD)
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(aP)
	if e != 7 {
		goto i
	}
	if j == 0 {
		goto i
	}
	if aS&-129 != 67 {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.I32_trunc_sat_f64_u(L)
	ew = 2147483647
	if uint32(r) < uint32(ew) {
		goto aJ
	}
	P = ew
aK:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(c+r)))
	if aS != 67 {
		goto aL
	}
	ex = 1
	ey = bR << (uint(ex) % 32)
	if ex <= ey {
		goto aM
	}
	F = 374761393
k:
	eS = (int32(uint32(F)>>15) ^ F) * -2048144777
	eT = (int32(uint32(eS)>>13) ^ eS) * -1028477379
	k = int32(uint32(eT)>>16) ^ eT
	s = c + j
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	switch eU {
	case 0:
		goto aN
	case 1:
		goto e
	default:
	}
	fd = *(*int32)(unsafe.Add(a, _consts[42]))
	fe = eU * 24
	ff = fd + fe
	fg = c + ff
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(fg)+6)))
	if 11 < uint32(aZ) {
		goto aO
	}
	if aZ == 0 {
		goto e
	}
	mc = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	b9 = 0
	ca = c + mc + 8
aP:
	md = *(*int32)(unsafe.Add(a, uint32(ca)))
	if md == k {
		goto aQ
	}
	fh = b9 + 1
	if aZ == fh {
		goto e
	}
	b9 = fh
	ca = ca + 12
	goto aP
b:
	m.G0 = b + 1712
	return
i:
	if e == 9 {
		goto aR
	}
	if e != 33 {
		goto aS
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aS != 7 {
		ak = d
		bF = bE
		goto G
	}
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		ak = d
		bF = bE
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	dC = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dC
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dD
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jc
	Fn1765(m, b+1664, b+1104, b+1088)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	pE = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	ak = jd
	bF = pE
G:
	f9 = base.I32_wrap_i64(ak)
	if f9 != 5 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bF
H:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dF
	ji = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dE
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jl
	Fn1766(m, l0, b+1056, b+1040, b+1024)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto b
aJ:
	P = r
	goto aK
aL:
	bX = P + bR
	if bR < 4 {
		aV = P
		bY = 374761393
		goto aU
	}
	aU = P
	eO = 374761393
aV:
	eP = aU + 4
	lV = *(*int32)(unsafe.Add(a, uint32(c+4+aU)))
	eQ = base.I32_rotl(lV*-1028477379+eO, int32(17)) * 668265263
	if aU+8 <= bX {
		aU = eP
		eO = eQ
		goto aV
	}
	aV = eP
	bY = eQ
aU:
	if bX == aV {
		F = bY
		goto k
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c+aV)+4))
	eR = -1
	F = base.I32_rotl(lW&int32(int64(eR<<(uint((bX-aV)<<3)%32))^int64(eR))*-1028477379+bY, int32(17)) * 668265263
	goto k
aM:
	ez = ey + P
	eA = 0
	eB = eA
	bS = eA
	bT = 374761393
	ao = P + 2
aW:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao+2))))
	eD = int32(int64(eC&255<<(uint(bS)%32)) | int64(eB))
	eE = bS + 8
	if eE != 32 {
		bU = eD
		aT = eE
		ap = bT
		goto aX
	}
	eF = 0
	bU = eF
	aT = eF
	ap = base.I32_rotl(eD*-1028477379+bT, int32(17)) * 668265263
aX:
	eG = int32(uint32(eC) >> 8)
	if eG == 0 {
		bV = bU
		bW = aT
		goto aY
	}
	eH = int32(int64(eG<<(uint(aT)%32)) | int64(bU))
	eI = aT + 8
	if eI == 32 {
		goto aZ
	}
	bV = eH
	bW = eI
aY:
	if ez <= ao {
		goto a0
	}
	eL = bV
	eM = bW
	eN = ap
a1:
	eB = eL
	bS = eM
	bT = eN
	ao = ao + 2
	goto aW
a0:
	if bW == 0 {
		F = ap
		goto k
	}
	F = base.I32_rotl(bV*-1028477379+ap, int32(17)) * 668265263
	goto k
aZ:
	eJ = base.I32_rotl(eH*-1028477379+ap, int32(17)) * 668265263
	eK = 0
	if ao < ez {
		eL = eK
		eM = eK
		eN = eJ
		goto a1
	}
	F = eJ
	goto k
e:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if fw != 7 {
		goto a2
	}
	mp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if mp != 0 {
		goto i
	}
	du = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
	goto b
v:
	iO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iP
	G = cc + -1
	pA = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	a1 = c + base.I32_trunc_sat_f64_u(pA)
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+6)))
	if fo != 0 {
		goto a3
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fq = G * 20
	cd = c + fp + fq
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(cd+16))))
	if mh&1 == 0 {
		goto a4
	}
	fr = fp
	fs = fq + 8
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 6
	ft = *(*int32)(unsafe.Add(a, uint32(c+fs+fr)))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(ft)
	if ft != 0 {
		goto a6
	}
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto b
I:
	if cb == 0 {
		goto e
	}
	cc = cb
	goto v
J:
	if base.F64_lt(ac, float64(0)) != 0 {
		goto a7
	}
	fm = 2147483647
a8:
	if base.F64_ne(ac, ac) != 0 {
		goto a9
	}
	fn = fm
ba:
	cb = fn
	goto I
aN:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if eV&8 != 0 {
		goto bb
	}
	eW = bZ * 20
	if eW < 1 {
		goto e
	}
	ar = aq
bc:
	b0 = c + ar
	lX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if lX != k {
		goto bd
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	if eX == r {
		au = ar
		goto p
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(b0+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eX)
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dp
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iJ
	lY = Fn3787(m, b+1392, b+1376)
	a = m.M
	if lY != 0 {
		au = ar
		goto p
	}
bd:
	eY = ar + 20
	if eY < eW+aq {
		ar = eY
		goto bc
	}
	goto e
p:
	if au == 0 {
		goto e
	}
	mb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ac = base.F64_add(base.F64_div(base.F64_convert_i32_s(au-mb), float64(20)), float64(1))
	if base.F64_gt(ac, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(ac, float64(2.147483648e+09)) == 0 {
		goto J
	}
	cb = base.I32_trunc_sat_f64_s(ac)
	goto I
bb:
	if eV&32 == 0 {
		goto be
	}
	b1 = c + aq
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+19)))
	aW = b2 & 31
	eZ = int32(1) << (uint(b2) % 32)
	if eZ < 16 {
		aX = 0
		goto K
	}
	if 15 < uint32(aW) {
		goto bf
	}
	N = base.F64_convert_i32_u(int32(5) << (uint(aW) % 32))
bg:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aX = base.I32_trunc_sat_f64_s(N)
K:
	b3 = int32(int64(b1) + int64(int32(20)<<(uint(b2)%32)))
	if aX == 0 {
		goto bh
	}
	base.MemoryFill(m, b3, int32(0), aX)
bh:
	if bZ < 1 {
		goto bi
	}
	aY = 0
bj:
	lZ = *(*int32)(unsafe.Add(a, uint32(b1+aY*20)))
	e2 = lZ
bk:
	as = e2 & int32(int64(int32(2)<<(uint(aW)%32))+int64(int32(-1)))
	if eZ < 32769 {
		goto bl
	}
	e3 = 2
	e4 = b3 + int32(uint32(as)>>(uint(e3)%32))*20 + as<<(uint(e3)%32)&12
	l3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if l3 != 0 {
		goto M
	}
	e5 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	b4 = e5
bm:
	if b4 != bZ {
		aY = b4
		goto bj
	}
bi:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	l6 = l5 & 223
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(l6)
be:
	e8 = c + aq
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+19)))
	e9 = int32(int64(e8) + int64(int32(20)<<(uint(b5)%32)))
	fa = k
bn:
	at = fa & int32(int64(int32(2)<<(uint(b5)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b5)%32) < 32769 {
		goto bo
	}
	fb = 2
	l7 = *(*int32)(unsafe.Add(a, uint32(e9+int32(uint32(at)>>(uint(fb)%32))*20+at<<(uint(fb)%32)&12)))
	b6 = l7
bp:
	if b6 == 0 {
		goto e
	}
	b7 = aq + -20 + b6*20
	b8 = c + b7
	l9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if l9 != k {
		goto bq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if fc == r {
		au = b7
		goto p
	}
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(b8)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fc)
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dq
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iL
	ma = Fn3787(m, b+1424, b+1408)
	a = m.M
	if ma != 0 {
		au = b7
		goto p
	}
bq:
	fa = at + 1
	goto bn
L:
	if base.F64_lt(N, float64(0)) != 0 {
		goto br
	}
	e0 = 2147483647
bs:
	if base.F64_ne(N, N) != 0 {
		goto bt
	}
	e1 = e0
bu:
	aX = e1
	goto K
bf:
	N = base.F64_convert_i32_s(int32(10) << (uint(aW) % 32))
	goto bg
br:
	e0 = -2147483648
	goto bs
bt:
	e1 = 0
	goto bu
bv:
	e7 = aY + 1
	*(*uint16)(unsafe.Add(a, uint32(e6))) = uint16(e7)
	b4 = e7
	goto bm
M:
	e2 = as + 1
	goto bk
bl:
	e6 = b3 + as>>3*20 + as<<1&14
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(e6))))
	if l4 == 0 {
		goto bv
	}
	goto M
bo:
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(e9+at>>3*20+at<<1&14))))
	b6 = l8
	goto bp
N:
	mf = *(*int32)(unsafe.Add(a, uint32(c+fj+fe)+8))
	fk = c + mf + a0*12
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if fl == r {
		cc = a0
		goto v
	}
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(fk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fl)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dr
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iN
	mg = Fn3787(m, b+1360, b+1344)
	a = m.M
	if mg == 0 {
		goto e
	}
	cc = a0
	goto v
aQ:
	a0 = b9 + 1
	fj = fd
	goto N
aO:
	fi = Fn2050(m, ff, aZ, k)
	a = m.M
	if fi == 0 {
		goto e
	}
	me = *(*int32)(unsafe.Add(a, _consts[42]))
	a0 = fi
	fj = me
	goto N
a7:
	fm = -2147483648
	goto a8
a9:
	fn = 0
	goto ba
bw:
	mo = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fu = c + mo
	fv = G << 3
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(fu+G+fv&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iW
	pB = *(*float64)(unsafe.Add(a, uint32(fu+fv+G&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = pB
	goto b
a4:
	ir = *(*float64)(unsafe.Add(a, uint32(cd)+8))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+17)))
	if ai != 58 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ai
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dt
	Fn3784(m, b+1696, b+1296)
	a = m.M
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iV
	goto b
a3:
	mi = 0
	mj = *(*int32)(unsafe.Add(a, _consts[42]))
	mk = *(*int32)(unsafe.Add(a, uint32(c+mj+fo*24)+8))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(c+mk+G*12+16))))
	if ml&1 == mi {
		goto bw
	}
	mm = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fr = mm
	fs = G<<3 + G&-8 + 8
	goto a5
a6:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iT
	Fn2475(m, l0, b+1328, b+1312)
	a = m.M
	mn = m.ExcPending
	if mn == 0 {
		goto b
	}
a:
	return
bx:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(l0))) = ir
	goto b
a2:
	if k == 212292208 {
		goto i
	}
	if fw != 0 {
		goto i
	}
	ce = Fn1830(m)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 7
	is = base.F64_convert_i32_u(ce)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = is
	if ce == 0 {
		goto f
	}
	av = c + ce
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(av)+6)))
	switch fx {
	case 0:
		goto by
	case 1:
		goto f
	default:
	}
	fR = *(*int32)(unsafe.Add(a, _consts[42]))
	fS = fx * 24
	fT = fR + fS
	fU = c + fT
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(fU)+6)))
	if 11 < uint32(a7) {
		goto bz
	}
	if a7 == 0 {
		goto f
	}
	mH = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	co = 0
	cp = c + mH + 8
bA:
	mI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if mI == k {
		goto bB
	}
	fV = co + 1
	if a7 != fV {
		co = fV
		cp = cp + 12
		goto bA
	}
f:
	mY = Fn1830(m)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+mY)+5)))
	m1 = Fn1830(m)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	if m0 == 0 {
		goto bC
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c+m1)+8))
	if m3 != 0 {
		goto i
	}
bC:
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	*(*int64)(unsafe.Add(a, uint32(l0))) = dB
	goto b
w:
	H = cr + -1
	mM = Fn1830(m)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	a9 = c + mM
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+6)))
	if f2 != 0 {
		goto bD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ct = H * 20
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(c+cs+ct+16))))
	if mO&1 == 0 {
		goto bE
	}
	f3 = cs
	f4 = ct + 8
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 6
	f5 = *(*int32)(unsafe.Add(a, uint32(c+f4+f3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(f5)
	if f5 != 0 {
		goto bG
	}
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto b
O:
	if cq == 0 {
		goto f
	}
	cr = cq
	goto w
P:
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bH
	}
	f0 = 2147483647
bI:
	if base.F64_ne(ad, ad) != 0 {
		goto bJ
	}
	f1 = f0
bK:
	cq = f1
	goto O
by:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = is
	a2 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if fy&8 != 0 {
		goto bL
	}
	mr = *(*int32)(unsafe.Add(a, uint32(av)))
	fz = mr * 20
	if fz < 1 {
		goto f
	}
	aw = a2
bM:
	cf = c + aw
	ms = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ms != k {
		goto bN
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	if fA == r {
		az = aw
		goto q
	}
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(cf+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fA)
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dv
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iY
	mt = Fn3787(m, b+1232, b+1216)
	a = m.M
	if mt != 0 {
		az = aw
		goto q
	}
bN:
	fB = aw + 20
	if fB < fz+a2 {
		aw = fB
		goto bM
	}
	goto f
q:
	if az == 0 {
		goto f
	}
	mG = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ad = base.F64_add(base.F64_div(base.F64_convert_i32_s(az-mG), float64(20)), float64(1))
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto P
	}
	cq = base.I32_trunc_sat_f64_s(ad)
	goto O
bL:
	if fy&32 == 0 {
		goto bO
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i0
	fC = b + 1696
	mu = 0
	fD = *(*int32)(unsafe.Add(a, _consts[0]))
	pC = *(*float64)(unsafe.Add(a, uint32(b+1280)))
	a3 = fD + base.I32_trunc_sat_f64_u(pC)
	mv = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cg = fD + mv
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+19)))
	a4 = ch & 31
	fE = *(*int32)(unsafe.Add(a, uint32(a3)))
	fF = int32(1) << (uint(ch) % 32)
	if fF < 16 {
		a5 = mu
		goto Q
	}
	if 15 < uint32(a4) {
		goto bP
	}
	aM = base.F64_convert_i32_u(int32(5) << (uint(a4) % 32))
bQ:
	if base.F64_gt(aM, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(aM, float64(2.147483648e+09)) == 0 {
		goto R
	}
	a5 = base.I32_trunc_sat_f64_s(aM)
Q:
	ci = int32(int64(cg) + int64(int32(20)<<(uint(ch)%32)))
	if a5 == 0 {
		goto bR
	}
	base.MemoryFill(m, ci, int32(0), a5)
bR:
	if fE < 1 {
		goto bS
	}
	a6 = 0
bT:
	mx = *(*int32)(unsafe.Add(a, uint32(cg+a6*20)))
	fG = mx
bU:
	ax = fG & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if fF < 32769 {
		goto bV
	}
	fH = 2
	fI = ci + int32(uint32(ax)>>(uint(fH)%32))*20 + ax<<(uint(fH)%32)&12
	my = *(*int32)(unsafe.Add(a, uint32(fI)))
	if my != 0 {
		goto S
	}
	fJ = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	cj = fJ
bW:
	if cj != fE {
		a6 = cj
		goto bT
	}
bS:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(fC))) = dw
	*(*int64)(unsafe.Add(a, uint32(fC)+8)) = dw
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	mB = mA & 223
	*(*uint8)(unsafe.Add(a, uint32(a3)+4)) = uint8(mB)
bO:
	fM = c + a2
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+19)))
	fN = int32(int64(fM) + int64(int32(20)<<(uint(ck)%32)))
	fO = k
bX:
	ay = fO & int32(int64(int32(2)<<(uint(ck)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ck)%32) < 32769 {
		goto bY
	}
	fP = 2
	mC = *(*int32)(unsafe.Add(a, uint32(fN+int32(uint32(ay)>>(uint(fP)%32))*20+ay<<(uint(fP)%32)&12)))
	cl = mC
bZ:
	if cl == 0 {
		goto f
	}
	cm = a2 + -20 + cl*20
	cn = c + cm
	mE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if mE != k {
		goto b0
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if fQ == r {
		az = cm
		goto q
	}
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dx
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i2
	mF = Fn3787(m, b+1264, b+1248)
	a = m.M
	if mF != 0 {
		az = cm
		goto q
	}
b0:
	fO = ay + 1
	goto bX
R:
	mw = Fn3683(m, aM)
	a = m.M
	a5 = mw
	goto Q
bP:
	aM = base.F64_convert_i32_s(int32(10) << (uint(a4) % 32))
	goto bQ
b1:
	fL = a6 + 1
	*(*uint16)(unsafe.Add(a, uint32(fK))) = uint16(fL)
	cj = fL
	goto bW
S:
	fG = ax + 1
	goto bU
bV:
	fK = ci + ax>>3*20 + ax<<1&14
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
	if mz == 0 {
		goto b1
	}
	goto S
bY:
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(fN+ay>>3*20+ay<<1&14))))
	cl = mD
	goto bZ
T:
	mK = *(*int32)(unsafe.Add(a, uint32(c+fX+fS)+8))
	fY = c + mK + a8*12
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ == r {
		cr = a8
		goto w
	}
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(fY+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fZ)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dy
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i4
	mL = Fn3787(m, b+1200, b+1184)
	a = m.M
	if mL == 0 {
		goto f
	}
	cr = a8
	goto w
bB:
	a8 = co + 1
	fX = fR
	goto T
bz:
	fW = Fn2050(m, fT, a7, k)
	a = m.M
	if fW == 0 {
		goto f
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[42]))
	a8 = fW
	fX = mJ
	goto T
bH:
	f0 = -2147483648
	goto bI
bJ:
	f1 = 0
	goto bK
b2:
	mX = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	f7 = c + mX
	f8 = H << 3
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(f7+H+f8&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jb
	pD = *(*float64)(unsafe.Add(a, uint32(f7+f8+H&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = pD
	goto b
bE:
	mV = m.G0
	g = mV - 48
	m.G0 = g
	mW = *(*int32)(unsafe.Add(a, _consts[0]))
	f6 = mW + (cs + ct)
	it = *(*float64)(unsafe.Add(a, uint32(f6)+8))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(f6)+17)))
	if aj != 58 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = it
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aj
	dA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dA
	*(*int64)(unsafe.Add(a, uint32(g))) = dA
	Fn3784(m, g+32, g)
	a = m.M
	i9 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
b4:
	m.G0 = g + 48
	goto b
bD:
	mP = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[42]))
	mR = *(*int32)(unsafe.Add(a, uint32(c+mQ+f2*24)+8))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(c+mR+H*12+16))))
	if mS&1 == mP {
		goto b2
	}
	mT = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	f3 = mT
	f4 = H<<3 + H&-8 + 8
	goto bF
bG:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i8
	Fn2475(m, l0, b+1168, b+1152)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	goto b
b3:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(l0))) = it
	goto b4
U:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lT
	goto b
x:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lR
	goto U
V:
	lM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lP
	Fn1679(m, b+1472, b+80, b+64)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto x
g:
	gt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gt == 5 {
		h = 0
		goto W
	}
	pK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = base.I32_trunc_sat_f64_u(pK)
	gu = 2147483647
	if uint32(cA) < uint32(gu) {
		goto b5
	}
	U = gu
b6:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	cB = *(*int32)(unsafe.Add(a, uint32(be+cA)))
	if gt != 67 {
		goto b7
	}
	gv = 1
	gw = cB << (uint(gv) % 32)
	if gv <= gw {
		goto b8
	}
	aD = 374761393
y:
	gS = (int32(uint32(aD)>>15) ^ aD) * -2048144777
	gT = (int32(uint32(gS)>>13) ^ gS) * -1028477379
	h = int32(uint32(gT)>>16) ^ gT
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = B
	kd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kg
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aR
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = B
	cK = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if base.I32_wrap_i64(B) != 7 {
		goto c
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	gU = base.I32_trunc_sat_f64_u(iz)
	if gU == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	z = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	V = l + gU
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(V)+6)))
	if bi != 0 {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = iz
	nM = *(*int32)(unsafe.Add(a, uint32(V)))
	cL = nM * 20
	aE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gV = cL + aE
	if base.I32_wrap_i64(w) != 5 {
		goto ca
	}
	if cL < 1 {
		goto c
	}
	gW = base.I32_trunc_sat_f64_u(z)
	gX = 2147483647
	if uint32(gW) < uint32(gX) {
		goto cb
	}
	gY = gX
cc:
	bj = aE
cd:
	gZ = l + bj
	nN = *(*int32)(unsafe.Add(a, uint32(gZ+4)))
	if nN != gY {
		goto ce
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+18))))
	if nO&255 == 5 {
		W = bj
		goto l
	}
ce:
	g0 = bj + 20
	if g0 < gV {
		bj = g0
		goto cd
	}
c:
	if cK != 7 {
		goto cf
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d7
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kq
	hw = base.I32_wrap_i64(d7)
	if hw == 7 {
		goto X
	}
	if hw != 33 {
		goto cg
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ks
	Fn1769(m, b+1680, b+592)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
Y:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kw
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bJ
	if base.I32_wrap_i64(bJ) != 0 {
		am = bJ
		goto Z
	}
	oj = Fn1830(m)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(oj)
	am = 7
Z:
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if am != 7 {
		goto aa
	}
	if base.I32_trunc_sat_f64_u(iB) != 0 {
		goto aa
	}
ch:
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eb
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
	goto b
ci:
	Fn3694(m, 42, 320)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aS != 7 {
		al = d
		bH = bG
		goto ac
	}
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		al = d
		bH = bG
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	dI = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dI
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dJ
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jt
	Fn1765(m, b+1664, b+976, b+960)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	pG = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	al = ju
	bH = pG
ac:
	gb = base.I32_wrap_i64(al)
	if gb != 5 {
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bH
ad:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jA
	if 11 < uint32(e+-80) {
		goto ck
	}
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jB&4294967167 == 67 {
		goto cl
	}
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dK
cm:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aQ
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jE
	if base.I32_wrap_i64(aQ) != 1 {
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aQ
	if aQ == 1 {
		O = v
		goto cn
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jG
	Fn1523(m, b+1696, b+96)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	pH = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	O = pH
cn:
	if base.F64_gt(O, float64(0)) == 0 {
		goto ae
	}
	if base.F64_le(O, float64(2.147483647e+09)) == 0 {
		goto ae
	}
	if base.F64_eq(O, base.F64_trunc(O)) != 0 {
		goto co
	}
ae:
	if base.F64_ne(base.F64_sub(O, base.F64_trunc(O)), float64(0)) != 0 {
		goto z
	}
co:
	bI = float64(0)
	nh = 0
	gc = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = gc + j
	ni = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(gc+(ni-bb)+-4)))
	if bc < nh {
		q = bI
		goto r
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if -1 < gd {
		cw = gd
		goto af
	}
	if 83 <= uint32(e) {
		goto cp
	}
	aA = 1
A:
	cu = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if -1 < cu {
		goto cq
	}
	if bc < bb {
		q = bI
		goto r
	}
	ae = base.F64_floor(base.F64_div(base.F64_convert_i32_s(bc-bb), base.F64_convert_i32_u(aA)))
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	cv = base.I32_trunc_sat_f64_s(ae)
cr:
	if cv < 0 {
		q = bI
		goto r
	}
	cw = cv
af:
	q = base.F64_convert_i32_u(cw)
r:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	gk = base.I32_trunc_sat_f64_s(q)
cs:
	if base.F64_ge(v, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(v, base.F64_convert_i32_s(gk)) == 0 {
		goto z
	}
	gl = e & 255
	switch gl + -67 {
	case 0:
		goto V
	case 1, 2, 3, 4:
		goto ct
	case 5:
		goto cu
	default:
	}
	if gl == 195 {
		goto V
	}
ct:
	jN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jQ
	Fn1759(m, b+1472, b+16, b)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto x
ai:
	pF = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	js = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	iu = pF
	B = js
	goto ab
cv:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jr
	Fn1927(m, b+1680, b+1008)
	a = m.M
	goto ai
B:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jp
	Fn1767(m, b+1680, b+992)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto ai
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bD
	goto B
aS:
	if e != 7 {
		goto cw
	}
	if j != 0 {
		iu = bD
		B = aP
		goto ab
	}
	Fn3694(m, 42, 320)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if d&4294967167 != 67 {
		goto C
	}
	m7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ga = m7 + j
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+20)))
	if m8&255 != 0 {
		goto C
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dG
	dH = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dH
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dG
	m9 = Fn3787(m, b+1136, b+1120)
	a = m.M
	if m9 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	na = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(na)
	goto b
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bF
	if f9&-129 == 67 {
		je = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = je
		jf = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jf
		goto H
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jh
	Fn1506(m, b+1680, b+1072)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto H
cw:
	if e == 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bD
	if uint32(e+-38) < 11 {
		goto B
	}
	switch e + -6 {
	case 0, 3:
		goto B
	default:
		goto cv
	}
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bH
	if gb&-129 == 67 {
		jv = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jv
		jw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jw
		goto ad
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jy
	Fn1506(m, b+1680, b+944)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	goto ad
ck:
	switch e + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto g
	case 5:
		goto cx
	default:
	}
	if e == 36 {
		goto D
	}
	if e == 195 {
		goto D
	}
	goto g
cl:
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jD
	Fn1992(m, b+1696, b+752)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto cm
z:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dN
	goto U
cp:
	if !(85 <= uint32(e)) {
		aA = 2
		goto A
	}
	if !(87 <= uint32(e)) {
		aA = 4
		goto A
	}
	if e == 90 {
		goto cy
	}
	ge = 8
cz:
	if e == 89 {
		goto cA
	}
	gf = ge
cB:
	aA = gf
	goto A
cy:
	ge = 4
	goto cz
cA:
	gf = 2
	goto cB
ag:
	if base.F64_lt(ae, float64(0)) != 0 {
		goto cC
	}
	gg = 2147483647
cD:
	if base.F64_ne(ae, ae) != 0 {
		goto cE
	}
	gh = gg
cF:
	cv = gh
	goto cr
cq:
	if cu*aA+bb <= bc {
		cw = cu
		goto af
	}
	q = bI
	goto r
cC:
	gg = -2147483648
	goto cD
cE:
	gh = 0
	goto cF
ah:
	if base.F64_lt(q, float64(0)) != 0 {
		goto cG
	}
	gi = 2147483647
cH:
	if base.F64_ne(q, q) != 0 {
		goto cI
	}
	gj = gi
cJ:
	gk = gj
	goto cs
cG:
	gi = -2147483648
	goto cH
cI:
	gj = 0
	goto cJ
cu:
	if base.F64_gt(v, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	Q = base.I32_trunc_sat_f64_u(v)
cK:
	if 2147483646 < uint32(Q) {
		goto ak
	}
	if base.F64_ne(v, base.F64_convert_i32_u(Q)) != 0 {
		goto ak
	}
	t = b + 1456
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = gn + j
	nj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if uint32(nj) <= uint32(Q) {
		goto cL
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(Q) < uint32(nk) {
		goto cM
	}
cL:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(t))) = dL
m:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jM
	goto x
aj:
	if base.F64_gt(v, float64(0)) != 0 {
		goto cN
	}
	gm = 0
cO:
	Q = gm
	goto cK
cN:
	gm = -1
	goto cO
ak:
	jH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jK
	Fn1759(m, b+1456, b+48, b+32)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto m
cM:
	nl = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	C = *(*int64)(unsafe.Add(a, uint32(gn+nl+Q<<3)))
	if C == 0 {
		dM = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = dM
		*(*int64)(unsafe.Add(a, uint32(t))) = dM
		goto m
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = C
		goto m
	}
	if C&4398046511104 != 0 {
		Fn3675(m, t, C)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto m
D:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iw = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 0
	gr = *(*int32)(unsafe.Add(a, _consts[0]))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+j)))
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j6
	cz = Fn1676(m, b+928)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if cz == -1 {
		goto cP
	}
	if cz < gs {
		goto cQ
	}
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dU
s:
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if base.I32_wrap_i64(d2) != 0 {
		goto cR
	}
	if base.I32_trunc_sat_f64_u(iy) == 0 {
		goto g
	}
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	*(*float64)(unsafe.Add(a, uint32(l0))) = iy
	goto b
cx:
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jS
	I = Fn1676(m, b+816)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if I == -1 {
		goto cS
	}
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	R = cy + j
	np = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(np) <= uint32(I) {
		goto g
	}
	nq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(nq) <= uint32(I) {
		goto g
	}
	nr = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jT = *(*int64)(unsafe.Add(a, uint32(cy+nr+I<<3)))
	if jT == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(j)
	dl = base.F64_convert_i32_s(I)
	if -1 < I {
		S = I
		goto cT
	}
	if base.F64_gt(dl, float64(0)) != 0 {
		goto cU
	}
	gp = 0
cV:
	S = gp
cT:
	if 2147483646 < uint32(S) {
		goto al
	}
	if base.F64_ne(dl, base.F64_convert_i32_u(S)) != 0 {
		goto al
	}
	ns = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(ns) <= uint32(S) {
		goto cW
	}
	nt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(S) < uint32(nt) {
		goto cX
	}
cW:
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dO
t:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jV
cY:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j0
	goto b
cS:
	nw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if nw != 195 {
		goto g
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j2
	T = b + 1696
	bd = b + 768
	nx = m.G0
	o = nx - 48
	m.G0 = o
	ny = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if ny == 195 {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
am:
	m.G0 = o + 48
	pJ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(pJ, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	nC = *(*int32)(unsafe.Add(a, _consts[0]))
	nD = *(*int32)(unsafe.Add(a, uint32(nC+j)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(nD)
	goto b
cU:
	gp = -1
	goto cV
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dl
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dQ
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dQ
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jY
	Fn1759(m, b+1504, b+800, b+784)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	goto cY
cX:
	nu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cy+nu+S<<3)))
	if D == 0 {
		dP = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dP
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dP
		goto t
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = D
		goto t
	}
	if D&4398046511104 != 0 {
		gq = b + 1696
		*(*int64)(unsafe.Add(a, uint32(gq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto t
cZ:
	nz = *(*int32)(unsafe.Add(a, _consts[0]))
	pI = *(*float64)(unsafe.Add(a, uint32(bd)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+base.I32_trunc_sat_f64_u(pI))))
	if nA != 6 {
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(T))) = 0
		goto am
	}
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = dR
	dS = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = dS
	j3 = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = j4
	*(*int64)(unsafe.Add(a, uint32(o))) = dS
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dR
	nB = Fn3787(m, o+16, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	if nB != 0 {
		goto c0
	}
	iv = float64(0)
c1:
	*(*float64)(unsafe.Add(a, uint32(T))) = iv
	goto am
c0:
	iv = float64(1)
	goto c1
cP:
	if base.I32_wrap_i64(dT) != 195 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dT
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iw
	nH = *(*int32)(unsafe.Add(a, uint32(gr+base.I32_trunc_sat_f64_u(iw))))
	if nH != 6 {
		goto E
	}
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dZ
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kc
	d0 = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dZ
	nI = Fn3787(m, b+848, b+832)
	a = m.M
	if nI == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(gs)
	goto s
cQ:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(j)
	ix = base.F64_convert_i32_s(cz)
	if e != 195 {
		goto c2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ix
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dV
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dW
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dW
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j8
	Fn1679(m, b+1680, b+880, b+864)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto s
c2:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ix
	dX = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dX
	dY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dY
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dY
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ka
	Fn1679(m, b+1680, b+912, b+896)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto s
E:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d1
	goto s
b5:
	U = cA
	goto b6
b7:
	cH = U + cB
	if cB < 4 {
		bh = U
		cI = 374761393
		goto c3
	}
	bg = U
	gM = 374761393
c4:
	gN = bg + 4
	nK = *(*int32)(unsafe.Add(a, uint32(be+4+bg)))
	gO = base.I32_rotl(nK*-1028477379+gM, int32(17)) * 668265263
	if bg+8 <= cH {
		bg = gN
		gM = gO
		goto c4
	}
	bh = gN
	cI = gO
c3:
	if cH == bh {
		cJ = cI
		goto c5
	}
	nL = *(*int32)(unsafe.Add(a, uint32(be+bh)+4))
	gP = -1
	cJ = base.I32_rotl(nL&int32(int64(gP<<(uint((cH-bh)<<3)%32))^int64(gP))*-1028477379+cI, int32(17)) * 668265263
c5:
	gQ = (int32(uint32(cJ)>>15) ^ cJ) * -2048144777
	gR = (int32(uint32(gQ)>>13) ^ gQ) * -1028477379
	h = int32(uint32(gR)>>16) ^ gR
	goto W
b8:
	gx = gw + U
	gy = 0
	gz = gy
	cC = gy
	aB = U + 2
	cD = 374761393
c6:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(be+aB+2))))
	gB = int32(int64(gA&255<<(uint(cC)%32)) | int64(gz))
	gC = cC + 8
	if gC != 32 {
		cE = gB
		bf = gC
		aC = cD
		goto c7
	}
	gD = 0
	cE = gD
	bf = gD
	aC = base.I32_rotl(gB*-1028477379+cD, int32(17)) * 668265263
c7:
	gE = int32(uint32(gA) >> 8)
	if gE == 0 {
		cF = cE
		cG = bf
		goto c8
	}
	gF = int32(int64(gE<<(uint(bf)%32)) | int64(cE))
	gG = bf + 8
	if gG == 32 {
		goto c9
	}
	cF = gF
	cG = gG
c8:
	if gx <= aB {
		goto da
	}
	gJ = cF
	gK = cG
	gL = aC
db:
	gz = gJ
	cC = gK
	aB = aB + 2
	cD = gL
	goto c6
da:
	if cG == 0 {
		aD = aC
		goto y
	}
	aD = base.I32_rotl(cF*-1028477379+aC, int32(17)) * 668265263
	goto y
c9:
	gH = base.I32_rotl(gF*-1028477379+aC, int32(17)) * 668265263
	gI = 0
	if aB < gx {
		gJ = gI
		gK = gI
		gL = gH
		goto db
	}
	aD = gH
	goto y
dc:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lL
	Fn1766(m, l0, b+144, b+128, b+112)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto b
h:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ly
	K = y + -1
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	pZ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bC = ab + base.I32_trunc_sat_f64_u(pZ)
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if ik != 0 {
		goto dd
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	dk = K * 20
	po = int32(*(*uint8)(unsafe.Add(a, uint32(ab+dj+dk+16))))
	if po&1 == 0 {
		goto de
	}
	il = dk + 8
	im = dj
df:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 6
	in = *(*int32)(unsafe.Add(a, uint32(ab+il+im)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(in)
	if in != 0 {
		goto dg
	}
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	goto b
dh:
	y = cV + 1
	goto h
an:
	if cY != 0 {
		y = cY
		goto h
	}
	goto c
ao:
	if base.F64_lt(af, float64(0)) != 0 {
		goto di
	}
	hu = 2147483647
dj:
	if base.F64_ne(af, af) != 0 {
		goto dk
	}
	hv = hu
dl:
	cY = hv
	goto an
b9:
	if base.I32_wrap_i64(w) != 5 {
		goto dm
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if hj == 0 {
		goto c
	}
	n4 = 0
	n5 = *(*int32)(unsafe.Add(a, _consts[42]))
	n6 = *(*int32)(unsafe.Add(a, uint32(l+n5+bi*24)+8))
	bo = n6 + l + 17
	cV = n4
dn:
	n7 = *(*int32)(unsafe.Add(a, uint32(bo+-5)))
	if n7 != base.I32_trunc_sat_f64_u(z) {
		goto do
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if n8&255 == 5 {
		goto dh
	}
do:
	hk = cV + 1
	if hj != hk {
		bo = bo + 12
		cV = hk
		goto dn
	}
	goto c
l:
	if W == 0 {
		goto c
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	af = base.F64_add(base.F64_div(base.F64_convert_i32_s(W-n3), float64(20)), float64(1))
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	cY = base.I32_trunc_sat_f64_s(af)
	goto an
ca:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if g1&8 != 0 {
		goto dp
	}
	if cL < 1 {
		goto c
	}
	aF = aE
dq:
	cM = l + aF
	nP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if nP != h {
		goto dr
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	if g2 == base.I32_trunc_sat_f64_u(z) {
		W = aF
		goto l
	}
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(cM+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(g2)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d3
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kj
	nQ = Fn3787(m, b+656, b+640)
	a = m.M
	if nQ != 0 {
		W = aF
		goto l
	}
dr:
	g3 = aF + 20
	if g3 < gV {
		aF = g3
		goto dq
	}
	goto c
cb:
	gY = gW
	goto cc
dp:
	if g1&32 == 0 {
		goto ds
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kl
	g4 = b + 1696
	nR = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[0]))
	pL = *(*float64)(unsafe.Add(a, uint32(b+704)))
	bk = g5 + base.I32_trunc_sat_f64_u(pL)
	nS = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cN = g5 + nS
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+19)))
	bl = cO & 31
	g6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	g7 = int32(1) << (uint(cO) % 32)
	if g7 < 16 {
		bm = nR
		goto ap
	}
	if 15 < uint32(bl) {
		goto dt
	}
	aN = base.F64_convert_i32_u(int32(5) << (uint(bl) % 32))
du:
	if base.F64_gt(aN, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(aN, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	bm = base.I32_trunc_sat_f64_s(aN)
ap:
	cP = int32(int64(cN) + int64(int32(20)<<(uint(cO)%32)))
	if bm == 0 {
		goto dv
	}
	base.MemoryFill(m, cP, int32(0), bm)
dv:
	if g6 < 1 {
		goto dw
	}
	bn = 0
dx:
	nU = *(*int32)(unsafe.Add(a, uint32(cN+bn*20)))
	g8 = nU
dy:
	aG = g8 & int32(int64(int32(2)<<(uint(bl)%32))+int64(int32(-1)))
	if g7 < 32769 {
		goto dz
	}
	g9 = 2
	ha = cP + int32(uint32(aG)>>(uint(g9)%32))*20 + aG<<(uint(g9)%32)&12
	nV = *(*int32)(unsafe.Add(a, uint32(ha)))
	if nV != 0 {
		goto ar
	}
	hb = bn + 1
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	cQ = hb
dA:
	if cQ != g6 {
		bn = cQ
		goto dx
	}
dw:
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(g4))) = d4
	*(*int64)(unsafe.Add(a, uint32(g4)+8)) = d4
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	nY = nX & 223
	*(*uint8)(unsafe.Add(a, uint32(bk)+4)) = uint8(nY)
ds:
	he = l + aE
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(he)+19)))
	hf = int32(int64(he) + int64(int32(20)<<(uint(cR)%32)))
	hg = h
dB:
	aH = hg & int32(int64(int32(2)<<(uint(cR)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cR)%32) < 32769 {
		goto dC
	}
	hh = 2
	nZ = *(*int32)(unsafe.Add(a, uint32(hf+int32(uint32(aH)>>(uint(hh)%32))*20+aH<<(uint(hh)%32)&12)))
	cS = nZ
dD:
	if cS == 0 {
		goto c
	}
	cT = aE + -20 + cS*20
	cU = l + cT
	n1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if n1 != h {
		goto dE
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if hi == base.I32_trunc_sat_f64_u(z) {
		W = cT
		goto l
	}
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(cU)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(hi)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d5
	km = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kn
	n2 = Fn3787(m, b+688, b+672)
	a = m.M
	if n2 != 0 {
		W = cT
		goto l
	}
dE:
	hg = aH + 1
	goto dB
aq:
	nT = Fn3683(m, aN)
	a = m.M
	bm = nT
	goto ap
dt:
	aN = base.F64_convert_i32_s(int32(10) << (uint(bl) % 32))
	goto du
dF:
	hd = bn + 1
	*(*uint16)(unsafe.Add(a, uint32(hc))) = uint16(hd)
	cQ = hd
	goto dA
ar:
	g8 = aG + 1
	goto dy
dz:
	hc = cP + aG>>3*20 + aG<<1&14
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(hc))))
	if nW == 0 {
		goto dF
	}
	goto ar
dC:
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(hf+aH>>3*20+aH<<1&14))))
	cS = n0
	goto dD
dm:
	if bi == 1 {
		goto c
	}
	hl = *(*int32)(unsafe.Add(a, _consts[42]))
	hm = bi * 24
	hn = hl + hm
	ho = l + hn
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ho)+6)))
	if 11 < uint32(bp) {
		goto dG
	}
	if bp == 0 {
		goto c
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ho)+8))
	cW = l + n9 + 8
	cX = 0
dH:
	oa = *(*int32)(unsafe.Add(a, uint32(cW)))
	if oa == h {
		goto dI
	}
	hp = cX + 1
	if bp != hp {
		cW = cW + 12
		cX = hp
		goto dH
	}
	goto c
as:
	oc = *(*int32)(unsafe.Add(a, uint32(l+hr+hm)+8))
	hs = l + oc + bq*12
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if ht == base.I32_trunc_sat_f64_u(z) {
		y = bq
		goto h
	}
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(hs+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ht)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d6
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kp
	od = Fn3787(m, b+736, b+720)
	a = m.M
	if od == 0 {
		goto c
	}
	y = bq
	goto h
dI:
	hr = hl
	bq = cX + 1
	goto as
dG:
	hq = Fn2050(m, hn, bp, h)
	a = m.M
	if hq == 0 {
		goto c
	}
	ob = *(*int32)(unsafe.Add(a, _consts[42]))
	hr = ob
	bq = hq
	goto as
di:
	hu = -2147483648
	goto dj
dk:
	hv = 0
	goto dl
aa:
	if h != 212292208 {
		goto at
	}
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ec
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kH
	ed = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ec
	os = Fn3787(m, b+560, b+544)
	a = m.M
	if os == 0 {
		goto at
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kJ
	goto b
cf:
	if B == 0 {
		goto dJ
	}
	if B != 7 {
		goto au
	}
	pN = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(pN) != 0 {
		goto au
	}
dJ:
	Fn1880(m, b+1616, cK)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
dK:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if ea == 0 {
		goto ch
	}
	am = ea
	goto Z
X:
	oh = *(*int32)(unsafe.Add(a, _consts[0]))
	pM = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hx = oh + base.I32_trunc_sat_f64_u(pM)
	kv = int64(*(*uint8)(unsafe.Add(a, uint32(hx)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kv
	oi = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(oi)
	goto Y
cg:
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ku
	Fn1767(m, b+1696, b+576)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if og == 7 {
		goto X
	}
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d8
	goto Y
au:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d9
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kx
	hy = base.I32_wrap_i64(d9)
	if hy == 7 {
		goto av
	}
	if hy != 33 {
		goto dL
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kz
	Fn1769(m, b+1680, b+624)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	pO = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bK = kA
	iA = pO
dM:
	if base.I32_wrap_i64(bK) == 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = iA
dN:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kF
	goto dK
aw:
	Fn1880(m, b+1696, cK)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto dN
av:
	op = *(*int32)(unsafe.Add(a, _consts[0]))
	pP = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hz = op + base.I32_trunc_sat_f64_u(pP)
	kD = int64(*(*uint8)(unsafe.Add(a, uint32(hz)+5)))
	oq = *(*int32)(unsafe.Add(a, uint32(hz)+8))
	bK = kD
	iA = base.F64_convert_i32_s(oq)
	goto dM
dL:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kC
	Fn1767(m, b+1696, b+608)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if oo != 7 {
		goto aw
	}
	goto av
at:
	if base.I32_wrap_i64(am) == 33 {
		goto dc
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = am
	ag = iB
dO:
	br = base.I32_wrap_i64(bL)
	if br == 7 {
		bO = bL
		dn = ag
		goto ax
	}
	if br == 36 {
		goto dP
	}
	if br != 72 {
		goto j
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kL
	J = Fn1676(m, b+448)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if J == -1 {
		goto dQ
	}
	cZ = base.I32_trunc_sat_f64_u(ag)
	c0 = f + cZ
	ou = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(ou) <= uint32(J) {
		goto j
	}
	ov = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if uint32(ov) <= uint32(J) {
		goto j
	}
	ow = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	kM = *(*int64)(unsafe.Add(a, uint32(f+ow+J<<3)))
	if kM == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(cZ)
	dm = base.F64_convert_i32_s(J)
	if -1 < J {
		X = J
		goto dR
	}
	if base.F64_gt(dm, float64(0)) != 0 {
		goto dS
	}
	hA = 0
dT:
	X = hA
dR:
	if 2147483646 < uint32(X) {
		goto ay
	}
	if base.F64_ne(dm, base.F64_convert_i32_u(X)) != 0 {
		goto ay
	}
	u = b + 1584
	hB = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = hB + cZ
	ox = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(ox) <= uint32(X) {
		goto dU
	}
	oy = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if uint32(X) < uint32(oy) {
		goto dV
	}
dU:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ee
	*(*int64)(unsafe.Add(a, uint32(u))) = ee
n:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kR
	goto b
dW:
	y = df + 1
	goto h
F:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	goto b
ax:
	c4 = base.I32_trunc_sat_f64_u(dn)
	if bO != 7 {
		goto dX
	}
	if c4 == 0 {
		goto F
	}
dX:
	if c4 == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	A = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	Z = f + c4
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+6)))
	if bt != 0 {
		goto dY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = dn
	oO = *(*int32)(unsafe.Add(a, uint32(Z)))
	c5 = oO * 20
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hE = c5 + aI
	if base.I32_wrap_i64(x) != 5 {
		goto dZ
	}
	if c5 < 1 {
		goto d
	}
	hF = base.I32_trunc_sat_f64_u(A)
	hG = 2147483647
	if uint32(hF) < uint32(hG) {
		goto d0
	}
	hH = hG
d1:
	bu = aI
d2:
	hI = f + bu
	oP = *(*int32)(unsafe.Add(a, uint32(hI+4)))
	if oP != hH {
		goto d3
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+18))))
	if oQ&255 == 5 {
		aa = bu
		goto o
	}
d3:
	hJ = bu + 20
	if hJ < hE {
		bu = hJ
		goto d2
	}
d:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eq
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lh
	ig = base.I32_wrap_i64(eq)
	if ig == 7 {
		goto az
	}
	if ig != 33 {
		goto d4
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lj
	Fn1769(m, b+1680, b+224)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
aA:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ln
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bP
	if base.I32_wrap_i64(bP) != 0 {
		bQ = bP
		goto d5
	}
	Fn1880(m, b+1696, br)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lp
	pX = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ii = base.I32_trunc_sat_f64_u(ag)
	if base.I32_trunc_sat_f64_u(pX) == ii {
		goto d6
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	bQ = lq
d5:
	if base.I32_wrap_i64(bQ) == 33 {
		goto d7
	}
	pY = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	es = bQ
	do = pY
	ij = base.I32_trunc_sat_f64_u(ag)
d8:
	if ij != base.I32_trunc_sat_f64_u(do) {
		bL = es
		ag = do
		goto dO
	}
	goto F
j:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k7
	Fn1767(m, b+1696, b+384)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bN
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = k8
	if bN == 0 {
		goto F
	}
	pU = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	bO = bN
	dn = pU
	goto ax
dP:
	iD = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	kW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1624)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	pS = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 0
	hC = base.I32_trunc_sat_f64_u(pS)
	hD = *(*int32)(unsafe.Add(a, uint32(f+hC)))
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	c2 = Fn1676(m, b+528)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if c2 == -1 {
		goto d9
	}
	if hD <= c2 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(hC)
	iE = base.F64_convert_i32_s(c2)
	if kW != 195 {
		goto ea
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 195
	c3 = b + 1648
eb:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(c3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k3
	Fn1679(m, b+1552, b+512, b+496)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if oM != 0 {
		goto aB
	}
	pT = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	iF = pT
ec:
	if base.I32_trunc_sat_f64_u(iF) == 0 {
		goto j
	}
aB:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k5
	goto b
dQ:
	oB = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if oB != 195 {
		goto j
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kT
	Y = b + 1696
	bs = b + 400
	oC = m.G0
	p = oC - 48
	m.G0 = p
	oD = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if oD == 195 {
		goto ed
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
aC:
	m.G0 = p + 48
	pR = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(pR, float64(0)) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	oH = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ag))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(oH)
	goto b
dS:
	hA = -1
	goto dT
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = dm
	eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eg
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eg
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kP
	Fn1759(m, b+1584, b+432, b+416)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto n
dV:
	oz = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	E = *(*int64)(unsafe.Add(a, uint32(hB+oz+X<<3)))
	if E == 0 {
		ef = 0
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = ef
		*(*int64)(unsafe.Add(a, uint32(u))) = ef
		goto n
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(u))) = E
		goto n
	}
	if E&4398046511104 != 0 {
		Fn3675(m, u, E)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto n
ed:
	oE = *(*int32)(unsafe.Add(a, _consts[0]))
	pQ = *(*float64)(unsafe.Add(a, uint32(bs)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE+base.I32_trunc_sat_f64_u(pQ))))
	if oF != 6 {
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(Y))) = 0
		goto aC
	}
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = eh
	ei = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ei
	kU = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kV
	*(*int64)(unsafe.Add(a, uint32(p))) = ei
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eh
	oG = Fn3787(m, p+16, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	if oG != 0 {
		goto ee
	}
	iC = float64(0)
ef:
	*(*float64)(unsafe.Add(a, uint32(Y))) = iC
	goto aC
ee:
	iC = float64(1)
	goto ef
ea:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 67
	c3 = b + 1632
	goto eb
u:
	el = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = el
	iF = float64(0)
	goto ec
d9:
	if base.I32_wrap_i64(bM) != 195 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iD
	oJ = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(iD))))
	if oJ != 6 {
		goto u
	}
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ej
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kZ
	ek = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ej
	oK = Fn3787(m, b+480, b+464)
	a = m.M
	if oK == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_s(hD)
	goto aB
aD:
	if di != 0 {
		y = di
		goto h
	}
	goto d
aE:
	if base.F64_lt(ah, float64(0)) != 0 {
		goto eg
	}
	id = 2147483647
eh:
	if base.F64_ne(ah, ah) != 0 {
		goto ei
	}
	ie = id
ej:
	di = ie
	goto aD
dY:
	if base.I32_wrap_i64(x) != 5 {
		goto ek
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if h2 == 0 {
		goto d
	}
	o6 = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[42]))
	o8 = *(*int32)(unsafe.Add(a, uint32(f+o7+bt*24)+8))
	bz = f + 17 + o8
	df = o6
el:
	o9 = *(*int32)(unsafe.Add(a, uint32(bz+-5)))
	if o9 != base.I32_trunc_sat_f64_u(A) {
		goto em
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if pa&255 == 5 {
		goto dW
	}
em:
	h3 = df + 1
	if h2 != h3 {
		bz = bz + 12
		df = h3
		goto el
	}
	goto d
o:
	if aa == 0 {
		goto d
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ah = base.F64_add(base.F64_div(base.F64_convert_i32_s(aa-o5), float64(20)), float64(1))
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto aE
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto aE
	}
	di = base.I32_trunc_sat_f64_s(ah)
	goto aD
dZ:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if hK&8 != 0 {
		goto en
	}
	if c5 < 1 {
		goto d
	}
	aJ = aI
eo:
	c6 = f + aJ
	oR = *(*int32)(unsafe.Add(a, uint32(c6)))
	if oR != h {
		goto ep
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	if hL == base.I32_trunc_sat_f64_u(A) {
		aa = aJ
		goto o
	}
	em = int64(*(*uint8)(unsafe.Add(a, uint32(c6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(hL)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = em
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = la
	oS = Fn3787(m, b+288, b+272)
	a = m.M
	if oS != 0 {
		aa = aJ
		goto o
	}
ep:
	hM = aJ + 20
	if hM < hE {
		aJ = hM
		goto eo
	}
	goto d
d0:
	hH = hF
	goto d1
en:
	if hK&32 == 0 {
		goto eq
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lc
	hN = b + 1696
	oT = 0
	hO = *(*int32)(unsafe.Add(a, _consts[0]))
	pV = *(*float64)(unsafe.Add(a, uint32(b+336)))
	bv = hO + base.I32_trunc_sat_f64_u(pV)
	oU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c7 = hO + oU
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+19)))
	bw = c8 & 31
	hP = *(*int32)(unsafe.Add(a, uint32(bv)))
	hQ = int32(1) << (uint(c8) % 32)
	if hQ < 16 {
		bx = oT
		goto aF
	}
	if 15 < uint32(bw) {
		goto er
	}
	aO = base.F64_convert_i32_u(int32(5) << (uint(bw) % 32))
es:
	if base.F64_gt(aO, float64(-2.147483649e+09)) == 0 {
		goto aG
	}
	if base.F64_lt(aO, float64(2.147483648e+09)) == 0 {
		goto aG
	}
	bx = base.I32_trunc_sat_f64_s(aO)
aF:
	c9 = int32(int64(c7) + int64(int32(20)<<(uint(c8)%32)))
	if bx == 0 {
		goto et
	}
	base.MemoryFill(m, c9, int32(0), bx)
et:
	if hP < 1 {
		goto eu
	}
	by = 0
ev:
	oW = *(*int32)(unsafe.Add(a, uint32(c7+by*20)))
	hR = oW
ew:
	aK = hR & int32(int64(int32(2)<<(uint(bw)%32))+int64(int32(-1)))
	if hQ < 32769 {
		goto ex
	}
	hS = 2
	hT = c9 + int32(uint32(aK)>>(uint(hS)%32))*20 + aK<<(uint(hS)%32)&12
	oX = *(*int32)(unsafe.Add(a, uint32(hT)))
	if oX != 0 {
		goto aH
	}
	hU = by + 1
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	da = hU
ey:
	if da != hP {
		by = da
		goto ev
	}
eu:
	en = 0
	*(*int64)(unsafe.Add(a, uint32(hN))) = en
	*(*int64)(unsafe.Add(a, uint32(hN)+8)) = en
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	o0 = oZ & 223
	*(*uint8)(unsafe.Add(a, uint32(bv)+4)) = uint8(o0)
eq:
	hX = f + aI
	db = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+19)))
	hY = int32(int64(hX) + int64(int32(20)<<(uint(db)%32)))
	hZ = h
ez:
	aL = hZ & int32(int64(int32(2)<<(uint(db)%32))+int64(int32(-1)))
	if int32(1)<<(uint(db)%32) < 32769 {
		goto eA
	}
	h0 = 2
	o1 = *(*int32)(unsafe.Add(a, uint32(hY+int32(uint32(aL)>>(uint(h0)%32))*20+aL<<(uint(h0)%32)&12)))
	dc = o1
eB:
	if dc == 0 {
		goto d
	}
	dd = aI + -20 + dc*20
	de = f + dd
	o3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if o3 != h {
		goto eC
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if h1 == base.I32_trunc_sat_f64_u(A) {
		aa = dd
		goto o
	}
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(de)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(h1)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eo
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = le
	o4 = Fn3787(m, b+320, b+304)
	a = m.M
	if o4 != 0 {
		aa = dd
		goto o
	}
eC:
	hZ = aL + 1
	goto ez
aG:
	oV = Fn3683(m, aO)
	a = m.M
	bx = oV
	goto aF
er:
	aO = base.F64_convert_i32_s(int32(10) << (uint(bw) % 32))
	goto es
eD:
	hW = by + 1
	*(*uint16)(unsafe.Add(a, uint32(hV))) = uint16(hW)
	da = hW
	goto ey
aH:
	hR = aK + 1
	goto ew
ex:
	hV = c9 + aK>>3*20 + aK<<1&14
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
	if oY == 0 {
		goto eD
	}
	goto aH
eA:
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(hY+aL>>3*20+aL<<1&14))))
	dc = o2
	goto eB
ek:
	if bt == 1 {
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[42]))
	h5 = bt * 24
	h6 = h4 + h5
	h7 = f + h6
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(h7)+6)))
	if 11 < uint32(bA) {
		goto eE
	}
	if bA == 0 {
		goto d
	}
	pb = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	dg = f + pb + 8
	dh = 0
eF:
	pc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if pc == h {
		goto eG
	}
	h8 = dh + 1
	if bA != h8 {
		dg = dg + 12
		dh = h8
		goto eF
	}
	goto d
aI:
	pe = *(*int32)(unsafe.Add(a, uint32(f+ia+h5)+8))
	ib = f + pe + bB*12
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	if ic == base.I32_trunc_sat_f64_u(A) {
		y = bB
		goto h
	}
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(ib+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ic)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ep
	lf = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lg
	pf = Fn3787(m, b+368, b+352)
	a = m.M
	if pf == 0 {
		goto d
	}
	y = bB
	goto h
eG:
	ia = h4
	bB = dh + 1
	goto aI
eE:
	h9 = Fn2050(m, h6, bA, h)
	a = m.M
	if h9 == 0 {
		goto d
	}
	pd = *(*int32)(unsafe.Add(a, _consts[42]))
	ia = pd
	bB = h9
	goto aI
eg:
	id = -2147483648
	goto eh
ei:
	ie = 0
	goto ej
az:
	pW = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ih = f + base.I32_trunc_sat_f64_u(pW)
	lm = int64(*(*uint8)(unsafe.Add(a, uint32(ih)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lm
	pj = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(pj)
	goto aA
d4:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ll
	Fn1767(m, b+1696, b+208)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if pi == 7 {
		goto az
	}
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = er
	goto aA
d6:
	pm = Fn1830(m)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 7
	iG = base.F64_convert_i32_u(pm)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = iG
	es = 7
	do = iG
	ij = ii
	goto d8
d7:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lw
	Fn1766(m, l0, b+192, b+176, b+160)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	goto b
eH:
	px = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ip = ab + px
	iq = K << 3
	lF = int64(*(*uint8)(unsafe.Add(a, uint32(ip+K+iq&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lF
	p0 = *(*float64)(unsafe.Add(a, uint32(ip+iq+K&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = p0
	goto b
de:
	pv = m.G0
	i = pv - 48
	m.G0 = i
	pw = *(*int32)(unsafe.Add(a, _consts[0]))
	io = pw + (dj + dk)
	iH = *(*float64)(unsafe.Add(a, uint32(io)+8))
	an = int64(*(*uint8)(unsafe.Add(a, uint32(io)+17)))
	if an != 58 {
		goto eI
	}
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = an
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = iH
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = an
	ev = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ev
	*(*int64)(unsafe.Add(a, uint32(i))) = ev
	Fn3784(m, i+32, i)
	a = m.M
	lD = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lE
eJ:
	m.G0 = i + 48
	goto b
dd:
	pp = 0
	pq = *(*int32)(unsafe.Add(a, _consts[42]))
	pr = *(*int32)(unsafe.Add(a, uint32(ab+pq+ik*24)+8))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(ab+pr+K*12+16))))
	if ps&1 == pp {
		goto eH
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	il = K<<3 + K&-8 + 8
	im = pt
	goto df
dg:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lC
	Fn2475(m, l0, b+256, b+240)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto b
eI:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*float64)(unsafe.Add(a, uint32(l0))) = iH
	goto eJ
}
func Fn1764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, e, di, iZ, i0, dj, i1, i2, dk, i3, i4, i5, i6, i7, i8, bB int64
	var i9, ja, jb, jc, dl, dm, jd, je, X, jf, jg, jh, ji, dn, do, jj int64
	var jk, jl, jm, jn, jo, jp, jq, bC, jr, dp, dq, js, jt, Y, ju, jv int64
	var jw, jx, aF, jy, jz, jA, bD, jB, jC, jD, jE, jF, jG, jH, dr, ds int64
	var jI, jJ, jK, jL, p, jM, jN, dt, jO, jP, I, bE, du, dv, jQ, jR int64
	var Z, jS, jT, jU, jV, jW, jX, bF, jY, dw, dx, dy, jZ, j0, dz, j1 int64
	var j2, dA, dB, aG, bG, y, dC, j3, j4, dD, dE, dF, dG, j5, j6, j7 int64
	var j8, j9, k, ka, kb, dH, kc, kd, ke, kf, dI, dJ, kg, kh, dK, ki int64
	var kj, kk, dL, dM, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, dN, kv int64
	var kw, dO, kx, ky, kz, kA, aH, kB, kC, dP, dQ, kD, kE, dR, dS, dT int64
	var dU, kF, kG, kH, kI, dV, f, dW, kJ, kK, kL, kM, dX, dY, kN, kO int64
	var dZ, kP, kQ, d0, kR, kS, kT, kU, kV, d1, kW, kX, kY, d2, kZ, k0 int64
	var k1, k2, k3, k4, k5, bH, k6, k7, k8, k9, la, d3, d4, lb, lc, aI int64
	var ld, le, lf, lg, lh, li, lj, lk, d5, ll, lm, ln, lo, lp, lq, lr int64
	var bI, aa, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, d6 int64
	var d7, d8, d9, lF, lG, lH, lI, ea, eb, lJ, lK, ec, lL, lM, ed, lN int64
	var lO, lP, lQ, lR, ee, lS, lT, bJ, lU, lV, lW, lX, lY, lZ, l4, l5 int64
	var l6, l7, l8, l9, bK, ma, bL, mb, mc, ef, md, me, mf, mg, mh, mi int64
	var mj, mk, eg, ml, mm, eh, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw int64
	var bM, mx, my, mz, mA int64
	var mB, b, aJ, r, w, J, ei, K, g, bN, ej, ek, el, em, en, bO int32
	var bP, ab, eo, ep, eq, er, bQ, aK, ac, es, et, eu, bR, bS, ev, ew int32
	var ex, ey, ez, bT, aL, eA, eB, mC, eC, aM, bU, mD, eD, C, eE, eF int32
	var ad, D, eG, bV, ae, eH, eI, af, bW, mE, eJ, mF, eK, bX, bY, aN int32
	var eL, eM, eN, aO, bZ, aP, mG, eO, ag, eP, eQ, mH, eR, eS, mI, eT int32
	var b0, mJ, mK, eU, b1, eV, eW, ah, eX, mL, mM, b2, b3, b4, mN, eY int32
	var mO, ai, mP, eZ, e0, e1, e2, aQ, mQ, b5, b6, mR, e3, e4, mS, aR int32
	var e5, mT, e6, e7, mU, e8, e9, b7, b8, mV, fa, b9, fb, mW, fc, aj int32
	var mX, s, fd, fe, mY, ff, fg, fh, mZ, fi, fj, m0, fk, fl, m1, m2 int32
	var m3, fm, m4, m5, ca, m6, m7, m8, cb, m9, na, fn, nb, nc, nd, ne int32
	var fo, nf, ng, nh, fp, ni, nj, nk, nl, fq, nm, nn, no, fr, fs, ft int32
	var np, cc, nq, fu, nr, aS, fv, cd, ns, nt, nu, nv, nw, nx, fw, ce int32
	var fx, fy, fz, t, cf, cg, fA, L, aT, fB, fC, fD, fE, fF, ch, ak int32
	var ci, fG, fH, fI, fJ, cj, aU, al, fK, fL, fM, ck, cl, fN, fO, fP int32
	var fQ, fR, ny, nz, cm, aV, fS, fT, nA, fU, aW, cn, nB, fV, E, fW int32
	var fX, am, aX, nC, nD, l, d, z, u, nE, F, aY, nF, co, an, fY int32
	var fZ, f0, f1, aZ, f2, nG, nH, f3, f4, ao, cp, nI, f5, nJ, f6, f7 int32
	var nK, f8, a0, nL, cq, cr, a1, f9, ga, nM, a2, cs, a3, nN, gb, ap int32
	var gc, gd, nO, ge, gf, nP, gg, ct, nQ, nR, gh, cu, gi, gj, aq, gk int32
	var nS, nT, cv, cw, cx, nU, gl, nV, N, nW, gm, gn, gp, nX, nY, a4 int32
	var gq, nZ, n0, gr, gs, gt, gu, gv, gw, a5, n1, cy, cz, n2, gx, gy int32
	var n3, gz, gA, n4, gB, gC, gD, n5, q, n6, n7, cA, n8, n9, oa, ob int32
	var cB, oc, od, oe, gE, of, og, oh, oi, oj, gF, n, gG, gH, gI, gJ int32
	var gK, ok, a6, gL, ol, gM, om, on, gN, oo, cC, gO, gP, op, oq, gQ int32
	var or, gR, gS, os, ot, ou, gT, gU, ov, cD, ow, ox, oy, cE, oz, oA int32
	var gV, oB, oC, oD, gW, gX, h, c, A, O, a7, oE, cF, ar, gY, gZ int32
	var g0, g1, a8, g2, oF, oG, g3, g4, as, cG, oH, g5, oI, g6, g7, oJ int32
	var g8, a9, oK, cH, cI, ba, g9, ha, oL, bb, cJ, bc, oM, hb, at, hc int32
	var hd, oN, he, hf, oO, hg, cK, oP, oQ, hh, cL, hi, hj, au, hk, oR int32
	var oS, cM, cN, cO, oT, hl, oU, P, oV, hm, oW, oX, oY, bd, cP, oZ int32
	var o0, hn, ho, hp, hq, hr, be, o1, cQ, cR, o2, hs, ht, o3, hu, bf int32
	var o4, hv, hw, o5, hx, hy, cS, hz, o6, o7, o8, hA, o9, hB, pa, pb int32
	var pc, hC, pd, pe, hD, cT, hE, pf, bg, pg, hF, bh, hG, hH, ph, hI int32
	var av, hJ, pi, hK, hL, pj, pk, pl, cU, hM, pm, pn, Q, hN, hO, cV int32
	var R, bi, po, cW, aw, hP, bj, hQ, pp, pq, hR, hS, ax, cX, pr, hT int32
	var ps, hU, hV, pt, hW, bk, pu, cY, cZ, bl, hX, hY, pv, bm, c0, bn int32
	var pw, hZ, ay, h0, h1, px, h2, h3, py, h4, c1, pz, pA, h5, c2, h6 int32
	var h7, az, h8, pB, pC, c3, c4, c5, pD, h9, pE, S, pF, ia, pG, pH int32
	var pI, bo, c6, pJ, pK, ib, ic, id, ie, ig, bp, pL, c7, c8, pM, ih int32
	var ii, pN, bq, ij, pO, ik, il, pP, im, in, c9, io, pQ, pR, pS, ip int32
	var pT, iq, pU, pV, ir, is, da, aA, pW, it, br, iu, iv, pX, iw, ix int32
	var pY, iy, iz, pZ, iA, p0, p1, p2, p3, p4, p5, p6, aB, v, iB, iC int32
	var p7, iD, iE, iF, p8, iG, iH, p9, iI, iJ, qa, qb, qc, iK, qd, qe int32
	var db, qf, qg, qh, dc, qi, qj, iL, qk, ql, qm, qn, qo, qp int32
	var qq, bs, G, T, qr, qs, iM, bt, qt, bu, qu, bv, qv, bw, qw, o float64
	var dd, bx, qx, by, iN, qy, de, iO, B, j, qz, aC, U, qA, iP, iQ float64
	var qB, bz, qC, x, iR, i, qD, aD, V, qE, qF, qG, iS, df, qH, iT float64
	var dg, qI, iU, dh, qJ, aE, W, qK, iV, qL, iW, iX, qM, bA, qN, iY float64
	H = 0
	mB = m.G0
	b = mB - 1760
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = H
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = base.I32_wrap_i64(e)
	qq = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(qq)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 7 {
		goto b
	}
	if r == 0 {
		goto b
	}
	if aJ&-129 != 67 {
		goto b
	}
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = base.I32_trunc_sat_f64_u(bs)
	ei = 2147483647
	if uint32(J) < uint32(ei) {
		goto aH
	}
	K = ei
aI:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*int32)(unsafe.Add(a, uint32(g+J)))
	if aJ != 67 {
		goto aJ
	}
	ej = 1
	ek = bN << (uint(ej) % 32)
	if ej <= ek {
		goto aK
	}
	C = 374761393
n:
	eE = (int32(uint32(C)>>15) ^ C) * -2048144777
	eF = (int32(uint32(eE)>>13) ^ eE) * -1028477379
	ad = int32(uint32(eF)>>16) ^ eF
	D = g + r
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	switch eG {
	case 0:
		goto aL
	case 1:
		goto b
	default:
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[42]))
	e0 = eG * 24
	e1 = eZ + e0
	e2 = g + e1
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(e2)+6)))
	if 11 < uint32(aQ) {
		goto aM
	}
	if aQ == 0 {
		goto b
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	b5 = 0
	b6 = g + mQ + 8
aN:
	mR = *(*int32)(unsafe.Add(a, uint32(b6)))
	if mR == ad {
		goto aO
	}
	e3 = b5 + 1
	if aQ == e3 {
		goto b
	}
	b5 = e3
	b6 = b6 + 12
	goto aN
aP:
	Fn3694(m, 42, 3544)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn3694(m, 42, 3856)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn3694(m, 42, 3816)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 1760
	return
b:
	if w != 33 {
		goto aS
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aJ != 7 {
		X = e
		bu = bt
		goto F
	}
	if base.I32_trunc_sat_f64_u(bt) == 0 {
		X = e
		bu = bt
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	dl = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dm
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jd
	Fn1765(m, b+1712, b+96, b+80)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	qt = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	je = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	X = je
	bu = qt
F:
	fo = base.I32_wrap_i64(X)
	if fo != 5 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bu
G:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = do
	jj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jo
	Fn1770(m, b+1744, b+48, b+32, b+16, b)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	qu = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_eq(qu, float64(0)) != 0 {
		goto aU
	}
	jp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jq
	goto c
aH:
	K = J
	goto aI
aJ:
	bT = K + bN
	if bN < 4 {
		aM = K
		bU = 374761393
		goto aV
	}
	aL = K
	eA = 374761393
aW:
	eB = aL + 4
	mC = *(*int32)(unsafe.Add(a, uint32(g+4+aL)))
	eC = base.I32_rotl(mC*-1028477379+eA, int32(17)) * 668265263
	if aL+8 <= bT {
		aL = eB
		eA = eC
		goto aW
	}
	aM = eB
	bU = eC
aV:
	if bT == aM {
		C = bU
		goto n
	}
	mD = *(*int32)(unsafe.Add(a, uint32(g+aM)+4))
	eD = -1
	C = base.I32_rotl(mD&int32(int64(eD<<(uint((bT-aM)<<3)%32))^int64(eD))*-1028477379+bU, int32(17)) * 668265263
	goto n
aK:
	el = ek + K
	em = 0
	en = em
	bO = em
	bP = 374761393
	ab = K + 2
aX:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(g+ab+2))))
	ep = int32(int64(eo&255<<(uint(bO)%32)) | int64(en))
	eq = bO + 8
	if eq != 32 {
		bQ = ep
		aK = eq
		ac = bP
		goto aY
	}
	er = 0
	bQ = er
	aK = er
	ac = base.I32_rotl(ep*-1028477379+bP, int32(17)) * 668265263
aY:
	es = int32(uint32(eo) >> 8)
	if es == 0 {
		bR = bQ
		bS = aK
		goto aZ
	}
	et = int32(int64(es<<(uint(aK)%32)) | int64(bQ))
	eu = aK + 8
	if eu == 32 {
		goto a0
	}
	bR = et
	bS = eu
aZ:
	if el <= ab {
		goto a1
	}
	ex = bR
	ey = bS
	ez = ac
a2:
	en = ex
	bO = ey
	bP = ez
	ab = ab + 2
	goto aX
a1:
	if bS == 0 {
		C = ac
		goto n
	}
	C = base.I32_rotl(bR*-1028477379+ac, int32(17)) * 668265263
	goto n
a0:
	ev = base.I32_rotl(et*-1028477379+ac, int32(17)) * 668265263
	ew = 0
	if ab < el {
		ex = ew
		ey = ew
		ez = ev
		goto a2
	}
	C = ev
	goto n
v:
	i5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = i6
	mV = *(*int32)(unsafe.Add(a, _consts[42]))
	qr = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fa = g + base.I32_trunc_sat_f64_u(qr)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(fa)+6)))
	if b9 != 0 {
		goto a3
	}
	fb = fa + 12
a4:
	mW = *(*int32)(unsafe.Add(a, uint32(fb)))
	if b9 != 0 {
		goto a5
	}
	fc = 20
a6:
	aj = b8 + -1
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(g+mW+fc*aj+16))))
	if mX&9 != 8 {
		goto b
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = i8
	qs = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	s = base.I32_trunc_sat_f64_u(qs)
	fd = g + s
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iM = *(*float64)(unsafe.Add(a, uint32(l3)))
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+6)))
	if mY != 0 {
		goto a7
	}
	ff = g + fe + aj*20
	*(*uint8)(unsafe.Add(a, uint32(ff)+17)) = uint8(bB)
	*(*float64)(unsafe.Add(a, uint32(ff)+8)) = iM
a8:
	if uint32(base.I32_wrap_i64(bB)) < 3 {
		goto i
	}
	if s == 0 {
		goto i
	}
	mZ = 0
	fi = *(*int32)(unsafe.Add(a, _consts[49]))
	if fi == mZ {
		goto i
	}
	fj = int32(uint32(s) >> 4)
	if uint32(s) < uint32(fi) {
		goto a9
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[50]))
	fk = int32(uint32(s) >> 5)
	fl = m0 + fk&134217472 + fk&224
	i9 = *(*int64)(unsafe.Add(a, uint32(fl)))
	ja = *(*int64)(unsafe.Add(a, uint32(fl)+16))
	if i9&(int64(1)<<(uint(base.I64_extend_i32_u(fj))%64))&(ja^-1) == 0 {
		goto ba
	}
a9:
	m1 = *(*int32)(unsafe.Add(a, _consts[51]))
	m2 = 1
	*(*uint8)(unsafe.Add(a, uint32(m1+int32(uint32(s)>>9)))) = uint8(m2)
ba:
	m3 = *(*int32)(unsafe.Add(a, _consts[52]))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(m3+fj))))
	if fm == 7 {
		goto i
	}
	if fm == 246 {
		goto i
	}
	m4 = 7
	m5 = *(*int32)(unsafe.Add(a, _consts[53]))
	ca = int32(uint32(s) >> 13)
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(m5+ca))))
	switch m6 + -1 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
i:
	jb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jc
	goto c
H:
	if b7 == 0 {
		goto b
	}
	b8 = b7
	goto v
I:
	if base.F64_lt(T, float64(0)) != 0 {
		goto bd
	}
	e8 = 2147483647
be:
	if base.F64_ne(T, T) != 0 {
		goto bf
	}
	e9 = e8
bg:
	b7 = e9
	goto H
aL:
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if eH&8 != 0 {
		goto bh
	}
	eI = bV * 20
	if eI < 1 {
		goto b
	}
	af = ae
bi:
	bW = g + af
	mE = *(*int32)(unsafe.Add(a, uint32(bW)))
	if mE != ad {
		goto bj
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	if eJ == J {
		ai = af
		goto s
	}
	di = int64(*(*uint8)(unsafe.Add(a, uint32(bW+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(eJ)
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = di
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = i0
	mF = Fn3787(m, b+1536, b+1520)
	a = m.M
	if mF != 0 {
		ai = af
		goto s
	}
bj:
	eK = af + 20
	if eK < eI+ae {
		af = eK
		goto bi
	}
	goto b
s:
	if ai == 0 {
		goto b
	}
	mP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	T = base.F64_add(base.F64_div(base.F64_convert_i32_s(ai-mP), float64(20)), float64(1))
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto I
	}
	b7 = base.I32_trunc_sat_f64_s(T)
	goto H
bh:
	if eH&32 == 0 {
		goto bk
	}
	bX = g + ae
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+19)))
	aN = bY & 31
	eL = int32(1) << (uint(bY) % 32)
	if eL < 16 {
		aO = 0
		goto J
	}
	if 15 < uint32(aN) {
		goto bl
	}
	G = base.F64_convert_i32_u(int32(5) << (uint(aN) % 32))
bm:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto K
	}
	aO = base.I32_trunc_sat_f64_s(G)
J:
	bZ = int32(int64(bX) + int64(int32(20)<<(uint(bY)%32)))
	if aO == 0 {
		goto bn
	}
	base.MemoryFill(m, bZ, int32(0), aO)
bn:
	if bV < 1 {
		goto bo
	}
	aP = 0
bp:
	mG = *(*int32)(unsafe.Add(a, uint32(bX+aP*20)))
	eO = mG
bq:
	ag = eO & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if eL < 32769 {
		goto br
	}
	eP = 2
	eQ = bZ + int32(uint32(ag)>>(uint(eP)%32))*20 + ag<<(uint(eP)%32)&12
	mH = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if mH != 0 {
		goto L
	}
	eR = aP + 1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	b0 = eR
bs:
	if b0 != bV {
		aP = b0
		goto bp
	}
bo:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	mK = mJ & 223
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(mK)
bk:
	eU = g + ae
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+19)))
	eV = int32(int64(eU) + int64(int32(20)<<(uint(b1)%32)))
	eW = ad
bt:
	ah = eW & int32(int64(int32(2)<<(uint(b1)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b1)%32) < 32769 {
		goto bu
	}
	eX = 2
	mL = *(*int32)(unsafe.Add(a, uint32(eV+int32(uint32(ah)>>(uint(eX)%32))*20+ah<<(uint(eX)%32)&12)))
	b2 = mL
bv:
	if b2 == 0 {
		goto b
	}
	b3 = ae + -20 + b2*20
	b4 = g + b3
	mN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if mN != ad {
		goto bw
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if eY == J {
		ai = b3
		goto s
	}
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(b4)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(eY)
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dj
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i2
	mO = Fn3787(m, b+1568, b+1552)
	a = m.M
	if mO != 0 {
		ai = b3
		goto s
	}
bw:
	eW = ah + 1
	goto bt
K:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bx
	}
	eM = 2147483647
by:
	if base.F64_ne(G, G) != 0 {
		goto bz
	}
	eN = eM
bA:
	aO = eN
	goto J
bl:
	G = base.F64_convert_i32_s(int32(10) << (uint(aN) % 32))
	goto bm
bx:
	eM = -2147483648
	goto by
bz:
	eN = 0
	goto bA
bB:
	eT = aP + 1
	*(*uint16)(unsafe.Add(a, uint32(eS))) = uint16(eT)
	b0 = eT
	goto bs
L:
	eO = ag + 1
	goto bq
br:
	eS = bZ + ag>>3*20 + ag<<1&14
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	if mI == 0 {
		goto bB
	}
	goto L
bu:
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(eV+ah>>3*20+ah<<1&14))))
	b2 = mM
	goto bv
M:
	mT = *(*int32)(unsafe.Add(a, uint32(g+e5+e0)+8))
	e6 = g + mT + aR*12
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if e7 == J {
		b8 = aR
		goto v
	}
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(e6+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(e7)
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dk
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i4
	mU = Fn3787(m, b+1504, b+1488)
	a = m.M
	if mU == 0 {
		goto b
	}
	b8 = aR
	goto v
aO:
	aR = b5 + 1
	e5 = eZ
	goto M
aM:
	e4 = Fn2050(m, e1, aQ, ad)
	a = m.M
	if e4 == 0 {
		goto b
	}
	mS = *(*int32)(unsafe.Add(a, _consts[42]))
	aR = e4
	e5 = mS
	goto M
bd:
	e8 = -2147483648
	goto be
bf:
	e9 = 0
	goto bg
a3:
	fb = g + mV + b9*24 + 8
	goto a4
a5:
	fc = 12
	goto a6
a7:
	fg = g + fe
	fh = aj << 3
	*(*float64)(unsafe.Add(a, uint32(fg+fh+aj&-8+8))) = iM
	*(*uint8)(unsafe.Add(a, uint32(fg+aj+fh&-64))) = uint8(bB)
	goto a8
N:
	nd = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*uint8)(unsafe.Add(a, uint32(nd+int32(uint32(s)>>4)))) = uint8(m4)
	goto i
bc:
	if s&8191 != 0 {
		goto i
	}
	goto N
bb:
	m7 = 0
	m8 = *(*int32)(unsafe.Add(a, _consts[54]))
	cb = m8 + ca*12
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+2)))
	if m9&8 == m7 {
		fn = ca
		goto bC
	}
	na = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	fn = na
bC:
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	nc = base.I32_rem_u_s(s-fn<<13, nb)
	if nc == 0 {
		goto N
	}
	goto i
j:
	O = c + cc
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if a7 != 0 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dd
	oE = *(*int32)(unsafe.Add(a, uint32(O)))
	cF = oE * 20
	ar = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gY = cF + ar
	if A == 0 {
		goto bE
	}
	if cF < 1 {
		goto e
	}
	gZ = base.I32_trunc_sat_f64_u(i)
	g0 = 2147483647
	if uint32(gZ) < uint32(g0) {
		goto bF
	}
	g1 = g0
bG:
	a8 = ar
bH:
	g2 = c + a8
	oF = *(*int32)(unsafe.Add(a, uint32(g2+4)))
	if oF != g1 {
		goto bI
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(g2+18))))
	if oG&255 == 5 {
		P = a8
		goto o
	}
bI:
	g3 = a8 + 20
	if g3 < gY {
		a8 = g3
		goto bH
	}
e:
	if w != 7 {
		goto bJ
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d0
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kR
	hz = base.I32_wrap_i64(d0)
	if hz == 7 {
		goto O
	}
	if hz != 33 {
		goto bK
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kT
	Fn1769(m, b+1728, b+624)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
P:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = kY
bL:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = k9
	if h == 212292208 {
		goto bM
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	bI = la
bN:
	if bI == 0 {
		goto l
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cU = base.I32_trunc_sat_f64_u(iT)
	aa = bI
	dg = iT
Q:
	if aa != 7 {
		goto bO
	}
	if cU == 0 {
		goto l
	}
bO:
	hM = base.I32_wrap_i64(aa)
	if hM == 7 {
		d6 = aa
		iU = dg
		goto R
	}
	if hM != 33 {
		goto bP
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lz
	Fn1770(m, b+1744, b+528, b+512, b+496, b+480)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lB
	goto c
S:
	f = dV
	i = iR
	h = gW
	c = gX
	A = 1
	goto j
p:
	ka = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kb
	u = Fn1676(m, b+1104)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	F = d + cc
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if aY != 0 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dd
	nF = *(*int32)(unsafe.Add(a, uint32(F)))
	co = nF * 20
	an = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fY = co + an
	if z == 0 {
		goto bR
	}
	if co < 1 {
		goto t
	}
	fZ = base.I32_trunc_sat_f64_u(j)
	f0 = 2147483647
	if uint32(fZ) < uint32(f0) {
		goto bS
	}
	f1 = f0
bT:
	aZ = an
bU:
	f2 = d + aZ
	nG = *(*int32)(unsafe.Add(a, uint32(f2+4)))
	if nG != f1 {
		goto bV
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(f2+18))))
	if nH&255 == 5 {
		N = aZ
		goto q
	}
bV:
	f3 = aZ + 20
	if f3 < fY {
		aZ = f3
		goto bU
	}
t:
	q = 0
g:
	if u == -1 {
		f = k
		i = j
		h = l
		c = d
		A = z
		goto j
	}
	if q != 0 {
		f = k
		i = j
		h = l
		c = d
		A = z
		goto j
	}
	n6 = *(*int32)(unsafe.Add(a, _consts[55]))
	if n6 != 0 {
		goto bW
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if n7&255 == 0 {
		goto w
	}
bW:
	cA = d + r
	n8 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if uint32(n8) <= uint32(u) {
		goto T
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if uint32(n9) <= uint32(u) {
		goto T
	}
	oa = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	kk = *(*int64)(unsafe.Add(a, uint32(d+oa+u<<3)))
	if kk != 0 {
		goto w
	}
T:
	dL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dL
	dM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dM
	kl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kp
	Fn1889(m, b+1744, b+976, b+960, l, b+944, b+928)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	qA = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_eq(qA, float64(0)) != 0 {
		goto w
	}
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ks
	goto c
m:
	fW = (int32(uint32(E)>>15) ^ E) * -2048144777
	fX = (int32(uint32(fW)>>13) ^ fW) * -1028477379
	am = int32(uint32(fX)>>16) ^ fX
	if w == 72 {
		goto bX
	}
	f = y
	i = B
	h = am
	c = t
	A = 0
	goto j
bY:
	cm = L + aT
	if aT < 4 {
		aW = L
		cn = 374761393
		goto bZ
	}
	aV = L
	fS = 374761393
b0:
	fT = aV + 4
	nA = *(*int32)(unsafe.Add(a, uint32(t+4+aV)))
	fU = base.I32_rotl(nA*-1028477379+fS, int32(17)) * 668265263
	if aV+8 <= cm {
		aV = fT
		fS = fU
		goto b0
	}
	aW = fT
	cn = fU
bZ:
	if cm == aW {
		E = cn
		goto m
	}
	nB = *(*int32)(unsafe.Add(a, uint32(t+aW)+4))
	fV = -1
	E = base.I32_rotl(nB&int32(int64(fV<<(uint((cm-aW)<<3)%32))^int64(fV))*-1028477379+cn, int32(17)) * 668265263
	goto m
aU:
	Fn3694(m, 42, 64152)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bC
	jr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jr
	if base.I32_wrap_i64(bC) == 7 {
		I = e
		bE = bC
		goto U
	}
	if 11 < uint32(w+-80) {
		goto b1
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aJ != 7 {
		Y = e
		bw = bv
		goto V
	}
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		Y = e
		bw = bv
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	dp = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dp
	dq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dq
	js = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = js
	Fn1765(m, b+1712, b+1440, b+1424)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	qv = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	Y = jt
	bw = qv
V:
	fp = base.I32_wrap_i64(Y)
	if fp != 5 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bw
W:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aF
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jy
	if aF&4294967167 != 67 {
		p = aF
		goto f
	}
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jA
	Fn1992(m, b+1744, b+1392)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if base.I32_wrap_i64(bD) != 1 {
		p = aF
		goto f
	}
	qw = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = qw
	jB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bD
	jE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jF
	Fn1764(m, b+1744, b+1360, b+1344, b+1328)
	a = m.M
	nk = m.ExcPending
	if nk == 0 {
		jG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jG
		jH = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = jH
		goto c
	}
a:
	return
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bu
	if fo&-129 == 67 {
		jf = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jf
		jg = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jg
		goto G
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ji
	Fn1506(m, b+1728, b+64)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto G
U:
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	cc = base.I32_trunc_sat_f64_u(dd)
	if cc == 0 {
		goto b3
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_wrap_i64(I) != 7 {
		Z = I
		by = bx
		goto X
	}
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		Z = I
		by = bx
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = I
	du = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = du
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dv
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jQ
	Fn1765(m, b+1712, b+1312, b+1296)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	qx = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	Z = jR
	by = qx
X:
	fu = base.I32_wrap_i64(Z)
	if fu != 5 {
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = by
Y:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jX
	if w != 36 {
		goto b5
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iN = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	fv = *(*int32)(unsafe.Add(a, uint32(aS+r)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bF
	jY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jY
	cd = Fn1676(m, b+1264)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	if cd == -1 {
		goto b6
	}
	if cd < fv {
		goto b7
	}
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dw
x:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if nw != 0 {
		goto b8
	}
	qy = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(qy) == 0 {
		goto b9
	}
b8:
	Fn3694(m, 42, 3200)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jN
	Fn1767(m, b+1664, b+1376)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if base.I32_wrap_i64(dt) == 7 {
		I = p
		bE = dt
		goto U
	}
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jP
	goto c
b1:
	if w != 9 {
		p = e
		goto f
	}
	if e&4294967167 != 67 {
		p = e
		goto f
	}
	nl = *(*int32)(unsafe.Add(a, _consts[0]))
	fq = nl + r
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+20)))
	if nm&255 != 0 {
		p = e
		goto f
	}
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dr
	ds = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ds
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dr
	nn = Fn3787(m, b+1472, b+1456)
	a = m.M
	if nn == 0 {
		p = e
		goto f
	}
	no = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if no != 1 {
		p = e
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(o, base.F64_trunc(o)) != 0 {
		p = e
		goto f
	}
	if base.F64_gt(o, float64(2.147483647e+09)) != 0 {
		p = e
		goto f
	}
	if base.F64_lt(o, float64(-2.147483648e+09)) != 0 {
		p = e
		goto f
	}
	if base.F64_ne(o, float64(0)) != 0 {
		goto ca
	}
	if base.F64_lt(base.F64_div(float64(1), o), float64(0)) != 0 {
		p = e
		goto f
	}
ca:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto Z
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto Z
	}
	ft = base.I32_trunc_sat_f64_s(o)
cb:
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = ft
	jK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jL
	goto c
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bw
	if fp&-129 == 67 {
		ju = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ju
		jv = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jv
		goto W
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jx
	Fn1506(m, b+1728, b+1408)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	goto W
Z:
	if base.F64_lt(o, float64(0)) != 0 {
		goto cc
	}
	fr = 2147483647
cd:
	if base.F64_ne(o, o) != 0 {
		goto ce
	}
	fs = fr
cf:
	ft = fs
	goto cb
cc:
	fr = -2147483648
	goto cd
ce:
	fs = 0
	goto cf
b3:
	Fn3694(m, 42, 3168)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = by
	if fu&-129 == 67 {
		jS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jS
		jT = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jT
		goto Y
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jV
	Fn1506(m, b+1728, b+1280)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto Y
aa:
	cg = base.I32_trunc_sat_f64_u(B)
	fA = 2147483647
	if uint32(cg) < uint32(fA) {
		goto cg
	}
	L = fA
ch:
	aT = *(*int32)(unsafe.Add(a, uint32(t+cg)))
	if cf != 67 {
		goto bY
	}
	fB = 1
	fC = aT << (uint(fB) % 32)
	if fB <= fC {
		goto ci
	}
	E = 374761393
	goto m
b9:
	iO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fz = base.I32_wrap_i64(bG)
	if fz != 5 {
		y = bG
		B = iO
		t = aS
		cf = fz
		goto aa
	}
	dV = bG
	iR = iO
	gW = 0
	gX = aS
	goto S
b5:
	fw = 0
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fx = base.I32_wrap_i64(aG)
	if fx != 5 {
		y = aG
		B = de
		t = ce
		cf = fx
		goto aa
	}
	fy = 1
	if w != 72 {
		f = aG
		i = de
		h = fw
		c = ce
		A = fy
		goto j
	}
	k = aG
	j = de
	l = fw
	d = ce
	z = fy
	goto p
b6:
	if base.I32_wrap_i64(bF) != 195 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = iN
	nu = *(*int32)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(iN))))
	if nu != 6 {
		goto y
	}
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dz
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j2
	dA = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dz
	nv = Fn3787(m, b+1216, b+1200)
	a = m.M
	if nv == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(fv)
	goto x
b7:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(cd)
	dx = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dx
	dy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dy
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j0
	Fn1679(m, b+1632, b+1248, b+1232)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto x
y:
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dB
	goto x
cg:
	L = cg
	goto ch
ci:
	fD = fC + L
	fE = 0
	fF = fE
	ch = fE
	ak = L + 2
	ci = 374761393
cj:
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(t+ak+2))))
	fH = int32(int64(fG&255<<(uint(ch)%32)) | int64(fF))
	fI = ch + 8
	if fI != 32 {
		cj = fH
		aU = fI
		al = ci
		goto ck
	}
	fJ = 0
	cj = fJ
	aU = fJ
	al = base.I32_rotl(fH*-1028477379+ci, int32(17)) * 668265263
ck:
	fK = int32(uint32(fG) >> 8)
	if fK == 0 {
		ck = cj
		cl = aU
		goto cl
	}
	fL = int32(int64(fK<<(uint(aU)%32)) | int64(cj))
	fM = aU + 8
	if fM == 32 {
		goto cm
	}
	ck = fL
	cl = fM
cl:
	if fD <= ak {
		goto cn
	}
	fP = ck
	fQ = cl
	fR = al
co:
	fF = fP
	ch = fQ
	ak = ak + 2
	ci = fR
	goto cj
cn:
	if cl == 0 {
		E = al
		goto m
	}
	E = base.I32_rotl(ck*-1028477379+al, int32(17)) * 668265263
	goto m
cm:
	fN = base.I32_rotl(fL*-1028477379+al, int32(17)) * 668265263
	fO = 0
	if ak < fD {
		fP = fO
		fQ = fO
		fR = fN
		goto co
	}
	E = fN
	goto m
bX:
	aX = 0
	if cf != 195 {
		k = y
		j = B
		l = am
		d = t
		z = aX
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = y
	if base.I32_wrap_i64(y) != 195 {
		k = y
		j = B
		l = am
		d = t
		z = aX
		goto p
	}
	if aT != 6 {
		k = y
		j = B
		l = am
		d = t
		z = aX
		goto p
	}
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dC
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j4
	dD = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dC
	nC = Fn3787(m, b+1184, b+1168)
	a = m.M
	if nC == 0 {
		k = y
		j = B
		l = am
		d = t
		z = aX
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(r)
	dE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dE
	dF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dF
	dG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dE
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = j6
	Fn1677(m, b+1744, b+1152, b+1136, b+1120)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j9
	goto c
bQ:
	if z == 0 {
		goto cp
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if gp != 0 {
		goto cq
	}
	q = 0
	goto g
q:
	if N != 0 {
		goto cr
	}
	q = 0
	goto g
bR:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if f4&8 != 0 {
		goto cs
	}
	if co < 1 {
		goto t
	}
	ao = an
ct:
	cp = d + ao
	nI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if nI != l {
		goto cu
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	if f5 == base.I32_trunc_sat_f64_u(j) {
		N = ao
		goto q
	}
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(cp+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(f5)
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dH
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kd
	nJ = Fn3787(m, b+1008, b+992)
	a = m.M
	if nJ != 0 {
		N = ao
		goto q
	}
cu:
	f6 = ao + 20
	if f6 < fY {
		ao = f6
		goto ct
	}
	goto t
bS:
	f1 = fZ
	goto bT
cs:
	if f4&32 == 0 {
		goto cv
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kf
	f7 = b + 1744
	nK = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	qz = *(*float64)(unsafe.Add(a, uint32(b+1056)))
	a0 = f8 + base.I32_trunc_sat_f64_u(qz)
	nL = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	cq = f8 + nL
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+19)))
	a1 = cr & 31
	f9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ga = int32(1) << (uint(cr) % 32)
	if ga < 16 {
		a2 = nK
		goto ab
	}
	if 15 < uint32(a1) {
		goto cw
	}
	aC = base.F64_convert_i32_u(int32(5) << (uint(a1) % 32))
cx:
	if base.F64_gt(aC, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	a2 = base.I32_trunc_sat_f64_s(aC)
ab:
	cs = int32(int64(cq) + int64(int32(20)<<(uint(cr)%32)))
	if a2 == 0 {
		goto cy
	}
	base.MemoryFill(m, cs, int32(0), a2)
cy:
	if f9 < 1 {
		goto cz
	}
	a3 = 0
cA:
	nN = *(*int32)(unsafe.Add(a, uint32(cq+a3*20)))
	gb = nN
cB:
	ap = gb & int32(int64(int32(2)<<(uint(a1)%32))+int64(int32(-1)))
	if ga < 32769 {
		goto cC
	}
	gc = 2
	gd = cs + int32(uint32(ap)>>(uint(gc)%32))*20 + ap<<(uint(gc)%32)&12
	nO = *(*int32)(unsafe.Add(a, uint32(gd)))
	if nO != 0 {
		goto ad
	}
	ge = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge
	ct = ge
cD:
	if ct != f9 {
		a3 = ct
		goto cA
	}
cz:
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(f7))) = dI
	*(*int64)(unsafe.Add(a, uint32(f7)+8)) = dI
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	nR = nQ & 223
	*(*uint8)(unsafe.Add(a, uint32(a0)+4)) = uint8(nR)
cv:
	gh = d + an
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+19)))
	gi = int32(int64(gh) + int64(int32(20)<<(uint(cu)%32)))
	gj = l
cE:
	aq = gj & int32(int64(int32(2)<<(uint(cu)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cu)%32) < 32769 {
		goto cF
	}
	gk = 2
	nS = *(*int32)(unsafe.Add(a, uint32(gi+int32(uint32(aq)>>(uint(gk)%32))*20+aq<<(uint(gk)%32)&12)))
	cv = nS
cG:
	if cv == 0 {
		goto t
	}
	cw = an + -20 + cv*20
	cx = d + cw
	nU = *(*int32)(unsafe.Add(a, uint32(cx)))
	if nU != l {
		goto cH
	}
	gl = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if gl == base.I32_trunc_sat_f64_u(j) {
		N = cw
		goto q
	}
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(cx)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gl)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dJ
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kh
	nV = Fn3787(m, b+1040, b+1024)
	a = m.M
	if nV != 0 {
		N = cw
		goto q
	}
cH:
	gj = aq + 1
	goto cE
ac:
	nM = Fn3683(m, aC)
	a = m.M
	a2 = nM
	goto ab
cw:
	aC = base.F64_convert_i32_s(int32(10) << (uint(a1) % 32))
	goto cx
cI:
	gg = a3 + 1
	*(*uint16)(unsafe.Add(a, uint32(gf))) = uint16(gg)
	ct = gg
	goto cD
ad:
	gb = ap + 1
	goto cB
cC:
	gf = cs + ap>>3*20 + ap<<1&14
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	if nP == 0 {
		goto cI
	}
	goto ad
cF:
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(gi+aq>>3*20+aq<<1&14))))
	cv = nT
	goto cG
cr:
	nW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	U = base.F64_add(base.F64_div(base.F64_convert_i32_s(N-nW), float64(20)), float64(1))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto cJ
	}
	if base.F64_lt(U, float64(2.147483648e+09)) != 0 {
		q = base.I32_trunc_sat_f64_s(U)
		goto g
	}
cJ:
	if base.F64_lt(U, float64(0)) != 0 {
		goto cK
	}
	gm = 2147483647
cL:
	if base.F64_ne(U, U) != 0 {
		goto cM
	}
	gn = gm
cN:
	q = gn
	goto g
cK:
	gm = -2147483648
	goto cL
cM:
	gn = 0
	goto cN
cp:
	if aY != 1 {
		goto cO
	}
	q = 0
	goto g
cq:
	nX = *(*int32)(unsafe.Add(a, _consts[42]))
	nY = *(*int32)(unsafe.Add(a, uint32(d+nX+aY*24)+8))
	a4 = nY + d + 17
	gq = gp
cP:
	nZ = *(*int32)(unsafe.Add(a, uint32(a4+-5)))
	if nZ != base.I32_trunc_sat_f64_u(j) {
		goto cQ
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if n0&255 == 5 {
		dV = k
		iR = j
		gW = l
		gX = d
		goto S
	}
cQ:
	gr = gq + -1
	if gr != 0 {
		a4 = a4 + 12
		gq = gr
		goto cP
	}
	q = 0
	goto g
cO:
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[42]))
	gu = aY * 24
	gv = gt + gu
	gw = d + gv
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(gw)+6)))
	if 11 < uint32(a5) {
		goto cR
	}
	if a5 == 0 {
		q = gs
		goto g
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	cy = d + n1 + 8
	cz = 0
cS:
	n2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if n2 == l {
		goto cT
	}
	gx = cz + 1
	if a5 != gx {
		cy = cy + 12
		cz = gx
		goto cS
	}
	q = 0
	goto g
ae:
	n4 = *(*int32)(unsafe.Add(a, uint32(d+gz+gu)+8))
	gB = d + n4 + gA*12
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	if gC != base.I32_trunc_sat_f64_u(j) {
		goto cU
	}
	f = k
	i = j
	h = l
	c = d
	A = 0
	goto j
cT:
	gz = gt
	gA = cz + 1
	goto ae
cR:
	gy = Fn2050(m, gv, a5, l)
	a = m.M
	if gy == 0 {
		q = gs
		goto g
	}
	n3 = *(*int32)(unsafe.Add(a, _consts[42]))
	gz = n3
	gA = gy
	goto ae
cU:
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(gB+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gC)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dK
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kj
	gD = 0
	n5 = Fn3787(m, b+1088, b+1072)
	a = m.M
	if n5 == gD {
		q = gD
		goto g
	}
	f = k
	i = j
	h = l
	c = d
	A = 0
	goto j
w:
	cB = d + r
	oc = *(*int32)(unsafe.Add(a, uint32(cB)))
	if uint32(oc) <= uint32(u) {
		goto af
	}
	od = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if uint32(od) <= uint32(u) {
		goto af
	}
	oe = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	kt = *(*int64)(unsafe.Add(a, uint32(d+oe+u<<3)))
	if kt != 0 {
		goto ag
	}
af:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ku
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dN
	gE = base.I32_wrap_i64(dN)
	if gE == 7 {
		goto ah
	}
	if gE != 33 {
		goto cV
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kw
	Fn1817(m, b+1744, b+912)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(dO+-1) {
		goto cW
	}
	iP = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	iQ = float64(0)
	bz = base.F64_convert_i32_u(base.F64_gt(iP, iQ) | base.F64_lt(iP, iQ) ^ 1)
z:
	if base.F64_ne(bz, float64(0)) != 0 {
		goto cX
	}
ag:
	gF = 2147483647
	if uint32(r) < uint32(gF) {
		goto cY
	}
	n = gF
cZ:
	gG = u + 1
	gH = Fn3770(m, n, gG)
	a = m.M
	gI = 2147483647
	if uint32(gH) < uint32(gI) {
		goto c0
	}
	gJ = gI
c1:
	gK = d + n
	ok = *(*int32)(unsafe.Add(a, uint32(gK)))
	if u < ok {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = gG
c2:
	a6 = gJ + u<<3
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gL = base.I32_wrap_i64(aH)
	if gL != 1 {
		goto A
	}
	if aH == 1 {
		gM = l3
		goto c3
	}
	kB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kC
	Fn1523(m, b+1744, b+864)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	gM = b + 1744
c3:
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dP
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dQ
	qC = *(*float64)(unsafe.Add(a, uint32(gM)))
	kD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dQ
	om = Fn3804(m, b+848, b+832)
	a = m.M
	if base.F64_ne(base.F64_div(float64(1), qC), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
	if om == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(d+a6))) = -2243003720663040
B:
	kH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kI
	goto c
cX:
	Fn3694(m, 42, 3544)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	qB = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(qB))+4)))
	bz = base.F64_convert_i32_u(oj & 1)
	goto z
cV:
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kA
	Fn1767(m, b+1728, b+880)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if oi != 7 {
		goto ag
	}
	goto ah
cW:
	if base.B2i32(dO == 0) != 0 {
		bz = base.F64_convert_i32_u(int32(1))
		goto z
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ky
	og = Fn3680(m, b+896)
	a = m.M
	bz = base.F64_convert_i32_u(base.B2i32(og == 0))
	goto z
cY:
	n = r
	goto cZ
c0:
	gJ = gH
	goto c1
A:
	x = *(*float64)(unsafe.Add(a, uint32(l3)))
	dR = aH + -1
	if 3 < uint64(dR) {
		goto C
	}
	switch base.I32_wrap_i64(dR) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto c4
	}
	dS = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(dS) {
		goto c5
	}
	dT = dS
c6:
	*(*int64)(unsafe.Add(a, uint32(d+a6))) = dT
	goto B
ai:
	op = 72
	if n == 0 {
		goto k
	}
	oq = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if gQ == oq {
		goto k
	}
	if uint32(n) < uint32(gQ) {
		goto c7
	}
	or = *(*int32)(unsafe.Add(a, _consts[50]))
	gR = int32(uint32(n) >> 5)
	gS = or + gR&134217472 + gR&224
	kF = *(*int64)(unsafe.Add(a, uint32(gS)))
	kG = *(*int64)(unsafe.Add(a, uint32(gS)+16))
	if kF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(kG^-1) == 0 {
		goto c8
	}
c7:
	os = *(*int32)(unsafe.Add(a, _consts[51]))
	ot = 1
	*(*uint8)(unsafe.Add(a, uint32(os+int32(uint32(n)>>9)))) = uint8(ot)
c8:
	ou = *(*int32)(unsafe.Add(a, _consts[52]))
	gT = ou + int32(uint32(n)>>4)
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if gU == 72 {
		goto k
	}
	if gU == 246 {
		goto k
	}
	ov = *(*int32)(unsafe.Add(a, _consts[53]))
	cD = int32(uint32(n) >> 13)
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ov+cD))))
	switch ow + -1 {
	case 0:
		goto c9
	case 1:
		goto da
	default:
	}
k:
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(d+a6))) = aH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	if uint32(gL) < 3 {
		goto B
	}
	goto ai
c4:
	if base.F64_ge(x, float64(0)) == 0 {
		goto db
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto C
	}
db:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	gP = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
dc:
	*(*int64)(unsafe.Add(a, uint32(d+a6))) = base.I64_extend_i32_u(gP) | -2212217395085312
	goto ai
c5:
	dT = 9221120237041090560
	goto c6
aj:
	on = 0
	gN = Fn3674(m, on, 4)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = gN + oo
	dU = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(cC))) = base.F64_lt(x, float64(0))
	if uint64(dU) < 4294967296 {
		goto dd
	}
	gO = 2
de:
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = gO
	gP = gN
	goto dc
dd:
	gO = 1
	goto de
ak:
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(op)
	goto k
da:
	if n&8191 != 0 {
		goto k
	}
	goto ak
c9:
	ox = 0
	oy = *(*int32)(unsafe.Add(a, _consts[54]))
	cE = oy + cD*12
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+2)))
	if oz&8 == ox {
		gV = cD
		goto df
	}
	oA = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	gV = oA
df:
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	oC = base.I32_rem_u_s(n-gV<<13, oB)
	if oC == 0 {
		goto ak
	}
	goto k
al:
	mv = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mw
	qN = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	v = base.I32_trunc_sat_f64_u(qN)
	iB = c + v
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+12))
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iY = *(*float64)(unsafe.Add(a, uint32(l3)))
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(iB)+6)))
	if p7 != 0 {
		goto dg
	}
	iD = c + iC + aB*20
	*(*uint8)(unsafe.Add(a, uint32(iD)+17)) = uint8(bM)
	*(*float64)(unsafe.Add(a, uint32(iD)+8)) = iY
dh:
	if uint32(base.I32_wrap_i64(bM)) < 3 {
		goto h
	}
	if v == 0 {
		goto h
	}
	p8 = 0
	iG = *(*int32)(unsafe.Add(a, _consts[49]))
	if iG == p8 {
		goto h
	}
	iH = int32(uint32(v) >> 4)
	if uint32(v) < uint32(iG) {
		goto di
	}
	p9 = *(*int32)(unsafe.Add(a, _consts[50]))
	iI = int32(uint32(v) >> 5)
	iJ = p9 + iI&134217472 + iI&224
	mx = *(*int64)(unsafe.Add(a, uint32(iJ)))
	my = *(*int64)(unsafe.Add(a, uint32(iJ)+16))
	if mx&(int64(1)<<(uint(base.I64_extend_i32_u(iH))%64))&(my^-1) == 0 {
		goto dj
	}
di:
	qa = *(*int32)(unsafe.Add(a, _consts[51]))
	qb = 1
	*(*uint8)(unsafe.Add(a, uint32(qa+int32(uint32(v)>>9)))) = uint8(qb)
dj:
	qc = *(*int32)(unsafe.Add(a, _consts[52]))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(qc+iH))))
	if iK == 7 {
		goto h
	}
	if iK == 246 {
		goto h
	}
	qd = 7
	qe = *(*int32)(unsafe.Add(a, _consts[53]))
	db = int32(uint32(v) >> 13)
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe+db))))
	switch qf + -1 {
	case 0:
		goto dk
	case 1:
		goto dl
	default:
	}
h:
	mz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mA
	goto c
l:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mk
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eg
	iA = base.I32_wrap_i64(eg)
	if iA == 7 {
		goto am
	}
	if iA != 33 {
		goto dm
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mm
	Fn1817(m, b+1744, b+176)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(eh+-1) {
		goto dn
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	iX = float64(0)
	bA = base.F64_convert_i32_u(base.F64_gt(iW, iX) | base.F64_lt(iW, iX) ^ 1)
D:
	if base.F64_ne(bA, float64(0)) != 0 {
		goto aP
	}
do:
	mr = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mu
	p5 = Fn1532(m, b+128, b+112, h, 14)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	aB = p5
	goto al
u:
	lj = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lk
	pg = *(*int32)(unsafe.Add(a, _consts[42]))
	qH = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hF = c + base.I32_trunc_sat_f64_u(qH)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(hF)+6)))
	hG = hF + 12
	if bh != 0 {
		goto dp
	}
	hH = hG
dq:
	ph = *(*int32)(unsafe.Add(a, uint32(hH)))
	if bh != 0 {
		goto dr
	}
	hI = 20
ds:
	av = bg + -1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+ph+hI*av+16))))
	if hJ&1 == 0 {
		goto dt
	}
	pi = *(*int32)(unsafe.Add(a, uint32(hG)))
	if bh != 0 {
		goto du
	}
	hK = av*20 + 8
dv:
	hL = *(*int32)(unsafe.Add(a, uint32(c+hK+pi)+4))
	if hL == 0 {
		goto dw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(hL)
	d5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d5
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lp
	Fn2464(m, b+1744, b+704, b+688, b+672)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lr
	goto c
dx:
	bg = cP + 1
	goto u
an:
	if cS != 0 {
		bg = cS
		goto u
	}
	goto e
ao:
	if base.F64_lt(V, float64(0)) != 0 {
		goto dy
	}
	hx = 2147483647
dz:
	if base.F64_ne(V, V) != 0 {
		goto dA
	}
	hy = hx
dB:
	cS = hy
	goto an
bD:
	if A == 0 {
		goto dC
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if hm == 0 {
		goto e
	}
	oW = 0
	oX = *(*int32)(unsafe.Add(a, _consts[42]))
	oY = *(*int32)(unsafe.Add(a, uint32(c+oX+a7*24)+8))
	bd = oY + c + 17
	cP = oW
dD:
	oZ = *(*int32)(unsafe.Add(a, uint32(bd+-5)))
	if oZ != base.I32_trunc_sat_f64_u(i) {
		goto dE
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if o0&255 == 5 {
		goto dx
	}
dE:
	hn = cP + 1
	if hm != hn {
		bd = bd + 12
		cP = hn
		goto dD
	}
	goto e
o:
	if P == 0 {
		goto e
	}
	oV = *(*int32)(unsafe.Add(a, uint32(O)+12))
	V = base.F64_add(base.F64_div(base.F64_convert_i32_s(P-oV), float64(20)), float64(1))
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	cS = base.I32_trunc_sat_f64_s(V)
	goto an
bE:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if g4&8 != 0 {
		goto dF
	}
	if cF < 1 {
		goto e
	}
	as = ar
dG:
	cG = c + as
	oH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if oH != h {
		goto dH
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	if g5 == base.I32_trunc_sat_f64_u(i) {
		P = as
		goto o
	}
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(cG+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(g5)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dW
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kK
	oI = Fn3787(m, b+736, b+720)
	a = m.M
	if oI != 0 {
		P = as
		goto o
	}
dH:
	g6 = as + 20
	if g6 < gY {
		as = g6
		goto dG
	}
	goto e
bF:
	g1 = gZ
	goto bG
dF:
	if g4&32 == 0 {
		goto dI
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kM
	g7 = b + 1744
	oJ = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[0]))
	qD = *(*float64)(unsafe.Add(a, uint32(b+784)))
	a9 = g8 + base.I32_trunc_sat_f64_u(qD)
	oK = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	cH = g8 + oK
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+19)))
	ba = cI & 31
	g9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	ha = int32(1) << (uint(cI) % 32)
	if ha < 16 {
		bb = oJ
		goto ap
	}
	if 15 < uint32(ba) {
		goto dJ
	}
	aD = base.F64_convert_i32_u(int32(5) << (uint(ba) % 32))
dK:
	if base.F64_gt(aD, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(aD, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	bb = base.I32_trunc_sat_f64_s(aD)
ap:
	cJ = int32(int64(cH) + int64(int32(20)<<(uint(cI)%32)))
	if bb == 0 {
		goto dL
	}
	base.MemoryFill(m, cJ, int32(0), bb)
dL:
	if g9 < 1 {
		goto dM
	}
	bc = 0
dN:
	oM = *(*int32)(unsafe.Add(a, uint32(cH+bc*20)))
	hb = oM
dO:
	at = hb & int32(int64(int32(2)<<(uint(ba)%32))+int64(int32(-1)))
	if ha < 32769 {
		goto dP
	}
	hc = 2
	hd = cJ + int32(uint32(at)>>(uint(hc)%32))*20 + at<<(uint(hc)%32)&12
	oN = *(*int32)(unsafe.Add(a, uint32(hd)))
	if oN != 0 {
		goto ar
	}
	he = bc + 1
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	cK = he
dQ:
	if cK != g9 {
		bc = cK
		goto dN
	}
dM:
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(g7))) = dX
	*(*int64)(unsafe.Add(a, uint32(g7)+8)) = dX
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	oQ = oP & 223
	*(*uint8)(unsafe.Add(a, uint32(a9)+4)) = uint8(oQ)
dI:
	hh = c + ar
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+19)))
	hi = int32(int64(hh) + int64(int32(20)<<(uint(cL)%32)))
	hj = h
dR:
	au = hj & int32(int64(int32(2)<<(uint(cL)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cL)%32) < 32769 {
		goto dS
	}
	hk = 2
	oR = *(*int32)(unsafe.Add(a, uint32(hi+int32(uint32(au)>>(uint(hk)%32))*20+au<<(uint(hk)%32)&12)))
	cM = oR
dT:
	if cM == 0 {
		goto e
	}
	cN = ar + -20 + cM*20
	cO = c + cN
	oT = *(*int32)(unsafe.Add(a, uint32(cO)))
	if oT != h {
		goto dU
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if hl == base.I32_trunc_sat_f64_u(i) {
		P = cN
		goto o
	}
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(cO)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hl)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dY
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kO
	oU = Fn3787(m, b+768, b+752)
	a = m.M
	if oU != 0 {
		P = cN
		goto o
	}
dU:
	hj = au + 1
	goto dR
aq:
	oL = Fn3683(m, aD)
	a = m.M
	bb = oL
	goto ap
dJ:
	aD = base.F64_convert_i32_s(int32(10) << (uint(ba) % 32))
	goto dK
dV:
	hg = bc + 1
	*(*uint16)(unsafe.Add(a, uint32(hf))) = uint16(hg)
	cK = hg
	goto dQ
ar:
	hb = at + 1
	goto dO
dP:
	hf = cJ + at>>3*20 + at<<1&14
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(hf))))
	if oO == 0 {
		goto dV
	}
	goto ar
dS:
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(hi+au>>3*20+au<<1&14))))
	cM = oS
	goto dT
dC:
	if a7 == 1 {
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, _consts[42]))
	hp = a7 * 24
	hq = ho + hp
	hr = c + hq
	be = int32(*(*uint16)(unsafe.Add(a, uint32(hr)+6)))
	if 11 < uint32(be) {
		goto dW
	}
	if be == 0 {
		goto e
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	cQ = c + o1 + 8
	cR = 0
dX:
	o2 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if o2 == h {
		goto dY
	}
	hs = cR + 1
	if be != hs {
		cQ = cQ + 12
		cR = hs
		goto dX
	}
	goto e
as:
	o4 = *(*int32)(unsafe.Add(a, uint32(c+hu+hp)+8))
	hv = c + o4 + bf*12
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	if hw == base.I32_trunc_sat_f64_u(i) {
		bg = bf
		goto u
	}
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(hv+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hw)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dZ
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kQ
	o5 = Fn3787(m, b+816, b+800)
	a = m.M
	if o5 == 0 {
		goto e
	}
	bg = bf
	goto u
dY:
	hu = ho
	bf = cR + 1
	goto as
dW:
	ht = Fn2050(m, hq, be, h)
	a = m.M
	if ht == 0 {
		goto e
	}
	o3 = *(*int32)(unsafe.Add(a, _consts[42]))
	hu = o3
	bf = ht
	goto as
dy:
	hx = -2147483648
	goto dz
dA:
	hy = 0
	goto dB
bJ:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d2
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kZ
	hB = base.I32_wrap_i64(d2)
	if hB == 7 {
		goto at
	}
	if hB != 33 {
		goto dZ
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k1
	Fn1769(m, b+1728, b+656)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	qF = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bH = k2
	iS = qF
d0:
	if base.I32_wrap_i64(bH) == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = iS
d1:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k7
	goto bL
O:
	qE = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	hA = c + base.I32_trunc_sat_f64_u(qE)
	kW = int64(*(*uint8)(unsafe.Add(a, uint32(hA)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = kW
	o9 = *(*int32)(unsafe.Add(a, uint32(hA)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(o9)
	goto P
bK:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kV
	Fn1767(m, b+1744, b+608)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if o8 == 7 {
		goto O
	}
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d1
	goto P
au:
	Fn1880(m, b+1744, w)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	goto d1
at:
	qG = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	hC = c + base.I32_trunc_sat_f64_u(qG)
	k5 = int64(*(*uint8)(unsafe.Add(a, uint32(hC)+5)))
	pd = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	bH = k5
	iS = base.F64_convert_i32_s(pd)
	goto d0
dZ:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k4
	Fn1767(m, b+1744, b+640)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	pc = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if pc != 7 {
		goto au
	}
	goto at
bM:
	d3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d3
	d4 = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d4
	lb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d3
	hD = Fn3787(m, b+592, b+576)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if base.I32_wrap_i64(aI) != 7 {
		goto d2
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cT = base.I32_trunc_sat_f64_u(df)
	if cT == 0 {
		cU = cT
		aa = aI
		dg = df
		goto Q
	}
	if hD == 0 {
		cU = cT
		aa = aI
		dg = df
		goto Q
	}
d3:
	hE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hE < 6 {
		goto av
	}
	if hE&-129 == 67 {
		goto av
	}
	ld = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lg
	Fn1771(m, b+1744, b+560, b+544)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
av:
	lh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = li
	goto c
d2:
	if hD == 0 {
		bI = aI
		goto bN
	}
	goto d3
d4:
	Fn3694(m, 42, 3200)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	Fn3694(m, 42, 3816)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	if hJ&8 == 0 {
		goto d4
	}
	aB = av
	goto al
dp:
	hH = c + pg + bh*24 + 8
	goto dq
dr:
	hI = 12
	goto ds
du:
	hK = av<<3 + av&-8 + 8
	goto dv
R:
	Q = base.I32_trunc_sat_f64_u(i)
	hN = 2147483647
	if uint32(Q) < uint32(hN) {
		goto d5
	}
	hO = hN
d6:
	d7 = f & 4294967295
	d8 = d6
	dh = iU
d7:
	cV = base.I32_trunc_sat_f64_u(dh)
	if cV == 0 {
		goto d
	}
	R = c + cV
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(R)+6)))
	if bi != 0 {
		goto d8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d8
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dh
	po = *(*int32)(unsafe.Add(a, uint32(R)))
	cW = po * 20
	aw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hP = cW + aw
	if d7 != 5 {
		goto d9
	}
	if cW < 1 {
		goto d
	}
	bj = aw
ea:
	hQ = c + bj
	pp = *(*int32)(unsafe.Add(a, uint32(hQ+4)))
	if pp != hO {
		goto eb
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(hQ+18))))
	if pq&255 == 5 {
		S = bj
		goto r
	}
eb:
	hR = bj + 20
	if hR < hP {
		bj = hR
		goto ea
	}
d:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ed
	lN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lN
	io = base.I32_wrap_i64(ed)
	if io == 7 {
		goto aw
	}
	if io != 33 {
		goto ec
	}
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lP
	Fn1769(m, b+1728, b+288)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
ax:
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lT
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bJ
	iq = base.I32_wrap_i64(bJ)
	if iq == 7 {
		bL = bJ
		goto ay
	}
	if iq != 33 {
		goto ed
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l5
	Fn1770(m, b+1744, b+256, b+240, b+224, b+208)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l7
	goto c
bP:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lD
	Fn1767(m, b+1648, b+464)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	qI = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	d6 = lE
	iU = qI
	goto R
d5:
	hO = Q
	goto d6
az:
	mb = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mc
	pW = *(*int32)(unsafe.Add(a, _consts[42]))
	qL = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	it = c + base.I32_trunc_sat_f64_u(qL)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(it)+6)))
	iu = it + 12
	if br != 0 {
		goto ee
	}
	iv = iu
ef:
	pX = *(*int32)(unsafe.Add(a, uint32(iv)))
	if br != 0 {
		goto eg
	}
	iw = 20
eh:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(c+pX+iw*aA+16))))
	if ix&1 == 0 {
		goto ei
	}
	pY = *(*int32)(unsafe.Add(a, uint32(iu)))
	if br != 0 {
		goto ej
	}
	iy = aA*20 + 8
ek:
	iz = *(*int32)(unsafe.Add(a, uint32(c+iy+pY)+4))
	if iz == 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(iz)
	ef = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ef
	md = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mh
	Fn2464(m, b+1744, b+336, b+320, b+304)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mj
	goto c
E:
	aA = da + -1
	goto az
aA:
	if c9 != 0 {
		da = c9
		goto E
	}
	goto d
aB:
	if base.F64_lt(W, float64(0)) != 0 {
		goto el
	}
	im = 2147483647
em:
	if base.F64_ne(W, W) != 0 {
		goto en
	}
	in = im
eo:
	c9 = in
	goto aA
d8:
	if d7 != 5 {
		goto ep
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if ia == 0 {
		goto d
	}
	pG = 0
	pH = *(*int32)(unsafe.Add(a, _consts[42]))
	pI = *(*int32)(unsafe.Add(a, uint32(c+pH+bi*24)+8))
	bo = c + 17 + pI
	c6 = pG
eq:
	pJ = *(*int32)(unsafe.Add(a, uint32(bo+-5)))
	if pJ != Q {
		goto er
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if pK&255 == 5 {
		aA = c6
		goto az
	}
er:
	ib = c6 + 1
	if ia != ib {
		bo = bo + 12
		c6 = ib
		goto eq
	}
	goto d
r:
	if S == 0 {
		goto d
	}
	pF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	W = base.F64_add(base.F64_div(base.F64_convert_i32_s(S-pF), float64(20)), float64(1))
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(W, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	c9 = base.I32_trunc_sat_f64_s(W)
	goto aA
d9:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if hS&8 != 0 {
		goto es
	}
	if cW < 1 {
		goto d
	}
	ax = aw
et:
	cX = c + ax
	pr = *(*int32)(unsafe.Add(a, uint32(cX)))
	if pr != h {
		goto eu
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	if hT == Q {
		S = ax
		goto r
	}
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(cX+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hT)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d9
	lF = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lG
	ps = Fn3787(m, b+368, b+352)
	a = m.M
	if ps != 0 {
		S = ax
		goto r
	}
eu:
	hU = ax + 20
	if hU < hP {
		ax = hU
		goto et
	}
	goto d
es:
	if hS&32 == 0 {
		goto ev
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lI
	hV = b + 1744
	pt = 0
	hW = *(*int32)(unsafe.Add(a, _consts[0]))
	qJ = *(*float64)(unsafe.Add(a, uint32(b+416)))
	bk = hW + base.I32_trunc_sat_f64_u(qJ)
	pu = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cY = hW + pu
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+19)))
	bl = cZ & 31
	hX = *(*int32)(unsafe.Add(a, uint32(bk)))
	hY = int32(1) << (uint(cZ) % 32)
	if hY < 16 {
		bm = pt
		goto aC
	}
	if 15 < uint32(bl) {
		goto ew
	}
	aE = base.F64_convert_i32_u(int32(5) << (uint(bl) % 32))
ex:
	if base.F64_gt(aE, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(aE, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	bm = base.I32_trunc_sat_f64_s(aE)
aC:
	c0 = int32(int64(cY) + int64(int32(20)<<(uint(cZ)%32)))
	if bm == 0 {
		goto ey
	}
	base.MemoryFill(m, c0, int32(0), bm)
ey:
	if hX < 1 {
		goto ez
	}
	bn = 0
eA:
	pw = *(*int32)(unsafe.Add(a, uint32(cY+bn*20)))
	hZ = pw
eB:
	ay = hZ & int32(int64(int32(2)<<(uint(bl)%32))+int64(int32(-1)))
	if hY < 32769 {
		goto eC
	}
	h0 = 2
	h1 = c0 + int32(uint32(ay)>>(uint(h0)%32))*20 + ay<<(uint(h0)%32)&12
	px = *(*int32)(unsafe.Add(a, uint32(h1)))
	if px != 0 {
		goto aE
	}
	h2 = bn + 1
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	c1 = h2
eD:
	if c1 != hX {
		bn = c1
		goto eA
	}
ez:
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(hV))) = ea
	*(*int64)(unsafe.Add(a, uint32(hV)+8)) = ea
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	pA = pz & 223
	*(*uint8)(unsafe.Add(a, uint32(bk)+4)) = uint8(pA)
ev:
	h5 = c + aw
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+19)))
	h6 = int32(int64(h5) + int64(int32(20)<<(uint(c2)%32)))
	h7 = h
eE:
	az = h7 & int32(int64(int32(2)<<(uint(c2)%32))+int64(int32(-1)))
	if int32(1)<<(uint(c2)%32) < 32769 {
		goto eF
	}
	h8 = 2
	pB = *(*int32)(unsafe.Add(a, uint32(h6+int32(uint32(az)>>(uint(h8)%32))*20+az<<(uint(h8)%32)&12)))
	c3 = pB
eG:
	if c3 == 0 {
		goto d
	}
	c4 = aw + -20 + c3*20
	c5 = c + c4
	pD = *(*int32)(unsafe.Add(a, uint32(c5)))
	if pD != h {
		goto eH
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if h9 == Q {
		S = c4
		goto r
	}
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(c5)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(h9)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eb
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lK
	pE = Fn3787(m, b+400, b+384)
	a = m.M
	if pE != 0 {
		S = c4
		goto r
	}
eH:
	h7 = az + 1
	goto eE
aD:
	pv = Fn3683(m, aE)
	a = m.M
	bm = pv
	goto aC
ew:
	aE = base.F64_convert_i32_s(int32(10) << (uint(bl) % 32))
	goto ex
eI:
	h4 = bn + 1
	*(*uint16)(unsafe.Add(a, uint32(h3))) = uint16(h4)
	c1 = h4
	goto eD
aE:
	hZ = ay + 1
	goto eB
eC:
	h3 = c0 + ay>>3*20 + ay<<1&14
	py = int32(*(*uint16)(unsafe.Add(a, uint32(h3))))
	if py == 0 {
		goto eI
	}
	goto aE
eF:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(h6+az>>3*20+az<<1&14))))
	c3 = pC
	goto eG
ep:
	if bi == 1 {
		goto d
	}
	ic = *(*int32)(unsafe.Add(a, _consts[42]))
	id = bi * 24
	ie = ic + id
	ig = c + ie
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ig)+6)))
	if 11 < uint32(bp) {
		goto eJ
	}
	if bp == 0 {
		goto d
	}
	pL = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	c7 = c + pL + 8
	c8 = 0
eK:
	pM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if pM == h {
		goto eL
	}
	ih = c8 + 1
	if bp != ih {
		c7 = c7 + 12
		c8 = ih
		goto eK
	}
	goto d
aF:
	pO = *(*int32)(unsafe.Add(a, uint32(c+ij+id)+8))
	ik = c + pO + bq*12
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	if il == Q {
		da = bq
		goto E
	}
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(ik+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(il)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ec
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lM
	pP = Fn3787(m, b+448, b+432)
	a = m.M
	if pP == 0 {
		goto d
	}
	da = bq
	goto E
eL:
	bq = c8 + 1
	ij = ic
	goto aF
eJ:
	ii = Fn2050(m, ie, bp, h)
	a = m.M
	if ii == 0 {
		goto d
	}
	pN = *(*int32)(unsafe.Add(a, _consts[42]))
	bq = ii
	ij = pN
	goto aF
el:
	im = -2147483648
	goto em
en:
	in = 0
	goto eo
aw:
	qK = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	ip = c + base.I32_trunc_sat_f64_u(qK)
	lS = int64(*(*uint8)(unsafe.Add(a, uint32(ip)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = lS
	pT = *(*int32)(unsafe.Add(a, uint32(ip)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(pT)
	goto ax
ec:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lR
	Fn1767(m, b+1744, b+272)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	pS = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if pS == 7 {
		goto aw
	}
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ee
	goto ax
ay:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ir = base.I32_trunc_sat_f64_u(iV)
	if ir == cV {
		goto l
	}
	is = 0
	if base.B2i32(bL == 7)&base.B2i32(ir == is) == is {
		d8 = bL
		dh = iV
		goto d7
	}
	goto l
ed:
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l9
	Fn1767(m, b+1744, b+192)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bK
	ma = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ma
	if bK == 0 {
		goto l
	}
	bL = bK
	goto ay
ei:
	if ix&8 == 0 {
		goto aQ
	}
	goto l
ee:
	iv = c + pW + br*24 + 8
	goto ef
eg:
	iw = 12
	goto eh
ej:
	iy = aA<<3 + aA&-8 + 8
	goto ek
am:
	qM = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(qM))+4)))
	bA = base.F64_convert_i32_u(p4 & 1)
	goto D
dm:
	mp = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mq
	Fn1767(m, b+1728, b+144)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if p3 != 7 {
		goto do
	}
	goto am
dn:
	if base.B2i32(eh == 0) != 0 {
		bA = base.F64_convert_i32_u(int32(1))
		goto D
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mo
	p1 = Fn3680(m, b+160)
	a = m.M
	bA = base.F64_convert_i32_u(base.B2i32(p1 == 0))
	goto D
dg:
	iE = c + iC
	iF = aB << 3
	*(*float64)(unsafe.Add(a, uint32(iE+iF+aB&-8+8))) = iY
	*(*uint8)(unsafe.Add(a, uint32(iE+aB+iF&-64))) = uint8(bM)
	goto dh
aG:
	qm = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*uint8)(unsafe.Add(a, uint32(qm+int32(uint32(v)>>4)))) = uint8(qd)
	goto h
dl:
	if v&8191 != 0 {
		goto h
	}
	goto aG
dk:
	qg = 0
	qh = *(*int32)(unsafe.Add(a, _consts[54]))
	dc = qh + db*12
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+2)))
	if qi&8 == qg {
		iL = db
		goto eM
	}
	qj = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	iL = qj
eM:
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(dc))))
	ql = base.I32_rem_u_s(v-iL<<13, qk)
	if ql == 0 {
		goto aG
	}
	goto h
	goto h
}
func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b = d + l0
	if l1 < 32769 {
		f = int32(*(*uint16)(unsafe.Add(a, uint32(b+l2>>3*20+l2<<1&14))))
		return f
	}
	c = 2
	e = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l2)>>(uint(c)%32))*20+l2<<(uint(c)%32)&12)))
	return e
}
func Fn2404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bY, b, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var E, j, cd, ce, cf, cg, ch, ci, ad, u, ae, K, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, k, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, l, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, n, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, o, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, p, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, af int32
	var v, ag, L, d5, d6, d7, d8, d9, ea, eb, ec, q, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, N, eu, ev int32
	var ew, r, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, F, w, eQ, eR, eS, eT, eU, eV, ah, x, ai int32
	var O, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, P int32
	var fa, fb, aj, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, ak, y, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, al, z, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, f, fK, fL, fM, s, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, t, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var c, gj, gk, gl, gm, Q, gn, gp, am, gq, gr, an, gs, gt, gu, gv int64
	var gw, gx, ao, ap, gy, gz, gA, gB, gC, gD, gE, gF, aq, gG, gH, gI int64
	var gJ, gK, A, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, ar, as, g3, at, g4, g5, g6, g7, g8, au, g9 int64
	var ha, hb, hc, av, hd, aw, he, hf, hg, hh, hi, hj, hk, hl, ax, hm int64
	var R, ay, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, az, hC, hD, hE, hF, hG, aA, aB, hH, hI, hJ, hK, aC, aD, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, aE, d, hT, hU, hV, hW, hX, hY, hZ int64
	var h0, h1, h2, h3, h4, h5, h6, h7, aF, h8, h9, ia, ib, ic, aG, id int64
	var ie, ig, aH, ih, ii, ij, ik, il, aI, im, in, io, ip, iq, aJ, ir int64
	var is, S, it, aK, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, B, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, iY, iZ, aL, aM, i0, aN, i1, i2, i3, i4, aO, i5, i6 int64
	var i7, i8, i9, ja, jb, jc, jd, aP, je, aQ, jf, jg, aR, jh, ji, aS int64
	var aT, jj, jk, aU, aV, jl, jm, jn, jo, jp, jq, jr, js, jt, aW, ju int64
	var jv, jw, jx, jy, aX, aY, jz, jA, jB, jC, aZ, a0, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, jL, jM, I, jN, jO, jP, jQ, a1, jR, jS, jT, jU int64
	var jV, C, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int64
	var ka, kb, kc, kd, a2, a3, ke, a4, kf, kg, kh, ki, kj, kk, kl, a5 int64
	var km, kn, ko, kp, kq, kr, ks, a6, kt, ku, kv, kw, a7, kx, ky, kz int64
	var kA, kB, a8, kC, kD, kE, kF, a9, kG, ba, bb, kH, kI, kJ, kK, kL int64
	var kM, bc, bd, kN, kO, T, kP, be, kQ, kR, kS, kT, kU, kV, kW, kX int64
	var kY, kZ, k0, k1, k2, bf, bg, k3, k4, k5, k6, bh, bi, k7, k8, k9 int64
	var la, lb, lc, ld, bj, bk, le, lf, lg, lh, bl, bm, li, lj, lk, ll int64
	var lm, bn, ln, lo, lp, lq, lr, bo, bp, bq, ls, lt, lu, lv, br, bs int64
	var lw, lx, ly, lz, U, lA, lB, V, lC, lD, lE, lF, lG, lH, lI, lJ int64
	var lK, lL, lM, lN, lO, lP, bt, lQ, lR, lS, lT, lU, lV, lW, lX, lY int64
	var lZ, l4, l5, bu, l6, l7, l8, l9, ma, mb, mc, md, bv, D, me, mf int64
	var mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv int64
	var bw, bx, mw, by, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI int64
	var bz, mJ, mK, mL, mM, mN, bA, mO, mP, mQ, mR, mS, bB, mT, mU, mV int64
	var mW, bC, mX, mY, bD, mZ, m0, W, m1, bE, m2, m3, m4, m5, m6, m7 int64
	var m8, m9, na, nb, nc, nd, ne, nf, bF, ng, nh, ni, nj, nk, nl, nm int64
	var X, Y, G int64
	var nn, bG, Z, bH, i, no, np, nq, bI, bJ, nr, ns, aa, nt, e, nu float64
	var nv, bK, bL, nw, J, nx, ny, nz, nA, nB, nC, nD, nE, bM, nF, bN float64
	var h, nG, nH, nI, bO, bP, bQ, bR, nJ, nK, nL, nM, nN, bS, nO, g float64
	var bT, bU, bV, nP, nQ, bW, bX, nR, ab, ac, H float64
	_, _, _, _, _, _ = cd, ce, cy, eQ, eR, fm
	bY = m.G0
	b = bY - 5280
	m.G0 = b
	if 33030144 <= uint32(b+3200) {
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(bZ-(b+3200)) < 131073 {
		goto G
	}
	Fn1427(m, b+3200)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
G:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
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
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gk
	Fn2248(m, b+3184, b+2592)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+3192))
	if b2 != 72 {
		goto av
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	nn = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+base.I32_trunc_sat_f64_u(nn))))
	Z = base.F64_convert_i32_u(b4)
aw:
	bH = float64(0)
	if base.F64_gt(Z, bH)|base.F64_lt(Z, bH) == 1 {
		goto H
	}
I:
	gu = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gu
	gv = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gv
ax:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gx
	Fn2284(m, b+5264, b+2496)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ao
	Fn3806(m, b+3136, b+2480, 370808, 1719736)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 0
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gz
	cb = Fn3786(m, b+2464, 370936, 2)
	a = m.M
	if cb != 0 {
		goto ay
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gB
	cc = Fn3786(m, b+2448, 495320, 2)
	a = m.M
	if cc == 0 {
		goto az
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = base.B2i32(j != 72)
	ce = base.B2i32(j&-129 != 67)
	i = float64(0)
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	if j != 72 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 1
	no = *(*float64)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(no))))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(cf)
aC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aq
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if gG != aq {
		goto aD
	}
	np = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.F64_lt(i, np) != 0 {
		goto J
	}
aE:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if Y&-129 != 67 {
		H = ac
		G = Y
		goto f
	}
	t = base.I32_trunc_sat_f64_u(ac)
	f3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if f3 != t {
		goto aF
	}
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = f4
aF:
	f5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if f5 != t {
		goto aG
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = f6
aG:
	f7 = *(*int32)(unsafe.Add(a, _consts[9]))
	if f7 != t {
		goto aH
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = f8
aH:
	f9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if f9 != t {
		goto aI
	}
	ga = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = ga
aI:
	gb = *(*int32)(unsafe.Add(a, _consts[13]))
	if gb != t {
		goto aJ
	}
	gc = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = gc
aJ:
	gd = *(*int32)(unsafe.Add(a, _consts[15]))
	if gd != t {
		goto aK
	}
	ge = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = ge
aK:
	gf = *(*int32)(unsafe.Add(a, _consts[17]))
	if gf != t {
		goto aL
	}
	gg = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = gg
aL:
	gh = *(*int32)(unsafe.Add(a, _consts[19]))
	if gh != t {
		goto aM
	}
	gi = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = gi
aM:
	H = ac
	G = Y
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 5280
	return
a:
	return
H:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = am
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gr
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = am
	Fn2471(m, b+3152, b+2544, b+2528)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gt
	Fn2287(m, b+3168, b+2512)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto ax
aN:
	if Q == 0 {
		goto I
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gp
	b6 = Fn3680(m, b+2560)
	a = m.M
	if b6 == 0 {
		goto I
	}
	goto H
av:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gm
	Fn2465(m, b+5264, b+2576)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bG
	if 1 < uint64(Q+-1) {
		goto aN
	}
	Z = bG
	goto aw
az:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jM
	eP = Fn3786(m, b+1296, 495368, 2)
	a = m.M
	if eP == 0 {
		goto aO
	}
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	w = base.I32_wrap_i64(I)
	eQ = base.B2i32(w != 72)
	eR = base.B2i32(w&-129 != 67)
	h = float64(0)
aP:
	if w != 72 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 1
	nG = *(*float64)(unsafe.Add(a, uint32(l1)))
	eS = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(nG))))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(eS)
aR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = a1
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if jR != a1 {
		goto aS
	}
	nH = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.F64_lt(h, nH) != 0 {
		goto K
	}
aT:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	X = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if X&-129 != 67 {
		H = ab
		G = X
		goto f
	}
	s = base.I32_trunc_sat_f64_u(ab)
	fN = *(*int32)(unsafe.Add(a, _consts[5]))
	if fN != s {
		goto aU
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = fO
aU:
	fP = *(*int32)(unsafe.Add(a, _consts[7]))
	if fP != s {
		goto aV
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = fQ
aV:
	fR = *(*int32)(unsafe.Add(a, _consts[9]))
	if fR != s {
		goto aW
	}
	fS = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fS
aW:
	fT = *(*int32)(unsafe.Add(a, _consts[11]))
	if fT != s {
		goto aX
	}
	fU = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fU
aX:
	fV = *(*int32)(unsafe.Add(a, _consts[13]))
	if fV != s {
		goto aY
	}
	fW = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = fW
aY:
	fX = *(*int32)(unsafe.Add(a, _consts[15]))
	if fX != s {
		goto aZ
	}
	fY = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fY
aZ:
	fZ = *(*int32)(unsafe.Add(a, _consts[17]))
	if fZ != s {
		goto a0
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = f0
a0:
	f1 = *(*int32)(unsafe.Add(a, _consts[19]))
	if f1 != s {
		goto a1
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = f2
a1:
	H = ab
	G = X
	goto f
aB:
	gC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gD
	Fn2465(m, b+5264, b+2432)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gF
	goto aC
J:
	if j != 72 {
		goto a2
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto L
	}
	u = base.I32_trunc_sat_f64_u(i)
a3:
	if 2147483646 < uint32(u) {
		goto M
	}
	if base.F64_ne(i, base.F64_convert_i32_u(u)) != 0 {
		goto M
	}
	nq = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = base.I32_trunc_sat_f64_u(nq)
	K = E + ae
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cj) <= uint32(u) {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(ck) <= uint32(u) {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	A = *(*int64)(unsafe.Add(a, uint32(E+cl+u<<3)))
	if A == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(A) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = A
i:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = g3
	if base.I32_wrap_i64(as) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(ae)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = at
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = g4
	Fn2157(m, b+5264, b+2288, u)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = g6
a5:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = g8
j:
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(au+-1) {
		goto a6
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l3)))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4692253420147441664
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	az = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = az
	if hB&4294967167 != az {
		goto P
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hF
	cv = Fn3787(m, b+2128, b+2112)
	a = m.M
	if cv == 0 {
		goto P
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if hG&4294967167 != 67 {
		goto a7
	}
	aA = 4692253282708488192
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aB
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aB
	Fn3780(m, b+5264, b+2064, b+2048)
	a = m.M
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hK
a8:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hQ
d:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jK
	nF = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	bN = base.F64_add(nF, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = bN
	i = bN
	goto aA
aD:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gK
	ch = Fn3800(m, b+2416, b+2400)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != -1 {
		goto aE
	}
	goto J
h:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ar
	goto i
a2:
	if j&-129 != 67 {
		goto a9
	}
	gR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gU
	Fn1679(m, b+5264, b+2352, b+2336)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gW
	goto j
L:
	if base.F64_gt(i, float64(0)) != 0 {
		goto ba
	}
	ad = 0
bb:
	u = ad
	goto a3
ba:
	ad = -1
	goto bb
M:
	gL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gO
	Fn2471(m, b+5264, b+2320, b+2304)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gQ
	goto j
a4:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto i
a9:
	gX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g0
	Fn2471(m, b+5264, b+2384, b+2368)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = g2
	goto j
N:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hc
	cr = Fn3786(m, b+2256, 495328, 1)
	a = m.M
	if cr == 0 {
		goto bc
	}
	av = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4692253420147441664
	R = av
bd:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if ay&4294967167 != 67 {
		goto be
	}
	if R&4294967167 != 67 {
		goto k
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hq
	Fn3780(m, b+5264, b+2160, b+2144)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hs
Q:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hA
	goto d
a6:
	if au == 0 {
		goto O
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ha
	cq = Fn3680(m, b+2272)
	a = m.M
	if cq == 0 {
		goto O
	}
	goto N
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4692253557586395136
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	aw = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aw
	if hd&4294967167 != aw {
		goto R
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hh
	cs = Fn3787(m, b+2240, b+2224)
	a = m.M
	if cs == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4692253695025348608
bf:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ax
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hm
	R = ax
	goto bd
R:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hj
	Fn2479(m, b+5264, b+2208)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hl
	goto bf
k:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hw
	Fn1593(m, b+5264, b+2192, b+2176)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hy
	goto Q
be:
	if ay != 1 {
		goto k
	}
	if R != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	nr = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	ns = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_add(nr, ns)
	goto Q
P:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hS
	cx = Fn3786(m, b+2032, 495352, 1)
	a = m.M
	if cx == 0 {
		goto bg
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aE
	aa = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = aa
	nt = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = aa
	d = aE
bh:
	cy = base.B2i32(d&-129 != 67)
	if d&-129 != 67 {
		goto S
	}
	k = base.I32_trunc_sat_f64_u(e)
	cz = *(*int32)(unsafe.Add(a, _consts[5]))
	if cz != k {
		goto bi
	}
	cA = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = cA
bi:
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	if cB != k {
		goto bj
	}
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = cC
bj:
	cD = *(*int32)(unsafe.Add(a, _consts[9]))
	if cD != k {
		goto bk
	}
	cE = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = cE
bk:
	cF = *(*int32)(unsafe.Add(a, _consts[11]))
	if cF != k {
		goto bl
	}
	cG = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = cG
bl:
	cH = *(*int32)(unsafe.Add(a, _consts[13]))
	if cH != k {
		goto bm
	}
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = cI
bm:
	cJ = *(*int32)(unsafe.Add(a, _consts[15]))
	if cJ != k {
		goto bn
	}
	cK = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = cK
bn:
	cL = *(*int32)(unsafe.Add(a, _consts[17]))
	if cL != k {
		goto bo
	}
	cM = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = cM
bo:
	cN = *(*int32)(unsafe.Add(a, _consts[19]))
	if cN != k {
		goto S
	}
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = cO
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = e
	if j != 72 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	cP = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(nt))))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(cP)
bq:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if hX != 1 {
		goto T
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if hY != 1 {
		goto T
	}
	nu = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	nv = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_lt(nu, nv) != 0 {
		goto U
	}
e:
	if d&-129 != 67 {
		goto V
	}
	p = base.I32_trunc_sat_f64_u(e)
	dP = *(*int32)(unsafe.Add(a, _consts[5]))
	if dP != p {
		goto br
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = dQ
br:
	dR = *(*int32)(unsafe.Add(a, _consts[7]))
	if dR != p {
		goto bs
	}
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = dS
bs:
	dT = *(*int32)(unsafe.Add(a, _consts[9]))
	if dT != p {
		goto bt
	}
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = dU
bt:
	dV = *(*int32)(unsafe.Add(a, _consts[11]))
	if dV != p {
		goto bu
	}
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = dW
bu:
	dX = *(*int32)(unsafe.Add(a, _consts[13]))
	if dX != p {
		goto bv
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = dY
bv:
	dZ = *(*int32)(unsafe.Add(a, _consts[15]))
	if dZ != p {
		goto bw
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = d0
bw:
	d1 = *(*int32)(unsafe.Add(a, _consts[17]))
	if d1 != p {
		goto bx
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = d2
bx:
	d3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if d3 != p {
		goto V
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = d4
V:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = e
	if j != 72 {
		goto by
	}
	if d != 1 {
		goto l
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto W
	}
	v = base.I32_trunc_sat_f64_u(e)
bz:
	if 2147483646 < uint32(v) {
		goto X
	}
	if base.F64_ne(e, base.F64_convert_i32_u(v)) != 0 {
		goto X
	}
	nA = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = base.I32_trunc_sat_f64_u(nA)
	L = E + ag
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(d5) <= uint32(v) {
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(d6) <= uint32(v) {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	B = *(*int64)(unsafe.Add(a, uint32(E+d7+v<<3)))
	if B == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(B) {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = B
n:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aM
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = i0
	if base.I32_wrap_i64(aM) != 0 {
		goto bB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(ag)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aN
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = i1
	Fn2157(m, b+3072, b+1680, v)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
bB:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = i3
o:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4692253832464302080
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	aO = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aO
	if i4&4294967167 != aO {
		goto Y
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = i8
	ec = Fn3787(m, b+1664, b+1648)
	a = m.M
	if ec == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = aa
	if d&-129 != 67 {
		goto Z
	}
	q = base.I32_trunc_sat_f64_u(e)
	ed = *(*int32)(unsafe.Add(a, _consts[5]))
	if ed != q {
		goto bC
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = ee
bC:
	ef = *(*int32)(unsafe.Add(a, _consts[7]))
	if ef != q {
		goto bD
	}
	eg = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = eg
bD:
	eh = *(*int32)(unsafe.Add(a, _consts[9]))
	if eh != q {
		goto bE
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ei
bE:
	ej = *(*int32)(unsafe.Add(a, _consts[11]))
	if ej != q {
		goto bF
	}
	ek = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = ek
bF:
	el = *(*int32)(unsafe.Add(a, _consts[13]))
	if el != q {
		goto bG
	}
	em = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = em
bG:
	en = *(*int32)(unsafe.Add(a, _consts[15]))
	if en != q {
		goto bH
	}
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = eo
bH:
	ep = *(*int32)(unsafe.Add(a, _consts[17]))
	if ep != q {
		goto bI
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = eq
bI:
	er = *(*int32)(unsafe.Add(a, _consts[19]))
	if er != q {
		goto Z
	}
	es = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = es
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = e
	i9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d
	Fn2467(m, b+5264, b+1632, b+1616, b+1600)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aP
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = je
	N = base.I32_wrap_i64(aP)
	if N < 6 {
		goto p
	}
	nB = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nB) == 0) != 0 {
		goto p
	}
	if N|128 == 195 {
		goto p
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aQ
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jg
	aR = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aQ
	Fn1765(m, b+3024, b+1584, b+1568)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
bJ:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aS
	aT = 4692253282708488192
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aS
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jk
	Fn1710(m, b+3008, b+1552, b+1536)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if aV&4294967167 != 67 {
		goto bK
	}
	if aU&4294967167 != 67 {
		goto q
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jo
	Fn3780(m, b+5264, b+1488, b+1472)
	a = m.M
bL:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	nE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	aW = jt
	bM = nE
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = bM
	if d&-129 != 67 {
		goto aa
	}
	r = base.I32_trunc_sat_f64_u(e)
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	if ex != r {
		goto bN
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = ey
bN:
	ez = *(*int32)(unsafe.Add(a, _consts[7]))
	if ez != r {
		goto bO
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = eA
bO:
	eB = *(*int32)(unsafe.Add(a, _consts[9]))
	if eB != r {
		goto bP
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = eC
bP:
	eD = *(*int32)(unsafe.Add(a, _consts[11]))
	if eD != r {
		goto bQ
	}
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = eE
bQ:
	eF = *(*int32)(unsafe.Add(a, _consts[13]))
	if eF != r {
		goto bR
	}
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = eG
bR:
	eH = *(*int32)(unsafe.Add(a, _consts[15]))
	if eH != r {
		goto bS
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = eI
bS:
	eJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if eJ != r {
		goto bT
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = eK
bT:
	eL = *(*int32)(unsafe.Add(a, _consts[19]))
	if eL != r {
		goto aa
	}
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = eM
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	if base.I32_wrap_i64(d) == 1 {
		goto d
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jv
	Fn1523(m, b+5264, b+1456)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jx
	goto d
a7:
	aC = 4692253282708488192
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aD
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aD
	Fn1593(m, b+5264, b+2096, b+2080)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hO
	goto a8
bg:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = is
	Fn2480(m, b+5264, b+1376)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = S
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = it
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if aK&4294967167 != 67 {
		goto bU
	}
	if S&4294967167 != 67 {
		goto r
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ix
	Fn3780(m, b+5264, b+1328, b+1312)
	a = m.M
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iz
ab:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iH
	goto d
bp:
	hT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hU
	Fn2465(m, b+5264, b+2016)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hW
	goto bq
U:
	if d&-129 != 67 {
		goto ac
	}
	l = base.I32_trunc_sat_f64_u(e)
	cT = *(*int32)(unsafe.Add(a, _consts[5]))
	if cT != l {
		goto bV
	}
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = cU
bV:
	cV = *(*int32)(unsafe.Add(a, _consts[7]))
	if cV != l {
		goto bW
	}
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = cW
bW:
	cX = *(*int32)(unsafe.Add(a, _consts[9]))
	if cX != l {
		goto bX
	}
	cY = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = cY
bX:
	cZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if cZ != l {
		goto bY
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = c0
bY:
	c1 = *(*int32)(unsafe.Add(a, _consts[13]))
	if c1 != l {
		goto bZ
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = c2
bZ:
	c3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c3 != l {
		goto b0
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = c4
b0:
	c5 = *(*int32)(unsafe.Add(a, _consts[17]))
	if c5 != l {
		goto b1
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = c6
b1:
	c7 = *(*int32)(unsafe.Add(a, _consts[19]))
	if c7 != l {
		goto ac
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = c8
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = e
	h3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	Fn2396(m, b+3056, b+1968, b+1952)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = h7
	Fn2402(m, b+2912, b+1936)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if aF != 1 {
		goto b2
	}
	if base.F64_eq(bK, float64(0)) != 0 {
		goto e
	}
ad:
	if d&-129 != 67 {
		goto ae
	}
	n = base.I32_trunc_sat_f64_u(e)
	db = *(*int32)(unsafe.Add(a, _consts[5]))
	if db != n {
		goto b3
	}
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = dc
b3:
	dd = *(*int32)(unsafe.Add(a, _consts[7]))
	if dd != n {
		goto b4
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = de
b4:
	df = *(*int32)(unsafe.Add(a, _consts[9]))
	if df != n {
		goto b5
	}
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = dg
b5:
	dh = *(*int32)(unsafe.Add(a, _consts[11]))
	if dh != n {
		goto b6
	}
	di = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = di
b6:
	dj = *(*int32)(unsafe.Add(a, _consts[13]))
	if dj != n {
		goto b7
	}
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = dk
b7:
	dl = *(*int32)(unsafe.Add(a, _consts[15]))
	if dl != n {
		goto b8
	}
	dm = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = dm
b8:
	dn = *(*int32)(unsafe.Add(a, _consts[17]))
	if dn != n {
		goto b9
	}
	do = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = do
b9:
	dp = *(*int32)(unsafe.Add(a, _consts[19]))
	if dp != n {
		goto ae
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = dq
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = e
	h8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	Fn2396(m, b+3056, b+1920, b+1904)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ic
	Fn2402(m, b+2896, b+1888)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if aG != 1 {
		goto ca
	}
	if base.F64_eq(bL, float64(230)) != 0 {
		goto e
	}
af:
	if d&-129 != 67 {
		goto ag
	}
	o = base.I32_trunc_sat_f64_u(e)
	dt = *(*int32)(unsafe.Add(a, _consts[5]))
	if dt != o {
		goto cb
	}
	du = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = du
cb:
	dv = *(*int32)(unsafe.Add(a, _consts[7]))
	if dv != o {
		goto cc
	}
	dw = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = dw
cc:
	dx = *(*int32)(unsafe.Add(a, _consts[9]))
	if dx != o {
		goto cd
	}
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = dy
cd:
	dz = *(*int32)(unsafe.Add(a, _consts[11]))
	if dz != o {
		goto ce
	}
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = dA
ce:
	dB = *(*int32)(unsafe.Add(a, _consts[13]))
	if dB != o {
		goto cf
	}
	dC = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = dC
cf:
	dD = *(*int32)(unsafe.Add(a, _consts[15]))
	if dD != o {
		goto cg
	}
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = dE
cg:
	dF = *(*int32)(unsafe.Add(a, _consts[17]))
	if dF != o {
		goto ch
	}
	dG = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dG
ch:
	dH = *(*int32)(unsafe.Add(a, _consts[19]))
	if dH != o {
		goto ag
	}
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = dI
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = e
	id = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	Fn2396(m, b+5248, b+1872, b+1856)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4679239875398991872
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aH
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if ih != aH {
		goto ci
	}
	nw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if base.F64_gt(nw, float64(65535)) == 0 {
		goto ah
	}
	J = float64(2)
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = J
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aI
	if d != aI {
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_add(e, J)
ck:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = iq
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aJ
	nx = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	e = nx
	d = aJ
	goto bh
T:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = h2
	cR = Fn3800(m, b+2000, b+1984)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != -1 {
		goto e
	}
	goto U
b2:
	if base.I32_wrap_i64(aF) != 1 {
		goto ad
	}
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto e
	}
	goto ad
ca:
	if base.I32_wrap_i64(aG) != 1 {
		goto af
	}
	if base.I32_trunc_sat_f64_u(bL) == 230 {
		goto e
	}
	goto af
ah:
	J = float64(1)
	goto ai
ci:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = il
	dK = Fn3800(m, b+1840, b+1824)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK != 1 {
		goto ah
	}
	J = float64(2)
	goto ai
cj:
	im = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ip
	Fn1593(m, b+3040, b+1808, b+1792)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto ck
r:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iD
	Fn1593(m, b+5264, b+1360, b+1344)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iF
	goto ab
bU:
	if aK != 1 {
		goto r
	}
	if S != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	ny = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	nz = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_add(ny, nz)
	goto ab
m:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aL
	goto n
l:
	iU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = iX
	Fn2471(m, b+5264, b+1744, b+1728)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iZ
	goto o
by:
	if d != 1 {
		goto l
	}
	if j&-129 != 67 {
		goto l
	}
	iO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iR
	Fn1679(m, b+5264, b+1776, b+1760)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iT
	goto o
W:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cl
	}
	af = 0
cm:
	v = af
	goto bz
cl:
	af = -1
	goto cm
X:
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = iL
	Fn2471(m, b+5264, b+1712, b+1696)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iN
	goto o
bA:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto n
Y:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if jy&4294967167 != 67 {
		goto cn
	}
	aX = 4692253557586395136
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aX
	aY = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aY
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aY
	Fn3780(m, b+5264, b+1408, b+1392)
	a = m.M
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jC
co:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jI
	goto d
p:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ji
	goto bJ
q:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = js
	Fn1593(m, b+5264, b+1520, b+1504)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto bL
bK:
	if aV != 1 {
		goto q
	}
	if aU != 1 {
		goto q
	}
	nC = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	nD = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	aW = 1
	bM = base.F64_add(nC, nD)
	goto bM
cn:
	aZ = 4692253557586395136
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aZ
	a0 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a0
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a0
	Fn1593(m, b+5264, b+1440, b+1424)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jG
	goto co
aO:
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bF+-1) {
		goto cp
	}
	bW = *(*float64)(unsafe.Add(a, uint32(l3)))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto s
	}
aj:
	nk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nl
	Fn2480(m, b+5264, b)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
cq:
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	nR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	H = nR
	G = nm
	goto f
aQ:
	jN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jO
	Fn2465(m, b+5264, b+1280)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jQ
	goto aR
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = h
	if w != 72 {
		goto cr
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	x = base.I32_trunc_sat_f64_u(h)
cs:
	if 2147483646 < uint32(x) {
		goto al
	}
	if base.F64_ne(h, base.F64_convert_i32_u(x)) != 0 {
		goto al
	}
	nI = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = base.I32_trunc_sat_f64_u(nI)
	O = F + ai
	eW = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(eW) <= uint32(x) {
		goto t
	}
	eX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(eX) <= uint32(x) {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	C = *(*int64)(unsafe.Add(a, uint32(F+eY+x<<3)))
	if C == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(C) {
		goto ct
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = C
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = a3
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ke
	if base.I32_wrap_i64(a3) != 0 {
		goto cu
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(ai)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a4
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kf
	Fn2157(m, b+5264, b+1136, x)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kh
cu:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kj
v:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kl
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(a5+-1) {
		goto cv
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l3)))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto w
	}
cw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4692253832464302080
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	bt = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bt
	if lP&4294967167 != bt {
		goto am
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lT
	fl = Fn3787(m, b+1104, b+1088)
	a = m.M
	if fl == 0 {
		goto am
	}
	bS = base.F64_add(h, float64(-1))
	if base.F64_ge(bS, float64(0)) == 0 {
		goto an
	}
	nO = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = base.I32_trunc_sat_f64_u(nO)
	y = F + ak
	g = bS
cx:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = g
	fm = base.B2i32(I&4294967295 != 195)
	if I&4294967295 != 195 {
		goto ao
	}
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(g, base.F64_convert_i32_s(fn)) == 0 {
		goto ao
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(g))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(fo)
cy:
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l5
	Fn2402(m, b+2656, b+1040)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if bu != 1 {
		goto cz
	}
	if base.F64_ne(bT, float64(0)) != 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = g
	if w != 72 {
		goto cA
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	z = base.I32_trunc_sat_f64_u(g)
cB:
	if 2147483646 < uint32(z) {
		goto aq
	}
	if base.F64_ne(g, base.F64_convert_i32_u(z)) != 0 {
		goto aq
	}
	fv = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(fv) <= uint32(z) {
		goto z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(fw) <= uint32(z) {
		goto z
	}
	fx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	D = *(*int64)(unsafe.Add(a, uint32(F+fx+z<<3)))
	if D == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(D) {
		goto cC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = D
A:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bx
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = mw
	if base.I32_wrap_i64(bx) != 0 {
		goto cD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(ak)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = by
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mx
	Fn2157(m, b+5264, b+880, z)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = mz
cD:
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mB
B:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = mD
cE:
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = mF
	fC = Fn3786(m, b+864, 495328, 1)
	a = m.M
	if fC != 0 {
		goto c
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mH
	fD = Fn3786(m, b+848, 495464, 1)
	a = m.M
	if fD != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4692255756609650688
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	bz = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bz
	if mI&4294967167 != bz {
		goto cF
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mM
	fE = Fn3787(m, b+832, b+816)
	a = m.M
	if fE != 0 {
		goto c
	}
cF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4692255894048604160
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	bA = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bA
	if mN&4294967167 != bA {
		goto cG
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mR
	fF = Fn3787(m, b+800, b+784)
	a = m.M
	if fF != 0 {
		goto c
	}
cG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4692256031487557632
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	bB = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bB
	if mS&4294967167 != bB {
		goto cH
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mW
	fG = Fn3787(m, b+768, b+752)
	a = m.M
	if fG != 0 {
		goto c
	}
cH:
	bC = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bC
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = mY
	bD = 4692256168926511104
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bC
	fH = Fn3804(m, b+736, b+720)
	a = m.M
	if fH != 0 {
		goto c
	}
am:
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = m0
	Fn2479(m, b+5264, b+704)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = W
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = m1
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if bE&4294967167 != 67 {
		goto cI
	}
	if W&4294967167 != 67 {
		goto C
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = m5
	Fn3780(m, b+5264, b+656, b+640)
	a = m.M
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = m7
	f = b + 3136
b:
	ne = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = nf
c:
	h = base.F64_add(h, float64(1))
	goto aP
aS:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jV
	eU = Fn3800(m, b+1264, b+1248)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU != -1 {
		goto aT
	}
	goto K
t:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = a2
	goto u
cr:
	if w&-129 != 67 {
		goto cJ
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j5
	Fn1679(m, b+5264, b+1200, b+1184)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = j7
	goto v
ak:
	if base.F64_gt(h, float64(0)) != 0 {
		goto cK
	}
	ah = 0
cL:
	x = ah
	goto cs
cK:
	ah = -1
	goto cL
al:
	jW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jZ
	Fn2471(m, b+5264, b+1168, b+1152)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = j1
	goto v
ct:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto u
cJ:
	j8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kb
	Fn2471(m, b+5264, b+1232, b+1216)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kd
	goto v
w:
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kp
	e4 = Fn3786(m, b+624, 495352, 1)
	a = m.M
	if e4 != 0 {
		goto ar
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kr
	e5 = Fn3786(m, b+608, 495376, 1)
	a = m.M
	if e5 != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4692254244781162496
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	a6 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = a6
	if ks&4294967167 != a6 {
		goto g
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kw
	e6 = Fn3787(m, b+592, b+576)
	a = m.M
	if e6 == 0 {
		goto g
	}
ar:
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = a7
	kx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ky
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_add(h, float64(1))
	kz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	Fn2403(m, b+5264, b+560, b+544)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if 1 < uint64(a8+-1) {
		goto cM
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto as
	}
g:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k1
	fd = Fn3786(m, b+368, 495392, 1)
	a = m.M
	if fd == 0 {
		goto cN
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if k2&4294967167 != 67 {
		goto cO
	}
	bf = 4692254519659069440
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bf
	bg = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bg
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	Fn3780(m, b+5264, b+320, b+304)
	a = m.M
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = k6
	f = b + 3152
	goto b
cv:
	if a5 == 0 {
		goto w
	}
	km = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kn
	e3 = Fn3680(m, b+1120)
	a = m.M
	if e3 != 0 {
		goto cw
	}
	goto w
as:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kF
	Fn2480(m, b+5264, b+512)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = a9
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kG
	P = base.I32_wrap_i64(a9)
	if P < 6 {
		goto D
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.B2i32(P == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nJ) == 0) != 0 {
		goto D
	}
	if P|128 == 195 {
		goto D
	}
	ba = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bb
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	Fn1765(m, b+5264, b+496, b+480)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kK
cP:
	bc = 4692253832464302080
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bc
	bd = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bd
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	Fn1710(m, b+5264, b+464, b+448)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = T
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kP
	be = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if be&4294967167 != 67 {
		goto cQ
	}
	if T&4294967167 != 67 {
		goto E
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kT
	aj = b + 3056
	Fn3780(m, aj, b+400, b+384)
	a = m.M
	f = aj
	goto b
cM:
	if a8 == 0 {
		goto g
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kD
	e8 = Fn3680(m, b+528)
	a = m.M
	if e8 == 0 {
		goto g
	}
	goto as
D:
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kM
	goto cP
E:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kX
	Fn1593(m, b+5264, b+432, b+416)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kZ
	f = b + 3056
	goto b
cQ:
	if be != 1 {
		goto E
	}
	if T != 1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	nK = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	nL = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_add(nK, nL)
	f = b + 3056
	goto b
cN:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lc
	ff = Fn3786(m, b+288, 495416, 1)
	a = m.M
	if ff == 0 {
		goto cR
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if ld&4294967167 != 67 {
		goto cS
	}
	bj = 4692254931975929856
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bj
	bk = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bk
	le = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	Fn3780(m, b+5264, b+240, b+224)
	a = m.M
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = lh
	f = b + 3152
	goto b
cO:
	bh = 4692254519659069440
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bh
	bi = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bi
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	Fn1593(m, b+5264, b+352, b+336)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = la
	f = b + 3152
	goto b
cR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4692255206853836800
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	bn = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bn
	if lm&4294967167 == bn {
		goto cT
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	U = ln
cU:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lB
	Fn2480(m, b+5264, b+112)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = V
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = lC
	if U&4294967167 != 67 {
		goto cV
	}
	if V&4294967167 != 67 {
		goto F
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lG
	Fn3780(m, b+5264, b+64, b+48)
	a = m.M
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = lI
	f = b + 3136
	goto b
cS:
	bl = 4692254931975929856
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bl
	bm = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bm
	li = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	Fn1593(m, b+5264, b+272, b+256)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ll
	f = b + 3152
	goto b
cT:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lr
	fh = Fn3787(m, b+208, b+192)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if fh == 0 {
		U = bo
		goto cU
	}
	if bo&4294967167 == 67 {
		bp = 4692255344292790272
		*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bp
		bq = 67
		*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bq
		ls = *(*int64)(unsafe.Add(a, uint32(b)+3120))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = ls
		lt = *(*int64)(unsafe.Add(a, uint32(b)+3128))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = lt
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
		Fn3780(m, b+5264, b+144, b+128)
		a = m.M
		lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
		*(*int64)(unsafe.Add(a, uint32(b)+3160)) = lu
		lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
		*(*int64)(unsafe.Add(a, uint32(b)+3152)) = lv
		f = b + 3152
		goto b
	}
	br = 4692255344292790272
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = br
	bs = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bs
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	Fn1593(m, b+5264, b+176, b+160)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = lz
	f = b + 3152
	goto b
F:
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lM
	Fn1593(m, b+5264, b+96, b+80)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = lO
	f = b + 3136
	goto b
cV:
	if U != 1 {
		goto F
	}
	if V != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	nM = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	nN = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_add(nM, nN)
	f = b + 3136
	goto b
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	goto cE
ao:
	lU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lX
	Fn2462(m, b+5264, b+1072, b+1056)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = lZ
	goto cy
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = g
	if I&4294967295 != 195 {
		goto at
	}
	fr = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(g, base.F64_convert_i32_s(fr)) == 0 {
		goto at
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(g))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(fs)
cW:
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = md
	Fn2402(m, b+2640, b+992)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if bv != 1 {
		goto cX
	}
	if base.F64_eq(bU, float64(230)) != 0 {
		goto y
	}
au:
	bV = base.F64_add(g, float64(-1))
	if base.F64_ge(bV, float64(0)) != 0 {
		g = bV
		goto cx
	}
	goto an
cz:
	if base.I32_wrap_i64(bu) != 1 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(bT) == 0 {
		goto y
	}
	goto x
at:
	l6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l9
	Fn2462(m, b+5264, b+1024, b+1008)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = mb
	goto cW
cX:
	if base.I32_wrap_i64(bv) != 1 {
		goto au
	}
	if base.I32_trunc_sat_f64_u(bU) == 230 {
		goto y
	}
	goto au
z:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bw
	goto A
cA:
	if w&-129 != 67 {
		goto cY
	}
	mk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mn
	Fn1679(m, b+5264, b+944, b+928)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mp
	goto B
ap:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cZ
	}
	al = 0
c0:
	z = al
	goto cB
cZ:
	al = -1
	goto c0
aq:
	me = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mh
	Fn2471(m, b+5264, b+912, b+896)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mj
	goto B
cC:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto A
cY:
	mq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mt
	Fn2471(m, b+5264, b+976, b+960)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mv
	goto B
C:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = nb
	Fn1593(m, b+5264, b+688, b+672)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = nd
	f = b + 3136
	goto b
cI:
	if bE != 1 {
		goto C
	}
	if W != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	nP = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_add(nP, nQ)
	f = b + 3136
	goto b
s:
	ni = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nj
	Fn2479(m, b+5264, b+16)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto cq
cp:
	if bF == 0 {
		goto aj
	}
	ng = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nh
	fK = Fn3680(m, b+32)
	a = m.M
	if fK == 0 {
		goto aj
	}
	goto s
	goto s
}

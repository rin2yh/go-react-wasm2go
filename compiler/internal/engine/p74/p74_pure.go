package p74

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p73"
	"unsafe"
)

func Fn557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) {
	a := m.M
	var cd, b, ce, cf, Z, aa, cg, ab, ac, ch, d, G, v, ci, ad, cj int32
	var ae, ck, af, cl, ag, cm, H, I, cn, ah, co, cp, cq, ai, cr, cs int32
	var ct, cu, cv, cw, aj, ak, cx, cy, cz, cA, al, cB, cC, cD, cE, cF int32
	var am, j, cG, an, cH, cI, cJ, cK, cL, k, cM, h, ao, cN, J, ap int32
	var K, aq, cO, cP, cQ, i, cR, cS, cT, cU, cV, ar, l, cW, as, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, at, n, dm, au, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, av, dy, aw, ax, dz, ay, L, dA, dB int32
	var dC, dD, az, dE, aA, aB, N, dF, dG, w, O, f, aC, o, dH, aD int32
	var dI, dJ, dK, P, aE, p, aF, dL, dM, dN int32
	var c, dO, dP, q, aG, dQ, aH, dR, dS, dT, aI, aJ, aK, dU, dV, dW int64
	var aL, dX, aM, dY, aN, dZ, d0, d1, d2, d3, d4, d5, x, aO, aP, s int64
	var d6, d7, d8, d9, aQ, ea, eb, ec, ed, ee, y, ef, eg, eh, ei, ej int64
	var ek, g, aR, el, em, z, aS, aT, aU, en, eo, ep, eq, er, es, et int64
	var eu, ev, ew, ex, ey, ez, aV, aW, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, aX, eL, eM, aY, eN, eO, eP, eQ, eR, eS, eT, aZ, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, Q, R, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, a0, t, fh, fi, fj, a1, a2, a3 int64
	var A, fk, fl, a4, fm, fn, fo, fp, fq, fr, a5, fs, ft, a6, fu, fv int64
	var fw, fx, fy, fz, fA, a7, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, S, T, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	var fZ, f0, a8, a9, ba, f1, f2, f3, f4, f5, bb, f6, bc, f7, bd, f8 int64
	var f9, ga, gb, gc, be, bf, gd, ge, gf, gg, gh, gi, bg, gj, gk, gl int64
	var gm, gn, bh, bi, gp, gq, gr, gs, gt, gu, bj, B, gv, gw, gx, bk int64
	var gy, gz, bl, gA, gB, bm, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var bn, gM, gN, gO, gP, gQ, bo, gR, gS, gT, gU, gV, gW, gX, bp, gY int64
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, U, V, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, bq, hl, hm, br, hn, ho, hp, hq int64
	var hr, bs, bt, bu, hs, ht, hu, hv, hw, hx, hy, hz, bv, hA, hB, hC int64
	var hD, bw, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, bx, by, hO, hP int64
	var hQ, hR, hS, hT, hU, hV, bz, bA, hW, hX, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, bB, bC, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int64
	var ij, bD, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int64
	var iy, iz, iA, bE, iB, iC, iD, iE, iF, iG, iH, iI, iJ int64
	var r, iK, iL, iM, iN, iO, iP, iQ, bF, C, e, iR, W, iS, u, iT float64
	var X, iU, iV, Y, iW, bG, bH, bI, bJ, iX, iY, bK, bL, D, bM, iZ float64
	var bN, bO, bP, bQ, bR, bS, i0, i1, i2, i3, i4, i5, bT, bU, bV, i6 float64
	var i7, i8, bW, bX, bY, i9, bZ, b0, ja, b1, jb, jc, jd, b2, b3, je float64
	var jf, b4, b5, b6, E, jg, jh, ji, jj, jk, F, b7, b8, jl, jm, jn float64
	var b9, ca, cb, cc, jo, jp, jq, jr, js float64
	_, _, _, _ = ci, cn, cq, cN
	cd = m.G0
	b = cd - 4512
	m.G0 = b
	if 33030144 <= uint32(b+2448) {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ce-(b+2448)) < 131073 {
		goto q
	}
	Fn8678(m, b+2448)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
q:
	c = 0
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
	dO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dP
	r = *(*float64)(unsafe.Add(a, uint32(l8)))
	q = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if q != 1 {
		goto W
	}
	if base.F64_eq(r, float64(16)) != 0 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(l1)
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = ab + l1
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+48)))
	iL = *(*float64)(unsafe.Add(a, uint32(ac)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aH
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dR
	Fn10157(m, b+4496, b+1888, 125360, 2694984)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dT
	d = ab
X:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aI
	if q != 1 {
		goto Y
	}
	if base.F64_eq(r, float64(16)) != 0 {
		goto t
	}
	if base.F64_eq(r, float64(10)) != 0 {
		goto u
	}
	if base.F64_eq(r, float64(8)) != 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(l1)
	ag = d + l1
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+64)))
	iP = *(*float64)(unsafe.Add(a, uint32(ag)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aN
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dZ
	Fn10157(m, b+4496, b+1856, 125392, 2695272)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d1
Z:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d3
	H = b + 2368
aa:
	d4 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d5
	I = b + 2384
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = x
	aO = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aO
	s = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	cn = base.B2i32(s == x)
	if s == x {
		goto ac
	}
	if s != 7 {
		goto x
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(l9)))
	if base.I32_trunc_sat_f64_u(iQ) != 0 {
		goto x
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 9218868437227405312
ad:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d9
	ah = d + l1
	bF = float64(0)
	C = bF
	e = bF
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aQ
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if ea != aQ {
		goto af
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if base.F64_lt(C, iR) != 0 {
		goto y
	}
g:
	b7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if by != 1 {
		goto ag
	}
	if bx != 1 {
		goto d
	}
	if base.F64_ne(b7, b8) != 0 {
		goto d
	}
	f = d
c:
	ie = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ig
	aC = 2
	Fn9120(m, b+4496, aC)
	a = m.M
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ii
	jo = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	o = f + base.I32_trunc_sat_f64_u(jo)
	dH = 7
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(dH)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 0
	jp = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = jp
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(ij)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	if aD != 0 {
		goto ah
	}
	dI = Fn10115(m, 125600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(dI)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bD
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = im
	Fn9394(m, b+4496, b+976, 2102784, b+960)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
ai:
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dK == 0 {
		goto aj
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iq
	Fn10004(m, l0, b+944, b+928)
	a = m.M
b:
	m.G0 = b + 4512
	return
a:
	return
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(l1)
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Z + l1
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+48)))
	iK = *(*float64)(unsafe.Add(a, uint32(aa)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aG
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dQ
	Fn10157(m, b+2352, b+1872, 125352, 2694912)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d = Z
	goto X
W:
	if base.I32_wrap_i64(q) != 1 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(r) != 16 {
		goto s
	}
	goto r
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(l1)
	af = d + l1
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(af)+64)))
	iO = *(*float64)(unsafe.Add(a, uint32(af)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aM
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dY
	Fn10157(m, b+2304, b+1840, 125384, 2695200)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto Z
z:
	if v != 1 {
		goto w
	}
	if G != 8 {
		goto w
	}
	goto v
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(l1)
	ae = d + l1
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+64)))
	iN = *(*float64)(unsafe.Add(a, uint32(ae)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aL
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dX
	Fn10157(m, b+2320, b+1824, 125376, 2695128)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	H = b + 2320
	goto aa
A:
	if v != 1 {
		goto z
	}
	if G != 10 {
		goto z
	}
	goto u
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(l1)
	ad = d + l1
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+64)))
	iM = *(*float64)(unsafe.Add(a, uint32(ad)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aK
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dU
	Fn10157(m, b+4496, b+1808, 125352, 2695056)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dW
	I = b + 2352
	goto ab
Y:
	G = base.I32_trunc_sat_f64_u(r)
	v = base.I32_wrap_i64(q)
	ci = base.B2i32(v != 1)
	if v != 1 {
		goto A
	}
	if G != 16 {
		goto A
	}
	goto t
x:
	d6 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d7
	goto ad
y:
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	cq = base.B2i32(y != 195)
	if y != 195 {
		goto h
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ef != 1 {
		goto h
	}
	W = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_ge(W, float64(0)) == 0 {
		goto h
	}
	iS = *(*float64)(unsafe.Add(a, uint32(l4)))
	ai = d + base.I32_trunc_sat_f64_u(iS)
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(W, base.F64_convert_i32_s(cr)) == 0 {
		goto h
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(W))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(cs)
ak:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ek
	g = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aR
	u = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if g != 1 {
		goto al
	}
	if base.F64_eq(u, float64(95)) != 0 {
		goto B
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4636526185122103296
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bd
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if f8 != bd {
		goto am
	}
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_ge(i3, float64(97)) != 0 {
		goto C
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4634274385308418048
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bg
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if gj != bg {
		goto ao
	}
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_ge(i6, float64(65)) != 0 {
		goto D
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(l1)
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+80)))
	i9 = *(*float64)(unsafe.Add(a, uint32(ah)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = i9
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = B
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gx
	Fn9870(m, b+2032, b+1552, b+1536, b+1520)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(bk+-1) {
		goto aq
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 9218868437227405312
m:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if gG != 1 {
		goto G
	}
	gH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if gH != 1 {
		goto G
	}
	jb = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	jc = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.F64_ge(jb, jc) != 0 {
		goto H
	}
	E = e
I:
	br = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if br == 1 {
		bs = br
		goto ar
	}
	hn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ho
	Fn9067(m, b+4496, b+848)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = hq
	hr = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	bs = hr
ar:
	if base.I32_wrap_i64(bs) != 4 {
		goto as
	}
	bt = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	Fn9085(m, b+1968, b+832)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hv
	Fn9070(m, b+4496, 0, b+816, b+800)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = hx
at:
	hy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hz
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if base.I32_wrap_i64(bv) == 4 {
		goto au
	}
	if q&4294967295 != 4 {
		goto av
	}
au:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hD
	Fn9070(m, b+4496, 2, b+752, b+736)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bw
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hE
	ax = base.B2i32(bw == 1)
aw:
	if ax == 0 {
		goto J
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if hJ != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	jj = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	jk = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_add(jj, jk)
	F = E
n:
	C = base.F64_add(C, float64(1))
	e = F
	goto ae
af:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ee
	co = Fn10149(m, b+1792, b+1776)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != -1 {
		goto g
	}
	goto y
h:
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ej
	Fn9869(m, b+2400, b+1760, b+1744)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto ak
B:
	el = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = em
	cu = Fn10129(m, b+1728, 125400, 4)
	a = m.M
	if cu != 0 {
		goto l
	}
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aS = z & 4294967295
	if aS != 4 {
		goto ax
	}
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aT
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aU
	en = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	eo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = en
	Fn9070(m, b+4496, 1, b+672, b+656)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eq
ay:
	if y != 195 {
		goto i
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if et != 1 {
		goto i
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_ge(X, float64(0)) == 0 {
		goto i
	}
	iU = *(*float64)(unsafe.Add(a, uint32(l4)))
	ak = d + base.I32_trunc_sat_f64_u(iU)
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(X, base.F64_convert_i32_s(cx)) == 0 {
		goto i
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(X))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(cy)
az:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ez
	if z != 1 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	iV = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_add(iV, float64(1))
aB:
	if y != 195 {
		goto j
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if eE != 1 {
		goto j
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_ge(Y, float64(0)) == 0 {
		goto j
	}
	iW = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = d + base.I32_trunc_sat_f64_u(iW)
	cB = *(*int32)(unsafe.Add(a, uint32(al)))
	if base.F64_lt(Y, base.F64_convert_i32_s(cB)) == 0 {
		goto j
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(al+base.I32_trunc_sat_f64_u(Y))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(cC)
aC:
	aX = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	if 1 < uint64(aX+-1) {
		goto aD
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l11)))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto o
	}
aE:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fg
	k = b + 528
	cM = m.G0
	h = cM - 32
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(k)+8)))
	if a0 == 1 {
		goto aF
	}
	bK = float64(0)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bK
	if a0 != 1 {
		goto aH
	}
	bL = *(*float64)(unsafe.Add(a, uint32(k)))
	t = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = t
	fh = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(h))) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fj
	ao = Fn10151(m, h+16, h)
	a = m.M
	if ao != 2 {
		i = ao
		goto e
	}
	cN = base.B2i32(base.I32_wrap_i64(t) == 2)
	if base.I32_wrap_i64(t) == 2 {
		goto aI
	}
	D = bL
aJ:
	if base.I32_wrap_i64(t) == 2 {
		goto aK
	}
	a1 = t
aL:
	J = base.I32_wrap_i64(a1)
	ap = J & -129
	if ap != 67 {
		goto K
	}
	if J != 1 {
		goto K
	}
	if base.F64_eq(D, float64(0)) != 0 {
		goto L
	}
	i = 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	if i != 0 {
		goto aM
	}
	bM = float64(1)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bM
aH:
	m.G0 = h + 32
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.F64_ne(iZ, float64(0)) != 0 {
		goto f
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a3
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fl
	Fn9870(m, b+2160, b+512, b+496, b+480)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(a4+-1) {
		goto aO
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto M
	}
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	if 1 < uint64(a6+-1) {
		goto aP
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l13)))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto N
	}
O:
	fK = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fN
	Fn10157(m, b+4496, b+320, 125520, 2695416)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	fO = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fV
	Fn9933(m, b+4496, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
k:
	if aS == 1 {
		a8 = z
		goto aQ
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fX
	Fn9067(m, b+4496, b+48)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = fZ
	f0 = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	a8 = f0
aQ:
	if base.I32_wrap_i64(a8) != 4 {
		goto aR
	}
	a9 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn9085(m, b+2096, b+32)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b))) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f4
	Fn9070(m, b+4496, 0, b+16, b)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = f5
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bb
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = f6
	F = e
	goto n
al:
	if base.I32_wrap_i64(g) != 1 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(u) != 95 {
		goto l
	}
	goto B
ax:
	if z == 1 {
		aj = l5
		goto aS
	}
	er = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = es
	Fn9067(m, b+4496, b+688)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aj = b + 4496
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	iT = *(*float64)(unsafe.Add(a, uint32(aj)))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_add(iT, float64(-1))
	goto ay
i:
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ex
	Fn9869(m, b+2384, b+640, b+624)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto az
aA:
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aV
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aW
	eA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	eB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eA
	Fn9558(m, b+4496, b+608, b+592)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eD
	goto aB
j:
	eF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eI
	Fn9869(m, b+4496, b+576, b+560)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eK
	goto aC
o:
	aY = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	if 1 < uint64(aY+-1) {
		goto aT
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l13)))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto P
	}
Q:
	e3 = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e6
	Fn10157(m, b+4496, b+144, 125448, 2695344)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	e7 = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fe
	Fn9933(m, b+4496, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto k
aD:
	if aX == 0 {
		goto o
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eM
	cE = Fn10003(m, b+544)
	a = m.M
	if cE != 0 {
		goto aE
	}
	goto o
P:
	eP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eQ
	am = 2
	Fn9120(m, b+4496, am)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eS
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	j = d + base.I32_trunc_sat_f64_u(iX)
	cG = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 0
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = iY
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(eT)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if an != 0 {
		goto aU
	}
	cH = Fn10115(m, 125416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(cH)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eW
	Fn9394(m, b+4496, b+208, 2102568, b+192)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
aV:
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 0 {
		goto aW
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e0
	Fn10004(m, l0, b+176, b+160)
	a = m.M
	goto b
aT:
	if aY == 0 {
		goto Q
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eO
	cF = Fn10003(m, b+224)
	a = m.M
	if cF == 0 {
		goto Q
	}
	goto P
aU:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(an)
	goto aV
aW:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e2
	goto b
aF:
	bK = float64(1)
	goto aG
aI:
	D = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bL))
	goto aJ
L:
	aq = base.I32_trunc_sat_f64_u(D)
	if aq != 0 {
		goto aX
	}
	i = 1
	goto e
K:
	K = 0
	if J != 1 {
		i = K
		goto e
	}
	if ap != 67 {
		i = K
		goto e
	}
	if base.F64_ne(D, float64(0)) != 0 {
		i = K
		goto e
	}
	goto L
aK:
	a1 = 1
	goto aL
aX:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+aq)))
	i = base.B2i32(cQ == cO)
	goto e
aM:
	bM = float64(0)
	goto aN
M:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fr
	Fn9886(m, b+2128, b+448, b+432)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(a5+-1) {
		goto aY
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto f
	}
	goto k
aO:
	if a4 == 0 {
		goto f
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fn
	cS = Fn10003(m, b+464)
	a = m.M
	if cS == 0 {
		goto f
	}
	goto M
aY:
	if a5 == 0 {
		goto k
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ft
	cU = Fn10003(m, b+416)
	a = m.M
	if cU == 0 {
		goto k
	}
	goto f
N:
	fw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fx
	ar = 2
	Fn9120(m, b+4496, ar)
	a = m.M
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fz
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = d + base.I32_trunc_sat_f64_u(i0)
	cW = 7
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 0
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = i1
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(fA)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if as != 0 {
		goto aZ
	}
	cX = Fn10115(m, 125488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(cX)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fD
	Fn9394(m, b+4496, b+384, 2102640, b+368)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
a0:
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 0 {
		goto a1
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fH
	Fn10004(m, l0, b+352, b+336)
	a = m.M
	goto b
aP:
	if a6 == 0 {
		goto O
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fv
	cV = Fn10003(m, b+400)
	a = m.M
	if cV == 0 {
		goto O
	}
	goto N
aZ:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(as)
	goto a0
a1:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fJ
	goto b
aR:
	i2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(i2, float64(1))
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bc
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = f7
	F = e
	goto n
C:
	if base.I32_wrap_i64(g) != 4 {
		goto a2
	}
	be = 4636526185122103296
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = be
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bf
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bf
	Fn9070(m, b+4496, 1, b+1664, b+1648)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gg
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bV = i4
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_add(bV, float64(10))
	goto m
am:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gc
	c5 = Fn10149(m, b+1712, b+1696)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if 1 < uint32(c5) {
		goto an
	}
	goto C
a2:
	if g == 1 {
		bT = u
		goto a4
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gi
	Fn9067(m, b+4496, b+1680)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	bT = i5
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	bU = base.F64_add(bT, float64(-97))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = bU
	bV = bU
	goto a3
D:
	if base.I32_wrap_i64(g) != 4 {
		goto a5
	}
	bh = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bi
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bi
	Fn9070(m, b+4496, 1, b+1584, b+1568)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gs
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bY = i7
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_add(bY, float64(10))
	goto m
ao:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gn
	c9 = Fn10149(m, b+1632, b+1616)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if 1 < uint32(c9) {
		goto ap
	}
	goto D
a5:
	if g == 1 {
		bW = u
		goto a7
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gu
	Fn9067(m, b+4496, b+1600)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	bW = i8
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	bX = base.F64_add(bW, float64(-65))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = bX
	bY = bX
	goto a6
E:
	if base.I32_wrap_i64(g) != 4 {
		goto a8
	}
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bl
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gB
	bm = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bl
	Fn9070(m, b+2368, 1, b+1472, b+1456)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
a9:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gF
	goto m
aq:
	if bk == 0 {
		goto F
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gz
	de = Fn10003(m, b+1504)
	a = m.M
	if de == 0 {
		goto F
	}
	goto E
a8:
	if g == 1 {
		b1 = u
		goto ba
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gD
	Fn9067(m, b+4496, b+1488)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ja = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	b1 = ja
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_add(b1, float64(-48))
	goto a9
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4621256167635550208
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bn
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if gM != bn {
		goto bb
	}
	jd = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_le(jd, float64(9)) != 0 {
		goto R
	}
bc:
	bq = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	if 1 < uint64(bq+-1) {
		goto bd
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l10)))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		goto g
	}
be:
	b6 = float64(1)
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	E = b6
	goto I
G:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gL
	dh = Fn10149(m, b+1440, b+1424)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if 1 < uint32(dh) {
		E = e
		goto I
	}
	goto H
R:
	bo = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	if 1 < uint64(bo+-1) {
		goto bg
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l13)))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto S
	}
T:
	g7 = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ha
	Fn10157(m, b+4496, b+1296, 125584, 2695488)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = V
	hb = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hk
	Fn9924(m, b+4496, b+1280, b+1264, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	b6 = e
	goto bf
bb:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gQ
	dj = Fn10149(m, b+1408, b+1392)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if 0 < dj {
		goto bc
	}
	goto R
S:
	gT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gU
	at = 2
	Fn9120(m, b+4496, at)
	a = m.M
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gW
	je = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	n = d + base.I32_trunc_sat_f64_u(je)
	dm = 7
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dm)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 0
	jf = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = jf
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(gX)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(at)
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if au != 0 {
		goto bh
	}
	dn = Fn10115(m, 125552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(dn)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bp
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g0
	Fn9394(m, b+4496, b+1360, 2102712, b+1344)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
bi:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dp == 0 {
		goto bj
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g4
	Fn10004(m, l0, b+1328, b+1312)
	a = m.M
	goto b
bg:
	if bo == 0 {
		goto T
	}
	gR = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gS
	dl = Fn10003(m, b+1376)
	a = m.M
	if dl == 0 {
		goto T
	}
	goto S
bh:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(au)
	goto bi
bj:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g6
	goto b
bd:
	if bq == 0 {
		goto g
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hm
	ds = Fn10003(m, b+1184)
	a = m.M
	if ds == 0 {
		goto g
	}
	goto be
as:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	jg = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(jg, float64(1))
	goto at
av:
	if bv == 1 {
		av = b + 2288
		goto bk
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hG
	Fn9067(m, b+4496, b+784)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	av = b + 4496
bk:
	jh = *(*float64)(unsafe.Add(a, uint32(av)))
	if q == 1 {
		aw = l8
		goto bl
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hI
	Fn9067(m, b+1936, b+768)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aw = b + 1936
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	ji = *(*float64)(unsafe.Add(a, uint32(aw)))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_mul(jh, ji)
	ax = 1
	goto aw
J:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hN
	Fn9558(m, b+2288, b+720, b+704)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	F = E
	goto n
U:
	it = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iw
	aE = 2
	Fn9120(m, b+4496, aE)
	a = m.M
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iy
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	p = P + base.I32_trunc_sat_f64_u(jq)
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = jr
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(iz)
	js = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = js
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(iA)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	if aF != 0 {
		goto bm
	}
	dL = Fn10115(m, 125632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(dL)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bE
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iD
	Fn9394(m, b+4496, b+912, 2102856, b+896)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
bn:
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dN == 0 {
		goto bo
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iH
	Fn10004(m, l0, b+880, b+864)
	a = m.M
	goto b
d:
	if s == x {
		goto V
	}
	if s != 7 {
		goto bp
	}
	jl = *(*float64)(unsafe.Add(a, uint32(l9)))
	if base.I32_trunc_sat_f64_u(jl) == 0 {
		goto V
	}
bp:
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(bz) == 4 {
		goto bq
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if bA&4294967295 != 4 {
		goto br
	}
bq:
	hW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hZ
	Fn9070(m, b+4496, 1, b+1072, b+1056)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h1
bs:
	bB = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	b9 = *(*float64)(unsafe.Add(a, uint32(l9)))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if bC != 1 {
		goto bt
	}
	w = base.B2i32(bB != 1) | base.F64_ne(ca, b9)
p:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if w != 0 {
		f = O
		goto c
	}
	cb = float64(0)
	if base.F64_gt(e, cb)|base.F64_lt(e, cb) != 0 {
		f = O
		goto c
	}
	P = O
	goto U
ag:
	ay = base.I32_wrap_i64(bx)
	L = base.I32_wrap_i64(by)
	if L&-129 != 67 {
		goto bu
	}
	if ay&-129 == 67 {
		goto bv
	}
bu:
	if L != ay {
		goto d
	}
	if L != 4 {
		goto bw
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hR
	dA = Fn10146(m, b+1168, b+1152)
	a = m.M
	if dA != 0 {
		goto d
	}
	f = d
	goto c
bv:
	hS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hV
	dB = Fn10130(m, b+1136, b+1120)
	a = m.M
	if dB != 0 {
		f = d
		goto c
	}
	goto d
bw:
	if base.I32_trunc_sat_f64_u(b7) != base.I32_trunc_sat_f64_u(b8) {
		goto d
	}
	f = d
	goto c
V:
	cc = float64(0)
	if base.F64_gt(e, cc)|base.F64_lt(e, cc) != 1 {
		P = d
		goto U
	}
	f = d
	goto c
br:
	if bz == 1 {
		az = l5
		goto bx
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h3
	Fn9067(m, b+4496, b+1104)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	az = b + 4496
bx:
	jm = *(*float64)(unsafe.Add(a, uint32(az)))
	if bA == 1 {
		aA = b + 2432
		goto by
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h5
	Fn9067(m, b+1936, b+1088)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aA = b + 1936
by:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	jn = *(*float64)(unsafe.Add(a, uint32(aA)))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_sub(jm, jn)
	goto bs
bt:
	aB = base.I32_wrap_i64(bB)
	N = base.I32_wrap_i64(bC)
	if N&-129 != 67 {
		goto bz
	}
	if aB&-129 == 67 {
		h6 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
		*(*int64)(unsafe.Add(a, uint32(b)+1016)) = h6
		h7 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h7
		h8 = *(*int64)(unsafe.Add(a, uint32(l9)))
		*(*int64)(unsafe.Add(a, uint32(b)+992)) = h8
		h9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h9
		dF = Fn10130(m, b+1008, b+992)
		a = m.M
		w = base.B2i32(dF == 0)
		goto p
	}
bz:
	if N != aB {
		f = d
		goto c
	}
	if N == 4 {
		ia = *(*int64)(unsafe.Add(a, uint32(b)+2408))
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ia
		ib = *(*int64)(unsafe.Add(a, uint32(b)+2400))
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ib
		ic = *(*int64)(unsafe.Add(a, uint32(l9)))
		*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ic
		id = *(*int64)(unsafe.Add(a, uint32(l9)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+1032)) = id
		dG = Fn10146(m, b+1040, b+1024)
		a = m.M
		w = base.B2i32(dG != 0)
		goto p
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(ca) != base.I32_trunc_sat_f64_u(b9))
	goto p
ah:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aD)
	goto ai
aj:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = is
	goto b
bm:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(aF)
	goto bn
bo:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iJ
	goto b
}
func Fn2923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e7, a, e8, e9, aE, d, aF, aG, fa, fb, fc, fd, aH, P, fe, e int32
	var aI, ff, fg, aJ, fh, Q, fi, fj, fk, aK, fl, fm, aL, H, aM, I int32
	var aN, R, C, fn, fo, aO, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, aP, aQ, fM int32
	var fN, fO, fP, S, T, fQ, fR, aR, i, fS, fT, aS, fU, fV, aT, n int32
	var fW, fX, aU, fY, fZ, f0, f1, f2, f3, f4, f5, aV, aW, f6, f7, f8 int32
	var f9, U, ga, gb, gc, gd, ge, gf, V, gg, gh, aX, j, gi, gj, aY int32
	var gk, gl, aZ, o, gm, gn, a0, gp, gq, gr, gs, a1, a2, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, a3, a4, gN, gO, gP, a5, W, g, a6, gQ, gR, a7, gS, X, gT int32
	var gU, gV, a8, gW, gX, gY, D, E, gZ, a9, Y, B, g0, g1, g2, ba int32
	var bb, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, bc, hd, bd, he, hf int32
	var hg, be, Z, h, bf, hh, hi, bg, hj, aa, hk, hl, hm, bh, hn, ho int32
	var hp, J, hq, hr, hs, ht, hu, hv, hw, hx, hy, f, p, hz, bi, bj int32
	var ab, hA, hB, hC, bk, hD, hE, hF, hG, hH, bl, ac, hI, hJ, hK, bm int32
	var hL, hM, hN, bn, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, bo, ad, h8, h9, ia, ib, ic, id int32
	var ie, ig, bp, k, bq, ih, ii, ij, br, l, bs, ik, il, K, L, bt int32
	var bu, im, in int32
	var c, bv, bw, bx, io, ip, iq, ir, by, bz, is, bA, it, iu, iv, iw int64
	var q, ix, iy, iz, iA, r, bB, bC, iB, iC, iD, iE, iF, iG, iH, iI int64
	var s, bD, bE, iJ, bF, iK, ae, iL, iM, iN, bG, bH, iO, iP, iQ, iR int64
	var iS, iT, iU, iV, bI, iW, iX, bJ, bK, bL, bM, bN, bO, iY, iZ, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, af, ja, jb, jc, jd, je, jf int64
	var bP, bQ, bR, bS, jg, jh, ji, jj, bT, bU, bV, bW, jk, jl, jm, jn int64
	var bX, bY, bZ, b0, jo, jp, b1, jq, b2, b3, jr, js, b4, jt, ju, jv int64
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, b5, jG, jH, b6, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, b7, jT, jU, jV, jW, b8, b9 int64
	var ca, cb, jX, jY, jZ, cc, j0, j1, j2, j3, j4, j5, j6, cd, j7, j8 int64
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ce, ki, cf, cg, kj, kk, ch int64
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ci, ky, kz int64
	var cj, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, ck, ag int64
	var kN, kO, kP, kQ, kR, cl, cm, kS, kT, kU, kV, ah, kW, kX, kY, kZ int64
	var k0, cn, co, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, cp, lb, lc int64
	var ld, cq, le, lf, lg, lh, li, cr, lj, lk, ll, lm, ln, lo, lp, lq int64
	var lr, ls, lt, lu, lv, ai, lw, lx, ly, cs, ct, cu, lz, lA, lB, cv int64
	var cw, cx, lC, cy, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO int64
	var lP, lQ, lR, lS, lT, cz, cA, cB, cC, lU, lV, lW, lX, cD, cE, cF int64
	var cG, lY, lZ, l3, l4, cH, l5, l6, cI, cJ, cK, cL, cM, cN, l7, l8 int64
	var l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int64
	var cO, cP, aj, cQ, cR, cS, mp, mq, cT, cU, t, mr, ms, ak, u, cV int64
	var cW, mt, mu, mv, mw, mx, cX, cY, al, my, cZ, mz, c0, mA, c1, F int64
	var am, c2, mB, mC, c3, c4, an, c5, N, v, ao, c6, c7, mD, mE, mF int64
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, c8, c9, mP, mQ, mR, mS, mT int64
	var mU, da, db, mV, mW, mX, mY, dc, dd, mZ, m0, m1, m2, de, df, m3 int64
	var dg, m4, m5, m6, dh, di, w, dj, dk, m7, dl, m8, m9, na, nb, nc int64
	var ap, nd, ne, dm, nf, ng, nh, ni, nj, nk, aq, dn, do, dp, nl, nm int64
	var dq, dr, x, nn, no, np, y, ds, dt, nq, nr, ns, nt, nu, du, dv int64
	var nv, dw, nw, nx, ny, nz, nA, nB, nC, nD, nE, dx, nF, nG, dy, dz int64
	var dA, dB, dC, dD, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS int64
	var ar, nT, nU, nV, dE, dF, nW, nX, nY, nZ, dG, dH, n0, n1, dI, as int64
	var n2, dJ, n3, n4, dK, at, au, dL, n5, n6, dM, dN, av, dO, O, z int64
	var aw, dP, n7, n8, dQ, dR, dS, n9, oa, ob, oc, od, oe, of, og, oh int64
	var oi, oj, ok, dT, dU, ol, dV, om, on, oo, ax, dW, dX, A, dY, dZ int64
	var op, oq, or, os, d0, d1, ot, ou, ov, ow, d2, d3, ox, d4, oy, oz int64
	var oA, oB, oC, d5, oD, oE, oF, oG, ay, az, d6, d7, d8, oH, oI, d9 int64
	var ea, oJ, oK, oL, oM, oN, oO, eb, ec, ed, ee, oP, oQ, oR, oS, ef int64
	var eg, eh, ei, oT, oU, oV, oW, ej, ek, el, em, oX, oY, oZ, o0, o1 int64
	var o2, o3, o4, en, eo, aA, o5, ep, o6, o7, o8, o9, pa, pb, pc, pd int64
	var pe, pf, eq, er, pg, ph, es, et, eu, ev, ew, ex, pi, pj, pk, pl int64
	var pm, pn, po, ey, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA int64
	var pB, pC, pD, pE, pF, pG, pH, pI, ez, pJ, pK, pL, pM, pN, eA, pO int64
	var pP, pQ, pR, pS int64
	var pT, pU, eB, eC, pV, pW, eD, pX, pY, pZ, eE, eF, eG, p0, eH, eI float64
	var eJ, eK, eL, eM, p1, p2, p3, p4, eN, eO, eP, eQ, eR, eS, eT, eU float64
	var eV, eW, p5, p6, p7, p8, aB, eX, eY, p9, aC, qa, eZ, e0, qb, qc float64
	var G, qd, qe, qf, qg, e1, e2, qh, e3, e4, qi, aD, qj, qk, e5, e6 float64
	var ql, qm, qn, qo, qp, qq, qr, qs float64
	e7 = m.G0
	a = e7 - 6736
	m.G0 = a
	if 33030144 <= uint32(a+4688) {
		goto I
	}
	e8 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e8-(a+4688)) < 131073 {
		goto I
	}
	Fn8678(m, a+4688)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
I:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = c
	aE = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	aF = Fn10106(m, aE, 2)
	b = m.M
	aG = d + aF
	*(*int32)(unsafe.Add(b, uint32(aG))) = aE
	bv = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = c
	bw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = bw
	bx = 7
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bx
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = base.F64_convert_i32_u(aF)
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = 72
	Fn9121(m, a+4656, a+3440, a+3424, a+3408)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ip
	Fn10157(m, a+4640, a+3392, 127048, 5134272)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = ir
	Fn10157(m, a+4624, a+3376, 622128, 5134344)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	by = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bz
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = is
	bA = bz & 4294967295
	if bA == 72 {
		goto as
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = iu
	Fn9115(m, a+4592, a+3360)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = iw
	Fn10116(m, a+3344)
	b = m.M
as:
	pT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	aH = base.I32_trunc_sat_f64_u(pT)
	P = d + aH
	fe = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
	e = 0
b:
	if bA != 72 {
		goto at
	}
	aI = *(*int32)(unsafe.Add(b, uint32(P)))
	if aI <= e {
		goto c
	}
	if uint32(aI) <= uint32(e) {
		goto d
	}
	ff = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(ff) <= uint32(e) {
		goto d
	}
	fg = *(*int32)(unsafe.Add(b, uint32(P)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+fg+e<<3)))
	if q == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(q) {
		goto au
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = q
e:
	as = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = as
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = n2
	if base.I32_wrap_i64(as) != 0 {
		dK = as
		goto av
	}
	*(*float64)(unsafe.Add(b, uint32(a)+4016)) = base.F64_convert_i32_u(aH)
	dJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dJ
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = n3
	Fn9424(m, a+4576, a+896, e)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	dK = n4
av:
	at = dK
	f = e + 1
aw:
	aD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = aD
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = at
	p = base.I32_wrap_i64(at)
	if uint32(p+-80) < 12 {
		aw = au
		goto J
	}
	dL = 0
	if p == 72 {
		O = dL
		goto K
	}
	if p == 195 {
		O = dL
		goto K
	}
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = n6
	Fn9115(m, a+4032, a+880)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dM
	Fn10116(m, a+864)
	b = m.M
	qj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	bi = base.I32_trunc_sat_f64_u(qj)
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	dO = av & 4294967295
	if dO != 0 {
		goto L
	}
	if bi != 0 {
		goto L
	}
	O = av
K:
	if p != 72 {
		aw = O
		goto J
	}
	bj = base.I32_trunc_sat_f64_u(aD)
	ab = d + bj
	hA = *(*int32)(unsafe.Add(b, uint32(ab)))
	if hA == 0 {
		goto f
	}
	hB = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if hB == 0 {
		goto f
	}
	hC = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	z = *(*int64)(unsafe.Add(b, uint32(d+hC)))
	if z == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(z) {
		goto ax
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = z
g:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = dU
	ol = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ol
	if base.I32_wrap_i64(dU) != 0 {
		goto ay
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(bj)
	dV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dV
	om = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = om
	Fn9424(m, a+4496, a+848, 0)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
ay:
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = on
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = oo
	ax = O
M:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = dW
	if p != 72 {
		goto az
	}
	bl = base.I32_trunc_sat_f64_u(aD)
	ac = d + bl
	hI = *(*int32)(unsafe.Add(b, uint32(ac)))
	if uint32(hI) < 2 {
		goto h
	}
	hJ = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if uint32(hJ) <= 1 {
		goto h
	}
	hK = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	A = *(*int64)(unsafe.Add(b, uint32(d+hK)+8))
	if A == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(A) {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = A
i:
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = d3
	ox = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ox
	if base.I32_wrap_i64(d3) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = base.F64_convert_i32_u(bl)
	d4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = d4
	oy = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = oy
	Fn9424(m, a+4480, a+672, 1)
	b = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
aB:
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = oA
N:
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = oC
	bn = 0
	d5 = ax
aC:
	if d5 != 0 {
		goto aD
	}
	if bn == 0 {
		goto aE
	}
aD:
	Fn10117(m)
	b = m.M
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = oE
	Fn9116(m, a+4032, a+656)
	b = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
aE:
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = oF
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = oG
	Fn10157(m, a+4032, a+640, 622144, 5134416)
	b = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ay
	Fn10157(m, a+4032, a+624, 139696, 5134488)
	b = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = d6
	hR = Fn10129(m, a+608, 132312, 5)
	b = m.M
	if hR == 0 {
		e = f
		goto b
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if d8 == 0 {
		goto O
	}
	if d8 != 7 {
		goto aF
	}
	qk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(qk) == 0 {
		goto O
	}
aF:
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = oH
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = oI
	Fn10157(m, a+4032, a+592, 142488, 5134560)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = d9
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = oK
	Fn10157(m, a+4416, a+576, 598376, 5134632)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = oM
	oN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = oO
	Fn10157(m, a+4032, a+560, 127048, 5134704)
	b = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eb
	Fn10157(m, a+4032, a+544, 622128, 5134776)
	b = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ed
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = oP
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = oQ
	Fn9900(m, a+4400, a+528, a+512)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = oR
	oS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = oS
	Fn10157(m, a+4032, a+496, 127048, 5134848)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ef
	Fn10157(m, a+4032, a+480, 622128, 5134920)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = eh
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = oT
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = oU
	Fn9900(m, a+4384, a+464, a+448)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = oW
	Fn10157(m, a+4032, a+432, 622144, 5134992)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ej
	Fn10157(m, a+4032, a+416, 139696, 5135064)
	b = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = el
	h2 = Fn10129(m, a+400, 215840, 4)
	b = m.M
	if h2 == 0 {
		e = f
		goto b
	}
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = oY
	Fn10157(m, a+4368, a+384, 622144, 5135136)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = o0
	Fn10157(m, a+4352, a+368, 598072, 5135208)
	b = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = o2
	h5 = Fn10129(m, a+352, 598056, 5)
	b = m.M
	if h5 == 0 {
		e = f
		goto b
	}
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o3
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o4
	Fn10157(m, a+4032, a+336, 622144, 5135280)
	b = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = en
	Fn10157(m, a+4032, a+320, 142488, 5135352)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = aA
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = o5
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	e5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	e6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	if aA != 1 {
		goto aG
	}
	if ep != 1 {
		e = f
		goto b
	}
	if base.F64_ne(e6, e5) != 0 {
		e = f
		goto b
	}
j:
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = pf
	Fn10157(m, a+4032, a+240, 139696, 5135424)
	b = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = er
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eq
	ib = Fn10129(m, a+224, 142488, 5)
	b = m.M
	if ib == 0 {
		e = f
		goto b
	}
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = pg
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ph
	Fn10157(m, a+4032, a+208, 139696, 5135496)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = et
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = et
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = es
	id = Fn10129(m, a+192, 142488, 5)
	b = m.M
	if id == 0 {
		e = f
		goto b
	}
	ie = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	if ie == 0 {
		goto aH
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ev
	ew = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = ew
	ex = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ex
	Fn9303(m, a+4320, a+176, a+160, -378767545)
	b = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = pi
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = pj
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = pk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = pl
	ql = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	bp = 3
	Fn9120(m, a+4272, bp)
	b = m.M
	qm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	k = d + base.I32_trunc_sat_f64_u(qm)
	qn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(k)+24)) = qn
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(pn)
	qo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(b, uint32(k)+32)) = qo
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*uint8)(unsafe.Add(b, uint32(k)+17)) = uint8(po)
	*(*uint8)(unsafe.Add(b, uint32(k)+18)) = uint8(pm)
	*(*float64)(unsafe.Add(b, uint32(k)+40)) = ql
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(bp)
	bq = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[80])))
	if bq != 0 {
		goto aI
	}
	ih = Fn10115(m, 676528)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3872)) = base.F64_convert_i32_u(ih)
	ey = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ey
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = pq
	pr = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = pr
	Fn9394(m, a+4032, a+144, 2432472, a+128)
	b = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
aJ:
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = pt
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = pu
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = pv
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = pw
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = px
	Fn9870(m, a+4032, a+112, a+96, a+80)
	b = m.M
	ij = m.ExcPending
	if ij == 0 {
		py = *(*int64)(unsafe.Add(b, uint32(a)+4040))
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = py
		pz = *(*int64)(unsafe.Add(b, uint32(a)+4032))
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = pz
		e = f
		goto b
	}
a:
	return
aK:
	Fn10017(m, 42, 96968)
	b = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = dI
	goto e
c:
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if iE != 0 {
		goto aL
	}
	pV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.I32_trunc_sat_f64_u(pV) == 0 {
		goto aM
	}
aL:
	Fn10117(m)
	b = m.M
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = iG
	Fn9116(m, a+4032, a+3296)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
aM:
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = iI
	pW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	aL = base.I32_trunc_sat_f64_u(pW)
	H = d + aL
	aM = *(*int32)(unsafe.Add(b, uint32(H)))
	if aM < 1 {
		goto aN
	}
	I = d + l1
	eD = base.F64_convert_i32_u(l1)
	aN = aM
	R = d
	C = 0
aO:
	if uint32(aN) <= uint32(C) {
		goto k
	}
	fn = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(fn) <= uint32(C) {
		goto k
	}
	fo = *(*int32)(unsafe.Add(b, uint32(H)+4))
	s = *(*int64)(unsafe.Add(b, uint32(R+fo)))
	if s == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(s) {
		goto aP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = s
l:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bE
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = iJ
	if base.I32_wrap_i64(bE) != 0 {
		goto aQ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(aL)
	bF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = bF
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = iK
	Fn9424(m, a+4608, a+3280, C)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
aQ:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = ae
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = iL
	if ae == 0 {
		goto P
	}
	if ae != 7 {
		goto aR
	}
	pX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	if base.I32_trunc_sat_f64_u(pX) == 0 {
		goto P
	}
aR:
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = iN
	Fn10157(m, a+4032, a+3264, 132312, 5135568)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = bG
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = iP
	Fn10157(m, a+4032, a+3248, 5336, 5135640)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = iQ
	pY = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = pY
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = iS
	Fn10157(m, a+4032, a+3232, 598376, 5135712)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = iT
	pZ = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = pZ
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = iV
	Fn8778(m, a+3808, a+3216)
	b = m.M
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	if 1 < uint64(bI+-1) {
		goto aS
	}
	eE = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) == 1 {
		goto Q
	}
R:
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = i7
	Fn8757(m, a+4032, a+3104, a+3088)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = i9
aT:
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	if af == 0 {
		goto S
	}
	eG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	if af != 7 {
		goto aU
	}
	if base.I32_trunc_sat_f64_u(eG) == 0 {
		goto S
	}
aU:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = af
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = eG
aV:
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = jd
	je = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = jf
	Fn10157(m, a+4032, a+3072, 127048, 5135784)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bP
	Fn10157(m, a+4032, a+3056, 622128, 5135856)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bR
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = jh
	Fn9900(m, a+4192, a+3040, a+3024)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = jj
	Fn10157(m, a+4032, a+3008, 127048, 5135928)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bT
	Fn10157(m, a+4032, a+2992, 622128, 5136000)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bV
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = jl
	Fn9900(m, a+4176, a+2976, a+2960)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = jn
	Fn10157(m, a+4032, a+2944, 127048, 5136072)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bX
	Fn10157(m, a+4032, a+2928, 622128, 5136144)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bZ
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = jp
	Fn9900(m, a+4160, a+2912, a+2896)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = eD
	b1 = int64(*(*uint8)(unsafe.Add(b, uint32(I)+1120)))
	p0 = *(*float64)(unsafe.Add(b, uint32(I)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = p0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = b1
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = jq
	Fn10157(m, a+4032, a+2880, 487464, 5136216)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = b2
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = js
	Fn10157(m, a+4032, a+2864, 623648, 5136288)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = b4
	jt = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jt
	switch base.I32_wrap_i64(b4) + -11 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = jD
	Fn10157(m, a+4032, a+2816, 293344, 5136360)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = jF
T:
	eH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if b5 != 1 {
		goto aY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 2
	eI = float64(0)
	aP = base.F64_eq(eH, eI)
	if aP != 0 {
		goto aZ
	}
	eJ = eI
a0:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eJ
	if aP != 0 {
		goto U
	}
V:
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = jU
	T = Fn10106(m, 0, 2)
	b = m.M
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = jW
	Fn10157(m, a+4032, a+2736, 622144, 5136576)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = b8
	Fn10157(m, a+4032, a+2720, 128032, 5136648)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ca
	aR = 3
	Fn9120(m, a+4032, aR)
	b = m.M
	jX = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = jY
	p1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	i = d + base.I32_trunc_sat_f64_u(p1)
	fS = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(fS)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4688354277037441024
	p2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = p2
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(jZ)
	fT = 7
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(fT)
	*(*int64)(unsafe.Add(b, uint32(i)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(aR)
	aS = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[83])))
	if aS != 0 {
		goto a1
	}
	fU = Fn10115(m, 676656)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = base.F64_convert_i32_u(fU)
	cc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = cc
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = j2
	Fn9394(m, a+4032, a+2704, 2432616, a+2688)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
a2:
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = j4
	Fn10112(m, T, 0, a+2672)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+T))) = 1
	aT = 3
	Fn9120(m, a+4032, aT)
	b = m.M
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = j6
	p3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	n = d + base.I32_trunc_sat_f64_u(p3)
	fW = 195
	*(*uint8)(unsafe.Add(b, uint32(n)+16)) = uint8(fW)
	fX = 18439
	*(*uint16)(unsafe.Add(b, uint32(n)+17)) = uint16(fX)
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = 4694059230557110272
	*(*int64)(unsafe.Add(b, uint32(n)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(n)+40)) = base.F64_convert_i32_u(T)
	*(*uint16)(unsafe.Add(b, uint32(n))) = uint16(aT)
	aU = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[84])))
	if aU != 0 {
		goto a3
	}
	fY = Fn10115(m, 676696)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3760)) = base.F64_convert_i32_u(fY)
	cd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = cd
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = j9
	Fn9394(m, a+4032, a+2656, 2432688, a+2640)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
a4:
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = kh
	Fn9876(m, a+4032, a+2624, a+2608, a+2592, a+2576)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = eD
	ce = int64(*(*uint8)(unsafe.Add(b, uint32(I)+1120)))
	p4 = *(*float64)(unsafe.Add(b, uint32(I)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = p4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ce
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = ki
	Fn10157(m, a+4032, a+2560, 487464, 5136720)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = cf
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = kk
	Fn10157(m, a+4032, a+2544, 622760, 5136792)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = ch
	kl = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = kl
	switch base.I32_wrap_i64(ch) + -11 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = kv
	Fn10157(m, a+4032, a+2496, 293344, 5136864)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = kx
W:
	eN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if ci != 1 {
		goto a7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 2
	eO = float64(1)
	aV = base.F64_eq(eN, eO)
	if aV != 0 {
		goto a8
	}
	eP = float64(0)
a9:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eP
	if aV != 0 {
		goto X
	}
Y:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ag
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = kN
	if 1 < uint64(ag+-1) {
		goto ba
	}
	eT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	eU = float64(0)
	if base.F64_gt(eT, eU)|base.F64_lt(eT, eU) == 1 {
		goto Z
	}
m:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ah
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = kW
	if 1 < uint64(ah+-1) {
		goto bb
	}
	eV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	eW = float64(0)
	if base.F64_gt(eV, eW)|base.F64_lt(eV, eW) == 1 {
		goto aa
	}
n:
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = k6
	V = Fn10106(m, 0, 2)
	b = m.M
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = k8
	Fn10157(m, a+4304, a+2288, 622144, 5137224)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = la
	Fn10157(m, a+4032, a+2272, 128032, 5137296)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cp
	lb = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = lb
	p5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	aX = 3
	Fn9120(m, a+4032, aX)
	b = m.M
	lc = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ld
	p6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	j = d + base.I32_trunc_sat_f64_u(p6)
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(cp)
	gi = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(gi)
	gj = 7
	*(*uint8)(unsafe.Add(b, uint32(j)+18)) = uint8(gj)
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = p5
	*(*int64)(unsafe.Add(b, uint32(j)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(aX)
	aY = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[85])))
	if aY != 0 {
		goto bc
	}
	gk = Fn10115(m, 676800)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = base.F64_convert_i32_u(gk)
	cq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cq
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = lg
	Fn9394(m, a+4032, a+2256, 2432760, a+2240)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
bd:
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = li
	Fn10112(m, V, 0, a+2224)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+V))) = 1
	aZ = 3
	Fn9120(m, a+4144, aZ)
	b = m.M
	p7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	o = d + base.I32_trunc_sat_f64_u(p7)
	gm = 195
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(gm)
	gn = 18439
	*(*uint16)(unsafe.Add(b, uint32(o)+17)) = uint16(gn)
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = 4694060330068738048
	*(*int64)(unsafe.Add(b, uint32(o)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(o)+40)) = base.F64_convert_i32_u(V)
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[86])))
	if a0 != 0 {
		goto be
	}
	gp = Fn10115(m, 676840)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = base.F64_convert_i32_u(gp)
	cr = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cr
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ll
	Fn9394(m, a+4032, a+2208, 2432832, a+2192)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
bf:
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = lt
	Fn9876(m, a+4032, a+2176, a+2160, a+2144, a+2128)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = lv
	Fn10157(m, a+4032, a+2112, 622176, 5137368)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ai
	lw = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = lw
	if ai == 0 {
		goto ab
	}
	if ai != 7 {
		goto bg
	}
	p8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	if base.I32_trunc_sat_f64_u(p8) == 0 {
		goto ab
	}
bg:
	a1 = 0
	a2 = Fn10106(m, a1, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+a2))) = a1
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ly
	Fn10157(m, a+4032, a+2096, 622176, 5137440)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	aB = base.F64_convert_i32_u(a2)
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = aB
	cs = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ct
	cu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = cs
	lz = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = lz
	Fn9212(m, a+4032, a+2080, a+2064)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = lB
	Fn10157(m, a+4032, a+2048, 622176, 5137512)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = aB
	cv = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cw
	cx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = cv
	lC = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = lC
	Fn9212(m, a+4032, a+2032, a+2016)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = aB
	cy = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = cy
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = lF
	Fn9899(m, a+4032, a+2000, a+1984)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = lJ
	Fn10157(m, a+4032, a+1968, 622144, 5137584)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = lL
	gz = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	if gz == 0 {
		goto bh
	}
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = lP
	Fn9166(m, a+4032, a+1952, 622144, a+1936, 5137656, 1)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = lT
	Fn10157(m, a+4032, a+1920, 127048, 5137728)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = cz
	Fn10157(m, a+4032, a+1904, 622128, 5137800)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = cB
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = lV
	Fn9905(m, a+4032, a+1888, a+1872)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = lX
	Fn10157(m, a+4032, a+1856, 127048, 5137872)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cD
	Fn10157(m, a+4032, a+1840, 622128, 5137944)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cF
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = lZ
	Fn9905(m, a+4032, a+1824, a+1808)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = l3
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = l4
	Fn8778(m, a+3664, a+1792)
	b = m.M
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if 1 < uint64(cH+-1) {
		goto bi
	}
	eX = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	eY = float64(0)
	if base.F64_gt(eX, eY)|base.F64_lt(eX, eY) == 1 {
		goto ac
	}
ad:
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = mk
	Fn8759(m, a+4032, a+1664, a+1648, a+1632)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = mm
bj:
	a3 = C + 1
	a4 = *(*int32)(unsafe.Add(b, uint32(H)))
	if a3 < a4 {
		aN = a4
		R = R + 8
		C = a3
		goto aO
	}
aN:
	mn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = mo
	Fn10157(m, a+4032, a+1616, 127048, 5138016)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cO
	Fn10157(m, a+4032, a+1600, 622128, 5138088)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = aj
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = cQ
	cR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = cQ
	cS = aj & 4294967295
	if cS == 72 {
		goto bk
	}
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = mq
	Fn9115(m, a+4032, a+1584)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cT
	Fn10116(m, a+1568)
	b = m.M
bk:
	p9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	a5 = base.I32_trunc_sat_f64_u(p9)
	W = d + a5
	g = 0
ae:
	if cS != 72 {
		goto bl
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(W)))
	if a6 <= g {
		goto o
	}
	if uint32(a6) <= uint32(g) {
		goto p
	}
	gQ = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(gQ) <= uint32(g) {
		goto p
	}
	gR = *(*int32)(unsafe.Add(b, uint32(W)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+gR+g<<3)))
	if t == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(t) {
		goto bm
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = t
q:
	al = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = al
	my = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = my
	if base.I32_wrap_i64(al) != 0 {
		c1 = al
		goto bn
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(a5)
	cZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cZ
	mz = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = mz
	Fn9424(m, a+4032, a+1504, g)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c0
	mA = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = mA
	c1 = c0
bn:
	qc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	F = c1
	D = g + 1
	G = qc
r:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = G
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = F
	E = base.I32_wrap_i64(F)
	if uint32(E+-80) < 12 {
		ao = am
		goto af
	}
	c2 = 0
	if E == 72 {
		N = c2
		goto ag
	}
	if E == 195 {
		N = c2
		goto ag
	}
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = mC
	Fn9115(m, a+4032, a+1488)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c3
	Fn10116(m, a+1472)
	b = m.M
	qd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	a9 = base.I32_trunc_sat_f64_u(qd)
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	c5 = an & 4294967295
	if c5 != 0 {
		goto ah
	}
	if a9 != 0 {
		goto ah
	}
	N = an
ag:
	if E != 72 {
		ao = N
		goto af
	}
	Y = base.I32_trunc_sat_f64_u(G)
	B = d + Y
	g0 = *(*int32)(unsafe.Add(b, uint32(B)))
	if g0 == 0 {
		goto s
	}
	g1 = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if g1 == 0 {
		goto s
	}
	g2 = *(*int32)(unsafe.Add(b, uint32(B)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+g2)))
	if v == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(v) {
		goto bo
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = v
t:
	df = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = df
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = m3
	if base.I32_wrap_i64(df) != 0 {
		goto bp
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(Y)
	dg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dg
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = m4
	Fn9424(m, a+4032, a+1456, 0)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = m6
bp:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = di
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = di
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = dh
	ha = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(ha) < 2 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(hb) <= 1 {
		goto u
	}
	hc = *(*int32)(unsafe.Add(b, uint32(B)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+hc)+8))
	if w == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(w) {
		goto bq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = w
v:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = dk
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = m7
	if base.I32_wrap_i64(dk) != 0 {
		goto br
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(Y)
	dl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dl
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = m8
	Fn9424(m, a+4032, a+1440, 1)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = na
br:
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = nc
	ap = N
ai:
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = ne
	bd = 0
	dm = ap
bs:
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = ng
	if dm != 0 {
		goto bt
	}
	if bd == 0 {
		goto bu
	}
bt:
	Fn10117(m)
	b = m.M
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ni
	Fn9116(m, a+4032, a+1264)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
bu:
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = nk
	Fn10157(m, a+4032, a+1248, 622760, 5138160)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = aq
	dn = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = dn
	do = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = dn
	dp = aq & 4294967295
	if dp == 72 {
		goto bv
	}
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = nm
	Fn9115(m, a+4032, a+1232)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dq
	Fn10116(m, a+1216)
	b = m.M
bv:
	qe = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	be = base.I32_trunc_sat_f64_u(qe)
	Z = d + be
	h = 0
w:
	if dp != 72 {
		goto bw
	}
	bf = *(*int32)(unsafe.Add(b, uint32(Z)))
	if bf <= h {
		goto x
	}
	if uint32(bf) <= uint32(h) {
		goto y
	}
	hh = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if uint32(hh) <= uint32(h) {
		goto y
	}
	hi = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	x = *(*int64)(unsafe.Add(b, uint32(d+hi+h<<3)))
	if x == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(x) {
		goto bx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = x
z:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dv
	nv = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = nv
	if base.I32_wrap_i64(dv) != 0 {
		goto by
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = base.F64_convert_i32_u(be)
	dw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dw
	nw = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = nw
	Fn9424(m, a+4032, a+1152, h)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ny
by:
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = nz
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = nA
	J = h + 1
bz:
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = nC
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = nE
	Fn8778(m, a+3472, a+1136)
	b = m.M
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	if 1 < uint64(dx+-1) {
		goto bA
	}
	e3 = *(*float64)(unsafe.Add(b, uint32(a)+3472))
	e4 = float64(0)
	if base.F64_gt(e3, e4)|base.F64_lt(e3, e4) == 1 {
		goto aj
	}
ak:
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = nQ
	Fn8757(m, a+4032, a+1024, a+1008)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = nS
bB:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = ar
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = nT
	if ar == 0 {
		h = J
		goto w
	}
	if ar != 7 {
		goto bC
	}
	qi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	if base.I32_trunc_sat_f64_u(qi) == 0 {
		h = J
		goto w
	}
bC:
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = nV
	Fn10157(m, a+4032, a+992, 622760, 5138232)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dE
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = nX
	Fn9905(m, a+4032, a+976, a+960)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = nY
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = nZ
	Fn10157(m, a+4032, a+944, 622760, 5138304)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dG
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = n0
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = n1
	Fn9887(m, a+4032, a+928, a+912)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	h = J
	goto w
at:
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = iy
	Fn9207(m, a+4032, a+3328)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = iA
	pU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	Q = d + base.I32_trunc_sat_f64_u(pU)
	fi = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(fi) < 3 {
		goto A
	}
	fj = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(fj) <= 2 {
		goto A
	}
	fk = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+fk)+16))
	if r == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(r) {
		goto bD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = r
B:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	if 1 < uint64(bC+-1) {
		goto bE
	}
	eB = *(*float64)(unsafe.Add(b, uint32(a)+4000))
	eC = float64(0)
	if base.F64_gt(eB, eC)|base.F64_lt(eB, eC) != 1 {
		goto C
	}
	goto c
au:
	if q&4398046511104 != 0 {
		aJ = a + 4032
		*(*int64)(unsafe.Add(b, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto e
A:
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bB
	goto B
bD:
	if r&4398046511104 != 0 {
		aK = a + 4000
		*(*int64)(unsafe.Add(b, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto B
C:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	at = iD
	f = e
	goto aw
bE:
	if bC == 0 {
		goto C
	}
	iB = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = iC
	fl = Fn10003(m, a+3312)
	b = m.M
	if fl != 0 {
		goto c
	}
	goto C
k:
	bD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = bD
	goto l
aP:
	if s&4398046511104 != 0 {
		aO = a + 4032
		*(*int64)(unsafe.Add(b, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto l
P:
	Fn10017(m, 42, 96968)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bK
	bL = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = bL
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bM
	Fn9303(m, a+4032, a+3184, a+3168, -1892672149)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bN
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = i1
	Fn9870(m, a+4032, a+3152, a+3136, a+3120)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = i3
	goto aT
aS:
	if bI == 0 {
		goto R
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = iX
	ft = Fn10003(m, a+3200)
	b = m.M
	if ft == 0 {
		goto R
	}
	goto Q
S:
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = jb
	goto aV
aW:
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = jz
	Fn8796(m, a+4032, a+2848)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = jB
	goto T
aX:
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = jv
	Fn8760(m, a+4032, a+2832)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = jx
	goto T
al:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eM
	goto V
U:
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = jH
	Fn10157(m, a+4032, a+2800, 623648, 5136432)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = b6
	jI = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = jI
	switch base.I32_wrap_i64(b6) + -11 {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
	}
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = jQ
	Fn10157(m, a+4032, a+2752, 293344, 5136504)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = jS
am:
	eL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if b7 != 1 {
		goto bH
	}
	S = base.F64_eq(eL, float64(0))
an:
	eM = base.F64_convert_i32_u(S)
	goto al
aY:
	if base.I32_wrap_i64(b5) != 1 {
		eM = float64(0)
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 2
	aQ = base.I32_trunc_sat_f64_u(eH)
	if aQ != 0 {
		goto bI
	}
	eK = float64(1)
bJ:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eK
	if aQ != 0 {
		goto V
	}
	goto U
aZ:
	eJ = float64(1)
	goto a0
bI:
	eK = float64(0)
	goto bJ
bF:
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = jM
	Fn8796(m, a+4032, a+2784)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = jO
	goto am
bG:
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = jK
	Fn8760(m, a+4336, a+2768)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto am
bH:
	if base.I32_wrap_i64(b7) != 1 {
		S = 0
		goto an
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(eL) == 0)
	goto an
a1:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(aS)
	goto a2
a3:
	*(*uint16)(unsafe.Add(b, uint32(n)+6)) = uint16(aU)
	goto a4
a5:
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = kr
	Fn8796(m, a+4032, a+2528)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = kt
	goto W
a6:
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = kn
	Fn8760(m, a+4032, a+2512)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = kp
	goto W
ao:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eS
	goto Y
X:
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = kz
	Fn10157(m, a+4032, a+2480, 622760, 5136936)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cj
	kA = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = kA
	switch base.I32_wrap_i64(cj) + -11 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = kK
	Fn10157(m, a+4032, a+2432, 293344, 5137008)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = kM
ap:
	eR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if ck != 1 {
		goto bM
	}
	U = base.F64_eq(eR, float64(1))
aq:
	eS = base.F64_convert_i32_u(U)
	goto ao
a7:
	if base.I32_wrap_i64(ci) != 1 {
		eS = float64(0)
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 2
	aW = base.I32_trunc_sat_f64_u(eN)
	if aW == 1 {
		goto bN
	}
	eQ = float64(0)
bO:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = eQ
	if aW != 1 {
		goto Y
	}
	goto X
a8:
	eP = eO
	goto a9
bN:
	eQ = float64(1)
	goto bO
bK:
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = kG
	Fn8796(m, a+4032, a+2464)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = kI
	goto ap
bL:
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = kC
	Fn8760(m, a+4032, a+2448)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = kE
	goto ap
bM:
	if base.I32_wrap_i64(ck) != 1 {
		U = 0
		goto aq
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(eR) == 1)
	goto aq
Z:
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = kR
	Fn10157(m, a+4032, a+2400, 622760, 5137080)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = cl
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = kT
	Fn9886(m, a+4032, a+2384, a+2368)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = kV
	goto m
ba:
	if ag == 0 {
		goto m
	}
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = kP
	ga = Fn10003(m, a+2416)
	b = m.M
	if ga == 0 {
		goto m
	}
	goto Z
aa:
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = k0
	Fn10157(m, a+4032, a+2336, 622760, 5137152)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = cn
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = k2
	Fn9886(m, a+4032, a+2320, a+2304)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = k4
	goto n
bb:
	if ah == 0 {
		goto n
	}
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = kY
	gd = Fn10003(m, a+2352)
	b = m.M
	if gd == 0 {
		goto n
	}
	goto aa
bc:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(aY)
	goto bd
be:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(a0)
	goto bf
bh:
	Fn10017(m, 42, 96824)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 97192)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = cJ
	cK = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = cK
	cL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cL
	Fn9303(m, a+4032, a+1760, a+1744, 1512546099)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cM
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = mc
	Fn9876(m, a+4032, a+1728, a+1712, a+1696, a+1680)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = me
	goto bj
bi:
	if cH == 0 {
		goto ad
	}
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = l5
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = l6
	gH = Fn10003(m, a+1776)
	b = m.M
	if gH == 0 {
		goto ad
	}
	goto ac
p:
	cY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cY
	goto q
o:
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if mv != 0 {
		goto bP
	}
	qb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.I32_trunc_sat_f64_u(qb) == 0 {
		goto bQ
	}
bP:
	Fn10117(m)
	b = m.M
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = mx
	Fn9116(m, a+4032, a+1520)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
bQ:
	cX = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cX
	*(*int64)(unsafe.Add(b, uint32(l0))) = cX
	m.G0 = a + 6736
	return
bl:
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ms
	Fn9207(m, a+4032, a+1552)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	aC = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	qa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	X = d + base.I32_trunc_sat_f64_u(qa)
	gT = *(*int32)(unsafe.Add(b, uint32(X)))
	if uint32(gT) < 3 {
		goto D
	}
	gU = *(*int32)(unsafe.Add(b, uint32(X)+8))
	if uint32(gU) <= 2 {
		goto D
	}
	gV = *(*int32)(unsafe.Add(b, uint32(X)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+gV)+16))
	if u == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(u) {
		goto bR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = u
E:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	if 1 < uint64(cW+-1) {
		goto bS
	}
	eZ = *(*float64)(unsafe.Add(b, uint32(a)+3616))
	e0 = float64(0)
	if base.F64_gt(eZ, e0)|base.F64_lt(eZ, e0) != 1 {
		F = ak
		D = g
		G = aC
		goto r
	}
	goto o
bm:
	if t&4398046511104 != 0 {
		a7 = a + 4032
		*(*int64)(unsafe.Add(b, uint32(a7)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto q
D:
	cV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = cV
	goto E
bR:
	if u&4398046511104 != 0 {
		a8 = a + 3616
		*(*int64)(unsafe.Add(b, uint32(a8)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto E
bS:
	if cW == 0 {
		F = ak
		D = g
		G = aC
		goto r
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = mu
	gW = Fn10003(m, a+1536)
	b = m.M
	if gW == 0 {
		F = ak
		D = g
		G = aC
		goto r
	}
	goto o
s:
	de = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = de
	goto t
ar:
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = mU
	if bb != 67 {
		goto bT
	}
	da = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = da
	db = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = db
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = mW
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = db
	Fn9060(m, a+4032, a+1296, a+1280)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = mX
	mY = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = mY
	ap = ao
	goto ai
bU:
	c8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = c8
	c9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = c9
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = mP
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = mQ
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c9
	Fn9060(m, a+4032, a+1360, a+1344)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = mS
	goto ar
ah:
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = mI
	Fn9207(m, a+4032, a+1424)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = mM
	Fn9207(m, a+4032, a+1408)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = mO
	bd = base.B2i32(c5 == 0) | base.B2i32(a9 != 0)
	dm = an
	goto bs
af:
	bb = E & -129
	if bb == 67 {
		goto bU
	}
	c6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = c6
	c7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = c7
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = mE
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c7
	Fn9878(m, a+4032, a+1392, a+1376)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = mG
	goto ar
bo:
	if v&4398046511104 != 0 {
		ba = a + 4032
		*(*int64)(unsafe.Add(b, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto t
bT:
	dc = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = dc
	dd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = dd
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = m0
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dd
	Fn9878(m, a+4032, a+1328, a+1312)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = m2
	ap = ao
	goto ai
u:
	dj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = dj
	goto v
bq:
	if w&4398046511104 != 0 {
		bc = a + 4032
		*(*int64)(unsafe.Add(b, uint32(bc)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto v
y:
	du = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = du
	goto z
x:
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if ns != 0 {
		goto bV
	}
	qh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(qh) == 0 {
		g = D
		goto ae
	}
bV:
	Fn10117(m)
	b = m.M
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = nu
	Fn9116(m, a+4032, a+1168)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	g = D
	goto ae
bw:
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = no
	Fn9207(m, a+4032, a+1200)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	qf = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	qg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	aa = d + base.I32_trunc_sat_f64_u(qg)
	hk = *(*int32)(unsafe.Add(b, uint32(aa)))
	if uint32(hk) < 3 {
		goto F
	}
	hl = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(hl) <= 2 {
		goto F
	}
	hm = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	y = *(*int64)(unsafe.Add(b, uint32(d+hm)+16))
	if y == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(y) {
		goto bW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = y
G:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if 1 < uint64(dt+-1) {
		goto bX
	}
	e1 = *(*float64)(unsafe.Add(b, uint32(a)+3488))
	e2 = float64(0)
	if base.F64_gt(e1, e2)|base.F64_lt(e1, e2) != 1 {
		goto H
	}
	goto x
bx:
	if x&4398046511104 != 0 {
		bg = a + 4032
		*(*int64)(unsafe.Add(b, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto z
F:
	ds = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = ds
	goto G
bW:
	if y&4398046511104 != 0 {
		bh = a + 3488
		*(*int64)(unsafe.Add(b, uint32(bh)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3488)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto G
H:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = np
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = qf
	J = h
	goto bz
bX:
	if dt == 0 {
		goto H
	}
	nq = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = nq
	nr = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = nr
	hn = Fn10003(m, a+1184)
	b = m.M
	if hn != 0 {
		goto x
	}
	goto H
aj:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dz
	dA = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = dA
	dB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dB
	Fn9303(m, a+4032, a+1104, a+1088, -1892672149)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dC
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = nJ
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = nK
	Fn9870(m, a+4032, a+1072, a+1056, a+1040)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = nM
	goto bB
bA:
	if dx == 0 {
		goto ak
	}
	nF = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = nG
	hq = Fn10003(m, a+1120)
	b = m.M
	if hq == 0 {
		goto ak
	}
	goto aj
f:
	dT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = dT
	goto g
L:
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = od
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = oe
	Fn9207(m, a+4528, a+832)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = og
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = oi
	Fn9207(m, a+4032, a+816)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = oj
	ok = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = ok
	bn = base.B2i32(dO == 0) | base.B2i32(bi != 0)
	d5 = av
	goto aC
J:
	if p&-129 != 67 {
		goto bY
	}
	dP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = dP
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = n8
	dQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dP
	Fn9060(m, a+4512, a+768, a+752)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	ax = aw
	goto M
ax:
	if z&4398046511104 != 0 {
		bk = a + 4032
		*(*int64)(unsafe.Add(b, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto g
bY:
	dR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = dR
	dS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = dS
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = oa
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dS
	Fn9878(m, a+4032, a+800, a+784)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = oc
	ax = aw
	goto M
h:
	d2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = d2
	goto i
az:
	if p&-129 != 67 {
		goto bZ
	}
	dY = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = dY
	dZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = dZ
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = op
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = oq
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dZ
	Fn9060(m, a+4032, a+704, a+688)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	or = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = or
	os = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = os
	goto N
aA:
	if A&4398046511104 != 0 {
		bm = a + 4032
		*(*int64)(unsafe.Add(b, uint32(bm)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto i
bZ:
	d0 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = d0
	d1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = d1
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ou
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = d1
	Fn9878(m, a+4032, a+736, a+720)
	b = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ov
	ow = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ow
	goto N
O:
	goto aK
aG:
	bo = base.I32_wrap_i64(ep)
	ad = base.I32_wrap_i64(aA)
	if ad&-129 != 67 {
		goto b0
	}
	if bo&-129 == 67 {
		goto b1
	}
b0:
	if ad != bo {
		e = f
		goto b
	}
	if ad != 4 {
		goto b2
	}
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o6
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = o8
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o9
	h8 = Fn10146(m, a+304, a+288)
	b = m.M
	if h8 != 0 {
		e = f
		goto b
	}
	goto j
b1:
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = pa
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = pb
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = pc
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = pd
	h9 = Fn10130(m, a+272, a+256)
	b = m.M
	if h9 == 0 {
		e = f
		goto b
	}
	goto j
b2:
	if base.I32_trunc_sat_f64_u(e6) != base.I32_trunc_sat_f64_u(e5) {
		e = f
		goto b
	}
	goto j
aH:
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = pA
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = pC
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = pE
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = pF
	br = 3
	Fn9120(m, a+4288, br)
	b = m.M
	qp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	l = d + base.I32_trunc_sat_f64_u(qp)
	qq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(b, uint32(l)+24)) = qq
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(pG)
	qr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(l)+32)) = qr
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*uint8)(unsafe.Add(b, uint32(l)+17)) = uint8(pH)
	qs = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(l)+40)) = qs
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*uint8)(unsafe.Add(b, uint32(l)+18)) = uint8(pI)
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(br)
	bs = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[87])))
	if bs != 0 {
		goto b3
	}
	ik = Fn10115(m, 676568)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3856)) = base.F64_convert_i32_u(ik)
	ez = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ez
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = pJ
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = pK
	pL = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = pL
	Fn9394(m, a+4032, a+64, 2432544, a+48)
	b = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
b4:
	K = Fn10049(m, fe, 72)
	b = m.M
	L = d + K
	*(*int64)(unsafe.Add(b, uint32(L)+8)) = 2
	bt = 16
	*(*int32)(unsafe.Add(b, uint32(L)+4)) = K + bt
	bu = 0
	*(*int32)(unsafe.Add(b, uint32(L))) = bu
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = pM
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = pN
	Fn10109(m, K, bu, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(L))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = base.F64_convert_i32_u(K)
	eA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eA
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = pO
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a))) = pQ
	Fn9301(m, a+4032, a+bt, a)
	b = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	pR = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = pR
	pS = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = pS
	e = f
	goto b
aI:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(bq)
	goto aJ
b3:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(bs)
	goto b4
}
func Fn5914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var eo, b, ep, eq, er, ax, W, es, ay, et, eu, P, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, h, e, d, eE, eF, eG, az, aA, eH, eI, eJ int32
	var aB, aC, eK, eL, eM, eN, eO, aD, aE, eP, eQ, eR, eS, eT, eU, eV int32
	var aF, eW, eX, eY, aG, aH, eZ, e0, e1, e2, aI, aa, e3, e4, e5, aJ int32
	var e6, e7, e8, aK, e9, fa, fb, fc, fd, fe, ff, Q, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, aL, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, aM, R, aN, X, fD, fE, fF, fG, fH, fI, Y, fJ int32
	var aO, fK, fL, fM, fN, fO, fP, aP, aQ, ab, ac, aR, fQ, fR, fS, S int32
	var T, aS, ad, fT, fU, fV, aT, fW, fX, fY, fZ, f0, f1, f2, aU, aV int32
	var C, aW, aX, ae, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, aY int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg int32
	var aZ, hh, af, ag, hi, hj, a0, a1, ah, U, f, a2, hk, hl, hm, hn int32
	var ho, hp, hq, hr, L, hs, ht, a3, a4, hu, a5, a6, a7, hv, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, a8, hL, ai int32
	var aj, hM, hN, a9, ak, Z, g, ba, hO, hP, hQ, hR, hS, hT, hU, hV int32
	var N, hW, hX, bb, bc, hY, bd, hZ, h0, h1, h2, h3, h4, h5 int32
	var c, be, bf, O, bg, bh, h6, bi, h7, h8, h9, al, am, bj, bk, ia int64
	var ib, bl, ic, id, bm, bn, ie, ig, ih, ii, ij, ik, il, im, in, io int64
	var bo, bp, an, ao, bq, ip, br, iq, ir, bs, bt, is, it, bu, bv, iu int64
	var iv, bw, bx, iw, ix, by, bz, iy, iz, bA, bB, iA, iB, bC, bD, iC int64
	var iD, bE, bF, iE, iF, bG, bH, iG, iH, bI, bJ, iI, iJ, bK, bL, iK int64
	var iL, bM, bN, iM, iN, bO, bP, iO, iP, bQ, bR, iQ, iR, bS, bT, iS int64
	var iT, bU, iU, iV, iW, iX, i, iY, iZ, i0, i1, i2, i3, ap, i4, bV int64
	var i5, i6, bW, bX, i7, i8, bY, bZ, i9, ja, b0, b1, jb, jc, b2, jd int64
	var je, jf, jg, j, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js int64
	var b3, jt, ju, b4, b5, b6, jv, jw, b7, jx, jy, b8, b9, jz, jA, ca int64
	var cb, jB, jC, cc, jD, jE, jF, jG, k, jH, jI, jJ, jK, jL, jM, jN int64
	var jO, jP, jQ, jR, jS, jT, jU, cd, jV, jW, ce, jX, jY, aq, cf, cg int64
	var jZ, j0, j1, j2, D, ch, E, ci, cj, j3, j4, j5, j6, ck, j7, j8 int64
	var j9, ka, cl, cm, F, cn, co, cp, kb, kc, cq, kd, ke, kf, kg, kh int64
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, l, kt, ku, kv, kw int64
	var kx, ky, cr, cs, kz, kA, ct, cu, kB, kC, n, cv, cw, kD, kE, cx int64
	var kF, kG, cy, cz, kH, kI, cA, cB, cC, kJ, kK, cD, kL, kM, cE, cF int64
	var cG, kN, kO, cH, kP, kQ, cI, kR, kS, kT, kU, o, kV, kW, kX, kY int64
	var kZ, k0, ar, k1, k2, k3, k4, k5, cJ, cK, p, k6, k7, k8, k9, la int64
	var lb, lc, ld, le, lf, lg, lh, cL, li, lj, cM, cN, cO, lk, ll, cP int64
	var lm, ln, cQ, cR, cS, lo, lp, lq, lr, cT, ls, lt, cU, lu, lv, lw int64
	var lx, q, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int64
	var cV, lM, lN, cW, lO, lP, cX, cY, lQ, lR, lS, lT, r, lU, lV, lW int64
	var lX, lY, lZ, l7, l8, l9, ma, mb, mc, md, me, cZ, mf, mg, c0, mh int64
	var mi, mj, mk, s, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw int64
	var mx, my, c1, mz, mA, c2, mB, mC, mD, mE, t, mF, mG, mH, mI, mJ int64
	var mK, mL, mM, mN, mO, mP, mQ, mR, mS, c3, mT, mU, c4, mV, mW, mX int64
	var mY, u, mZ, m0, m1, m2, m3, m4, as, m5, m6, m7, m8, m9, c5, c6 int64
	var v, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, c7, nm, nn int64
	var c8, no, np, nq, nr, w, ns, nt, nu, nv, nw, nx, at, ny, nz, nA int64
	var nB, nC, c9, da, x, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN int64
	var nO, db, nP, nQ, dc, nR, nS, au, dd, de, df, nT, nU, dg, dh, G int64
	var nV, nW, nX, nY, H, di, dj, nZ, n0, dk, dl, n1, dm, n2, n3, n4 int64
	var n5, n6, y, n7, n8, n9, oa, ob, oc, dn, od, oe, of, og, oh, oi int64
	var oj, ok, ol, om, on, oo, op, av, oq, or, os, ot, ou, ov, ow, z int64
	var ox, oy, oz, oA, oB, oC, do, oD, oE, dp, dq, oF, oG, dr, ds, oH int64
	var oI, oJ, oK, oL, oM, dt, du, A, oN, oO, oP, oQ, oR, oS, oT, oU int64
	var oV, oW, oX, oY, dv, oZ, o0, dw, o1, o2, aw, dx, dy, dz, o3, o4 int64
	var dA, dB, I, o5, o6, o7, o8, J, dC, dD, o9, pa, dE, dF, pb, dG int64
	var pc, pd, pe, pf, pg, B, ph, pi, pj, pk, pl, pm, dH, pn, po, pp int64
	var pq, pr, dI, ps, pt, pu, pv, pw, px, dJ, dK, py, pz, dL, pA, pB int64
	var dM, dN, dO, pC, pD, pE, pF, dP, pG, pH, pI, pJ, pK, dQ, dR, dS int64
	var K, dT, dU, dV, dW, dX, pL, pM int64
	var pN, pO, pP, dY, dZ, pQ, d0, d1, pR, pS, d2, d3, V, pT, pU, d4 float64
	var d5, d6, d7, d8, d9, ea, eb, pV, pW, ec, ed, ee, ef, eg, eh, ei float64
	var ej, pX, pY, ek, el, em, en float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fc, fm, fy, fF, fM, ga, gn, gB, gI, gO, gU, g0, g9, hs, hA, hW
	eo = m.G0
	b = eo - 8688
	m.G0 = b
	if 33030144 <= uint32(b+6640) {
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ep-(b+6640)) < 131073 {
		goto I
	}
	Fn8678(m, b+6640)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
I:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = c
	be = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if be == c {
		goto V
	}
	if be != 7 {
		P = l6
		goto k
	}
	pN = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(pN) != 0 {
		P = l6
		goto k
	}
V:
	bf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = bf
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = O
	bg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = O
	bh = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = O
	Fn8869(m, b+6592, b+4672, b+4656, b+4640)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn9120(m, b+6576, 2)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	pO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	W = ax + base.I32_trunc_sat_f64_u(pO)
	pP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*float64)(unsafe.Add(a, uint32(W)+24)) = pP
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(W)+16)) = uint8(h6)
	es = 1
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(es)
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[118])))
	if ay != 0 {
		goto W
	}
	et = Fn10115(m, 837272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_u(et)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bi
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = h9
	Fn9394(m, b+6368, b+4624, 2532336, b+4608)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	P = b + 6576
k:
	al = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = al
	am = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = al
	Fn10157(m, b+6368, b+4592, 457640, 5798040)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bj
	ia = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ib
	Fn9886(m, b+6352, b+4576, b+4560)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if 1 < uint64(bl+-1) {
		goto X
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	dZ = float64(0)
	if base.F64_gt(dY, dZ)|base.F64_lt(dY, dZ) == 1 {
		goto J
	}
K:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ii
	Fn10157(m, b+6608, b+4496, 457640, 5798112)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = il
	im = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = im
	Fn9887(m, b+6368, b+4480, b+4464)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = io
	Fn10157(m, b+6368, b+4448, 721928, 5798184)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bo
	Fn10157(m, b+6368, b+4432, 722080, 5798256)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	Fn10157(m, b+6368, b+4416, 97528, 5798328)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = bq
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = ip
	h = base.I32_wrap_i64(bq)
	if h|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	pQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	d = e + base.I32_trunc_sat_f64_u(pQ)
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	switch eE + -3 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	default:
	case 8:
		goto af
	case 9:
		goto ag
	case 13:
		goto ah
	}
b:
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pF
	Fn10157(m, b+6368, b+96, 97528, 5799840)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = dP
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = pG
	if dP&4294967167 != 67 {
		goto ai
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = pI
L:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = dR
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 4695439529966829568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dS
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = K
	Fn10143(m, b+6368, 3, b+4752)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = dU
	dV = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = dV
	dW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = K
	dX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn9118(m, b+4736, b+64, b+48, b+32, b+16)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b))) = pM
	Fn10015(m, b)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
W:
	*(*uint16)(unsafe.Add(a, uint32(W)+6)) = uint16(ay)
	P = b + 6576
	goto k
c:
	m.G0 = b + 8688
	return
J:
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ey == 0 {
		goto aj
	}
	bm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = bm
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bm
	ie = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ig
	Fn10004(m, l0, b+4528, b+4512)
	a = m.M
	goto c
X:
	if bl == 0 {
		goto K
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = id
	ex = Fn10003(m, b+4544)
	a = m.M
	if ex == 0 {
		goto K
	}
	goto J
aj:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	h1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h1 == 0 {
		goto ak
	}
	dN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = dN
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dN
	pC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pD
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto c
al:
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = dL
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = pB
	dM = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dL
	h0 = Fn10130(m, b+160, b+144)
	a = m.M
	if h0 == 0 {
		goto b
	}
	goto d
am:
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = dv
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = o0
	dw = 4693946599334739968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dv
	hJ = Fn10130(m, b+3200, b+3184)
	a = m.M
	if hJ == 0 {
		goto b
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = o2
	Fn10157(m, b+6368, b+3168, 149184, 5798616)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = dx
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = dx
	a8 = 0
	dz = aw & 4294967295
	if dz == 72 {
		ai = a8
		goto an
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = o4
	Fn9115(m, b+6368, b+3152)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dA
	Fn10116(m, b+3136)
	a = m.M
	pX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	ai = base.I32_trunc_sat_f64_u(pX)
an:
	aj = e + ai
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[147]))
	pY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	a9 = base.I32_trunc_sat_f64_u(pY)
	ak = e + a9
	Z = hM
	g = a8
l:
	if dz != 72 {
		goto ao
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ba <= g {
		goto m
	}
	if uint32(ba) <= uint32(g) {
		goto n
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(hO) <= uint32(g) {
		goto n
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	I = *(*int64)(unsafe.Add(a, uint32(e+hP+g<<3)))
	if I == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(I) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = I
o:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = dF
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = pb
	if base.I32_wrap_i64(dF) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = base.F64_convert_i32_u(a9)
	dG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dG
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = pc
	Fn9424(m, b+6368, b+3088, g)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = pe
aq:
	N = g + 1
p:
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = pg
	if Z&1 != 0 {
		goto ar
	}
	hW = Fn10113(m, hN+6850, l2)
	a = m.M
ar:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = B
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = B
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = pm
	Fn5914(m, b+5504, b+3072, l2, b+3056, b+3040, b+3024, b+3008)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	if 1 < uint64(dH+-1) {
		goto as
	}
	bb = 1
	em = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	en = float64(0)
	if base.F64_gt(em, en)|base.F64_lt(em, en) != bb {
		Z = bb
		g = N
		goto l
	}
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 4607182418800017408
	bd = 1
au:
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	if pp != 0 {
		goto av
	}
	if ai == 0 {
		goto aw
	}
av:
	Fn10117(m)
	a = m.M
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = pr
	Fn9116(m, b+6368, b+2976)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
aw:
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if bd == 0 {
		goto ax
	}
	if dI == 0 {
		goto ay
	}
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = pv
	Fn10004(m, l0, b+2928, b+2912)
	a = m.M
	goto c
q:
	hI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hI == 0 {
		goto az
	}
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = oW
	Fn10004(m, l0, b+3808, b+3792)
	a = m.M
	goto c
r:
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = oM
	Fn10157(m, b+6368, b+3904, 131176, 5798760)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = du
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = A
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dt
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = oQ
	Fn5914(m, b+6368, b+3888, l2, b+3872, b+3856, b+3840, b+3824)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = oS
	goto q
aA:
	if ap == 0 {
		goto r
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = oK
	hF = Fn10003(m, b+3920)
	a = m.M
	if hF != 0 {
		goto q
	}
	goto r
aB:
	db = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = db
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = nQ
	dc = 4694443372432064512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = db
	hf = Fn10130(m, b+3680, b+3664)
	a = m.M
	if hf == 0 {
		goto b
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = nS
	Fn10157(m, b+6368, b+3648, 611128, 5798832)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = au
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = dd
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = dd
	aZ = 0
	df = au & 4294967295
	if df == 72 {
		af = aZ
		goto aC
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = nU
	Fn9115(m, b+6368, b+3632)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dg
	Fn10116(m, b+3616)
	a = m.M
	pV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	af = base.I32_trunc_sat_f64_u(pV)
aC:
	ag = e + af
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[147]))
	a0 = hj + 6850
	pW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	a1 = base.I32_trunc_sat_f64_u(pW)
	ah = e + a1
	U = aZ
	f = hi
s:
	if df != 72 {
		goto aD
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a2 <= f {
		goto t
	}
	if uint32(a2) <= uint32(f) {
		goto u
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(hk) <= uint32(f) {
		goto u
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	G = *(*int64)(unsafe.Add(a, uint32(e+hl+f<<3)))
	if G == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(G) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = G
v:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = dl
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = n1
	if base.I32_wrap_i64(dl) != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = base.F64_convert_i32_u(a1)
	dm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dm
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = n2
	Fn9424(m, b+6368, b+3568, f)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = n4
aF:
	L = f + 1
w:
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = n6
	if U&1 != 0 {
		goto aG
	}
	hs = Fn10113(m, a0, l2)
	a = m.M
aG:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = y
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = oc
	Fn5914(m, b+5344, b+3552, l2, b+3536, b+3520, b+3504, b+3488)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	if 1 < uint64(dn+-1) {
		goto aH
	}
	a3 = 1
	ee = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	ef = float64(0)
	if base.F64_gt(ee, ef)|base.F64_lt(ee, ef) != a3 {
		U = a3
		f = L
		goto s
	}
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 4607182418800017408
	a5 = 1
	a6 = a5
	a7 = a5
aJ:
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	if of != 0 {
		goto aK
	}
	if af == 0 {
		goto aL
	}
aK:
	Fn10117(m)
	a = m.M
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = oh
	Fn9116(m, b+6368, b+3456)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
aL:
	if a7 == 0 {
		goto aM
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hw == 0 {
		goto aN
	}
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ol
	Fn10004(m, l0, b+3232, b+3216)
	a = m.M
	goto c
aO:
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = c7
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nn
	c8 = 4694469004796887040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c7
	g6 = Fn10130(m, b+944, b+928)
	a = m.M
	if g6 == 0 {
		goto b
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = np
	Fn10157(m, b+6368, b+912, 724328, 5799048)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = nr
	g8 = *(*int32)(unsafe.Add(a, _consts[147]))
	g9 = Fn10113(m, g8+6850, l2)
	a = m.M
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = w
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = nx
	Fn5914(m, b+6368, b+896, l2, b+880, b+864, b+848, b+832)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = at
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ny
	if 1 < uint64(at+-1) {
		goto aP
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	eb = float64(0)
	if base.F64_gt(ea, eb)|base.F64_lt(ea, eb) != 1 {
		goto x
	}
M:
	he = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if he == 0 {
		goto aQ
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nM
	Fn10004(m, l0, b+704, b+688)
	a = m.M
	goto c
aR:
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = c3
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = mU
	c4 = 4681419794640011264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c3
	gX = Fn10130(m, b+2544, b+2528)
	a = m.M
	if gX == 0 {
		goto b
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = mW
	Fn10157(m, b+6368, b+2512, 724328, 5799192)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = mY
	gZ = *(*int32)(unsafe.Add(a, _consts[147]))
	g0 = Fn10113(m, gZ+6850, l2)
	a = m.M
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = u
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = m4
	Fn5914(m, b+6368, b+2496, l2, b+2480, b+2464, b+2448, b+2432)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = as
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = m5
	if 1 < uint64(as+-1) {
		goto aS
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) != 1 {
		goto y
	}
N:
	g5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g5 == 0 {
		goto aT
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = nj
	Fn10004(m, l0, b+2304, b+2288)
	a = m.M
	goto c
aU:
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = c1
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = mA
	c2 = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c1
	gR = Fn10130(m, b+2704, b+2688)
	a = m.M
	if gR == 0 {
		goto b
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = mC
	Fn10157(m, b+6368, b+2672, 724344, 5799336)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = mE
	gT = *(*int32)(unsafe.Add(a, _consts[147]))
	gU = Fn10113(m, gT+6850, l2)
	a = m.M
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = t
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = mK
	Fn5914(m, b+6368, b+2656, l2, b+2640, b+2624, b+2608, b+2592)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = mM
	gW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gW == 0 {
		goto aV
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = mQ
	Fn10004(m, l0, b+2576, b+2560)
	a = m.M
	goto c
f:
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mi
	Fn10157(m, b+6368, b+1232, 721248, 5799408)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = mk
	gN = *(*int32)(unsafe.Add(a, _consts[147]))
	gO = Fn10113(m, gN+6850, l2)
	a = m.M
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = s
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mq
	Fn5914(m, b+6368, b+1216, l2, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ms
	gQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gQ == 0 {
		goto aW
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mw
	Fn10004(m, l0, b+1136, b+1120)
	a = m.M
	goto c
aX:
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = cZ
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mg
	c0 = 4692091654499205120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cZ
	gL = Fn10130(m, b+1264, b+1248)
	a = m.M
	if gL == 0 {
		goto b
	}
	goto f
aY:
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = cV
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lN
	cW = 4691881647778299904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cV
	gE = Fn10130(m, b+1840, b+1824)
	a = m.M
	if gE == 0 {
		goto b
	}
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lP
	Fn10157(m, b+6368, b+1808, 724152, 5799480)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cX
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = lR
	Fn9881(m, b+6368, b+1792, b+1776)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = lT
	gH = *(*int32)(unsafe.Add(a, _consts[147]))
	gI = Fn10113(m, gH+6850, l2)
	a = m.M
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = r
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lZ
	Fn5914(m, b+6368, b+1760, l2, b+1744, b+1728, b+1712, b+1696)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = l8
	gK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gK == 0 {
		goto aZ
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mc
	Fn10004(m, l0, b+1680, b+1664)
	a = m.M
	goto c
a0:
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = cT
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lt
	cU = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cT
	gy = Fn10130(m, b+1424, b+1408)
	a = m.M
	if gy == 0 {
		goto b
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lv
	Fn10157(m, b+6368, b+1392, 721248, 5799552)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = lx
	gA = *(*int32)(unsafe.Add(a, _consts[147]))
	gB = Fn10113(m, gA+6850, l2)
	a = m.M
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = q
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lD
	Fn5914(m, b+6368, b+1376, l2, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = lF
	gD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gD == 0 {
		goto a1
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lJ
	Fn10004(m, l0, b+1296, b+1280)
	a = m.M
	goto c
a2:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lr
	goto c
a3:
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = cP
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ln
	cQ = 4694448182795436032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cP
	gw = Fn10130(m, b+1008, b+992)
	a = m.M
	if gw == 0 {
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gx == 0 {
		goto a4
	}
	cR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = cR
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cR
	lo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = lp
	Fn10004(m, l0, b+976, b+960)
	a = m.M
	goto c
a5:
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = cL
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lj
	cM = 4692730608193896448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cL
	gu = Fn10130(m, b+2208, b+2192)
	a = m.M
	if gu == 0 {
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gv == 0 {
		goto a6
	}
	cN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = cN
	cO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cN
	lk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ll
	Fn10004(m, l0, b+2176, b+2160)
	a = m.M
	goto c
a7:
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = cH
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = kQ
	cI = 4694449900782354432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cH
	gk = Fn10130(m, b+2112, b+2096)
	a = m.M
	if gk == 0 {
		goto b
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kS
	Fn10157(m, b+6368, b+2080, 123896, 5799696)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = kU
	gm = *(*int32)(unsafe.Add(a, _consts[147]))
	gn = Fn10113(m, gm+6850, l2)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = o
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = k0
	Fn5914(m, b+6368, b+2064, l2, b+2048, b+2032, b+2016, b+2000)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = ar
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = k1
	if 1 < uint64(ar+-1) {
		goto a8
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	d7 = float64(0)
	if base.F64_gt(d6, d7)|base.F64_lt(d6, d7) != 1 {
		goto z
	}
O:
	gt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gt == 0 {
		goto a9
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lf
	Fn10004(m, l0, b+1872, b+1856)
	a = m.M
	goto c
ba:
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = cD
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kM
	cE = 4694348058517831680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cD
	gi = Fn10130(m, b+1488, b+1472)
	a = m.M
	if gi == 0 {
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gj == 0 {
		goto bb
	}
	cF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = cF
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cF
	kN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kO
	Fn10004(m, l0, b+1456, b+1440)
	a = m.M
	goto c
bc:
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = cz
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = kI
	cA = 4683232889314213888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cz
	gg = Fn10130(m, b+3744, b+3728)
	a = m.M
	if gg == 0 {
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gh == 0 {
		goto bd
	}
	cB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = cB
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cB
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = kK
	Fn10004(m, l0, b+3712, b+3696)
	a = m.M
	goto c
be:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
bf:
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = cx
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kG
	cy = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	gf = Fn10130(m, b+224, b+208)
	a = m.M
	if gf != 0 {
		goto d
	}
	goto b
bg:
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = cd
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jW
	ce = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cd
	fB = Fn10130(m, b+672, b+656)
	a = m.M
	if fB == 0 {
		goto b
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jY
	Fn10157(m, b+6368, b+640, 710072, 5798472)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aq
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cf
	aM = 0
	cg = aq & 4294967295
	if cg != 7 {
		Y = aM
		goto A
	}
	pR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	R = base.I32_trunc_sat_f64_u(pR)
	aN = e + R
	X = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	if X == 0 {
		Y = R
		goto A
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j0
	fD = Fn9094(m, b+624)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD != 0 {
		Y = R
		goto A
	}
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[1]))
	fH = *(*int32)(unsafe.Add(a, _consts[232]))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fG+fH+X*24)+22)))
	if fI == 0 {
		goto bh
	}
	Y = R
A:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j2
	Fn8826(m, b+6528, b+608)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	pS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	aO = base.I32_trunc_sat_f64_u(pS)
	fK = *(*int32)(unsafe.Add(a, uint32(e+aO)))
	aP = aM
	aQ = Y
	ab = fK
	ac = 65536
	aR = aO
bi:
	fQ = *(*int32)(unsafe.Add(a, _consts[233]))
	if ab == 0 {
		goto bj
	}
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[147]))
	S = fR
	T = aP + e + 4
	D = 0
bk:
	if ac != 65536 {
		goto bl
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = aS + aR
	fT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(fT) <= uint32(S) {
		goto bm
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(S) < uint32(fU) {
		goto bn
	}
bm:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ch
g:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(e+aQ)+6)))
	if ac == fY {
		goto i
	}
	if cg != 7 {
		goto bo
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[233]))
	if fZ == fQ {
		goto i
	}
bo:
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j6
	Fn9434(m, b+5648, b+592, b+576)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	if 1 < uint64(ck+-1) {
		goto bp
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	d3 = float64(0)
	if base.F64_gt(d2, d3)|base.F64_lt(d2, d3) == 1 {
		goto i
	}
	n = D
e:
	aY = S + 1
	if ab != aY {
		S = aY
		T = T + 12
		D = n
		goto bk
	}
bj:
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ge == 0 {
		goto bq
	}
	cv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = cv
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cv
	kD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kE
	Fn10004(m, l0, b+288, b+272)
	a = m.M
	goto c
br:
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = cb
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jC
	cc = 4683572088651382784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cb
	fv = Fn10130(m, b+2896, b+2880)
	a = m.M
	if fv == 0 {
		goto b
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jE
	Fn10157(m, b+6368, b+2864, 644304, 5798400)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = jG
	fx = *(*int32)(unsafe.Add(a, _consts[147]))
	fy = Fn10113(m, fx+6850, l2)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = k
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = jM
	Fn5914(m, b+6368, b+2848, l2, b+2832, b+2816, b+2800, b+2784)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = jO
	fA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fA == 0 {
		goto bs
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jS
	Fn10004(m, l0, b+2768, b+2752)
	a = m.M
	goto c
bt:
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = b9
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jA
	ca = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	fu = Fn10130(m, b+192, b+176)
	a = m.M
	if fu == 0 {
		goto al
	}
	goto d
af:
	if h != 195 {
		goto bu
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aL = fr
bv:
	if aL != 110 {
		goto b
	}
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = b7
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jy
	b8 = 4694478831682060288
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	ft = Fn10130(m, b+4400, b+4384)
	a = m.M
	if ft != 0 {
		goto f
	}
	goto b
ad:
	if h != 195 {
		goto bw
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	Q = fe
bx:
	switch Q + -110 {
	case 0:
		goto P
	case 1:
		goto by
	case 2:
		goto B
	case 3:
		goto b
	case 4:
		goto Q
	default:
	}
	if Q != 102 {
		goto b
	}
bz:
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = b3
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ju
	b4 = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = b3
	fp = Fn10130(m, b+4336, b+4320)
	a = m.M
	if fp == 0 {
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fq == 0 {
		goto be
	}
	b5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = b5
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b5
	jv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = jw
	Fn10004(m, l0, b+4304, b+4288)
	a = m.M
	goto c
ag:
	if h != 195 {
		goto bA
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aK = e7
bB:
	if aK != 105 {
		goto b
	}
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = bT
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = iT
	bU = 4694466187298340864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bT
	e9 = Fn10130(m, b+4048, b+4032)
	a = m.M
	if e9 == 0 {
		goto b
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = iV
	Fn10157(m, b+6368, b+4016, 127160, 5798688)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = iX
	fb = *(*int32)(unsafe.Add(a, _consts[147]))
	fc = Fn10113(m, fb+6850, l2)
	a = m.M
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = i
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = i3
	Fn5914(m, b+6368, b+4000, l2, b+3984, b+3968, b+3952, b+3936)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = ap
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = i4
	if 1 < uint64(ap+-1) {
		goto aA
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) != 1 {
		goto r
	}
	goto q
ah:
	if h != 195 {
		goto bC
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aJ = e4
bD:
	if aJ != 116 {
		goto b
	}
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bR
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = iR
	bS = 4694487765214035968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bR
	e6 = Fn10130(m, b+3776, b+3760)
	a = m.M
	if e6 != 0 {
		goto d
	}
	goto b
aa:
	if h != 195 {
		goto bE
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aI = e1
bF:
	aa = aI & 65535
	switch aa + -97 {
	case 0:
		goto br
	case 1:
		goto b
	case 2:
		goto bc
	default:
	}
	switch aa + -116 {
	case 0:
		goto aB
	case 1:
		goto am
	default:
	}
	if aa != 110 {
		goto b
	}
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = bP
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iP
	bQ = 4689017694865850368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bP
	e3 = Fn10130(m, b+2736, b+2720)
	a = m.M
	if e3 != 0 {
		goto d
	}
	goto b
Y:
	if h != 195 {
		goto bG
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aG = eX
bH:
	aH = aG & 65535
	switch aH + -109 {
	case 0:
		goto aR
	case 1:
		goto bI
	case 2, 3, 4, 5:
		goto b
	case 6:
		goto aU
	default:
	}
	if aH != 97 {
		goto b
	}
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = bL
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = iL
	bM = 4683856037529255936
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bL
	eZ = Fn10130(m, b+2240, b+2224)
	a = m.M
	if eZ != 0 {
		goto d
	}
	goto b
ae:
	if h != 195 {
		goto bJ
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aF = eU
bK:
	switch aF&65535 + -116 {
	case 0:
		goto a5
	case 1:
		goto bL
	default:
		goto b
	}
Z:
	if h != 195 {
		goto bM
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aD = eN
bN:
	aE = aD & 65535
	switch aE + -100 {
	case 0:
		goto bO
	case 1:
		goto bP
	case 2:
		goto bQ
	case 3, 4, 5, 6, 7, 9, 11:
		goto b
	case 8:
		goto aY
	case 10:
		goto bR
	case 12:
		goto a7
	default:
	}
	if aE != 118 {
		goto b
	}
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = bD
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iD
	bE = 4683253230279327744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bD
	eR = Fn10130(m, b+1584, b+1568)
	a = m.M
	if eR != 0 {
		goto d
	}
	goto b
ac:
	if h != 195 {
		goto bS
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aB = eI
bT:
	aC = aB & 65535
	switch aC + -108 {
	case 0:
		goto bU
	case 1, 2, 3, 5, 6, 8:
		goto b
	case 4:
		goto aX
	case 7:
		goto ba
	case 9:
		goto bV
	default:
	}
	switch aC + -98 {
	case 0:
		goto bW
	default:
		goto b
	case 2:
		goto a0
	}
ab:
	if h != 195 {
		goto bX
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	az = eF
bY:
	aA = az & 65535
	switch aA + -110 {
	case 0:
		goto bf
	case 1:
		goto bg
	case 2, 3:
		goto b
	case 4:
		goto aO
	case 5:
		goto bt
	default:
	}
	switch aA + -98 {
	case 0:
		goto bZ
	case 1:
		goto a3
	default:
		goto b
	}
bX:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	az = eG
	goto bY
bZ:
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = br
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ir
	bs = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	eH = Fn10130(m, b+256, b+240)
	a = m.M
	if eH != 0 {
		goto d
	}
	goto b
bS:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aB = eJ
	goto bT
bU:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = bx
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ix
	by = 4685220531459325952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bx
	eM = Fn10130(m, b+1104, b+1088)
	a = m.M
	if eM != 0 {
		goto d
	}
	goto b
bV:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = bv
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iv
	bw = 4689017419987943424
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	eL = Fn10130(m, b+1072, b+1056)
	a = m.M
	if eL != 0 {
		goto d
	}
	goto b
bW:
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = bt
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = it
	bu = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bt
	eK = Fn10130(m, b+1040, b+1024)
	a = m.M
	if eK != 0 {
		goto d
	}
	goto b
bM:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aD = eO
	goto bN
bQ:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = bH
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = iH
	bI = 4685522897156964352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bH
	eT = Fn10130(m, b+1648, b+1632)
	a = m.M
	if eT != 0 {
		goto d
	}
	goto b
bP:
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = bF
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iF
	bG = 4683224642977005568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bF
	eS = Fn10130(m, b+1616, b+1600)
	a = m.M
	if eS != 0 {
		goto d
	}
	goto b
bR:
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = bB
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iB
	bC = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bB
	eQ = Fn10130(m, b+1552, b+1536)
	a = m.M
	if eQ != 0 {
		goto d
	}
	goto b
bO:
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = bz
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iz
	bA = 4694452031086133248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bz
	eP = Fn10130(m, b+1520, b+1504)
	a = m.M
	if eP != 0 {
		goto d
	}
	goto b
bJ:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aF = eV
	goto bK
bL:
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = bJ
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iJ
	bK = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bJ
	eW = Fn10130(m, b+2144, b+2128)
	a = m.M
	if eW != 0 {
		goto d
	}
	goto b
bG:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aG = eY
	goto bH
bI:
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = bN
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = iN
	bO = 4694477526012002304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bN
	e0 = Fn10130(m, b+2272, b+2256)
	a = m.M
	if e0 != 0 {
		goto d
	}
	goto b
bE:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aI = e2
	goto bF
bC:
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aJ = e5
	goto bD
bA:
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aK = e8
	goto bB
bw:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	Q = ff
	goto bx
B:
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = b1
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = jc
	b2 = 4694481374302699520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = b1
	fj = Fn10130(m, b+4240, b+4224)
	a = m.M
	if fj == 0 {
		goto b
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = je
	Fn10157(m, b+6368, b+4208, 721248, 5799624)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = jg
	fl = *(*int32)(unsafe.Add(a, _consts[147]))
	fm = Fn10113(m, fl+6850, l2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = j
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = jm
	Fn5914(m, b+6368, b+4192, l2, b+4176, b+4160, b+4144, b+4128)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = jo
	fo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fo == 0 {
		goto a2
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = js
	Fn10004(m, l0, b+4112, b+4096)
	a = m.M
	goto c
Q:
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = bZ
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ja
	b0 = 4684526189866385408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bZ
	fi = Fn10130(m, b+4272, b+4256)
	a = m.M
	if fi != 0 {
		goto f
	}
	if Q != 112 {
		goto b
	}
	goto B
P:
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = bX
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = i8
	bY = 4694479725035257856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bX
	fh = Fn10130(m, b+4080, b+4064)
	a = m.M
	if fh != 0 {
		goto f
	}
	goto b
by:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = bV
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = i6
	bW = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bV
	fg = Fn10130(m, b+4368, b+4352)
	a = m.M
	if fg != 0 {
		goto f
	}
	switch base.I32_rotl(Q+-102, int32(31)) {
	case 0:
		goto bz
	default:
		goto b
	case 4:
		goto P
	case 5:
		goto B
	case 6:
		goto Q
	}
bu:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aL = fs
	goto bv
bs:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jU
	goto c
bh:
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	fO = *(*int32)(unsafe.Add(a, _consts[232]))
	fP = *(*int32)(unsafe.Add(a, uint32(fN+fO+X*24)+8))
	aP = fP + 8
	aQ = R
	ab = fL
	ac = X
	aR = 0
	goto bi
bl:
	aT = 4
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(T+aT))))
	if fW&aT == 0 {
		n = D
		goto e
	}
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(T+5))))
	if cj == 5 {
		n = D
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = cj
	fX = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_u(fX)
	goto g
bn:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	E = *(*int64)(unsafe.Add(a, uint32(aS+fV+S<<3)))
	if E == 0 {
		ci = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = ci
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ci
		goto g
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = E
		goto g
	}
	if E&4398046511104 != 0 {
		Fn9998(m, b+6512, E)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto g
i:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ka
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	V = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	Fn10157(m, b+6496, b+544, 710072, 5798544)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if aU != 72 {
		goto b0
	}
	if cl != 1 {
		goto C
	}
	if base.F64_gt(V, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(V, float64(4.294967296e+09)) == 0 {
		goto R
	}
	C = base.I32_trunc_sat_f64_u(V)
b1:
	if 2147483646 < uint32(C) {
		goto S
	}
	if base.F64_ne(V, base.F64_convert_i32_u(C)) != 0 {
		goto S
	}
	pT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	aW = base.I32_trunc_sat_f64_u(pT)
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = aX + aW
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(f3) <= uint32(C) {
		goto b2
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(C) < uint32(f4) {
		goto b3
	}
b2:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = cm
j:
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	if base.I32_wrap_i64(co) != 0 {
		cq = co
		goto b4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = base.F64_convert_i32_u(aW)
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kb
	Fn9424(m, b+6368, b+432, C)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	cq = kc
b4:
	pU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = pU
D:
	if D == 6 {
		goto b5
	}
	ga = Fn10113(m, fS+6850, l2)
	a = m.M
b5:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = l
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ky
	Fn5914(m, b+5616, b+416, l2, b+400, b+384, b+368, b+352)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	if 1 < uint64(cr+-1) {
		goto b6
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) == 1 {
		goto T
	}
	n = 6
	goto e
bp:
	if ck == 0 {
		n = D
		goto e
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j8
	f1 = Fn10003(m, b+560)
	a = m.M
	if f1 == 0 {
		n = D
		goto e
	}
	goto i
C:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kq
	Fn9878(m, b+6368, b+496, b+480)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = ks
	goto D
b0:
	if aU&-129 != 67 {
		goto C
	}
	if cl != 1 {
		goto C
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kk
	Fn9060(m, b+6368, b+528, b+512)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = km
	goto D
R:
	if base.F64_gt(V, float64(0)) != 0 {
		goto b7
	}
	aV = 0
b8:
	C = aV
	goto b1
b7:
	aV = -1
	goto b8
S:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kg
	Fn9878(m, b+6480, b+464, b+448)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto D
b3:
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	F = *(*int64)(unsafe.Add(a, uint32(aX+f5+C<<3)))
	if F == 0 {
		cn = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = cn
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = cn
		goto j
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = F
		goto j
	}
	if F&4398046511104 != 0 {
		Fn9998(m, b+6368, F)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto j
T:
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gd == 0 {
		goto b9
	}
	ct = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = ct
	cu = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ct
	kB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kC
	Fn10004(m, l0, b+320, b+304)
	a = m.M
	goto c
b6:
	cs = 6
	if cr == 0 {
		n = cs
		goto e
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kA
	gc = Fn10003(m, b+336)
	a = m.M
	if gc == 0 {
		n = cs
		goto e
	}
	goto T
b9:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
bq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
bb:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
z:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = k5
	Fn10157(m, b+6368, b+1968, 177440, 5799768)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = cK
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = p
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cJ
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = k9
	Fn5914(m, b+6368, b+1952, l2, b+1936, b+1920, b+1904, b+1888)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = lb
	goto O
a8:
	if ar == 0 {
		goto z
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = k3
	gq = Fn10003(m, b+1984)
	a = m.M
	if gq != 0 {
		goto O
	}
	goto z
a9:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lh
	goto c
a6:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
a4:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
a1:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lL
	goto c
aZ:
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = me
	goto c
aW:
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = my
	goto c
aV:
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mS
	goto c
y:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = m9
	Fn10157(m, b+6368, b+2400, 724344, 5799264)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c6
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = v
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c5
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = nd
	Fn5914(m, b+6368, b+2384, l2, b+2368, b+2352, b+2336, b+2320)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = nf
	goto N
aS:
	if as == 0 {
		goto y
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = m7
	g2 = Fn10003(m, b+2416)
	a = m.M
	if g2 != 0 {
		goto N
	}
	goto y
aT:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nl
	goto c
x:
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = nC
	Fn10157(m, b+6368, b+800, 724344, 5799120)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = da
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = x
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = nE
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c9
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nG
	Fn5914(m, b+6368, b+784, l2, b+768, b+752, b+736, b+720)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = nI
	goto M
aP:
	if at == 0 {
		goto x
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = nA
	hb = Fn10003(m, b+816)
	a = m.M
	if hb != 0 {
		goto M
	}
	goto x
aQ:
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nO
	goto c
t:
	a6 = U
	a7 = 0
	goto aJ
u:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dk
	goto v
aD:
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = nW
	Fn9207(m, b+6368, b+3600)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = nY
	hn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(hn) < 3 {
		goto E
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(ho) <= 2 {
		goto E
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	H = *(*int64)(unsafe.Add(a, uint32(e+hp)+16))
	if H == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(H) {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = H
F:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	if 1 < uint64(dj+-1) {
		goto cb
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	ed = float64(0)
	if base.F64_gt(ec, ed)|base.F64_lt(ec, ed) == 1 {
		goto t
	}
	L = f
	goto w
aE:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto v
E:
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = di
	goto F
ca:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto F
cb:
	if dj == 0 {
		L = f
		goto w
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = n0
	hq = Fn10003(m, b+3584)
	a = m.M
	if hq != 0 {
		goto t
	}
	L = f
	goto w
aH:
	a4 = 1
	if dn == 0 {
		U = a4
		f = L
		goto s
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = oe
	hu = Fn10003(m, b+3472)
	a = m.M
	if hu == 0 {
		U = a4
		f = L
		goto s
	}
	goto aI
aM:
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = op
	Fn10157(m, b+6368, b+3440, 158320, 5798904)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = av
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = oq
	if 1 < uint64(av+-1) {
		goto cc
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) == 1 {
		goto U
	}
h:
	hE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hE == 0 {
		goto cd
	}
	dr = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = dr
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dr
	oH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = oI
	Fn10004(m, l0, b+3264, b+3248)
	a = m.M
	goto c
aN:
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = on
	goto c
U:
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ou
	Fn10157(m, b+6368, b+3408, 158320, 5798976)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ow
	if a6&1 != 0 {
		goto ce
	}
	hA = Fn10113(m, a0, l2)
	a = m.M
ce:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = z
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = z
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = oC
	Fn5914(m, b+5296, b+3392, l2, b+3376, b+3360, b+3344, b+3328)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	if 1 < uint64(do+-1) {
		goto cf
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	ej = float64(0)
	if base.F64_gt(ei, ej)|base.F64_lt(ei, ej) != 1 {
		goto h
	}
cg:
	hD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hD == 0 {
		goto ch
	}
	dp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = dp
	dq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dp
	oF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = oG
	Fn10004(m, l0, b+3296, b+3280)
	a = m.M
	goto c
cc:
	if av == 0 {
		goto h
	}
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = os
	hy = Fn10003(m, b+3424)
	a = m.M
	if hy == 0 {
		goto h
	}
	goto U
cf:
	if do == 0 {
		goto h
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = oE
	hC = Fn10003(m, b+3312)
	a = m.M
	if hC == 0 {
		goto h
	}
	goto cg
ch:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
cd:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
az:
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oY
	goto c
m:
	bd = 0
	goto au
n:
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dE
	goto o
ao:
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = o6
	Fn9207(m, b+6368, b+3120)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = o8
	hR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(hR) < 3 {
		goto G
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(hS) <= 2 {
		goto G
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	J = *(*int64)(unsafe.Add(a, uint32(e+hT)+16))
	if J == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(J) {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = J
H:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	if 1 < uint64(dD+-1) {
		goto cj
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) == 1 {
		goto m
	}
	N = g
	goto p
ap:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto o
G:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = dC
	goto H
ci:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto H
cj:
	if dD == 0 {
		N = g
		goto p
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = pa
	hU = Fn10003(m, b+3104)
	a = m.M
	if hU != 0 {
		goto m
	}
	N = g
	goto p
as:
	bc = 1
	if dH == 0 {
		Z = bc
		g = N
		goto l
	}
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = po
	hY = Fn10003(m, b+2992)
	a = m.M
	if hY == 0 {
		Z = bc
		g = N
		goto l
	}
	goto at
ax:
	if dI == 0 {
		goto ck
	}
	dJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = dJ
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dJ
	py = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = pz
	Fn10004(m, l0, b+2960, b+2944)
	a = m.M
	goto c
ay:
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = px
	goto c
ck:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ak:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ai:
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pK
	Fn9072(m, b+6368, b+80)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto L
	goto L
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var eF, a, eG, eH, as, d, at, au, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, av, aw, eS, eT, eU, eV, ax, eW, eX, eY, ay, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, az, aA, P, fc, e, aB int32
	var fd, fe, ff, Q, fg, fh, fi, aC, fj, fk, fl, x, f, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, aD, u, aE, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, aF, o, fZ, aG, f0, f1, f2, f3, f4 int32
	var f5, f6, R, h, f7, aH, f8, f9, ga, gb, gc, gd, ge, gf, gg, aI int32
	var y, gh, aJ, gi, gj, gk, gl, gm, gn, aK, i, gp, aL, gq, gr, gs int32
	var gt, aM, j, gu, aN, gv, gw, B, C, aO, gx, gy, k, S, gz, gA int32
	var gB, gC, gD, gE, aP, gF, T, U, gG, aQ, aR, V, g, aS, aT, gH int32
	var gI, gJ, gK, gL, gM, aU, gN, gO, W, gP, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, gZ, g0, g1, aV, g2, aW, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, aX, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, X, hy, aY, l, hz, hA, aZ int32
	var hB, hC, a0, p, hD, hE, a1, hF, hG, hH, hI, hJ, hK, hL, z, D int32
	var hM, hN int32
	var c, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, a2 int64
	var a3, a4, a5, h2, h3, E, F, h4, h5, h6, a6, a7, a8, a9, ba, bb int64
	var A, bc, bd, be, bf, bg, h7, h8, h9, ia, G, ib, ic, id, ie, ig int64
	var ih, ii, ij, ik, il, bh, im, in, bi, bj, Y, Z, io, ip, iq, ir int64
	var is, it, bk, bl, bm, bn, iu, iv, iw, ix, H, iy, iz, iA, iB, iC int64
	var iD, iE, iF, bo, bp, bq, br, iG, iH, bs, bt, iI, bu, iJ, iK, bv int64
	var bw, q, iL, iM, r, bx, by, iN, iO, iP, iQ, iR, bz, bA, iS, bB int64
	var iT, I, J, bC, bD, iU, iV, iW, iX, iY, iZ, bE, i0, i1, bF, bG int64
	var bH, bI, i2, i3, i4, i5, i6, i7, bJ, bK, bL, bM, i8, i9, ja, jb int64
	var jc, jd, je, jf, bN, bO, bP, bQ, bR, bS, jg, jh, ji, jj, bT, jk int64
	var jl, jm, jn, jo, jp, bU, bV, jq, jr, bW, bX, js, jt, ju, jv, jw int64
	var jx, bY, bZ, jy, jz, b0, b1, jA, jB, b2, b3, jC, jD, jE, jF, b4 int64
	var jG, jH, jI, jJ, jK, jL, jM, b5, b6, b7, b8, b9, jN, jO, jP, ca int64
	var cb, cc, cd, ce, cf, jQ, jR, jS, jT, cg, ch, ci, cj, ck, cl, jU int64
	var jV, jW, jX, jY, cm, cn, co, cp, jZ, j0, cq, j1, j2, j3, cr, cs int64
	var j4, j5, j6, j7, j8, ct, j9, ka, kb, kc, kd, ke, kf, kg, kh, cu int64
	var cv, cw, cx, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, cy, cz int64
	var cA, kt, ku, cB, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, cC int64
	var cD, kG, kH, aa, kI, cE, kJ, kK, cF, cG, kL, kM, cH, cI, cJ, cK int64
	var kN, kO, cL, kP, kQ, kR, kS, kT, kU, kV, kW, kX, cM, cN, cO, cP int64
	var kY, kZ, k0, k1, cQ, cR, k2, k3, k4, k5, k6, k7, cS, k8, k9, la int64
	var lb, lc, ld, le, lf, lg, lh, li, lj, lk, cT, cU, ll, lm, ln, lo int64
	var lp, lq, cV, lr, ls, lt, lu, lv, cW, lw, lx, ly, lz, lA, cX, v int64
	var cY, cZ, lB, lC, lD, lE, lF, c0, lG, lH, lI, c1, c2, lJ, lK, c3 int64
	var c4, lL, lM, lN, lO, lP, lQ, ab, c5, c6, c7, lR, lS, c8, c9, s int64
	var lT, lU, t, da, db, lV, lW, lX, lY, lZ, l6, l7, l8, l9, ma, dc int64
	var mb, mc, md, dd, de, df, me, dg, dh, mf, mg, mh, mi, di, dj, mj int64
	var mk, ml, mm, dk, dl, mn, mo, dm, dn, mp, mq, mr, ms, mt, mu, mv int64
	var mw, mx, my, do, dp, K, mz, mA, dq, dr, mB, mC, mD, mE, mF, mG int64
	var mH, ds, mI, mJ, mK, dt, du, L, mL, dv, dw, ac, ad, mM, mN, mO int64
	var mP, mQ, mR, N, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, dx, m2 int64
	var m3, dy, dz, ae, af, m4, m5, m6, m7, m8, m9, dA, dB, dC, dD, na int64
	var nb, nc, nd, ne, nf, O, ng, nh, ni, nj, nk, nl, nm, nn, dE, dF int64
	var ag, ah, dG, dH, no, np, nq, nr, dI, dJ, ns, nt, nu, nv, nw, nx int64
	var ny, nz, dK, nA, nB, dL, dM, ai, aj, dN, dO, nC, nD, nE, nF, dP int64
	var dQ, ak, al, dR, dS, nG, nH, nI, nJ, dT, dU, nK, nL, nM, nN, nO int64
	var nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, dV, n1, n2, n3 int64
	var dW, dX, n4, n5, n6, n7, dY, n8, n9, oa, ob, oc, od, dZ, d0, oe int64
	var of, d1, d2, og, oh, oi, oj, d3, ok, ol, d4, om, d5, d6, on, oo int64
	var d7, d8, op, oq, or, d9, os, ot, ou, ov, ow, ox, oy, ea, oz, oA int64
	var oB, eb, ec, oC, oD, oE, oF, oG, oH, oI, oJ, am, oK, oL, oM, ed int64
	var ee, oN, ef, oO, oP, oQ, eg, eh, n, oR, oS, oT, oU, oV, oW, oX int64
	var oY, oZ, o0, o1, o2 int64
	var an, ao, o3, ei, ej, o4, ap, o5, ek, el, o6, em, en, eo, ep, o7 float64
	var o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn float64
	var po, w, aq, eq, pp, pq, er, es, ar, et, pr, ps, eu, ev, pt, ew float64
	var ex, ey, ez, eA, eB, pu, pv, pw, eC, px, py, eD, eE float64
	eF = m.G0
	a = eF - 7120
	m.G0 = a
	if 33030144 <= uint32(a+5056) {
		goto v
	}
	eG = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(eG-(a+5056)) < 131073 {
		goto v
	}
	Fn8678(m, a+5056)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	as = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	at = Fn10106(m, as, 2)
	b = m.M
	au = d + at
	*(*int32)(unsafe.Add(b, uint32(au))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = base.F64_convert_i32_u(at)
	hO = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = hP
	Fn10157(m, a+5024, a+3808, 3152, 4872768)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = hR
	Fn10157(m, l0, a+3792, 139696, 4872840)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = hT
	eK = Fn10129(m, a+3776, 98552, 18)
	b = m.M
	if eK != 0 {
		goto w
	}
	hU = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = hV
	Fn10157(m, a+5008, a+3760, 3152, 4872912)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = hX
	Fn10157(m, a+4992, a+3744, 139696, 4872984)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = hZ
	eN = Fn10129(m, a+3728, 98512, 12)
	b = m.M
	if eN != 0 {
		goto w
	}
	w = base.F64_convert_i32_u(l1)
x:
	cX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = cX
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = v
	cY = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = v
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = v
	cZ = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = v
	Fn8869(m, a+4560, a+1760, a+1744, a+1728)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = w
	k = d + l1
	S = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[336]))))
	aq = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[337])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = base.I64_extend_i32_u(S) & 255
	if 1 < uint32((S+-1)&255) {
		goto T
	}
	eq = float64(0)
	if base.F64_gt(aq, eq)|base.F64_lt(aq, eq) == 1 {
		goto y
	}
d:
	lP = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = lQ
	Fn10157(m, a+7104, a+1600, 594648, 4877232)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = ab
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = c5
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(b, uint32(l0))) = c5
	c6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = c6
	aP = 0
	c7 = ab & 4294967295
	if c7 == 72 {
		T = aP
		goto U
	}
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = lS
	Fn9115(m, a+7104, a+1584)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c8
	Fn10116(m, a+1568)
	b = m.M
	pp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[198])))
	T = base.I32_trunc_sat_f64_u(pp)
U:
	U = d + T
	gG = 0
	aQ = *(*int32)(unsafe.Add(b, _consts[147]))
	pq = *(*float64)(unsafe.Add(b, uint32(l0)))
	aR = base.I32_trunc_sat_f64_u(pq)
	V = d + aR
	g = aP
	aS = gG
V:
	if c7 != 72 {
		goto W
	}
	aT = *(*int32)(unsafe.Add(b, uint32(V)))
	if aT <= g {
		goto e
	}
	if uint32(aT) <= uint32(g) {
		goto f
	}
	gH = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if uint32(gH) <= uint32(g) {
		goto f
	}
	gI = *(*int32)(unsafe.Add(b, uint32(V)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+gI+g<<3)))
	if s == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(s) {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = s
g:
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = ee
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = oN
	if base.I32_wrap_i64(ee) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = base.F64_convert_i32_u(aR)
	ef = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ef
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = oO
	Fn9424(m, a+7104, a+128, g)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = oP
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = oQ
Y:
	z = a + 4944
	D = g + 1
h:
	eg = *(*int64)(unsafe.Add(b, uint32(z)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(z)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = eg
	if aS&1 != 0 {
		goto Z
	}
	hM = Fn10113(m, aQ+8001, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = base.F64_convert_i32_u(hM)
Z:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = n
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = oR
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = oS
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = n
	oT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = oT
	oU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = oU
	oV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = oW
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = oY
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o0
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a))) = o2
	Fn511(m, a+7104, a+112, l1, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	hN = m.ExcPending
	if hN == 0 {
		g = D
		aS = 1
		goto V
	}
a:
	return
w:
	h0 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = h1
	Fn10157(m, a+7104, a+3712, 3152, 4873056)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = a2
	Fn10157(m, a+7104, a+3696, 597000, 4873128)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = a4
	Fn10157(m, a+4960, a+3680, 596928, 4873200)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = h3
	Fn10157(m, a+4944, a+3664, 621912, 4873272)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	if E == 0 {
		goto aa
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	if E != 7 {
		F = E
		ao = an
		goto z
	}
	if base.I32_trunc_sat_f64_u(an) != 0 {
		F = E
		ao = an
		goto z
	}
aa:
	av = 0
	aw = Fn10106(m, av, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aw))) = av
	F = 72
	ao = base.F64_convert_i32_u(aw)
z:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = F
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = h6
	Fn10157(m, a+7104, a+3648, 3152, 4873344)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = a6
	Fn10157(m, a+7104, a+3632, 597000, 4873416)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = a8
	Fn10157(m, a+7104, a+3616, 596928, 4873488)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = ba
	Fn10157(m, a+7104, a+3600, 263232, 4873560)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = A
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = A
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = bc
	if A == 0 {
		goto A
	}
	o3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	ax = base.I32_trunc_sat_f64_u(o3)
	if A != 7 {
		goto ab
	}
	if ax == 0 {
		goto A
	}
ab:
	eW = 0
	eX = *(*int32)(unsafe.Add(b, _consts[147]))
	eY = Fn10113(m, eX+7999, eW)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = base.F64_convert_i32_u(eY)
	ay = base.I32_wrap_i64(A)
	if ay == 81 {
		goto ac
	}
	if ay != 72 {
		goto ad
	}
	eZ = *(*int32)(unsafe.Add(b, uint32(d+ax)+12))
	if eZ == 0 {
		goto ae
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bd
	Fn10157(m, a+4832, a+3440, 97256, 4873776)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bf
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ia
	Fn9870(m, a+4864, a+3424, a+3408, a+3392)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
af:
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = ij
B:
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bo
	bp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = bp
	bq = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = bq
	br = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = br
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = bq
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = iH
	Fn8869(m, a+4912, a+3264, a+3248, a+3232)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = bt
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = iI
	bu = bt & 4294967295
	if bu == 72 {
		goto ag
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = iK
	Fn9115(m, a+7104, a+3216)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bv
	Fn10116(m, a+3200)
	b = m.M
ag:
	az = d + l1
	o4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[198])))
	aA = base.I32_trunc_sat_f64_u(o4)
	P = d + aA
	fc = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
	ap = base.F64_convert_i32_u(l1)
	e = 0
b:
	if bu != 72 {
		goto ah
	}
	aB = *(*int32)(unsafe.Add(b, uint32(P)))
	if aB <= e {
		goto i
	}
	if uint32(aB) <= uint32(e) {
		goto j
	}
	fd = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(fd) <= uint32(e) {
		goto j
	}
	fe = *(*int32)(unsafe.Add(b, uint32(P)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+fe+e<<3)))
	if q == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(q) {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = q
k:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = bA
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = iS
	if base.I32_wrap_i64(bA) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(aA)
	bB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bB
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = iT
	Fn9424(m, a+4928, a+3136, e)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
aj:
	x = a + 4928
	f = e + 1
l:
	I = *(*int64)(unsafe.Add(b, uint32(x)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = I
	J = *(*int64)(unsafe.Add(b, uint32(x)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = I
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = I
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = I
	Fn10157(m, a+7104, a+3120, 139696, 4873920)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bC
	fn = Fn10129(m, a+3104, 624000, 6)
	b = m.M
	if fn != 0 {
		goto ak
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = iV
	Fn10157(m, a+4896, a+3088, 139696, 4873992)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = iX
	fp = Fn10129(m, a+3072, 624152, 16)
	b = m.M
	if fp == 0 {
		e = f
		goto b
	}
ak:
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = iZ
	Fn8778(m, a+4416, a+3056)
	b = m.M
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if 1 < uint64(bE+-1) {
		goto al
	}
	em = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	en = float64(0)
	if base.F64_gt(em, en)|base.F64_lt(em, en) == 1 {
		goto C
	}
D:
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = jf
	Fn10157(m, a+7104, a+2896, 3152, 4874280)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bN
	Fn10157(m, a+7104, a+2880, 183536, 4874352)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bP
	Fn10157(m, a+7104, a+2864, 111736, 4874424)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = bS
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = jh
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bR
	Fn8803(m, a+7104, a+2848, a+2832)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = jj
am:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	if 1 < uint64(bT+-1) {
		goto an
	}
	eo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) != 1 {
		e = f
		goto b
	}
ao:
	jm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = jp
	Fn10157(m, a+7104, a+2800, 139696, 4874496)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = bU
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = jr
	Fn10157(m, a+7104, a+2784, 3152, 4874568)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = bX
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	jv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = jv
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ju
	Fn9870(m, a+4784, a+2768, a+2752, a+2736)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = jx
	Fn10157(m, a+7104, a+2720, 139696, 4874640)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bY
	fF = Fn10129(m, a+2704, 645368, 6)
	b = m.M
	if fF == 0 {
		e = f
		goto b
	}
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = jz
	Fn10157(m, a+7104, a+2688, 139696, 4875432)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = b0
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = jB
	Fn10157(m, a+7104, a+2672, 592328, 4875504)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = b2
	aD = 2
	Fn9120(m, a+7104, aD)
	b = m.M
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = jD
	o7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	u = d + base.I32_trunc_sat_f64_u(o7)
	o8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*float64)(unsafe.Add(b, uint32(u)+24)) = o8
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*uint8)(unsafe.Add(b, uint32(u)+16)) = uint8(jE)
	o9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*float64)(unsafe.Add(b, uint32(u)+32)) = o9
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*uint8)(unsafe.Add(b, uint32(u)+17)) = uint8(jF)
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(aD)
	aE = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[340])))
	if aE != 0 {
		goto ap
	}
	fI = Fn10115(m, 653336)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = base.F64_convert_i32_u(fI)
	b4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = b4
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = jI
	Fn9394(m, a+7104, a+2656, 2407776, a+2640)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
aq:
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = jK
	Fn6038(m, a+4768, a+2624)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = jM
	Fn10157(m, a+7104, a+2608, 3152, 4875576)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = b5
	Fn10157(m, a+7104, a+2592, 183536, 4875648)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = b7
	Fn10157(m, a+7104, a+2576, 368, 4875720)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = b9
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = jN
	if base.I32_wrap_i64(b9) != 7 {
		goto ar
	}
	pa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	if base.I32_trunc_sat_f64_u(pa) == 0 {
		goto E
	}
ar:
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = jP
	Fn10157(m, a+7104, a+2560, 3152, 4875792)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ca
	Fn10157(m, a+7104, a+2544, 183536, 4875864)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cc
	Fn10157(m, a+7104, a+2528, 368, 4875936)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = ce
	Fn10157(m, a+4720, a+2512, 139696, 4876008)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = jR
	fS = Fn10129(m, a+2496, 469880, 5)
	b = m.M
	if fS == 0 {
		goto E
	}
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = jT
	Fn10157(m, a+7104, a+2480, 3152, 4876080)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = cg
	Fn10157(m, a+7104, a+2464, 183536, 4876152)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ci
	Fn10157(m, a+7104, a+2448, 368, 4876224)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ck
	Fn10157(m, a+4704, a+2432, 3152, 4876296)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	if jU&4294967167 != 67 {
		goto as
	}
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = jW
at:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cm
	co = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = co
	cp = 4681425292198150144
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cp
	Fn10143(m, a+7104, 3, a+4336)
	b = m.M
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = j0
au:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = ap
	cq = int64(*(*uint8)(unsafe.Add(b, uint32(az)+1104)))
	pb = *(*float64)(unsafe.Add(b, uint32(az)+1096))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = pb
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = j2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = cq
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = j3
	Fn10157(m, a+7104, a+2400, 465008, 4876368)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = cr
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = j5
	aF = 3
	Fn9120(m, a+7104, aF)
	b = m.M
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = j7
	pc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	o = d + base.I32_trunc_sat_f64_u(pc)
	*(*int64)(unsafe.Add(b, uint32(o)+32)) = 4693859737916145664
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = 4693859600477192192
	fZ = 50115
	*(*uint16)(unsafe.Add(b, uint32(o)+16)) = uint16(fZ)
	pd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*float64)(unsafe.Add(b, uint32(o)+40)) = pd
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*uint8)(unsafe.Add(b, uint32(o)+18)) = uint8(j8)
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(aF)
	aG = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[341])))
	if aG != 0 {
		goto av
	}
	f0 = Fn10115(m, 653424)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_u(f0)
	ct = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ct
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = kb
	Fn9394(m, a+7104, a+2384, 2407848, a+2368)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
aw:
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = kh
	Fn9870(m, a+7104, a+2352, a+2336, a+2320)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = cu
	Fn10157(m, a+7104, a+2304, 593496, 4876440)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = cw
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = kj
	Fn10157(m, a+4656, a+2288, 3152, 4876512)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = kl
	Fn10157(m, a+4640, a+2272, 128032, 4876584)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	if ko&4294967167 != 67 {
		goto ax
	}
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = kq
ay:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cy
	cA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 4693860425110913024
	R = 3
	Fn10143(m, a+4592, R, a+4272)
	b = m.M
	Fn9120(m, a+4576, R)
	b = m.M
	pe = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	h = d + base.I32_trunc_sat_f64_u(pe)
	f7 = 195
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(f7)
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4688354277037441024
	pf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(b, uint32(h)+32)) = pf
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*uint8)(unsafe.Add(b, uint32(h)+17)) = uint8(kt)
	pg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(b, uint32(h)+40)) = pg
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*uint8)(unsafe.Add(b, uint32(h)+18)) = uint8(ku)
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(R)
	aH = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[342])))
	if aH != 0 {
		goto az
	}
	f8 = Fn10115(m, 653488)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = base.F64_convert_i32_u(f8)
	cB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cB
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = kx
	Fn9394(m, a+7104, a+2240, 2407920, a+2224)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
aA:
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = kD
	Fn9870(m, a+4672, a+2208, a+2192, a+2176)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = kF
	Fn10157(m, a+7104, a+2160, 139696, 4876656)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = cC
	gc = Fn10129(m, a+2144, 624000, 6)
	b = m.M
	if gc == 0 {
		goto F
	}
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = kH
	Fn10157(m, a+7104, a+2128, 592328, 4876728)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = aa
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = kI
	if aa == 0 {
		goto aB
	}
	if aa != 7 {
		goto G
	}
	ph = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	if base.I32_trunc_sat_f64_u(ph) != 0 {
		goto G
	}
aB:
	cE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = cE
aC:
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = kM
	gf = Fn10129(m, a+2096, 624672, 21)
	b = m.M
	if gf == 0 {
		goto F
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cH
	Fn10157(m, a+7104, a+2080, 593496, 4876872)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = cJ
	aI = 2
	Fn9120(m, a+7104, aI)
	b = m.M
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = kO
	pi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	y = d + base.I32_trunc_sat_f64_u(pi)
	gh = 50115
	*(*uint16)(unsafe.Add(b, uint32(y)+16)) = uint16(gh)
	*(*int64)(unsafe.Add(b, uint32(y)+32)) = 4693861043586203648
	*(*int64)(unsafe.Add(b, uint32(y)+24)) = 4693860974866726912
	*(*uint16)(unsafe.Add(b, uint32(y))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[343])))
	if aJ != 0 {
		goto aD
	}
	gi = Fn10115(m, 653640)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_convert_i32_u(gi)
	cL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cL
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = kR
	Fn9394(m, a+7104, a+2064, 2407992, a+2048)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
aE:
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = kX
	Fn9870(m, a+7104, a+2032, a+2016, a+2000)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
F:
	gl = *(*int32)(unsafe.Add(b, uint32(au)+12))
	if gl == 0 {
		goto aF
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = cN
	cO = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = cO
	cP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cP
	Fn9303(m, a+7104, a+1984, a+1968, -378767545)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = k1
	Fn10157(m, a+7104, a+1952, 3152, 4876944)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = cQ
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = k3
	aK = 3
	Fn9120(m, a+7104, aK)
	b = m.M
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = k5
	pj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	i = d + base.I32_trunc_sat_f64_u(pj)
	gp = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(gp)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4693609599020826624
	pk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = pk
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(k6)
	pl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = pl
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(k7)
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(aK)
	aL = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[344])))
	if aL != 0 {
		goto aG
	}
	gq = Fn10115(m, 653672)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = base.F64_convert_i32_u(gq)
	cS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = cS
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = la
	Fn9394(m, a+7104, a+1936, 2408064, a+1920)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
aH:
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = lg
	Fn9870(m, a+7104, a+1904, a+1888, a+1872)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = li
	e = f
	goto b
H:
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = iF
	goto B
m:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = H
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = iB
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = H
	Fn9106(m, a+7104, a+3488, a+3472, a+3456)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = iD
	goto H
A:
	Fn10017(m, 42, 97192)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = bk
	Fn10157(m, a+4736, a+3328, 97256, 6274104)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = bm
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ix
	Fn9870(m, a+4880, a+3312, a+3296, a+3280)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto B
ac:
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = il
	Fn8778(m, a+4512, a+3584)
	b = m.M
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if 1 < uint64(bh+-1) {
		goto aI
	}
	ei = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	ej = float64(0)
	if base.F64_gt(ei, ej)|base.F64_lt(ei, ej) == 1 {
		goto I
	}
	goto m
ae:
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = G
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = G
	Fn8733(m, a+7104, a+3376, a+3360, a+3344)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = ih
	goto af
I:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = bi
	Fn10157(m, a+7104, a+3552, 97256, 4873848)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = Y
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = ir
	Fn9870(m, a+7104, a+3536, a+3520, a+3504)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = it
	goto H
aI:
	if bh == 0 {
		goto m
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = in
	e3 = Fn10003(m, a+3568)
	b = m.M
	if e3 == 0 {
		goto m
	}
	goto I
j:
	bz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = bz
	goto k
i:
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	if iP != 0 {
		goto aJ
	}
	o6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	if base.I32_trunc_sat_f64_u(o6) == 0 {
		w = ap
		goto x
	}
aJ:
	Fn10117(m)
	b = m.M
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = iR
	Fn9116(m, a+7104, a+3152)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	w = ap
	goto x
ah:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = iM
	Fn9207(m, a+4816, a+3184)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	o5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	Q = d + base.I32_trunc_sat_f64_u(o5)
	fg = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(fg) < 3 {
		goto n
	}
	fh = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(fh) <= 2 {
		goto n
	}
	fi = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+fi)+16))
	if r == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(r) {
		goto aK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = r
o:
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	if 1 < uint64(by+-1) {
		goto aL
	}
	ek = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) != 1 {
		x = a + 4816
		f = e
		goto l
	}
	goto i
ai:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto k
n:
	bx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = bx
	goto o
aK:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto o
aL:
	aC = a + 4816
	if by == 0 {
		x = aC
		f = e
		goto l
	}
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = iO
	fj = Fn10003(m, a+3168)
	b = m.M
	if fj == 0 {
		x = aC
		f = e
		goto l
	}
	goto i
C:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = bG
	bH = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = bH
	bI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bI
	Fn9303(m, a+7104, a+3024, a+3008, -1535856657)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = i5
	Fn10157(m, a+4848, a+2992, 3152, 4874064)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = i7
	Fn10157(m, a+7104, a+2976, 183536, 4874136)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bJ
	Fn10157(m, a+7104, a+2960, 111736, 4874208)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = bM
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bL
	Fn9870(m, a+7104, a+2944, a+2928, a+2912)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = jd
	goto am
al:
	if bE == 0 {
		goto D
	}
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = i1
	fq = Fn10003(m, a+3040)
	b = m.M
	if fq == 0 {
		goto D
	}
	goto C
an:
	if bT == 0 {
		e = f
		goto b
	}
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = jl
	fA = Fn10003(m, a+2816)
	b = m.M
	if fA == 0 {
		e = f
		goto b
	}
	goto ao
ap:
	*(*uint16)(unsafe.Add(b, uint32(u)+6)) = uint16(aE)
	goto aq
E:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = 4659149736375222272
	goto au
as:
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = jY
	Fn9072(m, a+7104, a+2416)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto at
av:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(aG)
	goto aw
ax:
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ks
	Fn9072(m, a+7104, a+2256)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto ay
az:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(aH)
	goto aA
G:
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = kK
	Fn10157(m, a+7104, a+2112, 139696, 4876800)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = cF
	goto aC
aD:
	*(*uint16)(unsafe.Add(b, uint32(y)+6)) = uint16(aJ)
	goto aE
aF:
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = lk
	Fn10157(m, a+7104, a+1856, 3152, 4877016)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = cT
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = lm
	aM = 3
	Fn9120(m, a+7104, aM)
	b = m.M
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = lo
	pm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	j = d + base.I32_trunc_sat_f64_u(pm)
	gu = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(gu)
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4693609599020826624
	pn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = pn
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(lp)
	po = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*float64)(unsafe.Add(b, uint32(j)+40)) = po
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222])))
	*(*uint8)(unsafe.Add(b, uint32(j)+18)) = uint8(lq)
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[345])))
	if aN != 0 {
		goto aM
	}
	gv = Fn10115(m, 653712)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = base.F64_convert_i32_u(gv)
	cV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cV
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = lt
	Fn9394(m, a+7104, a+1840, 2408136, a+1824)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
aN:
	B = Fn10049(m, fc, 72)
	b = m.M
	C = d + B
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = B + 16
	aO = 0
	*(*int32)(unsafe.Add(b, uint32(C))) = aO
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = lv
	Fn10109(m, B, aO, a+1808)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(C))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = base.F64_convert_i32_u(B)
	cW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = cW
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ly
	Fn9301(m, a+7104, a+1792, a+1776)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = lz
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = lA
	e = f
	goto b
aG:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(aL)
	goto aH
aM:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(aN)
	goto aN
y:
	lD = *(*int64)(unsafe.Add(b, _consts[346]))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = lD
	lE = *(*int64)(unsafe.Add(b, _consts[347]))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = lE
	Fn10157(m, a+7104, a+1696, 97312, 4877088)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = lF
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = c0
	lG = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = lI
	Fn10157(m, a+7104, a+1680, 434200, 4877160)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = c1
	lJ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = lK
	Fn1980(m, a+7104, l1, a+1664)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = c4
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	lO = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = lO
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = lN
	Fn9870(m, a+7104, a+1648, a+1632, a+1616)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto d
T:
	if S&255 == 0 {
		goto d
	}
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = lC
	gz = Fn10003(m, a+1712)
	b = m.M
	if gz == 0 {
		goto d
	}
	goto y
f:
	ed = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = ed
	goto g
e:
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	if lX != 0 {
		goto aO
	}
	if T == 0 {
		goto aP
	}
aO:
	Fn10117(m)
	b = m.M
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = lZ
	Fn9116(m, a+7104, a+1520)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
aP:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = w
	W = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[336]))))
	ar = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[337])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = base.I64_extend_i32_u(W) & 255
	if 1 < uint32((W+-1)&255) {
		goto aQ
	}
	et = float64(0)
	if base.F64_gt(ar, et)|base.F64_lt(ar, et) == 1 {
		goto J
	}
p:
	nW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = nY
	nZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = nZ
	Fn10157(m, a+7104, a+512, 659680, 4917624)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n0
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = dV
	n1 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = n2
	n3 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = n3
	Fn10157(m, a+7104, a+496, 594632, 4917696)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = dX
	n4 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = n6
	n7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = n7
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dW
	Fn9870(m, a+3888, a+480, a+464, a+448)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	if 1 < uint64(dY+-1) {
		goto aR
	}
	ey = *(*float64)(unsafe.Add(b, uint32(a)+3888))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) == 1 {
		goto K
	}
c:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = w
	d4 = int64(*(*uint8)(unsafe.Add(b, uint32(k)+1120)))
	pu = *(*float64)(unsafe.Add(b, uint32(k)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = pu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d4
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = om
	Fn10157(m, a+7104, a+320, 487464, 4917912)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = d5
	X = Fn10106(m, 0, 2)
	b = m.M
	on = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = on
	oo = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = oo
	Fn10157(m, a+7104, a+304, 128032, 4917984)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = d7
	aY = 3
	Fn9120(m, a+7104, aY)
	b = m.M
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = op
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = oq
	pv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	l = d + base.I32_trunc_sat_f64_u(pv)
	hz = 195
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(hz)
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4688354277037441024
	pw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*float64)(unsafe.Add(b, uint32(l)+32)) = pw
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*uint8)(unsafe.Add(b, uint32(l)+17)) = uint8(or)
	hA = 7
	*(*uint8)(unsafe.Add(b, uint32(l)+18)) = uint8(hA)
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[348])))
	if aZ != 0 {
		goto aS
	}
	hB = Fn10115(m, 659752)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3856)) = base.F64_convert_i32_u(hB)
	d9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d9
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = os
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ou
	Fn9394(m, a+7104, a+288, 2415120, a+272)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
aT:
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ov
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ow
	Fn10112(m, X, 0, a+256)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+X))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = 72
	eC = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = eC
	a0 = 3
	Fn9120(m, a+7104, a0)
	b = m.M
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = ox
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = oy
	px = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	p = d + base.I32_trunc_sat_f64_u(px)
	hD = 195
	*(*uint8)(unsafe.Add(b, uint32(p)+16)) = uint8(hD)
	hE = 18439
	*(*uint16)(unsafe.Add(b, uint32(p)+17)) = uint16(hE)
	*(*int64)(unsafe.Add(b, uint32(p)+24)) = 4693913957583290368
	*(*int64)(unsafe.Add(b, uint32(p)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(p)+40)) = eC
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(a0)
	a1 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[349])))
	if a1 != 0 {
		goto aU
	}
	hF = Fn10115(m, 659792)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = base.F64_convert_i32_u(hF)
	ea = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ea
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = oA
	oB = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = oB
	Fn9394(m, a+7104, a+240, 2415192, a+224)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
aV:
	eb = 2
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = eb
	ec = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ec
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = oC
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = oE
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = oF
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eb
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = oG
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = oH
	Fn9876(m, a+7104, a+208, a+192, a+176, a+160)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
L:
	hI = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	if hI != 72 {
		goto aW
	}
	py = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	hJ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(py))))
	eE = base.F64_convert_i32_u(hJ)
aX:
	if base.F64_ne(eE, float64(0)) != 0 {
		goto q
	}
aY:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
aZ:
	m.G0 = a + 7120
	return
W:
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = lU
	Fn9207(m, a+4624, a+1552)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(gK) < 3 {
		goto r
	}
	gL = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(gL) <= 2 {
		goto r
	}
	gM = *(*int32)(unsafe.Add(b, uint32(U)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+gM)+16))
	if t == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(t) {
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = t
s:
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	if 1 < uint64(db+-1) {
		goto a1
	}
	er = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	es = float64(0)
	if base.F64_gt(er, es)|base.F64_lt(er, es) != 1 {
		z = a + 4624
		D = g
		goto h
	}
	goto e
X:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
r:
	da = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = da
	goto s
a0:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto s
a1:
	aU = a + 4624
	if db == 0 {
		z = aU
		D = g
		goto h
	}
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = lW
	gN = Fn10003(m, a+1536)
	b = m.M
	if gN == 0 {
		z = aU
		D = g
		goto h
	}
	goto e
J:
	l8 = *(*int64)(unsafe.Add(b, _consts[346]))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = l8
	l9 = *(*int64)(unsafe.Add(b, _consts[347]))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = l9
	Fn10157(m, a+7104, a+1488, 97312, 4916760)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ma
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = dc
	mb = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = md
	Fn10157(m, a+7104, a+1472, 434200, 4916832)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = de
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = de
	df = int64(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[350]))))
	pr = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[351])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = pr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = df
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = df
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = me
	Fn10157(m, a+7104, a+1456, 6328, 4916904)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = dg
	mf = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = mi
	Fn10157(m, a+7104, a+1440, 659008, 4916976)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = di
	mj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = mk
	ml = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = mm
	Fn10157(m, a+7104, a+1424, 139696, 4917048)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = dk
	mn = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = mo
	Fn10157(m, a+7104, a+1408, 594632, 4917120)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = dn
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = mq
	mr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	ms = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ms
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = mr
	Fn9870(m, a+4688, a+1392, a+1376, a+1360)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	mw = *(*int64)(unsafe.Add(b, uint32(l3)))
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = my
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = mw
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = mv
	Fn9870(m, a+7104, a+1344, a+1328, a+1312)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = dp
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = K
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = mA
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dp
	Fn9870(m, a+7104, a+1296, a+1280, a+1264)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = dr
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	mE = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = mE
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = mD
	Fn9870(m, a+7104, a+1248, a+1232, a+1216)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(b, _consts[346]))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = mF
	mG = *(*int64)(unsafe.Add(b, _consts[347]))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = mG
	Fn10157(m, a+7104, a+1200, 97312, 4917192)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = mH
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = ds
	mI = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = mK
	Fn10157(m, a+7104, a+1184, 434200, 4917264)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = du
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = du
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = dt
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = L
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = mL
	if L == 0 {
		goto M
	}
	ps = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	aV = base.I32_trunc_sat_f64_u(ps)
	if L != 7 {
		goto a2
	}
	if aV == 0 {
		goto M
	}
a2:
	g2 = Fn10113(m, aQ+8000, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = base.F64_convert_i32_u(g2)
	aW = base.I32_wrap_i64(L)
	if aW == 81 {
		goto a3
	}
	if aW != 72 {
		goto a4
	}
	g3 = *(*int32)(unsafe.Add(b, uint32(d+aV)+12))
	if g3 == 0 {
		goto a5
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dv
	Fn10157(m, a+7104, a+1024, 97256, 4917336)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ac
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = mP
	Fn9870(m, a+7104, a+1008, a+992, a+976)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mR
a6:
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = mZ
N:
	aX = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	if aX == 81 {
		goto a7
	}
	if aX != 72 {
		goto a8
	}
	pt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	he = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(pt))+12))
	if he == 0 {
		goto a9
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dE
	Fn10157(m, a+7104, a+720, 97264, 4917480)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = ag
	dG = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = dG
	dH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ag
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = no
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = np
	Fn9870(m, a+7104, a+704, a+688, a+672)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = nq
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = nr
ba:
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = nw
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = nx
O:
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = nQ
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = nS
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = nV
	Fn9870(m, a+7104, a+560, a+544, a+528)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto p
aQ:
	if W&255 == 0 {
		goto p
	}
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = l7
	gP = Fn10003(m, a+1504)
	b = m.M
	if gP == 0 {
		goto p
	}
	goto J
P:
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = nm
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = nn
	goto N
t:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = O
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ng
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ni
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = nj
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = O
	Fn9106(m, a+7104, a+1072, a+1056, a+1040)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = nk
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = nl
	goto P
M:
	Fn10017(m, 42, 97192)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dA
	Fn10157(m, a+4608, a+912, 97256, 6276048)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dC
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = na
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = nd
	Fn9870(m, a+7104, a+896, a+880, a+864)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = ne
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = nf
	goto N
a3:
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = m1
	Fn8778(m, a+4016, a+1168)
	b = m.M
	dx = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	if 1 < uint64(dx+-1) {
		goto bb
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+4016))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) == 1 {
		goto Q
	}
	goto t
a5:
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = N
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = mV
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = N
	Fn8733(m, a+7104, a+960, a+944, a+928)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = mX
	goto a6
Q:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dy
	Fn10157(m, a+7104, a+1136, 97256, 4917408)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ae
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = m7
	Fn9870(m, a+7104, a+1120, a+1104, a+1088)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = m8
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = m9
	goto P
bb:
	if dx == 0 {
		goto t
	}
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = m3
	g7 = Fn10003(m, a+1152)
	b = m.M
	if g7 == 0 {
		goto t
	}
	goto Q
R:
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = nP
	goto O
u:
	dT = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = dT
	dU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = dU
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = nL
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dU
	Fn9179(m, a+7104, a+752, a+736)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = nM
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = nN
	goto R
a8:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dP
	Fn10157(m, a+7104, a+624, 97264, 6276120)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = al
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = al
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = ak
	dR = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = dR
	dS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ak
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = nH
	Fn9870(m, a+7104, a+608, a+592, a+576)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = nJ
	goto O
a7:
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = nz
	Fn8778(m, a+3952, a+848)
	b = m.M
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	if 1 < uint64(dK+-1) {
		goto bc
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto S
	}
	goto u
a9:
	dI = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = dI
	dJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = dJ
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ns
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = nt
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dJ
	Fn9192(m, a+7104, a+656, a+640)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = nu
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = nv
	goto ba
S:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dL
	Fn10157(m, a+7104, a+816, 97264, 4917552)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = ai
	dN = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = dN
	dO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ai
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = nC
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = nD
	Fn9870(m, a+7104, a+800, a+784, a+768)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = nE
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = nF
	goto R
bc:
	if dK == 0 {
		goto u
	}
	nA = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = nB
	hi = Fn10003(m, a+832)
	b = m.M
	if hi == 0 {
		goto u
	}
	goto S
K:
	oa = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = oa
	ob = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = oc
	od = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = od
	Fn10157(m, a+7104, a+416, 139696, 4917768)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = dZ
	oe = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = oe
	of = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = of
	Fn10157(m, a+7104, a+400, 594632, 4917840)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = d2
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = og
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	oj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = oj
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = oi
	Fn9870(m, a+3872, a+384, a+368, a+352)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	if 1 < uint64(d3+-1) {
		goto bd
	}
	eA = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	eB = float64(0)
	if base.F64_gt(eA, eB)|base.F64_lt(eA, eB) != 1 {
		goto c
	}
	goto L
aR:
	if dY == 0 {
		goto c
	}
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n8
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n9
	hs = Fn10003(m, a+432)
	b = m.M
	if hs == 0 {
		goto c
	}
	goto K
bd:
	if d3 == 0 {
		goto c
	}
	ok = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ok
	ol = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ol
	hw = Fn10003(m, a+336)
	b = m.M
	if hw != 0 {
		goto L
	}
	goto c
aS:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(aZ)
	goto aT
aU:
	*(*uint16)(unsafe.Add(b, uint32(p)+6)) = uint16(a1)
	goto aV
q:
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = oM
	goto aZ
be:
	if base.I32_wrap_i64(am) != 1 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(eD) == 0 {
		goto aY
	}
	goto q
aW:
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = oI
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = oJ
	Fn9872(m, a+7104, a+144)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = am
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = oK
	eD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	if am != 1 {
		goto be
	}
	eE = eD
	goto aX
}

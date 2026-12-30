package p27

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p26"
	"math"
	"unsafe"
)

func Fn148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dM, b, dN, dO, dP, a8, a9, dQ, dR, dS, dT, f, d, K, dU, ba int32
	var dV, L, dW, bb, dX, N, dY, dZ, d0, d1, d2, d3, bc, d4, bd, be int32
	var ap, O, d5, d6, d7, d8, P, d9, ea, Q, bf, bg, bh, s, eb, bi int32
	var ec, ed, k, ee, A, aq, bj, ar, ef, eg, eh, as, at, au, ei, ej int32
	var bk, bl, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, bm int32
	var ex, bn, bo, av, R, ey, ez, eA, eB, S, eC, eD, T, bp, bq, br int32
	var g, eE, bs, eF, eG, l, eH, B, aw, bt, ax, eI, eJ, eK, ay, az int32
	var aA, eL, eM, bu, bv, eN, C, aB, eO, eP, eQ, eR, bw, eS, bx, by int32
	var eT, eU, eV, eW, eX, eY, eZ, D, aC, e0, e, bz, e1, bA, aD, e2 int32
	var e3, e4, e5, e6, e7, e8, bB, e9, bC, bD, aE, U, fa, fb, fc, fd int32
	var V, fe, ff, W, bE, bF, bG, fg, fh, fi, bH, fj, aF, bI, bJ, fk int32
	var bK, fl, aG, bL, bM, fm, fn, fo, fp, bN, fq, bO, bP, aH, X, fr int32
	var fs, ft, fu, Y, fv, fw, Z, bQ, bR, bS, t, fx, bT, fy, fz, n int32
	var fA, E, aI, bU, aJ, fB, fC, fD, aK, aL, aM, fE, fF, bV, bW, fG int32
	var fH, bX, fI, bY, bZ, aN, aa, fJ, fK, fL, fM, ab, fN, fO, ac, b0 int32
	var b1, b2, u, fP, b3, fQ, fR, o, fS, F, aO, b4, aP, fT, fU, fV int32
	var aQ, aR, aS, fW, fX, b5, b6, fY, b7, b8, b9, aT, ad, fZ, f0, f1 int32
	var G, ae, ca, f2, cb, f3, aU, cc, cd, f4, f5, ce, f6, f7, cf, f8 int32
	var cg, ch, aV, af, f9, ga, gb, gc, ag, gd, ge, ah, ci, cj, ck, v int32
	var gf, cl, gg, gh, p, gi, H, aW, cm, aX, gj, gk, gl, aY, aZ, a0 int32
	var gm, gn, cn, co, gp, gq, gr, gs, gt, gu int32
	var c, gv, gw, a1, cp, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, cq, ai, gK, gL, gM, gN, gO, cr, gP, gQ, gR, gS, gT, gU int64
	var cs, ct, cu, gV, gW, gX, cv, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, cw, cx, g8, cy, g9, ha, hb, hc, hd, I, he, hf, hg, hh, cz int64
	var cA, hi, w, hj, hk, cB, cC, hl, hm, hn, ho, cD, cE, hp, hq, hr int64
	var hs, cF, cG, ht, hu, hv, hw, hx, cH, hy, hz, hA, hB, hC, hD, cI int64
	var cJ, hE, cK, hF, hG, hH, hI, hJ, a2, hK, hL, cL, cM, cN, aj, hM int64
	var hN, hO, hP, hQ, x, hR, hS, cO, hT, hU, cP, cQ, cR, hV, cS, hW int64
	var a3, hX, hY, cT, cU, hZ, h0, h1, h2, cV, h3, cW, q, cX, cY, cZ int64
	var c0, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, c1, c2, c3, c4, c5 int64
	var a4, c6, c7, c8, c9, da, a5, db, dc, ie, ig, ih, ii, ij, ik, il int64
	var im, in, io, ip, dd, de, iq, df, ir, is, it, iu, iv, iw, ix, iy int64
	var iz, iA, iB, iC, dg, dh, iD, di, iE, iF, iG, iH, iI, dj, dk, dl int64
	var dm, dn, ak, do, dp, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int64
	var iU, dq, dr, iV, ds, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6 int64
	var i7, i8, i9, ja, jb, dt int64
	var a6, du, jc, jd, je, dv, r, dw, jf, J, dx, a7, jg, jh, al, dy float64
	var ji, jj, dz, dA, jk, jl, jm, y, dB, jn, am, dC, dD, jo, dE, jp float64
	var jq, jr, an, z, dF, js, jt, ju, ao, dG, dH, jv, jw, jx, dI, dJ float64
	var jy, jz, jA, dK, dL, h, i, jB, jC, jD, jE, jF, jG, jH, jI, j float64
	var jJ, jK, jL, jM, jN, jO float64
	dM = m.G0
	b = dM - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dN-(b+1616)) < 131073 {
		goto r
	}
	Fn935(m, b+1616)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
r:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	gv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gw
	Fn2643(m, b+3680, b+1160, 67944, 1170872)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = a6
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	du = *(*float64)(unsafe.Add(a, uint32(l4)))
	if a1 != 1 {
		goto K
	}
	if cp != 1 {
		goto c
	}
	if base.F64_ne(a6, du) != 0 {
		goto c
	}
s:
	gB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gC
	Fn2643(m, b+3680, b+1112, 82056, 1170944)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
L:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	je = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	dv = je
	cq = gJ
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = dv
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1488)))
	r = *(*float64)(unsafe.Add(a, uint32(d)+1480))
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = r
	ai = base.I64_extend_i32_u(K) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ai
	if 1 < uint32((K+-1)&255) {
		goto N
	}
	dw = float64(0)
	if base.F64_gt(r, dw)|base.F64_lt(r, dw) != 1 {
		goto e
	}
	J = r
t:
	dx = float64(0)
	if base.F64_gt(J, dx)|base.F64_lt(J, dx) != 1 {
		goto u
	}
	al = J
v:
	dy = float64(0)
	if base.F64_gt(al, dy)|base.F64_lt(al, dy) == 1 {
		goto b
	}
O:
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1504)))
	ji = *(*float64)(unsafe.Add(a, uint32(d)+1496))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cs
	ct = 4681292251291189248
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cu
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gV
	Fn1121(m, b+3680, b+968, b+952)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	jj = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_eq(jj, float64(0)) != 0 {
		goto f
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gX
	Fn147(m, b+3680, b+936)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if 1 < uint64(cv+-1) {
		goto P
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) == 1 {
		goto w
	}
f:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hd
	Fn2643(m, b+3680, b+840, 94816, 1172096)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	I = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = y
	if 1 < uint64(I+-1) {
		goto Q
	}
	dB = float64(0)
	if base.F64_gt(y, dB)|base.F64_lt(y, dB) == 1 {
		goto x
	}
	am = y
	w = I
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = w
	if 1 < uint64(w+-1) {
		goto R
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	dD = float64(0)
	if base.F64_gt(dC, dD)|base.F64_lt(dC, dD) != 1 {
		goto h
	}
y:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ho
	Fn2643(m, b+3680, b+744, 95480, 1172312)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cD
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hq
	Fn1724(m, b+1600, b+728, b+712)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hs
	Fn2643(m, b+3680, b+696, 95496, 1172384)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cF
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hu
	Fn2643(m, b+3680, b+680, 95512, 1172456)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	jo = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	Fn2643(m, b+3680, b+664, 95528, 1172528)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cH
	dE = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dE
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hz
	Fn2643(m, b+1504, b+648, 95544, 1172600)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hB
	bm = b + 1472
	ex = 4
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[3]))))
	av = bn * 12
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
	ey = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5])))
	if uint32(ey) <= uint32(R) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4]))) = R + bo
	ez = *(*int32)(unsafe.Add(a, _consts[6]))
	eA = 7
	*(*uint8)(unsafe.Add(a, uint32(ez+int32(uint32(R)>>4)))) = uint8(eA)
	S = R
T:
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bm))) = base.F64_convert_i32_u(S)
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	T = eD + S
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(ex)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(eC)
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 65536
	bp = S + 16
	bq = 2147483647
	if uint32(bp) < uint32(bq) {
		goto U
	}
	br = bq
V:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = br
	jp = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	g = f + base.I32_trunc_sat_f64_u(jp)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = jo
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(hC)
	jq = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = jq
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = dE
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(hx)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cH)
	jr = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = jr
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(hD)
	eE = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(eE)
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	if bs != 0 {
		goto W
	}
	eF = 0
	eG = m.G0
	l = eG - 32
	m.G0 = l
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[8])))
	aw = Fn2603(m, B, B)
	a = m.M
	bt = B << 3
	if bt == eF {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	eI = *(*int32)(unsafe.Add(a, uint32(ax+aw)+4))
	base.MemoryCopy(m, ax+eI, ax+95576, bt)
X:
	if B < 1 {
		goto Y
	}
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = 95576
	az = eJ
	aA = eK
Z:
	cI = *(*int64)(unsafe.Add(a, uint32(aA+ay)))
	if cI&-8796093022208 != -1618481116086272 {
		bu = aA
		goto aa
	}
	eL = Fn2612(m, base.I32_wrap_i64(cI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(eL)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cJ
	hE = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = hE
	Fn2609(m, aw, az, l)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = eM
aa:
	bv = az + 1
	if B != bv {
		ay = ay + 8
		az = bv
		aA = bu
		goto Z
	}
Y:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(aw)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cK
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hH
	Fn1487(m, b+3680, b+632, 1061216, b+616)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	C = b + 1472
i:
	an = base.F64_convert_i32_u(l1)
	hI = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hJ
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1520)))
	z = *(*float64)(unsafe.Add(a, uint32(d)+1512))
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = z
	a2 = base.I64_extend_i32_u(aB) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = a2
	if 1 < uint32((aB+-1)&255) {
		goto ab
	}
	dF = float64(0)
	if base.F64_gt(z, dF)|base.F64_lt(z, dF) == 1 {
		goto z
	}
	ao = z
	x = a2
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = x
	if 1 < uint64(x+-1) {
		goto ac
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	dH = float64(0)
	if base.F64_gt(dG, dH)|base.F64_lt(dG, dH) != 1 {
		goto k
	}
b:
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	m.G0 = b + 3696
	return
a:
	return
c:
	gD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gE
	Fn2643(m, b+3680, b+1096, 72672, 1171016)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if gF != 1 {
		goto A
	}
	jc = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_ne(jc, float64(9)) != 0 {
		goto A
	}
	gG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	jd = *(*float64)(unsafe.Add(a, uint32(l4)))
	dv = jd
	cq = gG
	goto M
K:
	a8 = base.I32_wrap_i64(cp)
	a9 = base.I32_wrap_i64(a1)
	if a9&-129 != 67 {
		goto ad
	}
	if a8&-129 == 67 {
		goto ae
	}
ad:
	if a9 != a8 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(a6) == base.I32_trunc_sat_f64_u(du) {
		goto s
	}
	goto c
ae:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gA
	dQ = Fn2625(m, b+1144, b+1128)
	a = m.M
	if dQ == 0 {
		goto c
	}
	goto s
A:
	gH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gI
	Fn2643(m, b+3680, b+1080, 94816, 1171088)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto L
l:
	Fn2532(m, 42, 68104)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn2532(m, 42, 67560)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = r
	if uint32(K&255) < 3 {
		al = r
		goto v
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gU
	dY = Fn2518(m, b+1032)
	a = m.M
	if dY != 0 {
		goto b
	}
	goto O
u:
	a7 = *(*float64)(unsafe.Add(a, uint32(d)+1496))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1504)))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gO
	Fn142(m, b+3680, b+1016)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = base.I64_extend_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = a7
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if L != 1 {
		goto ah
	}
	jg = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	N = base.B2i32(cr != 1) | base.F64_ne(a7, jg)
m:
	al = base.F64_convert_i32_u(N)
	goto v
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ai
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gM
	dV = Fn2518(m, b+1048)
	a = m.M
	if dV != 0 {
		goto ag
	}
	goto u
e:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1504)))
	if ba != 0 {
		goto aj
	}
	J = float64(1)
	goto t
N:
	if K&255 == 0 {
		goto e
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gL
	dU = Fn2518(m, b+1064)
	a = m.M
	if dU != 0 {
		goto ai
	}
	goto e
aj:
	jf = *(*float64)(unsafe.Add(a, uint32(d)+1496))
	J = base.F64_convert_i32_u(base.B2i32(ba == 7) & base.B2i32(base.I32_trunc_sat_f64_u(jf) == 0))
	goto t
ah:
	bb = base.I32_wrap_i64(cr)
	if L&127 != 67 {
		goto ak
	}
	if bb&-129 == 67 {
		gP = *(*int64)(unsafe.Add(a, uint32(b)+3672))
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gP
		gQ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
		*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gQ
		gR = *(*int64)(unsafe.Add(a, uint32(b)+3680))
		*(*int64)(unsafe.Add(a, uint32(b)+984)) = gR
		gS = *(*int64)(unsafe.Add(a, uint32(b)+3688))
		*(*int64)(unsafe.Add(a, uint32(b)+992)) = gS
		dX = Fn2625(m, b+1000, b+984)
		a = m.M
		N = base.B2i32(dX == 0)
		goto m
	}
ak:
	if L != bb {
		N = 1
		goto m
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	N = base.B2i32(base.I32_trunc_sat_f64_u(a7) != base.I32_trunc_sat_f64_u(jh))
	goto m
w:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g1
	Fn2643(m, b+3680, b+904, 95400, 1171952)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g3
	jk = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	Fn2643(m, b+1584, b+888, 95424, 1172024)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = g6
	bc = b + 1552
	d4 = 2
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[3]))))
	ap = bd * 12
	O = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	if uint32(d5) <= uint32(O) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4]))) = O + be
	d6 = *(*int32)(unsafe.Add(a, _consts[6]))
	d7 = 7
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(O)>>4)))) = uint8(d7)
	P = O
am:
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bc))) = base.F64_convert_i32_u(P)
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = ea + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(d4)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(d9)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	bf = P + 16
	bg = 2147483647
	if uint32(bf) < uint32(bg) {
		goto an
	}
	bh = bg
ao:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bh
	jl = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	s = f + base.I32_trunc_sat_f64_u(jl)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(g4)
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = jk
	jm = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = jm
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(g7)
	eb = 2
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(eb)
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if bi != 0 {
		goto ap
	}
	ec = 0
	ed = m.G0
	k = ed - 32
	m.G0 = k
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[11])))
	aq = Fn2603(m, A, A)
	a = m.M
	bj = A << 3
	if bj == ec {
		goto aq
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	ef = *(*int32)(unsafe.Add(a, uint32(ar+aq)+4))
	base.MemoryCopy(m, ar+ef, ar+95464, bj)
aq:
	if A < 1 {
		goto ar
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	as = 95464
	at = eg
	au = eh
as:
	cw = *(*int64)(unsafe.Add(a, uint32(au+as)))
	if cw&-8796093022208 != -1618481116086272 {
		bk = au
		goto at
	}
	ei = Fn2612(m, base.I32_wrap_i64(cw))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_convert_i32_u(ei)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cx
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cx
	g8 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = g8
	Fn2609(m, aq, at, k)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = ej
at:
	bl = at + 1
	if A != bl {
		as = as + 8
		at = bl
		au = bk
		goto as
	}
ar:
	m.G0 = k + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(aq)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cy
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hb
	Fn1487(m, b+3680, b+872, 1061144, b+856)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	C = b + 1552
	goto i
P:
	if cv == 0 {
		goto f
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gZ
	d1 = Fn2518(m, b+920)
	a = m.M
	if d1 == 0 {
		goto f
	}
	goto w
al:
	d8 = Fn2534(m, be, 7)
	a = m.M
	P = d8
	goto am
an:
	bh = bf
	goto ao
ap:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(bi)
	C = b + 1552
	goto i
x:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hh
	Fn2643(m, b+3680, b+808, 94816, 1172168)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cz
	Fn2643(m, b+1568, b+792, 94840, 1172240)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	jn = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	am = jn
	w = hi
	goto g
Q:
	if I == 0 {
		am = y
		w = 0
		goto g
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hf
	em = Fn2518(m, b+824)
	a = m.M
	if em == 0 {
		am = y
		w = I
		goto g
	}
	goto x
h:
	cB = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cB
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
	Fn1541(m, b+3680, b+760, -199021106)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hm
	goto y
R:
	if w == 0 {
		goto h
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hk
	ep = Fn2518(m, b+776)
	a = m.M
	if ep != 0 {
		goto y
	}
	goto h
S:
	eB = Fn2534(m, bo, 7)
	a = m.M
	S = eB
	goto T
U:
	br = bp
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bs)
	C = b + 1472
	goto i
z:
	cL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = an
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1536)))
	js = *(*float64)(unsafe.Add(a, uint32(d)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = js
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cM
	jt = *(*float64)(unsafe.Add(a, uint32(d)+1512))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = jt
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1520)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cN
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aj
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cN
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hP
	Fn1720(m, b+3680, b+584, b+568, b+552, b+536)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	ju = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	ao = ju
	x = hQ
	goto j
ab:
	if aB&255 == 0 {
		ao = z
		x = 0
		goto j
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hL
	eO = Fn2518(m, b+600)
	a = m.M
	if eO == 0 {
		ao = z
		x = a2
		goto j
	}
	goto z
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = an
	jv = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(d)+1512)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(d)+1520)) = uint8(cO)
	if uint32(base.I32_wrap_i64(cO)) < 3 {
		goto n
	}
	eR = 0
	bw = *(*int32)(unsafe.Add(a, _consts[12]))
	if bw == eR {
		goto n
	}
	if uint32(l1) < uint32(bw) {
		goto au
	}
	eS = *(*int32)(unsafe.Add(a, _consts[13]))
	bx = int32(uint32(l1) >> 5)
	by = eS + bx&134217472 + bx&224
	hT = *(*int64)(unsafe.Add(a, uint32(by)))
	hU = *(*int64)(unsafe.Add(a, uint32(by)+16))
	if hT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(hU^-1) == 0 {
		goto n
	}
au:
	eT = *(*int32)(unsafe.Add(a, _consts[14]))
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(l1)>>9)))) = uint8(eU)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	jw = *(*float64)(unsafe.Add(a, uint32(d)+1544))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = jw
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1552)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cP
	cQ = 4681306544942350336
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cQ
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cR
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hV
	Fn773(m, b+3680, l1, b+504, b+488)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cS
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hW
	a3 = cS & 4294967295
	if a3 != 72 {
		goto av
	}
	jx = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	eW = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(jx))))
	dJ = base.F64_convert_i32_u(eW)
aw:
	if base.F64_gt(dJ, float64(0)) != 0 {
		goto B
	}
	goto b
ac:
	if x == 0 {
		goto k
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hS
	eQ = Fn2518(m, b+520)
	a = m.M
	if eQ != 0 {
		goto b
	}
	goto k
B:
	jy = *(*float64)(unsafe.Add(a, uint32(d)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = jy
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cV
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h3
	D = b + 1280
	aC = b + 424
	e0 = m.G0
	e = e0 - 48
	m.G0 = e
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if bz == 6 {
		goto ax
	}
	if bz != 33 {
		goto ay
	}
	e1 = 0
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	jz = *(*float64)(unsafe.Add(a, uint32(aC)))
	aD = bA + base.I32_trunc_sat_f64_u(jz)
	e2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if e2 == e1 {
		goto az
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if e3 != 0 {
		goto aA
	}
az:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cW
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cW
d:
	cY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(e))) = cZ
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cY
	Fn1252(m, D, e)
	a = m.M
C:
	m.G0 = e + 48
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(c0+-1) {
		goto aB
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	dL = float64(0)
	if base.F64_gt(dK, dL)|base.F64_lt(dK, dL) == 1 {
		goto D
	}
	goto l
aC:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h2
	eY = Fn2637(m, b+456, b+440)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY != -1 {
		goto b
	}
	goto B
av:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hY
	Fn1721(m, b+3680, b+472)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = dI
	cU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cU
	if cT != cU {
		goto aC
	}
	dJ = dI
	goto aw
ax:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	jA = *(*float64)(unsafe.Add(a, uint32(aC)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+base.I32_trunc_sat_f64_u(jA))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(int32(uint32(e7)>>4) & 1)
	goto C
ay:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	goto C
aA:
	e4 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	q = *(*int64)(unsafe.Add(a, uint32(bA+e4)))
	if q == 0 {
		cX = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cX
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cX
		goto d
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = q
		goto d
	}
	if q&4398046511104 != 0 {
		Fn2513(m, e+32, q)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto d
D:
	bB = b + 3680
	e9 = 4
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[3]))))
	aE = bC * 12
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4])))
	fa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[5])))
	if uint32(fa) <= uint32(U) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4]))) = U + bD
	fb = *(*int32)(unsafe.Add(a, _consts[6]))
	fc = 7
	*(*uint8)(unsafe.Add(a, uint32(fb+int32(uint32(U)>>4)))) = uint8(fc)
	V = U
aE:
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bB))) = base.F64_convert_i32_u(V)
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[1]))
	W = ff + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(e9)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(fe)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bE = V + 16
	bF = 2147483647
	if uint32(bE) < uint32(bF) {
		goto aF
	}
	bG = bF
aG:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bG
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h9
	Fn2643(m, b+1488, b+392, 328, 1173104)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = id
	Fn1179(m, b+3680, b+376, b+360)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = -536561674265256
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = -536561674259080
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c2 = c1 + -1
	if 3 < uint64(c2) {
		goto o
	}
	switch base.I32_wrap_i64(c2) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto aH
	}
	c3 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(c3) {
		goto aI
	}
	c4 = c3
aJ:
	a4 = c4
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a4
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c7 = c6 + -1
	if 3 < uint64(c7) {
		goto p
	}
	switch base.I32_wrap_i64(c7) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto aK
	}
	c8 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(c8) {
		goto aL
	}
	c9 = c8
aM:
	a5 = c9
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a5
	db = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dc
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dc
	Fn1749(m, l3, b+344, b+328, b+312, 5, b+1240)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fn != 72 {
		goto aN
	}
	jB = *(*float64)(unsafe.Add(a, uint32(l2)))
	fo = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(jB))+12))
	if fo == 0 {
		goto aO
	}
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ik
	Fn2643(m, b+3680, b+200, 68512, 1173176)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = il
	jC = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = jC
	im = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = in
	jD = *(*float64)(unsafe.Add(a, uint32(l3)))
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bN = b + 1408
	fq = 2
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[3]))))
	aH = bO * 12
	X = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4])))
	fr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[5])))
	if uint32(fr) <= uint32(X) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4]))) = X + bP
	fs = *(*int32)(unsafe.Add(a, _consts[6]))
	ft = 7
	*(*uint8)(unsafe.Add(a, uint32(fs+int32(uint32(X)>>4)))) = uint8(ft)
	Y = X
aQ:
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bN))) = base.F64_convert_i32_u(Y)
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = fw + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(fq)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(fv)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	bQ = Y + 16
	bR = 2147483647
	if uint32(bQ) < uint32(bR) {
		goto aR
	}
	bS = bR
aS:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bS
	jE = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	t = f + base.I32_trunc_sat_f64_u(jE)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(io)
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(ip)
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = jD
	jF = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = jF
	fx = 2
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(fx)
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if bT != 0 {
		goto aT
	}
	fy = 0
	fz = m.G0
	n = fz - 32
	m.G0 = n
	fA = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[17])))
	aI = Fn2603(m, E, E)
	a = m.M
	bU = E << 3
	if bU == fy {
		goto aU
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	fB = *(*int32)(unsafe.Add(a, uint32(aJ+aI)+4))
	base.MemoryCopy(m, aJ+fB, aJ+95640, bU)
aU:
	if E < 1 {
		goto aV
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = 95640
	aL = fC
	aM = fD
aW:
	dd = *(*int64)(unsafe.Add(a, uint32(aM+aK)))
	if dd&-8796093022208 != -1618481116086272 {
		bV = aM
		goto aX
	}
	fE = Fn2612(m, base.I32_wrap_i64(dd))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(fE)
	de = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = de
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = de
	iq = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = iq
	Fn2609(m, aI, aL, n)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = fF
aX:
	bW = aL + 1
	if E != bW {
		aK = aK + 8
		aL = bW
		aM = bV
		goto aW
	}
aV:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1224)) = base.F64_convert_i32_u(aI)
	df = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = df
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = it
	Fn1487(m, b+3680, b+184, 1061288, b+168)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
aY:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iw
	Fn1713(m, b+3680, b+152, b+136, b+120)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
aZ:
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iM
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = jJ
a0:
	i7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1504)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = i7
	jO = *(*float64)(unsafe.Add(a, uint32(d)+1496))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = jO
	gr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gr == 0 {
		goto af
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jb
	Fn1562(m, b+3680, b+24, 82352, b+8, 1173320, 1)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto b
aB:
	if c0 == 0 {
		goto l
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h5
	e8 = Fn2518(m, b+408)
	a = m.M
	if e8 == 0 {
		goto l
	}
	goto D
aD:
	fd = Fn2534(m, bD, 7)
	a = m.M
	V = fd
	goto aE
aF:
	bG = bE
	goto aG
o:
	a4 = c1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto E
aH:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto o
	}
a1:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a2:
	a4 = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto E
aI:
	c4 = 9221120237041090560
	goto aJ
G:
	fi = 0
	bH = Fn2512(m, fi, 4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = bH + fj
	c5 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(h, float64(0))
	if uint64(c5) < 4294967296 {
		goto a3
	}
	bI = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bI
	bJ = bH
	goto a2
a3:
	bI = 1
	goto a4
p:
	a5 = c6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto F
aK:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto p
	}
a5:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	bM = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a6:
	a5 = base.I64_extend_i32_u(bM) | -2212217395085312
	goto F
aL:
	c9 = 9221120237041090560
	goto aM
H:
	fk = 0
	bK = Fn2512(m, fk, 4)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = bK + fl
	da = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(i, float64(0))
	if uint64(da) < 4294967296 {
		goto a7
	}
	bL = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bL
	bM = bK
	goto a6
a7:
	bL = 1
	goto a8
aN:
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iQ
	Fn2643(m, b+3680, b+296, 68512, 1470464)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iR
	jK = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = jK
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iT
	jL = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	cf = b + 1392
	f8 = 2
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[3]))))
	aV = cg * 12
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	if uint32(f9) <= uint32(af) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4]))) = af + ch
	ga = *(*int32)(unsafe.Add(a, _consts[6]))
	gb = 7
	*(*uint8)(unsafe.Add(a, uint32(ga+int32(uint32(af)>>4)))) = uint8(gb)
	ag = af
ba:
	*(*int64)(unsafe.Add(a, uint32(cf)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cf))) = base.F64_convert_i32_u(ag)
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = ge + ag
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(f8)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(gd)
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = 65536
	ci = ag + 16
	cj = 2147483647
	if uint32(ci) < uint32(cj) {
		goto bb
	}
	ck = cj
bc:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ck
	jM = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	v = f + base.I32_trunc_sat_f64_u(jM)
	jN = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = jN
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(iU)
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = jL
	gf = 2
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(gf)
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if cl != 0 {
		goto bd
	}
	gg = 0
	gh = m.G0
	p = gh - 32
	m.G0 = p
	gi = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[19])))
	aW = Fn2603(m, H, H)
	a = m.M
	cm = H << 3
	if cm == gg {
		goto be
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	gj = *(*int32)(unsafe.Add(a, uint32(aX+aW)+4))
	base.MemoryCopy(m, aX+gj, aX+112104, cm)
be:
	if H < 1 {
		goto bf
	}
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = 112104
	aZ = gk
	a0 = gl
bg:
	dq = *(*int64)(unsafe.Add(a, uint32(a0+aY)))
	if dq&-8796093022208 != -1618481116086272 {
		cn = a0
		goto bh
	}
	gm = Fn2612(m, base.I32_wrap_i64(dq))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_convert_i32_u(gm)
	dr = 72
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dr
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dr
	iV = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = iV
	Fn2609(m, aW, aZ, p)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = gn
bh:
	co = aZ + 1
	if H != co {
		aY = aY + 8
		aZ = co
		a0 = cn
		goto bg
	}
bf:
	m.G0 = p + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = base.F64_convert_i32_u(aW)
	ds = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ds
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iY
	Fn1487(m, b+3680, b+280, 1173248, b+264)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
bi:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i1
	Fn1713(m, b+3680, b+248, b+232, b+216)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = i6
	goto a0
aO:
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iB
	jG = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bX = b + 1440
	fI = 2
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[3]))))
	aN = bY * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[5])))
	if uint32(fJ) <= uint32(aa) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4]))) = aa + bZ
	fK = *(*int32)(unsafe.Add(a, _consts[6]))
	fL = 7
	*(*uint8)(unsafe.Add(a, uint32(fK+int32(uint32(aa)>>4)))) = uint8(fL)
	ab = aa
bk:
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bX))) = base.F64_convert_i32_u(ab)
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = fO + ab
	*(*uint16)(unsafe.Add(a, uint32(ac)+2)) = uint16(fI)
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(fN)
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = 65536
	b0 = ab + 16
	b1 = 2147483647
	if uint32(b0) < uint32(b1) {
		goto bl
	}
	b2 = b1
bm:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b2
	jH = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	u = f + base.I32_trunc_sat_f64_u(jH)
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(a3)
	jI = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = jI
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = jG
	fP = 2
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(fP)
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if b3 != 0 {
		goto bn
	}
	fQ = 0
	fR = m.G0
	o = fR - 32
	m.G0 = o
	fS = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[21])))
	aO = Fn2603(m, F, F)
	a = m.M
	b4 = F << 3
	if b4 == fQ {
		goto bo
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	fT = *(*int32)(unsafe.Add(a, uint32(aP+aO)+4))
	base.MemoryCopy(m, aP+fT, aP+95672, b4)
bo:
	if F < 1 {
		goto bp
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = 95672
	aR = fU
	aS = fV
bq:
	dg = *(*int64)(unsafe.Add(a, uint32(aS+aQ)))
	if dg&-8796093022208 != -1618481116086272 {
		b5 = aS
		goto br
	}
	fW = Fn2612(m, base.I32_wrap_i64(dg))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(fW)
	dh = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dh
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dh
	iD = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = iD
	Fn2609(m, aO, aR, o)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = fX
br:
	b6 = aR + 1
	if F != b6 {
		aQ = aQ + 8
		aR = b6
		aS = b5
		goto bq
	}
bp:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1208)) = base.F64_convert_i32_u(aO)
	di = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = di
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iG
	Fn1487(m, b+3680, b+104, 1061360, b+88)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
bs:
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	b8 = 72
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[3]))))
	aT = b7 * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5])))
	if uint32(fZ) <= uint32(ad) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4]))) = ad + b9
	f0 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(f0+int32(uint32(ad)>>4)))) = uint8(b8)
	G = ad
bu:
	ae = f + G
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iI
	ca = b + 72
	j = *(*float64)(unsafe.Add(a, uint32(ca)))
	dj = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	dk = dj + -1
	if 3 < uint64(dk) {
		goto q
	}
	switch base.I32_wrap_i64(dk) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bv
	}
	dl = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dl) {
		goto bw
	}
	dm = dl
bx:
	ak = dm
I:
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = f5 + G
	*(*int32)(unsafe.Add(a, uint32(ce))) = 1
	if ak == 0 {
		goto by
	}
	do = ak
bz:
	*(*int64)(unsafe.Add(a, uint32(ce+f4)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	dp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+1192)) = base.F64_convert_i32_u(G)
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iJ
	Fn1167(m, b+3680, b+56, b+40)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto aZ
aP:
	fu = Fn2534(m, bP, 7)
	a = m.M
	Y = fu
	goto aQ
aR:
	bS = bQ
	goto aS
aT:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(bT)
	goto aY
bj:
	fM = Fn2534(m, bZ, 7)
	a = m.M
	ab = fM
	goto bk
bl:
	b2 = b0
	goto bm
bn:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(b3)
	goto bs
bt:
	f1 = Fn2534(m, b9, b8)
	a = m.M
	G = f1
	goto bu
q:
	ak = dj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto I
bv:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto q
	}
bA:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	cd = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bB:
	ak = base.I64_extend_i32_u(cd) | -2212217395085312
	goto I
bw:
	dm = 9221120237041090560
	goto bx
J:
	f2 = 0
	cb = Fn2512(m, f2, 4)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = cb + f3
	dn = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(j, float64(0))
	if uint64(dn) < 4294967296 {
		goto bC
	}
	cc = 2
bD:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cc
	cd = cb
	goto bB
bC:
	cc = 1
	goto bD
by:
	do = -2243003720663040
	goto bz
a9:
	gc = Fn2534(m, ch, 7)
	a = m.M
	ag = gc
	goto ba
bb:
	ck = ci
	goto bc
bd:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(cl)
	goto bi
}
func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b8, b, b9, ca, cb, aE, cc, aF, aG, ad, I, cd, ce, cf, cg, J int32
	var ch, ci, K, aH, aI, aJ, aK, h, C, aL, L, cj, ck, cl, cm, cn int32
	var co, N, cp, aM, cq, cr, cs, ct, cu, cv, ae, af, aN, O, ag, cw int32
	var ah, aO, ai, aj, ak, P, k, al, cx, cy, cz, aP, am, cA, cB, cC int32
	var cD, cE, cF, aQ, cG, an, cH, cI, cJ, w, cK, d, aR, aS, cL, ao int32
	var cM, aT, aU, aV, o, cN, cO, cP, aW, cQ, cR, cS, cT, cU, aX, cV int32
	var aY, Q, cW, cX, cY, aZ, a0, a1, a2, cZ, c0, a3, a4, c1, c2, R int32
	var c3, ap, a5, a6, c4, a7, a8, aq, S, c5, c6, c7, c8, T, c9, da int32
	var U, a9, ba, bb, db, f, D, bc, V, dc, dd, de, df, dg, dh, W int32
	var di, dj, dk, dl, dm, dn, do, ar, bd, X, as, dp, be, l, n, at int32
	var au, dq, dr, ds, bf, dt, du, dv, dw, dx, dy, dz, bg, bh, p, bi int32
	var av, dA, dB, dC, bj, dD, dE, dF, dG, dH, bk, aw, dI, dJ, dK, dL int32
	var x, dM, e, bl, bm, dN, ax, dO, bn, bo, bp, q, bq, ay, dP, dQ int32
	var dR, br, dS, dT, dU, dV, dW, bs, dX, bt, Y, dY, dZ, d0, bu, d1 int32
	var d2 int32
	var c, d3, d4, bv, bw, d5, d6, d7, d8, d9, ea, bx, eb, ec, ed, ee int64
	var y, r, by, bz, ef, eg, eh, ei, ej, ek, bA, el, em, en, Z, az int64
	var eo, ep, eq, er, es, et, E, bB, eu, ev, ew, s, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, bC, bD, eN, bE int64
	var eO, eP, eQ, eR, eS, bF, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var bG, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj, i, fk, fl, aa, bH, fm, fn, bI, bJ, fo, fp, fq, fr, fs int64
	var ab, ft, fu, fv, fw, fx, fy, fz, fA, bK, fB, fC, fD, fE, fF, t int64
	var bL, bM, fG, fH, fI, fJ, fK, fL, bN, fM, fN, aA, u, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, bO int64
	var bP, f6, bQ, f7, f8, f9, z, ga, gb, gc, gd, ge, gf, F, bR, gg int64
	var gh, gi, gj, gk, v, gl, aB, bS, gm, gn, gp, gq, gr, gs, gt, gu int64
	var gv, gw, gx, gy, gz, gA, aC, bT, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, gY, A, bU, bV, B, ac, gZ, bW, g0, g1, G, g2, g3 float64
	var bX, g4, j, bY, bZ, b0, b1, b2, g5, g6, g7, g8, b3, b4, g, g9 float64
	var ha, b5, hb, hc, b6, hd, he, hf, b7, hg, aD, hh, H float64
	_, _, _, _ = cl, cs, de, dl
	b8 = m.G0
	b = b8 - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b9-(b+1296)) < 131073 {
		goto y
	}
	Fn935(m, b+1296)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
y:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bv
	bw = 4679439574198386688
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bw
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bv
	Fn1121(m, b+1136, b+1008, b+992)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.F64_ne(gV, float64(0)) != 0 {
		goto P
	}
	a2 = 0
Q:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fl
	Fn2643(m, b+1136, b+592, 69760, 1191176)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aa
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bH
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l2))) = bH
	if 1 < uint64(aa+-1) {
		goto R
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto z
	}
f:
	m.G0 = b + 3344
	return
a:
	return
S:
	Fn2532(m, 42, 67560)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aE = b + 1280
	cc = 2
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[3]))))
	ad = aF * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	if uint32(cd) <= uint32(I) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4]))) = I + aG
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	cf = 7
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(I)>>4)))) = uint8(cf)
	J = I
U:
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_convert_i32_u(J)
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	K = ci + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(cc)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(ch)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	aH = J + 16
	aI = 2147483647
	if uint32(aH) < uint32(aI) {
		goto V
	}
	aJ = aI
W:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aJ
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ea
	aK = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	if bx != 7 {
		N = aK
		goto m
	}
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	C = base.I32_trunc_sat_f64_u(gW)
	aL = h + C
	L = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+6)))
	if L == 0 {
		N = C
		goto m
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ec
	cj = Fn1189(m, b+976)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		N = C
		goto m
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cm+cn+L*24)+22)))
	if co == 0 {
		goto X
	}
	N = C
m:
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ee
	Fn1036(m, b+1264, b+960)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aM = base.I32_trunc_sat_f64_u(gX)
	cq = *(*int32)(unsafe.Add(a, uint32(h+aM)))
	ae = aK
	af = N
	aN = aM
	O = 65536
	ag = cq
Y:
	cw = *(*int32)(unsafe.Add(a, _consts[24]))
	if ag != 0 {
		goto Z
	}
	a1 = ae
	bY = float64(0)
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bY
	a2 = a1
	goto Q
T:
	cg = Fn2534(m, aG, 7)
	a = m.M
	J = cg
	goto U
V:
	aJ = aH
	goto W
X:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	cu = *(*int32)(unsafe.Add(a, _consts[23]))
	cv = *(*int32)(unsafe.Add(a, uint32(ct+cu+L*24)+8))
	ae = cv + 8
	af = C
	aN = 0
	O = L
	ag = cr
	goto Y
Z:
	ah = h + aN
	aO = h + af
	gY = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = base.I32_trunc_sat_f64_u(gY)
	aj = h + ai
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	P = ae
	k = 0
	A = float64(0)
	al = h
	y = 0
ab:
	if O != 65536 {
		goto ac
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(cx) <= uint32(k) {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(cy) <= uint32(k) {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	r = *(*int64)(unsafe.Add(a, uint32(al+cz)))
	if r == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(r) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = r
o:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eg
ae:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+6)))
	if O == cC {
		goto g
	}
	if bx != 7 {
		goto af
	}
	cD = *(*int32)(unsafe.Add(a, _consts[24]))
	if cD == cw {
		goto g
	}
af:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ek
	Fn1554(m, b+1104, b+944, b+928)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(bA+-1) {
		goto ag
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto g
	}
	j = A
	i = y
e:
	aZ = P + 12
	a0 = k + 1
	if ag != a0 {
		P = aZ
		k = a0
		A = j
		al = al + 8
		y = i
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i
	a1 = aZ
	bY = j
	goto aa
n:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bz
	goto o
ac:
	am = h + P
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(am+8))))
	if cA&4 == 0 {
		j = A
		i = y
		goto e
	}
	by = int64(*(*uint8)(unsafe.Add(a, uint32(am+9))))
	if by == 5 {
		j = A
		i = y
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = by
	cB = *(*int32)(unsafe.Add(a, uint32(am+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(cB)
	goto ae
ad:
	if r&4398046511104 != 0 {
		aP = b + 1136
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto o
g:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = en
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Z
	B = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aQ = Fn2624(m, b+896, 68440, 3)
	a = m.M
	if aQ != 0 {
		goto ah
	}
	ac = float64(1)
ai:
	az = 2
	if aQ != 0 {
		j = ac
		i = az
		goto e
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = er
	if ak == 72 {
		goto aj
	}
	if ak != 7 {
		goto ak
	}
	if af != ai {
		goto c
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+6)))
	if O != cG {
		goto c
	}
	an = h + P
	cH = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if cH != base.I32_trunc_sat_f64_u(B) {
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(an+9))))
	if base.I32_wrap_i64(Z) != cI {
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(an+8))))
	if cJ&1 != 0 {
		goto c
	}
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = et
	w = b + 1184
	cK = m.G0
	d = cK - 48
	m.G0 = d
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	gZ = *(*float64)(unsafe.Add(a, uint32(b+832)))
	aS = aR + base.I32_trunc_sat_f64_u(gZ)
	cL = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ao = aR + cL
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if cM != 0 {
		goto al
	}
	aT = ao + k*20
	bW = *(*float64)(unsafe.Add(a, uint32(aT)+8))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+17)))
	if E != 58 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = E
	bB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bB
	*(*int64)(unsafe.Add(a, uint32(d))) = bB
	Fn2622(m, d+32, d)
	a = m.M
	eu = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w))) = ev
A:
	m.G0 = d + 48
an:
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1224)))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if cU != 1 {
		goto ao
	}
	aX = base.I32_wrap_i64(bF)
	if aX == 72 {
		goto ap
	}
	if aX != 0 {
		goto aq
	}
	Fn2532(m, 42, 67560)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if bA == 0 {
		j = A
		i = y
		goto e
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = em
	cF = Fn2518(m, b+912)
	a = m.M
	if cF == 0 {
		j = A
		i = y
		goto e
	}
	goto g
ah:
	ac = float64(0)
	goto ai
h:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eS
	goto an
i:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bD
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eN
	if base.I32_wrap_i64(bD) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(ai)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bE
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eO
	Fn1614(m, b+1152, b+848, o)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
ar:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eQ
	goto h
p:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bC
	goto i
c:
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eK
	Fn1714(m, b+1136, b+816, b+800)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eM
	goto h
ak:
	if ak&-129 != 67 {
		goto c
	}
	if Z != 1 {
		goto c
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eE
	Fn1117(m, b+1136, b+784, b+768)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eG
	goto h
aj:
	if Z != 1 {
		goto c
	}
	if base.F64_gt(B, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto B
	}
	o = base.I32_trunc_sat_f64_u(B)
as:
	if 2147483646 < uint32(o) {
		goto C
	}
	if base.F64_ne(B, base.F64_convert_i32_u(o)) != 0 {
		goto C
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(cN) <= uint32(o) {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(cO) <= uint32(o) {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	s = *(*int64)(unsafe.Add(a, uint32(h+cP+o<<3)))
	if s == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(s) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = s
	goto i
al:
	aU = k << 3
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(ao+k+aU&-64))))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ew
	g0 = *(*float64)(unsafe.Add(a, uint32(ao+aU+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(w))) = g0
	goto A
am:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(w))) = bW
	goto A
B:
	if base.F64_gt(B, float64(0)) != 0 {
		goto au
	}
	aV = 0
av:
	o = aV
	goto as
au:
	aV = -1
	goto av
C:
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eA
	Fn1714(m, b+1168, b+880, b+864)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto h
at:
	if s&4398046511104 != 0 {
		aW = b + 1136
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto i
ao:
	if bF == 0 {
		goto S
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fi
	Fn1157(m, b+1136, b+752, b+736, b+720)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fj
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = g4
	j = ac
	i = az
	goto e
D:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fc
	j = ac
	i = az
	goto e
aq:
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e8
	Fn1157(m, b+1136, b+640, b+624, b+608)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fa
	goto D
ap:
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	G = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto E
	}
	Q = base.I32_trunc_sat_f64_u(G)
aw:
	if 2147483646 < uint32(Q) {
		goto F
	}
	if base.F64_ne(G, base.F64_convert_i32_u(Q)) != 0 {
		goto F
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eU
	Fn2609(m, base.I32_trunc_sat_f64_u(g1), Q, b+656)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bG = eV
	bX = g2
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bX
	goto D
E:
	if base.F64_gt(G, float64(0)) != 0 {
		goto ay
	}
	aY = 0
az:
	Q = aY
	goto aw
ay:
	aY = -1
	goto az
F:
	eW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e1
	Fn1157(m, b+1136, b+704, b+688, b+672)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bG = e2
	bX = g3
	goto ax
aA:
	Fn2532(m, 42, 67560)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b1 = *(*float64)(unsafe.Add(a, uint32(l0)))
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bJ != 1 {
		goto aB
	}
	R = base.B2i32(bI == 1) & base.F64_eq(b1, b2)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_s(R)
	c3 = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if R == c3 {
		f = ap
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(l1)
	a5 = ap + l1
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fs
	g5 = *(*float64)(unsafe.Add(a, uint32(a5)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = g5
	a6 = b + 1216
	c4 = 2
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[3]))))
	aq = a7 * 12
	S = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5])))
	if uint32(c5) <= uint32(S) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4]))) = S + a8
	c6 = *(*int32)(unsafe.Add(a, _consts[6]))
	c7 = 7
	*(*uint8)(unsafe.Add(a, uint32(c6+int32(uint32(S)>>4)))) = uint8(c7)
	T = S
aD:
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_convert_i32_u(T)
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	U = da + T
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(c4)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(c9)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	a9 = T + 16
	ba = 2147483647
	if uint32(a9) < uint32(ba) {
		goto aE
	}
	bb = ba
aF:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bb
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fy
	Fn1720(m, b+1136, b+528, b+512, b+496, b+480)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fA
	f = ap
H:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bK
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fB
	if base.I32_wrap_i64(bK) != 7 {
		W = 0
		goto q
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	D = base.I32_trunc_sat_f64_u(g6)
	bc = f + D
	V = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+6)))
	if V == 0 {
		W = D
		goto q
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fD
	dc = Fn1189(m, b+464)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		W = D
		goto q
	}
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = *(*int32)(unsafe.Add(a, _consts[23]))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(df+dg+V*24)+22)))
	if dh == 0 {
		goto aG
	}
	W = D
q:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fF
	Fn1036(m, b+1248, b+448)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	dj = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(g7))))
	ar = dj
	bd = a2
	X = 65536
	as = W
aH:
	dp = *(*int32)(unsafe.Add(a, _consts[24]))
	if ar == 0 {
		goto f
	}
	be = f + as
	l = 0
	n = bd + f + 9
	at = f
aI:
	if X != 65536 {
		goto aJ
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	au = f + base.I32_trunc_sat_f64_u(g8)
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(dq) <= uint32(l) {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(dr) <= uint32(l) {
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(au)+4))
	t = *(*int64)(unsafe.Add(a, uint32(at+ds)))
	if t == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(t) {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = t
s:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fH
aL:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(be)+6)))
	if X == dv {
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if dw != 7 {
		goto aM
	}
	dx = *(*int32)(unsafe.Add(a, _consts[24]))
	if dx == dp {
		goto j
	}
aM:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fL
	Fn1554(m, b+1056, b+432, b+416)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(bN+-1) {
		goto aN
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto j
	}
b:
	bu = l + 1
	if ar != bu {
		l = bu
		n = n + 12
		at = at + 8
		goto aI
	}
	goto f
R:
	if aa == 0 {
		goto f
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fn
	c0 = Fn2518(m, b+576)
	a = m.M
	if c0 == 0 {
		goto f
	}
	goto z
aB:
	a3 = base.I32_wrap_i64(bI)
	a4 = base.I32_wrap_i64(bJ)
	if a4&-129 != 67 {
		goto aO
	}
	if a3&-129 == 67 {
		fo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = fo
		fp = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = fp
		fq = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = fq
		fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = fr
		c1 = Fn2625(m, b+560, b+544)
		a = m.M
		R = c1
		goto G
	}
aO:
	if a4 != a3 {
		c2 = *(*int32)(unsafe.Add(a, _consts[1]))
		f = c2
		goto H
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(b1) == base.I32_trunc_sat_f64_u(b2))
	goto G
aC:
	c8 = Fn2534(m, a8, 7)
	a = m.M
	T = c8
	goto aD
aE:
	bb = a9
	goto aF
aG:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	dn = *(*int32)(unsafe.Add(a, _consts[23]))
	do = *(*int32)(unsafe.Add(a, uint32(dm+dn+V*24)+8))
	ar = dk
	bd = do + 8
	X = V
	as = D
	goto aH
r:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bM
	goto s
aJ:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if dt&4 == 0 {
		goto b
	}
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bL == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bL
	du = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(du)
	goto aL
aK:
	if t&4398046511104 != 0 {
		bf = b + 1136
		*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto s
j:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	g = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bg != 72 {
		goto aP
	}
	if aA != 1 {
		goto t
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto I
	}
	p = base.I32_trunc_sat_f64_u(g)
aQ:
	if 2147483646 < uint32(p) {
		goto J
	}
	if base.F64_ne(g, base.F64_convert_i32_u(p)) != 0 {
		goto J
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(l0)))
	bi = base.I32_trunc_sat_f64_u(g9)
	av = f + bi
	dA = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(dA) <= uint32(p) {
		goto u
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(dB) <= uint32(p) {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	u = *(*int64)(unsafe.Add(a, uint32(f+dC+p<<3)))
	if u == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(u) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = u
v:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bP
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f6
	if base.I32_wrap_i64(bP) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bi)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bQ
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f7
	Fn1614(m, b+1200, b+288, p)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
aS:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f9
	z = 1
w:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if dH == 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 0
	goto b
aN:
	if bN == 0 {
		goto b
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fN
	dz = Fn2518(m, b+400)
	a = m.M
	if dz == 0 {
		goto b
	}
	goto j
u:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bO
	goto v
t:
	f0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f3
	Fn1714(m, b+1136, b+352, b+336)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f5
	z = aA
	goto w
aP:
	if bg&-129 != 67 {
		goto t
	}
	if aA != 1 {
		goto t
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fX
	Fn1117(m, b+1136, b+384, b+368)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fZ
	z = 1
	goto w
I:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aU
	}
	bh = 0
aV:
	p = bh
	goto aQ
aU:
	bh = -1
	goto aV
J:
	fO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fR
	Fn1714(m, b+1136, b+320, b+304)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fT
	z = 1
	goto w
aR:
	if u&4398046511104 != 0 {
		bj = b + 1136
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto v
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bk = base.I32_trunc_sat_f64_u(ha)
	if bk != 0 {
		goto aW
	}
	b5 = float64(1)
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = b5
	if bk != 0 {
		goto b
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gd
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 72 {
		goto aY
	}
	if aw != 7 {
		goto aZ
	}
	hb = *(*float64)(unsafe.Add(a, uint32(l2)))
	if as != base.I32_trunc_sat_f64_u(hb) {
		goto d
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(be)+6)))
	if X != dI {
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	if dJ != base.I32_trunc_sat_f64_u(g) {
		goto d
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.I32_wrap_i64(z) != dK {
		goto d
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if dL&1 != 0 {
		goto d
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gf
	x = b + 1136
	dM = m.G0
	e = dM - 48
	m.G0 = e
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	hc = *(*float64)(unsafe.Add(a, uint32(b+224)))
	bm = bl + base.I32_trunc_sat_f64_u(hc)
	dN = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ax = bl + dN
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+6)))
	if dO != 0 {
		goto a0
	}
	bn = ax + l*20
	b6 = *(*float64)(unsafe.Add(a, uint32(bn)+8))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+17)))
	if F != 58 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = F
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = b6
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = F
	bR = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bR
	*(*int64)(unsafe.Add(a, uint32(e))) = bR
	Fn2622(m, e+32, e)
	a = m.M
	gg = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(x))) = gh
K:
	m.G0 = e + 48
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gk
a2:
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1192)))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if dW != 1 {
		goto a3
	}
	bs = base.I32_wrap_i64(bT)
	if bs == 72 {
		goto a4
	}
	if bs != 0 {
		goto a5
	}
	Fn2532(m, 42, 67560)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	b5 = float64(0)
	goto aX
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aD
	goto a2
k:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aC = gA
	aD = hg
	goto x
d:
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gz
	Fn1714(m, b+1136, b+208, b+192)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto k
aZ:
	if aw&-129 != 67 {
		goto d
	}
	if z != 1 {
		goto d
	}
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gv
	Fn1117(m, b+1136, b+176, b+160)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto k
aY:
	if z != 1 {
		goto d
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto L
	}
	q = base.I32_trunc_sat_f64_u(g)
a6:
	if 2147483646 < uint32(q) {
		goto M
	}
	if base.F64_ne(g, base.F64_convert_i32_u(q)) != 0 {
		goto M
	}
	he = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = base.I32_trunc_sat_f64_u(he)
	ay = f + bq
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(dP) <= uint32(q) {
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(dQ) <= uint32(q) {
		goto l
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	v = *(*int64)(unsafe.Add(a, uint32(f+dR+q<<3)))
	if v == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(v) {
		goto a7
	}
	aC = 1
	aD = base.F64_reinterpret_i64(v)
	goto x
a0:
	bo = l << 3
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(ax+l+bo&-64))))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = gi
	hd = *(*float64)(unsafe.Add(a, uint32(ax+bo+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(x))) = hd
	goto K
a1:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(x))) = b6
	goto K
L:
	if base.F64_gt(g, float64(0)) != 0 {
		goto a8
	}
	bp = 0
a9:
	q = bp
	goto a6
a8:
	bp = -1
	goto a9
M:
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gr
	Fn1714(m, b+1136, b+272, b+256)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto k
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bq)
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bS
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gm
	Fn1614(m, b+1136, b+240, q)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto k
a7:
	if v&4398046511104 == 0 {
		goto ba
	}
	br = b + 1136
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aB = gl
	b7 = hf
bb:
	if base.I32_wrap_i64(aB) != 0 {
		aC = aB
		aD = b7
		goto x
	}
	goto l
ba:
	aB = int64(uint64(v)>>43) & 255
	b7 = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto bb
a3:
	if bT == 0 {
		goto aA
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gU
	Fn1157(m, b+1136, b+144, b+128, b+112)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
a5:
	gJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b))) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gO
	Fn1157(m, b+1136, b+32, b+16, b)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto b
a4:
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	H = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto N
	}
	Y = base.I32_trunc_sat_f64_u(H)
bc:
	if 2147483646 < uint32(Y) {
		goto O
	}
	if base.F64_ne(H, base.F64_convert_i32_u(Y)) != 0 {
		goto O
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gC
	Fn2609(m, base.I32_trunc_sat_f64_u(hh), Y, b+48)
	a = m.M
	goto b
N:
	if base.F64_gt(H, float64(0)) != 0 {
		goto bd
	}
	bt = 0
be:
	Y = bt
	goto bc
bd:
	bt = -1
	goto be
O:
	gD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gI
	Fn1157(m, b+1136, b+96, b+80, b+64)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bE, b, bF, bG, i, d, bH, bI, s, bJ, bK, bL, bM, bN, K, bO int32
	var L, N, bP, O, bQ, t, bR, bS, u, bT, bU, P, Q, bV, R, bW int32
	var bX, v, bY, bZ, b0, b1, l, f, b2, b3, b4, S, b5, b6, b7, b8 int32
	var b9, T, ca, cb, cc, U, cd, ce, cf, cg, ch, ci, V, W, w, n int32
	var cj, ck, cl, cm, o, cn, co, p, X, Y, Z, h, cp, cq, aa, cr int32
	var cs, e, ct, j, x, ab, y, cu, cv, cw, z, A, B, cx, cy, ac int32
	var ad, cz, cA, cB, cC, cD, cE, q, g, cF, cG, cH, ae, cI, cJ, cK int32
	var cL, af, cM, cN, cO, ag, cP, cQ, cR, cS, cT, cU, C, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var c, ah, da, ai, aj, db, dc, dd, de, df, dg, dh, di, ak, dj, dk int64
	var al, dl, dm, dn, do, dp, dq, dr, ds, dt, D, du, dv, am, dw, dx int64
	var dy, dz, dA, an, dB, ao, ap, dC, dD, dE, dF, dG, dH, aq, ar, dI int64
	var dJ, as, dK, at, dL, dM, au, dN, dO, av, dP, dQ, aw, ax, dR, ay int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, az, d3, d4, aA, d5 int64
	var d6, aB, d7, d8, aC, d9, ea, aD, eb, ec, aE, aF, ed, ee, aG, aH int64
	var ef, eg, aI, aJ, eh, ei, aK, aL, ej, ek, aM, aN, el, em, aO, en int64
	var eo, aP, ep, eq, er, aQ, es, et, eu, ev, ew, ex, ey, ez, aR, aS int64
	var eA, aT, eB, eC, eD, eE, r, eF, eG, eH, eI, eJ, aU, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, aV, eX, eY, aW, aX, eZ int64
	var e0, aY, aZ, e1, e2, a0, a1, e3, e4, a2, a3, e5, e6, a4, a5, e7 int64
	var e8, a6, a7, a8, a9, ba, e9, bb, bc, fa, fb, bd, fc, fd, be, bf int64
	var fe, ff, bg, bh, fg, fh, fi, fj, bi, fk, fl, fm, fn, bj, bk, bl int64
	var E, F, bm, bn, fo, fp, bo, bp, fq, fr, fs, ft, bq, br, bs, fu int64
	var fv, fw, fx, fy, G, H, I, J, fz, fA, fB, fC, fD, fE, bt int64
	var k, fF, fG, bu, bv, bw, bx, by, bz, fH, fI, fJ, fK, fL, fM, fN float64
	var fO, fP, fQ, fR, bA, bB, fS, fT, fU, fV, fW, fX, fY, bC, bD, fZ float64
	bE = m.G0
	b = bE - 6288
	m.G0 = b
	if 33030144 <= uint32(b+2144) {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bF-(b+2144)) < 131073 {
		goto n
	}
	Fn935(m, b+2144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c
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
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	d = i + l1
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	fF = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ah
	da = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = da
	Fn2643(m, b+2096, b+1504, 72296, 1303424)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ai
	db = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dg
	Fn1720(m, b+4240, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	fG = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = fG
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(s) & 255
	if 1 < uint32((s+-1)&255) {
		goto x
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto o
	}
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 0 {
		goto y
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fE
g:
	m.G0 = b + 6288
	return
a:
	return
o:
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ak+-1) {
		goto z
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l4)))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto p
	}
	goto d
x:
	if s&255 == 0 {
		goto d
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = di
	bJ = Fn2518(m, b+1424)
	a = m.M
	if bJ == 0 {
		goto d
	}
	goto o
p:
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(al+-1) {
		goto A
	}
	by = *(*float64)(unsafe.Add(a, uint32(l5)))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto q
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 4679754584279744512
B:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = D
	du = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = du
	if D == 0 {
		goto r
	}
	if D != 7 {
		goto C
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if base.I32_trunc_sat_f64_u(fH) == 0 {
		goto r
	}
C:
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dv
	fI = *(*float64)(unsafe.Add(a, uint32(d)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = fI
	K = 0
	bO = *(*int32)(unsafe.Add(a, _consts[31]))
	L = bO + 207
	N = Fn2512(m, K, 6)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	O = N + bP
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(O))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(N)
	am = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = am
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dA
	Fn1725(m, b+4208, b+1344, b+1328, b+1312)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = an
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dB
	t = base.I32_wrap_i64(an)
	if t < 6 {
		goto i
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fJ) == 0) != 0 {
		goto i
	}
	if t|128 == 195 {
		goto i
	}
	ao = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ap
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ap
	Fn1158(m, b+4240, b+1296, b+1280)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dF
D:
	aq = 4681901930488791040
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ar
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dJ
	Fn1199(m, b+4240, b+1264, b+1248)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = as
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dK
	u = base.I32_wrap_i64(as)
	if u < 6 {
		goto j
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fK) == 0) != 0 {
		goto j
	}
	if u|128 == 195 {
		goto j
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = at
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dM
	au = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = at
	Fn1158(m, b+2080, b+1232, b+1216)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
E:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = av
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dQ
	aw = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = av
	Fn1199(m, b+2016, b+1200, b+1184)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ax == 0 {
		goto s
	}
	if ax != 7 {
		goto F
	}
	fL = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(fL) == 0 {
		goto s
	}
F:
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dR
	fM = *(*float64)(unsafe.Add(a, uint32(d)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = fM
	P = 0
	Q = Fn2512(m, P, 6)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	R = Q + bV
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R))) = L
	ay = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(Q)
	dS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ay
	Fn1725(m, b+2000, b+1168, b+1152, b+1136)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if dX != 1 {
		goto t
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if dY != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	fN = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	fO = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_add(fN, fO)
k:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d6
G:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aB
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d8
	aC = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	Fn1199(m, b+2032, b+1056, b+1040)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ea
	l = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if l|128 != 195 {
		goto c
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f = i + base.I32_trunc_sat_f64_u(fQ)
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	switch b2 + -6 {
	case 0:
		goto H
	default:
	case 6:
		goto I
	case 7:
		goto J
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = k
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	fR = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = er
	Fn1717(m, b+1728, b+816, b+800)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(aQ+-1) {
		goto K
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto l
	}
	goto d
z:
	if ak == 0 {
		goto d
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dk
	bK = Fn2518(m, b+1408)
	a = m.M
	if bK == 0 {
		goto d
	}
	goto p
q:
	dn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = do
	Fn2643(m, b+2128, b+1376, 72896, 1303496)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if dp&4294967167 != 67 {
		goto h
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dr
	Fn2643(m, b+2112, b+1360, 72896, 1303568)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dt
	goto B
A:
	if al == 0 {
		goto h
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dm
	bL = Fn2518(m, b+1392)
	a = m.M
	if bL == 0 {
		goto h
	}
	goto q
s:
	Fn2532(m, 42, 68376)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2532(m, 42, 68376)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dH
	goto D
j:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dO
	goto E
t:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d2
	Fn1532(m, b+1984, b+1120, b+1104)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if v < 6 {
		goto k
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fP) == 0) != 0 {
		goto k
	}
	if v|128 == 195 {
		goto k
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = az
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d4
	aA = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = az
	Fn1158(m, b+1968, b+1088, b+1072)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto G
e:
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eo
	Fn187(m, b+1952, l1, b+832)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto c
H:
	if l != 195 {
		goto L
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	U = cb
M:
	switch U&65535 + -115 {
	case 0:
		goto N
	default:
		goto c
	case 4:
		goto O
	}
J:
	if l != 195 {
		goto P
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	T = b8
Q:
	if T != 115 {
		goto c
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aJ
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ei
	aK = 4681907977802743808
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aJ
	ca = Fn2625(m, b+960, b+944)
	a = m.M
	if ca != 0 {
		goto e
	}
	goto c
I:
	if l != 195 {
		goto R
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	S = b3
S:
	switch S&65535 + -97 {
	case 0:
		goto T
	default:
		goto c
	case 15:
		goto U
	case 18:
		goto V
	}
R:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	S = b4
	goto S
V:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aH
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eg
	aI = 4681906878291116032
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aH
	b7 = Fn2625(m, b+928, b+912)
	a = m.M
	if b7 != 0 {
		goto e
	}
	goto c
U:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aF
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ee
	aG = 4681905778779488256
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aF
	b6 = Fn2625(m, b+896, b+880)
	a = m.M
	if b6 != 0 {
		goto e
	}
	goto c
T:
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aD
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ec
	aE = 4681904679267860480
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aD
	b5 = Fn2625(m, b+864, b+848)
	a = m.M
	if b5 != 0 {
		goto e
	}
	goto c
P:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	T = b9
	goto Q
L:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	U = cc
	goto M
N:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aN
	el = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = em
	aO = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aN
	ce = Fn2625(m, b+1024, b+1008)
	a = m.M
	if ce == 0 {
		goto c
	}
	goto e
O:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aL
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ek
	aM = 4681909627070185472
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aL
	cd = Fn2625(m, b+992, b+976)
	a = m.M
	if cd != 0 {
		goto e
	}
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = k
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eu
	fS = *(*float64)(unsafe.Add(a, uint32(d)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = fS
	ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ew
	ci = 2
	V = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[3]))))
	w = V * 12
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(cj) <= uint32(n) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = n + W
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	cl = 7
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(n)>>4)))) = uint8(cl)
	o = n
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(o)
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	p = co + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(ci)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cn)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	X = o + 16
	Y = 2147483647
	if uint32(X) < uint32(Y) {
		goto Y
	}
	Z = Y
Z:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ey
	fT = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	h = i + base.I32_trunc_sat_f64_u(fT)
	cp = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681910726581813248
	fU = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fU
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ez)
	cq = 2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cq)
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	if aa != 0 {
		goto aa
	}
	cr = 0
	cs = m.G0
	e = cs - 32
	m.G0 = e
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[39])))
	x = Fn2603(m, j, j)
	a = m.M
	ab = j << 3
	if ab == cr {
		goto ab
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	cu = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+cu, y+104440, ab)
ab:
	if j < 1 {
		goto ac
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 104440
	A = cv
	B = cw
ad:
	aR = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if aR&-8796093022208 != -1618481116086272 {
		ac = B
		goto ae
	}
	cx = Fn2612(m, base.I32_wrap_i64(aR))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(cx)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aS
	eA = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = eA
	Fn2609(m, x, A, e)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = cy
ae:
	ad = A + 1
	if j != ad {
		z = z + 8
		A = ad
		B = ac
		goto ad
	}
ac:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(x)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aT
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eD
	Fn1487(m, b+4240, b+768, 1067264, b+752)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
af:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eE
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = r
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eJ
	Fn1720(m, l4, b+736, b+720, b+704, b+688)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = k
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	fV = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eO
	Fn1718(m, b+4240, b+672, b+656, b+640)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eQ
	Fn2643(m, b+1936, b+624, 97888, 1303640)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eW
	Fn1713(m, b+1680, b+608, b+592, b+576)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if cE != 7 {
		goto d
	}
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(fW) != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if q|128 != 195 {
		goto b
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	g = i + base.I32_trunc_sat_f64_u(fX)
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	switch cF + -6 {
	case 0:
		goto ag
	default:
	case 6:
		goto ah
	case 7:
		goto ai
	}
b:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	Fn2643(m, b+4240, b+224, 69736, 1303784)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = F
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fp
	Fn1713(m, b+2048, b+208, b+192, b+176)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bo
	bp = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ft
	Fn294(m, b+4240, l1, b+160, b+144, b+128)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if 33030144 <= uint32(b+4240) {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c3-(b+4240)) < 131073 {
		goto u
	}
	Fn935(m, b+4240)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
u:
	fZ = *(*float64)(unsafe.Add(a, uint32(d)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = fZ
	bq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bq
	br = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = br
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bs
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fw
	Fn1716(m, b+4192, b+112, b+96, b+80)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fy
	Fn2643(m, b+4240, b+64, 88264, 1303856)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn2643(m, b+4240, b+48, 97288, 1303928)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b))) = fC
	Fn1713(m, b+4240, b+32, b+16, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto d
K:
	if aQ == 0 {
		goto l
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = et
	ch = Fn2518(m, b+784)
	a = m.M
	if ch != 0 {
		goto d
	}
	goto l
W:
	cm = Fn2534(m, W, 7)
	a = m.M
	o = cm
	goto X
Y:
	Z = X
	goto Z
aa:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aa)
	goto af
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	Fn2643(m, b+4240, b+368, 97888, 1303712)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a9
	fY = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 33030144 <= uint32(b+4240) {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cT-(b+4240)) < 131073 {
		goto v
	}
	Fn935(m, b+4240)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
v:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bb
	C = base.I32_wrap_i64(e9)
	if C < 6 {
		goto m
	}
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fY) == 0) != 0 {
		goto m
	}
	if C|128 == 195 {
		goto m
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bc
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fb
	bd = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn1158(m, b+4224, b+352, b+336)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
aj:
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = be
	bf = 4681496210698141696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ff
	Fn1199(m, b+1568, b+320, b+304)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bh
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	Fn1713(m, b+1552, b+288, b+272, b+256)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(bi+-1) {
		goto ak
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto w
	}
	goto b
al:
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a5
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e8
	a6 = 4681904679267860480
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	cR = Fn2625(m, b+400, b+384)
	a = m.M
	if cR == 0 {
		goto b
	}
	goto f
ag:
	if q != 195 {
		goto am
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ag = cN
an:
	switch ag&65535 + -115 {
	case 0:
		goto ao
	default:
		goto b
	case 4:
		goto ap
	}
ai:
	if q != 195 {
		goto aq
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	af = cK
ar:
	if af != 115 {
		goto b
	}
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aZ
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e2
	a0 = 4681907977802743808
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	cM = Fn2625(m, b+496, b+480)
	a = m.M
	if cM != 0 {
		goto f
	}
	goto b
ah:
	if q != 195 {
		goto as
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ae = cG
at:
	switch ae&65535 + -97 {
	case 0:
		goto al
	default:
		goto b
	case 15:
		goto au
	case 18:
		goto av
	}
as:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	ae = cH
	goto at
av:
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aX
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e0
	aY = 4681906878291116032
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aX
	cJ = Fn2625(m, b+464, b+448)
	a = m.M
	if cJ != 0 {
		goto f
	}
	goto b
au:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aV
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eY
	aW = 4681905778779488256
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	cI = Fn2625(m, b+432, b+416)
	a = m.M
	if cI != 0 {
		goto f
	}
	goto b
aq:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	af = cL
	goto ar
am:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	ag = cO
	goto an
ao:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a3
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e6
	a4 = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	cQ = Fn2625(m, b+560, b+544)
	a = m.M
	if cQ == 0 {
		goto b
	}
	goto f
ap:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a1
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e4
	a2 = 4681909627070185472
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	cP = Fn2625(m, b+528, b+512)
	a = m.M
	if cP != 0 {
		goto f
	}
	goto b
m:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = fd
	goto aj
w:
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 0 {
		goto aw
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
	goto g
ak:
	if bi == 0 {
		goto b
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	cY = Fn2518(m, b+240)
	a = m.M
	if cY == 0 {
		goto b
	}
	goto w
aw:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	goto g
y:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto g
}
func Fn534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bh, b, bi, bj, bk, bl, P, t, bm, bn, d, Q, A, bo, bp, bq int32
	var R, br, bs, bt, bu, u, j, bv, bw, bx, by, bz, bA, S, n, T int32
	var B, bB, bC, bD, U, bE, bF, bG, bH, bI, bJ, bK, bL, bM, k, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, V, o, W, C, ca, cb, cc, X, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, Y, ct int32
	var cu, Z, cv, aa, cw, ab, cx, cy, cz, D, cA, cB, ac, cC, cD, cE int32
	var l, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c, c2, c3, c4, c5, c6, c7, ad, p, ae, af, c8, c9, da, db, dc int64
	var ag, ah, dd, de, ai, aj, ak, al, am, an, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, q, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, ao, ap, dF, aq, dG, dH, dI, ar, as, at, au int64
	var dJ, dK, v, dL, dM, dN, av, aw, ax, dO, dP, ay, dQ, dR, dS, az int64
	var dT, dU, dV, dW, aA, aB, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var r, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, aC, aD, en, aE, eo, ep, eq, aF, aG, E, aH, er, es, et, eu int64
	var ev, ew, ex, aI, aJ, ey, ez, aK, aL, eA, F, eB, eC, eD, eE, G int64
	var eF, eG, eH, eI, eJ, H, aM, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var I, eT, eU, eV, eW, eX, eY, eZ, e0, e1, aN, e2, e3, e4, e5, e6 int64
	var aO, e7, e8, e9, fa, fb, aP, fc, fd, fe, aQ, ff, fg, fh, fi, fj int64
	var fk, fl, aR, fm, fn, fo, fp, fq, w, fr, fs, ft, fu, aS, aT, J int64
	var fv, fw, fx, fy, fz, fA, fB, aU, aV, K, aW, fC, fD, fE, fF int64
	var fG, fH, aX, L, aY, e, f, fI, fJ, fK, fL, aZ, a0, a1, a2, a3 float64
	var a4, a5, a6, s, h, fM, fN, fO, fP, fQ, fR, a7, a8, a9, ba, fS float64
	var fT, fU, fV, fW, fX, fY, N, fZ, bb, x, f0, f1, bc, f2, bd, f3 float64
	var y, g, i, O, f4, z, f5, be, bf, bg float64
	_, _, _ = bv, bw, ct
	bh = m.G0
	b = bh - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bi-(b+1504)) < 131073 {
		goto o
	}
	Fn935(m, b+1504)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	c2 = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c3
	Fn2643(m, b+1488, b+1088, 70952, 1328912)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c5
	Fn2643(m, b+1472, b+1072, 107272, 1328984)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	if P != 33 {
		goto M
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c7
	t = b + 1168
	bm = 0
	bn = m.G0
	d = bn - 48
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	fG = *(*float64)(unsafe.Add(a, uint32(b+1056)))
	A = Q + base.I32_trunc_sat_f64_u(fG)
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if bo == bm {
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bp != 0 {
		goto O
	}
N:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ad
c:
	af = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = af
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c8
	R = base.I32_wrap_i64(af)
	if R == 33 {
		goto P
	}
	if R != 6 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665034322607079424
p:
	m.G0 = d + 48
	db = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dc
	br = Fn2624(m, b+1040, 7560, 8)
	a = m.M
	L = base.F64_convert_i32_s(br)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = L
	if base.F64_eq(L, float64(0)) != 0 {
		goto q
	}
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ah
	dd = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dd
	de = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = de
	Fn2643(m, b+1392, b+1024, 70952, 1329056)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ai
	Fn2643(m, b+1360, b+1008, 107272, 1329128)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ak = 4682109738186440704
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = am
	df = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dg
	Fn1713(m, b+1408, b+992, b+976, b+960)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	bv = base.B2i32(j != 72)
	bw = base.B2i32(j&-129 != 67)
	aY = float64(0)
	e = aY
	f = aY
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = e
	if j != 72 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bx = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(fI))))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(bx)
U:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if dj != 1 {
		goto r
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if dk != 1 {
		goto r
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.F64_lt(fJ, fK) != 0 {
		goto s
	}
	O = f
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = 0
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aR
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if fm != aR {
		goto V
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.F64_gt(f4, float64(0)) != 0 {
		goto u
	}
q:
	ft = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ft
	fu = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fu
	Fn2643(m, b+3552, b+96, 107376, 1329848)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	Fn2643(m, b+3552, b+80, 107392, 1329920)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = J
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fv
	if 1 < uint64(J+-1) {
		goto W
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4617315517961601024
X:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fF
Y:
	m.G0 = b + 3568
	return
a:
	return
M:
	if P == 6 {
		goto Z
	}
	aX = float64(0)
aa:
	L = aX
	goto R
O:
	bq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p = *(*int64)(unsafe.Add(a, uint32(Q+bq)))
	if p == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ae
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ae
		goto c
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
		goto c
	}
	if p&4398046511104 != 0 {
		Fn2513(m, d+32, p)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665051914793123840
	goto p
P:
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = da
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	fH = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fH))
	goto p
Z:
	aX = float64(1)
	goto aa
T:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = di
	Fn1721(m, b+1376, b+944)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto U
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e
	if j != 72 {
		goto ab
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto v
	}
	n = base.I32_trunc_sat_f64_u(e)
ac:
	if 2147483646 < uint32(n) {
		goto w
	}
	if base.F64_ne(e, base.F64_convert_i32_u(n)) != 0 {
		goto w
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	T = base.I32_trunc_sat_f64_u(fL)
	B = u + T
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bB) <= uint32(n) {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bC) <= uint32(n) {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	q = *(*int64)(unsafe.Add(a, uint32(u+bD+n<<3)))
	if q == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(q) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = q
g:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ap
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dF
	if base.I32_wrap_i64(ap) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(T)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aq
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dG
	Fn1614(m, b+1312, b+800, n)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
ae:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dI
h:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	Fn2643(m, b+3552, b+784, 107312, 1329200)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = at
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dK
	Fn2643(m, b+3552, b+768, 107328, 1329272)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = v
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dN
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	Fn2643(m, b+3552, b+752, 103048, 1329344)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = av
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(ax+-1) {
		goto af
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto x
	}
	g = e
	i = f
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = g
	e = base.F64_add(g, float64(1))
	f = i
	goto S
r:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = do
	bz = Fn2637(m, b+928, b+912)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != -1 {
		O = f
		goto t
	}
	goto s
f:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ao
	goto g
ab:
	if j&-129 != 67 {
		goto ag
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dw
	Fn1117(m, b+3552, b+864, b+848)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dy
	goto h
v:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ah
	}
	S = 0
ai:
	n = S
	goto ac
ah:
	S = -1
	goto ai
w:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ds
	Fn1714(m, b+1344, b+832, b+816)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto h
ad:
	if q&4398046511104 != 0 {
		U = b + 3552
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
ag:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dC
	Fn1714(m, b+3552, b+896, b+880)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dE
	goto h
x:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(ay+-1) {
		goto aj
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto y
	}
	g = e
	i = f
	goto b
af:
	if ax == 0 {
		g = e
		i = f
		goto b
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dP
	bL = Fn2518(m, b+736)
	a = m.M
	if bL == 0 {
		g = e
		i = f
		goto b
	}
	goto x
y:
	if v&-129 != 67 {
		goto z
	}
	k = base.I32_trunc_sat_f64_u(aZ)
	bN = *(*int32)(unsafe.Add(a, _consts[44]))
	if bN != k {
		goto ak
	}
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = bO
ak:
	bP = *(*int32)(unsafe.Add(a, _consts[46]))
	if bP != k {
		goto al
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = bQ
al:
	bR = *(*int32)(unsafe.Add(a, _consts[48]))
	if bR != k {
		goto am
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = bS
am:
	bT = *(*int32)(unsafe.Add(a, _consts[50]))
	if bT != k {
		goto an
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = bU
an:
	bV = *(*int32)(unsafe.Add(a, _consts[52]))
	if bV != k {
		goto ao
	}
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = bW
ao:
	bX = *(*int32)(unsafe.Add(a, _consts[54]))
	if bX != k {
		goto ap
	}
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = bY
ap:
	bZ = *(*int32)(unsafe.Add(a, _consts[56]))
	if bZ != k {
		goto aq
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = b0
aq:
	b1 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b1 != k {
		goto z
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = b2
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dS
	Fn533(m, b+3552, b+704)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if 1 < uint64(az+-1) {
		goto ar
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto A
	}
	g = e
	i = f
	goto b
aj:
	if ay == 0 {
		g = e
		i = f
		goto b
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dR
	bM = Fn2518(m, b+720)
	a = m.M
	if bM == 0 {
		g = e
		i = f
		goto b
	}
	goto y
A:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dW
	Fn2643(m, b+3552, b+672, 107360, 1329416)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aA
	a6 = e
	s = float64(0)
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	h = base.F64_add(a6, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = h
	if j != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	b6 = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(fM))))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(b6)
au:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if d1 != 1 {
		goto B
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if d2 != 1 {
		goto B
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_lt(fN, fO) != 0 {
		goto C
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = s
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aN
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if e2 != aN {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_add(s, f0)
	D = b + 1344
D:
	f1 = *(*float64)(unsafe.Add(a, uint32(D)))
	bc = base.F64_mul(f1, float64(8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bc
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	Fn2643(m, b+3552, b+192, 103048, 1329776)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aP
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fc
	if aP == 1 {
		ac = b + 1248
		goto aw
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	Fn1032(m, b+3552, b+176)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ac = b + 3552
aw:
	f2 = *(*float64)(unsafe.Add(a, uint32(ac)))
	bd = base.F64_div(bc, base.F64_div(f2, float64(1000)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bd
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aQ
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if ff != aQ {
		goto ax
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_add(bd, f3)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	y = base.F64_add(f, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = y
	if base.F64_gt(y, float64(10)) != 0 {
		O = y
		goto t
	}
	g = base.F64_add(h, float64(-1))
	i = y
	goto b
ar:
	if az == 0 {
		g = e
		i = f
		goto b
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dU
	b4 = Fn2518(m, b+688)
	a = m.M
	if b4 == 0 {
		g = e
		i = f
		goto b
	}
	goto A
at:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dY
	Fn1721(m, b+3552, b+656)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d0
	goto au
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = h
	if j != 72 {
		goto az
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto E
	}
	o = base.I32_trunc_sat_f64_u(h)
aA:
	if 2147483646 < uint32(o) {
		goto F
	}
	if base.F64_ne(h, base.F64_convert_i32_u(o)) != 0 {
		goto F
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	W = base.I32_trunc_sat_f64_u(fP)
	C = u + W
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ca) <= uint32(o) {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(cb) <= uint32(o) {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	r = *(*int64)(unsafe.Add(a, uint32(u+cc+o<<3)))
	if r == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(r) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = r
k:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aD
	en = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = en
	if base.I32_wrap_i64(aD) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(W)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eo
	Fn1614(m, b+1232, b+512, o)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
aC:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eq
l:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	Fn2643(m, b+3552, b+496, 71064, 1329488)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = E
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = E
	if E != 1 {
		goto G
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if er != 1 {
		goto G
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(fQ, fR) != 0 {
		goto i
	}
aD:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ex
	Fn2643(m, b+3552, b+448, 107312, 1329560)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aI
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ez
	Fn2643(m, b+3552, b+432, 107328, 1329632)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aL
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eA
	F = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = F
	if 1 < uint64(F+-1) {
		goto aE
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto H
	}
m:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = G
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eF
	if 1 < uint64(G+-1) {
		goto aF
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto I
	}
	x = s
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = h
	a6 = h
	s = x
	goto as
B:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d6
	b8 = Fn2637(m, b+640, b+624)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != -1 {
		goto i
	}
	goto C
j:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aC
	goto k
az:
	if j&-129 != 67 {
		goto aG
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ee
	Fn1117(m, b+3552, b+576, b+560)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eg
	goto l
E:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aH
	}
	V = 0
aI:
	o = V
	goto aA
aH:
	V = -1
	goto aI
F:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ea
	Fn1714(m, b+1248, b+544, b+528)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto l
aB:
	if r&4398046511104 != 0 {
		X = b + 3552
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto k
aG:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ek
	Fn1714(m, b+3552, b+608, b+592)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = em
	goto l
G:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ev
	ci = Fn2637(m, b+480, b+464)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 1 {
		goto i
	}
	goto aD
H:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eE
	Fn533(m, b+1312, b+400)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto m
aE:
	if F == 0 {
		goto m
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eC
	cm = Fn2518(m, b+416)
	a = m.M
	if cm == 0 {
		goto m
	}
	goto H
I:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eJ
	Fn2643(m, b+3552, b+368, 107360, 1329704)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = H
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if H != 1 {
		goto J
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if eL != 1 {
		goto J
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	fU = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_lt(fT, fU) == 0 {
		goto K
	}
	N = float64(1)
L:
	if eK == 1 {
		bb = fS
		goto aJ
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e1
	Fn1032(m, b+3552, b+256)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	bb = fZ
aJ:
	x = base.F64_add(base.F64_mul(bb, N), s)
	goto n
aF:
	if G == 0 {
		x = s
		goto n
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eH
	co = Fn2518(m, b+384)
	a = m.M
	if co == 0 {
		x = s
		goto n
	}
	goto I
K:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if eQ == 1 {
		Y = b + 1280
		goto aK
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eS
	Fn1032(m, b+3552, b+320)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Y = b + 3552
aK:
	fV = *(*float64)(unsafe.Add(a, uint32(Y)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	ct = base.B2i32(I == 1)
	if I == 1 {
		Z = b + 1216
		goto aL
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eU
	Fn1032(m, b+1104, b+304)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Z = b + 1104
aL:
	fW = *(*float64)(unsafe.Add(a, uint32(Z)))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if eV == 1 {
		aa = b + 1264
		goto aM
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eX
	Fn1032(m, b+3552, b+288)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aa = b + 3552
aM:
	fX = *(*float64)(unsafe.Add(a, uint32(aa)))
	if I == 1 {
		ab = b + 1216
		goto aN
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eZ
	Fn1032(m, b+1104, b+272)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ab = b + 1104
aN:
	fY = *(*float64)(unsafe.Add(a, uint32(ab)))
	N = base.F64_div(base.F64_sub(fV, fW), base.F64_sub(fX, fY))
	goto L
J:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eP
	cq = Fn2637(m, b+352, b+336)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != -1 {
		goto K
	}
	N = float64(1)
	goto L
av:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e6
	Fn1532(m, b+3552, b+240, b+224)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aO
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e7
	if aO == 1 {
		D = b + 1344
		goto D
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e9
	Fn1032(m, b+3552, b+208)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	D = b + 3552
	goto D
ax:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fj
	Fn1035(m, b+3552, b+160, b+144)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fl
	goto ay
u:
	z = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	w = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if w&-129 != 67 {
		goto aO
	}
	l = base.I32_trunc_sat_f64_u(z)
	cF = *(*int32)(unsafe.Add(a, _consts[44]))
	if cF != l {
		goto aP
	}
	cG = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = cG
aP:
	cH = *(*int32)(unsafe.Add(a, _consts[46]))
	if cH != l {
		goto aQ
	}
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = cI
aQ:
	cJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if cJ != l {
		goto aR
	}
	cK = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = cK
aR:
	cL = *(*int32)(unsafe.Add(a, _consts[50]))
	if cL != l {
		goto aS
	}
	cM = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = cM
aS:
	cN = *(*int32)(unsafe.Add(a, _consts[52]))
	if cN != l {
		goto aT
	}
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = cO
aT:
	cP = *(*int32)(unsafe.Add(a, _consts[54]))
	if cP != l {
		goto aU
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = cQ
aU:
	cR = *(*int32)(unsafe.Add(a, _consts[56]))
	if cR != l {
		goto aV
	}
	cS = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = cS
aV:
	cT = *(*int32)(unsafe.Add(a, _consts[58]))
	if cT != l {
		goto aW
	}
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = cU
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
aX:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b))) = fs
	Fn1032(m, b+3552, b)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	be = f5
aY:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_div(be, O), float64(1e+06))
	goto Y
V:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fq
	cD = Fn2637(m, b+128, b+112)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != -1 {
		goto q
	}
	goto u
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = w
	if w == 1 {
		be = z
		goto aY
	}
	goto aX
d:
	fy = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fy
	fz = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fz
	Fn2643(m, b+1456, b+48, 107376, 1329992)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fB
	Fn2643(m, b+3552, b+32, 107392, 1330064)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	Fn2643(m, b+3552, b+16, 107408, 1330136)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = K
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aW
	if base.I32_wrap_i64(K) != 1 {
		goto e
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fD
	goto X
W:
	if J == 0 {
		goto e
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fx
	cY = Fn2518(m, b+64)
	a = m.M
	if cY == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var cu, b, cv, cw, at, c, f, cx, D, S, cy, au, av, aw, ax, cz int32
	var ay, cA, az, aA, cB, cC, cD, aB, g, cE, E, T, cF, aC, aD, aE int32
	var aF, cG, aG, cH, aH, aI, cI, cJ, cK, aJ, h, cL, F, U, cM, aK int32
	var aL, aM, aN, cN, aO, cO, aP, aQ, cP, cQ, cR, aR, i, cS, G, V int32
	var cT, aS, aT, aU, aV, cU, aW, cV, aX, aY, cW, cX, cY, aZ, j, cZ int32
	var H, W, c0, a0, a1, a2, a3, c1, a4, c2, a5, a6, c3, c4, c5, a7 int32
	var k, c6, I, X, c7, a8, a9, ba, c8, c9, bb, da, bc, bd, db, dc int32
	var dd, l, Y, be, x, bf, J, de, df, dg, dh, di, dj, K, dk, bg int32
	var dl, dm, dn, do, dp, dq, bh, bi, Z, L, aa, dr, bj, ab, ac, n int32
	var o, ds, dt, du, bk, dv, dw, dx, dy, dz, dA, dB, dC, dD, N, dE int32
	var dF, dG, dH, dI, w, dJ, e, bl, bm, dK, ad, dL, bn, bo, bp, r int32
	var bq, ae, dM, dN, dO, br, dP, dQ, dR, dS, dT, dU, bs, bt, s, bu int32
	var af, dV, dW, dX, bv, dY, dZ, d0, d1, d2, bw, d3, bx, O, d4, d5 int32
	var d6, by, d7, d8, d9, ea, eb, ec, ed, bz, bA, ee, bB, ag, bC, p int32
	var ef, P, ah, eg, bD, bE, bF, bG, eh, bH, ei, bI, bJ, ej, ek, el int32
	var bK, bL, ai, bM, q, em, Q, aj, en, bN, bO, bP, bQ, eo, bR, ep int32
	var bS, bT, eq, er, es int32
	var d, ak, et, bU, eu, ev, ew, ex, ey, ez, eA, bV, eB, eC, eD, eE int64
	var eF, eG, eH, bW, eI, eJ, eK, eL, eM, eN, eO, bX, eP, eQ, eR, eS int64
	var eT, eU, eV, bY, eW, eX, eY, eZ, e0, e1, bZ, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, t, b0, b1, fd, fe, ff, fg, fh, fi, b2 int64
	var fj, fk, fl, fm, b3, fn, b4, fo, fp, fq, fr, fs, al, ft, fu, fv int64
	var am, fw, fx, y, b5, fy, fz, fA, fB, u, fC, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, b6, b7, fT, b8, fU int64
	var fV, fW, fX, fY, an, fZ, f0, f1, b9, f2, f3, ca, cb, R, f4, f5 int64
	var f6, f7, f8, v, f9, ao, cc, ga, gb, ap, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, cd int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, ce, gX, gY, gZ, g0, aq, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, cf, ht, cg, ch, hu float64
	var hv, ci, cj, z, hw, hx, ck, hy, A, hz, cl, cm, B, hA, hB, cn float64
	var hC, ar, C, hD, hE, co, hF, cp, hG, hH, cq, as, cr, cs, ct, hI float64
	_, _ = dg, dn
	cu = m.G0
	b = cu - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cv-(b+1168)) < 131073 {
		goto x
	}
	Fn935(m, b+1168)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
x:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(ak) == 0 {
		goto U
	}
	at = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	hi = *(*float64)(unsafe.Add(a, uint32(l3)))
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if et == 7 {
		goto V
	}
	f = at
W:
	if f == 0 {
		D = at
		goto X
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	D = cx
X:
	if D == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[60])))
	if int32(uint32(S)>>16) != D {
		goto y
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	au = c + cy
	av = S & 65535
	aw = 3
	ax = av << (uint(aw) % 32)
	hj = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(au+ax+S&65528)+8)) = hj
	*(*uint8)(unsafe.Add(a, uint32(au+av+ax&524224))) = uint8(bU)
	if uint32(base.I32_wrap_i64(bU)) < uint32(aw) {
		goto e
	}
	cz = 0
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	if ay == cz {
		goto e
	}
	if uint32(f) < uint32(ay) {
		goto Y
	}
	cA = *(*int32)(unsafe.Add(a, _consts[13]))
	az = int32(uint32(f) >> 5)
	aA = cA + az&134217472 + az&224
	eu = *(*int64)(unsafe.Add(a, uint32(aA)))
	ev = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if eu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(ev^-1) == 0 {
		goto e
	}
Y:
	cB = *(*int32)(unsafe.Add(a, _consts[14]))
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(f)>>9)))) = uint8(cC)
e:
	aB = 0
	hk = *(*float64)(unsafe.Add(a, uint32(l3)))
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eA == 7 {
		goto Z
	}
	g = aB
aa:
	if g == 0 {
		E = aB
		goto ab
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	E = cE
ab:
	if E == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[61])))
	if int32(uint32(T)>>16) != E {
		goto z
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aC = c + cF
	aD = T & 65535
	aE = 3
	aF = aD << (uint(aE) % 32)
	hl = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(aC+aF+T&65528)+8)) = hl
	*(*uint8)(unsafe.Add(a, uint32(aC+aD+aF&524224))) = uint8(bV)
	if uint32(base.I32_wrap_i64(bV)) < uint32(aE) {
		goto f
	}
	cG = 0
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	if aG == cG {
		goto f
	}
	if uint32(g) < uint32(aG) {
		goto ac
	}
	cH = *(*int32)(unsafe.Add(a, _consts[13]))
	aH = int32(uint32(g) >> 5)
	aI = cH + aH&134217472 + aH&224
	eB = *(*int64)(unsafe.Add(a, uint32(aI)))
	eC = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	if eB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(eC^-1) == 0 {
		goto f
	}
ac:
	cI = *(*int32)(unsafe.Add(a, _consts[14]))
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(g)>>9)))) = uint8(cJ)
f:
	aJ = 0
	hm = *(*float64)(unsafe.Add(a, uint32(l3)))
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eH == 7 {
		goto ad
	}
	h = aJ
ae:
	if h == 0 {
		F = aJ
		goto af
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	F = cL
af:
	if F == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[62])))
	if int32(uint32(U)>>16) != F {
		goto A
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aK = c + cM
	aL = U & 65535
	aM = 3
	aN = aL << (uint(aM) % 32)
	hn = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(aK+aN+U&65528)+8)) = hn
	*(*uint8)(unsafe.Add(a, uint32(aK+aL+aN&524224))) = uint8(bW)
	if uint32(base.I32_wrap_i64(bW)) < uint32(aM) {
		goto g
	}
	cN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	if aO == cN {
		goto g
	}
	if uint32(h) < uint32(aO) {
		goto ag
	}
	cO = *(*int32)(unsafe.Add(a, _consts[13]))
	aP = int32(uint32(h) >> 5)
	aQ = cO + aP&134217472 + aP&224
	eI = *(*int64)(unsafe.Add(a, uint32(aQ)))
	eJ = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	if eI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(eJ^-1) == 0 {
		goto g
	}
ag:
	cP = *(*int32)(unsafe.Add(a, _consts[14]))
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(h)>>9)))) = uint8(cQ)
g:
	aR = 0
	ho = *(*float64)(unsafe.Add(a, uint32(l3)))
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eO == 7 {
		goto ah
	}
	i = aR
ai:
	if i == 0 {
		G = aR
		goto aj
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	G = cS
aj:
	if G == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[63])))
	if int32(uint32(V)>>16) != G {
		goto B
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aS = c + cT
	aT = V & 65535
	aU = 3
	aV = aT << (uint(aU) % 32)
	hp = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(aS+aV+V&65528)+8)) = hp
	*(*uint8)(unsafe.Add(a, uint32(aS+aT+aV&524224))) = uint8(bX)
	if uint32(base.I32_wrap_i64(bX)) < uint32(aU) {
		goto h
	}
	cU = 0
	aW = *(*int32)(unsafe.Add(a, _consts[12]))
	if aW == cU {
		goto h
	}
	if uint32(i) < uint32(aW) {
		goto ak
	}
	cV = *(*int32)(unsafe.Add(a, _consts[13]))
	aX = int32(uint32(i) >> 5)
	aY = cV + aX&134217472 + aX&224
	eP = *(*int64)(unsafe.Add(a, uint32(aY)))
	eQ = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	if eP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(eQ^-1) == 0 {
		goto h
	}
ak:
	cW = *(*int32)(unsafe.Add(a, _consts[14]))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(i)>>9)))) = uint8(cX)
h:
	aZ = 0
	hq = *(*float64)(unsafe.Add(a, uint32(l3)))
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eV == 7 {
		goto al
	}
	j = aZ
am:
	if j == 0 {
		H = aZ
		goto an
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	H = cZ
an:
	if H == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[64])))
	if int32(uint32(W)>>16) != H {
		goto C
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	a0 = c + c0
	a1 = W & 65535
	a2 = 3
	a3 = a1 << (uint(a2) % 32)
	hr = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(a0+a3+W&65528)+8)) = hr
	*(*uint8)(unsafe.Add(a, uint32(a0+a1+a3&524224))) = uint8(bY)
	if uint32(base.I32_wrap_i64(bY)) < uint32(a2) {
		goto i
	}
	c1 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	if a4 == c1 {
		goto i
	}
	if uint32(j) < uint32(a4) {
		goto ao
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[13]))
	a5 = int32(uint32(j) >> 5)
	a6 = c2 + a5&134217472 + a5&224
	eW = *(*int64)(unsafe.Add(a, uint32(a6)))
	eX = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	if eW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(eX^-1) == 0 {
		goto i
	}
ao:
	c3 = *(*int32)(unsafe.Add(a, _consts[14]))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(j)>>9)))) = uint8(c4)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
	bZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bZ
	a7 = 0
	hs = *(*float64)(unsafe.Add(a, uint32(l3)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e2 == bZ {
		goto ap
	}
	k = a7
aq:
	if k == 0 {
		I = a7
		goto ar
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	I = c6
ar:
	if I == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[65])))
	if int32(uint32(X)>>16) != I {
		goto D
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	a8 = c + c7
	a9 = X & 65535
	ba = a9 << 3
	*(*int64)(unsafe.Add(a, uint32(a8+ba+X&65528)+8)) = 0
	c8 = 7
	*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))) = uint8(c8)
	c9 = 0
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	if bb == c9 {
		goto p
	}
	if uint32(k) < uint32(bb) {
		goto as
	}
	da = *(*int32)(unsafe.Add(a, _consts[13]))
	bc = int32(uint32(k) >> 5)
	bd = da + bc&134217472 + bc&224
	e3 = *(*int64)(unsafe.Add(a, uint32(bd)))
	e4 = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	if e3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(e4^-1) == 0 {
		goto p
	}
as:
	db = *(*int32)(unsafe.Add(a, _consts[14]))
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(k)>>9)))) = uint8(dc)
p:
	l = c + l1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	cf = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = base.I64_extend_i32_u(Y)
	be = 0
	if Y != 7 {
		K = be
		goto q
	}
	x = base.I32_trunc_sat_f64_u(cf)
	bf = c + x
	J = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+6)))
	if J == 0 {
		K = x
		goto q
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fa
	de = Fn1189(m, b+736)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		K = x
		goto q
	}
	dg = 0
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	di = *(*int32)(unsafe.Add(a, _consts[23]))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(dh+di+J*24)+22)))
	if dj == 0 {
		goto at
	}
	K = x
q:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fc
	Fn1036(m, b+3248, b+720)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	bg = base.I32_trunc_sat_f64_u(ht)
	dl = *(*int32)(unsafe.Add(a, uint32(c+bg)))
	bh = bg
	bi = be
	Z = dl
	L = 65536
	aa = K
au:
	dr = *(*int32)(unsafe.Add(a, _consts[24]))
	if Z == 0 {
		goto av
	}
	bj = c + aa
	ab = c + bh
	ac = c
	n = 0
	o = bi + c + 9
aw:
	if L != 65536 {
		goto ax
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ds) <= uint32(n) {
		goto r
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(dt) <= uint32(n) {
		goto r
	}
	du = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	t = *(*int64)(unsafe.Add(a, uint32(ac+du)))
	if t == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(t) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = t
s:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fe
az:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+6)))
	if L == dx {
		goto j
	}
	if Y != 7 {
		goto aA
	}
	dy = *(*int32)(unsafe.Add(a, _consts[24]))
	if dy == dr {
		goto j
	}
aA:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fi
	Fn1554(m, b+992, b+704, b+688)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(b2+-1) {
		goto aB
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+992))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto j
	}
b:
	by = n + 1
	if Z != by {
		ac = ac + 8
		n = by
		o = o + 12
		goto aw
	}
av:
	cp = *(*float64)(unsafe.Add(a, uint32(l3)))
	gV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gW
	Fn2643(m, b+1152, b+112, 82200, 1104488)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if ce == 0 {
		goto aC
	}
	if ce != 7 {
		goto E
	}
	hG = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(hG) != 0 {
		goto E
	}
aC:
	gX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gY
	Fn2643(m, b+1136, b+64, 82416, 1104632)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	hH = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	as = base.F64_convert_i32_u(base.B2i32(d9 == 2) & base.B2i32(base.I32_trunc_sat_f64_u(hH) == 0))
aD:
	cr = float64(0)
	if base.F64_gt(as, cr)|base.F64_lt(as, cr) != 1 {
		goto t
	}
aE:
	bz = 1096
	bA = 1104
aF:
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = c + ee
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bB+bA))))
	cs = *(*float64)(unsafe.Add(a, uint32(bB+bz)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = base.I64_extend_i32_u(ag) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = cp
	bC = 0
	if ak == 7 {
		goto aG
	}
	p = bC
aH:
	if p == 0 {
		P = bC
		goto aI
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	P = ef
aI:
	if P == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[66])))
	if int32(uint32(ah)>>16) != P {
		goto F
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bD = c + eg
	bE = ah & 65535
	bF = 3
	bG = bE << (uint(bF) % 32)
	*(*float64)(unsafe.Add(a, uint32(bD+bG+ah&65528)+8)) = cs
	*(*uint8)(unsafe.Add(a, uint32(bD+bE+bG&524224))) = uint8(ag)
	if uint32(ag&255) < uint32(bF) {
		goto k
	}
	eh = 0
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	if bH == eh {
		goto k
	}
	if uint32(p) < uint32(bH) {
		goto aJ
	}
	ei = *(*int32)(unsafe.Add(a, _consts[13]))
	bI = int32(uint32(p) >> 5)
	bJ = ei + bI&134217472 + bI&224
	g3 = *(*int64)(unsafe.Add(a, uint32(bJ)))
	g4 = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	if g3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(g4^-1) == 0 {
		goto k
	}
aJ:
	ej = *(*int32)(unsafe.Add(a, _consts[14]))
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(p)>>9)))) = uint8(ek)
k:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(bK)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	bL = c + bK
	ct = *(*float64)(unsafe.Add(a, uint32(bL)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ct
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(ai) & 255
	bM = 0
	hI = *(*float64)(unsafe.Add(a, uint32(l3)))
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g9 == 7 {
		goto aK
	}
	q = bM
aL:
	if q == 0 {
		Q = bM
		goto aM
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	Q = em
aM:
	if Q == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[67])))
	if int32(uint32(aj)>>16) != Q {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bN = c + en
	bO = aj & 65535
	bP = 3
	bQ = bO << (uint(bP) % 32)
	*(*float64)(unsafe.Add(a, uint32(bN+bQ+aj&65528)+8)) = ct
	*(*uint8)(unsafe.Add(a, uint32(bN+bO+bQ&524224))) = uint8(ai)
	if uint32(ai&255) < uint32(bP) {
		goto c
	}
	eo = 0
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	if bR == eo {
		goto c
	}
	if uint32(q) < uint32(bR) {
		goto aN
	}
	ep = *(*int32)(unsafe.Add(a, _consts[13]))
	bS = int32(uint32(q) >> 5)
	bT = ep + bS&134217472 + bS&224
	ha = *(*int64)(unsafe.Add(a, uint32(bT)))
	hb = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	if ha&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(hb^-1) == 0 {
		goto c
	}
aN:
	eq = *(*int32)(unsafe.Add(a, _consts[14]))
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(q)>>9)))) = uint8(er)
c:
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hh
	m.G0 = b + 3264
	return
a:
	return
U:
	Fn2532(m, 42, 67560)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	f = base.I32_trunc_sat_f64_u(hi)
	goto W
y:
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ez
	Fn1562(m, b+3248, b+928, 82304, b+912, 1104056, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto e
Z:
	g = base.I32_trunc_sat_f64_u(hk)
	goto aa
z:
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eG
	Fn1562(m, b+3248, b+896, 82320, b+880, 1104128, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto f
ad:
	h = base.I32_trunc_sat_f64_u(hm)
	goto ae
A:
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eN
	Fn1562(m, b+3248, b+864, 68448, b+848, 1104200, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto g
ah:
	i = base.I32_trunc_sat_f64_u(ho)
	goto ai
B:
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eU
	Fn1562(m, b+3248, b+832, 82336, b+816, 1104272, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto h
al:
	j = base.I32_trunc_sat_f64_u(hq)
	goto am
C:
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e1
	Fn1562(m, b+3248, b+800, 82352, b+784, 1104344, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto i
ap:
	k = base.I32_trunc_sat_f64_u(hs)
	goto aq
D:
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e8
	Fn1562(m, b+3248, b+768, 82368, b+752, 1104416, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto p
at:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*int32)(unsafe.Add(a, _consts[23]))
	dq = *(*int32)(unsafe.Add(a, uint32(do+dp+J*24)+8))
	bh = 0
	bi = dq + 8
	Z = dm
	L = J
	aa = x
	goto au
aO:
	Fn2532(m, 42, 67560)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = b1
	goto s
ax:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	if dv&4 == 0 {
		goto b
	}
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b0 == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b0
	dw = *(*int32)(unsafe.Add(a, uint32(o+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(dw)
	goto az
ay:
	if t&4398046511104 != 0 {
		bk = b + 3248
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto s
j:
	hu = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = hu
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fm
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fn
	Fn2643(m, b+3248, b+656, 67016, 1467800)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hv = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = hv
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b4
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fs
	Fn1713(m, b+1104, b+640, b+624, b+608)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ft
	if 1 < uint64(al+-1) {
		goto aP
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto H
	}
	goto b
aB:
	if b2 == 0 {
		goto b
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fk
	dA = Fn2518(m, b+672)
	a = m.M
	if dA == 0 {
		goto b
	}
	goto j
H:
	z = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	am = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = am
	if N != 7 {
		goto aQ
	}
	if aa != base.I32_trunc_sat_f64_u(z) {
		goto d
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+6)))
	if L != dE {
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o+-5)))
	hw = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if dF != base.I32_trunc_sat_f64_u(hw) {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if dG != dH {
		goto d
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	if dI&1 != 0 {
		goto d
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fx
	w = b + 1056
	dJ = m.G0
	e = dJ - 48
	m.G0 = e
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	hx = *(*float64)(unsafe.Add(a, uint32(b+464)))
	bm = bl + base.I32_trunc_sat_f64_u(hx)
	dK = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ad = bl + dK
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+6)))
	if dL != 0 {
		goto aR
	}
	bn = ad + n*20
	ck = *(*float64)(unsafe.Add(a, uint32(bn)+8))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+17)))
	if y != 58 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = y
	b5 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = b5
	*(*int64)(unsafe.Add(a, uint32(e))) = b5
	Fn2622(m, e+32, e)
	a = m.M
	fy = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(w))) = fz
I:
	m.G0 = e + 48
aT:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = an
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f1
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	hz = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 1 < uint64(an+-1) {
		goto aU
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto J
	}
K:
	bs = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if bs != 72 {
		goto aV
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if f8 != 1 {
		goto u
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto L
	}
	s = base.I32_trunc_sat_f64_u(B)
aW:
	if 2147483646 < uint32(s) {
		goto M
	}
	if base.F64_ne(B, base.F64_convert_i32_u(s)) != 0 {
		goto M
	}
	hA = *(*float64)(unsafe.Add(a, uint32(l7)))
	bu = base.I32_trunc_sat_f64_u(hA)
	af = c + bu
	dV = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(dV) <= uint32(s) {
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(dW) <= uint32(s) {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+dX+s<<3)))
	if v == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(v) {
		goto aX
	}
	ap = 1
	ar = base.F64_reinterpret_i64(v)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ar
v:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gx
aY:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if d2 != 1 {
		goto aZ
	}
	bw = base.I32_wrap_i64(b9)
	if bw == 72 {
		goto a0
	}
	if bw != 0 {
		goto a1
	}
	Fn2532(m, 42, 67560)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if al == 0 {
		goto b
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fv
	dD = Fn2518(m, b+592)
	a = m.M
	if dD == 0 {
		goto b
	}
	goto H
m:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fY
	goto aT
n:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b7
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fT
	if base.I32_wrap_i64(b7) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bq)
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	fU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fU
	Fn1614(m, b+1008, b+512, r)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
a2:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fW
	goto m
w:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = b6
	goto n
o:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fQ
	Fn1714(m, b+3248, b+496, b+480)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fS
	goto m
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = z
	goto o
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = z
	if N != 72 {
		goto a3
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if fB != 1 {
		goto o
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto O
	}
	r = base.I32_trunc_sat_f64_u(A)
a4:
	if 2147483646 < uint32(r) {
		goto P
	}
	if base.F64_ne(A, base.F64_convert_i32_u(r)) != 0 {
		goto P
	}
	bq = base.I32_trunc_sat_f64_u(z)
	ae = c + bq
	dM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(dM) <= uint32(r) {
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(dN) <= uint32(r) {
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+dO+r<<3)))
	if u == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(u) {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = u
	goto n
aR:
	bo = n << 3
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(ad+n+bo&-64))))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fA
	hy = *(*float64)(unsafe.Add(a, uint32(ad+bo+n&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(w))) = hy
	goto I
aS:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(w))) = ck
	goto I
a3:
	if N&127 != 67 {
		goto o
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if fG != 1 {
		goto o
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fK
	Fn1117(m, b+3248, b+576, b+560)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fM
	goto m
O:
	if base.F64_gt(A, float64(0)) != 0 {
		goto a6
	}
	bp = 0
a7:
	r = bp
	goto a4
a6:
	bp = -1
	goto a7
P:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fF
	Fn1714(m, b+1024, b+544, b+528)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto m
a5:
	if u&4398046511104 != 0 {
		br = b + 3248
		*(*int64)(unsafe.Add(a, uint32(br)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto n
J:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cb
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	f4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f5
	Fn1713(m, b+3248, b+432, b+416, b+400)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f7
	goto aY
aU:
	if an == 0 {
		goto K
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f3
	dT = Fn2518(m, b+448)
	a = m.M
	if dT == 0 {
		goto K
	}
	goto J
u:
	gq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gt
	Fn1714(m, b+3248, b+352, b+336)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gv
	goto v
aV:
	if bs&-129 != 67 {
		goto u
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if gi != 1 {
		goto u
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gm
	Fn1117(m, b+3248, b+384, b+368)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gp
	goto v
L:
	if base.F64_gt(B, float64(0)) != 0 {
		goto a8
	}
	bt = 0
a9:
	s = bt
	goto aW
a8:
	bt = -1
	goto a9
M:
	gc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gf
	Fn1714(m, b+3248, b+320, b+304)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gh
	goto v
l:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bu)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	ga = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ga
	Fn1614(m, b+3248, b+288, s)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	hC = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ap = gb
	ar = hC
	goto N
aX:
	if v&4398046511104 == 0 {
		goto ba
	}
	bv = b + 3248
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	hB = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ao = f9
	cn = hB
bb:
	if base.I32_wrap_i64(ao) != 0 {
		ap = ao
		ar = cn
		goto N
	}
	goto l
ba:
	ao = int64(uint64(v)>>43) & 255
	cn = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto bb
aZ:
	if b9 == 0 {
		goto aO
	}
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gT
	Fn1157(m, b+3248, b+272, b+256, b+240)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gU
	hF = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = hF
	goto b
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = co
	goto b
R:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	hE = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	cd = gN
	co = hE
	goto Q
a1:
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gM
	Fn1157(m, b+3248, b+160, b+144, b+128)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto R
a0:
	C = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto S
	}
	O = base.I32_trunc_sat_f64_u(C)
bc:
	if 2147483646 < uint32(O) {
		goto T
	}
	if base.F64_ne(C, base.F64_convert_i32_u(O)) != 0 {
		goto T
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gz
	Fn2609(m, base.I32_trunc_sat_f64_u(hz), O, b+176)
	a = m.M
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	hD = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	cd = gA
	co = hD
	goto Q
S:
	if base.F64_gt(C, float64(0)) != 0 {
		goto bd
	}
	bx = 0
be:
	O = bx
	goto bc
bd:
	bx = -1
	goto be
T:
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gG
	Fn1157(m, b+3248, b+224, b+208, b+192)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto R
t:
	bz = 1112
	bA = 1120
	goto aF
bf:
	if aq == 0 {
		goto t
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g2
	eb = Fn2518(m, b+80)
	a = m.M
	if eb != 0 {
		goto aE
	}
	goto t
E:
	gZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g0
	Fn2643(m, b+1136, b+96, 82200, 1104560)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = cq
	if 1 < uint64(aq+-1) {
		goto bf
	}
	as = cq
	goto aD
aG:
	p = base.I32_trunc_sat_f64_u(cp)
	goto aH
F:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g8
	Fn1562(m, b+3248, b+48, 82392, b+32, 1104704, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto k
aK:
	q = base.I32_trunc_sat_f64_u(hI)
	goto aL
G:
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b))) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hf
	Fn1562(m, b+3248, b+16, 82432, b, 1104776, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, c7, b, aN, P, f, ak, al, am, aO, c8, c9, o, l, q, da int32
	var db, r, dc, dd, an, I, de, df, i, aP, ao, dg, dh, di, aQ, dj int32
	var dk, dl, aR, J, dm, dn, j, aS, ap, do, dp, dq, aT, dr, ds, aU int32
	var aV, dt, du, aW, aq, ar, Q, aX, dv, dw, aY, dx, aZ, dy, a0, a1 int32
	var B, C, s, K, a2, dz, dA, dB, dC, dD, dE, R, L, dF, y, a3 int32
	var a4, dG, U, dH, dI, c, g, d, e, dJ, dK, dL, dM, a5, a6, a7 int32
	var dN, a8, dO, dP, dQ, a9, as, ba, n, dR, bb, dS, bc, bd, at, V int32
	var dT, dU, dV, dW, W, dX, dY, X, be, bf, bg, Y, dZ, d0, bh, d1 int32
	var d2, z, d3, S, au, bi, av, d4, d5, d6, aw, ax, ay, d7, d8, bj int32
	var bk, d9, ea, eb, ec, ed, ee, bl, bm, bn, az, Z, ef, eg, eh, N int32
	var aa, bo, ei, bp, ej, aA, bq, br, ek, el, bs, bt, em, bu, en, aB int32
	var bv, bw, eo, bx, ep, eq, D, er, by, bz, aC, ab, es, et, eu, ev int32
	var E, bA, ew, ac, bB, ex, bC, ey, aD, bD, bE, ez, eA, bF, bG, eB int32
	var bH, eC, aE, bI, bJ, eD, bK, bL, eE, bM, eF, aF, bN, bO, eG, bP int32
	var eH, bQ, bR, aG, bS, bT, eI, aH, eJ, eK, eL, eM, eN, eO int32
	var aI, eP, p, eQ, eR, eS, eT, bU, eU, eV, eW, bV, aJ, A, eX, eY float64
	var eZ, e0, e1, e2, h, e3, e4, T, ad, bW, bX, e5, O, bY, aK, bZ float64
	var e6, e7, b0, b1, t, u, v, w, x, e8 float64
	var k, b2, e9, fa, fb, fc, fd, b3, b4, fe, ff, b5, ae, b6, fg, fh int64
	var b7, b8, fi, fj, fk, fl, b9, F, ca, cb, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, cc, G, cd, ce, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, cf, fG, fH, fI, cg, fJ, fK, fL, fM, fN, ch, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, fW, ci, fX, fY, aL, fZ, f0, aM, f1, f2, f3 int64
	var f4, f5, cj, ck, cl, f6, f7, f8, f9, ga, cm, gb, gc, gd, ge, gf int64
	var cn, co, gg, cp, gh, gi, gj, cq, gk, gl, cr, gm, gn, gp, gq, cs int64
	var ct, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, cu, cv, gB, gC, gD int64
	var gE, gF, gG, gH, gI, gJ, gK, cw, cx, cy, cz, cA, af, cB, gL, gM int64
	var cC, cD, cE, cF, cG, ag, cH, cI, cJ, cK, gN, gO, gP, gQ, gR, cL int64
	var cM, cN, cO, gS, gT, gU, gV, gW, gX, cP, cQ, cR, cS, cT, ah, cU int64
	var gY, gZ, cV, cW, cX, cY, cZ, ai, c0, g0, g1, c1, c2, c3, c4, c5 int64
	var aj, c6, g2 int64
	_, _, _, _, _, _, _ = ds, du, dv, dA, dC, dD, dN
	H = 0
	c7 = m.G0
	b = c7 - 3696
	m.G0 = b
	aN = -1
	P = H
	f = H
	ak = H
	al = H
	am = H
	aI = float64(0)
	aO = H
G:
	if aN == 1 {
		B = P
		C = ak
		s = al
		K = am
		A = aI
		a2 = aO
		goto n
	}
	if 33030144 <= uint32(b+1600) {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c8-(b+1600)) < 131073 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = aI
	Fn935(m, b+1600)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
o:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = k
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	l = o + l1
	eP = *(*float64)(unsafe.Add(a, uint32(l)+3080))
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3088)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = P
	q = b + 1592
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = o
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = p
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fb
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fd
	Fn334(m, b+1568, l1, b+920, b+904, b+888)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b3
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = p
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b3
	Fn1714(m, l3, b+872, b+856)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = l
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b5
	eQ = *(*float64)(unsafe.Add(a, uint32(l)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = eQ
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = p
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = o
	r = b + 1576
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = r
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b6
	eR = *(*float64)(unsafe.Add(a, uint32(l)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = eR
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b5
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ae
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b6
	Fn1713(m, b+1536, b+840, b+824, b+808)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b7
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = p
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b7
	Fn1714(m, l2, b+792, b+776)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an != 33 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = p
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fl
	I = b + 1312
	de = 0
	df = m.G0
	i = df - 48
	m.G0 = i
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	eS = *(*float64)(unsafe.Add(a, uint32(b+760)))
	ao = aP + base.I32_trunc_sat_f64_u(eS)
	dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dg == de {
		goto I
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if dh != 0 {
		goto J
	}
I:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = b9
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = b9
b:
	cb = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cb
	fm = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fm
	aQ = base.I32_wrap_i64(cb)
	if aQ == 33 {
		goto K
	}
	if aQ != 6 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(I))) = 4665034322607079424
p:
	m.G0 = i + 48
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = p
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fq
	dj = Fn2624(m, b+744, 7576, 6)
	a = m.M
	bU = base.F64_convert_i32_s(dj)
M:
	if base.F64_eq(bU, float64(0)) != 0 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dk != 7 {
		goto N
	}
	eU = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(eU) == 0 {
		goto e
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = p
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fs
	Fn2643(m, b+1584, b+728, 31232, 1278368)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if aR != 33 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = p
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fu
	J = b + 1296
	dm = 0
	dn = m.G0
	j = dn - 48
	m.G0 = j
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	eV = *(*float64)(unsafe.Add(a, uint32(b+712)))
	ap = aS + base.I32_trunc_sat_f64_u(eV)
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if do == dm {
		goto P
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if dp != 0 {
		goto Q
	}
P:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = cc
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cc
c:
	ce = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ce
	fv = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fv
	aT = base.I32_wrap_i64(ce)
	if aT == 33 {
		goto R
	}
	if aT != 6 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665034322607079424
q:
	m.G0 = j + 48
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = p
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fz
	dr = Fn2624(m, b+696, 7560, 8)
	a = m.M
	aJ = base.F64_convert_i32_s(dr)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aJ
	if base.F64_eq(aJ, float64(0)) != 0 {
		goto e
	}
	ds = 0
	aU = *(*int32)(unsafe.Add(a, _consts[68]))
	aV = aU + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = aV
	dt = *(*int32)(unsafe.Add(a, _consts[69]))
	if aU < dt {
		aZ = aV
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = p
	du = 0
	aW = *(*int32)(unsafe.Add(a, _consts[68]))
	aq = *(*int32)(unsafe.Add(a, _consts[69]))
	if aW <= aq {
		aX = aq
		goto U
	}
	ar = aq
V:
	if ar != 0 {
		goto W
	}
	Q = 8
X:
	if Q < aW {
		ar = Q
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = Q
	aX = Q
U:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[70]))
	aY = Fn931(m, dw, aX*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = aY
	if aY != 0 {
		goto Y
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	m.G0 = b + 3696
	return
a:
	eH = int32(m.ExcTag)
	g2 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eH == 0 {
		goto aa
	}
	m.ExcPending = 1
ab:
	return
s:
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	Fn330(m, b+1232, l1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fW
	Fn2643(m, b+1216, b+600, 88816, 1278440)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ci
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ci
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fX
	Fn2643(m, b+1200, b+584, 89152, 1278512)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fY
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	T = *(*float64)(unsafe.Add(a, uint32(l4)))
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f0
	Fn2643(m, b+1184, b+568, 87936, 1278584)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aM
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f1
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aL
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if aL != 1 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	a5 = base.B2i32(aM != 1) | base.F64_ne(T, ad)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(a5)
	if a5 != 0 {
		goto d
	}
	D = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	er = 3
	by = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[3]))))
	aC = by * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4])))
	es = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[5])))
	if uint32(es) <= uint32(ab) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4]))) = ab + bz
	et = *(*int32)(unsafe.Add(a, _consts[6]))
	eu = 72
	*(*uint8)(unsafe.Add(a, uint32(et+int32(uint32(ab)>>4)))) = uint8(eu)
	E = ab
ae:
	bA = 0
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = ew + E
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gX
	bB = b + 40
	v = *(*float64)(unsafe.Add(a, uint32(bB)))
	cP = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	cQ = cP + -1
	if 3 < uint64(cQ) {
		goto h
	}
	switch base.I32_wrap_i64(cQ) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto af
	}
	cR = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(cR) {
		goto ag
	}
	cS = cR
ah:
	ah = cS
t:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = eA + E
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	if ah == 0 {
		goto ai
	}
	cU = ah
aj:
	*(*int64)(unsafe.Add(a, uint32(bF+ez)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gZ
	bG = b + 24
	w = *(*float64)(unsafe.Add(a, uint32(bG)))
	cV = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	cW = cV + -1
	if 3 < uint64(cW) {
		goto i
	}
	switch base.I32_wrap_i64(cW) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ak
	}
	cX = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(cX) {
		goto al
	}
	cY = cX
am:
	ai = cY
u:
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = eD + E
	*(*int32)(unsafe.Add(a, uint32(bK))) = 2
	if ai == 0 {
		goto an
	}
	c0 = ai
ao:
	*(*int64)(unsafe.Add(a, uint32(bK+8)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g1
	bL = b + 8
	x = *(*float64)(unsafe.Add(a, uint32(bL)))
	c1 = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	c2 = c1 + -1
	if 3 < uint64(c2) {
		goto j
	}
	switch base.I32_wrap_i64(c2) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ap
	}
	c3 = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(c3) {
		goto aq
	}
	c4 = c3
ar:
	aj = c4
v:
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = eG + E
	*(*int32)(unsafe.Add(a, uint32(bP))) = 3
	if aj == 0 {
		goto as
	}
	c6 = aj
at:
	*(*int64)(unsafe.Add(a, uint32(bP+16)+16)) = c6
	goto Z
e:
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fS
	c = r
	g = q
	d = l
	e = o
	h = p
	goto s
n:
	if a2 != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = A
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fB
	Fn328(m, b+1280, l1, b+616)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = dB + -1
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fD
	c = B
	g = C
	d = s
	e = K
	h = A
	goto s
H:
	bU = base.F64_convert_i32_u(base.B2i32(2 < uint32(an&-5)) & base.B2i32(an&-129 != 67))
	goto M
J:
	di = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	F = *(*int64)(unsafe.Add(a, uint32(aP+di)))
	if F == 0 {
		ca = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = ca
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = ca
		goto b
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = F
		goto b
	}
	if F&4398046511104 != 0 {
		Fn2513(m, i+32, F)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(I))) = 4665051914793123840
	goto p
K:
	fn = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fo
	Fn1314(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	eT = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eT))
	goto p
O:
	if aR == 6 {
		goto av
	}
	bV = float64(0)
aw:
	aJ = bV
	goto T
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	G = *(*int64)(unsafe.Add(a, uint32(aS+dq)))
	if G == 0 {
		cd = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = cd
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = cd
		goto c
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = G
		goto c
	}
	if G&4398046511104 != 0 {
		Fn2513(m, j+32, G)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto c
S:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665051914793123840
	goto q
R:
	fw = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fx
	Fn1314(m, j+32, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	eW = *(*float64)(unsafe.Add(a, uint32(j)+32))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eW))
	goto q
av:
	bV = float64(1)
	goto aw
r:
	dy = *(*int32)(unsafe.Add(a, _consts[70]))
	a0 = dy + aZ*164 + -164
	a1 = b + 940
	if a1 == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	B = r
	C = q
	s = l
	K = o
	A = p
	a2 = 0
	goto n
Y:
	dx = *(*int32)(unsafe.Add(a, _consts[68]))
	aZ = dx
	goto r
W:
	Q = ar << 1
	goto X
ax:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dC = 0
	fE = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fE
	dD = 8
	fF = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fF
	*(*int64)(unsafe.Add(a, uint32(C))) = 37
	dE = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = dE + -1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = s
	eX = *(*float64)(unsafe.Add(a, uint32(s)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = eX
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = A
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cf
	fG = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fG
	fH = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cf
	R = b + 680
	L = b + 664
	dF = m.G0
	y = dF - 32
	m.G0 = y
	cg = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if cg != 1 {
		goto ay
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(L)+8))
	eY = *(*float64)(unsafe.Add(a, uint32(R)))
	eZ = *(*float64)(unsafe.Add(a, uint32(L)))
	U = base.B2i32(fJ == 1) & base.F64_eq(eY, eZ)
k:
	m.G0 = y + 32
	if U == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = s
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2464)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ch
	e2 = *(*float64)(unsafe.Add(a, uint32(s)+2456))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ch
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fO
	Fn2530(m, b+648)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto f
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a4 = base.I32_wrap_i64(cg)
	if a4&-129 != 67 {
		goto aA
	}
	if a3&-129 == 67 {
		fK = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = fK
		fL = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = fL
		fM = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(y))) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = fN
		dG = Fn2625(m, y+16, y)
		a = m.M
		U = dG
		goto k
	}
aA:
	if a4 != a3 {
		U = 0
		goto k
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(R)))
	e1 = *(*float64)(unsafe.Add(a, uint32(L)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(e0) == base.I32_trunc_sat_f64_u(e1))
	goto k
az:
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = A
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fQ
	Fn2530(m, b+632)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto f
d:
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cj
	e5 = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = e5
	if cj != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	Fn2532(m, 42, 67560)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto f
ac:
	a6 = base.I32_wrap_i64(aM)
	a7 = base.I32_wrap_i64(aL)
	if a7&-129 != 67 {
		goto aC
	}
	if a6&-129 == 67 {
		goto aD
	}
aC:
	if a7 == a6 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = 4607182418800017408
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f5
	a8 = Fn2625(m, b+552, b+536)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	if a8 != 0 {
		goto aF
	}
	bX = float64(1)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = bX
	if a8 != 0 {
		D = f
		goto g
	}
	goto d
aE:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	dN = base.B2i32(base.I32_trunc_sat_f64_u(T) != base.I32_trunc_sat_f64_u(ad))
	if base.I32_trunc_sat_f64_u(T) != base.I32_trunc_sat_f64_u(ad) {
		goto aH
	}
	bW = float64(0)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = bW
	if base.I32_trunc_sat_f64_u(T) != base.I32_trunc_sat_f64_u(ad) {
		goto d
	}
	D = f
	goto g
aH:
	bW = float64(1)
	goto aI
aF:
	bX = float64(0)
	goto aG
aB:
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ck
	cl = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ck
	Fn1170(m, b+1456, b+520, b+504, -1554927784)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if f8 != 1 {
		goto aJ
	}
	a9 = b + 1456
aK:
	O = *(*float64)(unsafe.Add(a, uint32(a9)))
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto aL
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
	n = f
aM:
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(ba | 2048)
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	Fn1562(m, b+1152, b+472, 32800, b+456, 1278656, 1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	bb = b + 1104
	dS = 2
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[3]))))
	at = bc * 12
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	dT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[5])))
	if uint32(dT) <= uint32(V) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4]))) = V + bd
	dU = *(*int32)(unsafe.Add(a, _consts[6]))
	dV = 7
	*(*uint8)(unsafe.Add(a, uint32(dU+int32(uint32(V)>>4)))) = uint8(dV)
	W = V
aO:
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_convert_i32_u(W)
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	X = dY + W
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(dS)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(dX)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 65536
	be = W + 16
	bf = 2147483647
	if uint32(be) < uint32(bf) {
		goto aP
	}
	bg = bf
aQ:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bg
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gf
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	Y = e + base.I32_trunc_sat_f64_u(e6)
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(dZ)
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = 0
	d0 = 1
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(d0)
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	if bh != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	d1 = 0
	d2 = m.G0
	z = d2 - 32
	m.G0 = z
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[74])))
	au = Fn2603(m, S, S)
	a = m.M
	bi = S << 3
	if bi == d1 {
		goto aS
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	d4 = *(*int32)(unsafe.Add(a, uint32(av+au)+4))
	base.MemoryCopy(m, av+d4, av+101200, bi)
aS:
	if S < 1 {
		goto aT
	}
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = 101200
	ax = d5
	ay = d6
aU:
	cn = *(*int64)(unsafe.Add(a, uint32(ay+aw)))
	if cn&-8796093022208 != -1618481116086272 {
		bj = ay
		goto aV
	}
	d7 = Fn2612(m, base.I32_wrap_i64(cn))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = base.F64_convert_i32_u(d7)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = co
	gg = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = gg
	Fn2609(m, au, ax, z)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = d8
aV:
	bk = ax + 1
	if S != bk {
		aw = aw + 8
		ax = bk
		ay = bj
		goto aU
	}
aT:
	m.G0 = z + 32
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(au)
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	Fn1487(m, b+1072, b+440, 1066040, b+424)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
aW:
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3168)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cq
	e7 = *(*float64)(unsafe.Add(a, uint32(d)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = e7
	if cq != 6 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gl
	Fn1538(m, b+1056, b+312)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(cr+-1) {
		goto aY
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	bm = 72
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[3]))))
	az = bl * 12
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	ef = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
	if uint32(ef) <= uint32(Z) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4]))) = Z + bn
	eg = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eg+int32(uint32(Z)>>4)))) = uint8(bm)
	N = Z
a0:
	aa = e + N
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gK
	bo = b + 184
	t = *(*float64)(unsafe.Add(a, uint32(bo)))
	cw = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	cx = cw + -1
	if 3 < uint64(cx) {
		goto l
	}
	switch base.I32_wrap_i64(cx) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto a1
	}
	cy = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cy) {
		goto a2
	}
	cz = cy
a3:
	af = cz
y:
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = el + N
	*(*int32)(unsafe.Add(a, uint32(bs))) = 1
	if af == 0 {
		goto a4
	}
	cB = af
a5:
	*(*int64)(unsafe.Add(a, uint32(bs+ek)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gM
	bt = b + 168
	u = *(*float64)(unsafe.Add(a, uint32(bt)))
	cC = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	cD = cC + -1
	if 3 < uint64(cD) {
		goto m
	}
	switch base.I32_wrap_i64(cD) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a6
	}
	cE = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(cE) {
		goto a7
	}
	cF = cE
a8:
	ag = cF
z:
	eo = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = eo + N
	*(*int32)(unsafe.Add(a, uint32(bx))) = 2
	if ag == 0 {
		goto a9
	}
	cH = ag
ba:
	*(*int64)(unsafe.Add(a, uint32(bx+8)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(aa))) = 2
	cI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cI
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cJ
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(N)
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cI
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	Fn1169(m, b+1408, b+152, b+136, b+120)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
bb:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gR
bc:
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cL
	cM = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cM
	cN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cN
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	Fn654(m, b+944, l1, b+104, b+88, b+72, b+56)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	D = n
	goto g
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ga
	Fn1032(m, b+1120, b+488)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	a9 = b + 1120
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		as = 0
		goto bd
	}
	bY = float64(4.294967296e+09)
	aK = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), bY)), O)
	if base.F64_lt(aK, float64(0)) != 0 {
		goto be
	}
	bZ = aK
bf:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bZ))
bd:
	ba = as
	n = as
	goto aM
be:
	bZ = base.F64_add(aK, bY)
	goto bf
aN:
	dW = Fn2534(m, bd, 7)
	a = m.M
	W = dW
	goto aO
aP:
	bg = be
	goto aQ
aR:
	*(*uint16)(unsafe.Add(a, uint32(Y)+6)) = uint16(bh)
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gA
	Fn2643(m, b+1376, b+408, 69336, 1476800)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cu
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cu
	gH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gI
	Fn2470(m, b+1424, b+392, b+376, b+360, b+344, b+328)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto bc
w:
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gq
	Fn2643(m, b+1392, b+280, 69336, 1278800)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cs
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cs
	gx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gy
	Fn2470(m, b+1408, b+264, b+248, b+232, b+216, b+200)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto bb
aY:
	if cr == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3668)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3676)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3684)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = h
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gn
	ea = Fn2518(m, b+296)
	a = m.M
	if ea == 0 {
		goto x
	}
	goto w
aZ:
	eh = Fn2534(m, bn, bm)
	a = m.M
	N = eh
	goto a0
l:
	af = cw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto y
a1:
	if base.F64_ge(t, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto l
	}
bg:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	br = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
bh:
	af = base.I64_extend_i32_u(br) | -2212217395085312
	goto y
a2:
	cz = 9221120237041090560
	goto a3
A:
	ei = 0
	bp = Fn2512(m, ei, 4)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = bp + ej
	cA = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(t, float64(0))
	if uint64(cA) < 4294967296 {
		goto bi
	}
	bq = 2
bj:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bq
	br = bp
	goto bh
bi:
	bq = 1
	goto bj
a4:
	cB = -2243003720663040
	goto a5
m:
	ag = cC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto z
a6:
	if base.F64_ge(u, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto m
	}
bk:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	bw = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
bl:
	ag = base.I64_extend_i32_u(bw) | -2212217395085312
	goto z
a7:
	cF = 9221120237041090560
	goto a8
B:
	em = 0
	bu = Fn2512(m, em, 4)
	a = m.M
	en = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = bu + en
	cG = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(u, float64(0))
	if uint64(cG) < 4294967296 {
		goto bm
	}
	bv = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bv
	bw = bu
	goto bl
bm:
	bv = 1
	goto bn
a9:
	cH = -2243003720663040
	goto ba
ad:
	ev = Fn2534(m, bz, 72)
	a = m.M
	E = ev
	goto ae
h:
	ah = cP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto t
af:
	if base.F64_ge(v, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto h
	}
bo:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	bE = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
bp:
	ah = base.I64_extend_i32_u(bE) | -2212217395085312
	goto t
ag:
	cS = 9221120237041090560
	goto ah
C:
	ex = 0
	bC = Fn2512(m, ex, 4)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = bC + ey
	cT = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(v, float64(0))
	if uint64(cT) < 4294967296 {
		goto bq
	}
	bD = 2
br:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bD
	bE = bC
	goto bp
bq:
	bD = 1
	goto br
ai:
	cU = -2243003720663040
	goto aj
i:
	ai = cV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto u
ak:
	if base.F64_ge(w, float64(0)) == 0 {
		goto bs
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto i
	}
bs:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
bt:
	ai = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto u
al:
	cY = 9221120237041090560
	goto am
D:
	eB = 0
	bH = Fn2512(m, eB, 4)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = bH + eC
	cZ = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(w, float64(0))
	if uint64(cZ) < 4294967296 {
		goto bu
	}
	bI = 2
bv:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bI
	bJ = bH
	goto bt
bu:
	bI = 1
	goto bv
an:
	c0 = -2243003720663040
	goto ao
j:
	aj = c1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto v
ap:
	if base.F64_ge(x, float64(0)) == 0 {
		goto bw
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto j
	}
bw:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	bO = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
bx:
	aj = base.I64_extend_i32_u(bO) | -2212217395085312
	goto v
aq:
	c4 = 9221120237041090560
	goto ar
E:
	eE = 0
	bM = Fn2512(m, eE, 4)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = bM + eF
	c5 = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(x, float64(0))
	if uint64(c5) < 4294967296 {
		goto by
	}
	bN = 2
bz:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bN
	bO = bM
	goto bx
by:
	bN = 1
	goto bz
as:
	c6 = -2243003720663040
	goto at
aa:
	bQ = int32(g2)
	m.G0 = b
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = b + 940
	bT = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bT == 0 {
		goto F
	}
	if bS == 0 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eI == bS {
		goto bA
	}
	aH = 0
bB:
	if aH != 0 {
		e8 = *(*float64)(unsafe.Add(a, uint32(b)+3688))
		eJ = *(*int32)(unsafe.Add(a, uint32(b)+3684))
		eK = *(*int32)(unsafe.Add(a, uint32(b)+3680))
		eL = *(*int32)(unsafe.Add(a, uint32(b)+3676))
		eM = *(*int32)(unsafe.Add(a, uint32(b)+3672))
		eN = *(*int32)(unsafe.Add(a, uint32(b)+3668))
		aN = aH
		P = eM
		f = eN
		ak = eL
		al = eK
		am = eJ
		aI = e8
		aO = bR
		goto G
	}
	Fn21(m, aG, bR)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	aH = bT
	goto bB
}
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b2, b, b3, b4, b5, f, ad, ae, N, z, b6, b7, b8, b9, w, ca int32
	var af, A, ag, e, B, n, cb, cc, cd, ce, cf, cg, ch, ci, ah, o int32
	var ai, O, cj, ck, cl, aj, cm, cn, co, ak, p, al, P, cp, cq, cr int32
	var am, cs, ct, cu, cv, cw, an, ao, Q, C, cx, cy, cz, x, D, ap int32
	var cA, aq, cB, R, ar, as, cC, cD, at, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, S, au, cR, cS, av, cT, T, aw, ax, cU int32
	var cV, cW, cX, cY, cZ, c0, ay, az, U, E, c1, c2, c3, y, F, aA int32
	var c4, aB, c5, V, aC, aD, c6, c7, aE, c8, c9, da, aF, db, aG, aH int32
	var q, dc, dd, de, aI, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, aJ, aK, dy, G, dz, dA, dB, dC int32
	var dD, dE, aL, aM, dF, H, aN, aO, dG, I, dH, aP, dI, aQ, dJ, aR int32
	var r, dK, dL, dM, aS, dN, dO, dP, dQ, dR, dS, dT, dU, W, dV int32
	var c, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, aT, aU, d6, d7, s int64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int64
	var t, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, aV, aW, eG, aX, eH, eI, eJ, eK, eL, eM, eN, aY, aZ int64
	var a0, a1, a2, J, a3, a4, eO, eP, eQ, eR, eS, a5, a6, eT, a7, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var a8, a9, ba, bb, bc, X, fb, fc, bd, be, bf, bg, bh, K, bi, l int64
	var bj, fd, fe, ff, fg, u, fh, fi, fj, fk, fl, fm, bk, bl, fn, bm int64
	var fo, fp, fq, fr, fs, bn, bo, ft, fu, bp, bq, fv, fw, fx, fy, br int64
	var bs, L, bt, bu, fz, fA, bv, bw, fB, fC, fD, fE, bx, by, bz, fF int64
	var bA, bB, fG, fH, bC, bD, fI, fJ, fK, fL, bE, bF, fM, fN, fO, fP int64
	var Y, fQ, fR, fS, bG, v, fT, fU, fV, fW, fX, fY, bH, bI, fZ, bJ int64
	var f0, f1, f2, f3, f4, f5, f6, bK, f7, f8, f9, ga, bL, bM int64
	var Z, d, gb, gc, gd, ge, gf, gg, g, gh, aa, gi, h, i, j, gj float64
	var gk, ab, bN, gl, gm, bO, bP, gn, gp, bQ, bR, ac, bS, bT, bU, bV float64
	var bW, bX, k, bY, bZ, b0, b1, gq float64
	_, _, _, _, _, _, _, _ = cb, cc, cK, cU, cY, dm, dn, dp
	b2 = m.G0
	b = b2 - 5568
	m.G0 = b
	if 33030144 <= uint32(b+1472) {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b3-(b+1472)) < 131073 {
		goto u
	}
	Fn935(m, b+1472)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
u:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	b5 = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[3]))))
	N = ad * 12
	z = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	if uint32(b6) <= uint32(z) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4]))) = z + ae
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	b8 = 72
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(z)>>4)))) = uint8(b8)
	w = z
aa:
	ca = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	A = af + w
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	ag = w + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(A))) = b5
	base.MemoryFill(m, af+ag, int32(0), int32(32))
	e = f + w
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 72
	Z = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = Z
	B = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cb = base.B2i32(n != 72)
	cc = base.B2i32(n&-129 != 67)
	d = float64(0)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = d
	if n != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	gb = *(*float64)(unsafe.Add(a, uint32(l4)))
	cd = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(gb))))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(cd)
ac:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if dY != 1 {
		goto w
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if dZ != 1 {
		goto w
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if base.F64_lt(gc, gd) != 0 {
		goto x
	}
ad:
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e6
	Fn941(m, b+3520, b+944)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(l3))) = e8
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(cJ) < 29 {
		goto ae
	}
	gh = *(*float64)(unsafe.Add(a, _consts[76]))
	cK = base.B2i32(33030144 <= uint32(b+3520))
	if 33030144 <= uint32(b+3520) {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cL-(b+3520)) < 131073 {
		goto y
	}
	Fn935(m, b+3520)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
y:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(gh), int32(0))
	a = m.M
	if 33030144 <= uint32(b+3520) {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cN-(b+3520)) < 131073 {
		goto z
	}
	Fn935(m, b+3520)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
z:
	aa = *(*float64)(unsafe.Add(a, _consts[77]))
	gi = *(*float64)(unsafe.Add(a, _consts[78]))
	if 33030144 <= uint32(b+3520) {
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cP-(b+3520)) < 131073 {
		goto A
	}
	Fn935(m, b+3520)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
A:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fa
	S = base.I32_trunc_sat_f64_u(aa)
	au = b + 720
	cR = base.I32_trunc_sat_f64_u(gi)
	Fn2659(m, S)
	a = m.M
	h = *(*float64)(unsafe.Add(a, uint32(au)))
	a8 = *(*int64)(unsafe.Add(a, uint32(au)+8))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto b
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto af
	}
	ba = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ba) {
		goto ag
	}
	bb = ba
ah:
	X = bb
B:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(cV+S<<3))) = X
	cW = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(cW+S))) = uint8(cR)
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if cX != 0 {
		goto ai
	}
	bN = float64(0)
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = bN
	dm = 0
	fv = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fv
	dn = 8
	fw = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fw
	fx = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fx
	fy = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fy
	Fn1711(m, b+1440, b+528, b+512)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	dp = base.B2i32(33030144 <= uint32(b+3520))
	if 33030144 <= uint32(b+3520) {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dq-(b+3520)) < 131073 {
		goto C
	}
	Fn935(m, b+3520)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
C:
	*(*float64)(unsafe.Add(a, _consts[77])) = gl
	*(*int64)(unsafe.Add(a, _consts[85])) = 6
	br = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = br
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bs
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	Fn937(m, b+3520, b+496, b+480)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gm = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+3520) {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dt-(b+3520)) < 131073 {
		goto D
	}
	Fn935(m, b+3520)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
D:
	*(*float64)(unsafe.Add(a, _consts[86])) = gm
	*(*int64)(unsafe.Add(a, _consts[87])) = 6
	bt = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bt
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fA
	Fn942(m, b+3520, b+464, b+448)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if 33030144 <= uint32(b+3520) {
		goto E
	}
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dw-(b+3520)) < 131073 {
		goto E
	}
	Fn935(m, b+3520)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
E:
	*(*float64)(unsafe.Add(a, _consts[88])) = aa
	*(*int64)(unsafe.Add(a, _consts[89])) = 6
	bv = *(*int64)(unsafe.Add(a, _consts[90]))
	bO = *(*float64)(unsafe.Add(a, _consts[91]))
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw != 1 {
		goto ak
	}
	G = base.B2i32(bv == 1) & base.F64_eq(bP, bO)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_s(G)
	bx = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bx
	by = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = by
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bx
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fF
	Fn937(m, b+3520, b+400, b+384)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gn = *(*float64)(unsafe.Add(a, _consts[92]))
	if 33030144 <= uint32(b+3520) {
		goto F
	}
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dA-(b+3520)) < 131073 {
		goto F
	}
	Fn935(m, b+3520)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
F:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(gn), int32(6))
	a = m.M
	W = b + 1056
al:
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = bL
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bM
	Fn943(m, l0, b+368)
	a = m.M
	dV = m.ExcPending
	if dV == 0 {
		m.G0 = b + 5568
		return
	}
a:
	return
Z:
	b9 = Fn2534(m, ae, 72)
	a = m.M
	w = b9
	goto aa
ab:
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dX
	Fn1721(m, b+1424, b+992)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ac
x:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d5
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	ch = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ge))+12))
	if ch == 0 {
		goto am
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	Fn2643(m, b+1360, b+352, 64064, 1051200)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = d
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d7
	if n != 72 {
		goto an
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto G
	}
	o = base.I32_trunc_sat_f64_u(d)
ao:
	if 2147483646 < uint32(o) {
		goto H
	}
	if base.F64_ne(d, base.F64_convert_i32_u(o)) != 0 {
		goto H
	}
	gf = *(*float64)(unsafe.Add(a, uint32(l4)))
	ai = base.I32_trunc_sat_f64_u(gf)
	O = f + ai
	cj = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cj) <= uint32(o) {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(ck) <= uint32(o) {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = *(*int64)(unsafe.Add(a, uint32(f+cl+o<<3)))
	if s == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(s) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = s
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a6
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eT
	if base.I32_wrap_i64(a6) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(ai)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eU
	Fn1614(m, b+1296, b+240, o)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
aq:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eW
f:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eY
	Fn941(m, b+1296, b+224)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e4
	Fn1713(m, b+1392, b+208, b+192, b+176)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto v
w:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d3
	cf = Fn2637(m, b+976, b+960)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != -1 {
		goto ad
	}
	goto x
d:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a5
	goto e
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = d
	if n != 72 {
		goto ar
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto I
	}
	p = base.I32_trunc_sat_f64_u(d)
as:
	if 2147483646 < uint32(p) {
		goto J
	}
	if base.F64_ne(d, base.F64_convert_i32_u(p)) != 0 {
		goto J
	}
	gg = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = base.I32_trunc_sat_f64_u(gg)
	P = f + al
	cp = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(cp) <= uint32(p) {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(cq) <= uint32(p) {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(P)+4))
	t = *(*int64)(unsafe.Add(a, uint32(f+cr+p<<3)))
	if t == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(t) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = t
h:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aW
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eG
	if base.I32_wrap_i64(aW) != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(al)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	Fn1614(m, b+1344, b+64, p)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
au:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eJ
i:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eL
	Fn941(m, b+1344, b+48)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	an = 72
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	Q = B * 12
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	cx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(cx) <= uint32(C) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = C + ao
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(C)>>4)))) = uint8(an)
	x = C
aw:
	D = f + x
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eN
	ap = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(ap)))
	aY = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	aZ = aY + -1
	if 3 < uint64(aZ) {
		goto j
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ax
	}
	a0 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a0) {
		goto ay
	}
	a1 = a0
az:
	J = a1
K:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	at = cD + x
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	if J == 0 {
		goto aA
	}
	a3 = J
aB:
	*(*int64)(unsafe.Add(a, uint32(at+cC)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(x)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	Fn1167(m, b+3520, b+16, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eS
	d = base.F64_add(d, float64(1))
	goto v
an:
	if n&-129 != 67 {
		goto aC
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ef
	Fn1117(m, b+3520, b+304, b+288)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eh
	goto f
G:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aD
	}
	ah = 0
aE:
	o = ah
	goto ao
aD:
	ah = -1
	goto aE
H:
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eb
	Fn1714(m, b+1312, b+272, b+256)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto f
ap:
	if s&4398046511104 != 0 {
		aj = b + 3520
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto e
aC:
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = el
	Fn1714(m, b+3520, b+336, b+320)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = en
	goto f
g:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aV
	goto h
ar:
	if n&-129 != 67 {
		goto aF
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ex
	Fn1117(m, b+3520, b+128, b+112)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ez
	goto i
I:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aG
	}
	ak = 0
aH:
	p = ak
	goto as
aG:
	ak = -1
	goto aH
J:
	eo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = er
	Fn1714(m, b+3520, b+96, b+80)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = et
	goto i
at:
	if t&4398046511104 != 0 {
		am = b + 3520
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto h
aF:
	eA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eD
	Fn1714(m, b+3520, b+160, b+144)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eF
	goto i
av:
	cz = Fn2534(m, ao, an)
	a = m.M
	x = cz
	goto aw
j:
	J = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto K
ax:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aI
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
aI:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	as = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aJ:
	J = base.I64_extend_i32_u(as) | -2212217395085312
	goto K
ay:
	a1 = 9221120237041090560
	goto az
L:
	cA = 0
	aq = Fn2512(m, cA, 4)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	R = aq + cB
	a2 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(g, float64(0))
	if uint64(a2) < 4294967296 {
		goto aK
	}
	ar = 2
aL:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ar
	as = aq
	goto aJ
aK:
	ar = 1
	goto aL
aA:
	a3 = -2243003720663040
	goto aB
ae:
	gp = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+3520) {
		goto M
	}
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dC-(b+3520)) < 131073 {
		goto M
	}
	Fn935(m, b+3520)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
M:
	*(*float64)(unsafe.Add(a, _consts[77])) = gp
	*(*int64)(unsafe.Add(a, _consts[85])) = 6
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bA
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bB
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fH
	Fn942(m, b+3520, b+928, b+912)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, _consts[93]))
	bQ = *(*float64)(unsafe.Add(a, _consts[94]))
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD != 1 {
		goto aM
	}
	H = base.B2i32(bC == 1) & base.F64_eq(bR, bQ)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	ac = base.F64_convert_i32_s(H)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ac
	bS = float64(0)
	if base.F64_gt(ac, bS)|base.F64_lt(ac, bS) != 0 {
		goto aN
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, _consts[95]))
	bU = *(*float64)(unsafe.Add(a, _consts[96]))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bF != 1 {
		goto aO
	}
	I = base.B2i32(bE == 1) & base.F64_eq(bT, bU)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_s(I)
aN:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Y
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fQ
	if 1 < uint64(Y+-1) {
		goto aP
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto N
	}
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if dJ == 0 {
		goto aQ
	}
	k = float64(0)
aR:
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_add(k, float64(2))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto O
	}
	r = base.I32_trunc_sat_f64_u(k)
aS:
	if 2147483646 < uint32(r) {
		goto P
	}
	if base.F64_ne(k, base.F64_convert_i32_u(r)) != 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dK) <= uint32(r) {
		goto n
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dL) <= uint32(r) {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int64)(unsafe.Add(a, uint32(f+dM+r<<3)))
	if v == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(v) {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = v
o:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bI
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fZ
	if base.I32_wrap_i64(bI) != 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = Z
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bJ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f0
	Fn1614(m, b+1376, b+784, r)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
aU:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f2
aV:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f6
	Fn942(m, b+3520, b+768, b+752)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bY = base.F64_add(k, float64(1))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(bY, base.F64_convert_i32_u(dQ)) != 0 {
		k = bY
		goto aR
	}
aQ:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(bK+-1) {
		goto aW
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto p
	}
q:
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = base.F64_add(base.F64_convert_i32_u(dS), float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = b1
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if 33030144 <= uint32(b+3520) {
		goto Q
	}
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dT-(b+3520)) < 131073 {
		goto Q
	}
	Fn935(m, b+3520)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
Q:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(gq), base.I32_trunc_sat_f64_u(b1))
	a = m.M
	W = b + 1008
	goto al
b:
	X = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto B
af:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
aX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	ax = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aY:
	X = base.I64_extend_i32_u(ax) | -2212217395085312
	goto B
ag:
	bb = 9221120237041090560
	goto ah
R:
	cS = 0
	av = Fn2512(m, cS, 4)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	T = av + cT
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(T))) = base.F64_lt(h, float64(0))
	if uint64(bc) < 4294967296 {
		goto aZ
	}
	aw = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aw
	ax = av
	goto aY
aZ:
	aw = 1
	goto a0
ai:
	cY = base.B2i32(33030144 <= uint32(b+3520))
	i = float64(0)
a1:
	if 33030144 <= uint32(b+3520) {
		goto S
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cZ-(b+3520)) < 131073 {
		goto S
	}
	Fn935(m, b+3520)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
S:
	*(*float64)(unsafe.Add(a, _consts[77])) = aa
	*(*int64)(unsafe.Add(a, _consts[85])) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = i
	ay = 72
	az = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	U = B * 12
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	if uint32(c1) <= uint32(E) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4]))) = E + az
	c2 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(c2+int32(uint32(E)>>4)))) = uint8(ay)
	y = E
a3:
	F = f + y
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fc
	aA = b + 704
	j = *(*float64)(unsafe.Add(a, uint32(aA)))
	bd = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	be = bd + -1
	if 3 < uint64(be) {
		goto r
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto a4
	}
	bf = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bf) {
		goto a5
	}
	bg = bf
a6:
	K = bg
T:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = c7 + y
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	if K == 0 {
		goto a7
	}
	bi = K
a8:
	*(*int64)(unsafe.Add(a, uint32(aE+c6)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ff
	Fn1097(m, b+1408, b+688, b+672, b+656, b+640)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1416)))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if 33030144 <= uint32(b+3520) {
		goto U
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c9-(b+3520)) < 131073 {
		goto U
	}
	Fn935(m, b+3520)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
U:
	aF = f + base.I32_trunc_sat_f64_u(gj)
	db = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, _consts[97])) = db
	if fg == 195 {
		goto a9
	}
	aG = 5
ba:
	*(*int32)(unsafe.Add(a, _consts[98])) = aG
	*(*float64)(unsafe.Add(a, _consts[99])) = base.F64_convert_i32_u(aF + 4)
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = i
	if base.F64_gt(i, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto V
	}
	q = base.I32_trunc_sat_f64_u(i)
bb:
	if 2147483646 < uint32(q) {
		goto W
	}
	if base.F64_ne(i, base.F64_convert_i32_u(q)) != 0 {
		goto W
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dc) <= uint32(q) {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dd) <= uint32(q) {
		goto s
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int64)(unsafe.Add(a, uint32(f+de+q<<3)))
	if u == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(u) {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = u
t:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bl
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fn
	if base.I32_wrap_i64(bl) != 0 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = Z
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bm
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fo
	Fn1614(m, b+3520, b+592, q)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fq
bd:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fs
be:
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bn
	bo = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bn
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fu
	Fn942(m, b+3520, b+576, b+560)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gk = *(*float64)(unsafe.Add(a, _consts[100]))
	if 33030144 <= uint32(b+3520) {
		goto X
	}
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(di-(b+3520)) < 131073 {
		goto X
	}
	Fn935(m, b+3520)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
X:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(gk), int32(3))
	a = m.M
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bp
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	Fn943(m, b+3520, b+544)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ab = base.F64_add(i, float64(1))
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(ab, base.F64_convert_i32_u(dl)) != 0 {
		i = ab
		goto a1
	}
	bN = ab
	goto aj
a2:
	c3 = Fn2534(m, az, ay)
	a = m.M
	y = c3
	goto a3
r:
	K = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto T
a4:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto r
	}
bf:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	aD = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bg:
	K = base.I64_extend_i32_u(aD) | -2212217395085312
	goto T
a5:
	bg = 9221120237041090560
	goto a6
Y:
	c4 = 0
	aB = Fn2512(m, c4, 4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	V = aB + c5
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(j, float64(0))
	if uint64(bh) < 4294967296 {
		goto bh
	}
	aC = 2
bi:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aC
	aD = aB
	goto bg
bh:
	aC = 1
	goto bi
a7:
	bi = -2243003720663040
	goto a8
a9:
	aG = 4
	goto ba
V:
	if base.F64_gt(i, float64(0)) != 0 {
		goto bj
	}
	aH = 0
bk:
	q = aH
	goto bb
bj:
	aH = -1
	goto bk
s:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bk
	goto t
W:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fk
	Fn1152(m, b+3520, b+624, b+608)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fm
	goto be
bc:
	if u&4398046511104 != 0 {
		aI = b + 3520
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto t
ak:
	aJ = base.I32_wrap_i64(bv)
	aK = base.I32_wrap_i64(bw)
	if aK&-129 != 67 {
		goto bl
	}
	if aJ&-129 == 67 {
		fB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = fC
		fD = *(*int64)(unsafe.Add(a, _consts[91]))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = fD
		fE = *(*int64)(unsafe.Add(a, _consts[90]))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = fE
		dy = Fn2625(m, b+432, b+416)
		a = m.M
		G = dy
		goto c
	}
bl:
	if aK != aJ {
		G = 0
		goto c
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(bP) == base.I32_trunc_sat_f64_u(bO))
	goto c
aM:
	aL = base.I32_wrap_i64(bC)
	aM = base.I32_wrap_i64(bD)
	if aM&-129 != 67 {
		goto bm
	}
	if aL&-129 == 67 {
		fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = fI
		fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = fJ
		fK = *(*int64)(unsafe.Add(a, _consts[94]))
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = fK
		fL = *(*int64)(unsafe.Add(a, _consts[93]))
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = fL
		dF = Fn2625(m, b+896, b+880)
		a = m.M
		H = dF
		goto k
	}
bm:
	if aM != aL {
		H = 0
		goto k
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(bR) == base.I32_trunc_sat_f64_u(bQ))
	goto k
aO:
	aN = base.I32_wrap_i64(bE)
	aO = base.I32_wrap_i64(bF)
	if aO&-129 != 67 {
		goto bn
	}
	if aN&-129 == 67 {
		fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+872)) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+864)) = fN
		fO = *(*int64)(unsafe.Add(a, _consts[96]))
		*(*int64)(unsafe.Add(a, uint32(b)+848)) = fO
		fP = *(*int64)(unsafe.Add(a, _consts[95]))
		*(*int64)(unsafe.Add(a, uint32(b)+856)) = fP
		dG = Fn2625(m, b+864, b+848)
		a = m.M
		I = dG
		goto l
	}
bn:
	if aO != aN {
		I = 0
		goto l
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(bT) == base.I32_trunc_sat_f64_u(bU))
	goto l
N:
	bX = *(*float64)(unsafe.Add(a, _consts[99]))
	if base.F64_ne(bX, float64(0)) != 0 {
		goto bo
	}
	aP = -1
bp:
	dI = *(*int32)(unsafe.Add(a, _consts[98]))
	if dI == 6 {
		goto bq
	}
	aQ = -1
br:
	*(*int32)(unsafe.Add(a, _consts[101])) = aQ
	goto m
aP:
	if Y == 0 {
		goto m
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fS
	dH = Fn2518(m, b+832)
	a = m.M
	if dH == 0 {
		goto m
	}
	goto N
bo:
	aP = base.I32_trunc_sat_f64_s(bX)
	goto bp
bq:
	aQ = aP
	goto br
O:
	if base.F64_gt(k, float64(0)) != 0 {
		goto bs
	}
	aR = 0
bt:
	r = aR
	goto aS
bs:
	aR = -1
	goto bt
n:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bH
	goto o
P:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fW
	Fn1152(m, b+3520, b+816, b+800)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fY
	goto aV
aT:
	if v&4398046511104 != 0 {
		aS = b + 3520
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[101])) = -1
	goto q
aW:
	if bK == 0 {
		goto q
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f8
	dR = Fn2518(m, b+736)
	a = m.M
	if dR == 0 {
		goto q
	}
	goto p
	goto p
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, R, f, bm, bn, bo, bp, bq, br, h, ah, r, ai, bs, bt, i int64
	var aj, S, T, bu, bv, ak, bw, bx, al, am, by, bz, an, ao, bA, bB int64
	var ap, aq, ar, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var as, z, b5, b6, b7, j, at, b8, b9, ca, cb, cc, au, cd, ce, av int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, k, aw, A, U int64
	var cH, cI, l, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, ax, c3, c4, c5, c6, c7, c8, ay, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, az int64
	var dF, dG, dH, dI, s, aA, dJ, dK, dL, dM, dN, aB, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, b, V, eh, d, B, aC, aD, t, ei, ej, aE, C, u, ek, D int32
	var aF, E, aG, W, el, em, aH, en, eo, ep, eq, er, es, aI, et, aJ int32
	var F, eu, ev, ew, aK, aL, ex, n, aM, e, ey, ez, eA, eB, aN, o int32
	var eC, eD, eE, aO, eF, eG, aP, eH, aQ, G, eI, eJ, eK, aR, X, eL int32
	var H, aS, Y, I, aT, Z, eM, eN, aU, aV, p, eO, eP, eQ, aW, eR int32
	var eS, eT, eU, eV, aX, eW, aY, J, eX, eY, eZ, aZ, a0, e0, e1, e2 int32
	var e3, g, e4, e5, e6, aa, K, L, ab, ac, N, q, O, a1, e7, a2 int32
	var e8, e9, fa, ad, fb, a3, a4, a5, ae, a6, af, fc, a7, fd, fe, ff int32
	var fg, fh, a8, a9, ba, fi, bb, bc, fj, bd, P, fk, fl, fm, be, bf int32
	var bg, bh, fn, fo int32
	var fp, fq, fr, fs, ft, bi, bj, fu, v, bk, Q, fv, w, fw, x, fx float64
	var y, fy, ag, bl, fz, fA float64
	c = 0
	eg = m.G0
	b = eg - 1408
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == c {
		goto v
	}
	fp = *(*float64)(unsafe.Add(a, uint32(l2)))
	if R != 7 {
		goto P
	}
	fq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fq) == 0 {
		goto v
	}
P:
	V = base.I32_wrap_i64(R)
	if uint32(V+-1) < 2 {
		goto w
	}
	if V == 195 {
		goto w
	}
	if V != 67 {
		goto Q
	}
w:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bn
	Fn1396(m, b+1168, b+1088, b+1072, b+1056)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
R:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l1))) = br
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	B = d + base.I32_trunc_sat_f64_u(fp)
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if aC < 1 {
		goto x
	}
	aD = aC
	t = 0
S:
	if uint32(aD) <= uint32(t) {
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(ei) <= uint32(t) {
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+ej+t<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = r
	if r == 0 {
		goto b
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	C = base.I32_trunc_sat_f64_u(fr)
	if r != 7 {
		goto U
	}
	if C == 0 {
		goto b
	}
U:
	u = base.I32_wrap_i64(r)
	switch u + -33 {
	case 0:
		goto V
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto i
	case 3, 34:
		goto y
	case 39:
		goto W
	default:
	}
	if u != 195 {
		goto i
	}
y:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	Fn1177(m, b+1328, b+288, 7)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	H = d + base.I32_trunc_sat_f64_u(fw)
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if aS < 1 {
		goto b
	}
	Y = d + C
	I = 0
	aT = aS
	Z = d
X:
	if uint32(aT) <= uint32(I) {
		goto j
	}
	eM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(eM) <= uint32(I) {
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(Z+eN)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k
k:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = A
	U = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = A
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cI
	if base.I32_wrap_i64(A) != 1 {
		goto Z
	}
	switch u + -67 {
	case 0:
		goto z
	case 1, 2, 3, 4:
		goto aa
	case 5:
		goto ab
	default:
	}
	if u == 195 {
		goto z
	}
aa:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cQ
	Fn1152(m, b+1392, b+176, b+160)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cS
l:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c8
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1272)))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if eV != 1 {
		goto ac
	}
	aX = base.I32_wrap_i64(ay)
	if aX == 72 {
		goto ad
	}
	if aX != 0 {
		goto ae
	}
	Fn2532(m, 42, 42792)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2532(m, 42, 5200)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bp
	goto R
a:
	return
af:
	Fn2532(m, 42, 42792)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ef
	m.G0 = b + 1408
	return
g:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ah
	goto h
T:
	if h&4398046511104 != 0 {
		aE = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
b:
	bg = t + 1
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if bg < bh {
		aD = bh
		t = bg
		goto S
	}
	goto x
A:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dA
	Fn1160(m, b+1344, b+512)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if e3 != 7 {
		goto b
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	g = d + base.I32_trunc_sat_f64_u(fy)
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if e4 != 0 {
		goto ag
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = e5
ah:
	if aa < 1 {
		goto b
	}
	K = 0
	L = K
	ab = 8
	ac = K
	N = K
	q = K
ai:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if O != 0 {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(N+a1)+16))))
	if e7&4 == 0 {
		goto m
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dC
	a2 = d + a1 + q*20
	a3 = a2
	a4 = a2 + 18
ak:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ag = base.F64_convert_i32_s(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = base.I64_extend_i32_u(a5) & 255
	if O != 0 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = d + (N + a6)
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if fc&1 == 0 {
		goto am
	}
	a8 = a6
	a9 = q*20 + 8
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 6
	ba = *(*int32)(unsafe.Add(a, uint32(d+a9+a8)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(ba)
	if ba != 0 {
		goto ao
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = az
d:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dN
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1336)))
	if a5&255 != 1 {
		goto ap
	}
	bc = base.I32_wrap_i64(aB)
	if bc == 72 {
		goto aq
	}
	if bc != 0 {
		goto ar
	}
	Fn2532(m, 42, 42792)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn2532(m, 42, 42792)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if 11 < uint32(u+-80) {
		goto A
	}
	goto y
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 72
	bk = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bk
	n = d + C
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if aM < 1 {
		goto A
	}
	e = 0
at:
	ey = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ey) <= uint32(e) {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ez) <= uint32(e) {
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b4 = *(*int64)(unsafe.Add(a, uint32(d+eA+e<<3)))
	if b4 == 0 {
		goto e
	}
	Q = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = Q
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = z
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = z
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b7
	Fn1439(m, b+1312, b+1040, b+1024)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bk
	if -1 < e {
		o = e
		goto au
	}
	if base.F64_gt(Q, float64(0)) != 0 {
		goto av
	}
	aN = 0
aw:
	o = aN
au:
	if 2147483646 < uint32(o) {
		goto B
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(o)) != 0 {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(eC) <= uint32(o) {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(eD) <= uint32(o) {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+eE+o<<3)))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j
o:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ce
ay:
	av = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1336)))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if eG != 1 {
		goto az
	}
	aP = base.I32_wrap_i64(av)
	if aP == 72 {
		goto aA
	}
	if aP != 0 {
		goto aB
	}
	Fn2532(m, 42, 42792)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bt
	Fn1039(m, b+1328, b+816)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	D = d + base.I32_trunc_sat_f64_u(fs)
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF < 1 {
		goto b
	}
	E = 0
	aG = aF
	W = d
aC:
	if uint32(aG) <= uint32(E) {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(el) <= uint32(E) {
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(W+em)))
	if i == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(i) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
q:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	Fn1312(m, b+1280, b+800, b+784)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if eo != 0 {
		goto aE
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.I32_trunc_sat_f64_u(ft) == 0 {
		goto c
	}
aE:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ak
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bx
	al = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ak
	Fn1170(m, b+1264, b+768, b+752, -2091850227)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(am+-1) {
		goto aF
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto C
	}
c:
	aK = E + 1
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK < aL {
		E = aK
		aG = aL
		W = W + 8
		goto aC
	}
	goto b
aG:
	Fn2532(m, 42, 42792)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aj
	goto q
aD:
	if i&4398046511104 != 0 {
		aH = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto q
C:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ao
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bB
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	Fn1159(m, b+1232, b+720, b+704, b+688)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1272)))
	es = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if es != 1 {
		goto aH
	}
	aI = base.I32_wrap_i64(ar)
	if aI == 72 {
		goto aI
	}
	if aI != 0 {
		goto aJ
	}
	Fn2532(m, 42, 42792)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if am == 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bz
	eq = Fn2518(m, b+736)
	a = m.M
	if eq == 0 {
		goto c
	}
	goto C
aH:
	if ar == 0 {
		goto aG
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	Fn1157(m, b+1200, b+672, b+656, b+640)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b3
	goto c
D:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bV
	goto c
aJ:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	Fn1157(m, b+1200, b+560, b+544, b+528)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto D
aI:
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	v = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto E
	}
	F = base.I32_trunc_sat_f64_u(v)
aK:
	if 2147483646 < uint32(F) {
		goto F
	}
	if base.F64_ne(v, base.F64_convert_i32_u(F)) != 0 {
		goto F
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	Fn2609(m, base.I32_trunc_sat_f64_u(fu), F, b+576)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bF
aL:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bN
	goto D
E:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aM
	}
	aJ = 0
aN:
	F = aJ
	goto aK
aM:
	aJ = -1
	goto aN
F:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	Fn1157(m, b+1184, b+624, b+608, b+592)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto aL
e:
	aR = e + 1
	if aR < e {
		goto aO
	}
	X = aR
aP:
	if X < aM {
		e = X
		goto at
	}
	goto i
av:
	aN = -1
	goto aw
n:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = au
	goto o
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = Q
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = at
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = at
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ca
	Fn1152(m, b+1392, b+1008, b+992)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cc
	goto ay
ax:
	if j&4398046511104 != 0 {
		aO = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
r:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cE
	goto e
az:
	if av == 0 {
		goto as
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cC
	Fn1157(m, b+1232, b+976, b+960, b+944)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto r
aB:
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cw
	Fn1157(m, b+1232, b+864, b+848, b+832)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto r
aA:
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	w = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto G
	}
	G = base.I32_trunc_sat_f64_u(w)
aQ:
	if 2147483646 < uint32(G) {
		goto H
	}
	if base.F64_ne(w, base.F64_convert_i32_u(G)) != 0 {
		goto H
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cg
	Fn2609(m, base.I32_trunc_sat_f64_u(fv), G, b+880)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ci
aR:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cq
	goto r
G:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aS
	}
	aQ = 0
aT:
	G = aQ
	goto aQ
aS:
	aQ = -1
	goto aT
H:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = co
	Fn1157(m, b+1216, b+928, b+912, b+896)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto aR
aO:
	X = 2147483647
	goto aP
aU:
	Fn2532(m, 42, 42792)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aw
	goto k
Y:
	if k&4398046511104 != 0 {
		aU = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
I:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c6
	goto l
f:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c4
	goto I
s:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ax
	goto f
z:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c2
	Fn1117(m, b+1216, b+240, b+224)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto l
Z:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cW
	Fn1152(m, b+1392, b+272, b+256)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cY
	goto l
ab:
	x = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto J
	}
	p = base.I32_trunc_sat_f64_u(x)
aV:
	if 2147483646 < uint32(p) {
		goto K
	}
	if base.F64_ne(x, base.F64_convert_i32_u(p)) != 0 {
		goto K
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(eO) <= uint32(p) {
		goto s
	}
	eP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(eP) <= uint32(p) {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+eQ+p<<3)))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = l
	goto f
J:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aX
	}
	aV = 0
aY:
	p = aV
	goto aV
aX:
	aV = -1
	goto aY
K:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	Fn1152(m, b+1200, b+208, b+192)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto I
aW:
	if l&4398046511104 != 0 {
		aW = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
t:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dy
	aZ = I + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if aZ < a0 {
		I = aZ
		aT = a0
		Z = Z + 8
		goto X
	}
	goto b
ac:
	if ay == 0 {
		goto aU
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dw
	Fn1157(m, b+1200, b+144, b+128, b+112)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto t
ae:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	Fn1157(m, b+1200, b+32, b+16, b)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto t
ad:
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	y = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto L
	}
	J = base.I32_trunc_sat_f64_u(y)
aZ:
	if 2147483646 < uint32(J) {
		goto M
	}
	if base.F64_ne(y, base.F64_convert_i32_u(J)) != 0 {
		goto M
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	Fn2609(m, base.I32_trunc_sat_f64_u(fx), J, b+48)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dc
a0:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dk
	goto t
L:
	if base.F64_gt(y, float64(0)) != 0 {
		goto a1
	}
	aY = 0
a2:
	J = aY
	goto aZ
a1:
	aY = -1
	goto a2
M:
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	Fn1157(m, b+1184, b+96, b+80, b+64)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto a0
ag:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aa = e6
	goto ah
m:
	be = 8
	bf = q + 1
	if aa != bf {
		L = L + 12
		ab = ab + be
		ac = ac + be
		N = N + 20
		q = bf
		goto ai
	}
	goto b
aj:
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[23]))
	fa = *(*int32)(unsafe.Add(a, uint32(d+e9+O*24)+8))
	ad = d + (L + fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if fb&4 == e8 {
		goto m
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dE
	a3 = ad + 8
	a4 = ad + 17
	goto ak
a3:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(d+(q+bb+ac&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dL
	fz = *(*float64)(unsafe.Add(a, uint32(d+(bb+a7))))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = fz
	goto d
am:
	bl = *(*float64)(unsafe.Add(a, uint32(af+8)))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(af+17))))
	if s != 58 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	Fn2622(m, b+1392, b+464)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dK
	goto d
al:
	a7 = ab + q&-8
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[23]))
	ff = *(*int32)(unsafe.Add(a, uint32(d+fe+O*24)+8))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d+(L+ff)+16))))
	if fg&1 == fd {
		goto a3
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = fh
	a9 = a7
	goto an
ao:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dI
	Fn1724(m, b+1168, b+496, b+480)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto d
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bl
	goto d
u:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ed
	goto m
ap:
	if aB == 0 {
		goto af
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eb
	Fn1157(m, b+1248, b+448, b+432, b+416)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto u
ar:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d5
	Fn1157(m, b+1248, b+336, b+320, b+304)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto u
aq:
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if -1 < ae {
		P = ae
		goto a5
	}
	if base.F64_gt(ag, float64(0)) != 0 {
		goto a6
	}
	bd = 0
a7:
	P = bd
a5:
	if 2147483646 < uint32(P) {
		goto N
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(P)) != 0 {
		goto N
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dP
	Fn2609(m, base.I32_trunc_sat_f64_u(fA), P, b+352)
	a = m.M
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dR
O:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dZ
	goto u
a6:
	bd = -1
	goto a7
N:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dX
	Fn1157(m, b+1232, b+400, b+384, b+368)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto O
	goto O
}
func Fn1305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, aQ, aR int64
	var dz, dA, dB, dC, aS, dD, dE, dF, dG, dH, dI, aa, dJ, aT, aU, dK int64
	var dL, aV, dM, dN, aW, aX, dO, dP, dQ, dR, aY, dS, dT, aZ, d, a0 int64
	var dU, dV, dW, dX, a1, a2, dY, dZ, a3, d0, d1, a4, d2, d3, d4, d5 int64
	var d6, a5, d7, d8, d9, a6, ea, eb, ec, ed, ee, ef, eg, ab, eh, ei int64
	var r, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, a7 int64
	var a8, a9, ba, ex, ey, ez, eA, bb, bc, eB, eC, bd, eD, eE, be, eF int64
	var eG, eH, eI, eJ, bf, eK, eL, ac, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, ad, eY, ae, eZ, e0, e1, e2, bg, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, bh, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, bi, fp, fq, fr, bj, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, af, fE, fF, fG, fH int64
	var fI, b, i, fJ, fK, bk, fL, fM, fN, bl, bm, bn, fO, bo, bp, fP int32
	var ag, fQ, fR, fS, fT, fU, fV, bq, c, j, F, fW, ah, s, br, bs int32
	var bt, bu, G, bv, fX, fY, bw, bx, t, ai, fZ, by, f0, bz, bA, f1 int32
	var bB, H, f2, aj, ak, I, bC, bD, f3, J, al, K, f4, bE, u, bF int32
	var bG, f5, bH, bI, f6, bJ, am, f7, f8, bK, an, bL, bM, v, bN, f9 int32
	var ga, ao, ap, aq, gb, bO, gc, k, gd, bP, ge, gf, gg, ar, L, gh int32
	var gi, bQ, bR, bS, bT, bU, N, gj, as, at, gk, bV, bW, gl, O, bX int32
	var gm, bY, bZ, gn, b0, b1, au, b2, gp, gq, gr, b3, gs, b4, gt, gu int32
	var gv, b5, gw, gx, b6, gy, gz, l, b7, b8, av, n, P, gA, aw, w int32
	var b9, Q, ca, gB, gC, cb, cc, x, ax, gD, cd, gE, ce, cf, gF, cg int32
	var R, gG, ay, az, S, ch, ci, gH, T, aA, U, gI, cj, y, ck, cl int32
	var gJ, cm, cn, gK, co, aB, gL, gM, cp, aC, cq, cr, z, cs, gN, gO int32
	var aD, aE, aF, gP, ct, gQ, o, gR, cu, gS, gT, gU, aG, V, gV, gW int32
	var cv, cw, cx, cy, cz, W, gX, aH, aI, gY, cA, cB, gZ, X, cC, g0 int32
	var cD, cE, g1, cF, cG, aJ, cH, g2, g3, g4, cI, g5, cJ, g6, g7, cK int32
	var cL, Y, g8, cM, aK, cN, g9, A, cO, cP, cQ, ha, hb, cR, cS, hc int32
	var hd, aL, B, he, cT, aM, cU, hf, cV, cW, cX, hg, hh, cY, cZ, hi int32
	var c0, hj, hk, hl, hm, hn, ho, hp, C, g, c1, c2, hq, c3, c4, c5 int32
	var hr, c6, c7, hs, c8, c9, ht, hu, hv, da, hw, hx, aN, hy, hz, hA int32
	var aO, hB, hC, db, hD, hE, hF int32
	var hG, e, dc, hH, hI, dd, de, f, hJ, D, p, hK, hL, hM, df, dg float64
	var hN, dh, aP, hO, E, q, hP, di, hQ, hR, hS, hT, dj, dk, hU, Z float64
	var hV, dl float64
	h = 0
	fI = m.G0
	b = fI - 1024
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 33 {
		goto Q
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	Fn1163(m, b+1008, b+48, b+32, b+16, b)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
b:
	m.G0 = b + 1024
	return
Q:
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dx
	if i != 9 {
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	hG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = fK + base.I32_trunc_sat_f64_u(hG)
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+20)))
	if fL != 0 {
		goto e
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy&4294967167 != 67 {
		goto e
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aQ
	aR = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aR
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aQ
	fM = Fn2625(m, b+880, b+864)
	a = m.M
	if fM == 0 {
		goto e
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fN != 1 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(e, base.F64_trunc(e)) != 0 {
		goto e
	}
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto R
	}
	if base.F64_lt(base.F64_div(float64(1), e), float64(0)) != 0 {
		goto e
	}
R:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto n
	}
	bn = base.I32_trunc_sat_f64_s(e)
S:
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bn
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dC
	goto b
a:
	return
e:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if base.I32_wrap_i64(aS) == 7 {
		aZ = aS
		goto o
	}
	if 11 < uint32(i+-80) {
		goto T
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dI
	Fn1191(m, l0, b+752, b+736, b+720)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto b
n:
	if base.F64_lt(e, float64(0)) != 0 {
		goto U
	}
	bl = 2147483647
V:
	if base.F64_ne(e, e) != 0 {
		goto W
	}
	bm = bl
X:
	bn = bm
	goto S
U:
	bl = -2147483648
	goto V
W:
	bm = 0
	goto X
o:
	de = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bq = base.I32_trunc_sat_f64_u(de)
	if bq == 0 {
		goto Y
	}
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	j = c + bq
	F = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if F != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = de
	fW = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = fW * 20
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = ah + s
	if base.I32_wrap_i64(d) != 5 {
		goto aa
	}
	if ah < 1 {
		goto d
	}
	bs = base.I32_trunc_sat_f64_u(f)
	bt = 2147483647
	if uint32(bs) < uint32(bt) {
		goto ab
	}
	bu = bt
ac:
	G = s
ad:
	bv = c + G
	fX = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	if fX != bu {
		goto ae
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bv+18))))
	if fY&255 == 5 {
		k = G
		goto h
	}
ae:
	bw = G + 20
	if bw < br {
		G = bw
		goto ad
	}
d:
	if i != 7 {
		goto af
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a4
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d2
	b2 = base.I32_wrap_i64(a4)
	if b2 == 7 {
		goto p
	}
	if b2 != 33 {
		goto ag
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d4
	Fn1162(m, b+992, b+512)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
q:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d9
ah:
	r = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	ej = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ej
	if r == 0 {
		goto g
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if r != 7 {
		goto ai
	}
	if base.I32_trunc_sat_f64_u(dg) == 0 {
		goto g
	}
ai:
	b6 = base.I32_wrap_i64(r)
	if b6 == 7 {
		a7 = r
		dh = dg
		goto r
	}
	if b6 != 33 {
		goto aj
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = er
	Fn1163(m, b+1008, b+480, b+464, b+448, b+432)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	goto b
T:
	if i != 36 {
		goto s
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	hH = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = base.I32_trunc_sat_f64_u(hH)
	fP = *(*int32)(unsafe.Add(a, uint32(bo+bp)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dJ
	ag = Fn1114(m, b+848)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if ag == -1 {
		goto ak
	}
	if fP <= ag {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_s(ag)
	aT = 67
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	dK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dL
	Fn1117(m, b+896, b+832, b+816)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if fS != 0 {
		goto t
	}
	hI = *(*float64)(unsafe.Add(a, uint32(b)+896))
	dd = hI
al:
	if base.I32_trunc_sat_f64_u(dd) == 0 {
		goto s
	}
t:
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
	goto b
s:
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dR
	Fn1160(m, b+944, b+768)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if base.I32_wrap_i64(aY) == 7 {
		aZ = aY
		goto o
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dT
	goto b
j:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aX
	dd = float64(0)
	goto al
ak:
	if base.I32_wrap_i64(aa) != 195 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dc
	fT = *(*int32)(unsafe.Add(a, uint32(bo+base.I32_trunc_sat_f64_u(dc))))
	if fT != 6 {
		goto j
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aV
	dM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dN
	aW = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	fU = Fn2625(m, b+800, b+784)
	a = m.M
	if fU != 0 {
		goto t
	}
	goto j
u:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fD
	hV = *(*float64)(unsafe.Add(a, uint32(b)+912))
	g = base.I32_trunc_sat_f64_u(hV)
	c1 = c + g
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dl = *(*float64)(unsafe.Add(a, uint32(l3)))
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(c1)+6)))
	if hq != 0 {
		goto am
	}
	c3 = c + c2 + C*20
	*(*uint8)(unsafe.Add(a, uint32(c3)+17)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c3)+8)) = dl
an:
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto f
	}
	if g == 0 {
		goto f
	}
	hr = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c6 == hr {
		goto f
	}
	c7 = int32(uint32(g) >> 4)
	if uint32(g) < uint32(c6) {
		goto ao
	}
	hs = *(*int32)(unsafe.Add(a, _consts[13]))
	c8 = int32(uint32(g) >> 5)
	c9 = hs + c8&134217472 + c8&224
	fE = *(*int64)(unsafe.Add(a, uint32(c9)))
	fF = *(*int64)(unsafe.Add(a, uint32(c9)+16))
	if fE&(int64(1)<<(uint(base.I64_extend_i32_u(c7))%64))&(fF^-1) == 0 {
		goto ap
	}
ao:
	ht = *(*int32)(unsafe.Add(a, _consts[14]))
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(ht+int32(uint32(g)>>9)))) = uint8(hu)
ap:
	hv = *(*int32)(unsafe.Add(a, _consts[6]))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(hv+c7))))
	if da == 7 {
		goto f
	}
	if da == 246 {
		goto f
	}
	hw = 7
	hx = *(*int32)(unsafe.Add(a, _consts[102]))
	aN = int32(uint32(g) >> 13)
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+aN))))
	switch hy + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
f:
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fH
	goto b
g:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bi
	fp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fp
	c0 = base.I32_wrap_i64(bi)
	if c0 == 7 {
		goto v
	}
	if c0 != 33 {
		goto as
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fr
	Fn1276(m, b+1008, b+128)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(bj+-1) {
		goto at
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	dk = float64(0)
	Z = base.F64_convert_i32_u(base.F64_gt(dj, dk) | base.F64_lt(dj, dk) ^ 1)
l:
	if base.F64_eq(Z, float64(0)) != 0 {
		goto w
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fx
	goto b
x:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fd
	he = *(*int32)(unsafe.Add(a, _consts[23]))
	hS = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cT = c + base.I32_trunc_sat_f64_u(hS)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(cT)+6)))
	if aM != 0 {
		goto au
	}
	cU = cT + 12
av:
	hf = *(*int32)(unsafe.Add(a, uint32(cU)))
	if aM != 0 {
		goto aw
	}
	cV = 20
ax:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c+hf+B*cV+16))))
	if cW&1 == 0 {
		goto ay
	}
	hT = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cX = c + base.I32_trunc_sat_f64_u(hT)
	hg = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(cX)+6)))
	if hh != 0 {
		goto az
	}
	cY = B*20 + 8
aA:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+cY+hg)+4))
	if cZ != 0 {
		goto aB
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
	goto b
m:
	B = aL + -1
	goto x
Y:
	Fn2532(m, 42, 6328)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e0
	g8 = *(*int32)(unsafe.Add(a, _consts[23]))
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cM = c + base.I32_trunc_sat_f64_u(hQ)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(cM)+6)))
	if aK != 0 {
		goto aC
	}
	cN = cM + 12
aD:
	g9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	A = Y + -1
	if aK != 0 {
		goto aE
	}
	cO = 20
aF:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c+g9+A*cO+16))))
	if cP&1 == 0 {
		goto aG
	}
	hR = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cQ = c + base.I32_trunc_sat_f64_u(hR)
	ha = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(cQ)+6)))
	if hb != 0 {
		goto aH
	}
	cR = A*20 + 8
aI:
	cS = *(*int32)(unsafe.Add(a, uint32(c+cR+ha)+4))
	if cS != 0 {
		goto aJ
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e2
	goto b
aK:
	Y = ar + 1
	goto k
y:
	if au != 0 {
		Y = au
		goto k
	}
	goto d
z:
	if base.F64_lt(p, float64(0)) != 0 {
		goto aL
	}
	b0 = 2147483647
aM:
	if base.F64_ne(p, p) != 0 {
		goto aN
	}
	b1 = b0
aO:
	au = b1
	goto y
Z:
	if base.I32_wrap_i64(d) != 5 {
		goto aP
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bP == 0 {
		goto d
	}
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[23]))
	gg = *(*int32)(unsafe.Add(a, uint32(c+gf+F*24)+8))
	ar = ge
	L = gg + c + 17
aQ:
	gh = *(*int32)(unsafe.Add(a, uint32(L+-5)))
	if gh != base.I32_trunc_sat_f64_u(f) {
		goto aR
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if gi&255 == 5 {
		goto aK
	}
aR:
	bQ = ar + 1
	if bP != bQ {
		ar = bQ
		L = L + 12
		goto aQ
	}
	goto d
h:
	if k == 0 {
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-gd), float64(20)), float64(1))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto z
	}
	au = base.I32_trunc_sat_f64_s(p)
	goto y
aa:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bx&8 != 0 {
		goto aS
	}
	if ah < 1 {
		goto d
	}
	t = s
aT:
	ai = c + t
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fZ != l4 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if by == base.I32_trunc_sat_f64_u(f) {
		k = t
		goto h
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(by)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	dU = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dV
	f0 = Fn2625(m, b+624, b+608)
	a = m.M
	if f0 != 0 {
		k = t
		goto h
	}
aU:
	bz = t + 20
	if bz < br {
		t = bz
		goto aT
	}
	goto d
ab:
	bu = bs
	goto ac
aS:
	if bx&32 == 0 {
		goto aV
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dX
	bA = b + 1008
	f1 = 0
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	hJ = *(*float64)(unsafe.Add(a, uint32(b+672)))
	H = bB + base.I32_trunc_sat_f64_u(hJ)
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = bB + f2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+19)))
	I = ak & 31
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	bD = int32(1) << (uint(ak) % 32)
	if bD < 16 {
		J = f1
		goto A
	}
	if 15 < uint32(I) {
		goto aW
	}
	D = base.F64_convert_i32_u(int32(5) << (uint(I) % 32))
aX:
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto B
	}
	J = base.I32_trunc_sat_f64_s(D)
A:
	al = int32(int64(aj) + int64(int32(20)<<(uint(ak)%32)))
	if J == 0 {
		goto aY
	}
	base.MemoryFill(m, al, int32(0), J)
aY:
	if bC < 1 {
		goto aZ
	}
	K = 0
a0:
	f4 = *(*int32)(unsafe.Add(a, uint32(aj+K*20)))
	bE = f4
a1:
	u = bE & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if bD < 32769 {
		goto a2
	}
	bF = 2
	bG = al + int32(uint32(u)>>(uint(bF)%32))*20 + u<<(uint(bF)%32)&12
	f5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if f5 != 0 {
		goto C
	}
	bH = K + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	am = bH
a3:
	if am != bC {
		K = am
		goto a0
	}
aZ:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(bA))) = a1
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = a1
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	f8 = f7 & 223
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(f8)
aV:
	bK = c + s
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+19)))
	bL = int32(int64(bK) + int64(int32(20)<<(uint(an)%32)))
	bM = l4
a4:
	v = bM & int32(int64(int32(2)<<(uint(an)%32))+int64(int32(-1)))
	if int32(1)<<(uint(an)%32) < 32769 {
		goto a5
	}
	bN = 2
	f9 = *(*int32)(unsafe.Add(a, uint32(bL+int32(uint32(v)>>(uint(bN)%32))*20+v<<(uint(bN)%32)&12)))
	ao = f9
a6:
	if ao == 0 {
		goto d
	}
	ap = s + -20 + ao*20
	aq = c + ap
	gb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if gb != l4 {
		goto a7
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bO == base.I32_trunc_sat_f64_u(f) {
		k = ap
		goto h
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(bO)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a2
	dY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dZ
	gc = Fn2625(m, b+656, b+640)
	a = m.M
	if gc != 0 {
		k = ap
		goto h
	}
a7:
	bM = v + 1
	goto a4
B:
	f3 = Fn2521(m, D)
	a = m.M
	J = f3
	goto A
aW:
	D = base.F64_convert_i32_s(int32(10) << (uint(I) % 32))
	goto aX
a8:
	bJ = K + 1
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(bJ)
	am = bJ
	goto a3
C:
	bE = u + 1
	goto a1
a2:
	bI = al + u>>3*20 + u<<1&14
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if f6 == 0 {
		goto a8
	}
	goto C
a5:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(bL+v>>3*20+v<<1&14))))
	ao = ga
	goto a6
aP:
	if F == 1 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, _consts[23]))
	bS = F * 24
	bT = bR + bS
	bU = c + bT
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+6)))
	if 11 < uint32(N) {
		goto a9
	}
	if N == 0 {
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	as = 0
	at = c + gj + 8
ba:
	gk = *(*int32)(unsafe.Add(a, uint32(at)))
	if gk == l4 {
		goto bb
	}
	bV = as + 1
	if N != bV {
		as = bV
		at = at + 12
		goto ba
	}
	goto d
D:
	gm = *(*int32)(unsafe.Add(a, uint32(c+bX+bS)+8))
	bY = c + gm + O*12
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ == base.I32_trunc_sat_f64_u(f) {
		Y = O
		goto k
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(bY+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(bZ)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a3
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d1
	gn = Fn2625(m, b+704, b+688)
	a = m.M
	if gn == 0 {
		goto d
	}
	Y = O
	goto k
bb:
	O = as + 1
	bX = bR
	goto D
a9:
	bW = Fn1616(m, bT, N, l4)
	a = m.M
	if bW == 0 {
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, _consts[23]))
	O = bW
	bX = gl
	goto D
aL:
	b0 = -2147483648
	goto aM
aN:
	b1 = 0
	goto aO
af:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a6
	ea = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ea
	b4 = base.I32_wrap_i64(a6)
	if b4 == 7 {
		goto E
	}
	if b4 != 33 {
		goto bc
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ec
	Fn1162(m, b+992, b+544)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	hL = *(*float64)(unsafe.Add(a, uint32(b)+992))
	ab = ed
	df = hL
bd:
	if base.I32_wrap_i64(ab) == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = df
be:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ei
	goto ah
p:
	hK = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	b3 = c + base.I32_trunc_sat_f64_u(hK)
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(b3)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d7
	gs = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(gs)
	goto q
ag:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d6
	Fn1160(m, b+1008, b+496)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if gr == 7 {
		goto p
	}
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a5
	goto q
F:
	Fn1443(m, b+1008, i)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto be
E:
	hM = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	b5 = c + base.I32_trunc_sat_f64_u(hM)
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(b5)+5)))
	gw = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ab = eg
	df = base.F64_convert_i32_s(gw)
	goto bd
bc:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ef
	Fn1160(m, b+1008, b+528)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if gv != 7 {
		goto F
	}
	goto E
r:
	l = base.I32_trunc_sat_f64_u(f)
	b7 = 2147483647
	if uint32(l) < uint32(b7) {
		goto bf
	}
	b8 = b7
bg:
	a8 = d & 4294967295
	a9 = a7
	aP = dh
bh:
	av = base.I32_trunc_sat_f64_u(aP)
	if av == 0 {
		goto c
	}
	n = c + av
	P = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if P != 0 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aP
	gA = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = gA * 20
	w = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b9 = aw + w
	if a8 != 5 {
		goto bj
	}
	if aw < 1 {
		goto c
	}
	Q = w
bk:
	ca = c + Q
	gB = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	if gB != b8 {
		goto bl
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(ca+18))))
	if gC&255 == 5 {
		o = Q
		goto i
	}
bl:
	cb = Q + 20
	if cb < b9 {
		Q = cb
		goto bk
	}
c:
	be = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = be
	eF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eF
	cH = base.I32_wrap_i64(be)
	if cH == 7 {
		goto G
	}
	if cH != 33 {
		goto bm
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eH
	Fn1162(m, b+992, b+240)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
H:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eL
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ac
	cJ = base.I32_wrap_i64(ac)
	if cJ == 7 {
		ae = ac
		goto I
	}
	if cJ != 33 {
		goto bn
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eT
	Fn1163(m, b+1008, b+208, b+192, b+176, b+160)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eV
	goto b
aj:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ev
	Fn1160(m, b+928, b+416)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+936))
	hN = *(*float64)(unsafe.Add(a, uint32(b)+928))
	a7 = ew
	dh = hN
	goto r
bf:
	b8 = l
	goto bg
J:
	if aJ != 0 {
		aL = aJ
		goto m
	}
	goto c
K:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bo
	}
	cF = 2147483647
bp:
	if base.F64_ne(q, q) != 0 {
		goto bq
	}
	cG = cF
br:
	aJ = cG
	goto J
bi:
	if a8 != 5 {
		goto bs
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if cu == 0 {
		goto c
	}
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[23]))
	gU = *(*int32)(unsafe.Add(a, uint32(c+gT+P*24)+8))
	aG = gS
	V = c + 17 + gU
bt:
	gV = *(*int32)(unsafe.Add(a, uint32(V+-5)))
	if gV != l {
		goto bu
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if gW&255 == 5 {
		B = aG
		goto x
	}
bu:
	cv = aG + 1
	if cu != cv {
		aG = cv
		V = V + 12
		goto bt
	}
	goto c
i:
	if o == 0 {
		goto c
	}
	gR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-gR), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto K
	}
	aJ = base.I32_trunc_sat_f64_s(q)
	goto J
bj:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cc&8 != 0 {
		goto bv
	}
	if aw < 1 {
		goto c
	}
	x = w
bw:
	ax = c + x
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if gD != l4 {
		goto bx
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if cd == l {
		o = x
		goto i
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(ax+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ba
	ex = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ey
	gE = Fn2625(m, b+320, b+304)
	a = m.M
	if gE != 0 {
		o = x
		goto i
	}
bx:
	ce = x + 20
	if ce < b9 {
		x = ce
		goto bw
	}
	goto c
bv:
	if cc&32 == 0 {
		goto by
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eA
	cf = b + 1008
	gF = 0
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	hO = *(*float64)(unsafe.Add(a, uint32(b+368)))
	R = cg + base.I32_trunc_sat_f64_u(hO)
	gG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ay = cg + gG
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+19)))
	S = az & 31
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	ci = int32(1) << (uint(az) % 32)
	if ci < 16 {
		T = gF
		goto L
	}
	if 15 < uint32(S) {
		goto bz
	}
	E = base.F64_convert_i32_u(int32(5) << (uint(S) % 32))
bA:
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto M
	}
	T = base.I32_trunc_sat_f64_s(E)
L:
	aA = int32(int64(ay) + int64(int32(20)<<(uint(az)%32)))
	if T == 0 {
		goto bB
	}
	base.MemoryFill(m, aA, int32(0), T)
bB:
	if ch < 1 {
		goto bC
	}
	U = 0
bD:
	gI = *(*int32)(unsafe.Add(a, uint32(ay+U*20)))
	cj = gI
bE:
	y = cj & int32(int64(int32(2)<<(uint(S)%32))+int64(int32(-1)))
	if ci < 32769 {
		goto bF
	}
	ck = 2
	cl = aA + int32(uint32(y)>>(uint(ck)%32))*20 + y<<(uint(ck)%32)&12
	gJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if gJ != 0 {
		goto N
	}
	cm = U + 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	aB = cm
bG:
	if aB != ch {
		U = aB
		goto bD
	}
bC:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(cf))) = bb
	*(*int64)(unsafe.Add(a, uint32(cf)+8)) = bb
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	gM = gL & 223
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(gM)
by:
	cp = c + w
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+19)))
	cq = int32(int64(cp) + int64(int32(20)<<(uint(aC)%32)))
	cr = l4
bH:
	z = cr & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aC)%32) < 32769 {
		goto bI
	}
	cs = 2
	gN = *(*int32)(unsafe.Add(a, uint32(cq+int32(uint32(z)>>(uint(cs)%32))*20+z<<(uint(cs)%32)&12)))
	aD = gN
bJ:
	if aD == 0 {
		goto c
	}
	aE = w + -20 + aD*20
	aF = c + aE
	gP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if gP != l4 {
		goto bK
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if ct == l {
		o = aE
		goto i
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(ct)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bc
	eB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eC
	gQ = Fn2625(m, b+352, b+336)
	a = m.M
	if gQ != 0 {
		o = aE
		goto i
	}
bK:
	cr = z + 1
	goto bH
M:
	gH = Fn2521(m, E)
	a = m.M
	T = gH
	goto L
bz:
	E = base.F64_convert_i32_s(int32(10) << (uint(S) % 32))
	goto bA
bL:
	co = U + 1
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(co)
	aB = co
	goto bG
N:
	cj = y + 1
	goto bE
bF:
	cn = aA + y>>3*20 + y<<1&14
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	if gK == 0 {
		goto bL
	}
	goto N
bI:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(cq+z>>3*20+z<<1&14))))
	aD = gO
	goto bJ
bs:
	if P == 1 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, _consts[23]))
	cx = P * 24
	cy = cw + cx
	cz = c + cy
	W = int32(*(*uint16)(unsafe.Add(a, uint32(cz)+6)))
	if 11 < uint32(W) {
		goto bM
	}
	if W == 0 {
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	aH = 0
	aI = c + gX + 8
bN:
	gY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if gY == l4 {
		goto bO
	}
	cA = aH + 1
	if W != cA {
		aH = cA
		aI = aI + 12
		goto bN
	}
	goto c
O:
	g0 = *(*int32)(unsafe.Add(a, uint32(c+cC+cx)+8))
	cD = c + g0 + X*12
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE == l {
		aL = X
		goto m
	}
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(cD+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(cE)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bd
	eD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eE
	g1 = Fn2625(m, b+400, b+384)
	a = m.M
	if g1 == 0 {
		goto c
	}
	aL = X
	goto m
bO:
	X = aH + 1
	cC = cw
	goto O
bM:
	cB = Fn1616(m, cy, W, l4)
	a = m.M
	if cB == 0 {
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[23]))
	X = cB
	cC = gZ
	goto O
bo:
	cF = -2147483648
	goto bp
bq:
	cG = 0
	goto br
G:
	hP = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cI = c + base.I32_trunc_sat_f64_u(hP)
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(cI)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eK
	g5 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(g5)
	goto H
bm:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eJ
	Fn1160(m, b+1008, b+224)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if g4 == 7 {
		goto G
	}
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bf
	goto H
I:
	di = *(*float64)(unsafe.Add(a, uint32(b)+928))
	cK = base.I32_trunc_sat_f64_u(di)
	if cK == av {
		goto g
	}
	cL = 0
	if base.B2i32(ae == 7)&base.B2i32(cK == cL) == cL {
		a9 = ae
		aP = di
		goto bh
	}
	goto g
bn:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eX
	Fn1160(m, b+1008, b+144)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eY
	if ad == 0 {
		goto g
	}
	ae = ad
	goto I
aG:
	if cP&8 != 0 {
		C = A
		goto u
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fb
	goto b
aC:
	cN = c + g8 + aK*24 + 8
	goto aD
aE:
	cO = 12
	goto aF
aH:
	cR = A<<3 + A&-8 + 8
	goto aI
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cS)
	bg = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bg
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e7
	Fn1713(m, b+1008, b+592, b+576, b+560)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e9
	goto b
ay:
	if cW&8 != 0 {
		goto g
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	goto b
au:
	cU = c + he + aM*24 + 8
	goto av
aw:
	cV = 12
	goto ax
az:
	cY = B<<3 + B&-8 + 8
	goto aA
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cZ)
	bh = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	fg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fk
	Fn1713(m, b+1008, b+288, b+272, b+256)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	goto b
w:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fB
	ho = Fn1545(m, b+80, b+64, l4, 14)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	C = ho
	goto u
v:
	hU = *(*float64)(unsafe.Add(a, uint32(b)+992))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hU))+4)))
	Z = base.F64_convert_i32_u(hn & 1)
	goto l
as:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fv
	Fn1160(m, b+992, b+96)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if hm != 7 {
		goto w
	}
	goto v
at:
	if base.B2i32(bj == 0) != 0 {
		Z = base.F64_convert_i32_u(int32(1))
		goto l
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ft
	hk = Fn2518(m, b+112)
	a = m.M
	Z = base.F64_convert_i32_u(base.B2i32(hk == 0))
	goto l
am:
	c4 = c + c2
	c5 = C << 3
	*(*float64)(unsafe.Add(a, uint32(c4+c5+C&-8+8))) = dl
	*(*uint8)(unsafe.Add(a, uint32(c4+C+c5&-64))) = uint8(af)
	goto an
P:
	hF = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hF+int32(uint32(g)>>4)))) = uint8(hw)
	goto f
ar:
	if g&8191 != 0 {
		goto f
	}
	goto P
aq:
	hz = 0
	hA = *(*int32)(unsafe.Add(a, _consts[103]))
	aO = hA + aN*12
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	if hB&8 == hz {
		db = aN
		goto bP
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	db = hC
bP:
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	hE = base.I32_rem_u_s(g-db<<13, hD)
	if hE == 0 {
		goto P
	}
	goto f
	goto f
}
func Fn1380(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[104])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675977761838333952
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1343(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1343(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1344(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn1179(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[105]))
	if J != 0 {
		goto g
	}
	K = Fn1379(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678163590954352640
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1343(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn2534(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c9 = Fn1687(m, l1)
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
	df = Fn1687(m, l1)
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
	Fn1693(m, b+16, l1, z, ac, c, l3)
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
	*(*int32)(unsafe.Add(a, _consts[106])) = 28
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
	dk = Fn1687(m, l1)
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
	dp = Fn1687(m, l1)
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
	du = Fn1687(m, l1)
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
	dz = Fn1687(m, l1)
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
	dE = Fn1687(m, l1)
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
	dJ = Fn1687(m, l1)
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
	dO = Fn1687(m, l1)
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
	Fn2701(m, aL, base.I64_extend_i32_u(Q), 0, jR+89)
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
	dT = Fn1687(m, l1)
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
	dY = Fn1687(m, l1)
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
	d3 = Fn1687(m, l1)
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
	d8 = Fn1687(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[106])) = 28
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
	g3 = Fn1694(m, l1, l3)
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
	ek = Fn1687(m, l1)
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
	ed = Fn1687(m, l1)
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
	ep = Fn1687(m, l1)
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
	ew = Fn1687(m, l1)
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
	eC = Fn1687(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[106])) = 28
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
	tq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = tq | 1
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
	eN = Fn1687(m, l1)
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
	Fn2684(m, b+48, ph, pi, pj, pk)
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
	Fn2701(m, aZ, r, 0, k9+49)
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
	*(*int32)(unsafe.Add(a, _consts[106])) = 68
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
	Fn2684(m, b+112, pp, pq, hj, hk)
	a = m.M
	pr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ps = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Fn2684(m, b+96, pr, ps, hj, hk)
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
	Fn2701(m, a0, base.I64_extend_i32_u(ld), g7, 112-le)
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
	Fn2701(m, a1, base.I64_extend_i32_u(aY), 0, 112-lg)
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
	*(*int32)(unsafe.Add(a, _consts[106])) = 68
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
	Fn2684(m, b+160, px, py, hq, hr)
	a = m.M
	pz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	pA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn2684(m, b+144, pz, pA, hq, hr)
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
	Fn2701(m, a2, base.I64_extend_i32_u(lk), hf, 112-ll)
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
	Fn2684(m, b+192, pH, pI, pJ, pK)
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
	Fn2701(m, a3, base.I64_extend_i32_u(lp), hm, 112-lq)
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
	Fn2684(m, b+272, pR, pS, pT, pU)
	a = m.M
	lU = b + 256
	cl = *(*int32)(unsafe.Add(a, uint32((8-J)<<2)+uint32(_consts[108])))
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
	Fn2683(m, b+240, pX, pY, pZ, p0)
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
	Fn2701(m, a4, base.I64_extend_i32_u(lJ), ht, 112-lK)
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
	Fn2701(m, a5, base.I64_extend_i32_u(e5), 0, 112-lM)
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
	Fn2684(m, b+352, p7, p8, p9, qa)
	a = m.M
	mb = b + 336
	cn = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[109])))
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
	Fn2684(m, b+320, qd, qe, qf, qg)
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
	Fn2701(m, a6, base.I64_extend_i32_u(lQ), hB, 112-lR)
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
	Fn2701(m, a7, base.I64_extend_i32_u(e6), 0, 112-lT)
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
	Fn2701(m, a8, base.I64_extend_i32_u(lX), hJ, 112-lY)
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
	Fn2701(m, a9, base.I64_extend_i32_u(l7), hO, 112-l8)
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
	Fn2701(m, ba, base.I64_extend_i32_u(cm), 0, 112-ma)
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
	Fn2701(m, bb, base.I64_extend_i32_u(me), hW, 112-mf)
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
	fb = *(*int32)(unsafe.Add(a, uint32((8-fa)<<2)+uint32(_consts[108])))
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
	Fn2684(m, b+848, qn, qm, 0, 4619810130798575616)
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
	Fn2686(m, bk, qq, qr, qs, qt)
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
	Fn2684(m, b+800, qx, qw, 0, 4619810130798575616)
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
	Fn2686(m, bm, qA, qB, qC, qD)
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
	Fn2684(m, b+752, qH, qG, ie, 4619810130798575616)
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
	Fn2686(m, bo, qK, qL, qM, qN)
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
	Fn2684(m, b+704, qS, qT, qU, qV)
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
	Fn2686(m, bz, L, N, rf, rg)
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
	Fn2678(m, bG, D, E, 0, 4611404543450677248)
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
	Fn2686(m, bH, D, E, 0, 4611404543450677248)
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
		at = 33775616
		goto f
	}
	if base.B2i32(i|aa|(0|c3) == 0) == 0 {
		goto eR
	}
	at = 33775624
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
	Fn2686(m, bI, iu, it, G, p)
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
	Fn2686(m, bJ, rR, rS, iv, iw^int64(-9223372036854775807-1))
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
	Fn2684(m, b+416, y, ca, h, 4611123068473966592)
	a = m.M
	c4 = p & 9223372036854775807
	iL = 9223090561878065152
	if c4 == iL {
		goto e2
	}
	oj = base.B2i32(uint64(iL) < uint64(c4))
e3:
	if oj != 0 {
		au = 33775616
		goto g
	}
	if base.B2i32(h|G|(0|c4) == 0) == 0 {
		goto e4
	}
	au = 33775624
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
		av = 33775616
		goto h
	}
	if base.B2i32(ab|y|(4643211215818981376|c5) == 0) == 0 {
		goto e9
	}
	av = 33775624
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
	*(*int32)(unsafe.Add(a, _consts[106])) = 68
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
	Fn2684(m, g+32, ay, ax, 0, 9222809086901354496)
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
	Fn2684(m, g, az, aA, 0, base.I64_extend_i32_u(bL+16383)<<48)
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
	Fn2701(m, bi, base.I64_extend_i32_u(ar), 0, 112-m5)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bi)))
	h3 = ql
	h4 = base.I64_extend_i32_u(m5)<<48 + (qk ^ 281474976710656) + 4611404543450677248
	goto et
ev:
	na = base.I32_clz(ft) ^ 31
	Fn2701(m, bj, base.I64_extend_i32_u(ft), 0, 112-na)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	qp = *(*int64)(unsafe.Add(a, uint32(bj)))
	h6 = qp
	h7 = base.I64_extend_i32_u(na)<<48 + (qo ^ 281474976710656) + 4611404543450677248
	goto ew
ey:
	ng = base.I32_clz(fv) ^ 31
	Fn2701(m, bl, base.I64_extend_i32_u(fv), 0, 112-ng)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	qz = *(*int64)(unsafe.Add(a, uint32(bl)))
	h9 = qz
	ia = base.I64_extend_i32_u(ng)<<48 + (qy ^ 281474976710656) + 4611404543450677248
	goto ez
eB:
	nm = base.I32_clz(fw) ^ 31
	Fn2701(m, bn, base.I64_extend_i32_u(fw), 0, 112-nm)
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
	Fn2701(m, bp, base.I64_extend_i32_u(ns), ih, 112-nt)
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
	Fn2678(m, bv, c1, bX, q0, q1)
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
	Fn2686(m, bw, c1, bX, ip, iq^int64(-9223372036854775807-1))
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
	Fn2686(m, bx, ir, is, q7, q8)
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
	Fn2701(m, bs, s, 0, nC+49)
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
	Fn2701(m, bu, t, 0, nI+49)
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
	Fn2686(m, bB, L, N, rn, ro)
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
	Fn2701(m, by, u, 0, nR+49)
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
	Fn2686(m, bD, L, N, rv, rw)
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
	Fn2701(m, bA, v, 0, nV+49)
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
	Fn2686(m, bF, L, N, rD, rE)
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
	Fn2701(m, bC, w, 0, nZ+49)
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
	Fn2701(m, bE, x, 0, n3+49)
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
	at = 33775632
	goto f
fZ:
	if aa^i|(F^i) == 0 {
		goto f0
	}
	oe = 33775640
f1:
	at = oe
	goto f
fY:
	if aa^i|(F^i) == 0 {
		goto f2
	}
	od = 33775640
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
	at = 33775632
	goto f
fW:
	ob = base.B2i32(uint64(aa) < uint64(i))
	goto fX
f4:
	oc = base.B2i32(uint64(i) < uint64(aa))
	goto f5
f2:
	od = 33775624
	goto f3
f0:
	oe = 33775624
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
	au = 33775632
	goto g
ga:
	if G^h|(p^h) == 0 {
		goto gb
	}
	on = 33775640
gc:
	au = on
	goto g
f9:
	if G^h|(p^h) == 0 {
		goto gd
	}
	om = 33775640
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
	au = 33775632
	goto g
f7:
	ok = base.B2i32(uint64(G) < uint64(h))
	goto f8
gf:
	ol = base.B2i32(uint64(h) < uint64(G))
	goto gg
gd:
	om = 33775624
	goto ge
gb:
	on = 33775624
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
	av = 33775632
	goto h
gl:
	if y^ab|(H^O) == 0 {
		goto gm
	}
	ot = 33775640
gn:
	av = ot
	goto h
gk:
	if y^ab|(H^O) == 0 {
		goto gp
	}
	os = 33775640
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
	av = 33775632
	goto h
gi:
	oq = base.B2i32(uint64(y) < uint64(ab))
	goto gj
gr:
	or = base.B2i32(uint64(ab) < uint64(y))
	goto gs
gp:
	os = 33775624
	goto gq
gm:
	ot = 33775624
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
	Fn2684(m, g+64, ay, ax, 0, 32088147345014784)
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
	Fn2684(m, g+16, iR, iQ, 0, 9222809086901354496)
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
	Fn2684(m, g+48, iT, iS, 0, 32088147345014784)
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

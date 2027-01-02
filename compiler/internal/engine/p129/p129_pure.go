package p129

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p128"
	"unsafe"
)

func Fn1911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bx, b, by, bz, f, d, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, H, I, r, h, ck, cl, cm, cn, g, J, co, i int32
	var cp, cq, j, cr, cs, K, ct, cu, cv, cw, cx, k, cy, cz, L, cA int32
	var cB, cC, s, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var c, N, dm, O, P, Q, R, dn, do, dp, dq, S, dr, ds, dt, du int64
	var T, U, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var V, dJ, t, u, v, w, dK, dL, dM, dN, W, dO, dP, X, dQ, Y int64
	var Z, aa, ab, dR, dS, dT, dU, ac, dV, dW, dX, dY, dZ, d0, ad, ae int64
	var d1, d2, x, d3, af, ag, d4, d5, d6, d7, d8, d9, ea, eb, ah, ec int64
	var ai, aj, ak, al, l, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, n, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, am, eN, y, z, A, B int64
	var eO, eP, eQ, eR, an, eS, eT, ao, eU, ap, aq, ar, as, at, au, eV int64
	var eW, eX, eY, av, eZ, aw, ax, e0, e1, ay, e2, az, aA, e3, e4, aB int64
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, aC, fg, fh, fi, aD int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, aE, fu, fv, fw, aF int64
	var aG, fx, fy, fz, fA, fB, fC, aH, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, aI, fO, fP, C, fQ, aJ, aK, fR, fS, fT, fU, fV, fW int64
	var fX, fY, aL, fZ, aM, aN, aO, aP, f0, f1, f2, f3, f4, f5, f6, f7 int64
	var aQ, f8, D, E, aR, aS, aT, aU, f9, ga, o, gb, gc, gd, ge, aV int64
	var aW, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int64
	var gv, aX, gw, gx, F, gy, aY, aZ, gz, gA, gB, gC, gD, gE, gF, gG int64
	var a0, gH, a1, a2, a3, a4, gI, gJ, gK, gL, gM, gN, p, gO, gP, gQ int64
	var gR, a5, a6, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, g7, G, g8, a7, a8, g9, ha, hb, hc, hd, he, hf, hg, a9 int64
	var hh, ba, bb, bc, bd, hi, hj, hk, hl, hm, hn, q, ho, hp, hq, hr int64
	var be, bf, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, hH int64
	var e, hI, bg, bh, hJ, bi, bj, hK, bk, bl, hL, bm, bn, bo, bp, bq float64
	var hM, hN, br, bs, hO, hP, hQ, hR, hS, hT, hU, bt, bu, hV, hW, bv float64
	var bw, hX, hY float64
	bx = m.G0
	b = bx - 5296
	m.G0 = b
	if 33030144 <= uint32(b+3248) {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(by-(b+3248)) < 131073 {
		goto f
	}
	Fn8678(m, b+3248)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = N
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dm
	Fn10157(m, b+3184, b+2368, 128816, 4300512)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = O
	Fn10157(m, b+3152, b+2352, 98880, 4300584)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = R
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dq
	Fn9870(m, b+2736, b+2336, b+2320, b+2304)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if 1 < uint64(S+-1) {
		goto r
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto g
	}
h:
	bG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bG != 9 {
		goto s
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dy
	Fn8799(m, b+2704, b+2208)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = dA
t:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dG
u:
	hJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = hJ
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = e
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = V
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dJ
	Fn10157(m, b+2704, b+2192, 128816, 4300800)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = t
	Fn10157(m, b+2704, b+2176, 107440, 4300872)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = v
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dN
	Fn9870(m, b+2688, b+2160, b+2144, b+2128)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(W+-1) {
		goto v
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		goto d
	}
e:
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ae+-1) {
		goto w
	}
	bp = *(*float64)(unsafe.Add(a, uint32(l5)))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto i
	}
j:
	ez = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = eA
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = n
	eB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eE
	Fn9870(m, b+2704, b+1680, b+1664, b+1648)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eG
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 0 {
		goto x
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eK
	Fn10004(m, l0, b+1632, b+1616)
	a = m.M
b:
	m.G0 = b + 5296
	return
a:
	return
g:
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = du
	Fn10157(m, b+3104, b+2272, 124488, 4300656)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = T
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dw
	Fn9878(m, b+3120, b+2256, b+2240)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto u
r:
	if S == 0 {
		goto h
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ds
	bD = Fn10003(m, b+2288)
	a = m.M
	if bD == 0 {
		goto h
	}
	goto g
s:
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dC
	Fn10157(m, b+2704, b+2224, 46288, 4300728)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = dE
	goto t
c:
	hN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = e
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = am
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eN
	Fn10157(m, b+2704, b+1600, 128816, 4301376)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = y
	Fn10157(m, b+2704, b+1584, 110752, 4301448)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = A
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eR
	Fn9870(m, b+2608, b+1568, b+1552, b+1536)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(an+-1) {
		goto y
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = e
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hP = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = av
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eZ
	Fn10157(m, b+3072, b+1424, 128816, 4301664)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aw
	Fn10157(m, b+3040, b+1408, 189128, 4301736)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = e1
	cj = 2
	H = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	r = H * 12
	h = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(ck) <= uint32(h) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = h + I
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	cm = 72
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(h)>>4)))) = uint8(cm)
	g = h
A:
	J = 0
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	i = co + g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = e
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ay
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e2
	Fn10157(m, b+2976, b+1392, 128816, 4301808)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = az
	Fn10157(m, b+2928, b+1376, 189064, 4301880)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = e4
	Fn9120(m, b+2896, 2)
	a = m.M
	hR = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	j = f + base.I32_trunc_sat_f64_u(hR)
	cr = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cr)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 0
	cs = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cs)
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	if K != 0 {
		goto B
	}
	ct = Fn10115(m, 474640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(ct)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aB
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e7
	Fn9394(m, b+2704, b+1360, 2291208, b+1344)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
C:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fd
	Fn9870(m, b+2560, b+1328, b+1312, b+1296)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ff
	Fn10112(m, g, 0, b+1280)
	a = m.M
	hS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = hS
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aC
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fg
	Fn10157(m, b+2864, b+1264, 128816, 4301952)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fi
	Fn10157(m, b+2848, b+1248, 189064, 4302024)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn9120(m, b+2832, 2)
	a = m.M
	hT = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	k = f + base.I32_trunc_sat_f64_u(hT)
	cy = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cy)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 0
	cz = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cz)
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if L != 0 {
		goto D
	}
	cA = Fn10115(m, 474664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(cA)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aD
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fl
	Fn9394(m, b+2704, b+1232, 2291280, b+1216)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
E:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fr
	Fn9870(m, b+2528, b+1200, b+1184, b+1168)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ft
	Fn10112(m, g, 1, b+1152)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(g)
	s = Fn10106(m, 0, 2)
	a = m.M
	hU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = hU
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aE
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fu
	Fn10157(m, b+2784, b+1136, 128816, 4302096)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fw
	Fn10157(m, b+2768, b+1120, 183536, 4302168)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aF
	aG = 4687005588587020288
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aF
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fA
	Fn9870(m, b+2512, b+1104, b+1088, b+1072)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fC
	Fn10112(m, s, 0, b+1056)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(s)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aH
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fJ
	Fn9876(m, b+2704, b+1040, b+1024, b+1008, b+992)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fL
F:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fN
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aI+-1) {
		goto G
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l5)))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto m
	}
n:
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aX+-1) {
		goto H
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l6)))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto o
	}
p:
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	if da != 0 {
		goto I
	}
	db = Fn10115(m, 475048)
	a = m.M
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(db)
	dc = Fn10115(m, 475088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(dc)
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g8
	Fn9552(m, b+2704, b+272)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a7 = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hc
	Fn9136(m, b+2704, b+256, b+240, b+224, 0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = he
	Fn9552(m, b+2704, b+208)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, _consts[9])) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, _consts[10])) = hg
I:
	hY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = hY
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hh
	Fn10157(m, b+2704, b+192, 125840, 4302816)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn10157(m, b+3168, b+176, 133880, 4302888)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	Fn10157(m, b+3136, b+160, 317152, 4302960)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hj
	hk = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hk
	hl = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hn
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = q
	ho = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hr
	Fn9870(m, b+2704, b+144, b+128, b+112)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bf
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hz
	Fn9933(m, b+2704, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hB
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dl == 0 {
		goto J
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hF
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = e
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = X
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dQ
	Fn10157(m, b+3088, b+2096, 128816, 4300944)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Y
	Fn10157(m, b+3056, b+2080, 110752, 4301016)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aa
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dU
	Fn9870(m, b+2672, b+2064, b+2048, b+2032)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(ac+-1) {
		goto K
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto q
	}
	goto c
v:
	if W == 0 {
		goto d
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dP
	bM = Fn10003(m, b+2112)
	a = m.M
	if bM != 0 {
		goto e
	}
	goto d
q:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dY
	Fn10157(m, b+3024, b+2000, 127112, 4301088)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if bS != 72 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	hL = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	bT = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(hL))))
	bm = base.F64_convert_i32_u(bT)
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = bm
	bo = bm
M:
	if base.F64_ne(bo, float64(0)) != 0 {
		goto c
	}
	goto e
K:
	if ac == 0 {
		goto c
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dW
	bQ = Fn10003(m, b+2016)
	a = m.M
	if bQ == 0 {
		goto c
	}
	goto q
N:
	if base.I32_wrap_i64(ad) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bn) != 0 {
		goto c
	}
	goto e
L:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d0
	Fn9872(m, b+3008, b+1984)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if ad != 1 {
		goto N
	}
	bo = bn
	goto M
i:
	bW = *(*int32)(unsafe.Add(a, _consts[11]))
	if bW != 0 {
		goto O
	}
	bX = Fn10115(m, 474576)
	a = m.M
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(bX)
	bY = Fn10115(m, 474608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = x
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d3
	Fn9552(m, b+2704, b+1952)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	af = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ag
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d7
	Fn9136(m, b+2704, b+1936, b+1920, b+1904, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d9
	Fn9552(m, b+2704, b+1888)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, _consts[11])) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, _consts[12])) = eb
O:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = e
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ah
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ec
	Fn10157(m, b+2704, b+1872, 125840, 4301160)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ai
	Fn10157(m, b+3072, b+1856, 133880, 4301232)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ak
	Fn10157(m, b+3040, b+1840, 317152, 4301304)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = l
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ef
	eg = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ei = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eh
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ek
	Fn9870(m, b+2976, b+1824, b+1808, b+1792)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = es
	Fn9876(m, b+2960, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 0 {
		goto P
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ew
	Fn10004(m, l0, b+1712, b+1696)
	a = m.M
	goto b
w:
	if ae == 0 {
		goto j
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d2
	bV = Fn10003(m, b+1968)
	a = m.M
	if bV == 0 {
		goto j
	}
	goto i
P:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ey
	goto b
x:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eM
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = e
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ao
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eU
	Fn10157(m, b+3072, b+1504, 128816, 4301520)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ap
	Fn10157(m, b+3040, b+1488, 183536, 4301592)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = as
	at = 4687005588587020288
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ar
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eW
	Fn9870(m, b+2704, b+1472, b+1456, b+1440)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = eY
	goto F
y:
	if an == 0 {
		goto l
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eT
	cd = Fn10003(m, b+1520)
	a = m.M
	if cd == 0 {
		goto l
	}
	goto k
z:
	cn = Fn10019(m, I, 72)
	a = m.M
	g = cn
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(K)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(L)
	goto E
m:
	cI = *(*int32)(unsafe.Add(a, _consts[13]))
	if cI != 0 {
		goto Q
	}
	cJ = Fn10115(m, 474808)
	a = m.M
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(cJ)
	cK = Fn10115(m, 474856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(cK)
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = C
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fQ
	Fn9552(m, b+2704, b+960)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aJ = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aK
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fU
	Fn9136(m, b+2704, b+944, b+928, b+912, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fW
	Fn9552(m, b+2704, b+896)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, _consts[13])) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, _consts[14])) = fY
Q:
	hV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = hV
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aL
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fZ
	Fn10157(m, b+2704, b+880, 125840, 4302240)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aM
	Fn10157(m, b+3168, b+864, 133880, 4302312)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aO
	Fn10157(m, b+3136, b+848, 317152, 4302384)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = e
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = f1
	f2 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = f2
	f3 = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aQ
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f8
	Fn10157(m, b+2704, b+832, 128816, 4302456)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = D
	Fn10157(m, b+2992, b+816, 183536, 4302528)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aR = 4691902401060274176
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aT
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ga
	Fn9870(m, b+2960, b+800, b+784, b+768)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = o
	gb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	gc = *(*int64)(unsafe.Add(a, uint32(l7)))
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ge
	Fn9870(m, b+2704, b+752, b+736, b+720)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aW
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aW
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gp
	Fn9924(m, b+2912, b+704, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cW == 0 {
		goto R
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gt
	Fn10004(m, l0, b+608, b+592)
	a = m.M
	goto b
G:
	if aI == 0 {
		goto n
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fP
	cH = Fn10003(m, b+976)
	a = m.M
	if cH == 0 {
		goto n
	}
	goto m
R:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gv
	goto b
o:
	cY = *(*int32)(unsafe.Add(a, _consts[15]))
	if cY != 0 {
		goto S
	}
	cZ = Fn10115(m, 474928)
	a = m.M
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(cZ)
	c0 = Fn10115(m, 474968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(c0)
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gy
	Fn9552(m, b+2704, b+560)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aY = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gC
	Fn9136(m, b+2704, b+544, b+528, b+512, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gE
	Fn9552(m, b+2704, b+496)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, _consts[15])) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, _consts[16])) = gG
S:
	hX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = hX
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gH
	Fn10157(m, b+2704, b+480, 125840, 4302600)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a1
	Fn10157(m, b+3168, b+464, 133880, 4302672)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	Fn10157(m, b+3136, b+448, 317152, 4302744)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gJ
	gK = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gK
	gL = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gN
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = p
	gO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gR
	Fn9870(m, b+2704, b+432, b+416, b+400)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = a6
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a6
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gZ
	Fn9933(m, b+2704, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = g1
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 0 {
		goto T
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g5
	Fn10004(m, l0, b+304, b+288)
	a = m.M
	goto b
H:
	if aX == 0 {
		goto p
	}
	gw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gx
	cX = Fn10003(m, b+576)
	a = m.M
	if cX == 0 {
		goto p
	}
	goto o
T:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g7
	goto b
J:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hH
	goto b
}
func Fn3040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bf, a, bg, bh, e, j, bi, bj, bk, A, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var k, cc, cd, ce, cf, cg, l, ch, ci, cj, ck, cl, C, f, D, u int32
	var cm, cn, co, E, cp, cq, cr, cs, F, g, G, v, ct, cu, cv, H int32
	var cw, cx, cy, cz, I, w, cA, cB, J, K, L, cC, N, cD, cE, cF int32
	var O, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX int32
	var d, P, cY, Q, R, cZ, c0, c1, c2, S, T, c3, c4, U, V, W int64
	var c5, c6, c7, c8, c9, X, n, da, db, dc, dd, de, df, dg, dh, di int64
	var Y, dj, dk, Z, aa, dl, dm, ab, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, ac, dw, dx, dy, dz, dA, ad, o, dB, dC, dD, dE, dF, dG, dH int64
	var ae, dI, dJ, dK, x, y, dL, dM, dN, dO, af, ag, ah, ai, aj, dP int64
	var ak, al, dQ, dR, am, dS, dT, dU, dV, dW, dX, dY, an, p, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, ao, d8, d9, ap, aq, ea, eb, ar, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, as, en, eo, ep, eq, er int64
	var es, et, at, q, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, h, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, au int64
	var av, fa, aw, fb, fc, fd, fe, ff, fg, fh, i, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, ax, ay, fA int64
	var az, fB, fC, fD, fE, fF, aA, aB, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var aC, fO, fP, fQ, r, fR, aD, aE, fS, aF, fT, fU, fV, fW, fX, fY int64
	var fZ, f0, f1, s, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, aG, gc int64
	var gd, aH, aI, ge, aJ, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var aK, aL, gr, gs, gt, gu, gv, gw, t, gx, gy, gz, gA, gB, gC, gD int64
	var gE, aM, gF, gG, gH, aN, gI, gJ, gK, gL, gM, gN, gO, aO, aP, aQ int64
	var aR, aS, aT, gP, gQ, gR, gS, aU, aV, gT, gU, gV, gW int64
	var aW, gX, gY, aX, aY, aZ, a0, a1, a2, a3, gZ, g0, a4, a5, a6, a7 float64
	var a8, a9, ba, c, g1, g2, g3, g4, g5, g6, g7, bb, bc, g8, bd, be float64
	var z float64
	_, _ = cc, ch
	bf = m.G0
	a = bf - 4320
	m.G0 = a
	if 33030144 <= uint32(a+2272) {
		goto m
	}
	bg = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bg-(a+2272)) < 131073 {
		goto m
	}
	Fn8678(m, a+2272)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = d
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(l0))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 37
	aW = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = aW
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	j = e + l1
	P = int64(*(*uint8)(unsafe.Add(b, uint32(j)+32)))
	gX = *(*float64)(unsafe.Add(b, uint32(j)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = gX
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = P
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cY
	Fn10157(m, a+2208, a+1744, 317072, 4285248)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = R
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c2
	Fn9870(m, a+2176, a+1728, a+1712, a+1696)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = S
	T = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = S
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c4
	Fn9888(m, a+2160, a+1680, a+1664)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(a)+2168))
	if A == 81 {
		goto E
	}
	if A != 72 {
		goto F
	}
	gY = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	bl = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(gY))+12))
	if bl == 0 {
		goto G
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = U
	Fn10157(m, a+2112, a+1504, 129848, 4285320)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(b, _consts[17]))
	if bn != 0 {
		aX = float64(87768)
		goto H
	}
	bo = Fn9350(m)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aX = base.F64_convert_i32_u(bo)
H:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = aX
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = W
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = W
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c9
	Fn9870(m, a+2144, a+1488, a+1472, a+1456)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
I:
	df = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dg
n:
	ae = int64(*(*uint8)(unsafe.Add(b, uint32(j)+32)))
	gZ = *(*float64)(unsafe.Add(b, uint32(j)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = aW
	dI = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ae
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dK
	Fn10157(m, a+2032, a+1328, 317072, 4285464)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = x
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = x
	dN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = dO
	Fn9870(m, a+2032, a+1312, a+1296, a+1280)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ag
	ah = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = af
	Fn9888(m, a+2032, a+1264, a+1248)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aj
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = dP
	B = base.I32_wrap_i64(aj)
	if B == 81 {
		goto J
	}
	if B != 72 {
		goto K
	}
	g0 = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	bN = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(g0))+12))
	if bN == 0 {
		goto L
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ak
	Fn10157(m, a+2032, a+1088, 129848, 4285536)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dR
	bP = *(*int32)(unsafe.Add(b, _consts[17]))
	if bP != 0 {
		a4 = float64(87768)
		goto M
	}
	bQ = Fn9350(m)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a4 = base.F64_convert_i32_u(bQ)
M:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = a4
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = am
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = am
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dW
	Fn9870(m, a+2032, a+1072, a+1056, a+1040)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dY
N:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(l0))) = d5
o:
	eB = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eC
	k = *(*int32)(unsafe.Add(b, uint32(a)+2264))
	cc = base.B2i32(k != 72)
	c = float64(0)
O:
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = c
	if k != 72 {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 1
	g1 = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	cd = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(g1))))
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(cd)
Q:
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if eF != 1 {
		goto R
	}
	g2 = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	if base.F64_lt(c, g2) != 0 {
		goto p
	}
b:
	J = 0
	K = Fn10106(m, J, 2)
	b = m.M
	L = e + K
	*(*int32)(unsafe.Add(b, uint32(L))) = J
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = c
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aC
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fQ
	Fn9877(m, a+2032, a+528, a+512)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = r
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fR
	if r == 0 {
		goto q
	}
	g8 = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	N = base.I32_trunc_sat_f64_u(g8)
	if r != 7 {
		goto S
	}
	if N == 0 {
		goto q
	}
S:
	cD = 0
	cE = *(*int32)(unsafe.Add(b, _consts[18]))
	cF = Fn10113(m, cE+3931, cD)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(cF)
	O = base.I32_wrap_i64(r)
	if O == 81 {
		goto T
	}
	if O != 72 {
		goto U
	}
	cG = *(*int32)(unsafe.Add(b, uint32(e+N)+12))
	if cG == 0 {
		goto V
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aD
	Fn10157(m, a+2032, a+352, 97256, 4285680)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fS
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aF
	fT = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fZ
	Fn9870(m, a+2032, a+336, a+320, a+304)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = f1
W:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = f9
r:
	z = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = z
	aM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aM
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gH
	Fn9212(m, a+2032, a+176, a+160)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = c
	aN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aN
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gK
	Fn9877(m, a+1792, a+144, a+128)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gO
	Fn9212(m, a+2032, a+112, a+96)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = z
	cU = *(*int32)(unsafe.Add(b, uint32(L)+12))
	if cU == 0 {
		goto X
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aO
	Fn10157(m, a+2128, a+80, 97264, 4285824)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aR
	aS = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aQ
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gQ
	Fn9870(m, a+2032, a+64, a+48, a+32)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gS
Y:
	m.G0 = a + 4320
	return
a:
	return
s:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dH
	goto n
d:
	bG = *(*int32)(unsafe.Add(b, _consts[17]))
	if bG != 0 {
		a3 = float64(87768)
		goto Z
	}
	bH = Fn9350(m)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	a3 = base.F64_convert_i32_u(bH)
Z:
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = a3
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ad
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = o
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = o
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dD
	Fn9052(m, a+2032, a+1552, a+1536, a+1520)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dF
	goto s
F:
	du = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dv
	Fn10157(m, a+2096, a+1392, 129848, 6242280)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(b, _consts[17]))
	if bC != 0 {
		a2 = float64(87768)
		goto aa
	}
	bD = Fn9350(m)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	a2 = base.F64_convert_i32_u(bD)
aa:
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = a2
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ac
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ac
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dA
	Fn9870(m, l0, a+1376, a+1360, a+1344)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto n
E:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = di
	Fn8778(m, a+2000, a+1648)
	b = m.M
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if 1 < uint64(Y+-1) {
		goto ab
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto t
	}
	goto d
G:
	br = *(*int32)(unsafe.Add(b, _consts[17]))
	if br != 0 {
		aY = float64(87768)
		goto ac
	}
	bs = Fn9350(m)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aY = base.F64_convert_i32_u(bs)
ac:
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = aY
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = X
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = n
	da = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = n
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dc
	Fn8724(m, a+2032, a+1440, a+1424, a+1408)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = de
	goto I
t:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = Z
	Fn10157(m, a+2032, a+1616, 129848, 4285392)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dm
	bx = *(*int32)(unsafe.Add(b, _consts[17]))
	if bx != 0 {
		a1 = float64(87768)
		goto ad
	}
	by = Fn9350(m)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	a1 = base.F64_convert_i32_u(by)
ad:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = a1
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ab
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ab
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dr
	Fn9870(m, a+2032, a+1600, a+1584, a+1568)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dt
	goto s
ab:
	if Y == 0 {
		goto d
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dk
	bv = Fn10003(m, a+1632)
	b = m.M
	if bv == 0 {
		goto d
	}
	goto t
u:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eA
	goto o
e:
	b8 = *(*int32)(unsafe.Add(b, _consts[17]))
	if b8 != 0 {
		ba = float64(87768)
		goto ae
	}
	b9 = Fn9350(m)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ba = base.F64_convert_i32_u(b9)
ae:
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = ba
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = at
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = q
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = q
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ew
	Fn9052(m, a+2032, a+1136, a+1120, a+1104)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ey
	goto u
K:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ek
	Fn10157(m, a+2032, a+976, 129848, 6242352)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = em
	b4 = *(*int32)(unsafe.Add(b, _consts[17]))
	if b4 != 0 {
		a9 = float64(87768)
		goto af
	}
	b5 = Fn9350(m)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a9 = base.F64_convert_i32_u(b5)
af:
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = a9
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = as
	en = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = as
	er = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = er
	Fn9870(m, a+2032, a+960, a+944, a+928)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(l0))) = et
	goto o
J:
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d7
	Fn8778(m, a+1936, a+1232)
	b = m.M
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if 1 < uint64(ao+-1) {
		goto ag
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto v
	}
	goto e
L:
	bT = *(*int32)(unsafe.Add(b, _consts[17]))
	if bT != 0 {
		a5 = float64(87768)
		goto ah
	}
	bU = Fn9350(m)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a5 = base.F64_convert_i32_u(bU)
ah:
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = a5
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = an
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = p
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = p
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = d1
	Fn8724(m, a+2032, a+1024, a+1008, a+992)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = d3
	goto N
v:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ap
	Fn10157(m, a+2032, a+1200, 129848, 4285608)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = eb
	bZ = *(*int32)(unsafe.Add(b, _consts[17]))
	if bZ != 0 {
		a8 = float64(87768)
		goto ai
	}
	b0 = Fn9350(m)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a8 = base.F64_convert_i32_u(b0)
ai:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = a8
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ar
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ar
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eg
	Fn9870(m, a+2032, a+1184, a+1168, a+1152)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ei
	goto u
ag:
	if ao == 0 {
		goto e
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d9
	bX = Fn10003(m, a+1216)
	b = m.M
	if bX == 0 {
		goto e
	}
	goto v
P:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eE
	Fn9872(m, a+2224, a+912)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto Q
c:
	c = base.F64_add(c, float64(1))
	goto O
p:
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = c
	l = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	ch = base.B2i32(l != 72)
	if l != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = 1
	g3 = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	ci = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(g3))))
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(ci)
ak:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if eM != 1 {
		goto w
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if eN != 1 {
		goto w
	}
	g4 = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	g5 = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	if base.F64_lt(g4, g5) != 0 {
		goto x
	}
	goto b
R:
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eJ
	cf = Fn10149(m, a+896, a+880)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != -1 {
		goto b
	}
	goto p
aj:
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eL
	Fn9872(m, a+2192, a+864)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto ak
x:
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = c
	if k != 72 {
		goto al
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto y
	}
	f = base.I32_trunc_sat_f64_u(c)
am:
	if 2147483646 < uint32(f) {
		goto z
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto z
	}
	g6 = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	D = base.I32_trunc_sat_f64_u(g6)
	u = e + D
	cm = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(cm) <= uint32(f) {
		goto f
	}
	cn = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(cn) <= uint32(f) {
		goto f
	}
	co = *(*int32)(unsafe.Add(b, uint32(u)+4))
	h = *(*int64)(unsafe.Add(b, uint32(e+co+f<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = h
g:
	av = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = av
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = fa
	if base.I32_wrap_i64(av) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(D)
	aw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aw
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fb
	Fn9424(m, a+2032, a+720, f)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = fd
ao:
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ff
h:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = c
	if l != 72 {
		goto ap
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto A
	}
	g = base.I32_trunc_sat_f64_u(c)
aq:
	if 2147483646 < uint32(g) {
		goto B
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto B
	}
	g7 = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	G = base.I32_trunc_sat_f64_u(g7)
	v = e + G
	ct = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(ct) <= uint32(g) {
		goto i
	}
	cu = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(cu) <= uint32(g) {
		goto i
	}
	cv = *(*int32)(unsafe.Add(b, uint32(v)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+cv+g<<3)))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = i
j:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ay
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = fA
	if base.I32_wrap_i64(ay) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_u(G)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = az
	fB = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fB
	Fn9424(m, a+2032, a+608, g)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = fD
as:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fF
k:
	aA = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	bb = *(*float64)(unsafe.Add(b, uint32(l0)))
	bc = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if aB != 1 {
		goto at
	}
	if aA != 1 {
		goto b
	}
	if base.F64_eq(bc, bb) != 0 {
		goto c
	}
	goto b
w:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eR
	ck = Fn10149(m, a+848, a+832)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != -1 {
		goto b
	}
	goto x
f:
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = au
	goto g
al:
	if k&-129 != 67 {
		goto au
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = e1
	Fn9060(m, a+2032, a+784, a+768)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = e3
	goto h
y:
	if base.F64_gt(c, float64(0)) != 0 {
		goto av
	}
	C = 0
aw:
	f = C
	goto am
av:
	C = -1
	goto aw
z:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eV
	Fn9878(m, a+2032, a+752, a+736)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = eX
	goto h
an:
	if h&4398046511104 != 0 {
		E = a + 2032
		*(*int64)(unsafe.Add(b, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
au:
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e7
	Fn9878(m, a+2032, a+816, a+800)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = e9
	goto h
i:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ax
	goto j
ap:
	if l&-129 != 67 {
		goto ax
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fr
	Fn9060(m, a+2032, a+672, a+656)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ft
	goto k
A:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ay
	}
	F = 0
az:
	g = F
	goto aq
ay:
	F = -1
	goto az
B:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = fl
	Fn9878(m, a+2032, a+640, a+624)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fn
	goto k
ar:
	if i&4398046511104 != 0 {
		H = a + 2032
		*(*int64)(unsafe.Add(b, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
ax:
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = fx
	Fn9878(m, a+2032, a+704, a+688)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fz
	goto k
at:
	I = base.I32_wrap_i64(aA)
	w = base.I32_wrap_i64(aB)
	if w&-129 != 67 {
		goto aA
	}
	if I&-129 == 67 {
		goto aB
	}
aA:
	if w != I {
		goto b
	}
	if w != 4 {
		goto aC
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fJ
	cA = Fn10146(m, a+592, a+576)
	b = m.M
	if cA == 0 {
		goto c
	}
	goto b
aC:
	if base.I32_trunc_sat_f64_u(bc) == base.I32_trunc_sat_f64_u(bb) {
		goto c
	}
	goto b
aB:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fN
	cB = Fn10130(m, a+560, a+544)
	b = m.M
	if cB == 0 {
		goto b
	}
	goto c
C:
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = gE
	goto r
l:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = t
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = t
	Fn9106(m, a+2032, a+400, a+384, a+368)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = gC
	goto C
q:
	Fn10017(m, 42, 97192)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gq
	Fn10157(m, a+2032, a+240, 97256, 6242424)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aK
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gu
	Fn9870(m, a+2032, a+224, a+208, a+192)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = gw
	goto r
T:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gb
	Fn8778(m, a+1856, a+496)
	b = m.M
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	if 1 < uint64(aG+-1) {
		goto aD
	}
	bd = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto D
	}
	goto l
V:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = s
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = s
	Fn8733(m, a+2032, a+288, a+272, a+256)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = f7
	goto W
D:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aH
	Fn10157(m, a+2032, a+464, 97256, 4285752)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ge
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aJ
	gf = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gl
	Fn9870(m, a+2032, a+448, a+432, a+416)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = gn
	goto C
aD:
	if aG == 0 {
		goto l
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gd
	cK = Fn10003(m, a+480)
	b = m.M
	if cK == 0 {
		goto l
	}
	goto D
X:
	aU = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aV
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gU
	*(*int64)(unsafe.Add(b, uint32(a))) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aV
	Fn9192(m, a+2032, a+16, a)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gW
	goto Y
}
func Fn5692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cv, b, cw, cx, d, af, z, n, cy, ag, ah, J, ai, cz, cA, cB int32
	var aj, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, ak int32
	var K, al, e, am, cQ, cR, an, cS, L, cT, cU, cV, ao, ap, cW, cX int32
	var A, h, cY, cZ, c0, aq, N, g, ar, c1, c2, as, c3, O, c4, c5 int32
	var c6, at, c7, c8, w, c9, da, db, dc, dd, de, df, dg, dh, di, au int32
	var i, av, dj, dk, dl, dm, dn, aw, j, ax, do, dp, C, D, ay, az int32
	var dq, dr, aA, ds, dt, du, dv, dw, aB, P, f, aC, dx, dy, aD, dz int32
	var Q, dA, dB, dC, aE, aF, dD, dE, dF, o, B, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, aG, k, aH int32
	var dY, dZ, d0, d1, d2, d3, aI, l, aJ, d4, d5, E, F, aK, d6, aL int32
	var d7 int32
	var c, aM, R, d8, d9, ea, eb, aN, aO, ec, ed, ee, ef, G, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, aP, eq, er, es, et, eu, ev, S int64
	var T, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aQ, aR, eG, eH, eI int64
	var eJ, H, eK, eL, eM, eN, eO, eP, eQ, eR, aS, aT, aU, aV, eS, eT int64
	var aW, aX, x, aY, aZ, a0, a1, eU, eV, eW, eX, y, p, eY, eZ, q int64
	var a2, a3, e0, e1, a4, a5, e2, a6, e3, I, a7, e4, e5, U, V, W int64
	var a8, a9, ba, e6, e7, bb, bc, r, e8, e9, fa, fb, s, bd, be, fc int64
	var fd, bf, bg, fe, bh, ff, X, Y, bi, bj, fg, fh, bk, bl, fi, fj int64
	var fk, fl, Z, bm, bn, bo, bp, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, bq, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, br, fR, fS, fT, fU, fV, bs, fW, fX int64
	var fY, fZ, f0, t, f1, f2, f3, f4, f5, aa, f6, f7, f8, f9, ga, ab int64
	var bt, bu, bv, gb, gc, bw, bx, u, gd, ge, v, by, bz, gf, gg, gh int64
	var gi, gj, bA, bB, gk, bC, gl, gm, gn, bD, bE, gp, gq, bF, gr, gs int64
	var bG, bH, bI, bJ, gt, gu, gv, gw, bK, bL, bM, bN, gx, gy, gz, gA int64
	var gB, gC, gD, gE, bO, bP, bQ, bR, gF, gG, gH, gI, bS, gJ, gK, gL int64
	var gM, bT, bU, bV, bW, ac, bX, bY, bZ, b0, gN, gO, gP, gQ, b1, b2 int64
	var b3, b4, b5, gR, gS, gT, b6, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, b7, b8, b9, ca, cb, cc, g7, g8, g9, ha, hb, hc int64
	var cd, hd, he, hf, hg, hh, ce, hi, hj, hk, hl, hm, cf, hn, ho, hp int64
	var hq, hr int64
	var hs, ht, cg, ch, hu, hv, hw, ci, cj, hx, hy, hz, ck, cl, ad, hA float64
	var hB, hC, hD, hE, hF, hG, cm, cn, hH, hI, co, cp, hJ, cq, cr, cs float64
	var ct, ae, cu, hK, hL, hM, hN, hO, hP float64
	cv = m.G0
	b = cv - 4496
	m.G0 = b
	if 33030144 <= uint32(b+2448) {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cw-(b+2448)) < 131073 {
		goto x
	}
	Fn8678(m, b+2448)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
x:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	af = 3
	z = Fn10114(m, l1, af)
	a = m.M
	n = d + z
	hs = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = hs
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+48)) = uint8(aM)
	if uint32(base.I32_wrap_i64(aM)) < uint32(af) {
		goto G
	}
	Fn10056(m, z)
	a = m.M
G:
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(cy)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4607182418800017408
	ag = 0
	ah = Fn10106(m, ag, 2)
	a = m.M
	J = d + ah
	*(*int32)(unsafe.Add(a, uint32(J))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(ah)
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if R == 0 {
		goto y
	}
	ht = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = base.I32_trunc_sat_f64_u(ht)
	if R != 7 {
		goto H
	}
	if ai == 0 {
		goto y
	}
H:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[18]))
	cB = Fn10113(m, cA+8436, cz)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(cB)
	aj = base.I32_wrap_i64(R)
	if aj == 81 {
		goto I
	}
	if aj != 72 {
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d+ai)+12))
	if cC == 0 {
		goto K
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eb
	Fn10157(m, b+2336, b+1536, 97256, 5103528)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aO
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ec
	Fn9870(m, b+2368, b+1520, b+1504, b+1488)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
L:
	em = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = en
z:
	aS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aT
	aU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aU
	aV = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aU
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eT
	Fn8869(m, b+2416, b+1360, b+1344, b+1328)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aW = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aW
	aX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aX
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = x
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = x
	Fn8869(m, b+2096, b+1312, b+1296, b+1280)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	hu = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = hu
	if uint32(base.I32_wrap_i64(aZ)) < 3 {
		goto M
	}
	Fn10056(m, z)
	a = m.M
M:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a0
	hv = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if a1 == 72 {
		goto N
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eV
	Fn9115(m, b+2400, b+1264)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eX
	Fn10116(m, b+1248)
	a = m.M
N:
	ak = base.I32_trunc_sat_f64_u(hv)
	K = d + ak
	al = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	y = 0
	e = 0
b:
	if a1 != 72 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if am <= e {
		goto d
	}
	if uint32(am) <= uint32(e) {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cQ) <= uint32(e) {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+cR+e<<3)))
	if p == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = p
f:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a5
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e2
	if base.I32_wrap_i64(a5) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(ak)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a6
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e3
	Fn9424(m, b+2352, b+1200, e)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
Q:
	A = b + 2352
	h = e + 1
g:
	I = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = I
	a7 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = I
	if I == 0 {
		goto A
	}
	if I != 7 {
		goto R
	}
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(hx) == 0 {
		goto A
	}
R:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e5
	Fn10157(m, b+2096, b+1184, 3152, 5103672)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = U
	Fn10157(m, b+2096, b+1168, 589752, 5103744)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = W
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a8
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a8
	ba = W & 4294967295
	if ba == 72 {
		goto S
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e7
	Fn9115(m, b+2096, b+1152)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bb
	Fn10116(m, b+1136)
	a = m.M
S:
	hy = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	aq = base.I32_trunc_sat_f64_u(hy)
	N = d + aq
	g = 0
h:
	if ba != 72 {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if ar <= g {
		goto i
	}
	if uint32(ar) <= uint32(g) {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(c1) <= uint32(g) {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+c2+g<<3)))
	if r == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(r) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = r
k:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bg
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fe
	if base.I32_wrap_i64(bg) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aq)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bh
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ff
	Fn9424(m, b+2256, b+1088, g)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
V:
	w = g + 1
l:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	Fn10157(m, b+2096, b+1072, 139696, 5103816)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bi
	da = Fn10129(m, b+1056, 604472, 18)
	a = m.M
	if da == 0 {
		goto W
	}
	aA = 1
	t = 7
X:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if f1 != 0 {
		goto Y
	}
	hG = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.I32_trunc_sat_f64_u(hG) == 0 {
		goto Z
	}
Y:
	Fn10117(m)
	a = m.M
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f3
	Fn9116(m, b+2096, b+1040)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
Z:
	if aA == 0 {
		goto aa
	}
	aL = 1
	cf = t
ab:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if hn != 0 {
		goto ac
	}
	hP = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(hP) == 0 {
		goto ad
	}
ac:
	Fn10117(m)
	a = m.M
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hp
	Fn9116(m, b+2096, b+320)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
ad:
	if aL == 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
af:
	m.G0 = b + 4496
	return
a:
	return
B:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eR
	goto z
m:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = H
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = H
	Fn9106(m, b+2096, b+1584, b+1568, b+1552)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eP
	goto B
y:
	Fn10017(m, 42, 97192)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eF
	Fn10157(m, b+2288, b+1424, 97256, 6278136)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aR
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eG
	Fn9870(m, b+2384, b+1408, b+1392, b+1376)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto z
I:
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ep
	Fn8778(m, b+2064, b+1680)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(aP+-1) {
		goto ag
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto C
	}
	goto m
K:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = G
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = G
	Fn8733(m, b+2096, b+1472, b+1456, b+1440)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = el
	goto L
C:
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ev
	Fn10157(m, b+2096, b+1648, 97256, 5103600)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = S
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ez
	Fn9870(m, b+2096, b+1632, b+1616, b+1600)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eB
	goto B
ag:
	if aP == 0 {
		goto m
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = er
	cG = Fn10003(m, b+1664)
	a = m.M
	if cG == 0 {
		goto m
	}
	goto C
d:
	aL = 0
	cf = 0
	goto ab
e:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = a4
	goto f
O:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eZ
	Fn9207(m, b+2320, b+1232)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	L = d + base.I32_trunc_sat_f64_u(hw)
	cT = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(cT) < 3 {
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(cU) <= 2 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+cV)+16))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = q
o:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(a3+-1) {
		goto ai
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto d
	}
	A = b + 2320
	h = e
	goto g
P:
	if p&4398046511104 != 0 {
		an = b + 2096
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
n:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = a2
	goto o
ah:
	if q&4398046511104 != 0 {
		ao = b + 1936
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
ai:
	ap = b + 2320
	if a3 == 0 {
		A = ap
		h = e
		goto g
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e1
	cW = Fn10003(m, b+1216)
	a = m.M
	if cW != 0 {
		goto d
	}
	A = ap
	h = e
	goto g
i:
	aA = 0
	t = y
	goto X
A:
	Fn10017(m, 42, 96968)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bf
	goto k
T:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e9
	Fn9207(m, b+2096, b+1120)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fb
	hz = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	O = d + base.I32_trunc_sat_f64_u(hz)
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(c4) < 3 {
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(c5) <= 2 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+c6)+16))
	if s == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(s) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = s
q:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(be+-1) {
		goto ak
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto i
	}
	w = g
	goto l
U:
	if r&4398046511104 != 0 {
		as = b + 2096
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto k
p:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bd
	goto q
aj:
	if s&4398046511104 != 0 {
		at = b + 1904
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto q
ak:
	if be == 0 {
		w = g
		goto l
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fd
	c7 = Fn10003(m, b+1104)
	a = m.M
	if c7 != 0 {
		goto i
	}
	w = g
	goto l
W:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fh
	Fn10157(m, b+2096, b+304, 139696, 5103888)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	dc = Fn10129(m, b+288, 605104, 12)
	a = m.M
	if dc == 0 {
		g = w
		goto h
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fj
	Fn10157(m, b+2240, b+272, 368, 5104104)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fl
	Fn5693(m, b+2096, z, b+256)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	df = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if df == 0 {
		goto al
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bn
	bo = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	Fn9303(m, b+2208, b+240, b+224, -378767545)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fn
	Fn10157(m, b+2192, b+208, 368, 5104176)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fr
	Fn10157(m, b+2160, b+192, 594416, 5104248)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ft
	au = 3
	Fn9120(m, b+2128, au)
	a = m.M
	hA = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	i = d + base.I32_trunc_sat_f64_u(hA)
	hB = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = hB
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = ad
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(fu)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(Z)
	hC = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = hC
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(fv)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if av != 0 {
		goto am
	}
	dj = Fn10115(m, 674088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(dj)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fy
	Fn9394(m, b+2096, b+176, 2429088, b+160)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
an:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fE
	Fn9870(m, b+2096, b+144, b+128, b+112)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fG
	g = w
	goto h
al:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fI
	Fn10157(m, b+2224, b+96, 368, 5104320)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = ad
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fM
	Fn10157(m, b+2176, b+80, 594416, 5104392)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	hD = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	aw = 3
	Fn9120(m, b+2096, aw)
	a = m.M
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fP
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	j = d + base.I32_trunc_sat_f64_u(hE)
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = hF
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(fQ)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(fN)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ad
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = hD
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if ax != 0 {
		goto ao
	}
	do = Fn10115(m, 674128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(do)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fT
	Fn9394(m, b+2096, b+64, 2429160, b+48)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
ap:
	C = Fn10049(m, al, 72)
	a = m.M
	D = d + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	ay = 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + ay
	az = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = az
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fV
	Fn10109(m, C, az, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(C)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b))) = fY
	Fn9301(m, b+2096, b+ay, b)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f0
	g = w
	goto h
am:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(av)
	goto an
ao:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ax)
	goto ap
aa:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f5
	Fn10157(m, b+2096, b+1024, 164720, 5104464)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aa
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = f6
	if 1 < uint64(aa+-1) {
		goto aq
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) != 1 {
		y = t
		e = h
		goto b
	}
ar:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ga
	Fn10157(m, b+2096, b+992, 164720, 5104536)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ab
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bt
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bt
	bv = ab & 4294967295
	if bv == 72 {
		goto as
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gc
	Fn9115(m, b+2096, b+976)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bw
	Fn10116(m, b+960)
	a = m.M
as:
	hH = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	aB = base.I32_trunc_sat_f64_u(hH)
	P = d + aB
	f = 0
c:
	if bv != 72 {
		goto at
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if aC <= f {
		goto r
	}
	if uint32(aC) <= uint32(f) {
		goto s
	}
	dx = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(dx) <= uint32(f) {
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(P)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+dy+f<<3)))
	if u == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(u) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = u
t:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bB
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gk
	if base.I32_wrap_i64(bB) != 0 {
		goto av
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(aB)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bC
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gl
	Fn9424(m, b+2096, b+896, f)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gn
av:
	o = f + 1
	B = b + 2240
u:
	bD = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bD
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gq
	Fn8778(m, b+1792, b+880)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(bF+-1) {
		goto aw
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto D
	}
E:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gE
	Fn10157(m, b+2096, b+736, 183536, 5104752)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bO
	Fn10157(m, b+2096, b+720, 111736, 5104824)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bR
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bQ
	Fn8803(m, b+2096, b+704, b+688)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gI
ax:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(bS+-1) {
		goto ay
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		f = o
		goto c
	}
F:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gM
	Fn10157(m, b+2096, b+656, 183536, 5104896)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bU
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bT
	Fn5675(m, b+2096, dQ, b+640)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bV = 4693148972368265216
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bV
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	Fn5693(m, b+2096, z, b+624)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	dT = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if dT == 0 {
		goto az
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bY
	bZ = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b0
	Fn9303(m, b+2096, b+608, b+592, -378767545)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gQ
	Fn10157(m, b+2096, b+576, 183536, 5104968)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	Fn10157(m, b+2096, b+560, 368, 5105040)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b3
	Fn10157(m, b+2096, b+544, 3152, 5105112)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = ae
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b5
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = cu
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gS
	aG = 3
	Fn9120(m, b+2112, aG)
	a = m.M
	hK = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	k = d + base.I32_trunc_sat_f64_u(hK)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = ae
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(b5)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = cu
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(ac)
	hL = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = hL
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(gT)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if aH != 0 {
		goto aA
	}
	dY = Fn10115(m, 674168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(dY)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b6
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gW
	Fn9394(m, b+2096, b+528, 2429232, b+512)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
aB:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g2
	Fn9870(m, b+2096, b+496, b+480, b+464)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = g4
	f = o
	goto c
aq:
	if aa == 0 {
		y = t
		e = h
		goto b
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f8
	du = Fn10003(m, b+1008)
	a = m.M
	if du == 0 {
		y = t
		e = h
		goto b
	}
	goto ar
s:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bA
	goto t
r:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if gh != 0 {
		goto aC
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.I32_trunc_sat_f64_u(hJ) == 0 {
		y = t
		e = h
		goto b
	}
aC:
	Fn10117(m)
	a = m.M
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gj
	Fn9116(m, b+2096, b+912)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	y = t
	e = h
	goto b
at:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ge
	Fn9207(m, b+2144, b+944)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hI = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	Q = d + base.I32_trunc_sat_f64_u(hI)
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(dA) < 3 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(dB) <= 2 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+dC)+16))
	if v == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(v) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = v
w:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(bz+-1) {
		goto aE
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) != 1 {
		o = f
		B = b + 2144
		goto u
	}
	goto r
au:
	if u&4398046511104 != 0 {
		aD = b + 2096
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto t
v:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = by
	goto w
aD:
	if v&4398046511104 != 0 {
		aE = b + 1808
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto w
aE:
	aF = b + 2144
	if bz == 0 {
		o = f
		B = aF
		goto u
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gg
	dD = Fn10003(m, b+928)
	a = m.M
	if dD == 0 {
		o = f
		B = aF
		goto u
	}
	goto r
D:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bH
	bI = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bJ
	Fn9303(m, b+2096, b+848, b+832, -1535856657)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gw
	Fn10157(m, b+2096, b+816, 183536, 5104608)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bK
	Fn10157(m, b+2096, b+800, 111736, 5104680)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bN
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bM
	Fn9870(m, b+2096, b+784, b+768, b+752)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gC
	goto ax
aw:
	if bF == 0 {
		goto E
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gs
	dG = Fn10003(m, b+864)
	a = m.M
	if dG == 0 {
		goto E
	}
	goto D
ay:
	if bS == 0 {
		goto F
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gK
	dO = Fn10003(m, b+672)
	a = m.M
	if dO != 0 {
		f = o
		goto c
	}
	goto F
az:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g6
	Fn10157(m, b+2096, b+448, 183536, 5105184)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	Fn10157(m, b+2096, b+432, 368, 5105256)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	Fn10157(m, b+2096, b+416, 3152, 5105328)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cb
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g8
	aI = 3
	Fn9120(m, b+2096, aI)
	a = m.M
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ha
	hM = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	l = d + base.I32_trunc_sat_f64_u(hM)
	hN = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = hN
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = ae
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(hb)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(ac)
	hO = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = hO
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(hc)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if aJ != 0 {
		goto aF
	}
	d4 = Fn10115(m, 674208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(d4)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hf
	Fn9394(m, b+2096, b+400, 2429304, b+384)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
aG:
	E = Fn10049(m, al, 72)
	a = m.M
	F = d + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E + 16
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hh
	Fn10109(m, E, aK, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(E)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ce
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hk
	Fn9301(m, b+2096, b+352, b+336)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hm
	f = o
	goto c
aA:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aH)
	goto aB
aF:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aJ)
	goto aG
ae:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr
	goto af
}
func Fn5839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b3, b, b4, b5, b6, b7, b8, b9, ah, w, l, ca, ai, cb, cc, n int32
	var x, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, aj, j, ak, cx, cy, e, o, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, al, cX, cY, am, g, cZ, an, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, ao, c8, c9, da, db, dc, ap, d, dd, aq, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, ar, as, H, f, at, do, dp, dq, I int32
	var dr, ds, dt, au, du, dv, dw, k, p, av, dx, dy, dz, dA, dB, dC int32
	var dD, dE int32
	var c, dF, dG, dH, dI, dJ, dK, dL, dM, aw, ax, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, y, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, ay, az, d9, ea, aA, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, aB, aC, z, A, ep, eq, er, es, et, aD, aE int64
	var aF, aG, aH, aI, eu, ev, ew, ex, ey, ez, eA, aJ, aK, eB, eC, eD int64
	var eE, B, eF, eG, eH, eI, eJ, eK, eL, eM, aL, eN, eO, eP, aM, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, aN, aO, e0, e1, J, e2, e3 int64
	var e4, aP, aQ, e5, e6, e7, e8, aR, aS, q, e9, C, fa, fb, fc, fd int64
	var fe, ff, fg, aT, aU, fh, fi, fj, fk, aV, aW, r, fl, D, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, K, fx, fy, aX, aY, fz, fA int64
	var aZ, a0, a1, fB, fC, fD, L, fE, fF, fG, fH, fI, a2, a3, fJ, fK int64
	var a4, a5, a6, a7, s, fL, E, fM, fN, fO, a8, a9, ba, fP, fQ, fR int64
	var fS, fT, bb, fU, fV, fW, fX, fY, bc, bd, t, fZ, N, f0, f1, be int64
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, bf, bg, gf int64
	var gg, bh, bi, u, gh, F, gi, gj, gk, O, gl, bj, bk, gm, gn, v int64
	var bl, bm, bn, bo, P, gp, gq, gr, bp, gs, gt, gu, bq, br, gv, gw int64
	var bs, gx, gy, gz, bt, gA, gB, gC, gD, gE, gF, bu, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, Q, gR, gS, gT, gU, gV, bv, bw, R int64
	var gW, gX, gY, gZ, g0, S, bx, by, bz, g1, g2, bA, bB, h, g3, g4 int64
	var g5, i, bC, bD, g6, g7, g8, g9, ha, bE, bF, hb, bG, hc, hd, he int64
	var G, bH, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, bI, bJ, hp, hq int64
	var hr, hs, bK, bL, bM, bN, ht, hu, T, hv, hw, hx int64
	var hy, bO, hz, bP, bQ, U, V, hA, hB, hC, hD, hE, W, X, Y, Z float64
	var bR, hF, hG, aa, ab, hH, ac, ad, hI, hJ, hK, ae, af, hL, bS, bT float64
	var bU, hM, hN, bV, hO, hP, hQ, hR, hS, bW, bX, bY, bZ, hT, hU, hV float64
	var b0, b1, hW, ag, b2, hX float64
	b3 = m.G0
	b = b3 - 4496
	m.G0 = b
	if 33030144 <= uint32(b+2432) {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b4-(b+2432)) < 131073 {
		goto n
	}
	Fn8678(m, b+2432)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
n:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dG
	Fn10157(m, b+2400, b+1856, 214592, 5403408)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dI
	Fn10157(m, b+2384, b+1840, 127048, 5403480)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dK
	Fn10157(m, b+2368, b+1824, 97528, 5403552)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dM
	b9 = Fn10129(m, b+1808, 98232, 14)
	a = m.M
	if b9 != 0 {
		goto E
	}
	ah = 2
	Fn9120(m, b+2352, ah)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	hy = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	l = w + base.I32_trunc_sat_f64_u(hy)
	ca = 1799
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ca)
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aw
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	if ai != 0 {
		goto F
	}
	cb = Fn10115(m, 706416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(cb)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ax
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dP
	Fn9394(m, b+4480, b+1248, 2466240, b+1232)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	e = w
	o = b + 2352
f:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aM
	eQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eX
	Fn5842(m, b+2128, l1, b+1216, b+1200, b+1184)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eZ
	Fn10157(m, b+4480, b+1168, 139696, 5408088)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aN
	cB = Fn10129(m, b+1152, 268376, 5)
	a = m.M
	if cB == 0 {
		goto G
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e1
	Fn10157(m, b+4480, b+1136, 706400, 5408160)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = J
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e2
	if J == 0 {
		goto o
	}
	if J != 7 {
		goto H
	}
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(hE) == 0 {
		goto o
	}
H:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e4
	Fn10157(m, b+4480, b+1120, 268376, 5408232)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aP
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e8
	Fn10157(m, b+4480, b+1104, 214592, 5408304)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aR
	Fn10157(m, b+4480, b+1088, 128032, 5408376)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = q
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e9
	if q == 0 {
		goto I
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if q != 7 {
		X = W
		C = q
		goto p
	}
	if base.I32_trunc_sat_f64_u(W) != 0 {
		X = W
		C = q
		goto p
	}
I:
	X = float64(0)
	C = 7
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = X
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l4)))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fc
	Fn5829(m, b+4480, l1, b+1072, b+1056, b+1040)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
J:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fw
	Fn5843(m, b+4480, l1, b+928, b+912, b+896)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if K == 0 {
		goto K
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if K != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(bR) != 0 {
		goto q
	}
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 4496
	return
a:
	return
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	bO = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = bO
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	x = n + l1
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(x)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dQ
	hz = *(*float64)(unsafe.Add(a, uint32(x)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = hz
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dS
	Fn10157(m, b+2304, b+1792, 214592, 5403624)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dU
	Fn10157(m, b+2288, b+1776, 127048, 5403696)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dW
	Fn10157(m, b+2272, b+1760, 132024, 5403768)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d0
	Fn10157(m, b+2240, b+1744, 455032, 5403840)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = y
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d6
	Fn9876(m, b+2336, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d8
	Fn10157(m, b+4480, b+1664, 596896, 5403912)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ay
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ea
	Fn9881(m, b+2032, b+1648, b+1632)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(aA+-1) {
		goto L
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto r
	}
s:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aD
	Fn10157(m, b+2320, b+1472, 705336, 5404200)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aG
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aH
	aI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aF
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ev
	Fn9870(m, b+4480, b+1456, b+1440, b+1424)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = bO
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(x)+1360)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ey
	hA = *(*float64)(unsafe.Add(a, uint32(x)+1352))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = hA
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eA
	Fn10157(m, b+4480, b+1408, 214592, 5404272)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aJ
	Fn10157(m, b+2224, b+1392, 127048, 5404344)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eC
	Fn10157(m, b+2208, b+1376, 132024, 5404416)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eE
	Fn10157(m, b+2192, b+1360, 455032, 5404488)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = B
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eK
	Fn9876(m, b+2176, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aj = 2
	Fn9120(m, b+2160, aj)
	a = m.M
	hB = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	j = n + base.I32_trunc_sat_f64_u(hB)
	hC = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = hC
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(eL)
	hD = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = hD
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(eM)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	if ak != 0 {
		goto M
	}
	cx = Fn10115(m, 706448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(cx)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aL
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eP
	Fn9394(m, b+4480, b+1280, 2466312, b+1264)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e = n
	o = b + 2160
	goto f
F:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ai)
	e = w
	o = b + 2352
	goto f
r:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ee
	Fn10157(m, b+2320, b+1600, 596912, 5403984)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ei
	Fn9881(m, b+4480, b+1584, b+1568)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eo
	Fn10157(m, b+4480, b+1552, 214592, 5404056)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aB
	Fn10157(m, b+2256, b+1536, 128032, 5404128)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if z == 0 {
		goto N
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if z != 7 {
		V = U
		A = z
		goto t
	}
	if base.I32_trunc_sat_f64_u(U) != 0 {
		V = U
		A = z
		goto t
	}
N:
	V = float64(0)
	A = 7
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = V
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	es = *(*int64)(unsafe.Add(a, uint32(l4)))
	et = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = er
	Fn5830(m, b+4480, l1, b+1520, b+1504, b+1488)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
L:
	if aA == 0 {
		goto s
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ec
	ck = Fn10003(m, b+1616)
	a = m.M
	if ck == 0 {
		goto s
	}
	goto r
M:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ak)
	e = n
	o = b + 2160
	goto f
u:
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fA
	Fn10157(m, b+4480, b+864, 455032, 5409672)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	Fn10157(m, b+4480, b+848, 707600, 5409744)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a1
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fB
	if base.I32_wrap_i64(a1) != 2 {
		goto e
	}
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(hF) != 0 {
		goto e
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fD
	Fn10157(m, b+4480, b+832, 706400, 5409816)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = L
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fE
	if L == 0 {
		goto e
	}
	if L != 7 {
		goto O
	}
	hG = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(hG) == 0 {
		goto e
	}
O:
	fF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fI
	Fn10157(m, b+4480, b+816, 686680, 5409888)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a2
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fK
	Fn10157(m, b+4480, b+800, 214592, 5409960)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a4
	Fn10157(m, b+4480, b+784, 127048, 5410032)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a6
	Fn10157(m, b+4480, b+768, 128032, 5410104)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = s
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fL
	if s == 0 {
		goto P
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if s != 7 {
		ab = aa
		E = s
		goto v
	}
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		ab = aa
		E = s
		goto v
	}
P:
	ab = float64(0)
	E = 7
v:
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = E
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fO
	Fn10157(m, b+4480, b+752, 706400, 5410176)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a8
	Fn10157(m, b+4480, b+736, 3152, 5410248)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ba
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fP
	if ba&4294967167 != 67 {
		goto Q
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fR
R:
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4694325999565799424
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fU
	hH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4694325793407369216
	al = b + 4480
	Fn10143(m, al, 3, b+1936)
	a = m.M
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fY
	Fn10157(m, al, b+704, 706400, 5410320)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bc
	Fn10157(m, b+4480, b+688, 128032, 5410392)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = t
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fZ
	if t == 0 {
		goto S
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if t != 7 {
		ad = ac
		N = t
		goto w
	}
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		ad = ac
		N = t
		goto w
	}
S:
	ad = float64(0)
	N = 7
w:
	am = 4
	Fn9120(m, b+2112, am)
	a = m.M
	hI = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	g = e + base.I32_trunc_sat_f64_u(hI)
	cZ = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cZ)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694325655968415744
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = hJ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(f0)
	hK = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = hK
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(f1)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = ad
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if an != 0 {
		goto T
	}
	c0 = Fn10115(m, 707680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(c0)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = be
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f4
	Fn9394(m, b+4480, b+672, 2467104, b+656)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
U:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ga
	Fn9870(m, b+4480, b+640, b+624, b+608)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
G:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fy
	Fn10157(m, b+4480, b+880, 707416, 5409600)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aX
	goto u
o:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fg
	Fn10157(m, b+4480, b+1024, 268376, 5408448)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aT
	fh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fk
	Fn10157(m, b+4480, b+1008, 214592, 5408520)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aV
	Fn10157(m, b+4480, b+992, 128032, 5408592)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = r
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fl
	if r == 0 {
		goto V
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if r != 7 {
		Z = Y
		D = r
		goto x
	}
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		Z = Y
		D = r
		goto x
	}
V:
	Z = float64(0)
	D = 7
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = Z
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fo
	Fn5830(m, b+4480, l1, b+976, b+960, b+944)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto J
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = bR
	goto u
e:
	gb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ge
	Fn10157(m, b+4480, b+592, 686680, 5410464)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bf
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gg
	Fn10157(m, b+4480, b+576, 214592, 5410536)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bh
	Fn10157(m, b+4480, b+560, 128032, 5410608)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = u
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gh
	if u == 0 {
		goto W
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if u != 7 {
		af = ae
		F = u
		goto y
	}
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		af = ae
		F = u
		goto y
	}
W:
	af = float64(0)
	F = 7
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = F
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gk
	Fn10157(m, b+4480, b+544, 111736, 5410680)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = O
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gl
	if O == 0 {
		goto X
	}
	bj = 7
	if O != bj {
		goto z
	}
	hL = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if base.I32_trunc_sat_f64_u(hL) != 0 {
		goto z
	}
X:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bk
	bm = 7
Y:
	bU = float64(0)
	P = bm
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = P
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gr
	Fn10157(m, b+4480, b+512, 702744, 5410824)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bp
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gu
	hM = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	Fn10157(m, b+4480, b+496, 702664, 5410896)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bq
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gw
	Fn10157(m, b+4480, b+480, 702680, 5410968)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bs
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gz
	hN = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	Fn10157(m, b+4480, b+464, 702696, 5411040)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bt
	bV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = bV
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gB
	Fn10157(m, b+4480, b+448, 702720, 5411112)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	hO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	ap = 8
	Fn9120(m, b+2096, ap)
	a = m.M
	hP = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	d = e + base.I32_trunc_sat_f64_u(hP)
	dd = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(dd)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694326549321613312
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = hQ
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(gD)
	hR = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = hR
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = hM
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(gE)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bp)
	hS = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = hS
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(gF)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(gC)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = hN
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = bV
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = hO
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if aq != 0 {
		goto aa
	}
	de = Fn10115(m, 707768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(de)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gI
	Fn9394(m, b+4480, b+432, 2467176, b+416)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
ab:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gO
	Fn9870(m, b+4480, b+400, b+384, b+368)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gQ
	Fn10157(m, b+4480, b+352, 704760, 5411184)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = Q
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gR
	if 1 < uint64(Q+-1) {
		goto ac
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto A
	}
B:
	gU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gV
	Fn10157(m, b+4480, b+320, 455032, 5411256)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	Fn10157(m, b+4480, b+304, 707848, 5411328)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = R
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gW
	if 1 < uint64(R+-1) {
		goto ad
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto C
	}
D:
	hr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hs
	Fn10157(m, b+4480, b+48, 455032, 5411544)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	Fn10157(m, b+4480, b+32, 704848, 5411616)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	dD = Fn10129(m, b+16, 705592, 10)
	a = m.M
	if dD == 0 {
		goto g
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hu
	Fn10157(m, b+4480, b, 706384, 5411688)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = T
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hv
	if T == 0 {
		goto ae
	}
	if T != 7 {
		goto g
	}
	hX = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.I32_trunc_sat_f64_u(hX) != 0 {
		goto g
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Q:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fT
	Fn9072(m, b+4480, b+720)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto R
T:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(an)
	goto U
af:
	bn = 7
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	ao = base.B2i32(v != bn) | base.B2i32(base.I32_trunc_sat_f64_u(bS) != 0)
	if ao != 0 {
		goto ag
	}
	bo = bn
ah:
	if ao != 0 {
		goto ai
	}
	bT = float64(0)
aj:
	bU = bT
	P = bo
	goto Z
z:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gn
	Fn10157(m, b+4480, b+528, 368, 5410752)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = v
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bl
	if base.B2i32(v == 0) == 0 {
		goto af
	}
	bm = bj
	goto Y
ag:
	bo = v
	goto ah
ai:
	bT = bS
	goto aj
aa:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aq)
	goto ab
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ac:
	if Q == 0 {
		goto B
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gT
	di = Fn10003(m, b+336)
	a = m.M
	if di == 0 {
		goto B
	}
	goto A
C:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g0
	Fn10157(m, b+4480, b+272, 687072, 5411400)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = S
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bx
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bx
	bz = S & 4294967295
	if bz == 72 {
		goto ak
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g2
	Fn9115(m, b+4480, b+256)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	Fn10116(m, b+240)
	a = m.M
ak:
	ar = e + l1
	hT = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	as = base.I32_trunc_sat_f64_u(hT)
	H = e + as
	f = 0
c:
	if bz != 72 {
		goto al
	}
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if at <= f {
		goto h
	}
	if uint32(at) <= uint32(f) {
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(do) <= uint32(f) {
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+dp+f<<3)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
j:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bF
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hb
	if base.I32_wrap_i64(bF) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(as)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hc
	Fn9424(m, b+2256, b+176, f)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
an:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = he
	k = f + 1
ao:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = G
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = G
	ag = *(*float64)(unsafe.Add(a, uint32(ar)+uint32(_consts[29])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ag
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if G != 1 {
		goto ap
	}
	if p != 1 {
		goto d
	}
	if base.F64_eq(b2, ag) != 0 {
		f = k
		goto c
	}
d:
	hn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ho
	Fn10157(m, b+4480, b+96, 687072, 5411472)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hq
	Fn9887(m, b+4480, b+80, b+64)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	f = k
	goto c
ad:
	if R == 0 {
		goto D
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gY
	dl = Fn10003(m, b+288)
	a = m.M
	if dl == 0 {
		goto D
	}
	goto C
i:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bE
	goto j
h:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if g8 != 0 {
		goto aq
	}
	hW = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.I32_trunc_sat_f64_u(hW) == 0 {
		goto ar
	}
aq:
	Fn10117(m)
	a = m.M
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ha
	Fn9116(m, b+4480, b+192)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
al:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g4
	Fn9207(m, b+4480, b+224)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	hU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	hV = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	I = e + base.I32_trunc_sat_f64_u(hV)
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(dr) < 3 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(ds) <= 2 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+dt)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i
l:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(bD+-1) {
		goto at
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) != 1 {
		goto m
	}
	goto h
am:
	if h&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
k:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bC
	goto l
as:
	if i&4398046511104 != 0 {
		au = b + 1872
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = g5
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = hU
	k = f
	goto ao
at:
	if bD == 0 {
		goto m
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g7
	du = Fn10003(m, b+208)
	a = m.M
	if du != 0 {
		goto h
	}
	goto m
ap:
	av = base.I32_wrap_i64(G)
	if av&-129 != 67 {
		goto au
	}
	if p&127 == 67 {
		goto av
	}
au:
	if av != p {
		goto d
	}
	if p != 4 {
		goto aw
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hi
	dx = Fn10146(m, b+160, b+144)
	a = m.M
	if dx == 0 {
		f = k
		goto c
	}
	goto d
av:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hm
	dy = Fn10130(m, b+128, b+112)
	a = m.M
	if dy != 0 {
		f = k
		goto c
	}
	goto d
aw:
	if base.I32_trunc_sat_f64_u(b2) == base.I32_trunc_sat_f64_u(ag) {
		f = k
		goto c
	}
	goto d
g:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hx
	goto b
}
func Fn7678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bn, a, bo, bp, C, N, d, o, bq, O, br, bs, r, f, bt, bu int32
	var P, bv, bw, bx, by, h, bz, bA, bB, bC, bD, bE, Q, i, R, D int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, S, T, U, bP, bQ, bR int32
	var bS, bT, bU, bV, V, bW, bX, bY, bZ, b0, W, j, X, E, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, p, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, Y, cl, cm, cn, co, s, cp, cq, cr, cs, ct, F, cu int32
	var cv, cw, cx, e, Z, aa, G, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var t, u, ab, cH, v, cI, ac, cJ, cK, cL, cM, w, cN, ad, ae, H int32
	var cO, cP, cQ int32
	var c, af, cR, cS, cT, cU, I, cV, cW, ag, cX, cY, cZ, ah, ai, aj int64
	var ak, c0, c1, al, am, an, ao, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, k, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, ap, aq, du, ar, dv, dw, dx, as, at, dy, dz, dA int64
	var dB, au, av, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, J, aw, dZ, d0, d1, d2 int64
	var ax, ay, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek, az, aA, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, l, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, aB, aC, eP, aD, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, aE, e1, e2, e3, aF, aG, e4, e5, e6, e7, aH, aI int64
	var e8, e9, fa, fb, aJ, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, aK, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var aL, aM, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, aN, fO int64
	var fP, aO, fQ, fR, fS, fT, fU, fV, aP, fW, fX, aQ, aR, aS, fY, fZ int64
	var f0, f1, f2, f3, aT, aU, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int64
	var ge, gf, aV, gg, aW, gh, gi, aX, gj, gk, aY, aZ, gl, gm, a0, a1 int64
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, a2, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var gT, a3, a4, K, L, gU, gV, gW, gX, gY, gZ, g0, g1, x, a5, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, q, a6, a7, a8, a9, ba int64
	var bb, hd, he, hf, hg, y, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht, hu, hv, hw, hx, hy, z, bc, hz, hA, hB, hC, bd, hD int64
	var hE, hF, hG, hH int64
	var hI, hJ, hK, g, hL, hM, hN, hO, hP, n, hQ, hR, hS, hT, hU, hV float64
	var be, bf, bg, bh, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, bi float64
	var bj, h7, A, B, h8, h9, bk, bl, bm float64
	_, _, _ = bz, bA, cc
	bn = m.G0
	a = bn - 4624
	m.G0 = a
	if 33030144 <= uint32(a+2560) {
		goto p
	}
	bo = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bo-(a+2560)) < 131073 {
		goto p
	}
	Fn8678(m, a+2560)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = c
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
	C = Fn10114(m, l1, 1)
	b = m.M
	N = 2
	Fn9120(m, a+2528, N)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	hI = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	o = d + base.I32_trunc_sat_f64_u(hI)
	bq = 257
	*(*uint16)(unsafe.Add(b, uint32(o)+16)) = uint16(bq)
	*(*int64)(unsafe.Add(b, uint32(o)+32)) = 4596373779694328218
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = 4591870180066957722
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(N)
	O = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[31])))
	if O != 0 {
		goto I
	}
	br = Fn10115(m, 571344)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(br)
	af = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = af
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = cT
	Fn9394(m, a+4608, a+1936, 2334984, a+1920)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
J:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	r = d + C
	I = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*uint8)(unsafe.Add(b, uint32(r)+16)) = uint8(I)
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = cU
	hJ = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	*(*float64)(unsafe.Add(b, uint32(r)+8)) = hJ
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = I
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto K
	}
	Fn10056(m, C)
	b = m.M
K:
	Fn9120(m, a+4608, 12)
	b = m.M
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cW
	hK = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	f = d + base.I32_trunc_sat_f64_u(hK)
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = -4340410370284600381
	bt = 50115
	*(*uint16)(unsafe.Add(b, uint32(f)+88)) = uint16(bt)
	*(*int64)(unsafe.Add(b, uint32(f)+32)) = 4693144230724370432
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 4693144162004893696
	*(*int64)(unsafe.Add(b, uint32(f)+40)) = 4691318835263832064
	*(*int64)(unsafe.Add(b, uint32(f)+48)) = 4691409544973123584
	*(*int64)(unsafe.Add(b, uint32(f)+56)) = 4691409682412077056
	*(*int64)(unsafe.Add(b, uint32(f)+64)) = 4691409819851030528
	*(*int64)(unsafe.Add(b, uint32(f)+72)) = 4691409957289984000
	*(*int64)(unsafe.Add(b, uint32(f)+80)) = 4686004208372023296
	*(*int64)(unsafe.Add(b, uint32(f)+96)) = 4693144299443847168
	*(*int64)(unsafe.Add(b, uint32(f)+104)) = 4691424938135912448
	bu = 10
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(bu)
	P = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[34])))
	if P != 0 {
		goto L
	}
	bv = Fn10115(m, 571376)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(bv)
	ag = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ag
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = cZ
	Fn9394(m, a+4608, a+1904, 2335056, a+1888)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
M:
	ah = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ah
	ai = 4693142306579021824
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ai
	aj = 4693145192797044736
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ak
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ak
	Fn9432(m, a+4608, a+1872, a+1856, a+1840)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	al = 4693142375298498560
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = al
	am = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = am
	an = 4693145330235998208
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ao
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c3
	Fn9432(m, a+4608, a+1824, a+1808, a+1792)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 0
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c5
	h = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	bz = base.B2i32(h != 72)
	bA = base.B2i32(h&-129 != 67)
	g = float64(0)
N:
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = g
	if h != 72 {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = 1
	hL = *(*float64)(unsafe.Add(b, uint32(l2)))
	bB = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hL))))
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(bB)
P:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	if c8 != 1 {
		goto q
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	if c9 != 1 {
		goto q
	}
	hM = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	hN = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	if base.F64_lt(hM, hN) != 0 {
		goto r
	}
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = 37
	Z = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(Z)
	aa = d + Z
	G = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+32)))
	h6 = *(*float64)(unsafe.Add(b, uint32(aa)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = h6
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = base.I64_extend_i32_u(G) & 255
	if 1 < uint32((G+-1)&255) {
		goto R
	}
	bi = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		goto c
	}
s:
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = hc
	A = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	q = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if q&-129 != 67 {
		goto S
	}
	v = -32
T:
	cI = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[35])))
	if cI != base.I32_trunc_sat_f64_u(A) {
		goto U
	}
	*(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[36]))) = 0
U:
	ac = v + 4
	if ac != 0 {
		v = ac
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = A
t:
	a6 = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = a6
	a7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a7
	a8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = a8
	a9 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a9
	ba = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ba
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = a9
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = he
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ba
	Fn9511(m, a+4608, a+1552, a+1536, a+1520, a+1504)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = hg
	y = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	if base.I32_wrap_i64(y) != 1 {
		goto V
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = hk
	Fn9290(m, a+4608, a+1456, a+1440)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hm
W:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = hy
	Fn9898(m, a+2496, a+1424, a+1408, a+1392)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	z = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if z&-129 != 67 {
		goto X
	}
	w = -32
Y:
	cN = *(*int32)(unsafe.Add(b, uint32(w)+uint32(_consts[35])))
	if cN != base.I32_trunc_sat_f64_u(B) {
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(w)+uint32(_consts[36]))) = 0
Z:
	ad = w + 4
	if ad != 0 {
		w = ad
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = B
	H = base.B2i32(y != 1)
u:
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = hC
	Fn9558(m, a+4608, a+1376, a+1360)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bd
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = hD
	if H != 0 {
		goto v
	}
	if bd != 1 {
		goto v
	}
	h8 = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	h9 = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	bl = h9
	bm = h8
aa:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(bl, bm)
ab:
	m.G0 = a + 4624
	return
a:
	return
I:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(O)
	goto J
L:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(P)
	goto M
O:
	c6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c7
	Fn9872(m, a+2480, a+1776)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto P
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = g
	if h != 72 {
		goto ac
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto w
	}
	i = base.I32_trunc_sat_f64_u(g)
ad:
	if 2147483646 < uint32(i) {
		goto x
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto x
	}
	hO = *(*float64)(unsafe.Add(b, uint32(l2)))
	R = base.I32_trunc_sat_f64_u(hO)
	D = d + R
	bF = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(bF) <= uint32(i) {
		goto d
	}
	bG = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(bG) <= uint32(i) {
		goto d
	}
	bH = *(*int32)(unsafe.Add(b, uint32(D)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bH+i<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto ae
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = k
e:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aq
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = du
	if base.I32_wrap_i64(aq) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(R)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ar
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dv
	Fn9424(m, a+2416, a+1216, i)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
af:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dx
f:
	as = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = as
	bM = Fn10129(m, a+1200, 226024, 1)
	b = m.M
	if bM != 0 {
		goto y
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dz
	bN = Fn10129(m, a+1184, 136408, 1)
	b = m.M
	if bN != 0 {
		goto y
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dB
	bO = Fn10129(m, a+864, 447104, 1)
	b = m.M
	if bO == 0 {
		goto g
	}
	au = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = au
	S = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(S)
	T = *(*int32)(unsafe.Add(b, uint32(d+S)))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(T)
	U = d + T
	av = int64(*(*uint8)(unsafe.Add(b, uint32(U)+576)))
	hP = *(*float64)(unsafe.Add(b, uint32(U)+568))
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = hP
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = av
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dC
	Fn10157(m, a+2400, a+848, 569672, 4492176)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = 1
	n = base.F64_add(g, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = n
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dE
	if h != 72 {
		goto ag
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto z
	}
	j = base.I32_trunc_sat_f64_u(n)
ah:
	if 2147483646 < uint32(j) {
		goto A
	}
	if base.F64_ne(n, base.F64_convert_i32_u(j)) != 0 {
		goto A
	}
	hV = *(*float64)(unsafe.Add(b, uint32(l2)))
	X = base.I32_trunc_sat_f64_u(hV)
	E = d + X
	b1 = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(b1) <= uint32(j) {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(b2) <= uint32(j) {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(E)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+b3+j<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = l
i:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aC
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = eP
	if base.I32_wrap_i64(aC) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(X)
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aD
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eQ
	Fn9424(m, a+4608, a+736, j)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = eS
aj:
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eU
j:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = e0
	Fn9870(m, a+2144, a+720, a+704, a+688)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	if 1 < uint64(aE+-1) {
		goto ak
	}
	be = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto B
	}
g:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	p = base.I32_wrap_i64(aJ)
	cc = base.B2i32(p != 1)
	if p != 1 {
		goto al
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ff
	Fn9290(m, a+4608, a+560, a+544)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fh
am:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	if 1 < uint64(aK+-1) {
		goto an
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto C
	}
D:
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = aN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fP
	aO = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aN
	cj = Fn10149(m, a+384, a+368)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != -1 {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 0
	if p != 195 {
		goto E
	}
	hY = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	Y = d + base.I32_trunc_sat_f64_u(hY)
	cl = *(*int32)(unsafe.Add(b, uint32(Y)))
	if cl < 1 {
		goto E
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(cm)
ap:
	aP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aP
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fX
	aQ = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aP
	Fn9904(m, a+2320, a+256, a+240)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+2328))
	if s < 6 {
		goto k
	}
	hZ = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hZ) == 0) != 0 {
		goto k
	}
	if s|128 == 195 {
		goto k
	}
	aR = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aS
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aS
	Fn9293(m, a+4608, a+224, a+208)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = f1
aq:
	aT = 4691425213013819392
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aU
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f5
	Fn9233(m, a+4608, a+192, a+176)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = f7
	if s != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = 1
	h0 = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	cr = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(h0))))
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = base.F64_convert_i32_u(cr)
as:
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gf
	Fn9937(m, a+4608, a+144, a+128)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aV
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = gg
	F = base.I32_wrap_i64(aV)
	if F < 6 {
		goto l
	}
	h1 = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h1) == 0) != 0 {
		goto l
	}
	if F|128 == 195 {
		goto l
	}
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aW
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gi
	aX = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aW
	Fn9293(m, a+2384, a+112, a+96)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
at:
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aY
	aZ = 4691425075574865920
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aY
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gm
	Fn9233(m, a+2368, a+80, a+64)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if a1&4294967167 != 67 {
		goto au
	}
	if a0&4294967167 != 67 {
		goto m
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a))) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = gr
	Fn10122(m, a+4608, a+16, a)
	b = m.M
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gt
	e = a + 2352
b:
	gM = *(*int64)(unsafe.Add(b, uint32(e)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = gN
	g = base.F64_add(g, float64(1))
	goto N
q:
	da = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dd
	bD = Fn10149(m, a+1760, a+1744)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != -1 {
		goto Q
	}
	goto r
d:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ap
	goto e
ac:
	if h&-129 != 67 {
		goto av
	}
	di = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dl
	Fn9060(m, a+4608, a+1280, a+1264)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dn
	goto f
w:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aw
	}
	Q = 0
ax:
	i = Q
	goto ad
aw:
	Q = -1
	goto ax
x:
	de = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = de
	df = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dh
	Fn9878(m, a+2432, a+1248, a+1232)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto f
ae:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
av:
	do = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dr
	Fn9878(m, a+4608, a+1312, a+1296)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dt
	goto f
h:
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = aB
	goto i
ay:
	Fn10017(m, 42, 440040)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if h&-129 != 67 {
		goto az
	}
	eD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eG
	Fn9060(m, a+4608, a+800, a+784)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eI
	goto j
z:
	if base.F64_gt(n, float64(0)) != 0 {
		goto aA
	}
	W = 0
aB:
	j = W
	goto ah
y:
	dF = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2440)))
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if dG != 7 {
		goto aC
	}
	hQ = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	if base.I32_trunc_sat_f64_u(hQ) == 0 {
		goto ay
	}
aC:
	if dF != 1 {
		goto aD
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = dI
aE:
	bR = *(*int32)(unsafe.Add(b, uint32(a)+2456))
	if bR != 1 {
		goto aF
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dO
	Fn9290(m, a+4608, a+1120, a+1104)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dQ
aG:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dY
	Fn9067(m, a+4608, a+1088)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = J
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = aw
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = J
	if base.I32_wrap_i64(J) != 4 {
		goto aH
	}
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ax
	ay = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ax
	Fn9085(m, a+2352, a+1072)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	V = base.B2i32(d3 == 1)
aI:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if d4 != 1 {
		goto F
	}
	if V == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 1
	hR = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	hS = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_add(hR, hS)
aJ:
	bX = *(*int32)(unsafe.Add(b, uint32(a)+2392))
	if bX != 1 {
		goto aK
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ee
	Fn9292(m, a+4608, a+976, a+960, a+944)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
aL:
	az = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if aA&4294967167 != 67 {
		goto aM
	}
	if az&4294967167 != 67 {
		goto n
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eo
	Fn10122(m, a+4608, a+896, a+880)
	b = m.M
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = eq
	e = a + 2448
	goto b
aD:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dK
	Fn9074(m, a+2448, a+1168)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto aE
aF:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dU
	Fn9290(m, a+4608, a+1152, a+1136)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dW
	goto aG
aH:
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4607182418800017408
	V = 1
	goto aI
F:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = d8
	Fn9558(m, a+2336, a+1056, a+1040)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto aJ
aK:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ek
	Fn9292(m, a+4608, a+1024, a+1008, a+992)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto aL
n:
	er = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eu
	Fn9559(m, a+4608, a+928, a+912)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ew
	e = a + 2448
	goto b
aM:
	if aA != 1 {
		goto n
	}
	if az != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	hT = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	hU = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_add(hT, hU)
	e = a + 2448
	goto b
aA:
	W = -1
	goto aB
A:
	ex = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = eA
	Fn9878(m, a+4608, a+768, a+752)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eC
	goto j
ai:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
az:
	eJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = eM
	Fn9878(m, a+4608, a+832, a+816)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eO
	goto j
B:
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if e3&4294967167 != 67 {
		goto aN
	}
	aF = 4693156119193845760
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aF
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aG
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aG
	Fn10122(m, a+4608, a+624, a+608)
	b = m.M
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = e7
	e = a + 2336
	goto b
ak:
	if aE == 0 {
		goto g
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = e2
	ca = Fn10003(m, a+672)
	b = m.M
	if ca == 0 {
		goto g
	}
	goto B
aN:
	aH = 4693156119193845760
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aI
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aI
	Fn9559(m, a+4608, a+656, a+640)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fb
	e = a + 2336
	goto b
al:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fl
	Fn9290(m, a+4608, a+592, a+576)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fn
	goto am
C:
	if p != 1 {
		goto aO
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ft
	Fn9290(m, a+4608, a+480, a+464)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fv
aP:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if aM&4294967167 != 67 {
		goto aQ
	}
	if aL&4294967167 != 67 {
		goto o
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fF
	Fn10122(m, a+4608, a+416, a+400)
	b = m.M
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fH
	e = a + 2416
	goto b
an:
	if aK == 0 {
		goto D
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fp
	cf = Fn10003(m, a+528)
	b = m.M
	if cf == 0 {
		goto D
	}
	goto C
aO:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fz
	Fn9290(m, a+4608, a+512, a+496)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fB
	goto aP
o:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fL
	Fn9559(m, a+4608, a+448, a+432)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fN
	e = a + 2416
	goto b
aQ:
	if aM != 1 {
		goto o
	}
	if aL != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = 1
	hW = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	hX = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = base.F64_add(hW, hX)
	e = a + 2416
	goto b
ao:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if p&-129 != 67 {
		goto G
	}
	if a2&4294967167 != 67 {
		goto G
	}
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gD
	Fn10122(m, a+4608, a+352, a+336)
	b = m.M
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = gF
	e = a + 2448
	goto b
E:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fT
	Fn9869(m, a+4608, a+288, a+272)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fV
	goto ap
k:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = f3
	goto aq
ar:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f9
	Fn9872(m, a+4608, a+160)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = gb
	goto as
l:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gk
	goto at
m:
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gx
	Fn9559(m, a+4608, a+48, a+32)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gz
	e = a + 2352
	goto b
au:
	if a1 != 1 {
		goto m
	}
	if a0 != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 1
	h2 = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	h3 = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_add(h2, h3)
	e = a + 2352
	goto b
G:
	if aJ != 1 {
		goto aR
	}
	if a2 == 1 {
		*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
		h4 = *(*float64)(unsafe.Add(b, uint32(a)+2496))
		h5 = *(*float64)(unsafe.Add(b, uint32(a)+2464))
		*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_add(h4, h5)
		e = a + 2448
		goto b
	}
aR:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gJ
	Fn9559(m, a+4608, a+320, a+304)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = gL
	e = a + 2448
	goto b
c:
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gR
	Fn9551(m, a+4608, a+1712)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = gT
	cA = 0
	cB = *(*int32)(unsafe.Add(b, _consts[18]))
	cC = Fn10113(m, cB+4972, C)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(cC)
	h7 = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	cD = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(h7))+12))
	if cD == cA {
		goto aS
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = a3
	Fn10157(m, a+4608, a+1696, 221528, 4492248)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = K
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gX
	Fn9870(m, a+4608, a+1680, a+1664, a+1648)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = gZ
aT:
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = ha
	goto s
R:
	if G&255 == 0 {
		goto c
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gP
	cy = Fn10003(m, a+1728)
	b = m.M
	if cy != 0 {
		goto s
	}
	goto c
aS:
	cG = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	t = Fn10049(m, cG, 72)
	b = m.M
	u = d + t
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = t + 16
	ab = 0
	*(*int32)(unsafe.Add(b, uint32(u))) = ab
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = g1
	Fn10109(m, t, ab, a+1632)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(u))) = 1
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_convert_i32_u(t)
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = x
	a5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = a5
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = g5
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = x
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = g6
	Fn9194(m, a+4608, a+1616, a+1600, a+1584, a+1568)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = g8
	goto aT
H:
	Fn10017(m, 42, 97192)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = q
	if q == 0 {
		goto H
	}
	if q != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto H
	}
	goto t
V:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = hq
	Fn9290(m, a+4608, a+1488, a+1472)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hs
	goto W
v:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = hH
	Fn9558(m, l0, a+1344, a+1328)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ab
aU:
	bk = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	bl = base.F64_add(B, bk)
	bm = bk
	goto aa
X:
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = B
	bc = 1
	ae = base.B2i32(y != bc)
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = z
	if z != bc {
		H = ae
		goto u
	}
	if y == 1 {
		goto aU
	}
	H = ae
	goto u
}
func Fn7786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var cl, b, cm, cn, A, k, Z, aa, ab, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, B, cR, cS, cT, C, cU, cV, cW, ac, cX int32
	var cY, D, cZ, c0, E, c1, c2, c3, F, c4, c5, c6, c7, c8, G, c9 int32
	var da, db, dc, H, dd, de, I, df, dg, dh, J, di, dj, dk, K, dl int32
	var dm, dn, L, do, dp, dq, dr, ds, N, dt, du, dv, ad, ae, dw, dx int32
	var c, O, dy, af, ag, ah, dz, P, ai, aj, ak, al, dA, Q, l, am int64
	var an, ao, dB, R, n, ap, aq, ar, dC, S, o, as, at, au, dD, T int64
	var av, aw, ax, ay, dE, U, az, aA, aB, aC, dF, V, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, W, dO, dP, dQ, dR, dS, X, dT, dU, dV, dW, dX int64
	var aD, aE, dY, dZ, aF, d0, d1, aG, q, aH, d2, aI, d3, d4, aJ, d5 int64
	var aK, d6, d7, d8, d9, ea, eb, aL, ec, ed, aM, ee, ef, aN, eg, eh int64
	var aO, i, ei, ej, aP, ek, el, em, en, eo, ep, v, aQ, eq, er, aR int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, aS, eC, eD, eE, eF, Y int64
	var d, eG, eH, eI, eJ, aT, eK, eL, aU, w, eM, eN, aV, aW, aX, eO int64
	var eP, aY, eQ, eR, eS, eT, eU, aZ, eV, eW, a0, eX, eY, a1, eZ, e0 int64
	var a2, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, a3, fc, fd, a4 int64
	var a5, fe, ff, fg, fh, a6, a7, fi, fj, a8, a9, fk, fl, fm, fn, fo int64
	var fp, ba, fq, fr, bb, bc, fs, ft, fu, fv, fw, bd, fx, fy, be, fz int64
	var fA, bf, fB, fC, bg, fD, fE, fF, fG, bh, fH, fI, fJ, fK, fL, bi int64
	var fM, fN, bj, fO, fP, bk, fQ, fR, bl, fS, fT, fU, fV, fW, bm, fX int64
	var fY, bn, bo, fZ, f0, f1, f2, bp, bq, f3, f4, br, bs, f5, f6, f7 int64
	var f8, f9, ga, bt, gb, gc, bu, gd, ge, gf, gg, gh, bv, gi, gj, bw int64
	var gk, gl, bx, gm, gn, by, bz, gp, gq, gr, gs, gt, bA, gu, gv, bB int64
	var gw, gx, bC, gy, gz, bD, gA, gB, gC, gD, gE, bE, gF, gG, bF, gH int64
	var gI, bG, gJ, gK, bH, gL, gM, gN, gO, bI, gP, gQ, gR, gS, gT, bJ int64
	var gU, gV, bK, gW, gX, bL, gY, gZ, bM, g0, g1, g2, g3, g4, bN, bO int64
	var x, bP, bQ, g5, g6, g7, g8, g9, ha, hb, hc, hd int64
	var y, he, p, r, e, f, g, s, t, bR, bS, bT, bU, bV, bW, u float64
	var hf, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, j, b8, b9, hg float64
	var ca, cb, hh, hi, cc, hj, cd, h, hk, z, ce, hl, hm, hn, ho, hp float64
	var cf, cg, hq, hr, hs, ht, hu, ch, hv, hw, hx, hy, ci, cj, hz, hA float64
	var hB, hC, hD, hE, hF, hG, hH, ck, hI, hJ, hK, hL, hM float64
	cl = m.G0
	b = cl - 4640
	m.G0 = b
	if 33030144 <= uint32(b+2592) {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cm-(b+2592)) < 131073 {
		goto B
	}
	Fn8678(m, b+2592)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
B:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	O = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = O
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = y
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	k = A + l1
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = O
	aa = A + Z
	he = *(*float64)(unsafe.Add(a, uint32(aa)+120))
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = he
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = O
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	p = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = p
	af = base.I64_extend_i32_u(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = -536561673885512
	switch ab + -1 {
	case 0:
		goto af
	default:
	case 3:
		goto ag
	}
ah:
	P = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = P
	r = *(*float64)(unsafe.Add(a, uint32(l4)))
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto g
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ai
	}
	ak = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(ak) {
		goto aj
	}
	al = ak
ak:
	Q = al
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Q
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	am = l + -1
	if 3 < uint64(am) {
		goto h
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto al
	}
	an = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(an) {
		goto am
	}
	ao = an
an:
	R = ao
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = R
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	n = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ap = n + -1
	if 3 < uint64(ap) {
		goto i
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ao
	}
	aq = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aq) {
		goto ap
	}
	ar = aq
aq:
	S = ar
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = S
	g = *(*float64)(unsafe.Add(a, uint32(l7)))
	o = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	as = o + -1
	if 3 < uint64(as) {
		goto j
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ar
	}
	at = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(at) {
		goto as
	}
	au = at
at:
	T = au
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = T
	s = *(*float64)(unsafe.Add(a, uint32(l8)))
	av = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	aw = av + -1
	if 3 < uint64(aw) {
		goto k
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto au
	}
	ax = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(ax) {
		goto av
	}
	ay = ax
aw:
	U = ay
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = U
	t = *(*float64)(unsafe.Add(a, uint32(l9)))
	az = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	aA = az + -1
	if 3 < uint64(aA) {
		goto l
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ax
	}
	aB = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(aB) {
		goto ay
	}
	aC = aB
az:
	V = aC
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = V
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dL
	Fn9895(m, b+2144, b+1712, b+1696, b+1680, 8, b+2160)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dN
	Fn7783(m, b+2496, b+1664)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = W
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dO
	if 1 < uint64(W+-1) {
		goto aA
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) != 1 {
		goto m
	}
J:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = X
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dT
	if 1 < uint64(X+-1) {
		goto aB
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) != 1 {
		goto n
	}
K:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aE
	dY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dZ
	cu = Fn10129(m, b+1584, 127784, 1)
	a = m.M
	if cu == 0 {
		u = e
		q = l
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(aF+-1) {
		goto aC
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto L
	}
	u = e
	q = l
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = y
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	hf = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aH
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d2
	Fn10157(m, b+2544, b+1552, 466256, 4230312)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if 1 < uint64(aI+-1) {
		goto aD
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		goto o
	}
aE:
	bZ = float64(480)
aF:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = bZ
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(l9))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(aK+-1) {
		goto aG
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto M
	}
N:
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aL+-1) {
		goto aH
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto O
	}
c:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if 1 < uint64(a3+-1) {
		goto aI
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) == 1 {
		goto P
	}
Q:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if 1 < uint64(bm+-1) {
		goto aJ
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto R
	}
b:
	bN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bN
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(ad)
	ae = A + ad
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+128)))
	hM = *(*float64)(unsafe.Add(a, uint32(ae)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = hM
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = x
	bP = 4691804544525402112
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g7
	Fn9876(m, b+2144, b+80, b+64, b+48, b+32)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dx == 0 {
		goto aK
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hb
	Fn10004(m, l0, b+16, b)
	a = m.M
aL:
	m.G0 = b + 4640
	return
a:
	return
ag:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto ah
	}
aM:
	dz = Fn9997(m, p)
	a = m.M
	P = dz
	goto C
af:
	ag = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ag) {
		goto aN
	}
	ah = ag
aO:
	P = ah
	goto C
aN:
	ah = 9221120237041090560
	goto aO
g:
	Q = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto D
ai:
	if base.F64_ge(r, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto g
	}
aP:
	dA = Fn9997(m, r)
	a = m.M
	Q = dA
	goto D
aj:
	al = 9221120237041090560
	goto ak
h:
	R = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto E
al:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aQ
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
aQ:
	dB = Fn9997(m, e)
	a = m.M
	R = dB
	goto E
am:
	ao = 9221120237041090560
	goto an
i:
	S = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto F
ao:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto i
	}
aR:
	dC = Fn9997(m, f)
	a = m.M
	S = dC
	goto F
ap:
	ar = 9221120237041090560
	goto aq
j:
	T = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto G
ar:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
aS:
	dD = Fn9997(m, g)
	a = m.M
	T = dD
	goto G
as:
	au = 9221120237041090560
	goto at
k:
	U = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto H
au:
	if base.F64_ge(s, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto k
	}
aT:
	dE = Fn9997(m, s)
	a = m.M
	U = dE
	goto H
av:
	ay = 9221120237041090560
	goto aw
l:
	V = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto I
ax:
	if base.F64_ge(t, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto l
	}
aU:
	dF = Fn9997(m, t)
	a = m.M
	V = dF
	goto I
ay:
	aC = 9221120237041090560
	goto az
m:
	dR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dS
	Fn7783(m, b+2576, b+1632)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto J
aA:
	if W == 0 {
		goto m
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dQ
	cq = Fn10003(m, b+1648)
	a = m.M
	if cq != 0 {
		goto J
	}
	goto m
n:
	dW = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dX
	Fn7783(m, b+2576, b+1600)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto K
aB:
	if X == 0 {
		goto n
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dV
	cs = Fn10003(m, b+1616)
	a = m.M
	if cs != 0 {
		goto K
	}
	goto n
L:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	u = float64(0)
	q = aG
	goto e
aC:
	if aF == 0 {
		u = e
		q = l
		goto e
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d1
	cv = Fn10003(m, b+1568)
	a = m.M
	if cv == 0 {
		u = e
		q = l
		goto e
	}
	goto L
o:
	bZ = float64(0)
	goto aF
aD:
	if aI == 0 {
		goto o
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d4
	cx = Fn10003(m, b+1536)
	a = m.M
	if cx != 0 {
		goto aE
	}
	goto o
M:
	d8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d9
	cz = Fn10129(m, b+1504, 127432, 1)
	a = m.M
	if cz != 0 {
		goto aV
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eb
	cA = Fn10129(m, b+1488, 127440, 1)
	a = m.M
	if cA == 0 {
		goto aW
	}
aV:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4691804269647495168
	goto b
aG:
	if aK == 0 {
		goto N
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d7
	cy = Fn10003(m, b+1520)
	a = m.M
	if cy == 0 {
		goto N
	}
	goto M
aW:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4683505568197902336
	goto b
O:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(aM+-1) {
		goto aX
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		goto c
	}
aY:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if 1 < uint64(aN+-1) {
		goto aZ
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto S
	}
	j = g
	i = o
p:
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	ei = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ej
	cE = Fn10129(m, b+1424, 127432, 1)
	a = m.M
	if cE == 0 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4683494573081624576
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if 1 < uint64(aP+-1) {
		goto a1
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto T
	}
U:
	cO = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if cO != 1 {
		goto a2
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eD
a3:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = Y
	hj = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	cd = base.F64_add(hj, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l7))) = cd
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	h = cd
	d = Y
d:
	eG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eJ
	Fn9558(m, b+2576, b+1296, b+1280)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if B < 6 {
		z = h
		w = d
		goto f
	}
	hk = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.B2i32(B == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hk) == 0) != 0 {
		z = h
		w = d
		goto f
	}
	if B|128 == 195 {
		z = h
		w = d
		goto f
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aT
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eL
	aU = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aT
	Fn9293(m, b+2560, b+1264, b+1248)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ce = h
	aV = d
a4:
	aW = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aX
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aX
	Fn9233(m, b+2144, b+1232, b+1216)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aY
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eQ
	if aY != 1 {
		goto V
	}
	if aV != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	hl = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_add(hl, ce)
q:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = eY
a5:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a1
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e0
	a2 = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a1
	Fn9233(m, b+2432, b+1136, b+1120)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if e1 != 1 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	hn = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_add(hn, float64(0))
	ac = 1
a7:
	if ac == 0 {
		goto W
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if e7 != 1 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	ho = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	hp = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(ho, hp)
	goto b
aH:
	if aL == 0 {
		goto c
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ed
	cB = Fn10003(m, b+1472)
	a = m.M
	if cB == 0 {
		goto c
	}
	goto O
aX:
	if aM == 0 {
		goto c
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ef
	cC = Fn10003(m, b+1456)
	a = m.M
	if cC == 0 {
		goto c
	}
	goto aY
S:
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	j = float64(0)
	i = aO
	goto p
aZ:
	if aN == 0 {
		j = g
		i = o
		goto p
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eh
	cD = Fn10003(m, b+1440)
	a = m.M
	if cD == 0 {
		j = g
		i = o
		goto p
	}
	goto S
f:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eN
	ce = z
	aV = w
	goto a4
a0:
	eq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = er
	cI = Fn10129(m, b+1360, 127456, 2)
	a = m.M
	if cI == 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4683494023325810688
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if 1 < uint64(aR+-1) {
		goto a9
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto X
	}
Y:
	cM = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if cM != 1 {
		goto ba
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ez
bb:
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = aS
	hi = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	cc = base.F64_add(hi, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l7))) = cc
	h = cc
	d = aS
	goto d
T:
	cG = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if cG != 1 {
		goto bc
	}
	em = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = en
bd:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = v
	hg = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(hg, float64(1))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = v
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l7))) = aQ
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l8))) = aQ
	h = float64(0)
	d = v
	goto d
a1:
	if aP == 0 {
		goto U
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = el
	cF = Fn10003(m, b+1408)
	a = m.M
	if cF == 0 {
		goto U
	}
	goto T
bc:
	eo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ep
	Fn9062(m, b+2144, b+1392)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto bd
a8:
	if q != 1 {
		h = j
		d = i
		goto d
	}
	if n != 1 {
		h = j
		d = i
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_add(u, f)
	z = j
	w = i
	goto f
X:
	cK = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if cK != 1 {
		goto be
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ev
bf:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	hh = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(hh, float64(1))
	h = j
	d = i
	goto d
a9:
	if aR == 0 {
		goto Y
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = et
	cJ = Fn10003(m, b+1344)
	a = m.M
	if cJ == 0 {
		goto Y
	}
	goto X
be:
	ew = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ex
	Fn9062(m, b+2144, b+1328)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto bf
ba:
	eA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eB
	Fn9062(m, b+2144, b+1312)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto bb
a2:
	eE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eF
	Fn9062(m, b+2144, b+1376)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto a3
V:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eU
	Fn9558(m, b+2528, b+1200, b+1184)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if C < 6 {
		goto q
	}
	hm = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hm) == 0) != 0 {
		goto q
	}
	if C|128 == 195 {
		goto q
	}
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aZ
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eW
	a0 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aZ
	Fn9293(m, b+2512, b+1168, b+1152)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto a5
a6:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e5
	Fn9558(m, b+2416, b+1104, b+1088)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	ac = base.B2i32(e6 == 1)
	goto a7
W:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fb
	Fn9558(m, l4, b+1072, b+1056)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
P:
	D = base.I32_wrap_i64(n)
	if D < 6 {
		goto r
	}
	if D != 7 {
		goto bg
	}
	if base.I32_trunc_sat_f64_u(f) == 0 {
		goto r
	}
bg:
	if D|128 == 195 {
		goto r
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a4
	a5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a5
	fe = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a4
	Fn9293(m, b+2576, b+1024, b+1008)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
bh:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a6
	a7 = 4683494573081624576
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a6
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fj
	Fn9233(m, b+2560, b+992, b+976)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if E < 6 {
		goto s
	}
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hq) == 0) != 0 {
		goto s
	}
	if E|128 == 195 {
		goto s
	}
	a8 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a9
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a9
	Fn9293(m, b+2144, b+960, b+944)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fn
bi:
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ba
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fr
	bb = 4691797397699821568
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ba
	Fn9233(m, b+2528, b+928, b+912)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if fs != 1 {
		goto Z
	}
	if bc != 1 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	hr = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	hs = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_add(hr, hs)
t:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fA
bj:
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bf
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fC
	bg = 4691801933185286144
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bf
	Fn9233(m, b+2416, b+832, b+816)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if c6 != 1 {
		goto bk
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fE
bl:
	hu = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	ch = base.F64_add(hu, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = ch
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bh
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if fH != bh {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 1
	hv = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_add(ch, hv)
u:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fP
bn:
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bk
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fR
	bl = 4691797397699821568
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bk
	Fn9233(m, b+2352, b+720, b+704)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if fS != 1 {
		goto aa
	}
	if bc != 1 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	hy = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(hx, hy)
	goto b
aI:
	if a3 == 0 {
		goto Q
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fd
	cY = Fn10003(m, b+1040)
	a = m.M
	if cY == 0 {
		goto Q
	}
	goto P
r:
	fg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fh
	goto bh
s:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fp
	goto bi
Z:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fw
	Fn9558(m, b+2512, b+896, b+880)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if F < 6 {
		goto t
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ht) == 0) != 0 {
		goto t
	}
	if F|128 == 195 {
		goto t
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bd
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fy
	be = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bd
	Fn9293(m, b+2432, b+864, b+848)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto bj
bk:
	fF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fG
	Fn9062(m, b+2144, b+800)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto bl
bm:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fL
	Fn9558(m, b+2384, b+784, b+768)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	if G < 6 {
		goto u
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hw) == 0) != 0 {
		goto u
	}
	if G|128 == 195 {
		goto u
	}
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bi
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fN
	bj = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bi
	Fn9293(m, b+2368, b+752, b+736)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto bn
aa:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fW
	Fn9558(m, l4, b+688, b+672)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto b
R:
	H = base.I32_wrap_i64(n)
	if H < 6 {
		goto v
	}
	if H != 7 {
		goto bo
	}
	if base.I32_trunc_sat_f64_u(f) == 0 {
		goto v
	}
bo:
	if H|128 == 195 {
		goto v
	}
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bn
	bo = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bo
	fZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bn
	Fn9293(m, b+2576, b+640, b+624)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
bp:
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bp
	bq = 4683494573081624576
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f4
	Fn9233(m, b+2560, b+608, b+592)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if I < 6 {
		goto w
	}
	hz = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hz) == 0) != 0 {
		goto w
	}
	if I|128 == 195 {
		goto w
	}
	br = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bs
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bs
	Fn9293(m, b+2144, b+576, b+560)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f8
bq:
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bt
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gc
	bu = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bt
	Fn9233(m, b+2528, b+544, b+528)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if gd != 1 {
		goto ab
	}
	if o != 1 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	hA = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_add(hA, g)
x:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gl
br:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bx
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gn
	by = 4691797535138775040
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	Fn9233(m, b+2416, b+448, b+432)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if gp != 1 {
		goto ac
	}
	if bz != 1 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	hC = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	hD = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_add(hC, hD)
y:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gx
bs:
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bC
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gz
	bD = 4691801933185286144
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	Fn9233(m, b+2368, b+352, b+336)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if n != 1 {
		goto ad
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if gA != 1 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_add(hF, f)
z:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gI
bt:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bG
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gK
	bH = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bG
	Fn9233(m, b+2320, b+256, b+240)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if dq != 1 {
		goto bu
	}
	gL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gM
bv:
	hH = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	ck = base.F64_add(hH, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ck
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bI
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if gP != bI {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	hI = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_add(ck, hI)
A:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gX
bx:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bL
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gZ
	bM = 4691797535138775040
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	Fn9233(m, b+2256, b+144, b+128)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if g0 != 1 {
		goto ae
	}
	if bz != 1 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	hK = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	hL = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(hK, hL)
	goto b
aJ:
	if bm == 0 {
		goto b
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fY
	dc = Fn10003(m, b+656)
	a = m.M
	if dc == 0 {
		goto b
	}
	goto R
v:
	f1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = f2
	goto bp
w:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ga
	goto bq
ab:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gh
	Fn9558(m, b+2512, b+512, b+496)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if J < 6 {
		goto x
	}
	hB = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hB) == 0) != 0 {
		goto x
	}
	if J|128 == 195 {
		goto x
	}
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bv
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gj
	bw = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bv
	Fn9293(m, b+2432, b+480, b+464)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto br
ac:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gt
	Fn9558(m, b+2400, b+416, b+400)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if K < 6 {
		goto y
	}
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hE) == 0) != 0 {
		goto y
	}
	if K|128 == 195 {
		goto y
	}
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bA
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gv
	bB = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	Fn9293(m, b+2384, b+384, b+368)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto bs
ad:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gE
	Fn9558(m, b+2352, b+320, b+304)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if L < 6 {
		goto z
	}
	hG = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.B2i32(L == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hG) == 0) != 0 {
		goto z
	}
	if L|128 == 195 {
		goto z
	}
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gG
	bF = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	Fn9293(m, b+2336, b+288, b+272)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto bt
bu:
	gN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gO
	Fn9062(m, b+2144, b+224)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto bv
bw:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gT
	Fn9558(m, b+2288, b+208, b+192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if N < 6 {
		goto A
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hJ) == 0) != 0 {
		goto A
	}
	if N|128 == 195 {
		goto A
	}
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bJ
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gV
	bK = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	Fn9293(m, b+2272, b+176, b+160)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto bx
ae:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g4
	Fn9558(m, l4, b+112, b+96)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
aK:
	hc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hd
	goto aL
}
func Fn9977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	mB = Fn9969(m, g, b9, l0)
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ce*58+gD)+uint32(_consts[37]))))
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
	*(*int32)(unsafe.Add(a, _consts[38])) = 61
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
	pF = Fn9969(m, b+496, 256, l0)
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
	pH = Fn9969(m, b+496, lq, l0)
	a = m.M
w:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pI&32 != 0 {
		goto aZ
	}
	pJ = Fn9969(m, a7, af, l0)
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
	pM = Fn9969(m, b+496, 256, l0)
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
	pO = Fn9969(m, b+496, ls, l0)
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
	pR = Fn9969(m, b+496, 256, l0)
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
	pT = Fn9969(m, b+496, lu, l0)
	a = m.M
V:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pU&32 != 0 {
		goto bc
	}
	pV = Fn9969(m, ay, b2, l0)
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
	pY = Fn9969(m, b+496, 256, l0)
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
	p0 = Fn9969(m, b+496, lw, l0)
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
	a7 = 33554461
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
	Fn17967(m, b+224, mk, mj, aj, ak)
	a = m.M
	qm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	Fn17967(m, b+208, qm, qn, aj, ak)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	qp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn17967(m, b+192, qo, qp, aj, ak)
	a = m.M
	qq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn17967(m, b+176, qq, qr, aj, ak)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Fn17967(m, b+160, qs, qt, aj, ak)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	qv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn17967(m, b+144, qu, qv, aj, ak)
	a = m.M
	qw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn17967(m, b+128, qw, qx, aj, ak)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Fn17967(m, b+112, qy, qz, aj, ak)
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
	Fn17969(m, bU, E, u^mn, b7, b6^mn)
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
	Fn17969(m, bV, b7, b6, qC, qD)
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
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[39]))))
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
	Fn17969(m, b0, fG, bh, qS, qT^int64(-9223372036854775807-1))
	a = m.M
	qU = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	qV = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(kY))) = qV
	*(*int64)(unsafe.Add(a, uint32(kY)+8)) = qU
	m.G0 = b0 + e2
	qW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	qX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = 0
	Fn17967(m, b, qW, qX, r, 4612530443357519872)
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
		a0 = 35128272
		goto j
	}
	if base.B2i32(r|w|(0|fH) == 0) == 0 {
		goto bz
	}
	a0 = 35128280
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
		a1 = 35128272
		goto k
	}
	if base.B2i32(x|w|(0|fI) == 0) == 0 {
		goto bE
	}
	a1 = 35128280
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
	pf = Fn9969(m, b+7872, 256, l0)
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
	ph = Fn9969(m, b+7872, lg, l0)
	a = m.M
y:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pi&32 != 0 {
		goto bR
	}
	pj = Fn9969(m, ks, kN, l0)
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
	pm = Fn9969(m, b+7872, 256, l0)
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
	po = Fn9969(m, b+7872, li, l0)
	a = m.M
z:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pp&32 != 0 {
		goto bY
	}
	pq = Fn9969(m, b+448, b1, l0)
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
	pt = Fn9969(m, b+7872, 256, l0)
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
	pv = Fn9969(m, b+7872, lk, l0)
	a = m.M
ab:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pw&32 != 0 {
		goto b5
	}
	px = Fn9969(m, e1, lc, l0)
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
	pA = Fn9969(m, b+7872, 256, l0)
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
	pC = Fn9969(m, b+7872, lm, l0)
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
	oW = Fn9969(m, b+7872, 256, l0)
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
	oY = Fn9969(m, b+7872, kp, l0)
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
	oL = Fn9969(m, aX, kj, l0)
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
	oP = Fn9969(m, bT, 256, l0)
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
	oR = Fn9969(m, bT, kn, l0)
	a = m.M
ad:
	m.G0 = bT + 256
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oS&32 != 0 {
		goto B
	}
	oT = Fn9969(m, ey, A-ey, l0)
	a = m.M
	goto B
cE:
	a5 = y
	ay = g
	af = 0
	ag = d
	a6 = i
	a7 = 33554461
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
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
	Fn9978(m, l3+16, gf, l2)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gg == 0 {
		N = 2
		goto c
	}
	Fn9978(m, l3+32, gg, l2)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if gh == 0 {
		N = 3
		goto c
	}
	Fn9978(m, l3+48, gh, l2)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if gi == 0 {
		N = 4
		goto c
	}
	Fn9978(m, l3+64, gi, l2)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if gj == 0 {
		N = 5
		goto c
	}
	Fn9978(m, l3+80, gj, l2)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if gk == 0 {
		N = 6
		goto c
	}
	Fn9978(m, l3+96, gk, l2)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if gl == 0 {
		N = 7
		goto c
	}
	Fn9978(m, l3+112, gl, l2)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gm == 0 {
		N = 8
		goto c
	}
	Fn9978(m, l3+128, gm, l2)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gn == 0 {
		N = 9
		goto c
	}
	Fn9978(m, l3+144, gn, l2)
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
	Fn9978(m, b+416, aE, l2)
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
	aI = 33554471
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
		aJ = 35128272
		goto l
	}
	if base.B2i32(be|o|(9223090561878065152|fr) == 0) == 0 {
		goto dg
	}
	aJ = 35128280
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
	nA = Fn9969(m, b+7872, 256, l0)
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
	nC = Fn9969(m, b+7872, hy, l0)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = nD
E:
	if bw&32 != 0 {
		hz = bw
		goto dw
	}
	nE = Fn9969(m, aI, ab, l0)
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
	hB = 33554805
dz:
	if hA != 0 {
		goto dA
	}
	hC = 33554809
dB:
	if hv|hw != 0 {
		goto dC
	}
	hD = hC
dD:
	nG = Fn9969(m, hD, 3, l0)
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
	nJ = Fn9969(m, b+7872, 256, l0)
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
	nL = Fn9969(m, b+7872, hF, l0)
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
	nu = Fn9969(m, bv, 256, l0)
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
	nw = Fn9969(m, bv, hk, l0)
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
	nl = Fn9969(m, bu, 256, l0)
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
	nn = Fn9969(m, bu, hf, l0)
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
	g8 = 33554461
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
	g4 = 33554819
ea:
	bq = g4
	goto ak
c6:
	m4 = 0
	gY = *(*int32)(unsafe.Add(a, _consts[38]))
	gZ = *(*int32)(unsafe.Add(a, _consts[40]))
	if gZ != 0 {
		g1 = gZ
		goto eb
	}
	g0 = 35128704
	*(*int32)(unsafe.Add(a, _consts[40])) = g0
	g1 = g0
eb:
	if 76 < uint32(gY) {
		goto ec
	}
	g2 = gY
ed:
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(g2<<1)+uint32(_consts[41]))))
	m6 = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	m7 = Fn9972(m, m5+35111352, m6)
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
	bp = 33554461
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
	gN = 33554461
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
	gK = 33554461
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
	bp = 33554461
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
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fn)&15)+uint32(_consts[39]))))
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
	Z = int32(uint32(dv)>>4) + 33554461
	goto d
em:
	gP = d
	goto en
ej:
	if i&2048 != 0 {
		bo = 1
		bp = 33554462
		bd = da
		goto s
	}
	gQ = i & 1
	if gQ != 0 {
		goto ez
	}
	gR = 33554461
eA:
	bo = gQ
	bp = gR
	bd = da
	goto s
ez:
	gR = 33554463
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
	ne = Fn9969(m, bs, 256, l0)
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
	ng = Fn9969(m, bs, ha, l0)
	a = m.M
I:
	m.G0 = bs + 256
	aa = dF
	goto m
eE:
	dG = aF
	goto eF
dV:
	nh = Fn9974(m, hd, hc, 0)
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
	nq = Fn9969(m, b+372, dP, l0)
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
	no = Fn9974(m, hi, hh, 0)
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
		aI = 33554474
		goto ah
	}
	dT = i & 1
	if dT != 0 {
		goto eO
	}
	hm = 33554472
eP:
	f = dc
	ab = dT
	cr = base.B2i32(dT == 0)
	aI = hm
	goto ah
eO:
	hm = 33554477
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
	aJ = 35128288
	goto l
eU:
	if o^be|(f^R) == 0 {
		goto eV
	}
	hr = 35128296
eW:
	aJ = hr
	goto l
eT:
	if o^be|(f^R) == 0 {
		goto eX
	}
	hq = 35128296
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
	aJ = 35128288
	goto l
eR:
	ho = base.B2i32(uint64(o) < uint64(be))
	goto eS
eZ:
	hp = base.B2i32(uint64(be) < uint64(o))
	goto e0
eX:
	hq = 35128280
	goto eY
eV:
	hr = 35128280
	goto eW
dh:
	hs = 1
	goto di
dl:
	hH = b + 352
	nM = m.G0
	bx = nM - 16
	m.G0 = bx
	nN = Fn17971(m, o, f, o, f)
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
	Fn17969(m, bA, lR, lS, lR, lS)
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
		aN = 35128272
		goto n
	}
	if base.B2i32(v|E|(0|fs) == 0) == 0 {
		goto e4
	}
	aN = 35128280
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
	hB = 33554602
	goto dz
dA:
	hC = 33554638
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
	Fn17984(m, bx, o, f, (by+1)&cu)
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
	Fn17983(m, cw, ft, b5&281474976710655|281474976710656, (111-h2)&127)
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
	Fn17969(m, bD, ft, b5, qc, qd^int64(-9223372036854775807-1))
	a = m.M
	qe = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	qf = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(h6))) = qf
	*(*int64)(unsafe.Add(a, uint32(h6)+8)) = qe
	m.G0 = bD + h7
	qg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	q = 0
	Fn17967(m, b+272, qg, qh, q, 4619810130798575616)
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
		aO = 35128272
		goto o
	}
	if base.B2i32(q|az|(0|fu) == 0) == 0 {
		goto fn
	}
	aO = 35128280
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
	Fn17969(m, bH, K, F, 0, fz)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(iV))) = ql
	*(*int64)(unsafe.Add(a, uint32(iV)+8)) = qk
	m.G0 = bH + iW
	bg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	iX = 35128272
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
	at = 35128280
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
	of = Fn9969(m, b+7872, 256, l0)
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
	oh = Fn9969(m, b+7872, jN, l0)
	a = m.M
N:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oi&32 != 0 {
		goto gm
	}
	oj = Fn9969(m, aI, ab, l0)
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
	om = Fn9969(m, b+7872, 256, l0)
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
	oo = Fn9969(m, b+7872, jP, l0)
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
	os = Fn9969(m, aU, al-aU, l0)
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
	ou = Fn9969(m, 33554817, 1, l0)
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
	oB = Fn9969(m, bR, 256, l0)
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
	oD = Fn9969(m, bR, kd, l0)
	a = m.M
at:
	m.G0 = bR + 256
	goto B
e8:
	Fn17967(m, b+320, E, u, 0, 4619285842798575616)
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
	aN = 35128288
	goto n
gT:
	if E^v|(u^v) == 0 {
		goto gU
	}
	hS = 35128296
gV:
	aN = hS
	goto n
gS:
	if E^v|(u^v) == 0 {
		goto gW
	}
	hR = 35128296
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
	aN = 35128288
	goto n
gQ:
	hP = base.B2i32(uint64(E) < uint64(v))
	goto gR
gY:
	hQ = base.B2i32(uint64(v) < uint64(E))
	goto gZ
gW:
	hR = 35128280
	goto gX
gU:
	hS = 35128280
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
	Fn17984(m, bC, base.I64_extend_i32_u(aq), 0, 112-h5)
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
	aO = 35128288
	goto o
g4:
	if az^q|(S^q) == 0 {
		goto g5
	}
	ic = 35128296
g6:
	aO = ic
	goto o
g3:
	if az^q|(S^q) == 0 {
		goto g7
	}
	ib = 35128296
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
	aO = 35128288
	goto o
g1:
	h9 = base.B2i32(uint64(az) < uint64(q))
	goto g2
g9:
	ia = base.B2i32(uint64(q) < uint64(az))
	goto ha
g7:
	ib = 35128280
	goto g8
g5:
	ic = 35128280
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
	at = 35128288
	goto i
ho:
	if bg^K|(ai^F) == 0 {
		goto hp
	}
	i3 = 35128296
hq:
	at = i3
	goto i
hn:
	if bg^K|(ai^F) == 0 {
		goto hr
	}
	i2 = 35128296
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
	at = 35128288
	goto i
hl:
	i0 = base.B2i32(uint64(bg) < uint64(K))
	goto hm
ht:
	i1 = base.B2i32(uint64(K) < uint64(bg))
	goto hu
hr:
	i2 = 35128280
	goto hs
hp:
	i3 = 35128280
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
	ox = Fn9969(m, eJ, j9, l0)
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
	oH = Fn9969(m, aW, 1, l0)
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
	oJ = Fn9969(m, 33554817, 1, l0)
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
	Fn17967(m, b+240, mg, mf, 0, 4612530443357519872)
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
	Fn17969(m, bW, E, u, b7, b6)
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
	Fn17969(m, bX, qK, qL, b7, b6^int64(-9223372036854775807-1))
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
	Fn17983(m, cZ, fG, bh&281474976710655|281474976710656, (111-kP)&127)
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
	Fn17984(m, bZ, base.I64_extend_i32_u(kW), mp, 112-kX)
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
	a0 = 35128288
	goto j
h7:
	if w^r|(p^r) == 0 {
		goto h8
	}
	k3 = 35128296
h9:
	a0 = k3
	goto j
h6:
	if w^r|(p^r) == 0 {
		goto ia
	}
	k2 = 35128296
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
	a0 = 35128288
	goto j
h4:
	k0 = base.B2i32(uint64(w) < uint64(r))
	goto h5
ic:
	k1 = base.B2i32(uint64(r) < uint64(w))
	goto id
ia:
	k2 = 35128280
	goto ib
h8:
	k3 = 35128280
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
	a1 = 35128288
	goto k
ij:
	if w^x|(p^x) == 0 {
		goto ik
	}
	la = 35128296
il:
	a1 = la
	goto k
ii:
	if w^x|(p^x) == 0 {
		goto im
	}
	k9 = 35128296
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
	a1 = 35128288
	goto k
ig:
	k7 = base.B2i32(uint64(w) < uint64(x))
	goto ih
io:
	k8 = base.B2i32(uint64(x) < uint64(w))
	goto ip
im:
	k9 = 35128280
	goto in
ik:
	la = 35128280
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

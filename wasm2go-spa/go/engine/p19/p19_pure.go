package p19

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p18"
	"math"
	"unsafe"
)

func Fn36(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, dr, ds, dt, du, aE, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, aF, aG, dG, dH, dI, dJ, dK, o, aH, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, aI, aJ, dU, dV, dW, dX, aK, aL, dY, dZ, d0, d1, aM int64
	var aN, d2, d3, d4, d5, d6, d7, d8, aO, aP, d9, ea, eb, ec, ed, ee int64
	var aQ, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, aR, aS, er int64
	var es, et, eu, aT, ev, ew, ex, ey, aU, ez, eA, aV, eB, eC, eD, eE int64
	var eF, eG, eH, p, aW, L, N, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, aX, aY, e4 int64
	var e5, e6, e7, ah, aZ, a0, e8, e9, a1, a2, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, fm, a3, a4, fn, fo, fp, fq, fr, a5, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, a6, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, a7, a8, fQ, fR, fS, fT, fU, a9 int64
	var fV, fW, fX, ba, bb, h, bc, bd, be, fY, f, fZ, f0, f1, f2, f3 int64
	var f4, bf, bg, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, gp, bh, gq, gr, bi, gs, bj, gt, gu, gv int64
	var gw, ai, bk, gx, gy, bl, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, bm, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, bn, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, bo, bp, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, bq, ho, hp int64
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV int64
	var hW, hX, hY, br, hZ, h0, h1, h2, h3, h4, aj, bs, h5, h6, bt, h7 int64
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, bu, bv int64
	var in, io, ip, iq, ir, bw, is, it, iu, iv, iw, bx, by, ix, iy, i int64
	var bz, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, b, iJ, D, iK, iL, iM, bA, bB, bC, iN, iO, bD, bE, bF, iP int32
	var iQ, j, e, ak, iR, iS, iT, iU, iV, bG, iW, bH, bI, al, O, iX int32
	var iY, iZ, i0, P, i1, i2, Q, bJ, bK, bL, E, i3, i4, bM, i5, i6 int32
	var i7, i8, i9, ja, jb, am, jc, jd, je, jf, jg, bN, jh, bO, ji, bP int32
	var jj, bQ, bR, an, R, jk, jl, jm, jn, S, jo, jp, T, bS, bT, bU int32
	var q, jq, bV, jr, js, jt, bW, ju, bX, bY, ao, U, jv, jw, jx, jy int32
	var V, jz, jA, W, bZ, b0, b1, g, jB, jC, b2, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, jN, jO, b3, jP, b4, b5, jQ, jR, jS, jT, b6 int32
	var jU, b7, b8, jV, jW, jX, jY, jZ, j0, j1, j2, j3, b9, ca, cb, j4 int32
	var j5, cc, cd, ce, j6, j7, j8, j9, ka, kb, kc, kd, cf, cg, ch, ke int32
	var kf, ci, cj, ck, ap, X, kg, kh, ki, F, Y, cl, kj, kk, kl, km int32
	var kn, d, aq, ko, kp, kq, kr, cm, cn, co, ks, cp, cq, cr, ar, kt int32
	var ku, kv, kw, kx, G, r, ky, k, cs, ct, kz, Z, kA, H, s, kB int32
	var l, cu, cv, kC, aa, kD, kE, kF, kG, kH, kI, kJ, kK, kL, cw, kM int32
	var cx, cy, as, ab, kN, kO, kP, kQ, ac, kR, kS, ad, cz, cA, cB, cC int32
	var t, kT, cD, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, cE, ll int32
	var cF, cG, lm, ln, lo, cH, lp, cI, cJ, lq, lr, ls, lt, lu, cK, lv int32
	var cL, cM, lw, lx, ly, I, u, lz, n, cN, cO, lA, ae, lB, lC, lD int32
	var lE, lF, cP, cQ, cR, lG, lH, cS, cT, cU, at, af, lI, lJ, lK, J int32
	var ag, cV, lL, lM, lN, lO int32
	var v, cW, au, cX, w, cY, av, cZ, lP, K, aw, c0, lQ, lR, c1, c2 float64
	var lS, lT, c3, c4, lU, c5, lV, lW, lX, c6, lY, lZ, l5, l6, l7, x float64
	var c7, ax, c8, y, c9, ay, da, l8, z, db, az, dc, aA, l9, dd, de float64
	var A, df, aB, dg, B, dh, aC, di, ma, dj, dk, dl, dm, dn, mb, mc float64
	var do, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr float64
	var ms, mt, mu, C, dp, aD, dq float64
	c = 0
	iI = m.G0
	b = iI - 3168
	m.G0 = b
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
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ds
	Fn2612(m, b+3056, b+2288, 87904, 1457864)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = du
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	D = base.I32_wrap_i64(aE)
	if D != 9 {
		goto B
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dw
	Fn1099(m, b+3152, b+2256)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dy
C:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if dD == 1 {
		bA = b + 3056
		goto D
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dF
	Fn1001(m, b+3152, b+2240)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	bA = b + 3152
D:
	v = *(*float64)(unsafe.Add(a, uint32(bA)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
F:
	if D == 0 {
		goto G
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aF
	aG = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aG
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aF
	Fn1139(m, b+3040, b+2224, b+2208, -1554927784)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if dI == 1 {
		bD = b + 3040
		goto H
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dK
	Fn1001(m, b+3136, b+2192)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	bD = b + 3136
H:
	w = *(*float64)(unsafe.Add(a, uint32(bD)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
J:
	o = aE & 4294967295
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_s(bF & -129)
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aH
	Fn1531(m, b+3152, b+2176, 32800, b+2160, 1458008, 1)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dP
	iQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iQ != 7 {
		goto p
	}
	lP = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(lP) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	K = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = K
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	e = j + l1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2048)))
	aw = *(*float64)(unsafe.Add(a, uint32(e)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = base.I64_extend_i32_u(ak) & 255
	if 1 < uint32((ak+-1)&255) {
		goto K
	}
	c0 = float64(0)
	if base.F64_gt(aw, c0)|base.F64_lt(aw, c0) == 1 {
		goto q
	}
r:
	iE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iH
	Fn35(m, l0, l1, b+16, b)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
b:
	m.G0 = b + 3168
	return
a:
	return
B:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dA
	Fn2612(m, b+3152, b+2272, 32800, 1457936)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dC
	goto C
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		bB = 0
		goto L
	}
	cW = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cW)), v)
	if base.F64_lt(au, float64(0)) != 0 {
		goto M
	}
	cX = au
N:
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
L:
	bC = bB
	goto F
M:
	cX = base.F64_add(au, cW)
	goto N
s:
	cS = 72
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<1)+uint32(_consts[2]))))
	at = cT * 12
	af = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	lI = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	if uint32(lI) <= uint32(af) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3]))) = af + cU
	lJ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(lJ+int32(uint32(af)>>4)))) = uint8(cS)
	J = af
P:
	ag = j + J
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = J + 16
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = cV
	ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iy
	Fn2575(m, J, cV, b+112)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(J)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iz
	Fn682(m, b+2688, l1, b+96, b+80, b+64, b+48)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iD
	Fn2499(m, b+32)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = 7
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bx
	by = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bx
	goto s
Q:
	Fn2501(m, 42, 67560)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iw
	goto b
e:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hU
	Fn2612(m, b+2960, b+1152, 101720, 1460312)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hW
	Fn2612(m, b+2928, b+1136, 97008, 1460384)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hY
	Fn638(m, b+3152, b+1120)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	mp = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	br = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*uint8)(unsafe.Add(a, uint32(d)+2064)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(d)+2056)) = mp
	if uint32(base.I32_wrap_i64(br)) < 3 {
		goto f
	}
	lk = 0
	cE = *(*int32)(unsafe.Add(a, _consts[6]))
	if cE == lk {
		goto f
	}
	if uint32(l1) < uint32(cE) {
		goto R
	}
	ll = *(*int32)(unsafe.Add(a, _consts[7]))
	cF = int32(uint32(l1) >> 5)
	cG = ll + cF&134217472 + cF&224
	hZ = *(*int64)(unsafe.Add(a, uint32(cG)))
	h0 = *(*int64)(unsafe.Add(a, uint32(cG)+16))
	if hZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(h0^-1) == 0 {
		goto f
	}
R:
	lm = *(*int32)(unsafe.Add(a, _consts[8]))
	ln = 1
	*(*uint8)(unsafe.Add(a, uint32(lm+int32(uint32(l1)>>9)))) = uint8(ln)
f:
	*(*uint8)(unsafe.Add(a, uint32(d)+2016)) = uint8(o)
	mq = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+2008)) = mq
	if uint32(D) < 3 {
		goto g
	}
	lo = 0
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	if cH == lo {
		goto g
	}
	if uint32(l1) < uint32(cH) {
		goto S
	}
	lp = *(*int32)(unsafe.Add(a, _consts[7]))
	cI = int32(uint32(l1) >> 5)
	cJ = lp + cI&134217472 + cI&224
	h1 = *(*int64)(unsafe.Add(a, uint32(cJ)))
	h2 = *(*int64)(unsafe.Add(a, uint32(cJ)+16))
	if h1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(h2^-1) == 0 {
		goto g
	}
S:
	lq = *(*int32)(unsafe.Add(a, _consts[8]))
	lr = 1
	*(*uint8)(unsafe.Add(a, uint32(lq+int32(uint32(l1)>>9)))) = uint8(lr)
g:
	ls = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2096)) = uint8(ls)
	*(*int64)(unsafe.Add(a, uint32(d)+2088)) = 0
	lt = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2048)) = uint8(lt)
	*(*int64)(unsafe.Add(a, uint32(d)+2040)) = 4607182418800017408
	lu = 0
	cK = *(*int32)(unsafe.Add(a, _consts[6]))
	if cK == lu {
		goto t
	}
	if uint32(l1) < uint32(cK) {
		goto T
	}
	lv = *(*int32)(unsafe.Add(a, _consts[7]))
	cL = int32(uint32(l1) >> 5)
	cM = lv + cL&134217472 + cL&224
	h3 = *(*int64)(unsafe.Add(a, uint32(cM)))
	h4 = *(*int64)(unsafe.Add(a, uint32(cM)+16))
	if h3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(h4^-1) == 0 {
		goto t
	}
T:
	lw = *(*int32)(unsafe.Add(a, _consts[8]))
	lx = 1
	*(*uint8)(unsafe.Add(a, uint32(lw+int32(uint32(l1)>>9)))) = uint8(lx)
t:
	ly = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2032)) = uint8(ly)
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+2024)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aj
	bs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aj
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h6
	I = b + 1104
	u = b + 1088
	lz = m.G0
	n = lz - 32
	m.G0 = n
	bt = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if bt != 1 {
		goto U
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	mr = *(*float64)(unsafe.Add(a, uint32(I)))
	ms = *(*float64)(unsafe.Add(a, uint32(u)))
	ae = base.B2i32(h7 == 1) & base.F64_eq(mr, ms)
h:
	m.G0 = n + 32
	if ae != 0 {
		goto V
	}
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ig
	Fn190(m, b+3152, l1, b+1072, b+1056)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
V:
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ik
	Fn35(m, b+3152, l1, b+1040, b+1024)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(l3))) = im
	lD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if lD == 0 {
		goto Q
	}
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bu
	bv = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bv
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bu
	Fn1139(m, b+2864, b+1008, b+992, -1554927784)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if ip == 1 {
		cP = b + 2864
		goto W
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ir
	Fn1001(m, b+3152, b+976)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	cP = b + 3152
W:
	C = *(*float64)(unsafe.Add(a, uint32(cP)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	cR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
Y:
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_s(cR | 134221824)
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bw
	Fn1531(m, b+2880, b+960, 32800, b+944, 1460456, 1)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto c
Z:
	Fn2501(m, 42, 67560)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn2501(m, 42, 67560)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2501(m, 42, 67560)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn2501(m, 42, 67560)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2501(m, 42, 67560)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn2501(m, 42, 67560)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn2501(m, 42, 67560)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn2501(m, 42, 67560)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2501(m, 42, 67560)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2501(m, 42, 67560)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2501(m, 42, 67560)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2501(m, 42, 67560)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2501(m, 42, 67560)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		bE = 0
		goto al
	}
	cY = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), cY)), w)
	if base.F64_lt(av, float64(0)) != 0 {
		goto am
	}
	cZ = av
an:
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cZ))
al:
	bF = bE
	goto J
am:
	cZ = base.F64_add(av, cY)
	goto an
p:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e7
	Fn2612(m, b+3152, b+2144, 87936, 1459160)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ah
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aZ
	a0 = ah & 4294967295
	if a0 != 7 {
		goto ao
	}
	l7 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.I32_trunc_sat_f64_u(l7) == 0 {
		goto ap
	}
ao:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e9
	Fn2612(m, b+3152, b+2128, 94056, 1459232)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a1
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fb
	Fn112(m, b+3152, l1, b+2112)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if bC&128 == 0 {
		goto aq
	}
	if D != 9 {
		goto ar
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fd
	Fn1099(m, b+3152, b+2080)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ff
as:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if fk == 1 {
		b9 = b + 3056
		goto at
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fm
	Fn1001(m, b+3152, b+2064)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	b9 = b + 3152
at:
	x = *(*float64)(unsafe.Add(a, uint32(b9)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
av:
	if cb&256 == 0 {
		goto aw
	}
	if o == 0 {
		goto af
	}
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a3
	a4 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = a4
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a3
	Fn1139(m, b+2864, b+2048, b+2032, -1554927784)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if fp == 1 {
		cc = b + 2864
		goto ax
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fr
	Fn1001(m, b+3136, b+2016)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	cc = b + 3136
ax:
	y = *(*float64)(unsafe.Add(a, uint32(cc)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
az:
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_s(ce & -257)
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a5
	Fn1531(m, b+3152, b+2000, 32800, b+1984, 1459376, 1)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fC
	Fn58(m, b+3152, l1, b+1968, b+1952, b+1936)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fE
	goto c
q:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dT
	Fn2612(m, b+3152, b+688, 88000, 1458080)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aI
	iT = Fn2593(m, b+672, 92728, 6)
	a = m.M
	if iT == 0 {
		goto aA
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dX
	Fn35(m, l2, l1, b+656, b+640)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aK
	aL = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aL
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	Fn1531(m, b+3024, b+624, 88040, b+608, 1458656, 1)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d1
	bG = b + 2992
	iW = 2
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<1)+uint32(_consts[2]))))
	al = bH * 12
	O = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	iX = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
	if uint32(iX) <= uint32(O) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3]))) = O + bI
	iY = *(*int32)(unsafe.Add(a, _consts[5]))
	iZ = 7
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(O)>>4)))) = uint8(iZ)
	P = O
aC:
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bG))) = base.F64_convert_i32_u(P)
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = i2 + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(iW)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(i1)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	bJ = P + 16
	bK = 2147483647
	if uint32(bJ) < uint32(bK) {
		goto aD
	}
	bL = bK
aE:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bL
	lQ = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	E = j + base.I32_trunc_sat_f64_u(lQ)
	i3 = 1793
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(i3)
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = aM
	i4 = 2
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(i4)
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if bM != 0 {
		goto aF
	}
	i5 = Fn2581(m, 111656)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(i5)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aN
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d4
	Fn1456(m, b+3152, b+592, 1073960, b+576)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
aG:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if i8 == 0 {
		goto ak
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d8
	Fn1531(m, b+2976, b+560, 87936, b+544, 1458728, 1)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	aO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aO
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ea
	Fn579(m, l0, b+528, b+512)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	goto b
K:
	if ak&255 == 0 {
		goto r
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dR
	iR = Fn2487(m, b+704)
	a = m.M
	if iR == 0 {
		goto r
	}
	goto q
aA:
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ec
	Fn112(m, b+3152, l1, b+496)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = K
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2064)))
	lR = *(*float64)(unsafe.Add(a, uint32(e)+2056))
	*(*float64)(unsafe.Add(a, uint32(l2))) = lR
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(am) & 255
	if 1 < uint32((am+-1)&255) {
		goto aH
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto u
	}
	goto d
aB:
	i0 = Fn2503(m, bI, 7)
	a = m.M
	P = i0
	goto aC
aD:
	bL = bJ
	goto aE
aF:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(bM)
	goto aG
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = K
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aQ
	lS = *(*float64)(unsafe.Add(a, uint32(e)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = lS
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	Fn674(m, b+3152, l1, b+464, b+448)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ej
	je = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if je != 7 {
		goto aI
	}
	lT = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(lT) == 0 {
		goto v
	}
aI:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = el
	Fn2612(m, b+2976, b+432, 73896, 1458800)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = en
	jg = Fn2593(m, b+416, 94032, 1)
	a = m.M
	if jg == 0 {
		goto v
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ep
aJ:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eq
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aR
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = aR & 4294967295
	if aS == 7 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 4607182418800017408
aL:
	er = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eu
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1936)))
	if jh != 7 {
		goto w
	}
	lU = *(*float64)(unsafe.Add(a, uint32(e)+1928))
	if base.I32_trunc_sat_f64_u(lU) != 0 {
		goto w
	}
	aU = 7
	c6 = float64(0)
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = c6
	bW = b + 2896
	ju = 4
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX<<1)+uint32(_consts[2]))))
	ao = bX * 12
	U = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	jv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4])))
	if uint32(jv) <= uint32(U) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3]))) = U + bY
	jw = *(*int32)(unsafe.Add(a, _consts[5]))
	jx = 7
	*(*uint8)(unsafe.Add(a, uint32(jw+int32(uint32(U)>>4)))) = uint8(jx)
	V = U
aO:
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bW))) = base.F64_convert_i32_u(V)
	jz = 0
	jA = *(*int32)(unsafe.Add(a, _consts[0]))
	W = jA + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(ju)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(jz)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bZ = V + 16
	b0 = 2147483647
	if uint32(bZ) < uint32(b0) {
		goto aP
	}
	b1 = b0
aQ:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b1
	lY = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	g = j + base.I32_trunc_sat_f64_u(lY)
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = lZ
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ez)
	l5 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = l5
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(eA)
	jB = 1793
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(jB)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	jC = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(jC)
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if b2 != 0 {
		goto aR
	}
	jD = Fn2581(m, 111720)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(jD)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eD
	Fn1456(m, b+3152, b+368, 1074104, b+352)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
aS:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if jG == 0 {
		goto aj
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eH
	Fn1531(m, b+3152, b+336, 87936, b+320, 1458872, 1)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = p
	aW = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	Fn755(m, b+2704, l1, b+304, b+288, b+272, b+256)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+2712))
	if jJ == 0 {
		goto ai
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eL
	Fn1531(m, b+3088, b+240, 87856, b+224, 1408976, 1)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(l4))) = eN
	jL = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jL == 0 {
		goto ah
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eR
	Fn1531(m, b+3152, b+208, 4488, b+192, 1458944, 1)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eV
	Fn1531(m, b+3152, b+176, 87840, b+160, 1459016, 1)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = K
	*(*uint8)(unsafe.Add(a, uint32(e)+2016)) = uint8(o)
	l6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+2008)) = l6
	if uint32(D) < 3 {
		goto i
	}
	jO = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b3 == jO {
		goto i
	}
	if uint32(l1) < uint32(b3) {
		goto aT
	}
	jP = *(*int32)(unsafe.Add(a, _consts[7]))
	b4 = int32(uint32(l1) >> 5)
	b5 = jP + b4&134217472 + b4&224
	eY = *(*int64)(unsafe.Add(a, uint32(b5)))
	eZ = *(*int64)(unsafe.Add(a, uint32(b5)+16))
	if eY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eZ^-1) == 0 {
		goto i
	}
aT:
	jQ = *(*int32)(unsafe.Add(a, _consts[8]))
	jR = 1
	*(*uint8)(unsafe.Add(a, uint32(jQ+int32(uint32(l1)>>9)))) = uint8(jR)
i:
	jS = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+2064)) = uint8(jS)
	*(*int64)(unsafe.Add(a, uint32(e)+2056)) = 0
	jT = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b6 == jT {
		goto x
	}
	if uint32(l1) < uint32(b6) {
		goto aU
	}
	jU = *(*int32)(unsafe.Add(a, _consts[7]))
	b7 = int32(uint32(l1) >> 5)
	b8 = jU + b7&134217472 + b7&224
	e0 = *(*int64)(unsafe.Add(a, uint32(b8)))
	e1 = *(*int64)(unsafe.Add(a, uint32(b8)+16))
	if e0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(e1^-1) == 0 {
		goto x
	}
aU:
	jV = *(*int32)(unsafe.Add(a, _consts[8]))
	jW = 1
	*(*uint8)(unsafe.Add(a, uint32(jV+int32(uint32(l1)>>9)))) = uint8(jW)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
aV:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = e3
	if aS != 7 {
		goto aW
	}
	if base.I32_trunc_sat_f64_u(c3) == 0 {
		goto s
	}
aW:
	if o == 0 {
		goto ag
	}
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aX
	aY = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aY
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e4
	Fn1531(m, b+3152, b+144, 88040, b+128, 1459088, 1)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aH:
	if am&255 == 0 {
		goto d
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ee
	jc = Fn2487(m, b+480)
	a = m.M
	if jc == 0 {
		goto d
	}
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 0
	goto aJ
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 2
	bN = base.I32_trunc_sat_f64_u(c3)
	if bN != 0 {
		goto aX
	}
	c4 = float64(0)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = c4
	if bN == 0 {
		goto aV
	}
	goto aL
aX:
	c4 = float64(1)
	goto aY
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = K
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1904)))
	c5 = *(*float64)(unsafe.Add(a, uint32(e)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(bO) & 255
	lV = *(*float64)(unsafe.Add(a, uint32(e)+1912))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1920)))
	bP = b + 2880
	jj = 2
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<1)+uint32(_consts[2]))))
	an = bQ * 12
	R = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	jk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	if uint32(jk) <= uint32(R) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3]))) = R + bR
	jl = *(*int32)(unsafe.Add(a, _consts[5]))
	jm = 7
	*(*uint8)(unsafe.Add(a, uint32(jl+int32(uint32(R)>>4)))) = uint8(jm)
	S = R
a0:
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bP))) = base.F64_convert_i32_u(S)
	jo = 0
	jp = *(*int32)(unsafe.Add(a, _consts[0]))
	T = jp + S
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(jj)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(jo)
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 65536
	bS = S + 16
	bT = 2147483647
	if uint32(bS) < uint32(bT) {
		goto a1
	}
	bU = bT
a2:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bU
	lW = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	q = j + base.I32_trunc_sat_f64_u(lW)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(bO)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(ji)
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = lV
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = c5
	jq = 2
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(jq)
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if bV != 0 {
		goto a3
	}
	jr = Fn2581(m, 111688)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(jr)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ex
	Fn1456(m, b+3152, b+400, 1074032, b+384)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
a4:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	lX = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	aU = ey
	c6 = lX
	goto aM
aZ:
	jn = Fn2503(m, bR, 7)
	a = m.M
	S = jn
	goto a0
a1:
	bU = bS
	goto a2
a3:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(bV)
	goto a4
aN:
	jy = Fn2503(m, bY, 7)
	a = m.M
	V = jy
	goto aO
aP:
	b1 = bZ
	goto aQ
aR:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(b2)
	goto aS
ap:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hd
	Fn2612(m, b+3152, b+928, 87840, 1460528)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bo
	he = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hf
	Fn2612(m, b+3024, b+912, 88000, 1460600)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hj
	Fn2612(m, b+2992, b+896, 69488, 1460672)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hl
	cw = b + 2960
	kM = 2
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[2]))))
	as = cx * 12
	ab = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	kN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4])))
	if uint32(kN) <= uint32(ab) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3]))) = ab + cy
	kO = *(*int32)(unsafe.Add(a, _consts[5]))
	kP = 7
	*(*uint8)(unsafe.Add(a, uint32(kO+int32(uint32(ab)>>4)))) = uint8(kP)
	ac = ab
a6:
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_convert_i32_u(ac)
	kR = 0
	kS = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = kS + ac
	*(*uint16)(unsafe.Add(a, uint32(ad)+2)) = uint16(kM)
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(kR)
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = 65536
	cz = ac + 16
	cA = 2147483647
	if uint32(cz) < uint32(cA) {
		goto a7
	}
	cB = cA
a8:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cB
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	mm = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	t = cC + base.I32_trunc_sat_f64_u(mm)
	mn = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = mn
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(hm)
	mo = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = mo
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(hn)
	kT = 2
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(kT)
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[14])))
	if cD != 0 {
		goto a9
	}
	kU = Fn2581(m, 111768)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(kU)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bq
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hq
	Fn1456(m, b+3152, b+880, 1074176, b+864)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
ba:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hu
	Fn100(m, l2, l1, b+848, b+832)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hy
	Fn2612(m, b+3152, b+816, 68440, 1460744)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hA
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if kZ == 0 {
		goto ab
	}
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hE
	Fn1531(m, b+3152, b+800, 68440, b+784, 1460816, 1)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hG
	if o == 0 {
		goto aa
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hK
	Fn1531(m, b+3152, b+768, 87840, b+752, 1460888, 1)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hM
	k2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k2 == 0 {
		goto Z
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hQ
	Fn1531(m, b+3152, b+736, 4488, b+720, 1460960, 1)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hS
	goto b
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	aA = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = aA
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	d = kn + l1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	l9 = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = base.I64_extend_i32_u(aq) & 255
	if 1 < uint32((aq+-1)&255) {
		goto bb
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) != 1 {
		goto j
	}
y:
	gd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gg
	Fn2612(m, b+3008, b+1536, 88024, 1460024)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if gh == 1 {
		cm = b + 3024
		goto bc
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gj
	Fn1001(m, b+3152, b+1520)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	cm = b + 3152
bc:
	A = *(*float64)(unsafe.Add(a, uint32(cm)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto bd
	}
	co = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
be:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if gk == 1 {
		cp = b + 3008
		goto bf
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gm
	Fn1001(m, b+3136, b+1504)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	cp = b + 3136
bf:
	B = *(*float64)(unsafe.Add(a, uint32(cp)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto bg
	}
	cr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = aA
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	ma = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(ar) & 255
	if 1 < uint32((ar+-1)&255) {
		goto bi
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) != 1 {
		goto k
	}
z:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(bh+-1) {
		goto bj
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) == 1 {
		goto A
	}
	goto e
ar:
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fh
	Fn2612(m, b+3152, b+2096, 32800, 1459304)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fj
	goto as
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		ca = 0
		goto bk
	}
	c7 = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), c7)), x)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto bl
	}
	c8 = ax
bm:
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c8))
bk:
	cb = ca
	goto av
bl:
	c8 = base.F64_add(ax, c7)
	goto bm
aw:
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fG
	Fn2612(m, b+3152, b+1920, 87936, 1459736)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = a6
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = fH
	if base.I32_wrap_i64(a6) != 7 {
		goto bn
	}
	l8 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.I32_trunc_sat_f64_u(l8) == 0 {
		goto bo
	}
bn:
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fL
	Fn2612(m, b+3008, b+1904, 87840, 1459808)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if ka == 0 {
		goto ae
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fP
	Fn1531(m, b+2992, b+1888, 87840, b+1872, 1459880, 1)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if o == 0 {
		goto ad
	}
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = a7
	a8 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = a8
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a7
	Fn1139(m, b+2864, b+1856, b+1840, -1554927784)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if fS == 1 {
		cf = b + 2864
		goto bp
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fU
	Fn1001(m, b+3136, b+1824)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	cf = b + 3136
bp:
	z = *(*float64)(unsafe.Add(a, uint32(cf)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto bq
	}
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
br:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_s(ch | 128)
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a9
	Fn1531(m, b+3152, b+1808, 32800, b+1792, 1459952, 1)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto c
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		cd = 0
		goto bs
	}
	c9 = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), c9)), y)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto bt
	}
	da = ay
bu:
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(da))
bs:
	ce = cd
	goto az
bt:
	da = base.F64_add(ay, c9)
	goto bu
bo:
	kf = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = 72
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[2]))))
	ap = cj * 12
	X = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	kg = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	if uint32(kg) <= uint32(X) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3]))) = X + ck
	kh = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(kh+int32(uint32(X)>>4)))) = uint8(ci)
	F = X
bw:
	Y = kf + F
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = F + 16
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = cl
	ba = 4648119435725373440
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ba
	Fn2574(m, F, cl, b+1776)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h
	bc = 4648119435725373440
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(F)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = be
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fY
	Fn776(m, b+3024, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = f
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f0
	Fn984(m, b+2464, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f2
	Fn2499(m, b+1632)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		cg = 0
		goto bx
	}
	db = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), db)), z)
	if base.F64_lt(az, float64(0)) != 0 {
		goto by
	}
	dc = az
bz:
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dc))
bx:
	ch = cg
	goto br
by:
	dc = base.F64_add(az, db)
	goto bz
bv:
	ki = Fn2503(m, ck, ci)
	a = m.M
	F = ki
	goto bw
j:
	bf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bg
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bg
	Fn101(m, b+3152, l1, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gc
	goto y
bb:
	if aq&255 == 0 {
		goto j
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f4
	ko = Fn2487(m, b+1616)
	a = m.M
	if ko != 0 {
		goto y
	}
	goto j
bd:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		cn = 0
		goto bA
	}
	df = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), df)), A)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto bB
	}
	dg = aB
bC:
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dg))
bA:
	co = cn
	goto be
bB:
	dg = base.F64_add(aB, df)
	goto bC
bg:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		cq = 0
		goto bD
	}
	dh = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), dh)), B)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto bE
	}
	di = aC
bF:
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(di))
bD:
	cr = cq
	goto bh
bE:
	di = base.F64_add(aC, dh)
	goto bF
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 2
	if cr&co != 0 {
		goto bG
	}
	dl = float64(0)
bH:
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = dl
	goto z
bi:
	if ar&255 == 0 {
		goto k
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gp
	kt = Fn2487(m, b+1488)
	a = m.M
	if kt != 0 {
		goto z
	}
	goto k
bG:
	dl = float64(1)
	goto bH
A:
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	mb = *(*float64)(unsafe.Add(a, uint32(d)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = mb
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bi
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gs
	Fn2612(m, b+2928, b+1456, 69792, 1460096)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if kw != 7 {
		goto l
	}
	mc = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.I32_trunc_sat_f64_u(mc) != 0 {
		goto l
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bj
	do = *(*float64)(unsafe.Add(a, uint32(d)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = do
	if bj != 7 {
		goto bI
	}
	if base.I32_trunc_sat_f64_u(do) == 0 {
		goto m
	}
bI:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gw
	Fn678(m, b+2832, l1, b+1440, b+1424)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ai
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ai
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gy
	G = b + 1408
	r = b + 1392
	ky = m.G0
	k = ky - 32
	m.G0 = k
	bl = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if bl != ai {
		goto bJ
	}
	gz = *(*int64)(unsafe.Add(a, uint32(r)+8))
	md = *(*float64)(unsafe.Add(a, uint32(G)))
	me = *(*float64)(unsafe.Add(a, uint32(r)))
	Z = base.B2i32(gz == 1) & base.F64_eq(md, me)
n:
	m.G0 = k + 32
	if Z != 0 {
		goto m
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gF
	Fn2612(m, b+2912, b+1376, 96528, 1460168)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gJ
	H = b + 1360
	s = b + 1344
	kB = m.G0
	l = kB - 32
	m.G0 = l
	bm = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if bm != 1 {
		goto bK
	}
	gK = *(*int64)(unsafe.Add(a, uint32(s)+8))
	mh = *(*float64)(unsafe.Add(a, uint32(H)))
	mi = *(*float64)(unsafe.Add(a, uint32(s)))
	aa = base.B2i32(gK == 1) & base.F64_eq(mh, mi)
o:
	m.G0 = l + 32
	if aa != 0 {
		goto m
	}
	if a0 == 0 {
		goto ac
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gS
	Fn1531(m, b+3152, b+1328, 96528, b+1312, 1460240, 1)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gW
	Fn23(m, b+3152, l1, b+1296, b+1280)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gZ
	Fn696(m, b+3152, l1, b+1264, b+1248, b+1232)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	ml = *(*float64)(unsafe.Add(a, uint32(d)+3432))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = ml
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3440)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bn
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g3
	Fn2499(m, b+1216)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if bh == 0 {
		goto e
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gr
	ku = Fn2487(m, b+1472)
	a = m.M
	if ku == 0 {
		goto e
	}
	goto A
l:
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g9
	Fn58(m, b+3152, l1, b+1200, b+1184, b+1168)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(l3))) = hb
	goto c
m:
	Fn145(m, b+3152, l1)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	goto l
bJ:
	cs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ct = base.I32_wrap_i64(bl)
	if ct&-129 != 67 {
		goto bL
	}
	if cs&-129 == 67 {
		gA = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = gA
		gB = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = gB
		gC = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(k))) = gC
		gD = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = gD
		kz = Fn2594(m, k+16, k)
		a = m.M
		Z = kz
		goto n
	}
bL:
	if ct != cs {
		Z = 0
		goto n
	}
	mf = *(*float64)(unsafe.Add(a, uint32(G)))
	mg = *(*float64)(unsafe.Add(a, uint32(r)))
	Z = base.B2i32(base.I32_trunc_sat_f64_u(mf) == base.I32_trunc_sat_f64_u(mg))
	goto n
bK:
	cu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cv = base.I32_wrap_i64(bm)
	if cv&-129 != 67 {
		goto bM
	}
	if cu&-129 == 67 {
		gL = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = gL
		gM = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = gM
		gN = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(l))) = gN
		gO = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = gO
		kC = Fn2594(m, l+16, l)
		a = m.M
		aa = kC
		goto o
	}
bM:
	if cv != cu {
		aa = 0
		goto o
	}
	mj = *(*float64)(unsafe.Add(a, uint32(H)))
	mk = *(*float64)(unsafe.Add(a, uint32(s)))
	aa = base.B2i32(base.I32_trunc_sat_f64_u(mj) == base.I32_trunc_sat_f64_u(mk))
	goto o
a5:
	kQ = Fn2503(m, cy, 7)
	a = m.M
	ac = kQ
	goto a6
a7:
	cB = cz
	goto a8
a9:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(cD)
	goto ba
U:
	cN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cO = base.I32_wrap_i64(bt)
	if cO&-129 != 67 {
		goto bN
	}
	if cN&-129 == 67 {
		h8 = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = h8
		h9 = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = h9
		ia = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(n))) = ia
		ib = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = ib
		lA = Fn2594(m, n+16, n)
		a = m.M
		ae = lA
		goto h
	}
bN:
	if cO != cN {
		ae = 0
		goto h
	}
	mt = *(*float64)(unsafe.Add(a, uint32(I)))
	mu = *(*float64)(unsafe.Add(a, uint32(u)))
	ae = base.B2i32(base.I32_trunc_sat_f64_u(mt) == base.I32_trunc_sat_f64_u(mu))
	goto h
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		cQ = 0
		goto bO
	}
	dp = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), dp)), C)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto bP
	}
	dq = aD
bQ:
	cQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dq))
bO:
	cR = cQ
	goto Y
bP:
	dq = base.F64_add(aD, dp)
	goto bQ
O:
	lK = Fn2503(m, cU, cS)
	a = m.M
	J = lK
	goto P
}
func Fn38(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var d, al, dg, dh, am, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var an, ao, dt, du, dv, dw, dx, ap, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, aq, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, ar, as, dS int64
	var dT, dU, dV, dW, at, dX, dY, dZ, d0, d1, au, av, d2, d3, aw, ax int64
	var d4, d5, ay, az, d6, aA, d7, d8, d9, aB, aC, aD, aE, aF, aG, ea int64
	var eb, aH, aI, ec, ed, ee, ef, aJ, aK, aL, aM, eg, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, aN, aO, es, et, eu, ev, ew, aP, ex int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, k int64
	var aQ, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, aR, aS, fd, fe, aT int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, aU, fC, fD, fE, fF, fG, aV, aW, fH int64
	var fI, fJ, fK, fL, fM, aX, fN, fO, fP, fQ, C, aY, fR, fS, fT, fU int64
	var fV, fW, fX, fY, aZ, fZ, f0, f1, f2, a0, a1, f3, f4, R, f, a2 int64
	var a3, f5, e, f6, f7, D, a4, a5, f8, f9, a6, a7, ga, gb, gc, gd int64
	var ge, gf, gg, gh, gi, a8, a9, gj, gk, gl, gm, gn, gp, gq, gr, gs int64
	var gt, gu, gv, gw, ba, bb, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, bc, gP, gQ, gR, gS, gT, gU, gV int64
	var bd, gW, gX, gY, gZ, S, be, g0, g1, bf, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, ha, bg, bh, hb, hc, bi, hd, he, hf, hg, hh, bj, hi, hj int64
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz int64
	var bk, hA, hB, hC, bl, hD, hE, bm, bn, hF, hG, hH, hI, hJ, bo, hK int64
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, bp, bq int64
	var hZ, h0, br, bs, bt, h1, h2, bu, h3, h4, h5, h6, h7, h8, h9, ia int64
	var ib, ic, id, ie, bv, bw, ig, ih, ii, ij, bx, by, ik, il, im, in int64
	var io, bz, ip, iq, ir, is, it, iu, iv, bA, iw, ix, iy, iz, iA, iB int64
	var iC, iD int64
	var iE, b, iF, T, iG, iH, iI, bB, bC, bD, iJ, iK, iL, bE, bF, bG int32
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, bH, bI, bJ, iV, iW, iX, iY int32
	var iZ, bK, i0, bL, bM, U, E, i1, i2, i3, i4, F, i5, i6, G, bN int32
	var bO, bP, y, l, i7, i8, bQ, i9, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, bR, bS, bT, jl, jm, jn, jo, jp, jq, H, jr, js, jt int32
	var ju, bU, jv, bV, bW, V, I, jw, jx, jy, jz, J, jA, jB, K, bX int32
	var bY, bZ, n, jC, b0, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int32
	var j4, j5, b1, b2, W, j6, X, j7, L, j8, j9, ka, kb, b3, kc, b4 int32
	var b5, Y, N, kd, ke, kf, kg, O, kh, ki, P, b6, b7, b8, j, kj int32
	var kk, b9, kl, km, kn, ko, kp, kq, c, Z, kr, ks, kt, ku, ca, cb int32
	var cc, kv, cd, ce, cf, cg, aa, ch, kw, ab, kx, ky, kz, kA, z, o int32
	var kB, g, ci, cj, kC, A, kD, B, p, kE, h, ck, cl, kF, Q, kG int32
	var kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, cm, cn, co, kR, kS, kT int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, cp, k2, cq, cr, k3, k4, k5, cs int32
	var k6, ct, cu, k7, k8, k9, la, lb, cv, lc, cw, cx, ld, le, lf, lg int32
	var cy, lh, li, lj, lk, ll, lm, cz, cA, cB, ln, lo, lp, lq, lr, ls int32
	var cC, cD, q, cE, ac, cF, r, cG, ad, cH, lt, s, cI, ae, cJ, lu float64
	var lv, t, cK, af, cL, cM, lw, lx, ly, lz, lA, cN, cO, cP, cQ, cR float64
	var cS, cT, lB, lC, i, lD, cU, cV, u, cW, ag, cX, v, cY, ah, cZ float64
	var c0, ai, c1, lE, lF, c2, lG, lH, lI, lJ, c3, lK, lL, lM, lN, c4 float64
	var c5, c6, lO, c7, c8, w, c9, aj, da, lP, lQ, lR, db, x, dc, ak float64
	var dd, de, df float64
	d = 0
	iE = m.G0
	b = iE - 3200
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(al+-1) {
		goto y
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l4)))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto m
	}
n:
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fK
	Fn111(m, b+3184, l1, b+1376)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fM
	Fn253(m, b+2848, b+1360)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(aX+-1) {
		goto z
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = i
	kq = *(*int32)(unsafe.Add(a, _consts[0]))
	c = kq + l1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2928)))
	lD = *(*float64)(unsafe.Add(a, uint32(c)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = base.I64_extend_i32_u(Z) & 255
	if 1 < uint32((Z+-1)&255) {
		goto A
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) != 1 {
		goto e
	}
q:
	gD = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gG
	Fn2612(m, b+3088, b+816, 88024, 1413152)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if gH == 1 {
		ca = b + 3104
		goto B
	}
	gI = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gJ
	Fn1001(m, b+3184, b+800)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	ca = b + 3184
B:
	u = *(*float64)(unsafe.Add(a, uint32(ca)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
D:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if gK == 1 {
		cd = b + 3088
		goto E
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gM
	Fn1001(m, b+3168, b+784)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	cd = b + 3168
E:
	v = *(*float64)(unsafe.Add(a, uint32(cd)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	cf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
G:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	cg = cf & cc
	if cg != 0 {
		goto H
	}
	c0 = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(l5))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = i
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2928)))
	ai = *(*float64)(unsafe.Add(a, uint32(c)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = base.I64_extend_i32_u(aa) & 255
	ch = 1
	if uint32(ch) < uint32((aa+-1)&255) {
		goto J
	}
	c1 = float64(0)
	ab = base.F64_gt(ai, c1) | base.F64_lt(ai, c1) ^ 1
r:
	if ab == 0 {
		goto K
	}
	if cg == 0 {
		goto L
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = i
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	lE = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = lE
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gP
	Fn2612(m, b+3056, b+384, 69792, 1413224)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if ky != 7 {
		goto M
	}
	lF = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.I32_trunc_sat_f64_u(lF) == 0 {
		goto N
	}
M:
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gV
	Fn457(m, l0, l1, b+368, b+352, b+336)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
b:
	m.G0 = b + 3200
	return
m:
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	T = base.I32_wrap_i64(am)
	if T != 9 {
		goto O
	}
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dj
	Fn1099(m, b+3104, b+2512)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
P:
	do = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if do == 1 {
		bB = b + 3104
		goto Q
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dq
	Fn1001(m, b+3184, b+2496)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	bB = b + 3184
Q:
	q = *(*float64)(unsafe.Add(a, uint32(bB)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
S:
	if bD&256 == 0 {
		goto T
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ds
	Fn111(m, b+3184, l1, b+2480)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if T == 0 {
		goto U
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = an
	ao = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ao
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = an
	Fn1139(m, b+3072, b+2464, b+2448, -1554927784)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if dv == 1 {
		bE = b + 3072
		goto V
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dx
	Fn1001(m, b+3184, b+2432)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	bE = b + 3184
V:
	r = *(*float64)(unsafe.Add(a, uint32(bE)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
X:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_s(bG & -257)
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ap
	Fn1531(m, b+3088, b+2416, 32800, b+2400, 1411208, 1)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dG
	Fn457(m, l0, l1, b+2384, b+2368, b+2352)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto b
y:
	if al == 0 {
		goto n
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dh
	iF = Fn2487(m, b+2544)
	a = m.M
	if iF == 0 {
		goto n
	}
	goto m
O:
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dl
	Fn2612(m, b+3184, b+2528, 32800, 1411136)
	a = m.M
	iH = m.ExcPending
	if iH == 0 {
		dm = *(*int64)(unsafe.Add(a, uint32(b)+3192))
		*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dm
		dn = *(*int64)(unsafe.Add(a, uint32(b)+3184))
		*(*int64)(unsafe.Add(a, uint32(b)+3104)) = dn
		goto P
	}
a:
	return
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bC = 0
		goto Y
	}
	cE = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cE)), q)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto Z
	}
	cF = ac
aa:
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cF))
Y:
	bD = bC
	goto S
Z:
	cF = base.F64_add(ac, cE)
	goto aa
ab:
	Fn2501(m, 42, 67560)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn2501(m, 42, 67560)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2501(m, 42, 67560)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn2501(m, 42, 67560)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn2501(m, 42, 67560)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn2501(m, 42, 67560)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2501(m, 42, 67560)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2501(m, 42, 67560)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2501(m, 42, 67560)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2501(m, 42, 67560)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dI
	Fn2612(m, b+3184, b+2336, 87936, 1411640)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aq
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = dJ
	if base.I32_wrap_i64(aq) != 7 {
		goto ak
	}
	lt = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.I32_trunc_sat_f64_u(lt) == 0 {
		goto al
	}
ak:
	Fn114(m, b+3184, l1)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dN
	Fn2612(m, b+3072, b+2320, 87840, 1411712)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if iR == 0 {
		goto aj
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dR
	Fn1531(m, b+3056, b+2304, 87840, b+2288, 1411784, 1)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if T == 0 {
		goto ai
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ar
	as = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = as
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ar
	Fn1139(m, b+3024, b+2272, b+2256, -1554927784)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if dU == 1 {
		bH = b + 3024
		goto am
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dW
	Fn1001(m, b+3168, b+2240)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	bH = b + 3168
am:
	s = *(*float64)(unsafe.Add(a, uint32(bH)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
ao:
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_s(bJ | 128)
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = at
	Fn1531(m, b+3184, b+2224, 32800, b+2208, 1411856, 1)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bF = 0
		goto ap
	}
	cG = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cG)), r)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto aq
	}
	cH = ad
ar:
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
ap:
	bG = bF
	goto X
aq:
	cH = base.F64_add(ad, cG)
	goto ar
al:
	Fn114(m, b+3184, l1)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d1
	Fn2612(m, b+3184, b+2192, 106704, 1411928)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = av
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l7))) = av
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d3
	Fn2612(m, b+3184, b+2176, 88000, 1412000)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ax
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l8))) = ax
	d4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d5
	Fn2612(m, b+3184, b+2160, 69488, 1412072)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ay
	bK = b + 3072
	i0 = 2
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<1)+uint32(_consts[2]))))
	U = bL * 12
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	i1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	if uint32(i1) <= uint32(E) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3]))) = E + bM
	i2 = *(*int32)(unsafe.Add(a, _consts[5]))
	i3 = 7
	*(*uint8)(unsafe.Add(a, uint32(i2+int32(uint32(E)>>4)))) = uint8(i3)
	F = E
at:
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bK))) = base.F64_convert_i32_u(F)
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = i6 + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(i0)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(i5)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	bN = F + 16
	bO = 2147483647
	if uint32(bN) < uint32(bO) {
		goto au
	}
	bP = bO
av:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bP
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	lu = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	l = y + base.I32_trunc_sat_f64_u(lu)
	i7 = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(i7)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4682133377686437888
	lv = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = lv
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(d6)
	i8 = 2
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(i8)
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	if bQ != 0 {
		goto aw
	}
	i9 = Fn2581(m, 110152)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(i9)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aA
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d9
	Fn1456(m, b+3184, b+2144, 1072088, b+2128)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
ax:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aC
	aD = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aE
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aF
	aG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aF
	ea = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eb
	Fn755(m, b+3120, l1, b+2112, b+2096, b+2080, b+2064)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+3128))
	if jd == 0 {
		goto ah
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aI
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aI
	Fn1531(m, b+3152, b+2048, 88040, b+2032, 1409552, 1)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l6))) = ef
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aK
	aL = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aL
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aM
	eg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = eg
	ei = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ej = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ei
	ek = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = el
	Fn755(m, b+3136, l1, b+2016, b+2000, b+1984, b+1968)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if jg == 0 {
		goto ag
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ep
	Fn1531(m, b+3168, b+1952, 88040, b+1936, 1119464, 1)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l7))) = er
	ji = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if ji == 0 {
		goto af
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aN
	aO = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aO
	es = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aN
	Fn1139(m, b+3024, b+1920, b+1904, -1554927784)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if eu == 1 {
		bR = b + 3024
		goto ay
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ew
	Fn1001(m, b+3168, b+1888)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	bR = b + 3168
ay:
	t = *(*float64)(unsafe.Add(a, uint32(bR)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto az
	}
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aA:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_s(bT | 2)
	ex = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aP
	Fn1531(m, b+3184, b+1872, 32800, b+1856, 1412144, 1)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eB
	jm = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if jm == 0 {
		goto ae
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eF
	Fn1531(m, b+3184, b+1840, 4488, b+1824, 1412216, 1)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eL
	Fn1531(m, b+3184, b+1808, 4488, b+1792, 1412288, 1)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eR
	Fn1531(m, b+3184, b+1776, 87808, b+1760, 1412360, 1)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eT
	if am&4294967295 == 0 {
		goto ad
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eX
	Fn1531(m, b+3184, b+1744, 87840, b+1728, 1412432, 1)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	cM = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = cM
	H = y + l1
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(H)+3424)))
	lw = *(*float64)(unsafe.Add(a, uint32(H)+3416))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = e0
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = eY
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e2
	Fn2612(m, b+3056, b+1712, 87840, 1412504)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = k
	aQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = k
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = k
	e9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fa
	Fn2440(m, b+3184, b+1696, b+1680, b+1664, b+1648, b+1632, b+1616)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fc
	Fn2612(m, b+3184, b+1600, 87840, 1412576)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aS
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l6))) = aS
	lx = *(*float64)(unsafe.Add(a, uint32(l9)))
	fd = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	Fn613(m, b+3184, l1)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	ly = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	bU = b + 3152
	jv = 2
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[2]))))
	V = bV * 12
	I = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	jw = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if uint32(jw) <= uint32(I) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = I + bW
	jx = *(*int32)(unsafe.Add(a, _consts[5]))
	jy = 7
	*(*uint8)(unsafe.Add(a, uint32(jx+int32(uint32(I)>>4)))) = uint8(jy)
	J = I
aC:
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bU))) = base.F64_convert_i32_u(J)
	jA = 0
	jB = *(*int32)(unsafe.Add(a, _consts[0]))
	K = jB + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(jv)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(jA)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	bX = J + 16
	bY = 2147483647
	if uint32(bX) < uint32(bY) {
		goto aD
	}
	bZ = bY
aE:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bZ
	lz = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	n = y + base.I32_trunc_sat_f64_u(lz)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(fd)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(fe)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = ly
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = lx
	jC = 2
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(jC)
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	if b0 != 0 {
		goto aF
	}
	jD = Fn2581(m, 110000)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(jD)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aT
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fh
	Fn1456(m, b+3168, b+1584, 1071872, b+1568)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
aG:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fj
	jG = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if jG == 0 {
		goto ac
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fn
	Fn1531(m, b+3184, b+1552, 87936, b+1536, 1412648, 1)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fv
	Fn537(m, b+3088, l1, b+1520, b+1504, b+1488)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if jJ == 0 {
		goto ab
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fz
	Fn1531(m, b+3184, b+1472, 88024, b+1456, 1412720, 1)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = cM
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(H)+3488)))
	lA = *(*float64)(unsafe.Add(a, uint32(H)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aU
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aU
	Fn1531(m, b+3184, b+1440, 87936, b+1424, 1412792, 1)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = fG
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aV
	fH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fI
	Fn579(m, l0, b+1408, b+1392)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto b
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bI = 0
		goto aH
	}
	cI = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cI)), s)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aI
	}
	cJ = ae
aJ:
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cJ))
aH:
	bJ = bI
	goto ao
aI:
	cJ = base.F64_add(ae, cI)
	goto aJ
as:
	i4 = Fn2503(m, bM, 7)
	a = m.M
	F = i4
	goto at
au:
	bP = bN
	goto av
aw:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bQ)
	goto ax
az:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		bS = 0
		goto aK
	}
	cK = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cK)), t)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aL
	}
	cL = af
aM:
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
aK:
	bT = bS
	goto aA
aL:
	cL = base.F64_add(af, cK)
	goto aM
aB:
	jz = Fn2503(m, bW, 7)
	a = m.M
	J = jz
	goto aC
aD:
	bZ = bX
	goto aE
aF:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(b0)
	goto aG
o:
	fP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fQ
	Fn2612(m, b+3184, b+1328, 97008, 1412864)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = C
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = C
	if 1 < uint64(C+-1) {
		goto aN
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) == 1 {
		goto s
	}
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(aZ+-1) {
		goto aO
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) == 1 {
		goto t
	}
g:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f4
	b1 = 0
	b2 = Fn2593(m, b+1232, b1, b1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 2
	if b2 != 0 {
		goto aP
	}
	cT = float64(1)
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = cT
	if b2 != 0 {
		goto aR
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	X = Fn2481(m, j6, 72)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	L = W + X
	R = 4646078742144221184
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = X + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(X)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = f
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a2
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = R
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f5
	Fn776(m, b+3088, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f7
	Fn984(m, l6, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = D
	a4 = 4680980539744714752
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a4
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = D
	f8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = D
	Fn1142(m, b+3184, b+1088, b+1072, b+1056, 1970251400)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	a6 = 4682308749791068160
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a7
	ga = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a7
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gd
	Fn1142(m, b+3184, b+1040, b+1024, b+1008, 531796067)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gf
	b3 = b + 3184
	kc = 3
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[2]))))
	Y = b4 * 12
	N = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	kd = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	if uint32(kd) <= uint32(N) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3]))) = N + b5
	ke = *(*int32)(unsafe.Add(a, _consts[5]))
	kf = 7
	*(*uint8)(unsafe.Add(a, uint32(ke+int32(uint32(N)>>4)))) = uint8(kf)
	O = N
aT:
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b3))) = base.F64_convert_i32_u(O)
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[0]))
	P = ki + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(kc)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(kh)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	b6 = O + 16
	b7 = 2147483647
	if uint32(b6) < uint32(b7) {
		goto aU
	}
	b8 = b7
aV:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b8
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gh
	lB = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	j = W + base.I32_trunc_sat_f64_u(lB)
	lC = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = lC
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(gi)
	kj = 1799
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(kj)
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = a8
	kk = 3
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(kk)
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
	if b9 != 0 {
		goto aW
	}
	kl = Fn2581(m, 110208)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(kl)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a9
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gl
	Fn1456(m, b+3184, b+992, 1072160, b+976)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
aX:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gn
	Fn683(m, b+3184, l1, b+960)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
aR:
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gu
	Fn457(m, l0, l1, b+944, b+928, b+912)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto b
z:
	if aX == 0 {
		goto p
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fO
	jZ = Fn2487(m, b+1344)
	a = m.M
	if jZ == 0 {
		goto p
	}
	goto o
s:
	fT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fU
	Fn2612(m, b+3072, b+1296, 97008, 1412936)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fW
	Fn2612(m, b+3056, b+1280, 98192, 1413008)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fY
	goto f
aN:
	if C == 0 {
		goto f
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fS
	j1 = Fn2487(m, b+1312)
	a = m.M
	if j1 == 0 {
		goto f
	}
	goto s
t:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f2
	Fn2612(m, b+3184, b+1248, 110184, 1413080)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = a0
	goto g
aO:
	if aZ == 0 {
		goto g
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f0
	j4 = Fn2487(m, b+1264)
	a = m.M
	if j4 == 0 {
		goto g
	}
	goto t
aP:
	cT = float64(0)
	goto aQ
aS:
	kg = Fn2503(m, b5, 7)
	a = m.M
	O = kg
	goto aT
aU:
	b8 = b6
	goto aV
aW:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(b9)
	goto aX
e:
	ba = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ba
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bb
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	gC = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bb
	Fn101(m, b+3184, l1, b+880, b+864, b+848, b+832)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	goto q
A:
	if Z&255 == 0 {
		goto e
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gw
	kr = Fn2487(m, b+896)
	a = m.M
	if kr != 0 {
		goto q
	}
	goto e
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		cb = 0
		goto aY
	}
	cW = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cW)), u)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto aZ
	}
	cX = ag
a0:
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
aY:
	cc = cb
	goto D
aZ:
	cX = base.F64_add(ag, cW)
	goto a0
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		ce = 0
		goto a1
	}
	cY = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cY)), v)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto a2
	}
	cZ = ah
a3:
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cZ))
a1:
	cf = ce
	goto G
a2:
	cZ = base.F64_add(ah, cY)
	goto a3
H:
	c0 = float64(1)
	goto I
J:
	if aa&255 == 0 {
		ab = ch
		goto r
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gO
	kw = Fn2487(m, b+768)
	a = m.M
	ab = base.B2i32(kw == 0)
	goto r
c:
	iu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iv
	Fn32(m, b+3088, b+64)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bA+-1) {
		goto a4
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) != 1 {
		goto d
	}
u:
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iD
	Fn457(m, l0, l1, b+32, b+16, b)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto b
h:
	hX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hY
	Fn2612(m, b+3184, b+592, 101720, 1413728)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bq
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(l2))) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	hZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h0
	Fn2612(m, b+3184, b+576, 97008, 1413800)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	Fn638(m, b+3072, b+560)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	lP = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = lP
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(bt)
	if uint32(base.I32_wrap_i64(bt)) < 3 {
		goto i
	}
	k1 = 0
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	if cp == k1 {
		goto i
	}
	if uint32(l1) < uint32(cp) {
		goto a5
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[7]))
	cq = int32(uint32(l1) >> 5)
	cr = k2 + cq&134217472 + cq&224
	h1 = *(*int64)(unsafe.Add(a, uint32(cr)))
	h2 = *(*int64)(unsafe.Add(a, uint32(cr)+16))
	if h1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(h2^-1) == 0 {
		goto i
	}
a5:
	k3 = *(*int32)(unsafe.Add(a, _consts[8]))
	k4 = 1
	*(*uint8)(unsafe.Add(a, uint32(k3+int32(uint32(l1)>>9)))) = uint8(k4)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = i
	lQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+2008)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2016)) = uint8(bu)
	if uint32(base.I32_wrap_i64(bu)) < 3 {
		goto j
	}
	k5 = 0
	cs = *(*int32)(unsafe.Add(a, _consts[6]))
	if cs == k5 {
		goto j
	}
	if uint32(l1) < uint32(cs) {
		goto a6
	}
	k6 = *(*int32)(unsafe.Add(a, _consts[7]))
	ct = int32(uint32(l1) >> 5)
	cu = k6 + ct&134217472 + ct&224
	h3 = *(*int64)(unsafe.Add(a, uint32(cu)))
	h4 = *(*int64)(unsafe.Add(a, uint32(cu)+16))
	if h3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(h4^-1) == 0 {
		goto j
	}
a6:
	k7 = *(*int32)(unsafe.Add(a, _consts[8]))
	k8 = 1
	*(*uint8)(unsafe.Add(a, uint32(k7+int32(uint32(l1)>>9)))) = uint8(k8)
j:
	k9 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2048)) = uint8(k9)
	*(*int64)(unsafe.Add(a, uint32(c)+2040)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = i
	la = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2096)) = uint8(la)
	*(*int64)(unsafe.Add(a, uint32(c)+2088)) = 0
	lb = 0
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	if cv == lb {
		goto v
	}
	if uint32(l1) < uint32(cv) {
		goto a7
	}
	lc = *(*int32)(unsafe.Add(a, _consts[7]))
	cw = int32(uint32(l1) >> 5)
	cx = lc + cw&134217472 + cw&224
	h5 = *(*int64)(unsafe.Add(a, uint32(cx)))
	h6 = *(*int64)(unsafe.Add(a, uint32(cx)+16))
	if h5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(h6^-1) == 0 {
		goto v
	}
a7:
	ld = *(*int32)(unsafe.Add(a, _consts[8]))
	le = 1
	*(*uint8)(unsafe.Add(a, uint32(ld+int32(uint32(l1)>>9)))) = uint8(le)
v:
	lf = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2032)) = uint8(lf)
	*(*int64)(unsafe.Add(a, uint32(c)+2024)) = 0
	lg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lg == 7 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 4607182418800017408
a9:
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ia
	Fn190(m, b+3184, l1, b+544, b+528)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
ba:
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ie
	Fn2612(m, b+3184, b+512, 69488, 1414016)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bw
	ig = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	Fn39(m, b+3184, l1, b+496, b+480)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ij
	lk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if lk == 0 {
		goto bb
	}
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bx
	by = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = by
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bx
	Fn1139(m, b+3024, b+464, b+448, -1554927784)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if im == 1 {
		cz = b + 3024
		goto bc
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = io
	Fn1001(m, b+3168, b+432)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	cz = b + 3168
bc:
	x = *(*float64)(unsafe.Add(a, uint32(cz)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto bd
	}
	cB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
be:
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_s(cB | 134221824)
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	Fn1531(m, b+3184, b+416, 32800, b+400, 1414088, 1)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = it
	goto b
bf:
	Fn2501(m, 42, 67560)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn2501(m, 42, 67560)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn2501(m, 42, 67560)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	hB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hC
	Fn32(m, b+3184, b+752)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if 1 < uint64(bl+-1) {
		goto bi
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto w
	}
	goto h
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = i
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bd
	c2 = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(l5))) = c2
	if bd != 7 {
		goto bj
	}
	if base.I32_trunc_sat_f64_u(c2) == 0 {
		goto c
	}
bj:
	gW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gZ
	Fn678(m, l6, l1, b+320, b+304)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = S
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g1
	z = b + 288
	o = b + 272
	kB = m.G0
	g = kB - 32
	m.G0 = g
	bf = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if bf != S {
		goto bk
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	lG = *(*float64)(unsafe.Add(a, uint32(z)))
	lH = *(*float64)(unsafe.Add(a, uint32(o)))
	A = base.B2i32(g2 == 1) & base.F64_eq(lG, lH)
k:
	m.G0 = g + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	if A != 0 {
		goto bl
	}
	c3 = float64(1)
bm:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = c3
	if A != 0 {
		goto bn
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ha
	Fn2612(m, b+3184, b+256, 96528, 1413368)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bh
	hb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	B = b + 240
	p = b + 224
	kE = m.G0
	h = kE - 32
	m.G0 = h
	bi = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if bi != 1 {
		goto bo
	}
	hd = *(*int64)(unsafe.Add(a, uint32(p)+8))
	lK = *(*float64)(unsafe.Add(a, uint32(B)))
	lL = *(*float64)(unsafe.Add(a, uint32(p)))
	Q = base.B2i32(hd == 1) & base.F64_eq(lK, lL)
l:
	m.G0 = h + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	if Q != 0 {
		goto bp
	}
	c4 = float64(1)
bq:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = c4
bn:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bj+-1) {
		goto br
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto x
	}
	goto c
bk:
	ci = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cj = base.I32_wrap_i64(bf)
	if cj&-129 != 67 {
		goto bs
	}
	if ci&-129 == 67 {
		g3 = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = g3
		g4 = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = g4
		g5 = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(g))) = g5
		g6 = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = g6
		kC = Fn2594(m, g+16, g)
		a = m.M
		A = kC
		goto k
	}
bs:
	if cj != ci {
		A = 0
		goto k
	}
	lI = *(*float64)(unsafe.Add(a, uint32(z)))
	lJ = *(*float64)(unsafe.Add(a, uint32(o)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(lI) == base.I32_trunc_sat_f64_u(lJ))
	goto k
bl:
	c3 = float64(0)
	goto bm
bo:
	ck = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cl = base.I32_wrap_i64(bi)
	if cl&-129 != 67 {
		goto bt
	}
	if ck&-129 == 67 {
		he = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = he
		hf = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = hf
		hg = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(h))) = hg
		hh = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = hh
		kF = Fn2594(m, h+16, h)
		a = m.M
		Q = kF
		goto l
	}
bt:
	if cl != ck {
		Q = 0
		goto l
	}
	lM = *(*float64)(unsafe.Add(a, uint32(B)))
	lN = *(*float64)(unsafe.Add(a, uint32(p)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(lM) == base.I32_trunc_sat_f64_u(lN))
	goto l
bp:
	c4 = float64(0)
	goto bq
x:
	kH = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if kH == 0 {
		goto bh
	}
	hk = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hn
	Fn1531(m, b+3184, b+192, 96528, b+176, 1413440, 1)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ht
	Fn23(m, b+3184, l1, b+160, b+144)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hz
	Fn696(m, b+3184, l1, b+128, b+112, b+96)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	lO = *(*float64)(unsafe.Add(a, uint32(c)+3432))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = lO
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3440)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hA
	Fn2499(m, b+80)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	if bj == 0 {
		goto c
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hj
	kG = Fn2487(m, b+208)
	a = m.M
	if kG == 0 {
		goto c
	}
	goto x
w:
	kO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kO == 0 {
		goto bg
	}
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bm
	bn = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bn
	hF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bm
	Fn1139(m, b+3024, b+720, b+704, -1554927784)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if hH == 1 {
		cm = b + 3024
		goto bu
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hJ
	Fn1001(m, b+3168, b+688)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	cm = b + 3168
bu:
	w = *(*float64)(unsafe.Add(a, uint32(cm)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bv
	}
	co = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bw:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_s(co | 192)
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bo
	Fn1531(m, b+3184, b+672, 32800, b+656, 1413512, 1)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hS
	Fn2612(m, b+3072, b+640, 87840, 1413584)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if kT == 0 {
		goto bf
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hW
	Fn1531(m, b+3056, b+624, 87840, b+608, 1413656, 1)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bi:
	if bl == 0 {
		goto h
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hE
	kN = Fn2487(m, b+736)
	a = m.M
	if kN == 0 {
		goto h
	}
	goto w
bv:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		cn = 0
		goto bx
	}
	c9 = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), c9)), w)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto by
	}
	da = aj
bz:
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(da))
bx:
	co = cn
	goto bw
by:
	da = base.F64_add(aj, c9)
	goto bz
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 2
	lR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cy = base.I32_trunc_sat_f64_u(lR)
	if cy != 0 {
		goto bA
	}
	db = float64(0)
bB:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = db
	if cy == 0 {
		goto ba
	}
	goto a9
bA:
	db = float64(1)
	goto bB
bb:
	Fn2501(m, 42, 67560)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		cA = 0
		goto bC
	}
	dc = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), dc)), x)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bD
	}
	dd = ak
bE:
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dd))
bC:
	cB = cA
	goto be
bD:
	dd = base.F64_add(ak, dc)
	goto bE
d:
	Fn145(m, b+3184, l1)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	goto u
a4:
	if bA == 0 {
		goto d
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ix
	lq = Fn2487(m, b+48)
	a = m.M
	if lq != 0 {
		goto u
	}
	goto d
	goto d
}
func Fn157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, bL, bM, S, bN, bO, bP, bQ, z, bR, bS, T, bT, bU, bV, U int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, t, V, cd, ce, A, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, W, X, cY, cZ, Y, Z, B, c0, c1, c2, c3, C, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, aa, ab int64
	var dj, dk, dl, dm, dn, do, u, ac, dp, dq, dr, ds, dt, ad, ae, af int64
	var ag, ah, du, dv, ai, dw, dx, aj, ak, dy, dz, D, dA, dB, al, dC int64
	var dD, dE, dF, dG, am, an, dH, dI, dJ, dK, dL, dM, ao, ap, dN, dO int64
	var aq, ar, dP, dQ, dR, dS, dT, dU, as, dV, dW, at, dX, dY, dZ, d0 int64
	var d1, d2, au, d3, av, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, aw int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, j, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, ax, ay, eG int64
	var az, eH, eI, eJ, eK, eL, eM, eN, aA, aB, eO, eP, E, eQ, aC, eR int64
	var eS, eT, eU, aD, eV, eW, eX, eY, eZ, e0, e1, e2, k, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, aE int64
	var aF, fl, aG, fm, fn, fo, fp, fq, F, fr, aH, fs, ft, fu, fv, fw int64
	var fx, aI, aJ, fy, fz, G, fA, aK, fB, fC, fD, fE, l, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, aL int64
	var aM, fX, aN, fY, fZ, f0, f1, f2, H, f3, f4, f5, I, f6, f7, f8 int64
	var f9, ga, aO, aP, gb, gc, aQ, aR, gd, ge, aS, aT, gf, gg, aU, aV int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, aW, aX, aY, f int64
	var aZ, a0, a1, gK, a2, a3, d, gL, gM int64
	var gN, a, gO, gP, gQ, gR, e, q, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, a4, hc, hd, he int32
	var hf, hg, hh, hi, J, hj, hk, K, hl, hm, hn, ho, hp, hq, hr, L int32
	var hs, ht, N, hu, hv, hw, g, hx, hy, hz, hA, hB, a5, v, hC, hD int32
	var hE, hF, hG, a6, n, hH, hI, hJ, a7, hK, hL, hM, hN, hO, hP, a8 int32
	var a9, hQ, w, hR, hS, ba, o, bb, O, hT, hU, hV, bc, hW, hX, hY int32
	var hZ, bd, be, h0, h1, h2, bf, bg, h3, P, bh, bi, p, bj, Q, h4 int32
	var h5, h6, bk, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int32
	var il, im, bl, bm, bn, R, x, in, io, ip, s, y, bo, iq, ir, is int32
	var it int32
	var bp, bq, iu, br, bs, iv, bt, bu, iw, ix, bv, bw, iy, bx, by, iz float64
	var iA, iB, iC, h, iD, iE, iF, i, iG, bz, bA, bB, bC, iH, iI, bD float64
	var bE, bF, bG, r, iJ, bH, bI, bJ, bK, iK float64
	_, _ = hx, hC
	c = 0
	gN = m.G0
	a = gN - 2720
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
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
	bL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bM
	Fn154(m, a+2672, l1, a+2064)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	if 1 < uint64(S+-1) {
		goto O
	}
	bp = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto x
	}
b:
	aW = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(b, uint32(l0))) = aW
	m.G0 = a + 2720
	return
a:
	return
e:
	bl = 72
	bm = int32(*(*uint8)(unsafe.Add(b, _consts[1])))
	bn = int32(*(*uint16)(unsafe.Add(b, uint32(bm<<1)+uint32(_consts[2]))))
	R = bm * 12
	x = *(*int32)(unsafe.Add(b, uint32(R)+uint32(_consts[3])))
	in = *(*int32)(unsafe.Add(b, uint32(R)+uint32(_consts[4])))
	if uint32(in) <= uint32(x) {
		goto P
	}
	*(*int32)(unsafe.Add(b, uint32(R)+uint32(_consts[3]))) = x + bn
	io = *(*int32)(unsafe.Add(b, _consts[5]))
	*(*uint8)(unsafe.Add(b, uint32(io+int32(uint32(x)>>4)))) = uint8(bl)
	s = x
Q:
	y = e + s
	*(*int64)(unsafe.Add(b, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(y)+4)) = s + 16
	bo = 0
	*(*int32)(unsafe.Add(b, uint32(y))) = bo
	aX = 4636033603912859648
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aX
	aY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aX
	Fn2574(m, s, bo, a+368)
	b = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(y))) = 1
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = f
	aZ = 4636033603912859648
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = a0
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(s)
	a1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a1
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gK
	Fn776(m, a+2704, a+352, a+336, a+320, a+304)
	b = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = a3
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	Fn984(m, a+2160, a+288, a+272, a+256, a+240)
	b = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gM
	Fn2499(m, a+224)
	b = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bQ
	Fn2612(m, a+2704, a+2032, 87856, 1161872)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	iu = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	z = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = z
	*(*float64)(unsafe.Add(b, uint32(l2))) = iu
	if 1 < uint64(z+-1) {
		goto R
	}
	br = *(*float64)(unsafe.Add(b, uint32(l2)))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto y
	}
	goto b
O:
	if S == 0 {
		goto b
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bO
	gP = Fn2487(m, a+2048)
	b = m.M
	if gP == 0 {
		goto b
	}
	goto x
y:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	q = e + l1
	T = int64(*(*uint8)(unsafe.Add(b, uint32(q)+704)))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = T
	iv = *(*float64)(unsafe.Add(b, uint32(q)+696))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = iv
	bT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = T
	Fn1683(m, a+2624, a+2000, a+1984)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	if 1 < uint64(U+-1) {
		goto S
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto f
	}
z:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = b1
	Fn2612(m, a+2704, a+1952, 87856, 1161944)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	iw = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = b2
	*(*float64)(unsafe.Add(b, uint32(l2))) = iw
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = b4
	Fn2612(m, a+2640, a+1936, 68448, 1162016)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = b6
	gW = Fn2593(m, a+1920, 30872, 5)
	b = m.M
	if gW != 0 {
		goto T
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = b8
	gX = Fn2593(m, a+208, 93288, 8)
	b = m.M
	if gX != 0 {
		goto U
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ca
	gY = Fn2593(m, a+112, 89432, 6)
	b = m.M
	if gY == 0 {
		goto b
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cc
	Fn2612(m, a+2704, a+96, 4392, 1166048)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = t
	V = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = V
	if t == 0 {
		goto b
	}
	if t != 7 {
		goto V
	}
	ix = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	if base.I32_trunc_sat_f64_u(ix) == 0 {
		goto b
	}
V:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ce
	Fn2612(m, a+2704, a+80, 92168, 1166768)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = A
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = cf
	if 1 < uint64(A+-1) {
		goto W
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	bw = float64(0)
	J = base.F64_gt(bv, bw) | base.F64_lt(bv, bw)
A:
	u = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = u
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_s(J)
	dp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dt
	*(*int64)(unsafe.Add(b, uint32(a))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn156(m, a+2608, a, a+48, a+32, a+16, a)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto b
R:
	if z == 0 {
		goto b
	}
	bR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bS
	gR = Fn2487(m, a+2016)
	b = m.M
	if gR == 0 {
		goto b
	}
	goto y
f:
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = 0
	goto z
S:
	if U == 0 {
		goto f
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bX
	gT = Fn2487(m, a+1968)
	b = m.M
	if gT != 0 {
		goto z
	}
	goto f
g:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ad
	Fn2612(m, a+2704, a+1568, 94168, 1164176)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = af
	K = base.I32_wrap_i64(B)
	if K < 6 {
		goto h
	}
	if base.B2i32(a4 == 0)&base.B2i32(K == 7) != 0 {
		goto h
	}
	if K|128 == 195 {
		goto h
	}
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ah
	du = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dv
	ai = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ah
	Fn1127(m, a+2560, a+1552, a+1536)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
X:
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ak
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dz
	Fn1168(m, a+2704, a+1520, a+1504)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = D
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = dA
	if D == 0 {
		goto B
	}
	if D != 7 {
		goto Y
	}
	iz = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	if base.I32_trunc_sat_f64_u(iz) == 0 {
		goto B
	}
Y:
	dB = int64(*(*uint8)(unsafe.Add(b, uint32(q)+928)))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = dB
	iA = *(*float64)(unsafe.Add(b, uint32(q)+920))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = iA
	hn = 0
	ho = *(*int32)(unsafe.Add(b, _consts[19]))
	hp = Fn2579(m, ho+207, hn)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = base.F64_convert_i32_u(hp)
	al = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = al
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dG
	Fn1694(m, a+2528, a+1488, a+1472, a+1456)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(a)+2536))
	if L < 6 {
		goto i
	}
	iB = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	if base.B2i32(L == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iB) == 0) != 0 {
		goto i
	}
	if L|128 == 195 {
		goto i
	}
	am = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = an
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = an
	Fn1127(m, a+2704, a+1440, a+1424)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = dK
Z:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ao
	ap = 4681209238163292160
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ao
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dO
	Fn1168(m, a+2496, a+1408, a+1392)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(a)+2504))
	if N < 6 {
		goto j
	}
	iC = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iC) == 0) != 0 {
		goto j
	}
	if N|128 == 195 {
		goto j
	}
	aq = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ar
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ar
	Fn1127(m, a+2704, a+1376, a+1360)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = dS
aa:
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = as
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dW
	at = 4681210887430733824
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = as
	Fn1168(m, a+2464, a+1344, a+1328)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d2
	Fn1682(m, a+2704, a+1312, a+1296, a+1280)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = au
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = d3
	g = base.I32_wrap_i64(au)
	hx = base.B2i32(g != 72)
	h = float64(0)
ab:
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = h
	av = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = av
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = d4
	if g != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 1
	iD = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	hy = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(iD))))
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(hy)
ad:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	if d9 != 1 {
		goto ae
	}
	iE = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	if base.F64_lt(h, iE) == 0 {
		goto C
	}
af:
	if g != 72 {
		goto ag
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto D
	}
	o = base.I32_trunc_sat_f64_u(h)
ah:
	if 2147483646 < uint32(o) {
		goto E
	}
	if base.F64_ne(h, base.F64_convert_i32_u(o)) != 0 {
		goto E
	}
	iI = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	bb = base.I32_trunc_sat_f64_u(iI)
	O = e + bb
	hT = *(*int32)(unsafe.Add(b, uint32(O)))
	if uint32(hT) <= uint32(o) {
		goto k
	}
	hU = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(hU) <= uint32(o) {
		goto k
	}
	hV = *(*int32)(unsafe.Add(b, uint32(O)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+hV+o<<3)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = k
l:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aF
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = fl
	if base.I32_wrap_i64(aF) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(bb)
	aG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aG
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fm
	Fn1583(m, a+2704, a+864, o)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = fo
aj:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fq
m:
	F = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = F
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fr
	aH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bD = *(*float64)(unsafe.Add(b, uint32(l2)))
	bE = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if F != 1 {
		goto ak
	}
	if aH != 1 {
		goto d
	}
	if base.F64_ne(bE, bD) != 0 {
		goto d
	}
c:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = gJ
	iK = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	h = base.F64_add(iK, float64(1))
	goto ab
W:
	if base.B2i32(A == 0) == 0 {
		goto al
	}
	J = 0
	goto A
U:
	db = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = de
	Fn2612(m, a+2704, a+192, 4392, 1165904)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = di
	Fn2612(m, a+2704, a+176, 93024, 1165976)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ab
	dj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aa
	Fn733(m, a+2704, l1, a+160, a+144, a+128)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto b
T:
	cg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = cj
	Fn2612(m, a+2608, a+1904, 4392, 1163384)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = cn
	Fn2612(m, a+2576, a+1888, 93024, 1163456)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = cr
	Fn2612(m, a+2544, a+1872, 93024, 1163528)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = cv
	Fn2612(m, a+2512, a+1856, 94136, 1163600)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cz
	Fn2612(m, a+2480, a+1840, 93072, 1163672)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cD
	Fn2612(m, a+2448, a+1824, 68448, 1163744)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cF
	Fn2612(m, a+2432, a+1808, 320, 1163816)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cV
	Fn730(m, a+2704, l1, a+1792, a+1776, a+1760, a+1744, a+1728, a+1712, a+1696, a+1680)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cX
	Fn2612(m, a+2704, a+1664, 320, 1163888)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = W
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cZ
	Fn2612(m, a+2704, a+1648, 68448, 1163960)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = Y
	hb = Fn2593(m, a+1632, 94152, 5)
	b = m.M
	if hb == 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	if B == 0 {
		goto b
	}
	iy = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	a4 = base.I32_trunc_sat_f64_u(iy)
	if B != 7 {
		goto am
	}
	if a4 == 0 {
		goto b
	}
am:
	c0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c1
an:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c3
	Fn2612(m, a+2704, a+1616, 91752, 1164032)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = C
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c4
	if 1 < uint64(C+-1) {
		goto ao
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		goto g
	}
ap:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c8
	Fn2612(m, a+2592, a+1584, 91752, 1164104)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = da
	goto an
ao:
	if C == 0 {
		goto g
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c6
	hd = Fn2487(m, a+1600)
	b = m.M
	if hd == 0 {
		goto g
	}
	goto ap
al:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = do
	hi = Fn2487(m, a+64)
	b = m.M
	J = hi
	goto A
h:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = dx
	goto X
B:
	Fn2501(m, 42, 68376)
	b = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = dM
	goto Z
j:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = dU
	goto aa
ac:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d6
	Fn1690(m, a+2704, a+1264)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = d8
	goto ad
C:
	iF = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	a5 = base.I32_trunc_sat_f64_u(iF)
	v = e + a5
	hC = base.B2i32(g != 72)
	i = float64(0)
aq:
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = i
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aw
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ee
	if g != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 1
	hD = *(*int32)(unsafe.Add(b, uint32(v)))
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(hD)
as:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	if ej != 1 {
		goto at
	}
	iG = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	if base.F64_lt(i, iG) != 0 {
		goto F
	}
	goto b
ae:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ed
	hA = Fn2606(m, a+1248, a+1232)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if hA == -1 {
		goto af
	}
	goto C
ar:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eg
	Fn1690(m, a+2704, a+1216)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ei
	goto as
F:
	if g != 72 {
		goto au
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto G
	}
	n = base.I32_trunc_sat_f64_u(i)
av:
	if 2147483646 < uint32(n) {
		goto H
	}
	if base.F64_ne(i, base.F64_convert_i32_u(n)) != 0 {
		goto H
	}
	hH = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(hH) <= uint32(n) {
		goto n
	}
	hI = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(hI) <= uint32(n) {
		goto n
	}
	hJ = *(*int32)(unsafe.Add(b, uint32(v)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+hJ+n<<3)))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = j
o:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ay
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = eG
	if base.I32_wrap_i64(ay) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(a5)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = az
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eH
	Fn1583(m, a+2704, a+1072, n)
	b = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = eJ
ax:
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = eL
p:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eN
	Fn2612(m, a+2704, a+1056, 94240, 1164896)
	b = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aA
	eO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eP
	Fn2612(m, a+2704, a+1040, 94240, 1164968)
	b = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = E
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = eQ
	bz = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	bA = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	if aC != 1 {
		goto ay
	}
	w = base.B2i32(E == 1) & base.F64_eq(bz, bA)
I:
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_s(w)
	if w == 0 {
		goto J
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if 1 < uint64(aD+-1) {
		goto az
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto q
	}
aA:
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = eY
	Fn729(m, a+2704, l1, a+976)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
aB:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = e0
J:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = e2
	iH = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	i = base.F64_add(iH, float64(1))
	goto aq
at:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = en
	hF = Fn2606(m, a+1200, a+1184)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF != -1 {
		goto b
	}
	goto F
n:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ax
	goto o
au:
	if g&-129 != 67 {
		goto aC
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ex
	Fn1086(m, a+2704, a+1136, a+1120)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ez
	goto p
G:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aD
	}
	a6 = 0
aE:
	n = a6
	goto av
aD:
	a6 = -1
	goto aE
H:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = er
	Fn1683(m, a+2704, a+1104, a+1088)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = et
	goto p
aw:
	if j&4398046511104 != 0 {
		a7 = a + 2704
		*(*int64)(unsafe.Add(b, uint32(a7)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
aC:
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = eD
	Fn1683(m, a+2704, a+1168, a+1152)
	b = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = eF
	goto p
ay:
	a8 = base.I32_wrap_i64(E)
	a9 = base.I32_wrap_i64(aC)
	if a9&-129 != 67 {
		goto aF
	}
	if a8&-129 == 67 {
		eR = *(*int64)(unsafe.Add(b, uint32(a)+2568))
		*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eR
		eS = *(*int64)(unsafe.Add(b, uint32(a)+2560))
		*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eS
		eT = *(*int64)(unsafe.Add(b, uint32(a)+2528))
		*(*int64)(unsafe.Add(b, uint32(a)+1008)) = eT
		eU = *(*int64)(unsafe.Add(b, uint32(a)+2536))
		*(*int64)(unsafe.Add(b, uint32(a)+1016)) = eU
		hQ = Fn2594(m, a+1024, a+1008)
		b = m.M
		w = hQ
		goto I
	}
aF:
	if a9 != a8 {
		*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 2
		*(*int64)(unsafe.Add(b, uint32(a)+2512)) = 0
		goto J
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(bz) == base.I32_trunc_sat_f64_u(bA))
	goto I
q:
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = 0
	goto aB
az:
	if aD == 0 {
		goto q
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eW
	hR = Fn2487(m, a+992)
	b = m.M
	if hR != 0 {
		goto aA
	}
	goto q
k:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aE
	goto l
ag:
	if g&-129 != 67 {
		goto aG
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fc
	Fn1086(m, a+2704, a+928, a+912)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fe
	goto m
D:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aH
	}
	ba = 0
aI:
	o = ba
	goto ah
aH:
	ba = -1
	goto aI
E:
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = e6
	Fn1683(m, a+2704, a+896, a+880)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = e8
	goto m
ai:
	if k&4398046511104 != 0 {
		bc = a + 2704
		*(*int64)(unsafe.Add(b, uint32(bc)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
aG:
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fi
	Fn1683(m, a+2704, a+960, a+944)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fk
	goto m
d:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fx
	Fn2612(m, a+2704, a+816, 94240, 1164248)
	b = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aI
	fy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fz
	Fn2612(m, a+2704, a+800, 94240, 1164320)
	b = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = G
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fA
	bF = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	bG = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if aK != 1 {
		goto aJ
	}
	if G != 1 {
		goto c
	}
	if base.F64_eq(bF, bG) != 0 {
		goto r
	}
	goto c
ak:
	bd = base.I32_wrap_i64(aH)
	be = base.I32_wrap_i64(F)
	if be&-129 != 67 {
		goto aK
	}
	if bd&-129 == 67 {
		goto aL
	}
aK:
	if be != bd {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bE) != base.I32_trunc_sat_f64_u(bD) {
		goto d
	}
	goto c
aL:
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fv
	h0 = Fn2594(m, a+848, a+832)
	b = m.M
	if h0 != 0 {
		goto c
	}
	goto d
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(l1)
	P = int32(*(*uint8)(unsafe.Add(b, uint32(q)+704)))
	r = *(*float64)(unsafe.Add(b, uint32(q)+696))
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = base.I64_extend_i32_u(P) & 255
	bh = *(*int32)(unsafe.Add(b, uint32(a)+2424))
	if bh != 72 {
		goto aM
	}
	if P&255 != 1 {
		goto s
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto K
	}
	p = base.I32_trunc_sat_f64_u(r)
aN:
	if 2147483646 < uint32(p) {
		goto L
	}
	if base.F64_ne(r, base.F64_convert_i32_u(p)) != 0 {
		goto L
	}
	iJ = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	bj = base.I32_trunc_sat_f64_u(iJ)
	Q = e + bj
	h4 = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(h4) <= uint32(p) {
		goto t
	}
	h5 = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(h5) <= uint32(p) {
		goto t
	}
	h6 = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	l = *(*int64)(unsafe.Add(b, uint32(e+h6+p<<3)))
	if l == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(l) {
		goto aO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = l
u:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aM
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = fX
	if base.I32_wrap_i64(aM) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(bj)
	aN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aN
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fY
	Fn1583(m, a+2704, a+656, p)
	b = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = f0
aP:
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = f2
v:
	H = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = H
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = f3
	if 1 < uint64(H+-1) {
		goto aQ
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) != 1 {
		goto w
	}
M:
	I = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = I
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = f6
	if 1 < uint64(I+-1) {
		goto aR
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto N
	}
	goto e
aJ:
	bf = base.I32_wrap_i64(G)
	bg = base.I32_wrap_i64(aK)
	if bg&-129 != 67 {
		goto aS
	}
	if bf&-129 == 67 {
		goto aT
	}
aS:
	if bg != bf {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bF) == base.I32_trunc_sat_f64_u(bG) {
		goto r
	}
	goto c
aT:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fE
	h3 = Fn2594(m, a+784, a+768)
	b = m.M
	if h3 == 0 {
		goto c
	}
	goto r
t:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aL
	goto u
s:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fU
	Fn1683(m, a+2704, a+720, a+704)
	b = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fW
	goto v
aM:
	if bh&-129 != 67 {
		goto s
	}
	if P&255 != 1 {
		goto s
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fO
	Fn1086(m, a+2704, a+752, a+736)
	b = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fQ
	goto v
K:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aU
	}
	bi = 0
aV:
	p = bi
	goto aN
aU:
	bi = -1
	goto aV
L:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fI
	Fn1683(m, a+2704, a+688, a+672)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fK
	goto v
aO:
	if l&4398046511104 != 0 {
		bk = a + 2704
		*(*int64)(unsafe.Add(b, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto u
w:
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = 0
	goto M
aQ:
	if H == 0 {
		goto w
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f5
	ib = Fn2487(m, a+640)
	b = m.M
	if ib != 0 {
		goto M
	}
	goto w
N:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ga
	Fn2612(m, a+2704, a+608, 4392, 1164392)
	b = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aO
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gc
	Fn2612(m, a+2704, a+592, 93024, 1164464)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aQ
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ge
	Fn2612(m, a+2704, a+576, 93024, 1164536)
	b = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aS
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gg
	Fn2612(m, a+2704, a+560, 94136, 1164608)
	b = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aU
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gi
	Fn2612(m, a+2704, a+544, 93072, 1164680)
	b = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gm
	Fn2612(m, a+2704, a+528, 68448, 1164752)
	b = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gr
	Fn2612(m, a+2384, a+512, 320, 1164824)
	b = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gH
	Fn730(m, a+2704, l1, a+496, a+480, a+464, a+448, a+432, a+416, a+400, a+384)
	b = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	goto c
aR:
	if I == 0 {
		goto e
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = f8
	ic = Fn2487(m, a+624)
	b = m.M
	if ic == 0 {
		goto e
	}
	goto N
P:
	ip = Fn2503(m, bn, bl)
	b = m.M
	s = ip
	goto Q
}
func Fn173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, am, cp, an, ao, R, cq, cr, cs, ct, cu, ap, aq, cv, cw, ar int64
	var cx, cy, cz, as, at, cA, cB, au, u, cC, cD, cE, av, cF, cG, cH int64
	var aw, cI, cJ, cK, cL, cM, ax, ay, az, aA, aB, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, aC, cW, cX, cY, cZ, c0, aD, c1, c2, c3, c4, c5 int64
	var c6, c7, S, c8, T, aE, aF, f, c9, da, db, dc, dd, de, df, dg int64
	var dh, di, n, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, aG, aH, dz, aI, dA, dB, dC, dD, dE, aJ, aK, U, dF int64
	var dG, dH, dI, dJ, aL, aM, dK, dL, dM, dN, aN, dO, aO, dP, dQ, dR int64
	var dS, dT, dU, aP, dV, aQ, dW, dX, dY, dZ, d0, d1, aR, aS, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, aT, aU, ec, ed, aV, ee, ef, eg int64
	var eh, ei, ej, ek, el, aW, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, ey, r, aX, ez, eA, eB, eC, aY, eD, eE, eF, eG, eH, aZ int64
	var a0, a1, eI, eJ, eK, eL, eM, a2, a3, eN, eO, a4, eP, eQ, a5, a6 int64
	var V, W, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, a7, e7, e8, e9, fa, fb, fc, fd, fe, ff, a8, a9, ba, bb int64
	var fg, fh, bc, bd, X, Y, fi, fj, fk, fl, fm, fn, fo, fp, be, fq int64
	var fr, fs, ft, fu, fv, fw, h, bf, fx, fy, fz, fA, fB, v, bg, bh int64
	var bi, fC, fD, fE, bj, fF, fG, fH, bk, fI, bl, w, fJ, fK, fL, fM int64
	var fN, fO, fP, fQ, bm, bn, x, fR, fS, fT, fU, fV, fW, bo, fX, fY int64
	var fZ, f0, bp, bq, f1, f2, br, f3, f4, f5, f6, f7, bs, y, f8, bt int64
	var f9, ga, gb, gc, bu, gd, bv, z, ge, gf, gg, gh, gi, gj, bw, bx int64
	var A, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, by, B, gx int64
	var gy, gz, bz, gA, gB, bA, C, gC, gD, gE, gF, gG, gH, gI, gJ, bB int64
	var bC, D, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, b, j, d, gZ, g0, g1, g2, g3, g4, g5, g6, bD, bE, Z, E int32
	var g7, g8, g9, ha, s, hb, bF, F, bG, t, bH, bI, hc, hd, he, hf int32
	var bJ, hg, hh, hi, hj, hk, hl, hm, hn, G, ho, H, bK, hp, hq, hr int32
	var hs, bL, I, ht, hu, hv, hw, hx, bM, o, bN, aa, hy, hz, hA, bO int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, hV, hW, hX, hY, bP, l, hZ, h0, h1, h2, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, ic, id, ie, bQ, bR, ig, ih, bS, ii int32
	var ij, ab, ik, bT, bU, il, im, in, io, ip, ac, iq, ad, ir, is, it int32
	var iu, iv, J, iw, K, bV, ix, iy, iz, iA, bW, bX, ae, L, iB, iC int32
	var iD, iE, p, bY, iF, N, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, bZ, b0, af, O, i0, i1 int32
	var i2, i3, q, b1, i4, P, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, ag, ah, ai, jj, jk, jl, jm, jn, jo, jp, aj, ak int32
	var al int32
	var e, jq, b2, b3, jr, js, jt, ju, jv, jw, b4, b5, k, g, jx, jy float64
	var jz, jA, b6, b7, jB, jC, jD, jE, jF, jG, jH, Q, b8, jI, jJ, b9 float64
	var ca, i, cb, cc, cd, ce, cf, cg, ch, ci, jK, cj, ck, cl, cm, jL float64
	var jM, cn, co, jN float64
	_ = ht
	c = 0
	gY = m.G0
	b = gY - 3024
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	jq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = am
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cp
	Fn2612(m, b+2928, b+2240, 94840, 1345328)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = an
	Fn2612(m, b+2960, b+2224, 105888, 1345400)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = R
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cq
	if 1 < uint64(R+-1) {
		goto I
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto k
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = e
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	jr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = jr
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ar
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cz
	Fn2612(m, b+3008, b+2160, 108016, 1345616)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = as
	Fn2612(m, b+3008, b+2144, 68536, 1345688)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = e
	au = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	js = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = js
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = au
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = u
	Fn1693(m, b+3008, b+2128, b+2112)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[2]))))
	Z = bD * 12
	E = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	g7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	if uint32(g7) <= uint32(E) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3]))) = E + bE
	g8 = *(*int32)(unsafe.Add(a, _consts[5]))
	g9 = 72
	*(*uint8)(unsafe.Add(a, uint32(g8+int32(uint32(E)>>4)))) = uint8(g9)
	s = E
K:
	hb = 0
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	F = bF + s
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = hb
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	bG = s + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	base.MemoryFill(m, bF+bG, int32(0), int32(32))
	t = j + s
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(s)
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cE
	bI = Fn2593(m, b+2096, 108032, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_s(bI)
	if bI == bH {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = e
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	jt = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = av
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cF
	Fn2612(m, b+3008, b+2080, 97168, 1345760)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cH
	Fn2612(m, b+2992, b+2064, 108048, 1345832)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = e
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ju = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aw
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cI
	Fn2612(m, b+2832, b+2048, 108016, 1345904)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cK
	Fn2612(m, b+2816, b+2032, 68536, 1345976)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cM
	bJ = Fn2593(m, b+2016, 98264, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_s(bJ)
	if bJ == 0 {
		goto l
	}
	hg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if hg == 0 {
		goto L
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ay
	az = 4679444522000711680
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aA
	Fn1139(m, b+2752, b+2000, b+1984, -378767545)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = e
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	jv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aB
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cN
	Fn2612(m, b+2704, b+1968, 108016, 1346048)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cP
	Fn2612(m, b+2688, b+1952, 108064, 1346120)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cV
	Fn1682(m, b+2784, b+1936, b+1920, b+1904)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
M:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c7
l:
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(hr)
	b4 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if S != 7 {
		goto N
	}
	if base.I32_trunc_sat_f64_u(b4) == 0 {
		goto e
	}
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = S
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c8
	Fn2612(m, b+3008, b+1808, 106936, 1346336)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = T
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aE
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	I = base.I32_wrap_i64(T)
	ht = base.B2i32(I != 72)
	b5 = float64(0)
	k = b5
	g = b5
	f = aF
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = k
	if I != 72 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	jx = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	hu = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(jx))))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(hu)
Q:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if dd != 1 {
		goto m
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if de != 1 {
		goto m
	}
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	jz = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.F64_lt(jy, jz) != 0 {
		goto n
	}
e:
	iz = *(*int32)(unsafe.Add(a, uint32(t)))
	if iz == 0 {
		goto R
	}
	iA = 2
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[2]))))
	ae = bW * 12
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	iB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	if uint32(iB) <= uint32(L) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3]))) = L + bX
	iC = *(*int32)(unsafe.Add(a, _consts[5]))
	iD = 72
	*(*uint8)(unsafe.Add(a, uint32(iC+int32(uint32(L)>>4)))) = uint8(iD)
	p = L
T:
	bY = 0
	iF = *(*int32)(unsafe.Add(a, _consts[0]))
	N = iF + p
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = iA
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = bY
	cb = float64(57624)
	iG = *(*int32)(unsafe.Add(a, _consts[20]))
	if iG != 0 {
		cc = cb
		goto U
	}
	iH = Fn1329(m)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	cc = base.F64_convert_i32_u(iH)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cc
	bf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fz
	Fn1284(m, b+2384, b+768, b+752)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fB
	Fn2578(m, p, 0, b+736)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[19]))
	iN = Fn2579(m, iM+728, iL)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(iN)
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = v
	bg = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = v
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bh
	bi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fC
	Fn1366(m, b+2352, b+720, b+704, b+688)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fE
	Fn2578(m, p, 1, b+672)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(p)
	iR = *(*int32)(unsafe.Add(a, _consts[20]))
	if iR != 0 {
		cd = cb
		goto V
	}
	iS = Fn1329(m)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	cd = base.F64_convert_i32_u(iS)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = cd
	bj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bj
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fH
	Fn1288(m, b+3008, b+656, b+640)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bk
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fI
	if base.I32_wrap_i64(bk) != 32 {
		goto W
	}
	bl = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	ce = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = w
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fM
	Fn1421(m, b+3008, b+544, b+528, b+512)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = fO
X:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 1 < uint64(bo+-1) {
		goto Y
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto o
	}
p:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gB
Z:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if jl != 32 {
		goto aa
	}
	bA = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = e
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	cn = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = cn
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = C
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gF
	Fn1421(m, b+3008, b+320, b+304, b+288)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gH
ab:
	jp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jp == 0 {
		goto ac
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gT
	aj = b + 272
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if ak < 6 {
		goto q
	}
	if ak&2147483519 == 67 {
		goto q
	}
	jN = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.B2i32(ak != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jN) != 0) != 0 {
		al = aj
		goto ad
	}
q:
	al = b + 256
ad:
	gU = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gV
c:
	m.G0 = b + 3024
	return
a:
	return
k:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cu
	Fn2612(m, b+3008, b+2192, 105888, 1345472)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ap
	Fn2612(m, b+2896, b+2176, 86768, 1345544)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cw
	goto d
I:
	if R == 0 {
		goto d
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cs
	g1 = Fn2487(m, b+2208)
	a = m.M
	if g1 == 0 {
		goto d
	}
	goto k
J:
	ha = Fn2503(m, bE, 72)
	a = m.M
	s = ha
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = e
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	jw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aC
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cW
	Fn2612(m, b+2736, b+1888, 108016, 1346192)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cY
	Fn2612(m, b+2720, b+1872, 108064, 1346264)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	G = Fn2481(m, hn, 72)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	H = j + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + 16
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = bK
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c0
	Fn2575(m, G, bK, b+1856)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(G)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aD
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c3
	Fn1136(m, b+3008, b+1840, b+1824)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c5
	goto M
P:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = da
	Fn1690(m, b+3008, b+1792)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dc
	goto Q
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = k
	if I != 72 {
		goto ae
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto r
	}
	o = base.I32_trunc_sat_f64_u(k)
af:
	if 2147483646 < uint32(o) {
		goto s
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto s
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	bN = base.I32_trunc_sat_f64_u(jA)
	aa = j + bN
	hy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(hy) <= uint32(o) {
		goto f
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(hz) <= uint32(o) {
		goto f
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	n = *(*int64)(unsafe.Add(a, uint32(j+hA+o<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = n
g:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aH
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dz
	if base.I32_wrap_i64(aH) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(bN)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aI
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dA
	Fn1583(m, b+3008, b+1648, o)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dC
ah:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = dE
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aJ
	Fn2612(m, b+3008, b+1632, 107224, 1346408)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = U
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dF
	if 1 < uint64(U+-1) {
		goto ai
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) != 1 {
		goto i
	}
	i = g
	h = f
b:
	k = base.F64_add(k, float64(1))
	g = i
	f = h
	goto O
m:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = di
	hw = Fn2606(m, b+1776, b+1760)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if hw != -1 {
		goto e
	}
	goto n
f:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aG
	goto g
ae:
	if I&-129 != 67 {
		goto aj
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dq
	Fn1086(m, b+3008, b+1712, b+1696)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ds
	goto h
r:
	if base.F64_gt(k, float64(0)) != 0 {
		goto ak
	}
	bM = 0
al:
	o = bM
	goto af
ak:
	bM = -1
	goto al
s:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dm
	Fn1683(m, b+2848, b+1680, b+1664)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto h
ag:
	if n&4398046511104 != 0 {
		bO = b + 3008
		*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
aj:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dw
	Fn1683(m, b+3008, b+1744, b+1728)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = dy
	goto h
i:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dJ
	Fn2612(m, b+3008, b+1600, 103904, 1346480)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aL
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dL
	Fn1693(m, b+2624, b+1584, b+1568)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dN
	Fn2612(m, b+3008, b+1552, 103984, 1346552)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 0
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aO
	if aN != aO {
		goto am
	}
	jB = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.F64_gt(jB, float64(0)) != 0 {
		goto t
	}
	i = g
	h = f
	goto b
ai:
	if U == 0 {
		goto i
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dH
	hG = Fn2487(m, b+1616)
	a = m.M
	if hG != 0 {
		i = g
		h = f
		goto b
	}
	goto i
t:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dU
	Fn2612(m, b+3008, b+1504, 107704, 1346624)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aP
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 0
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aQ
	if aP != aQ {
		goto an
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_gt(jC, float64(0)) != 0 {
		goto u
	}
	i = g
	h = f
	goto b
am:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dS
	hK = Fn2606(m, b+1536, b+1520)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if hK != -1 {
		i = g
		h = f
		goto b
	}
	goto t
u:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d1
	Fn2612(m, b+3008, b+1456, 98920, 1346696)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aR
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d3
	Fn2612(m, b+2800, b+1440, 104000, 1346768)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if d4 != 1 {
		goto v
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if d5 != 1 {
		goto v
	}
	jD = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_lt(jD, jE) != 0 {
		goto w
	}
	i = g
	h = f
	goto b
an:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dZ
	hN = Fn2606(m, b+1488, b+1472)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if hN != -1 {
		i = g
		h = f
		goto b
	}
	goto u
w:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eb
	Fn2612(m, b+3008, b+1392, 98912, 1346840)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aT
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ed
	Fn2612(m, b+3008, b+1376, 107720, 1346912)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aV
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if ef != 1 {
		goto x
	}
	if aV != 1 {
		goto x
	}
	jF = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	jG = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_lt(jF, jG) != 0 {
		goto y
	}
	i = g
	h = f
	goto b
v:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d9
	hR = Fn2606(m, b+1424, b+1408)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if hR != -1 {
		i = g
		h = f
		goto b
	}
	goto w
y:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = el
	Fn171(m, b+2832, b+1328)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if f&4294967167 != 67 {
		goto ao
	}
	if aW&4294967167 != 67 {
		goto j
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ep
	Fn2587(m, b+3008, b+1280, b+1264)
	a = m.M
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = er
z:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ey
	r = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = r
	aX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aX
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(bP)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if r&-129 != 67 {
		goto A
	}
	l = base.I32_trunc_sat_f64_u(Q)
	hZ = *(*int32)(unsafe.Add(a, _consts[21]))
	if hZ != l {
		goto ap
	}
	h0 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = h0
ap:
	h1 = *(*int32)(unsafe.Add(a, _consts[23]))
	if h1 != l {
		goto aq
	}
	h2 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = h2
aq:
	h3 = *(*int32)(unsafe.Add(a, _consts[25]))
	if h3 != l {
		goto ar
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = h4
ar:
	h5 = *(*int32)(unsafe.Add(a, _consts[27]))
	if h5 != l {
		goto as
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = h6
as:
	h7 = *(*int32)(unsafe.Add(a, _consts[29]))
	if h7 != l {
		goto at
	}
	h8 = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = h8
at:
	h9 = *(*int32)(unsafe.Add(a, _consts[31]))
	if h9 != l {
		goto au
	}
	ia = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ia
au:
	ib = *(*int32)(unsafe.Add(a, _consts[33]))
	if ib != l {
		goto av
	}
	ic = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ic
av:
	id = *(*int32)(unsafe.Add(a, _consts[35]))
	if id != l {
		goto A
	}
	ie = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = ie
A:
	bQ = j + bP
	b8 = *(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[37])))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[38]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = base.I64_extend_i32_u(bR) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = r
	if r != 1 {
		goto B
	}
	if bR&255 != 1 {
		goto B
	}
	if base.F64_gt(Q, b8) != 0 {
		goto C
	}
aw:
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a2
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(bT)
	bU = j + bT
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[39]))))
	jJ = *(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a3
	if a3 != 6 {
		goto ax
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eO
	Fn1507(m, b+2464, b+1152)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if 1 < uint64(a4+-1) {
		goto ay
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto D
	}
E:
	ac = Fn2481(m, bL, 72)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ad = j + ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(ac)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a7
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fb
	Fn1138(m, b+3008, b+1056, b+1040, b+1024)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = fd
az:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ff
aA:
	a8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a8
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = a9
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ba
	bb = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ba
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fh
	Fn1366(m, b+2640, b+1008, b+992, b+976)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if it == 0 {
		goto aB
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bc
	Fn2612(m, b+3008, b+960, 68512, 1347416)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = X
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fl
	Fn1682(m, b+3008, b+944, b+928, b+912)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fn
aC:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fw
	i = Q
	h = r
	goto b
x:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ej
	hV = Fn2606(m, b+1360, b+1344)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV != -1 {
		i = g
		h = f
		goto b
	}
	goto y
j:
	es = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ev
	Fn1004(m, b+3008, b+1312, b+1296)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ex
	goto z
ao:
	if f != 1 {
		goto j
	}
	if aW != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_add(g, jH)
	goto z
C:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aY
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = eD
	bS = base.I32_wrap_i64(aY)
	if bS == 72 {
		goto aD
	}
	if bS == 0 {
		goto aE
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eH
	Fn1531(m, b+2768, b+800, 304, b+784, 1347128, 1)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ab = b + 2768
aF:
	eL = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = eM
	goto e
B:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eC
	ig = Fn2606(m, b+1248, b+1232)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ig != 1 {
		goto aw
	}
	goto C
aE:
	Fn2501(m, 42, 67560)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	jI = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(jI))
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aZ
	a0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = a0
	a1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a1
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eK
	Fn1084(m, b+3008, b+848, b+832, b+816)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ab = b + 2880
	goto aF
ax:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eY
	Fn2612(m, b+2608, b+1216, 69336, 1479104)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e4
	Fn1682(m, b+3008, b+1200, b+1184, b+1168)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e6
	goto aA
D:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a5
	Fn2612(m, b+3008, b+1120, 69336, 1347344)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eU
	Fn1682(m, b+3008, b+1104, b+1088, b+1072)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = eW
	goto az
ay:
	if a4 == 0 {
		goto E
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eQ
	il = Fn2487(m, b+1136)
	a = m.M
	if il == 0 {
		goto E
	}
	goto D
aB:
	J = Fn2481(m, bL, 72)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	K = j + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fp
	Fn2575(m, J, bV, b+896)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(J)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = be
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fs
	Fn1136(m, b+3008, b+880, b+864)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fu
	goto aC
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = e
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	jK = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = jK
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f8
	Fn1693(m, b+3008, b+240, b+224)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 1 < uint64(bt+-1) {
		goto aG
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = e
	by = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	jM = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = jM
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gx
	Fn1693(m, b+3008, b+16, b)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jk == 0 {
		goto aH
	}
	gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gz
	goto c
S:
	iE = Fn2503(m, bX, 72)
	a = m.M
	p = iE
	goto T
W:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fQ
	Fn2612(m, b+3008, b+624, 31232, 1479248)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bn
	cf = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = cf
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fU
	Fn1689(m, b+3008, b+608, b+592, b+576, b+560)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = fW
	goto X
o:
	iZ = 2
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[2]))))
	af = bZ * 12
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	i0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(i0) <= uint32(O) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = O + b0
	i1 = *(*int32)(unsafe.Add(a, _consts[5]))
	i2 = 72
	*(*uint8)(unsafe.Add(a, uint32(i1+int32(uint32(O)>>4)))) = uint8(i2)
	q = O
aJ:
	b1 = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[0]))
	P = i4 + q
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = iZ
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f0
	Fn2612(m, b+3008, b+480, 99536, 1347560)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	Fn2578(m, q, 0, b+464)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f2
	Fn2578(m, q, 1, b+448)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(q)
	i8 = *(*int32)(unsafe.Add(a, _consts[20]))
	if i8 != 0 {
		ci = float64(57624)
		goto aK
	}
	i9 = Fn1329(m)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	ci = base.F64_convert_i32_u(i9)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ci
	br = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f5
	Fn1285(m, b+3008, b+432, b+416)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = f7
	goto Z
Y:
	if bo == 0 {
		goto p
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fY
	iY = Fn2487(m, b+496)
	a = m.M
	if iY == 0 {
		goto p
	}
	goto o
aI:
	i3 = Fn2503(m, b0, 72)
	a = m.M
	q = i3
	goto aJ
F:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gc
	Fn2612(m, b+3008, b+192, 99536, 1347632)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bu
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gd
	if base.I32_wrap_i64(bu) != 32 {
		goto aL
	}
	bv = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = e
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	cl = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = z
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gh
	Fn1421(m, b+2944, b+96, b+80, b+64)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
aM:
	ji = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ji == 0 {
		goto aN
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gs
	ag = b + 48
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ah < 6 {
		goto H
	}
	if ah&2147483519 == 67 {
		goto H
	}
	jL = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.B2i32(ah != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jL) != 0) != 0 {
		ai = ag
		goto aO
	}
H:
	ai = b + 32
aO:
	gt = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gu
	goto c
aG:
	if bt == 0 {
		goto G
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ga
	jd = Fn2487(m, b+208)
	a = m.M
	if jd == 0 {
		goto G
	}
	goto F
aL:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gj
	Fn2612(m, b+3008, b+176, 31232, 1479392)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bx
	cm = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cm
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = cm
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gn
	Fn1689(m, b+2944, b+160, b+144, b+128, b+112)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto aM
aN:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gw
	goto c
aH:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto c
aa:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gJ
	Fn2612(m, b+3008, b+400, 31232, 1479320)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bC
	co = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = co
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bB
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gN
	Fn1689(m, b+3008, b+384, b+368, b+352, b+336)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gP
	goto ab
ac:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gX
	goto c
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, y, s, z, j, A, at, au, av, B, aw, ax, ay, az, C, D int64
	var aA, aB, aC, aD, E, F, aE, aF, aG, aH, aI, aJ, G, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, k, H, I, aU, aV, aW, aX, aY, aZ int64
	var t, a0, a1, a2, J, K, e, L, N, O, a3, c, a4, a5, a6, a7 int64
	var u, a8, a9, ba, bb, bc, bd, be, bf, P, Q, R, f, S, T, U int64
	var bg, d, bh, bi, bj, bk int64
	var bl, b, V, v, W, bm, bn, bo, bp, bq, br, bs, X, bt, bu, bv int32
	var Y, Z, bw, l, aa, bx, by, bz, bA, ab, ac, ad, w, n, bB, bC int32
	var bD, h, o, ae, bE, bF, bG, bH, bI, bJ, bK, bL, af, ag, ah, x int32
	var p, bM, bN, bO, i, q, ai, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, aj, ak, al, am, bX, an, ao, ap, aq, ar, bY, bZ float64
	var r, as float64
	g = 0
	bl = m.G0
	b = bl - 1072
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if y == g {
		goto o
	}
	if y != 7 {
		goto d
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bT) != 0 {
		goto d
	}
o:
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if s == 0 {
		goto e
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = base.I32_trunc_sat_f64_u(bU)
	if s != 7 {
		goto p
	}
	if V == 0 {
		goto e
	}
p:
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if z == 0 {
		goto q
	}
	if z != 7 {
		goto f
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bV) != 0 {
		goto f
	}
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	W = v + l1
	bW = *(*float64)(unsafe.Add(a, uint32(W)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bW
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	A = int64(*(*uint8)(unsafe.Add(a, uint32(W)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	at = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	Fn1682(m, b+832, b+480, b+464, b+448)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(B+-1) {
		goto r
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto g
	}
b:
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aJ
e:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if G != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4607182418800017408
t:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
u:
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aL
d:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	Fn726(m, l4, b+176)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto v
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	Fn1531(m, b+1024, b+160, 93024, b+144, 1202480, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	Fn2612(m, b+1056, b+128, 92872, 1202552)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = H
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l5))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	an = *(*float64)(unsafe.Add(a, uint32(l4)))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if k != 1 {
		goto w
	}
	l = base.B2i32(I == 1) & base.F64_eq(ao, an)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(l)
	if l == 0 {
		goto i
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	aa = 0
	bx = Fn2593(m, b+80, aa, aa)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	if bx != 0 {
		goto x
	}
	ap = float64(1)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ap
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = t
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a0
	if 1 < uint64(t+-1) {
		goto z
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto j
	}
k:
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	r = bZ
A:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = r
	if 1 < uint64(u+-1) {
		goto B
	}
	as = float64(0)
	if base.F64_gt(r, as)|base.F64_lt(r, as) == 1 {
		goto l
	}
c:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn728(m, b+1056, b, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 1072
	return
m:
	af = 72
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[2]))))
	x = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(bM) <= uint32(p) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = p + ah
	bN = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(p)>>4)))) = uint8(af)
	i = p
D:
	q = v + i
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	Q = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	Fn2574(m, i, ai, b+336)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	S = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(i)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	bg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	Fn776(m, b+992, b+320, b+304, b+288, b+272)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	bh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	Fn984(m, b+720, b+256, b+240, b+224, b+208)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	Fn2499(m, b+192)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2501(m, 42, 67560)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = 72
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[2]))))
	w = ac * 12
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(bB) <= uint32(n) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = n + ad
	bC = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(n)>>4)))) = uint8(ab)
	h = n
F:
	o = bA + h
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h + 16
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	J = 4636174341401214976
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	Fn2574(m, h, ae, b+640)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	L = 4636174341401214976
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(h)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = O
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	Fn776(m, b+1024, b+624, b+608, b+592, b+576)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	Fn984(m, b+896, b+560, b+544, b+528, b+512)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	Fn2499(m, b+496)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	if base.I32_wrap_i64(s) != 72 {
		goto G
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v+V)))
	am = base.F64_convert_i32_u(bo)
H:
	if base.F64_gt(am, float64(1)) == 0 {
		goto n
	}
	goto m
r:
	if B == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	bn = Fn2487(m, b+432)
	a = m.M
	if bn == 0 {
		goto b
	}
	goto g
n:
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = F
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	Fn1683(m, b+1056, b+368, b+352)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aH
	goto b
I:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	bq = Fn2606(m, b+400, b+384)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto m
	}
	goto n
G:
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	Fn1690(m, b+1056, b+416)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	C = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = al
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = D
	if C != D {
		goto I
	}
	am = al
	goto H
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	bX = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = base.B2i32(G == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bX) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(X)
	if X != 1 {
		goto u
	}
	goto t
w:
	Y = base.I32_wrap_i64(I)
	Z = base.I32_wrap_i64(k)
	if Z&-129 != 67 {
		goto J
	}
	if Y&-129 == 67 {
		aU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
		aV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
		aW = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
		aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
		bw = Fn2594(m, b+112, b+96)
		a = m.M
		l = bw
		goto h
	}
J:
	if Z != Y {
		*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 0
		goto i
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(ao) == base.I32_trunc_sat_f64_u(an))
	goto h
x:
	ap = float64(0)
	goto y
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	bz = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bY = *(*float64)(unsafe.Add(a, uint32(l5)))
	r = base.F64_convert_i32_u(base.B2i32(bz != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bY) != 0))
	goto A
z:
	if t == 0 {
		goto k
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	by = Fn2487(m, b+64)
	a = m.M
	if by == 0 {
		goto k
	}
	goto j
E:
	bD = Fn2503(m, ad, ab)
	a = m.M
	h = bD
	goto F
l:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	Fn1531(m, b+992, b+32, 4392, b+16, 1202624, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
B:
	if u == 0 {
		goto c
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	bJ = Fn2487(m, b+48)
	a = m.M
	if bJ == 0 {
		goto c
	}
	goto l
C:
	bO = Fn2503(m, ah, af)
	a = m.M
	i = bO
	goto D
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, a9, cu, cv, gT, gU, gV, S, gW, gX, gY, gZ, cw, cx, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, ba, g8, bb, cy, cz, g9, ha, hb, T, hc int64
	var hd, he, hf, cA, hg, hh, hi, cB, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, cC, cD, hA, hB, hC, hD, hE int64
	var hF, cE, hG, hH, bc, bd, cF, cG, hI, hJ, hK, U, hL, hM, hN, hO int64
	var hP, hQ, be, hR, cH, cI, cJ, hS, hT, cK, hU, hV, cL, cM, hW, hX int64
	var at, bf, t, cN, hY, hZ, cO, cP, cQ, cR, h0, h1, h2, h3, h4, h int64
	var h5, h6, cS, h7, h8, h9, ia, cT, cU, ib, ic, cV, id, ie, ig, cW int64
	var cX, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, cY, iu int64
	var iv, cZ, bg, iw, ix, c0, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, j, c1, iK, iL, iM, iN, c2, c3, iO, iP, c4, iQ, iR, c5 int64
	var iS, iT, iU, iV, iW, c6, iX, iY, iZ, c7, i0, i1, i2, i3, i4, i5 int64
	var i6, bh, i7, i8, i9, ja, jb, c8, c9, jc, jd, au, je, jf, jg, jh int64
	var ji, jj, jk, jl, jm, jn, da, jo, jp, jq, jr, js, jt, ju, jv, jw int64
	var bi, V, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, db int64
	var dc, u, dd, jK, jL, jM, jN, de, df, jO, jP, dg, jQ, jR, dh, jS int64
	var jT, jU, jV, jW, di, jX, jY, bj, jZ, j0, j1, j2, j3, j4, j5, j6 int64
	var j7, j8, j9, ka, bk, kb, bl, kc, kd, ke, kf, dj, kg, kh, ki, kj int64
	var kk, kl, km, kn, ko, kp, dk, kq, kr, dl, ks, kt, ku, kv, kw, kx int64
	var ky, kz, kA, kB, kC, kD, bm, kE, kF, kG, kH int64
	var kI, b, v, kJ, dm, kK, kL, kM, dn, kN, kO, do, kP, dp, av, kQ int32
	var kR, kS, kT, dq, kU, kV, kW, dr, ds, dt, kX, aw, kY, du, kZ, bn int32
	var dv, dw, bo, k0, k1, k2, k3, k4, bp, dx, k5, dy, dz, dA, dB, k6 int32
	var W, D, bq, br, dC, E, ax, dD, dE, dF, dG, bs, X, dH, bt, dI int32
	var dJ, dK, dL, ay, bu, Y, dM, dN, dO, bv, bw, dP, dQ, dR, dS, dT int32
	var bx, az, dU, dV, k7, dW, aA, by, k8, dX, B, dY, dZ, Z, aB, k9 int32
	var la, i, r, w, p, lb, n, F, aC, lc, bz, aa, d0, d1, d2, d3 int32
	var aD, d4, ld, le, d5, d6, ab, bA, lf, d7, lg, d8, d9, lh, ea, aE int32
	var li, bB, bC, aF, eb, ec, lj, aG, bD, aH, lk, ed, ac, ee, ef, ll int32
	var eg, eh, lm, ei, bE, ln, lo, ej, bF, ek, el, ad, em, lp, lq, bG int32
	var bH, bI, lr, en, ls, G, lt, eo, ep, eq, lu, lv, aI, er, lw, lx int32
	var es, et, eu, ev, ew, ex, aJ, ly, bJ, bK, lz, ey, ez, lA, eA, eB int32
	var lB, eC, eD, eE, lC, o, lD, x, aK, lE, lF, bL, lG, lH, lI, lJ int32
	var bM, lK, lL, lM, lN, eF, k, eG, eH, eI, eJ, eK, lO, eL, eM, lP int32
	var eN, ae, H, lQ, y, eO, eP, lR, aL, lS, lT, lU, eQ, lV, eR, eS int32
	var lW, lX, lY, eT, eU, lZ, bN, l4, l5, l6, bO, l7, l8, eV, l9, ma int32
	var c, z, s, g, I, aM, mb, bP, af, eW, eX, eY, eZ, aN, e0, mc int32
	var md, e1, e2, ag, bQ, me, e3, mf, e4, e5, mg, e6, aO, mh, bR, bS int32
	var aP, e7, e8, mi, aQ, bT, aR, mj, e9, ah, fa, fb, mk, fc, fd, ml int32
	var fe, bU, mm, mn, ff, bV, fg, fh, ai, fi, mo, mp, bW, bX, bY, mq int32
	var fj, mr, J, ms, fk, mt, mu, mv, aS, bZ, mw, mx, fl, fm, fn, fo int32
	var fp, aT, my, b0, b1, mz, fq, fr, mA, aU, fs, mB, ft, fu, mC, fv int32
	var fw, b2, fx, mD, mE, mF, mG, fy, mH, fz, mI, mJ, mK, mL, fA, mM int32
	var mN, fB, fC, mO, aV, mP, fD, b3, fE, mQ, aj, fF, fG, fH, mR, mS int32
	var fI, fJ, mT, fK, mU, mV, K, fL, fM, e, b4, L, aW, mW, b5, ak int32
	var fN, aX, fO, mX, mY, fP, fQ, al, b6, mZ, fR, m0, fS, fT, m1, fU int32
	var aY, m2, b7, b8, aZ, fV, fW, m3, a0, b9, a1, m4, fX, am, fY, fZ int32
	var m5, f0, f1, m6, f2, ca, m7, m8, f3, cb, f4, f5, an, f6, m9, na int32
	var cc, cd, ce, nb, f7, nc, N, nd, f8, ne, nf, ng, a2, cf, nh, ni int32
	var f9, ga, gb, gc, gd, a3, nj, cg, ch, nk, ge, gf, nl, a4, gg, nm int32
	var gh, gi, nn, gj, gk, ci, gl, no, np, nq, gm, nr, gn, ns, nt, gp int32
	var gq, cj, ao, nu, gr, ck, gs, nv, gt, gu, gv, nw, nx, gw, gx, ny int32
	var gy, nz, nA, nB, nC, nD, nE, nF, nG, ap, cl, q, gz, gA, nH, gB int32
	var gC, gD, nI, nJ, gE, nK, gF, gG, nL, nM, nN, gH, gI, nO, cm, nP int32
	var nQ, nR, cn, nS, nT, gJ, nU, nV int32
	var co, nW, a5, cp, nX, a6, O, nY, nZ, l, cq, cr, n0, a7, gK, n1 float64
	var n2, cs, gL, A, n3, f, n4, aq, P, n5, n6, n7, n8, n9, oa, ob float64
	var oc, d, od, ar, Q, oe, of, og, gM, oh, oi, oj, gN, ok, gO, ct float64
	var ol, as, R, om, gP, on, oo, gQ, gR, op, a8, oq, gS float64
	_ = lD
	C = 0
	kI = m.G0
	b = kI - 1712
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = C
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 33 {
		goto at
	}
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(a9) != 7 {
		a5 = co
		S = a9
		goto z
	}
	if base.I32_trunc_sat_f64_u(co) == 0 {
		a5 = co
		S = a9
		goto z
	}
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cu
	cv = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cv
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cu
	Fn1127(m, b+1680, b+96, b+80)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	nW = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a5 = nW
	S = gV
z:
	dm = base.I32_wrap_i64(S)
	if dm != 5 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a5
A:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cx
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g5
	Fn1132(m, b+1696, b+48, b+32, b+16, b)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g7
b:
	m.G0 = b + 1712
	return
at:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ba
	g8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g8
	if base.I32_wrap_i64(ba) == 7 {
		bc = ba
		goto B
	}
	if 11 < uint32(v+-80) {
		goto av
	}
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bb) != 7 {
		a6 = cp
		T = bb
		goto C
	}
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		a6 = cp
		T = bb
		goto C
	}
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cy
	cz = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cz
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cy
	Fn1127(m, b+1680, b+1488, b+1472)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	nX = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a6 = nX
	T = hb
C:
	dn = base.I32_wrap_i64(T)
	if dn != 5 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a6
D:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cA
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hg
	if cA&4294967167 != 67 {
		goto e
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hi
	Fn1605(m, b+1696, b+1440)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if base.I32_wrap_i64(cB) != 1 {
		goto e
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cB
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = O
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if do == 72 {
		goto ax
	}
	if do != 0 {
		goto ay
	}
	Fn2501(m, 42, 42128)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a5
	if dm&-129 == 67 {
		gW = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gW
		gX = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gX
		goto A
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gZ
	Fn982(m, b+1680, b+64)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto A
B:
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	aw = base.I32_trunc_sat_f64_u(cq)
	if aw == 0 {
		goto az
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bd) != 7 {
		a7 = cr
		U = bd
		goto E
	}
	if base.I32_trunc_sat_f64_u(cr) == 0 {
		a7 = cr
		U = bd
		goto E
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cF
	cG = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cG
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cF
	Fn1127(m, b+1680, b+1296, b+1280)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a7 = n0
	U = hK
E:
	du = base.I32_wrap_i64(U)
	if du != 5 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a7
F:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hQ
	if v != 36 {
		goto aB
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gK = *(*float64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	n1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dv = base.I32_trunc_sat_f64_u(n1)
	dw = *(*int32)(unsafe.Add(a, uint32(bn+dv)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = be
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hR
	bo = Fn1083(m, b+1248)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if bo == -1 {
		goto aC
	}
	if bo < dw {
		goto aD
	}
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cH
r:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if k4 != 0 {
		goto aE
	}
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.I32_trunc_sat_f64_u(n2) == 0 {
		goto aF
	}
aE:
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hX
	goto b
e:
	hE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hF
	Fn1129(m, b+1616, b+1424)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if base.I32_wrap_i64(cE) == 7 {
		bc = cE
		goto B
	}
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hH
	goto b
av:
	if v != 9 {
		goto e
	}
	kT = *(*int32)(unsafe.Add(a, _consts[0]))
	nZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	dq = kT + base.I32_trunc_sat_f64_u(nZ)
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+20)))
	if kU != 0 {
		goto e
	}
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hz&4294967167 != 67 {
		goto e
	}
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cC
	cD = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cD
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cC
	kV = Fn2594(m, b+1520, b+1504)
	a = m.M
	if kV == 0 {
		goto e
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kW != 1 {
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
		goto aG
	}
	if base.F64_lt(base.F64_div(float64(1), l), float64(0)) != 0 {
		goto e
	}
aG:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto G
	}
	dt = base.I32_trunc_sat_f64_s(l)
aH:
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = dt
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hD
	goto b
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a6
	if dn&-129 == 67 {
		hc = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hd
		goto D
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hf
	Fn982(m, b+1680, b+1456)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto D
s:
	hx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hy
	goto b
ay:
	hr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hw
	Fn1126(m, b+1696, b+1344, b+1328, b+1312)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	goto s
ax:
	nY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto H
	}
	av = base.I32_trunc_sat_f64_u(O)
aI:
	if 2147483646 < uint32(av) {
		goto I
	}
	if base.F64_ne(O, base.F64_convert_i32_u(av)) != 0 {
		goto I
	}
	hj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hk
	Fn2578(m, base.I32_trunc_sat_f64_u(nY), av, b+1360)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto s
H:
	if base.F64_gt(O, float64(0)) != 0 {
		goto aJ
	}
	dp = 0
aK:
	av = dp
	goto aI
aJ:
	dp = -1
	goto aK
I:
	hl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hq
	Fn1126(m, b+1696, b+1408, b+1392, b+1376)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto s
G:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aL
	}
	dr = 2147483647
aM:
	if base.F64_ne(l, l) != 0 {
		goto aN
	}
	ds = dr
aO:
	dt = ds
	goto aH
aL:
	dr = -2147483648
	goto aM
aN:
	ds = 0
	goto aO
h:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	I = g + aw
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if aM != 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cq
	mb = *(*int32)(unsafe.Add(a, uint32(I)))
	bP = mb * 20
	af = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eW = bP + af
	if s == 0 {
		goto aQ
	}
	if bP < 1 {
		goto d
	}
	eX = base.I32_trunc_sat_f64_u(d)
	eY = 2147483647
	if uint32(eX) < uint32(eY) {
		goto aR
	}
	eZ = eY
aS:
	aN = af
aT:
	e0 = g + aN
	mc = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	if mc != eZ {
		goto aU
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(e0+18))))
	if md&255 == 5 {
		J = aN
		goto k
	}
aU:
	e1 = aN + 20
	if e1 < eW {
		aN = e1
		goto aT
	}
d:
	if v != 7 {
		goto aV
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c5
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = iS
	fx = base.I32_wrap_i64(c5)
	if fx == 7 {
		goto J
	}
	if fx != 33 {
		goto aW
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iU
	Fn1131(m, b+1680, b+624)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
K:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = iZ
aX:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ja
	if c == 212292208 {
		goto aY
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	bi = jb
aZ:
	if bi == 0 {
		goto j
	}
	V = bi
L:
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if V != 7 {
		goto a0
	}
	if base.I32_trunc_sat_f64_u(gN) == 0 {
		goto j
	}
a0:
	fK = base.I32_wrap_i64(V)
	if fK == 7 {
		db = V
		gO = gN
		goto M
	}
	if fK != 33 {
		goto a1
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jE
	Fn1132(m, b+1696, b+528, b+512, b+496, b+480)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	goto b
l:
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h6
	p = Fn1083(m, b+1088)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	F = n + aw
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if aC != 0 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cq
	lc = *(*int32)(unsafe.Add(a, uint32(F)))
	bz = lc * 20
	aa = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d0 = bz + aa
	if w == 0 {
		goto a3
	}
	if bz < 1 {
		goto p
	}
	d1 = base.I32_trunc_sat_f64_u(f)
	d2 = 2147483647
	if uint32(d1) < uint32(d2) {
		goto a4
	}
	d3 = d2
a5:
	aD = aa
a6:
	d4 = n + aD
	ld = *(*int32)(unsafe.Add(a, uint32(d4+4)))
	if ld != d3 {
		goto a7
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(d4+18))))
	if le&255 == 5 {
		G = aD
		goto m
	}
a7:
	d5 = aD + 20
	if d5 < d0 {
		aD = d5
		goto a6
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
	lD = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	n5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aK = base.I32_trunc_sat_f64_u(n5)
	lE = *(*int32)(unsafe.Add(a, _consts[41]))
	if lE != 0 {
		goto a8
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(x+aw)+5)))
	if lF&255 == 0 {
		goto t
	}
a8:
	bL = x + aK
	lG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(lG) <= uint32(p) {
		goto N
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if uint32(lH) <= uint32(p) {
		goto N
	}
	lI = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ig = *(*int64)(unsafe.Add(a, uint32(x+lI+p<<3)))
	if ig != 0 {
		goto t
	}
N:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cW
	cX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cX
	ih = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = il
	Fn1273(m, b+1696, b+960, b+944, i, b+928, b+912)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(n6, float64(0)) != 0 {
		goto t
	}
	in = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = io
	goto b
O:
	br = base.I32_trunc_sat_f64_u(A)
	dC = 2147483647
	if uint32(br) < uint32(dC) {
		goto a9
	}
	E = dC
ba:
	ax = *(*int32)(unsafe.Add(a, uint32(W+br)))
	if bq != 67 {
		goto bb
	}
	dD = 1
	dE = ax << (uint(dD) % 32)
	if dD <= dE {
		goto bc
	}
	B = 374761393
n:
	dY = (int32(uint32(B)>>15) ^ B) * -2048144777
	dZ = (int32(uint32(dY)>>13) ^ dY) * -1028477379
	Z = int32(uint32(dZ)>>16) ^ dZ
	if v == 72 {
		goto bd
	}
	d = A
	j = t
	c = Z
	z = D
	s = 0
	goto h
az:
	Fn2501(m, 42, 6296)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a7
	if du&-129 == 67 {
		hL = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hL
		hM = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hM
		goto F
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hO
	Fn982(m, b+1680, b+1264)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	goto F
be:
	dA = 0
	dB = 1
	if v == 72 {
		f = cs
		h = at
		i = dA
		r = bp
		w = dB
		goto l
	}
	d = cs
	j = at
	c = dA
	z = bp
	s = dB
	goto h
aF:
	dy = l2 + 8
	gL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dz = base.I32_wrap_i64(bf)
	if dz != 5 {
		A = gL
		t = bf
		W = bn
		D = dy
		bq = dz
		goto O
	}
	d = gL
	j = bf
	c = 0
	z = dy
	s = 1
	goto h
aB:
	bp = l2 + 8
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dx = base.I32_wrap_i64(at)
	if dx == 5 {
		goto be
	}
	k5 = *(*int32)(unsafe.Add(a, _consts[0]))
	A = cs
	t = at
	W = k5
	D = bp
	bq = dx
	goto O
aC:
	if base.I32_wrap_i64(be) != 195 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = gK
	k2 = *(*int32)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(gK))))
	if k2 != 6 {
		goto u
	}
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cK
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hV
	cL = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cK
	k3 = Fn2594(m, b+1200, b+1184)
	a = m.M
	if k3 == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(dw)
	goto r
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(dv)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(bo)
	cI = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cI
	cJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cJ
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hT
	Fn1086(m, b+1584, b+1232, b+1216)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	goto r
u:
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cM
	goto r
a9:
	E = br
	goto ba
bb:
	bx = E + ax
	if ax < 4 {
		aA = E
		by = 374761393
		goto bf
	}
	az = E
	dU = 374761393
bg:
	dV = az + 4
	k7 = *(*int32)(unsafe.Add(a, uint32(W+4+az)))
	dW = base.I32_rotl(k7*-1028477379+dU, int32(17)) * 668265263
	if az+8 <= bx {
		az = dV
		dU = dW
		goto bg
	}
	aA = dV
	by = dW
bf:
	if bx == aA {
		B = by
		goto n
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(W+aA)+4))
	dX = -1
	B = base.I32_rotl(k8&int32(int64(dX<<(uint((bx-aA)<<3)%32))^int64(dX))*-1028477379+by, int32(17)) * 668265263
	goto n
bc:
	dF = dE + E
	dG = 0
	bs = dG
	X = E + 2
	dH = dG
	bt = 374761393
bh:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(W+X+2))))
	dJ = int32(int64(dI&255<<(uint(bs)%32)) | int64(dH))
	dK = bs + 8
	if dK != 32 {
		ay = dK
		bu = dJ
		Y = bt
		goto bi
	}
	dL = 0
	ay = dL
	bu = dL
	Y = base.I32_rotl(dJ*-1028477379+bt, int32(17)) * 668265263
bi:
	dM = int32(uint32(dI) >> 8)
	if dM == 0 {
		bv = ay
		bw = bu
		goto bj
	}
	dN = int32(int64(dM<<(uint(ay)%32)) | int64(bu))
	dO = ay + 8
	if dO == 32 {
		goto bk
	}
	bv = dO
	bw = dN
bj:
	if dF <= X {
		goto bl
	}
	dR = bv
	dS = bw
	dT = Y
bm:
	bs = dR
	X = X + 2
	dH = dS
	bt = dT
	goto bh
bl:
	if bv == 0 {
		B = Y
		goto n
	}
	B = base.I32_rotl(bw*-1028477379+Y, int32(17)) * 668265263
	goto n
bk:
	dP = base.I32_rotl(dN*-1028477379+Y, int32(17)) * 668265263
	dQ = 0
	if X < dF {
		dR = dQ
		dS = dQ
		dT = dP
		goto bm
	}
	B = dP
	goto n
bd:
	aB = 0
	if bq != 195 {
		f = A
		h = t
		i = Z
		r = D
		w = aB
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = t
	if base.I32_wrap_i64(t) != 195 {
		f = A
		h = t
		i = Z
		r = D
		w = aB
		goto l
	}
	if ax != 6 {
		f = A
		h = t
		i = Z
		r = D
		w = aB
		goto l
	}
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cN
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hZ
	cO = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cN
	k9 = Fn2594(m, b+1168, b+1152)
	a = m.M
	if k9 == 0 {
		f = A
		h = t
		i = Z
		r = D
		w = aB
		goto l
	}
	n3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(n3))
	cP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cP
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cQ
	cR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cP
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h1
	Fn1084(m, b+1696, b+1136, b+1120, b+1104)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h4
	goto b
a2:
	if w == 0 {
		goto bn
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if eq != 0 {
		goto bo
	}
	o = 0
	goto f
m:
	if G != 0 {
		goto bp
	}
	o = 0
	goto f
a3:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if d6&8 != 0 {
		goto bq
	}
	if bz < 1 {
		goto p
	}
	ab = aa
br:
	bA = n + ab
	lf = *(*int32)(unsafe.Add(a, uint32(bA)))
	if lf != i {
		goto bs
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	if d7 == base.I32_trunc_sat_f64_u(f) {
		G = ab
		goto m
	}
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(bA+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(d7)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cS
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h8
	lg = Fn2594(m, b+992, b+976)
	a = m.M
	if lg != 0 {
		G = ab
		goto m
	}
bs:
	d8 = ab + 20
	if d8 < d0 {
		ab = d8
		goto br
	}
	goto p
a4:
	d3 = d1
	goto a5
bq:
	if d6&32 == 0 {
		goto bt
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ia
	d9 = b + 1696
	lh = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	n4 = *(*float64)(unsafe.Add(a, uint32(b+1040)))
	aE = ea + base.I32_trunc_sat_f64_u(n4)
	li = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bB = ea + li
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+19)))
	aF = bC & 31
	eb = *(*int32)(unsafe.Add(a, uint32(aE)))
	ec = int32(1) << (uint(bC) % 32)
	if ec < 16 {
		aG = lh
		goto P
	}
	if 15 < uint32(aF) {
		goto bu
	}
	aq = base.F64_convert_i32_u(int32(5) << (uint(aF) % 32))
bv:
	if base.F64_gt(aq, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(aq, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	aG = base.I32_trunc_sat_f64_s(aq)
P:
	bD = int32(int64(bB) + int64(int32(20)<<(uint(bC)%32)))
	if aG == 0 {
		goto bw
	}
	base.MemoryFill(m, bD, int32(0), aG)
bw:
	if eb < 1 {
		goto bx
	}
	aH = 0
by:
	lk = *(*int32)(unsafe.Add(a, uint32(bB+aH*20)))
	ed = lk
bz:
	ac = ed & int32(int64(int32(2)<<(uint(aF)%32))+int64(int32(-1)))
	if ec < 32769 {
		goto bA
	}
	ee = 2
	ef = bD + int32(uint32(ac)>>(uint(ee)%32))*20 + ac<<(uint(ee)%32)&12
	ll = *(*int32)(unsafe.Add(a, uint32(ef)))
	if ll != 0 {
		goto R
	}
	eg = aH + 1
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	bE = eg
bB:
	if bE != eb {
		aH = bE
		goto by
	}
bx:
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(d9))) = cT
	*(*int64)(unsafe.Add(a, uint32(d9)+8)) = cT
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	lo = ln & 223
	*(*uint8)(unsafe.Add(a, uint32(aE)+4)) = uint8(lo)
bt:
	ej = n + aa
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+19)))
	ek = int32(int64(ej) + int64(int32(20)<<(uint(bF)%32)))
	el = i
bC:
	ad = el & int32(int64(int32(2)<<(uint(bF)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bF)%32) < 32769 {
		goto bD
	}
	em = 2
	lp = *(*int32)(unsafe.Add(a, uint32(ek+int32(uint32(ad)>>(uint(em)%32))*20+ad<<(uint(em)%32)&12)))
	bG = lp
bE:
	if bG == 0 {
		goto p
	}
	bH = aa + -20 + bG*20
	bI = n + bH
	lr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if lr != i {
		goto bF
	}
	en = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if en == base.I32_trunc_sat_f64_u(f) {
		G = bH
		goto m
	}
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(bI)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(en)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cU
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ic
	ls = Fn2594(m, b+1024, b+1008)
	a = m.M
	if ls != 0 {
		G = bH
		goto m
	}
bF:
	el = ad + 1
	goto bC
Q:
	lj = Fn2490(m, aq)
	a = m.M
	aG = lj
	goto P
bu:
	aq = base.F64_convert_i32_s(int32(10) << (uint(aF) % 32))
	goto bv
bG:
	ei = aH + 1
	*(*uint16)(unsafe.Add(a, uint32(eh))) = uint16(ei)
	bE = ei
	goto bB
R:
	ed = ac + 1
	goto bz
bA:
	eh = bD + ac>>3*20 + ac<<1&14
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	if lm == 0 {
		goto bG
	}
	goto R
bD:
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(ek+ad>>3*20+ad<<1&14))))
	bG = lq
	goto bE
bp:
	lt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	P = base.F64_add(base.F64_div(base.F64_convert_i32_s(G-lt), float64(20)), float64(1))
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto bH
	}
	if base.F64_lt(P, float64(2.147483648e+09)) != 0 {
		o = base.I32_trunc_sat_f64_s(P)
		goto f
	}
bH:
	if base.F64_lt(P, float64(0)) != 0 {
		goto bI
	}
	eo = 2147483647
bJ:
	if base.F64_ne(P, P) != 0 {
		goto bK
	}
	ep = eo
bL:
	o = ep
	goto f
bI:
	eo = -2147483648
	goto bJ
bK:
	ep = 0
	goto bL
bn:
	if aC != 1 {
		goto bM
	}
	o = 0
	goto f
bo:
	lu = *(*int32)(unsafe.Add(a, _consts[42]))
	lv = *(*int32)(unsafe.Add(a, uint32(n+lu+aC*24)+8))
	aI = lv + n + 17
	er = eq
bN:
	lw = *(*int32)(unsafe.Add(a, uint32(aI+-5)))
	if lw != base.I32_trunc_sat_f64_u(f) {
		goto bO
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if lx&255 == 5 {
		goto bP
	}
bO:
	es = er + -1
	if es != 0 {
		aI = aI + 12
		er = es
		goto bN
	}
	o = 0
	goto f
bP:
	d = f
	j = h
	c = i
	z = r
	s = 1
	goto h
bM:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[42]))
	ev = aC * 24
	ew = eu + ev
	ex = n + ew
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(ex)+6)))
	if 11 < uint32(aJ) {
		goto bQ
	}
	if aJ == 0 {
		o = et
		goto f
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	bJ = n + ly + 8
	bK = 0
bR:
	lz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if lz == i {
		goto bS
	}
	ey = bK + 1
	if aJ != ey {
		bJ = bJ + 12
		bK = ey
		goto bR
	}
	o = 0
	goto f
S:
	lB = *(*int32)(unsafe.Add(a, uint32(n+eB+ev)+8))
	eC = n + lB + eA*12
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if eD != base.I32_trunc_sat_f64_u(f) {
		goto bT
	}
	d = f
	j = h
	c = i
	z = r
	s = 0
	goto h
bS:
	eA = bK + 1
	eB = eu
	goto S
bQ:
	ez = Fn1585(m, ew, aJ, i)
	a = m.M
	if ez == 0 {
		o = et
		goto f
	}
	lA = *(*int32)(unsafe.Add(a, _consts[42]))
	eA = ez
	eB = lA
	goto S
bT:
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(eC+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eD)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cV
	id = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ie
	eE = 0
	lC = Fn2594(m, b+1072, b+1056)
	a = m.M
	if lC == eE {
		o = eE
		goto f
	}
	d = f
	j = h
	c = i
	z = r
	s = 0
	goto h
t:
	bM = x + aK
	lK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(lK) <= uint32(p) {
		goto T
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if uint32(lL) <= uint32(p) {
		goto T
	}
	lM = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ip = *(*int64)(unsafe.Add(a, uint32(x+lM+p<<3)))
	if ip != 0 {
		goto bU
	}
T:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ir
	Fn1252(m, b+1696, b+896)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(n7, float64(0)) == 0 {
		is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = is
		it = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = it
		goto b
	}
bU:
	eF = 2147483647
	if uint32(aK) < uint32(eF) {
		goto bV
	}
	k = eF
bW:
	eG = p + 1
	eH = Fn2577(m, k, eG)
	a = m.M
	eI = 2147483647
	if uint32(eH) < uint32(eI) {
		goto bX
	}
	eJ = eI
bY:
	eK = x + k
	lO = *(*int32)(unsafe.Add(a, uint32(eK)))
	if p < lO {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = eG
bZ:
	eL = eJ + p<<3
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eM = base.I32_wrap_i64(cY)
	if eM != 1 {
		goto v
	}
	if cY == 1 {
		eN = l3
		goto b0
	}
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iv
	Fn1001(m, b+1696, b+880)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	eN = b + 1696
b0:
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cZ
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bg
	n8 = *(*float64)(unsafe.Add(a, uint32(eN)))
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bg
	ae = b + 864
	H = b + 848
	lQ = m.G0
	y = lQ - 32
	m.G0 = y
	c0 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if c0 != bg {
		goto b1
	}
	iy = *(*int64)(unsafe.Add(a, uint32(H)+8))
	n9 = *(*float64)(unsafe.Add(a, uint32(ae)))
	oa = *(*float64)(unsafe.Add(a, uint32(H)))
	aL = base.B2i32(iy == 1) & base.F64_eq(n9, oa)
w:
	m.G0 = y + 32
	if base.F64_ne(base.F64_div(float64(1), n8), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	if aL == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(x+eL))) = -2243003720663040
U:
	iI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iJ
	goto b
bV:
	k = aK
	goto bW
bX:
	eJ = eH
	goto bY
v:
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iE
	iF = Fn2480(m, b+832)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x+eL))) = iF
	if uint32(eM) < 3 {
		goto U
	}
	lT = 72
	if k == 0 {
		goto i
	}
	lU = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if eQ == lU {
		goto i
	}
	if uint32(k) < uint32(eQ) {
		goto b2
	}
	lV = *(*int32)(unsafe.Add(a, _consts[7]))
	eR = int32(uint32(k) >> 5)
	eS = lV + eR&134217472 + eR&224
	iG = *(*int64)(unsafe.Add(a, uint32(eS)))
	iH = *(*int64)(unsafe.Add(a, uint32(eS)+16))
	if iG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(iH^-1) == 0 {
		goto b3
	}
b2:
	lW = *(*int32)(unsafe.Add(a, _consts[8]))
	lX = 1
	*(*uint8)(unsafe.Add(a, uint32(lW+int32(uint32(k)>>9)))) = uint8(lX)
b3:
	lY = *(*int32)(unsafe.Add(a, _consts[5]))
	eT = lY + int32(uint32(k)>>4)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if eU == 72 {
		goto i
	}
	if eU == 246 {
		goto i
	}
	lZ = *(*int32)(unsafe.Add(a, _consts[43]))
	bN = int32(uint32(k) >> 13)
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(lZ+bN))))
	switch l4 + -1 {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
i:
	goto U
b1:
	eO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eP = base.I32_wrap_i64(c0)
	if eP&-129 != 67 {
		goto b6
	}
	if eO&-129 == 67 {
		iz = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = iz
		iA = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = iA
		iB = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(y))) = iB
		iC = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = iC
		lR = Fn2594(m, y+16, y)
		a = m.M
		aL = lR
		goto w
	}
b6:
	if eP != eO {
		aL = 0
		goto w
	}
	ob = *(*float64)(unsafe.Add(a, uint32(ae)))
	oc = *(*float64)(unsafe.Add(a, uint32(H)))
	aL = base.B2i32(base.I32_trunc_sat_f64_u(ob) == base.I32_trunc_sat_f64_u(oc))
	goto w
V:
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(lT)
	goto i
b5:
	if k&8191 != 0 {
		goto i
	}
	goto V
b4:
	l5 = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[44]))
	bO = l6 + bN*12
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+2)))
	if l7&8 == l5 {
		eV = bN
		goto b7
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	eV = l8
b7:
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	ma = base.I32_rem_u_s(k-eV<<13, l9)
	if ma == 0 {
		goto V
	}
	goto i
W:
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kD
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	oq = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	q = base.I32_trunc_sat_f64_u(oq)
	gz = cl + q
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gS = *(*float64)(unsafe.Add(a, uint32(l3)))
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(gz)+6)))
	if nH != 0 {
		goto b8
	}
	gB = cl + gA + ap*20
	*(*uint8)(unsafe.Add(a, uint32(gB)+17)) = uint8(bm)
	*(*float64)(unsafe.Add(a, uint32(gB)+8)) = gS
b9:
	if uint32(base.I32_wrap_i64(bm)) < 3 {
		goto g
	}
	nI = 7
	if q == 0 {
		goto g
	}
	nJ = 0
	gE = *(*int32)(unsafe.Add(a, _consts[6]))
	if gE == nJ {
		goto g
	}
	if uint32(q) < uint32(gE) {
		goto ca
	}
	nK = *(*int32)(unsafe.Add(a, _consts[7]))
	gF = int32(uint32(q) >> 5)
	gG = nK + gF&134217472 + gF&224
	kE = *(*int64)(unsafe.Add(a, uint32(gG)))
	kF = *(*int64)(unsafe.Add(a, uint32(gG)+16))
	if kE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(kF^-1) == 0 {
		goto cb
	}
ca:
	nL = *(*int32)(unsafe.Add(a, _consts[8]))
	nM = 1
	*(*uint8)(unsafe.Add(a, uint32(nL+int32(uint32(q)>>9)))) = uint8(nM)
cb:
	nN = *(*int32)(unsafe.Add(a, _consts[5]))
	gH = nN + int32(uint32(q)>>4)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if gI == 7 {
		goto g
	}
	if gI == 246 {
		goto g
	}
	nO = *(*int32)(unsafe.Add(a, _consts[43]))
	cm = int32(uint32(q) >> 13)
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(nO+cm))))
	switch nP + -1 {
	case 0:
		goto cc
	case 1:
		goto cd
	default:
	}
g:
	kG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kH
	goto b
j:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kp
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dk
	gy = base.I32_wrap_i64(dk)
	if gy == 7 {
		goto X
	}
	if gy != 33 {
		goto ce
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kr
	Fn1245(m, b+1696, b+176)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(dl+-1) {
		goto cf
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	gR = float64(0)
	a8 = base.F64_convert_i32_u(base.F64_gt(gQ, gR) | base.F64_lt(gQ, gR) ^ 1)
x:
	if base.F64_eq(a8, float64(0)) != 0 {
		goto Y
	}
	kw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kx
	goto b
q:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jl
	mP = *(*int32)(unsafe.Add(a, _consts[42]))
	oi = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fD = g + base.I32_trunc_sat_f64_u(oi)
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(fD)+6)))
	if b3 != 0 {
		goto cg
	}
	fE = fD + 12
ch:
	mQ = *(*int32)(unsafe.Add(a, uint32(fE)))
	aj = aV + -1
	if b3 != 0 {
		goto ci
	}
	fF = 20
cj:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(g+mQ+aj*fF+16))))
	if fG&1 == 0 {
		goto ck
	}
	oj = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fH = g + base.I32_trunc_sat_f64_u(oj)
	mR = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(fH)+6)))
	if mS != 0 {
		goto cl
	}
	fI = aj*20 + 8
cm:
	fJ = *(*int32)(unsafe.Add(a, uint32(g+fI+mR)+4))
	if fJ != 0 {
		goto cn
	}
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jn
	goto b
co:
	aV = bZ + 1
	goto q
Z:
	if b2 != 0 {
		aV = b2
		goto q
	}
	goto d
aa:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto cp
	}
	fv = 2147483647
cq:
	if base.F64_ne(Q, Q) != 0 {
		goto cr
	}
	fw = fv
cs:
	b2 = fw
	goto Z
aP:
	if s == 0 {
		goto ct
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if fk == 0 {
		goto d
	}
	mt = 0
	mu = *(*int32)(unsafe.Add(a, _consts[42]))
	mv = *(*int32)(unsafe.Add(a, uint32(g+mu+aM*24)+8))
	aS = mv + g + 17
	bZ = mt
cu:
	mw = *(*int32)(unsafe.Add(a, uint32(aS+-5)))
	if mw != base.I32_trunc_sat_f64_u(d) {
		goto cv
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if mx&255 == 5 {
		goto co
	}
cv:
	fl = bZ + 1
	if fk != fl {
		aS = aS + 12
		bZ = fl
		goto cu
	}
	goto d
k:
	if J == 0 {
		goto d
	}
	ms = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Q = base.F64_add(base.F64_div(base.F64_convert_i32_s(J-ms), float64(20)), float64(1))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	b2 = base.I32_trunc_sat_f64_s(Q)
	goto Z
aQ:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if e2&8 != 0 {
		goto cw
	}
	if bP < 1 {
		goto d
	}
	ag = af
cx:
	bQ = g + ag
	me = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if me != c {
		goto cy
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	if e3 == base.I32_trunc_sat_f64_u(d) {
		J = ag
		goto k
	}
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(e3)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c1
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iL
	mf = Fn2594(m, b+736, b+720)
	a = m.M
	if mf != 0 {
		J = ag
		goto k
	}
cy:
	e4 = ag + 20
	if e4 < eW {
		ag = e4
		goto cx
	}
	goto d
aR:
	eZ = eX
	goto aS
cw:
	if e2&32 == 0 {
		goto cz
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iN
	e5 = b + 1696
	mg = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	od = *(*float64)(unsafe.Add(a, uint32(b+784)))
	aO = e6 + base.I32_trunc_sat_f64_u(od)
	mh = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bR = e6 + mh
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+19)))
	aP = bS & 31
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	e8 = int32(1) << (uint(bS) % 32)
	if e8 < 16 {
		aQ = mg
		goto ab
	}
	if 15 < uint32(aP) {
		goto cA
	}
	ar = base.F64_convert_i32_u(int32(5) << (uint(aP) % 32))
cB:
	if base.F64_gt(ar, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	aQ = base.I32_trunc_sat_f64_s(ar)
ab:
	bT = int32(int64(bR) + int64(int32(20)<<(uint(bS)%32)))
	if aQ == 0 {
		goto cC
	}
	base.MemoryFill(m, bT, int32(0), aQ)
cC:
	if e7 < 1 {
		goto cD
	}
	aR = 0
cE:
	mj = *(*int32)(unsafe.Add(a, uint32(bR+aR*20)))
	e9 = mj
cF:
	ah = e9 & int32(int64(int32(2)<<(uint(aP)%32))+int64(int32(-1)))
	if e8 < 32769 {
		goto cG
	}
	fa = 2
	fb = bT + int32(uint32(ah)>>(uint(fa)%32))*20 + ah<<(uint(fa)%32)&12
	mk = *(*int32)(unsafe.Add(a, uint32(fb)))
	if mk != 0 {
		goto ad
	}
	fc = aR + 1
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	bU = fc
cH:
	if bU != e7 {
		aR = bU
		goto cE
	}
cD:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(e5))) = c2
	*(*int64)(unsafe.Add(a, uint32(e5)+8)) = c2
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	mn = mm & 223
	*(*uint8)(unsafe.Add(a, uint32(aO)+4)) = uint8(mn)
cz:
	ff = g + af
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+19)))
	fg = int32(int64(ff) + int64(int32(20)<<(uint(bV)%32)))
	fh = c
cI:
	ai = fh & int32(int64(int32(2)<<(uint(bV)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bV)%32) < 32769 {
		goto cJ
	}
	fi = 2
	mo = *(*int32)(unsafe.Add(a, uint32(fg+int32(uint32(ai)>>(uint(fi)%32))*20+ai<<(uint(fi)%32)&12)))
	bW = mo
cK:
	if bW == 0 {
		goto d
	}
	bX = af + -20 + bW*20
	bY = g + bX
	mq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if mq != c {
		goto cL
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if fj == base.I32_trunc_sat_f64_u(d) {
		J = bX
		goto k
	}
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fj)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c3
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iP
	mr = Fn2594(m, b+768, b+752)
	a = m.M
	if mr != 0 {
		J = bX
		goto k
	}
cL:
	fh = ai + 1
	goto cI
ac:
	mi = Fn2490(m, ar)
	a = m.M
	aQ = mi
	goto ab
cA:
	ar = base.F64_convert_i32_s(int32(10) << (uint(aP) % 32))
	goto cB
cM:
	fe = aR + 1
	*(*uint16)(unsafe.Add(a, uint32(fd))) = uint16(fe)
	bU = fe
	goto cH
ad:
	e9 = ah + 1
	goto cF
cG:
	fd = bT + ah>>3*20 + ah<<1&14
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	if ml == 0 {
		goto cM
	}
	goto ad
cJ:
	mp = int32(*(*uint16)(unsafe.Add(a, uint32(fg+ai>>3*20+ai<<1&14))))
	bW = mp
	goto cK
ct:
	if aM == 1 {
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, _consts[42]))
	fn = aM * 24
	fo = fm + fn
	fp = g + fo
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(fp)+6)))
	if 11 < uint32(aT) {
		goto cN
	}
	if aT == 0 {
		goto d
	}
	my = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	b0 = g + my + 8
	b1 = 0
cO:
	mz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if mz == c {
		goto cP
	}
	fq = b1 + 1
	if aT != fq {
		b0 = b0 + 12
		b1 = fq
		goto cO
	}
	goto d
ae:
	mB = *(*int32)(unsafe.Add(a, uint32(g+fs+fn)+8))
	ft = g + mB + aU*12
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if fu == base.I32_trunc_sat_f64_u(d) {
		aV = aU
		goto q
	}
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(ft+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fu)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c4
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iR
	mC = Fn2594(m, b+816, b+800)
	a = m.M
	if mC == 0 {
		goto d
	}
	aV = aU
	goto q
cP:
	aU = b1 + 1
	fs = fm
	goto ae
cN:
	fr = Fn1585(m, fo, aT, c)
	a = m.M
	if fr == 0 {
		goto d
	}
	mA = *(*int32)(unsafe.Add(a, _consts[42]))
	aU = fr
	fs = mA
	goto ae
cp:
	fv = -2147483648
	goto cq
cr:
	fw = 0
	goto cs
aV:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c7
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i0
	fz = base.I32_wrap_i64(c7)
	if fz == 7 {
		goto af
	}
	if fz != 33 {
		goto cQ
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i2
	Fn1131(m, b+1680, b+656)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	of = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bh = i3
	gM = of
cR:
	if base.I32_wrap_i64(bh) == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gM
cS:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i8
	goto aX
J:
	mG = *(*int32)(unsafe.Add(a, _consts[0]))
	oe = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fy = mG + base.I32_trunc_sat_f64_u(oe)
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(fy)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iX
	mH = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(mH)
	goto K
aW:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iW
	Fn1129(m, b+1696, b+608)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if mF == 7 {
		goto J
	}
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c6
	goto K
ag:
	Fn1412(m, b+1696, v)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	goto cS
af:
	mL = *(*int32)(unsafe.Add(a, _consts[0]))
	og = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fA = mL + base.I32_trunc_sat_f64_u(og)
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(fA)+5)))
	mM = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	bh = i6
	gM = base.F64_convert_i32_s(mM)
	goto cR
cQ:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i5
	Fn1129(m, b+1696, b+640)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if mK != 7 {
		goto ag
	}
	goto af
aY:
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c8
	c9 = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c9
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c8
	fB = Fn2594(m, b+592, b+576)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if base.I32_wrap_i64(au) != 7 {
		goto cT
	}
	oh = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(oh) == 0 {
		V = au
		goto L
	}
	if fB == 0 {
		V = au
		goto L
	}
cU:
	fC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fC < 6 {
		goto ah
	}
	if fC&-129 == 67 {
		goto ah
	}
	je = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jh
	Fn1133(m, b+1696, b+560, b+544)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
ah:
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jj
	goto b
cT:
	if fB == 0 {
		bi = au
		goto aZ
	}
	goto cU
ck:
	if fG&8 != 0 {
		ap = aj
		goto W
	}
	jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jw
	goto b
cg:
	fE = g + mP + b3*24 + 8
	goto ch
ci:
	fF = 12
	goto cj
cl:
	fI = aj<<3 + aj&-8 + 8
	goto cm
cn:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(fJ)
	da = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = da
	jo = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = js
	Fn1682(m, b+1696, b+704, b+688, b+672)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ju
	goto b
M:
	K = base.I32_trunc_sat_f64_u(d)
	fL = 2147483647
	if uint32(K) < uint32(fL) {
		goto cV
	}
	fM = fL
cW:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = db
	ct = gO
cX:
	b4 = base.I32_trunc_sat_f64_u(ct)
	if b4 == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(z)))
	L = e + b4
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if aW != 0 {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dc
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = ct
	mW = *(*int32)(unsafe.Add(a, uint32(L)))
	b5 = mW * 20
	ak = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fN = b5 + ak
	if base.I32_wrap_i64(u) != 5 {
		goto cZ
	}
	if b5 < 1 {
		goto c
	}
	aX = ak
c0:
	fO = e + aX
	mX = *(*int32)(unsafe.Add(a, uint32(fO+4)))
	if mX != fM {
		goto c1
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(fO+18))))
	if mY&255 == 5 {
		N = aX
		goto o
	}
c1:
	fP = aX + 20
	if fP < fN {
		aX = fP
		goto c0
	}
c:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dh
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jS
	gl = base.I32_wrap_i64(dh)
	if gl == 7 {
		goto ai
	}
	if gl != 33 {
		goto c2
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jU
	Fn1131(m, b+1680, b+288)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
aj:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jY
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bj
	gn = base.I32_wrap_i64(bj)
	if gn == 7 {
		bl = bj
		goto ak
	}
	if gn != 33 {
		goto c3
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j6
	Fn1132(m, b+1696, b+256, b+240, b+224, b+208)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j8
	goto b
a1:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jI
	Fn1129(m, b+1600, b+464)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	ok = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	db = jJ
	gO = ok
	goto M
cV:
	fM = K
	goto cW
al:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kd
	nu = *(*int32)(unsafe.Add(a, _consts[42]))
	on = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gr = e + base.I32_trunc_sat_f64_u(on)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(gr)+6)))
	if ck != 0 {
		goto c4
	}
	gs = gr + 12
c5:
	nv = *(*int32)(unsafe.Add(a, uint32(gs)))
	if ck != 0 {
		goto c6
	}
	gt = 20
c7:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(e+nv+ao*gt+16))))
	if gu&1 == 0 {
		goto c8
	}
	oo = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gv = e + base.I32_trunc_sat_f64_u(oo)
	nw = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(gv)+6)))
	if nx != 0 {
		goto c9
	}
	gw = ao*20 + 8
da:
	gx = *(*int32)(unsafe.Add(a, uint32(e+gw+nw)+4))
	if gx != 0 {
		goto db
	}
	ke = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kf
	goto b
y:
	ao = cj + -1
	goto al
am:
	if ci != 0 {
		cj = ci
		goto y
	}
	goto c
an:
	if base.F64_lt(R, float64(0)) != 0 {
		goto dc
	}
	gj = 2147483647
dd:
	if base.F64_ne(R, R) != 0 {
		goto de
	}
	gk = gj
df:
	ci = gk
	goto am
cY:
	if base.I32_wrap_i64(u) != 5 {
		goto dg
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if f8 == 0 {
		goto c
	}
	ne = 0
	nf = *(*int32)(unsafe.Add(a, _consts[42]))
	ng = *(*int32)(unsafe.Add(a, uint32(e+nf+aW*24)+8))
	a2 = e + 17 + ng
	cf = ne
dh:
	nh = *(*int32)(unsafe.Add(a, uint32(a2+-5)))
	if nh != K {
		goto di
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ni&255 == 5 {
		ao = cf
		goto al
	}
di:
	f9 = cf + 1
	if f8 != f9 {
		a2 = a2 + 12
		cf = f9
		goto dh
	}
	goto c
o:
	if N == 0 {
		goto c
	}
	nd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	R = base.F64_add(base.F64_div(base.F64_convert_i32_s(N-nd), float64(20)), float64(1))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto an
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto an
	}
	ci = base.I32_trunc_sat_f64_s(R)
	goto am
cZ:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if fQ&8 != 0 {
		goto dj
	}
	if b5 < 1 {
		goto c
	}
	al = ak
dk:
	b6 = e + al
	mZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if mZ != c {
		goto dl
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if fR == K {
		N = al
		goto o
	}
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(b6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fR)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dd
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jL
	m0 = Fn2594(m, b+368, b+352)
	a = m.M
	if m0 != 0 {
		N = al
		goto o
	}
dl:
	fS = al + 20
	if fS < fN {
		al = fS
		goto dk
	}
	goto c
dj:
	if fQ&32 == 0 {
		goto dm
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jN
	fT = b + 1696
	m1 = 0
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	ol = *(*float64)(unsafe.Add(a, uint32(b+416)))
	aY = fU + base.I32_trunc_sat_f64_u(ol)
	m2 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	b7 = fU + m2
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+19)))
	aZ = b8 & 31
	fV = *(*int32)(unsafe.Add(a, uint32(aY)))
	fW = int32(1) << (uint(b8) % 32)
	if fW < 16 {
		a0 = m1
		goto ao
	}
	if 15 < uint32(aZ) {
		goto dn
	}
	as = base.F64_convert_i32_u(int32(5) << (uint(aZ) % 32))
do:
	if base.F64_gt(as, float64(-2.147483649e+09)) == 0 {
		goto ap
	}
	if base.F64_lt(as, float64(2.147483648e+09)) == 0 {
		goto ap
	}
	a0 = base.I32_trunc_sat_f64_s(as)
ao:
	b9 = int32(int64(b7) + int64(int32(20)<<(uint(b8)%32)))
	if a0 == 0 {
		goto dp
	}
	base.MemoryFill(m, b9, int32(0), a0)
dp:
	if fV < 1 {
		goto dq
	}
	a1 = 0
dr:
	m4 = *(*int32)(unsafe.Add(a, uint32(b7+a1*20)))
	fX = m4
ds:
	am = fX & int32(int64(int32(2)<<(uint(aZ)%32))+int64(int32(-1)))
	if fW < 32769 {
		goto dt
	}
	fY = 2
	fZ = b9 + int32(uint32(am)>>(uint(fY)%32))*20 + am<<(uint(fY)%32)&12
	m5 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if m5 != 0 {
		goto aq
	}
	f0 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0
	ca = f0
du:
	if ca != fV {
		a1 = ca
		goto dr
	}
dq:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(fT))) = de
	*(*int64)(unsafe.Add(a, uint32(fT)+8)) = de
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	m8 = m7 & 223
	*(*uint8)(unsafe.Add(a, uint32(aY)+4)) = uint8(m8)
dm:
	f3 = e + ak
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+19)))
	f4 = int32(int64(f3) + int64(int32(20)<<(uint(cb)%32)))
	f5 = c
dv:
	an = f5 & int32(int64(int32(2)<<(uint(cb)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cb)%32) < 32769 {
		goto dw
	}
	f6 = 2
	m9 = *(*int32)(unsafe.Add(a, uint32(f4+int32(uint32(an)>>(uint(f6)%32))*20+an<<(uint(f6)%32)&12)))
	cc = m9
dx:
	if cc == 0 {
		goto c
	}
	cd = ak + -20 + cc*20
	ce = e + cd
	nb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if nb != c {
		goto dy
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if f7 == K {
		N = cd
		goto o
	}
	df = int64(*(*uint8)(unsafe.Add(a, uint32(ce)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(f7)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = df
	jO = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jP
	nc = Fn2594(m, b+400, b+384)
	a = m.M
	if nc != 0 {
		N = cd
		goto o
	}
dy:
	f5 = an + 1
	goto dv
ap:
	m3 = Fn2490(m, as)
	a = m.M
	a0 = m3
	goto ao
dn:
	as = base.F64_convert_i32_s(int32(10) << (uint(aZ) % 32))
	goto do
dz:
	f2 = a1 + 1
	*(*uint16)(unsafe.Add(a, uint32(f1))) = uint16(f2)
	ca = f2
	goto du
aq:
	fX = am + 1
	goto ds
dt:
	f1 = b9 + am>>3*20 + am<<1&14
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(f1))))
	if m6 == 0 {
		goto dz
	}
	goto aq
dw:
	na = int32(*(*uint16)(unsafe.Add(a, uint32(f4+an>>3*20+an<<1&14))))
	cc = na
	goto dx
dg:
	if aW == 1 {
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, _consts[42]))
	gb = aW * 24
	gc = ga + gb
	gd = e + gc
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(gd)+6)))
	if 11 < uint32(a3) {
		goto dA
	}
	if a3 == 0 {
		goto c
	}
	nj = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	cg = e + nj + 8
	ch = 0
dB:
	nk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if nk == c {
		goto dC
	}
	ge = ch + 1
	if a3 != ge {
		cg = cg + 12
		ch = ge
		goto dB
	}
	goto c
ar:
	nm = *(*int32)(unsafe.Add(a, uint32(e+gg+gb)+8))
	gh = e + nm + a4*12
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	if gi == K {
		cj = a4
		goto y
	}
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(gh+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(gi)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dg
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jR
	nn = Fn2594(m, b+448, b+432)
	a = m.M
	if nn == 0 {
		goto c
	}
	cj = a4
	goto y
dC:
	a4 = ch + 1
	gg = ga
	goto ar
dA:
	gf = Fn1585(m, gc, a3, c)
	a = m.M
	if gf == 0 {
		goto c
	}
	nl = *(*int32)(unsafe.Add(a, _consts[42]))
	a4 = gf
	gg = nl
	goto ar
dc:
	gj = -2147483648
	goto dd
de:
	gk = 0
	goto df
ai:
	om = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	gm = e + base.I32_trunc_sat_f64_u(om)
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(gm)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jX
	nr = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(nr)
	goto aj
c2:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jW
	Fn1129(m, b+1696, b+272)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	nq = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if nq == 7 {
		goto ai
	}
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = di
	goto aj
ak:
	gP = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	gp = base.I32_trunc_sat_f64_u(gP)
	if gp == b4 {
		goto j
	}
	gq = 0
	if base.B2i32(bl == 7)&base.B2i32(gp == gq) == gq {
		dc = bl
		ct = gP
		goto cX
	}
	goto j
c3:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ka
	Fn1129(m, b+1696, b+192)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bk
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kb
	if bk == 0 {
		goto j
	}
	bl = bk
	goto ak
c8:
	if gu&8 != 0 {
		goto j
	}
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ko
	goto b
c4:
	gs = e + nu + ck*24 + 8
	goto c5
c6:
	gt = 12
	goto c7
c9:
	gw = ao<<3 + ao&-8 + 8
	goto da
db:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(gx)
	dj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dj
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kk
	Fn1682(m, b+1696, b+336, b+320, b+304)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = km
	goto b
Y:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kB
	nF = Fn1514(m, b+128, b+112, c, 14)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	ap = nF
	goto W
X:
	nD = *(*int32)(unsafe.Add(a, _consts[0]))
	op = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(nD+base.I32_trunc_sat_f64_u(op))+4)))
	a8 = base.F64_convert_i32_u(nE & 1)
	goto x
ce:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kv
	Fn1129(m, b+1680, b+144)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if nC != 7 {
		goto Y
	}
	goto X
cf:
	if base.B2i32(dl == 0) != 0 {
		a8 = base.F64_convert_i32_u(int32(1))
		goto x
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kt
	nA = Fn2487(m, b+160)
	a = m.M
	a8 = base.F64_convert_i32_u(base.B2i32(nA == 0))
	goto x
b8:
	gC = cl + gA
	gD = ap << 3
	*(*float64)(unsafe.Add(a, uint32(gC+gD+ap&-8+8))) = gS
	*(*uint8)(unsafe.Add(a, uint32(gC+ap+gD&-64))) = uint8(bm)
	goto b9
as:
	*(*uint8)(unsafe.Add(a, uint32(gH))) = uint8(nI)
	goto g
cd:
	if q&8191 != 0 {
		goto g
	}
	goto as
cc:
	nQ = 0
	nR = *(*int32)(unsafe.Add(a, _consts[44]))
	cn = nR + cm*12
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+2)))
	if nS&8 == nQ {
		gJ = cm
		goto dD
	}
	nT = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	gJ = nT
dD:
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	nV = base.I32_rem_u_s(q-gJ<<13, nU)
	if nV == 0 {
		goto as
	}
	goto g
	goto g
}
func Fn1189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, wh, wi, b, c, aw, e7, d, wj, bD, iQ, wk, wl, iR, e8, wm int32
	var iS, o, wn, iT, dw, e9, ax, wo, wp, wq, wr, ws, wt, wu, bE, iU int32
	var fa, wv, iV, iW, ww, wx, wy, iX, iY, iZ, i0, fb, wz, i1, p, wA int32
	var i2, dx, fc, ay, wB, wC, wD, wE, wF, wG, wH, bF, i3, fd, wI, i4 int32
	var i5, wJ, wK, wL, wM, i6, wN, wO, i7, fe, wP, i8, q, wQ, i9, dy int32
	var ff, az, wR, wS, wT, wU, wV, wW, wX, bG, ja, fg, wY, jb, jc, wZ int32
	var w0, w1, w2, jd, je, jf, fh, w3, jg, r, w4, jh, dz, fi, aA, w5 int32
	var w6, w7, w8, w9, xa, xb, bH, ji, fj, xc, jj, jk, xd, xe, jl, jm int32
	var xf, xg, jn, fk, xh, jo, s, xi, jp, dA, fl, aB, xj, xk, xl, xm int32
	var xn, xo, xp, bI, jq, fm, xq, jr, js, xr, xs, xt, xu, jt, ju, jv int32
	var fn, xv, jw, t, xw, jx, dB, fo, aC, xx, xy, xz, xA, xB, xC, xD int32
	var bJ, jy, fp, xE, jz, jA, xF, xG, xH, xI, fq, dC, dD, jB, xJ, xK int32
	var jC, fr, xL, jD, u, xM, jE, dE, fs, aD, xN, xO, xP, xQ, xR, xS int32
	var xT, bK, jF, ft, xU, jG, jH, xV, xW, xX, xY, xZ, dF, jI, fu, jJ int32
	var x0, x1, jK, jL, x2, jM, jN, x3, x4, x5, jO, fv, jP, x6, x7, x8 int32
	var jQ, x9, ya, yb, jR, fw, jS, jT, yc, jU, yd, ye, yf, jV, fx, jW int32
	var jX, yg, dG, jY, yh, jZ, yi, yj, j0, fy, yk, j1, v, yl, j2, dH int32
	var fz, aE, ym, yn, yo, yp, yq, yr, ys, bL, j3, fA, yt, j4, j5, yu int32
	var yv, yw, yx, j6, fB, j7, j8, fC, yy, j9, w, yz, ka, dI, fD, aF int32
	var yA, yB, yC, yD, yE, yF, yG, bM, kb, fE, yH, kc, kd, yI, yJ, dJ int32
	var yK, dK, ke, kf, kg, kh, yL, bN, ki, kj, kk, kl, yM, km, yN, kn int32
	var fF, yO, ko, fG, kp, yP, yQ, kq, fH, yR, kr, x, yS, ks, dL, fI int32
	var aG, yT, yU, yV, yW, yX, yY, yZ, bO, kt, fJ, y0, ku, kv, y1, y2 int32
	var y3, y4, y5, kw, y6, y7, kx, fK, y8, ky, y, y9, kz, dM, fL, aH int32
	var za, zb, zc, zd, ze, zf, zg, bP, kA, fM, zh, kB, kC, zi, zj, zk int32
	var zl, zm, kD, zn, kE, kF, kG, kH, zo, zp, kI, fN, zq, kJ, z, zr int32
	var kK, dN, fO, aI, zs, zt, zu, zv, zw, zx, zy, bQ, kL, fP, zz, kM int32
	var kN, zA, zB, zC, zD, dO, zE, kO, kP, aJ, fQ, zF, zG, zH, kQ, zI int32
	var kR, zJ, zK, kS, zL, kT, fR, zM, kU, A, zN, kV, dP, fS, aK, zO int32
	var zP, zQ, zR, zS, zT, zU, bR, kW, fT, zV, kX, kY, zW, zX, zY, kZ int32
	var zZ, z0, aL, fU, k0, k1, k2, k3, z1, z2, k4, fV, z3, k5, B, z4 int32
	var k6, dQ, fW, aM, z5, z6, z7, z8, z9, Aa, Ab, bS, k7, fX, Ac, k8 int32
	var k9, Ad, Ae, la, Af, bT, lb, aN, Ag, Ah, Ai, lc, Aj, ld, le, lf int32
	var lg, Ak, Al, lh, fY, Am, li, C, An, lj, dR, fZ, aO, Ao, Ap, Aq int32
	var Ar, As, At, Au, bU, lk, f0, Av, ll, lm, Aw, Ax, ln, lo, Ay, lp int32
	var f1, Az, AA, lq, AB, AC, lr, f2, AD, ls, D, AE, lt, dS, f3, aP int32
	var AF, AG, AH, AI, AJ, AK, AL, bV, lu, f4, AM, lv, lw, AN, AO, AP int32
	var lx, AQ, ly, lz, lA, f5, AR, lB, E, AS, lC, dT, f6, aQ, AT, AU int32
	var AV, AW, AX, AY, AZ, bW, lD, f7, A0, lE, lF, A1, A2, lG, lH, lI int32
	var A3, A4, lJ, f8, A5, lK, F, A6, lL, dU, f9, aR, A7, A8, A9, Ba int32
	var Bb, Bc, Bd, bX, lM, ga, Be, lN, lO, Bf, Bg, Bh, Bi, lP, lQ, lR int32
	var gb, Bj, lS, G, Bk, lT, dV, gc, aS, Bl, Bm, Bn, Bo, Bp, Bq, Br int32
	var bY, lU, gd, Bs, lV, lW, Bt, Bu, lX, lY, Bv, lZ, ge, Bw, l3, H int32
	var Bx, l4, dW, gf, aT, By, Bz, BA, BB, BC, BD, BE, bZ, l5, gg, BF int32
	var l6, l7, BG, BH, BI, BJ, l8, BK, l9, BL, BM, ma, gh, BN, mb, I int32
	var BO, mc, dX, gi, aU, BP, BQ, BR, BS, BT, BU, BV, b0, md, gj, BW int32
	var me, mf, BX, BY, BZ, B0, mg, mh, mi, gk, B1, mj, J, B2, mk, dY int32
	var gl, aV, B3, B4, B5, B6, B7, B8, B9, b1, ml, gm, Ca, mm, mn, Cb int32
	var Cc, mo, mp, Cd, mq, gn, Ce, mr, K, Cf, ms, dZ, gp, aW, Cg, Ch int32
	var Ci, Cj, Ck, Cl, Cm, b2, mt, gq, Cn, mu, mv, Co, Cp, Cq, mw, Cr int32
	var Cs, mx, my, Ct, Cu, mz, mA, d0, mB, Cv, Cw, mC, gr, Cx, mD, L int32
	var Cy, mE, d1, gs, aX, Cz, CA, CB, CC, CD, CE, CF, b3, mF, gt, CG int32
	var mG, mH, CH, CI, CJ, CK, mI, mJ, mK, gu, CL, mL, N, CM, mM, d2 int32
	var gv, aY, CN, CO, CP, CQ, CR, CS, CT, b4, mN, gw, CU, mO, mP, CV int32
	var CW, CX, mQ, CY, mR, mS, mT, gx, CZ, mU, O, C0, mV, d3, gy, aZ int32
	var C1, C2, C3, C4, C5, C6, C7, b5, mW, gz, C8, mX, mY, C9, Da, Db int32
	var gA, mZ, Dc, m0, m1, Dd, De, m2, Df, Dg, m3, gB, Dh, m4, P, Di int32
	var m5, d4, gC, a0, Dj, Dk, Dl, Dm, Dn, Do, Dp, b6, m6, gD, Dq, m7 int32
	var m8, Dr, Ds, Dt, Du, m9, Dv, na, Dw, Dx, nb, gE, Dy, nc, Q, Dz int32
	var nd, d5, gF, a1, DA, DB, DC, DD, DE, DF, DG, b7, ne, gG, DH, nf int32
	var ng, DI, DJ, DK, DL, DM, nh, ni, d6, DN, DO, DP, DQ, nj, DR, DS int32
	var nk, nl, b8, d7, nm, d8, gH, nn, gI, no, DT, DU, np, nq, d9, nr int32
	var DV, DW, ns, gJ, DX, nt, R, DY, nu, ea, gK, a2, DZ, D0, D1, D2 int32
	var D3, D4, D5, b9, nv, gL, D6, nw, nx, D7, D8, D9, Ea, gM, ny, nz int32
	var gN, Eb, nA, S, Ec, nB, eb, gO, a3, Ed, Ee, Ef, Eg, Eh, Ei, Ej int32
	var ca, nC, gP, Ek, nD, nE, El, Em, En, Eo, nF, nG, Ep, Eq, nH, Er int32
	var Es, nI, gQ, Et, nJ, T, Eu, nK, ec, gR, a4, Ev, Ew, Ex, Ey, Ez int32
	var EA, EB, cb, nL, gS, EC, nM, nN, ED, EE, EF, EG, EH, nO, EI, EJ int32
	var nP, gT, EK, nQ, U, EL, nR, ed, gU, a5, EM, EN, EO, EP, EQ, ER int32
	var ES, cc, nS, gV, ET, nT, nU, EU, EV, EW, EX, EY, nV, nW, EZ, E0 int32
	var nX, E1, E2, nY, gW, E3, nZ, V, E4, n0, ee, gX, a6, E5, E6, E7 int32
	var E8, E9, Fa, Fb, cd, n1, gY, Fc, n2, n3, Fd, Fe, Ff, Fg, n4, n5 int32
	var ef, Fh, Fi, Fj, Fk, n6, n7, Fl, n8, n9, eg, Fm, Fn, Fo, Fp, oa int32
	var gZ, Fq, ob, oc, od, g0, ce, oe, of, eh, ei, g1, g2, og, g3, cf int32
	var oh, oi, ej, Fr, Fs, Ft, g4, oj, ok, ol, om, on, oo, op, Fu, oq int32
	var or, Fv, ek, g5, a7, os, Fw, Fx, ot, W, el, f, i, g6, ou, em int32
	var Fy, Fz, ov, FA, ow, ox, FB, FC, oy, en, oz, FD, FE, FF, oA, g7 int32
	var oB, FG, FH, FI, oC, FJ, FK, oD, g8, oE, FL, FM, FN, oF, FO, FP int32
	var oG, g9, oH, oI, FQ, oJ, oK, oL, oM, FR, FS, oN, ha, oO, oP, FT int32
	var oQ, FU, FV, oR, hb, oS, oT, FW, oU, oV, FX, FY, FZ, oW, hc, oX int32
	var F0, F1, F2, oY, F3, oZ, F4, F5, F6, o0, hd, o1, F7, F8, F9, o2 int32
	var Ga, Gb, Gc, o3, he, o4, Gd, Ge, Gf, o5, Gg, Gh, Gi, o6, hf, o7 int32
	var Gj, Gk, Gl, eo, o8, Gm, Gn, o9, hg, Go, pa, X, Gp, pb, ep, hh int32
	var a8, Gq, Gr, Gs, Gt, Gu, Gv, Gw, cg, pc, hi, Gx, pd, pe, Gy, Gz int32
	var GA, pf, pg, ph, hj, GB, pi, Y, GC, pj, eq, hk, a9, GD, GE, GF int32
	var GG, GH, GI, GJ, ch, pk, hl, GK, pl, pm, GL, GM, pn, po, pp, pq int32
	var pr, GN, GO, ps, hm, GP, pt, Z, GQ, pu, er, hn, ba, GR, GS, GT int32
	var GU, GV, GW, GX, ci, pv, ho, GY, pw, px, GZ, G1, py, hp, pz, G2 int32
	var G3, G4, pA, hq, pB, pC, G5, G6, pD, hr, hs, pE, G7, pF, G8, G9 int32
	var pG, ht, Ha, pH, aa, Hb, pI, es, hu, bb, Hc, Hd, He, Hf, Hg, Hh int32
	var Hi, cj, pJ, hv, Hj, pK, pL, Hk, Hl, et, Hm, eu, pM, pN, pO, pP int32
	var Hn, ck, pQ, pR, pS, pT, Ho, pU, Hp, pV, hw, Hq, pW, hx, ev, pX int32
	var Hr, Hs, pY, pZ, g, ew, Ht, ex, k, ey, Hu, p0, Hv, Hw, Hx, p1 int32
	var p2, hy, hz, p3, ez, p4, Hy, p5, hA, p6, Hz, p7, p8, hB, p9, qa int32
	var qb, HA, HB, qc, qd, qe, bc, l, qf, HC, HD, HE, qg, hC, qh, HF int32
	var HG, HH, qi, HI, HJ, HK, qj, hD, qk, HL, HM, HN, HO, HP, ql, HQ int32
	var HR, hE, HS, qm, hF, HT, HU, HV, qn, HW, HX, HY, qo, hG, qp, HZ int32
	var H0, H1, qq, qr, H2, H3, qs, hH, qt, qu, H4, qv, H5, H6, H7, qw int32
	var hI, qx, qy, H8, H9, Ia, Ib, hJ, Ic, eA, j, qz, Id, Ie, qA, qB int32
	var ab, qC, If, Ig, qD, hK, Ih, qE, ac, Ii, qF, eB, hL, bd, Ij, Ik int32
	var Il, Im, In, Io, Ip, cl, qG, hM, Iq, qH, qI, Ir, Is, It, Iu, qJ int32
	var qK, qL, hN, Iv, qM, ad, Iw, qN, eC, hO, be, Ix, Iy, Iz, IA, IB int32
	var IC, ID, cm, qO, hP, IE, qP, qQ, IF, IG, qR, qS, qT, eD, IH, II int32
	var IJ, IK, qU, IL, IM, qV, hQ, IN, qW, ae, IO, qX, eE, hR, bf, IP int32
	var IQ, IR, IS, IT, IU, IV, cn, qY, hS, IW, qZ, q0, IX, IY, IZ, I0 int32
	var q1, q2, q3, hT, I1, q4, af, I2, q5, eF, hU, bg, I3, I4, I5, I6 int32
	var I7, I8, I9, co, q6, hV, Ja, q7, q8, Jb, Jc, q9, ra, Jd, rb, hW int32
	var Je, rc, ag, Jf, rd, eG, hX, bh, Jg, Jh, Ji, Jj, Jk, Jl, Jm, cp int32
	var re, hY, Jn, rf, rg, Jo, Jp, Jq, rh, Jr, ri, rj, rk, hZ, Js, rl int32
	var ah, Jt, rm, eH, h0, bi, Ju, Jv, Jw, Jx, Jy, Jz, JA, cq, rn, h1 int32
	var JB, ro, rp, JC, JD, rq, rr, rs, rt, ru, rv, rw, JE, JF, rx, h2 int32
	var JG, ry, ai, JH, rz, eI, h3, bj, JI, JJ, JK, JL, JM, JN, JO, cr int32
	var rA, h4, JP, rB, rC, JQ, JR, rD, rE, rF, JS, JT, rG, JU, JV, rH int32
	var h5, JW, rI, aj, JX, rJ, eJ, h6, bk, JY, JZ, J0, J1, J2, J3, J4 int32
	var cs, rK, h7, J5, rL, rM, J6, J7, J8, J9, Ka, rN, Kb, Kc, Kd, rO int32
	var h8, rP, Ke, Kf, Kg, rQ, Kh, Ki, rR, h9, rS, rT, Kj, rU, Kk, Kl int32
	var Km, rV, ia, rW, Kn, Ko, Kp, Kq, rX, Kr, Ks, Kt, rY, ib, rZ, Ku int32
	var Kv, Kw, r0, Kx, Ky, r1, ic, r2, r3, Kz, KA, r4, KB, KC, r5, id int32
	var KD, r6, ak, KE, r7, eK, ie, bl, KF, KG, KH, KI, KJ, KK, KL, ct int32
	var r8, ig, KM, r9, sa, KN, KO, KP, KQ, sb, sc, sd, ih, KR, se, al int32
	var KS, sf, eL, ii, bm, KT, KU, KV, KW, KX, KY, KZ, cu, sg, ij, K0 int32
	var sh, si, K1, K2, sj, sk, sl, K3, sm, ik, K4, sn, am, K5, so, eM int32
	var il, bn, K6, K7, K8, K9, La, Lb, Lc, cv, sp, im, Ld, sq, sr, Le int32
	var Lf, ss, Lg, Lh, st, Li, Lj, su, in, Lk, sv, an, Ll, sw, eN, io int32
	var bo, Lm, Ln, Lo, Lp, Lq, Lr, Ls, cw, sx, ip, Lt, sy, sz, Lu, Lv int32
	var Lw, Lx, sA, sB, sC, iq, Ly, sD, ao, Lz, sE, eO, ir, bp, LA, LB int32
	var LC, LD, LE, LF, LG, cx, sF, is, LH, sG, sH, LI, LJ, sI, sJ, LK int32
	var sK, it, LL, sL, ap, LM, sM, eP, iu, bq, LN, LO, LP, LQ, LR, LS int32
	var LT, cy, sN, iv, LU, sO, sP, LV, LW, LX, LY, sQ, sR, sS, iw, LZ int32
	var sT, aq, L0, sU, eQ, ix, br, L4, Ma, Mb, Mc, Md, Me, Mf, cz, sV int32
	var iy, Mg, sW, sX, Mh, Mi, sY, sZ, s0, Mj, s1, iz, Mk, s2, ar, Ml int32
	var s3, eR, iA, bs, Mm, Mn, Mo, Mp, Mq, Mr, Ms, cA, s4, iB, Mt, s5 int32
	var s6, Mu, Mv, s7, s8, s9, Mw, ta, tb, Mx, My, tc, Mz, MA, td, iC int32
	var MB, te, as, MC, tf, eS, iD, bt, MD, ME, MF, MG, MH, MI, MJ, cB int32
	var tg, iE, MK, th, ti, ML, MM, MN, MO, tj, MP, MQ, MR, tk, iF, tl int32
	var MS, MT, MU, tm, MV, MW, tn, iG, to, tp, MX, tq, MY, tr, ts, eT int32
	var MZ, M0, M1, M2, M3, M4 int32
	var n, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, eU, tF, tG int64
	var eV, M5, M6, tH, bu, tI, M7, M8, M9, tJ, tK, bv, tL, Na, Nb, Nc int64
	var tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, Nd int64
	var t1, Ne, t2, t3, t4, Nf, eW, Ng, Nh, Ni, Nj, t5, t6, t7, t8, t9 int64
	var ua, ub, Nk, uc, Nl, ud, ue, uf, Nm, ug, Nn, uh, ui, No, eX, Np int64
	var Nq, Nr, Ns, uj, Nt, eY, Nu, Nv, Nw, Nx, uk, ul, um, un, uo, up int64
	var uq, ur, us, ut, uu, uv, uw, ux, eZ, uy, uz, uA, uB, uC, uD, uE int64
	var uF, uG, uH, uI, uJ, uK, Ny, e0, Nz, NA, NB, NC, uL, uM, uN, uO int64
	var uP, uQ, ND, uR, NE, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2 int64
	var u3, u4, u5, u6, NF, u7, NG, u8, u9, va, vb, NH, e1, NI, NJ, NK int64
	var NL, vc, vd, ve int64
	var NM, cC, vf, NN, cD, vg, NO, cE, vh, NP, cF, vi, NQ, cG, vj, NR float64
	var cH, vk, NS, cI, vl, NT, NU, NV, NW, NX, NY, NZ, N0, cJ, vm, N1 float64
	var cK, vn, N2, N3, iH, N4, vo, vp, cL, vq, N5, cM, vr, N6, vs, bw float64
	var cN, vt, N7, N8, iI, iJ, N9, bx, Oa, cO, vu, Ob, iK, cP, vv, Oc float64
	var e2, iL, Od, h, cQ, vw, Oe, vx, cR, vy, Of, cS, vz, Og, cT, vA float64
	var Oh, cU, vB, Oi, cV, vC, Oj, Ok, cW, vD, Ol, cX, vE, Om, cY, vF float64
	var On, Oo, by, cZ, vG, Op, c0, vH, Oq, c1, vI, Or, Os, e3, c2, vJ float64
	var Ot, Ou, c3, vK, Ov, Ow, Ox, bz, Oy, vL, Oz, OA, bA, c4, vM, OB float64
	var c5, vN, OC, OD, e4, c6, vO, OE, c7, vP, OF, OG, c8, vQ, OH, OI float64
	var OJ, e5, OK, OL, OM, ON, OO, OP, OQ, OR, at, OS, OT, OU, OV, OW float64
	var OX, OY, c9, vR, OZ, da, vS, O0, au, db, vT, O1, O2, O3, O4, O5 float64
	var dc, vU, O6, O7, iM, O8, vV, vW, O9, bB, Pa, Pb, Pc, dd, Pd, Pe float64
	var Pf, Pg, Ph, Pi, Pj, de, vX, iN, e6, Pk, bC, df, vY, Pl, dg, vZ float64
	var Pm, Pn, iO, dh, v0, Po, di, v1, Pp, dj, v2, Pq, dk, v3, Pr, v4 float64
	var v5, av, dl, v6, Ps, Pt, dm, v7, Pu, Pv, Pw, Px, Py, Pz, dn, v8 float64
	var PA, do, v9, PB, dp, wa, PC, dq, wb, PD, dr, wc, PE, ds, wd, PF float64
	var dt, we, PG, du, wf, PH, PI, dv, wg, PJ, PK, PL, PM, iP float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wh, wk, ww, wx, wJ, wK, wN, wZ, w0, xd, xe, xf, xr, xs, xF, xG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xJ, xV, xW, x4, x9, yd, yi, yu, yv, yI, yJ, yP, y1, y2, y6, zi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zj, zo, zA, zB, zJ, zW, zX, zZ, z1, Ad, Ak, Aw, Ax, AB, AN, AO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AQ, A1, A2, A3, Bf, Bg, Bt, Bu, BG, BH, BL, BX, BY, Cb, Cc, Co
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cp, Cv, CH, CI, CV, CW, C9, Da, Df, Dr, Dw, DI, DJ, DV, D7, D8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = El, Em, Er, ED, EI, EU, EV, E1, Fd, FE, FJ, FO, FR, FU, FY, F5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Gb, Gh, Gm, Gy, Gz, GL, GM, GN, GZ, G2, G6, G8, Hk, Hl, Ht, HD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = HI, HQ, HX, H2, H6, Ib, Ic, If, Ir, Is, IF, IG, IL, IX, IY, Jb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Jc, Jo, Jp, JC, JD, JE, JQ, JR, JU, J6, Kc, Kh, Kk, Ks, Kx, KB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = KN, KO, K1, K2, Le, Lf, Li, Lu, Lv, LI, LJ, LV, LW, Mh, Mi, Mu
	_, _, _, _, _, _ = Mv, Mw, Mz, ML, MQ, MV
	e = l2
	wh = 0
	n = 0
	wi = m.G0
	b = wi - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = c + l1*24
	NM = *(*float64)(unsafe.Add(a, _consts[45]))
	e7 = base.I32_trunc_sat_f64_u(NM)
	d = aw + e7
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch wj {
	case 0:
		goto b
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
	Fv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g5 = c + ek*24
	a7 = g5 + e7
	os = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	switch os + -1 {
	case 0:
		goto cH
	case 1:
		goto cI
	case 2:
		W = os
		goto i
	default:
	}
	W = 0
i:
	el = Fv & 1
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W == 0 {
		goto h
	}
	if el == 0 {
		goto h
	}
	if 65534 < f {
		goto h
	}
	if 65534 < i {
		goto h
	}
	if W != 2 {
		goto cJ
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	switch ou + -1 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
e:
	oY = 0
	OV = *(*float64)(unsafe.Add(a, _consts[46]))
	F3 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OV)+(ou+g6)<<3+-4)))
	if 255 < F3 {
		goto cM
	}
	oZ = b + 848
	F4 = 8
	F5 = 0
	F6 = m.G0
	o0 = 16
	hd = F6 - o0
	m.G0 = hd
	o1 = 1
	Fn1009(m, hd, o1)
	a = m.M
	F7 = *(*int32)(unsafe.Add(a, _consts[0]))
	OW = *(*float64)(unsafe.Add(a, _consts[47]))
	F8 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(F7+base.I32_trunc_sat_f64_u(OW)+F8))) = uint8(F4)
	uq = 0
	*(*int64)(unsafe.Add(a, uint32(oZ))) = uq
	*(*int64)(unsafe.Add(a, uint32(oZ)+8)) = uq
	F9 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = F9 + o1
	m.G0 = hd + o0
	eo = oY
j:
	o8 = b + 848
	Gm = 0
	Gn = *(*int32)(unsafe.Add(a, _consts[48]))
	o9 = Gn + 1
	hg = *(*int32)(unsafe.Add(a, _consts[49]))
	if o9 <= hg {
		goto cN
	}
	if hg != 0 {
		goto cO
	}
	c9 = float64(4096)
cP:
	if base.F64_gt(c9, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(c9, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	pa = base.I32_trunc_sat_f64_s(c9)
cQ:
	X = pa
cR:
	if X < o9 {
		X = X << 1
		goto cR
	}
	if uint32(X) < 8193 {
		goto cS
	}
	Gp = Fn2503(m, X, 0)
	a = m.M
	cg = Gp
k:
	pc = 2147483647
	if uint32(cg) < uint32(pc) {
		goto cT
	}
	hi = pc
cU:
	vR = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vR, float64(0)) != 0 {
		goto ap
	}
	Gx = 0
	pd = *(*int32)(unsafe.Add(a, _consts[48]))
	if pd == Gx {
		goto ap
	}
	pe = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, pe+hi, pe+base.I32_trunc_sat_f64_u(vR), pd)
ap:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Gy = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(hi)
	*(*int32)(unsafe.Add(a, _consts[49])) = X
cN:
	ut = 0
	*(*int64)(unsafe.Add(a, uint32(o8)+8)) = ut
	*(*int64)(unsafe.Add(a, uint32(o8))) = ut
	Gz = 0
	OZ = *(*float64)(unsafe.Add(a, _consts[47]))
	GA = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OZ)+GA))) = uint8(e)
	pf = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = pf + 1
	pg = b + 848
	ph = pf + 3
	hj = *(*int32)(unsafe.Add(a, _consts[49]))
	if ph <= hj {
		goto cV
	}
	if hj != 0 {
		goto cW
	}
	da = float64(4096)
cX:
	if base.F64_gt(da, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(da, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	pi = base.I32_trunc_sat_f64_s(da)
cY:
	Y = pi
cZ:
	if Y < ph {
		Y = Y << 1
		goto cZ
	}
	if uint32(Y) < 8193 {
		goto c0
	}
	GC = Fn2503(m, Y, 0)
	a = m.M
	ch = GC
l:
	pk = 2147483647
	if uint32(ch) < uint32(pk) {
		goto c1
	}
	hl = pk
c2:
	vS = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vS, float64(0)) != 0 {
		goto ar
	}
	GK = 0
	pl = *(*int32)(unsafe.Add(a, _consts[48]))
	if pl == GK {
		goto ar
	}
	pm = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, pm+hl, pm+base.I32_trunc_sat_f64_u(vS), pl)
ar:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	GL = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(hl)
	*(*int32)(unsafe.Add(a, _consts[49])) = Y
cV:
	uu = 0
	*(*int64)(unsafe.Add(a, uint32(pg)+8)) = uu
	*(*int64)(unsafe.Add(a, uint32(pg))) = uu
	GM = 0
	pn = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = pn + 2
	O0 = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(pn+(c+base.I32_trunc_sat_f64_u(O0))))) = uint16(i)
	if f == -1 {
		goto c3
	}
	au = base.F64_convert_i32_s(f)
c4:
	if base.F64_gt(au, float64(-2.147483649e+09)) == 0 {
		goto as
	}
	if base.F64_lt(au, float64(2.147483648e+09)) == 0 {
		goto as
	}
	pq = base.I32_trunc_sat_f64_s(au)
c5:
	pr = b + 848
	GN = 0
	GO = *(*int32)(unsafe.Add(a, _consts[48]))
	ps = GO + 2
	hm = *(*int32)(unsafe.Add(a, _consts[49]))
	if ps <= hm {
		goto c6
	}
	if hm != 0 {
		goto c7
	}
	db = float64(4096)
c8:
	if base.F64_gt(db, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(db, float64(2.147483648e+09)) == 0 {
		goto at
	}
	pt = base.I32_trunc_sat_f64_s(db)
c9:
	Z = pt
da:
	if Z < ps {
		Z = Z << 1
		goto da
	}
	if uint32(Z) < 8193 {
		goto db
	}
	GQ = Fn2503(m, Z, 0)
	a = m.M
	ci = GQ
m:
	pv = 2147483647
	if uint32(ci) < uint32(pv) {
		goto dc
	}
	ho = pv
dd:
	vT = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vT, float64(0)) != 0 {
		goto au
	}
	GY = 0
	pw = *(*int32)(unsafe.Add(a, _consts[48]))
	if pw == GY {
		goto au
	}
	px = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, px+ho, px+base.I32_trunc_sat_f64_u(vT), pw)
au:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	GZ = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(ho)
	*(*int32)(unsafe.Add(a, _consts[49])) = Z
c6:
	uv = 0
	*(*int64)(unsafe.Add(a, uint32(pr)+8)) = uv
	*(*int64)(unsafe.Add(a, uint32(pr))) = uv
	G1 = 0
	py = *(*int32)(unsafe.Add(a, _consts[48]))
	hp = py + 2
	*(*int32)(unsafe.Add(a, _consts[48])) = hp
	O1 = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(py+(c+base.I32_trunc_sat_f64_u(O1))))) = uint16(pq)
	if eo == G1 {
		goto de
	}
	pz = b + 848
	G2 = 0
	O2 = *(*float64)(unsafe.Add(a, _consts[45]))
	G3 = *(*int32)(unsafe.Add(a, uint32(g5+base.I32_trunc_sat_f64_u(O2))+4))
	G4 = m.G0
	pA = 16
	hq = G4 - pA
	m.G0 = hq
	pB = 2
	Fn1009(m, hq, pB)
	a = m.M
	uw = 0
	*(*int64)(unsafe.Add(a, uint32(pz))) = uw
	*(*int64)(unsafe.Add(a, uint32(pz)+8)) = uw
	pC = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = pC + pB
	G5 = *(*int32)(unsafe.Add(a, _consts[0]))
	O3 = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(pC+(G5+base.I32_trunc_sat_f64_u(O3))))) = uint16(G3)
	m.G0 = hq + pA
b:
	vc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vc
	*(*int64)(unsafe.Add(a, uint32(l0))) = vc
	m.G0 = b + 864
	return
av:
	vd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = vd
	ve = 4673894187303698432
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ve
	*(*int64)(unsafe.Add(a, uint32(b))) = ve
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = vd
	Fn1174(m, b, b)
	a = m.M
	M4 = m.ExcPending
	if M4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn1189(m, b+848, g3, e)
	a = m.M
	M3 = m.ExcPending
	if M3 != 0 {
		goto a
	}
	goto b
cG:
	if e != 0 {
		goto dg
	}
	oa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if oa == -1 {
		goto b
	}
	gZ = oa
dh:
	Fn1189(m, b+848, gZ, 0)
	a = m.M
	Fq = m.ExcPending
	if Fq != 0 {
		goto a
	}
	OL = *(*float64)(unsafe.Add(a, _consts[45]))
	ob = *(*int32)(unsafe.Add(a, uint32(c+gZ*24+base.I32_trunc_sat_f64_u(OL))+16))
	if ob != -1 {
		gZ = ob
		goto dh
	}
	goto b
cF:
	Ox = *(*float64)(unsafe.Add(a, _consts[51]))
	t5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t5
	t6 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t5
	nj = base.I32_trunc_sat_f64_u(Ox)
	Fn2586(m, b+848, nj, b+656)
	a = m.M
	DR = m.ExcPending
	if DR != 0 {
		goto a
	}
	DS = *(*int32)(unsafe.Add(a, uint32(c+nj)))
	bz = base.F64_add(base.F64_convert_i32_u(DS), float64(-1))
	if base.F64_gt(bz, float64(-2.147483649e+09)) == 0 {
		goto aw
	}
	if base.F64_lt(bz, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	b8 = base.I32_trunc_sat_f64_s(bz)
di:
	Oy = *(*float64)(unsafe.Add(a, _consts[45]))
	d7 = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(Oy))+12))
	if d7 != -1 {
		goto dj
	}
	e5 = base.F64_convert_i32_s(b8)
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	OK = *(*float64)(unsafe.Add(a, _consts[51]))
	n8 = base.I32_trunc_sat_f64_u(OK)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(n8)
	if -1 < b8 {
		eg = b8
		goto dl
	}
	if base.F64_gt(e5, float64(0)) != 0 {
		goto dm
	}
	n9 = 0
dn:
	eg = n9
dl:
	if 2147483646 < uint32(eg) {
		goto ax
	}
	if base.F64_ne(e5, base.F64_convert_i32_u(eg)) != 0 {
		goto ax
	}
	Fm = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Fm)
	uj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = uj
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Nt
	Fn2578(m, n8, eg, b+448)
	a = m.M
	Fn = m.ExcPending
	if Fn != 0 {
		goto a
	}
	goto b
cE:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Oo = *(*float64)(unsafe.Add(a, _consts[51]))
	tV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = tV
	tW = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = tW
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = tW
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = tV
	my = base.I32_trunc_sat_f64_u(Oo)
	Fn2586(m, b+848, my, b+432)
	a = m.M
	Ct = m.ExcPending
	if Ct != 0 {
		goto a
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(c+my)))
	by = base.F64_add(base.F64_convert_i32_u(Cu), float64(-1))
	if base.F64_gt(by, float64(-2.147483649e+09)) == 0 {
		goto ay
	}
	if base.F64_lt(by, float64(2.147483648e+09)) == 0 {
		goto ay
	}
	d0 = base.I32_trunc_sat_f64_s(by)
do:
	mB = b + 848
	Cv = 0
	Cw = *(*int32)(unsafe.Add(a, _consts[48]))
	mC = Cw + 1
	gr = *(*int32)(unsafe.Add(a, _consts[49]))
	if mC <= gr {
		goto dp
	}
	if gr != 0 {
		goto dq
	}
	cZ = float64(4096)
dr:
	if base.F64_gt(cZ, float64(-2.147483649e+09)) == 0 {
		goto az
	}
	if base.F64_lt(cZ, float64(2.147483648e+09)) == 0 {
		goto az
	}
	mD = base.I32_trunc_sat_f64_s(cZ)
ds:
	L = mD
dt:
	if L < mC {
		L = L << 1
		goto dt
	}
	if uint32(L) < 8193 {
		goto du
	}
	Cy = Fn2503(m, L, 0)
	a = m.M
	b3 = Cy
n:
	mF = 2147483647
	if uint32(b3) < uint32(mF) {
		goto dv
	}
	gt = mF
dw:
	vG = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vG, float64(0)) != 0 {
		goto aA
	}
	CG = 0
	mG = *(*int32)(unsafe.Add(a, _consts[48]))
	if mG == CG {
		goto aA
	}
	mH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mH+gt, mH+base.I32_trunc_sat_f64_u(vG), mG)
aA:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	CH = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gt)
	*(*int32)(unsafe.Add(a, _consts[49])) = L
dp:
	tX = 0
	*(*int64)(unsafe.Add(a, uint32(mB)+8)) = tX
	*(*int64)(unsafe.Add(a, uint32(mB))) = tX
	CI = 0
	Op = *(*float64)(unsafe.Add(a, _consts[47]))
	CJ = *(*int32)(unsafe.Add(a, _consts[48]))
	CK = 26
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Op)+CJ))) = uint8(CK)
	mI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = mI + 1
	mJ = b + 848
	mK = mI + 2
	gu = *(*int32)(unsafe.Add(a, _consts[49]))
	if mK <= gu {
		goto dx
	}
	if gu != 0 {
		goto dy
	}
	c0 = float64(4096)
dz:
	if base.F64_gt(c0, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(c0, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	mL = base.I32_trunc_sat_f64_s(c0)
dA:
	N = mL
dB:
	if N < mK {
		N = N << 1
		goto dB
	}
	if uint32(N) < 8193 {
		goto dC
	}
	CM = Fn2503(m, N, 0)
	a = m.M
	b4 = CM
o:
	mN = 2147483647
	if uint32(b4) < uint32(mN) {
		goto dD
	}
	gw = mN
dE:
	vH = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vH, float64(0)) != 0 {
		goto aC
	}
	CU = 0
	mO = *(*int32)(unsafe.Add(a, _consts[48]))
	if mO == CU {
		goto aC
	}
	mP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mP+gw, mP+base.I32_trunc_sat_f64_u(vH), mO)
aC:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	CV = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gw)
	*(*int32)(unsafe.Add(a, _consts[49])) = N
dx:
	tY = 0
	*(*int64)(unsafe.Add(a, uint32(mJ)+8)) = tY
	*(*int64)(unsafe.Add(a, uint32(mJ))) = tY
	CW = 0
	Oq = *(*float64)(unsafe.Add(a, _consts[47]))
	CX = *(*int32)(unsafe.Add(a, _consts[48]))
	mQ = 1
	CY = mx & mQ
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Oq)+CX))) = uint8(CY)
	mR = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = mR + mQ
	mS = b + 848
	mT = mR + 2
	gx = *(*int32)(unsafe.Add(a, _consts[49]))
	if mT <= gx {
		goto dF
	}
	if gx != 0 {
		goto dG
	}
	c1 = float64(4096)
dH:
	if base.F64_gt(c1, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(c1, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	mU = base.I32_trunc_sat_f64_s(c1)
dI:
	O = mU
dJ:
	if O < mT {
		O = O << 1
		goto dJ
	}
	if uint32(O) < 8193 {
		goto dK
	}
	C0 = Fn2503(m, O, 0)
	a = m.M
	b5 = C0
p:
	mW = 2147483647
	if uint32(b5) < uint32(mW) {
		goto dL
	}
	gz = mW
dM:
	vI = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vI, float64(0)) != 0 {
		goto aE
	}
	C8 = 0
	mX = *(*int32)(unsafe.Add(a, _consts[48]))
	if mX == C8 {
		goto aE
	}
	mY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mY+gz, mY+base.I32_trunc_sat_f64_u(vI), mX)
aE:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	C9 = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gz)
	*(*int32)(unsafe.Add(a, _consts[49])) = O
dF:
	tZ = 0
	*(*int64)(unsafe.Add(a, uint32(mS)+8)) = tZ
	*(*int64)(unsafe.Add(a, uint32(mS))) = tZ
	Da = 0
	Or = *(*float64)(unsafe.Add(a, _consts[47]))
	Db = *(*int32)(unsafe.Add(a, _consts[48]))
	gA = 1
	mZ = int32(uint32(mx)>>(uint(gA)%32)) & gA
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Or)+Db))) = uint8(mZ)
	Dc = *(*int32)(unsafe.Add(a, _consts[48]))
	m0 = Dc + gA
	*(*int32)(unsafe.Add(a, _consts[48])) = m0
	Os = *(*float64)(unsafe.Add(a, _consts[52]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(m0)
	t0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t0
	Nd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Nd
	m1 = base.I32_trunc_sat_f64_u(Os)
	Fn2586(m, b+848, m1, b+416)
	a = m.M
	Dd = m.ExcPending
	if Dd != 0 {
		goto a
	}
	e3 = base.F64_convert_i32_s(d0)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = e3
	t1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t1
	Ne = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Ne
	Fn2586(m, b+848, m1, b+400)
	a = m.M
	De = m.ExcPending
	if De != 0 {
		goto a
	}
	m2 = b + 848
	Df = 0
	Dg = *(*int32)(unsafe.Add(a, _consts[48]))
	m3 = Dg + 4
	gB = *(*int32)(unsafe.Add(a, _consts[49]))
	if m3 <= gB {
		goto dN
	}
	if gB != 0 {
		goto dO
	}
	c2 = float64(4096)
dP:
	if base.F64_gt(c2, float64(-2.147483649e+09)) == 0 {
		goto aF
	}
	if base.F64_lt(c2, float64(2.147483648e+09)) == 0 {
		goto aF
	}
	m4 = base.I32_trunc_sat_f64_s(c2)
dQ:
	P = m4
dR:
	if P < m3 {
		P = P << 1
		goto dR
	}
	if uint32(P) < 8193 {
		goto dS
	}
	Di = Fn2503(m, P, 0)
	a = m.M
	b6 = Di
q:
	m6 = 2147483647
	if uint32(b6) < uint32(m6) {
		goto dT
	}
	gD = m6
dU:
	vJ = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vJ, float64(0)) != 0 {
		goto aG
	}
	Dq = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[48]))
	if m7 == Dq {
		goto aG
	}
	m8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, m8+gD, m8+base.I32_trunc_sat_f64_u(vJ), m7)
aG:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Dr = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gD)
	*(*int32)(unsafe.Add(a, _consts[49])) = P
dN:
	t2 = 0
	*(*int64)(unsafe.Add(a, uint32(m2)+8)) = t2
	*(*int64)(unsafe.Add(a, uint32(m2))) = t2
	Ds = 0
	Ot = *(*float64)(unsafe.Add(a, _consts[47]))
	Dt = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ot)+Dt))) = Ds
	Du = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Du + 4
	Ou = *(*float64)(unsafe.Add(a, _consts[45]))
	m9 = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(Ou))+12))
	if m9 == -1 {
		goto dV
	}
	Fn1189(m, b+848, m9, mZ)
	a = m.M
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
dV:
	na = b + 848
	Dw = 0
	Dx = *(*int32)(unsafe.Add(a, _consts[48]))
	nb = Dx + 1
	gE = *(*int32)(unsafe.Add(a, _consts[49]))
	if nb <= gE {
		goto dW
	}
	if gE != 0 {
		goto dX
	}
	c3 = float64(4096)
dY:
	if base.F64_gt(c3, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(c3, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	nc = base.I32_trunc_sat_f64_s(c3)
dZ:
	Q = nc
d0:
	if Q < nb {
		Q = Q << 1
		goto d0
	}
	if uint32(Q) < 8193 {
		goto d1
	}
	Dz = Fn2503(m, Q, 0)
	a = m.M
	b7 = Dz
r:
	ne = 2147483647
	if uint32(b7) < uint32(ne) {
		goto d2
	}
	gG = ne
d3:
	vK = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vK, float64(0)) != 0 {
		goto aI
	}
	DH = 0
	nf = *(*int32)(unsafe.Add(a, _consts[48]))
	if nf == DH {
		goto aI
	}
	ng = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ng+gG, ng+base.I32_trunc_sat_f64_u(vK), nf)
aI:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	DI = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gG)
	*(*int32)(unsafe.Add(a, _consts[49])) = Q
dW:
	t3 = 0
	*(*int64)(unsafe.Add(a, uint32(na)+8)) = t3
	*(*int64)(unsafe.Add(a, uint32(na))) = t3
	DJ = 0
	Ov = *(*float64)(unsafe.Add(a, _consts[47]))
	DK = *(*int32)(unsafe.Add(a, _consts[48]))
	DL = 27
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ov)+DK))) = uint8(DL)
	DM = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = DM + 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Ow = *(*float64)(unsafe.Add(a, _consts[51]))
	nh = base.I32_trunc_sat_f64_u(Ow)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(nh)
	if -1 < d0 {
		d6 = d0
		goto d4
	}
	if base.F64_gt(e3, float64(0)) != 0 {
		goto d5
	}
	ni = 0
d6:
	d6 = ni
d4:
	if 2147483646 < uint32(d6) {
		goto aJ
	}
	if base.F64_ne(e3, base.F64_convert_i32_u(d6)) != 0 {
		goto aJ
	}
	DN = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(DN)
	t4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t4
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t4
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Nf
	Fn2578(m, nh, d6, b+336)
	a = m.M
	DO = m.ExcPending
	if DO != 0 {
		goto a
	}
	goto b
cD:
	lH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lI = b + 848
	A3 = 0
	A4 = *(*int32)(unsafe.Add(a, _consts[48]))
	lJ = A4 + 1
	f8 = *(*int32)(unsafe.Add(a, _consts[49]))
	if lJ <= f8 {
		goto d7
	}
	if f8 != 0 {
		goto d8
	}
	cT = float64(4096)
d9:
	if base.F64_gt(cT, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(cT, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	lK = base.I32_trunc_sat_f64_s(cT)
ea:
	F = lK
eb:
	if F < lJ {
		F = F << 1
		goto eb
	}
	if uint32(F) < 8193 {
		goto ec
	}
	A6 = Fn2503(m, F, 0)
	a = m.M
	bX = A6
s:
	lM = 2147483647
	if uint32(bX) < uint32(lM) {
		goto ed
	}
	ga = lM
ee:
	vA = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vA, float64(0)) != 0 {
		goto aL
	}
	Be = 0
	lN = *(*int32)(unsafe.Add(a, _consts[48]))
	if lN == Be {
		goto aL
	}
	lO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, lO+ga, lO+base.I32_trunc_sat_f64_u(vA), lN)
aL:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Bf = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(ga)
	*(*int32)(unsafe.Add(a, _consts[49])) = F
d7:
	tP = 0
	*(*int64)(unsafe.Add(a, uint32(lI)+8)) = tP
	*(*int64)(unsafe.Add(a, uint32(lI))) = tP
	Bg = 0
	Oh = *(*float64)(unsafe.Add(a, _consts[47]))
	Bh = *(*int32)(unsafe.Add(a, _consts[48]))
	Bi = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Oh)+Bh))) = uint8(Bi)
	lP = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = lP + 1
	lQ = b + 848
	lR = lP + 3
	gb = *(*int32)(unsafe.Add(a, _consts[49]))
	if lR <= gb {
		goto ef
	}
	if gb != 0 {
		goto eg
	}
	cU = float64(4096)
eh:
	if base.F64_gt(cU, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(cU, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	lS = base.I32_trunc_sat_f64_s(cU)
ei:
	G = lS
ej:
	if G < lR {
		G = G << 1
		goto ej
	}
	if uint32(G) < 8193 {
		goto ek
	}
	Bk = Fn2503(m, G, 0)
	a = m.M
	bY = Bk
t:
	lU = 2147483647
	if uint32(bY) < uint32(lU) {
		goto el
	}
	gd = lU
em:
	vB = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vB, float64(0)) != 0 {
		goto aN
	}
	Bs = 0
	lV = *(*int32)(unsafe.Add(a, _consts[48]))
	if lV == Bs {
		goto aN
	}
	lW = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, lW+gd, lW+base.I32_trunc_sat_f64_u(vB), lV)
aN:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Bt = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gd)
	*(*int32)(unsafe.Add(a, _consts[49])) = G
ef:
	tQ = 0
	*(*int64)(unsafe.Add(a, uint32(lQ)+8)) = tQ
	*(*int64)(unsafe.Add(a, uint32(lQ))) = tQ
	Bu = 0
	lX = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = lX + 2
	Oi = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(lX+(c+base.I32_trunc_sat_f64_u(Oi))))) = uint16(lH)
	lY = b + 848
	Bv = *(*int32)(unsafe.Add(a, _consts[48]))
	lZ = Bv + 1
	ge = *(*int32)(unsafe.Add(a, _consts[49]))
	if lZ <= ge {
		goto en
	}
	if ge != 0 {
		goto eo
	}
	cV = float64(4096)
ep:
	if base.F64_gt(cV, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(cV, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	l3 = base.I32_trunc_sat_f64_s(cV)
eq:
	H = l3
er:
	if H < lZ {
		H = H << 1
		goto er
	}
	if uint32(H) < 8193 {
		goto es
	}
	Bx = Fn2503(m, H, 0)
	a = m.M
	bZ = Bx
u:
	l5 = 2147483647
	if uint32(bZ) < uint32(l5) {
		goto et
	}
	gg = l5
eu:
	vC = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vC, float64(0)) != 0 {
		goto aP
	}
	BF = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[48]))
	if l6 == BF {
		goto aP
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, l7+gg, l7+base.I32_trunc_sat_f64_u(vC), l6)
aP:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	BG = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gg)
	*(*int32)(unsafe.Add(a, _consts[49])) = H
en:
	tR = 0
	*(*int64)(unsafe.Add(a, uint32(lY)+8)) = tR
	*(*int64)(unsafe.Add(a, uint32(lY))) = tR
	BH = 0
	Oj = *(*float64)(unsafe.Add(a, _consts[47]))
	BI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Oj)+BI))) = uint8(e)
	BJ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = BJ + 1
	Ok = *(*float64)(unsafe.Add(a, _consts[45]))
	l8 = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(Ok))+12))
	if l8 == -1 {
		goto ev
	}
	Fn1189(m, b+848, l8, e)
	a = m.M
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
ev:
	l9 = b + 848
	BL = 0
	BM = *(*int32)(unsafe.Add(a, _consts[48]))
	ma = BM + 1
	gh = *(*int32)(unsafe.Add(a, _consts[49]))
	if ma <= gh {
		goto ew
	}
	if gh != 0 {
		goto ex
	}
	cW = float64(4096)
ey:
	if base.F64_gt(cW, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(cW, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	mb = base.I32_trunc_sat_f64_s(cW)
ez:
	I = mb
eA:
	if I < ma {
		I = I << 1
		goto eA
	}
	if uint32(I) < 8193 {
		goto eB
	}
	BO = Fn2503(m, I, 0)
	a = m.M
	b0 = BO
v:
	md = 2147483647
	if uint32(b0) < uint32(md) {
		goto eC
	}
	gj = md
eD:
	vD = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vD, float64(0)) != 0 {
		goto aR
	}
	BW = 0
	me = *(*int32)(unsafe.Add(a, _consts[48]))
	if me == BW {
		goto aR
	}
	mf = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mf+gj, mf+base.I32_trunc_sat_f64_u(vD), me)
aR:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	BX = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gj)
	*(*int32)(unsafe.Add(a, _consts[49])) = I
ew:
	tS = 0
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = tS
	*(*int64)(unsafe.Add(a, uint32(l9))) = tS
	BY = 0
	Ol = *(*float64)(unsafe.Add(a, _consts[47]))
	BZ = *(*int32)(unsafe.Add(a, _consts[48]))
	B0 = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ol)+BZ))) = uint8(B0)
	mg = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = mg + 1
	mh = b + 848
	mi = mg + 3
	gk = *(*int32)(unsafe.Add(a, _consts[49]))
	if mi <= gk {
		goto eE
	}
	if gk != 0 {
		goto eF
	}
	cX = float64(4096)
eG:
	if base.F64_gt(cX, float64(-2.147483649e+09)) == 0 {
		goto aS
	}
	if base.F64_lt(cX, float64(2.147483648e+09)) == 0 {
		goto aS
	}
	mj = base.I32_trunc_sat_f64_s(cX)
eH:
	J = mj
eI:
	if J < mi {
		J = J << 1
		goto eI
	}
	if uint32(J) < 8193 {
		goto eJ
	}
	B2 = Fn2503(m, J, 0)
	a = m.M
	b1 = B2
w:
	ml = 2147483647
	if uint32(b1) < uint32(ml) {
		goto eK
	}
	gm = ml
eL:
	vE = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vE, float64(0)) != 0 {
		goto aT
	}
	Ca = 0
	mm = *(*int32)(unsafe.Add(a, _consts[48]))
	if mm == Ca {
		goto aT
	}
	mn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mn+gm, mn+base.I32_trunc_sat_f64_u(vE), mm)
aT:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Cb = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gm)
	*(*int32)(unsafe.Add(a, _consts[49])) = J
eE:
	tT = 0
	*(*int64)(unsafe.Add(a, uint32(mh)+8)) = tT
	*(*int64)(unsafe.Add(a, uint32(mh))) = tT
	Cc = 0
	mo = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = mo + 2
	Om = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(mo+(c+base.I32_trunc_sat_f64_u(Om))))) = uint16(lH)
	mp = b + 848
	Cd = *(*int32)(unsafe.Add(a, _consts[48]))
	mq = Cd + 1
	gn = *(*int32)(unsafe.Add(a, _consts[49]))
	if mq <= gn {
		goto eM
	}
	if gn != 0 {
		goto eN
	}
	cY = float64(4096)
eO:
	if base.F64_gt(cY, float64(-2.147483649e+09)) == 0 {
		goto aU
	}
	if base.F64_lt(cY, float64(2.147483648e+09)) == 0 {
		goto aU
	}
	mr = base.I32_trunc_sat_f64_s(cY)
eP:
	K = mr
eQ:
	if K < mq {
		K = K << 1
		goto eQ
	}
	if uint32(K) < 8193 {
		goto eR
	}
	Cf = Fn2503(m, K, 0)
	a = m.M
	b2 = Cf
x:
	mt = 2147483647
	if uint32(b2) < uint32(mt) {
		goto eS
	}
	gq = mt
eT:
	vF = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vF, float64(0)) != 0 {
		goto aV
	}
	Cn = 0
	mu = *(*int32)(unsafe.Add(a, _consts[48]))
	if mu == Cn {
		goto aV
	}
	mv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mv+gq, mv+base.I32_trunc_sat_f64_u(vF), mu)
aV:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Co = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gq)
	*(*int32)(unsafe.Add(a, _consts[49])) = K
eM:
	tU = 0
	*(*int64)(unsafe.Add(a, uint32(mp)+8)) = tU
	*(*int64)(unsafe.Add(a, uint32(mp))) = tU
	Cp = 0
	On = *(*float64)(unsafe.Add(a, _consts[47]))
	Cq = *(*int32)(unsafe.Add(a, _consts[48]))
	mw = 1
	Cr = mw - e
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(On)+Cq))) = uint8(Cr)
	Cs = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Cs + mw
	goto b
cC:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if zE != 1 {
		goto eU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	N8 = *(*float64)(unsafe.Add(a, _consts[53]))
	kO = base.I32_trunc_sat_f64_u(N8)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(kO)
	iI = base.F64_convert_i32_s(dO)
	if -1 < dO {
		aJ = dO
		goto eV
	}
	if base.F64_gt(iI, float64(0)) != 0 {
		goto eW
	}
	kP = 0
eX:
	aJ = kP
eV:
	if 2147483646 < uint32(aJ) {
		goto aW
	}
	if base.F64_ne(iI, base.F64_convert_i32_u(aJ)) != 0 {
		goto aW
	}
	iJ = float64(0)
	fQ = c + kO
	zF = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if uint32(zF) <= uint32(aJ) {
		bx = iJ
		goto f
	}
	zG = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if uint32(zG) <= uint32(aJ) {
		bx = iJ
		goto f
	}
	zH = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	bu = *(*int64)(unsafe.Add(a, uint32(c+zH+aJ<<3)))
	if bu == 0 {
		bx = iJ
		goto f
	}
	if 18444492273895866367 < uint64(bu) {
		goto eY
	}
	bx = base.F64_reinterpret_i64(bu)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	kR = base.I32_trunc_sat_f64_u(bx)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(kR)
	zJ = 0
	Oa = *(*float64)(unsafe.Add(a, _consts[45]))
	zK = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(Oa))+8))
	kS = b + 848
	zL = *(*int32)(unsafe.Add(a, _consts[48]))
	kT = zL + 1
	fR = *(*int32)(unsafe.Add(a, _consts[49]))
	if kT <= fR {
		goto eZ
	}
	if fR != 0 {
		goto e0
	}
	cO = float64(4096)
e1:
	if base.F64_gt(cO, float64(-2.147483649e+09)) == 0 {
		goto aX
	}
	if base.F64_lt(cO, float64(2.147483648e+09)) == 0 {
		goto aX
	}
	kU = base.I32_trunc_sat_f64_s(cO)
e2:
	A = kU
e3:
	if A < kT {
		A = A << 1
		goto e3
	}
	if uint32(A) < 8193 {
		goto e4
	}
	zN = Fn2503(m, A, 0)
	a = m.M
	bR = zN
y:
	kW = 2147483647
	if uint32(bR) < uint32(kW) {
		goto e5
	}
	fT = kW
e6:
	vu = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vu, float64(0)) != 0 {
		goto aY
	}
	zV = 0
	kX = *(*int32)(unsafe.Add(a, _consts[48]))
	if kX == zV {
		goto aY
	}
	kY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, kY+fT, kY+base.I32_trunc_sat_f64_u(vu), kX)
aY:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	zW = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fT)
	*(*int32)(unsafe.Add(a, _consts[49])) = A
eZ:
	tJ = 0
	*(*int64)(unsafe.Add(a, uint32(kS)+8)) = tJ
	*(*int64)(unsafe.Add(a, uint32(kS))) = tJ
	zX = 0
	Ob = *(*float64)(unsafe.Add(a, _consts[47]))
	zY = *(*int32)(unsafe.Add(a, _consts[48]))
	if zK != 0 {
		goto e7
	}
	kZ = 21
e8:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ob)+zY))) = uint8(kZ)
	zZ = 0
	z0 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = z0 + 1
	aL = c + kR
	fU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if -1 < fU {
		k2 = fU
		goto e9
	}
	iK = base.F64_convert_i32_u(fU)
	if base.F64_lt(iK, float64(0)) != 0 {
		goto fa
	}
	k0 = 2147483647
fb:
	if base.F64_ne(iK, iK) != 0 {
		goto fc
	}
	k1 = k0
fd:
	k2 = k1
e9:
	k3 = b + 848
	z1 = 0
	z2 = *(*int32)(unsafe.Add(a, _consts[48]))
	k4 = z2 + 2
	fV = *(*int32)(unsafe.Add(a, _consts[49]))
	if k4 <= fV {
		goto fe
	}
	if fV != 0 {
		goto ff
	}
	cP = float64(4096)
fg:
	if base.F64_gt(cP, float64(-2.147483649e+09)) == 0 {
		goto aZ
	}
	if base.F64_lt(cP, float64(2.147483648e+09)) == 0 {
		goto aZ
	}
	k5 = base.I32_trunc_sat_f64_s(cP)
fh:
	B = k5
fi:
	if B < k4 {
		B = B << 1
		goto fi
	}
	if uint32(B) < 8193 {
		goto fj
	}
	z4 = Fn2503(m, B, 0)
	a = m.M
	bS = z4
z:
	k7 = 2147483647
	if uint32(bS) < uint32(k7) {
		goto fk
	}
	fX = k7
fl:
	vv = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vv, float64(0)) != 0 {
		goto a0
	}
	Ac = 0
	k8 = *(*int32)(unsafe.Add(a, _consts[48]))
	if k8 == Ac {
		goto a0
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, k9+fX, k9+base.I32_trunc_sat_f64_u(vv), k8)
a0:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Ad = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fX)
	*(*int32)(unsafe.Add(a, _consts[49])) = B
fe:
	tK = 0
	*(*int64)(unsafe.Add(a, uint32(k3)+8)) = tK
	*(*int64)(unsafe.Add(a, uint32(k3))) = tK
	Ae = 0
	la = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = la + 2
	Oc = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(la+(c+base.I32_trunc_sat_f64_u(Oc))))) = uint16(k2)
	Af = *(*int32)(unsafe.Add(a, uint32(aL)))
	if Af == Ae {
		goto b
	}
	bT = 0
	e2 = float64(0)
fm:
	if -1 < bT {
		aN = bT
		goto fn
	}
	if base.F64_gt(e2, float64(0)) != 0 {
		goto fo
	}
	lb = 0
fp:
	aN = lb
fn:
	if 2147483646 < uint32(aN) {
		goto a1
	}
	if base.F64_ne(e2, base.F64_convert_i32_u(aN)) != 0 {
		goto a1
	}
	iL = float64(0)
	Ag = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(Ag) <= uint32(aN) {
		h = iL
		goto g
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(Ah) <= uint32(aN) {
		h = iL
		goto g
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bv = *(*int64)(unsafe.Add(a, uint32(c+Ai+aN<<3)))
	if bv == 0 {
		h = iL
		goto g
	}
	if 18444492273895866367 < uint64(bv) {
		goto fq
	}
	h = base.F64_reinterpret_i64(bv)
g:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto a2
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto a2
	}
	lf = base.I32_trunc_sat_f64_s(h)
fr:
	lg = b + 848
	Ak = 0
	Al = *(*int32)(unsafe.Add(a, _consts[48]))
	lh = Al + 2
	fY = *(*int32)(unsafe.Add(a, _consts[49]))
	if lh <= fY {
		goto fs
	}
	if fY != 0 {
		goto ft
	}
	cQ = float64(4096)
fu:
	if base.F64_gt(cQ, float64(-2.147483649e+09)) == 0 {
		goto a3
	}
	if base.F64_lt(cQ, float64(2.147483648e+09)) == 0 {
		goto a3
	}
	li = base.I32_trunc_sat_f64_s(cQ)
fv:
	C = li
fw:
	if C < lh {
		C = C << 1
		goto fw
	}
	if uint32(C) < 8193 {
		goto fx
	}
	An = Fn2503(m, C, 0)
	a = m.M
	bU = An
A:
	lk = 2147483647
	if uint32(bU) < uint32(lk) {
		goto fy
	}
	f0 = lk
fz:
	vw = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vw, float64(0)) != 0 {
		goto a4
	}
	Av = 0
	ll = *(*int32)(unsafe.Add(a, _consts[48]))
	if ll == Av {
		goto a4
	}
	lm = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, lm+f0, lm+base.I32_trunc_sat_f64_u(vw), ll)
a4:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Aw = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(f0)
	*(*int32)(unsafe.Add(a, _consts[49])) = C
fs:
	tM = 0
	*(*int64)(unsafe.Add(a, uint32(lg)+8)) = tM
	*(*int64)(unsafe.Add(a, uint32(lg))) = tM
	Ax = 0
	ln = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ln + 2
	Oe = *(*float64)(unsafe.Add(a, _consts[47]))
	lo = 1
	Ay = lf + lo
	*(*uint16)(unsafe.Add(a, uint32(ln+(c+base.I32_trunc_sat_f64_u(Oe))))) = uint16(Ay)
	lp = bT + lo
	if lp < bT {
		goto fA
	}
	f1 = lp
fB:
	vx = base.F64_convert_i32_s(f1)
	Az = *(*int32)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(vx, base.F64_convert_i32_u(Az)) != 0 {
		bT = f1
		e2 = vx
		goto fm
	}
	goto b
cB:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if kD&16 != 0 {
		goto fC
	}
	vs = float64(22)
fD:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = vs
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(kD & 3)
	eV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eV
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = M6
	Fn2604(m, b+848, b+256, b+240)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_gt(bw, float64(-2.147483649e+09)) == 0 {
		goto a5
	}
	if base.F64_lt(bw, float64(2.147483648e+09)) == 0 {
		goto a5
	}
	kG = base.I32_trunc_sat_f64_s(bw)
fE:
	kH = b + 848
	zo = 0
	zp = *(*int32)(unsafe.Add(a, _consts[48]))
	kI = zp + 1
	fN = *(*int32)(unsafe.Add(a, _consts[49]))
	if kI <= fN {
		goto fF
	}
	if fN != 0 {
		goto fG
	}
	cN = float64(4096)
fH:
	if base.F64_gt(cN, float64(-2.147483649e+09)) == 0 {
		goto a6
	}
	if base.F64_lt(cN, float64(2.147483648e+09)) == 0 {
		goto a6
	}
	kJ = base.I32_trunc_sat_f64_s(cN)
fI:
	z = kJ
fJ:
	if z < kI {
		z = z << 1
		goto fJ
	}
	if uint32(z) < 8193 {
		goto fK
	}
	zr = Fn2503(m, z, 0)
	a = m.M
	bQ = zr
B:
	kL = 2147483647
	if uint32(bQ) < uint32(kL) {
		goto fL
	}
	fP = kL
fM:
	vt = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vt, float64(0)) != 0 {
		goto a7
	}
	zz = 0
	kM = *(*int32)(unsafe.Add(a, _consts[48]))
	if kM == zz {
		goto a7
	}
	kN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, kN+fP, kN+base.I32_trunc_sat_f64_u(vt), kM)
a7:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	zA = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fP)
	*(*int32)(unsafe.Add(a, _consts[49])) = z
fF:
	tH = 0
	*(*int64)(unsafe.Add(a, uint32(kH)+8)) = tH
	*(*int64)(unsafe.Add(a, uint32(kH))) = tH
	zB = 0
	N7 = *(*float64)(unsafe.Add(a, _consts[47]))
	zC = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(N7)+zC))) = uint8(kG)
	zD = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = zD + 1
	goto b
cA:
	kw = b + 848
	y6 = 0
	y7 = *(*int32)(unsafe.Add(a, _consts[48]))
	kx = y7 + 1
	fK = *(*int32)(unsafe.Add(a, _consts[49]))
	if kx <= fK {
		goto fN
	}
	if fK != 0 {
		goto fO
	}
	cM = float64(4096)
fP:
	if base.F64_gt(cM, float64(-2.147483649e+09)) == 0 {
		goto a8
	}
	if base.F64_lt(cM, float64(2.147483648e+09)) == 0 {
		goto a8
	}
	ky = base.I32_trunc_sat_f64_s(cM)
fQ:
	y = ky
fR:
	if y < kx {
		y = y << 1
		goto fR
	}
	if uint32(y) < 8193 {
		goto fS
	}
	y9 = Fn2503(m, y, 0)
	a = m.M
	bP = y9
C:
	kA = 2147483647
	if uint32(bP) < uint32(kA) {
		goto fT
	}
	fM = kA
fU:
	vr = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vr, float64(0)) != 0 {
		goto a9
	}
	zh = 0
	kB = *(*int32)(unsafe.Add(a, _consts[48]))
	if kB == zh {
		goto a9
	}
	kC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, kC+fM, kC+base.I32_trunc_sat_f64_u(vr), kB)
a9:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	zi = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fM)
	*(*int32)(unsafe.Add(a, _consts[49])) = y
fN:
	tG = 0
	*(*int64)(unsafe.Add(a, uint32(kw)+8)) = tG
	*(*int64)(unsafe.Add(a, uint32(kw))) = tG
	zj = 0
	N6 = *(*float64)(unsafe.Add(a, _consts[47]))
	zk = *(*int32)(unsafe.Add(a, _consts[48]))
	zl = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(N6)+zk))) = uint8(zl)
	zm = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = zm + 1
	goto b
cz:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch dD {
	case 0:
		goto fV
	default:
	case 2:
		goto fW
	}
	N0 = *(*float64)(unsafe.Add(a, _consts[46]))
	dG = base.I32_trunc_sat_f64_u(N0)
D:
	jY = dD + dC
	yh = *(*int32)(unsafe.Add(a, uint32(c+dG+jY<<3+-4)))
	if 255 < yh {
		goto fX
	}
	jZ = b + 848
	yi = 0
	yj = *(*int32)(unsafe.Add(a, _consts[48]))
	j0 = yj + 1
	fy = *(*int32)(unsafe.Add(a, _consts[49]))
	if j0 <= fy {
		goto fY
	}
	if fy != 0 {
		goto fZ
	}
	cJ = float64(4096)
f0:
	if base.F64_gt(cJ, float64(-2.147483649e+09)) == 0 {
		goto ba
	}
	if base.F64_lt(cJ, float64(2.147483648e+09)) == 0 {
		goto ba
	}
	j1 = base.I32_trunc_sat_f64_s(cJ)
f1:
	v = j1
f2:
	if v < j0 {
		v = v << 1
		goto f2
	}
	if uint32(v) < 8193 {
		goto f3
	}
	yl = Fn2503(m, v, 0)
	a = m.M
	bL = yl
E:
	j3 = 2147483647
	if uint32(bL) < uint32(j3) {
		goto f4
	}
	fA = j3
f5:
	vm = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vm, float64(0)) != 0 {
		goto bb
	}
	yt = 0
	j4 = *(*int32)(unsafe.Add(a, _consts[48]))
	if j4 == yt {
		goto bb
	}
	j5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, j5+fA, j5+base.I32_trunc_sat_f64_u(vm), j4)
bb:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	yu = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fA)
	*(*int32)(unsafe.Add(a, _consts[49])) = v
fY:
	tD = 0
	*(*int64)(unsafe.Add(a, uint32(jZ)+8)) = tD
	*(*int64)(unsafe.Add(a, uint32(jZ))) = tD
	yv = 0
	N1 = *(*float64)(unsafe.Add(a, _consts[47]))
	yw = *(*int32)(unsafe.Add(a, _consts[48]))
	yx = 4
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(N1)+yw))) = uint8(yx)
	j6 = *(*int32)(unsafe.Add(a, _consts[48]))
	fB = j6 + 1
	*(*int32)(unsafe.Add(a, _consts[48])) = fB
	j7 = b + 848
	j8 = j6 + 33
	fC = *(*int32)(unsafe.Add(a, _consts[49]))
	if j8 <= fC {
		goto f6
	}
	if fC != 0 {
		goto f7
	}
	cK = float64(4096)
f8:
	if base.F64_gt(cK, float64(-2.147483649e+09)) == 0 {
		goto bc
	}
	if base.F64_lt(cK, float64(2.147483648e+09)) == 0 {
		goto bc
	}
	j9 = base.I32_trunc_sat_f64_s(cK)
f9:
	w = j9
ga:
	if w < j8 {
		w = w << 1
		goto ga
	}
	if uint32(w) < 8193 {
		goto gb
	}
	yz = Fn2503(m, w, 0)
	a = m.M
	bM = yz
F:
	kb = 2147483647
	if uint32(bM) < uint32(kb) {
		goto gc
	}
	fE = kb
gd:
	vn = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vn, float64(0)) != 0 {
		goto bd
	}
	yH = 0
	kc = *(*int32)(unsafe.Add(a, _consts[48]))
	if kc == yH {
		goto bd
	}
	kd = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, kd+fE, kd+base.I32_trunc_sat_f64_u(vn), kc)
bd:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	yI = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fE)
	*(*int32)(unsafe.Add(a, _consts[49])) = w
f6:
	tE = 0
	*(*int64)(unsafe.Add(a, uint32(j7)+8)) = tE
	*(*int64)(unsafe.Add(a, uint32(j7))) = tE
	yJ = 0
	N2 = *(*float64)(unsafe.Add(a, _consts[47]))
	dJ = c + base.I32_trunc_sat_f64_u(N2) + fB
	eU = 0
	*(*int64)(unsafe.Add(a, uint32(dJ)+24)) = eU
	*(*int64)(unsafe.Add(a, uint32(dJ)+16)) = eU
	*(*int64)(unsafe.Add(a, uint32(dJ)+8)) = eU
	*(*int64)(unsafe.Add(a, uint32(dJ))) = eU
	yK = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = yK + 32
	if dD < 1 {
		goto b
	}
	N3 = *(*float64)(unsafe.Add(a, _consts[46]))
	dK = dC
	iH = N3
ge:
	ke = base.I32_trunc_sat_f64_u(iH)
	kf = dK << 3
	kg = *(*int32)(unsafe.Add(a, uint32(c+ke+kf)))
	kh = c + kf
	yL = *(*int32)(unsafe.Add(a, uint32(kh+ke)+4))
	if yL < kg {
		vp = iH
		goto gf
	}
	bN = kg
gg:
	N4 = *(*float64)(unsafe.Add(a, _consts[47]))
	ki = bN>>3 + fB + base.I32_trunc_sat_f64_u(N4)
	kj = 2147483647
	if uint32(ki) < uint32(kj) {
		goto gh
	}
	kk = kj
gi:
	kl = c + kk
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	km = 1
	yN = int32(int64(yM) | int64(km<<(uint(bN&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(kl))) = uint8(yN)
	kn = bN + km
	if kn < bN {
		goto gj
	}
	fF = kn
gk:
	vo = *(*float64)(unsafe.Add(a, _consts[46]))
	yO = *(*int32)(unsafe.Add(a, uint32(kh+base.I32_trunc_sat_f64_u(vo))+4))
	if fF <= yO {
		bN = fF
		goto gg
	}
	vp = vo
gf:
	ko = dK + 1
	if ko < dK {
		goto gl
	}
	fG = ko
gm:
	if fG < jY {
		dK = fG
		iH = vp
		goto ge
	}
	goto b
cy:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 255 < bD {
		goto gn
	}
	iQ = b + 848
	wk = 0
	wl = *(*int32)(unsafe.Add(a, _consts[48]))
	iR = wl + 1
	e8 = *(*int32)(unsafe.Add(a, _consts[49]))
	if iR <= e8 {
		goto gp
	}
	if e8 != 0 {
		goto gq
	}
	cC = float64(4096)
gr:
	if base.F64_gt(cC, float64(-2.147483649e+09)) == 0 {
		goto be
	}
	if base.F64_lt(cC, float64(2.147483648e+09)) == 0 {
		goto be
	}
	iS = base.I32_trunc_sat_f64_s(cC)
gs:
	o = iS
gt:
	if o < iR {
		o = o << 1
		goto gt
	}
	if uint32(o) < 8193 {
		goto gu
	}
	wn = Fn2503(m, o, 0)
	a = m.M
	bE = wn
G:
	iU = 2147483647
	if uint32(bE) < uint32(iU) {
		goto gv
	}
	fa = iU
gw:
	vf = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vf, float64(0)) != 0 {
		goto bf
	}
	wv = 0
	iV = *(*int32)(unsafe.Add(a, _consts[48]))
	if iV == wv {
		goto bf
	}
	iW = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, iW+fa, iW+base.I32_trunc_sat_f64_u(vf), iV)
bf:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	ww = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fa)
	*(*int32)(unsafe.Add(a, _consts[49])) = o
gp:
	tt = 0
	*(*int64)(unsafe.Add(a, uint32(iQ)+8)) = tt
	*(*int64)(unsafe.Add(a, uint32(iQ))) = tt
	wx = 0
	NN = *(*float64)(unsafe.Add(a, _consts[47]))
	wy = *(*int32)(unsafe.Add(a, _consts[48]))
	iX = 1
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(NN)+wy))) = uint8(iX)
	iY = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = iY + iX
	iZ = b + 848
	i0 = iY + 2
	fb = *(*int32)(unsafe.Add(a, _consts[49]))
	if i0 <= fb {
		goto gx
	}
	if fb != 0 {
		goto gy
	}
	cD = float64(4096)
gz:
	if base.F64_gt(cD, float64(-2.147483649e+09)) == 0 {
		goto bg
	}
	if base.F64_lt(cD, float64(2.147483648e+09)) == 0 {
		goto bg
	}
	i1 = base.I32_trunc_sat_f64_s(cD)
gA:
	p = i1
gB:
	if p < i0 {
		p = p << 1
		goto gB
	}
	if uint32(p) < 8193 {
		goto gC
	}
	wA = Fn2503(m, p, 0)
	a = m.M
	bF = wA
H:
	i3 = 2147483647
	if uint32(bF) < uint32(i3) {
		goto gD
	}
	fd = i3
gE:
	vg = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vg, float64(0)) != 0 {
		goto bh
	}
	wI = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[48]))
	if i4 == wI {
		goto bh
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, i5+fd, i5+base.I32_trunc_sat_f64_u(vg), i4)
bh:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	wJ = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fd)
	*(*int32)(unsafe.Add(a, _consts[49])) = p
gx:
	tu = 0
	*(*int64)(unsafe.Add(a, uint32(iZ)+8)) = tu
	*(*int64)(unsafe.Add(a, uint32(iZ))) = tu
	wK = 0
	NO = *(*float64)(unsafe.Add(a, _consts[47]))
	wL = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(NO)+wL))) = uint8(bD)
	wM = *(*int32)(unsafe.Add(a, _consts[48]))
	fq = wM + 1
bi:
	*(*int32)(unsafe.Add(a, _consts[48])) = fq
	goto b
gn:
	if 65535 < uint32(bD) {
		goto gF
	}
	i6 = b + 848
	wN = 0
	wO = *(*int32)(unsafe.Add(a, _consts[48]))
	i7 = wO + 1
	fe = *(*int32)(unsafe.Add(a, _consts[49]))
	if i7 <= fe {
		goto gG
	}
	if fe != 0 {
		goto gH
	}
	cE = float64(4096)
gI:
	if base.F64_gt(cE, float64(-2.147483649e+09)) == 0 {
		goto bj
	}
	if base.F64_lt(cE, float64(2.147483648e+09)) == 0 {
		goto bj
	}
	i8 = base.I32_trunc_sat_f64_s(cE)
gJ:
	q = i8
gK:
	if q < i7 {
		q = q << 1
		goto gK
	}
	if uint32(q) < 8193 {
		goto gL
	}
	wQ = Fn2503(m, q, 0)
	a = m.M
	bG = wQ
I:
	ja = 2147483647
	if uint32(bG) < uint32(ja) {
		goto gM
	}
	fg = ja
gN:
	vh = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vh, float64(0)) != 0 {
		goto bk
	}
	wY = 0
	jb = *(*int32)(unsafe.Add(a, _consts[48]))
	if jb == wY {
		goto bk
	}
	jc = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jc+fg, jc+base.I32_trunc_sat_f64_u(vh), jb)
bk:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	wZ = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fg)
	*(*int32)(unsafe.Add(a, _consts[49])) = q
gG:
	tv = 0
	*(*int64)(unsafe.Add(a, uint32(i6)+8)) = tv
	*(*int64)(unsafe.Add(a, uint32(i6))) = tv
	w0 = 0
	NP = *(*float64)(unsafe.Add(a, _consts[47]))
	w1 = *(*int32)(unsafe.Add(a, _consts[48]))
	w2 = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(NP)+w1))) = uint8(w2)
	jd = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = jd + 1
	je = b + 848
	jf = jd + 3
	fh = *(*int32)(unsafe.Add(a, _consts[49]))
	if jf <= fh {
		goto gO
	}
	if fh != 0 {
		goto gP
	}
	cF = float64(4096)
gQ:
	if base.F64_gt(cF, float64(-2.147483649e+09)) == 0 {
		goto bl
	}
	if base.F64_lt(cF, float64(2.147483648e+09)) == 0 {
		goto bl
	}
	jg = base.I32_trunc_sat_f64_s(cF)
gR:
	r = jg
gS:
	if r < jf {
		r = r << 1
		goto gS
	}
	if uint32(r) < 8193 {
		goto gT
	}
	w4 = Fn2503(m, r, 0)
	a = m.M
	bH = w4
J:
	ji = 2147483647
	if uint32(bH) < uint32(ji) {
		goto gU
	}
	fj = ji
gV:
	vi = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vi, float64(0)) != 0 {
		goto bm
	}
	xc = 0
	jj = *(*int32)(unsafe.Add(a, _consts[48]))
	if jj == xc {
		goto bm
	}
	jk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jk+fj, jk+base.I32_trunc_sat_f64_u(vi), jj)
bm:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	xd = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fj)
	*(*int32)(unsafe.Add(a, _consts[49])) = r
gO:
	tw = 0
	*(*int64)(unsafe.Add(a, uint32(je)+8)) = tw
	*(*int64)(unsafe.Add(a, uint32(je))) = tw
	xe = 0
	NQ = *(*float64)(unsafe.Add(a, _consts[47]))
	jl = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(NQ)+jl))) = uint16(bD)
	fq = jl + 2
	goto bi
be:
	wm = Fn2490(m, cC)
	a = m.M
	iS = wm
	goto gs
gq:
	cC = base.F64_convert_i32_s(e8)
	goto gr
gu:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[54]))))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(iT<<1)+uint32(_consts[2]))))
	e9 = iT * 12
	ax = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[3])))
	wo = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[4])))
	if uint32(wo) <= uint32(ax) {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[3]))) = ax + dw
	wp = 0
	wq = *(*int32)(unsafe.Add(a, _consts[5]))
	wr = 254
	*(*uint8)(unsafe.Add(a, uint32(wq+int32(uint32(ax)>>4)))) = uint8(wr)
	if dw == wp {
		bE = ax
		goto G
	}
	ws = 0
	wt = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, wt+ax, ws, dw)
	bE = ax
	goto G
gW:
	wu = Fn2503(m, dw, 0)
	a = m.M
	bE = wu
	goto G
gv:
	fa = bE
	goto gw
bg:
	wz = Fn2490(m, cD)
	a = m.M
	i1 = wz
	goto gA
gy:
	cD = base.F64_convert_i32_s(fb)
	goto gz
gC:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[54]))))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(i2<<1)+uint32(_consts[2]))))
	fc = i2 * 12
	ay = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[3])))
	wB = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[4])))
	if uint32(wB) <= uint32(ay) {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[3]))) = ay + dx
	wC = 0
	wD = *(*int32)(unsafe.Add(a, _consts[5]))
	wE = 254
	*(*uint8)(unsafe.Add(a, uint32(wD+int32(uint32(ay)>>4)))) = uint8(wE)
	if dx == wC {
		bF = ay
		goto H
	}
	wF = 0
	wG = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, wG+ay, wF, dx)
	bF = ay
	goto H
gX:
	wH = Fn2503(m, dx, 0)
	a = m.M
	bF = wH
	goto H
gD:
	fd = bF
	goto gE
gF:
	jm = b + 848
	xf = 0
	xg = *(*int32)(unsafe.Add(a, _consts[48]))
	jn = xg + 1
	fk = *(*int32)(unsafe.Add(a, _consts[49]))
	if jn <= fk {
		goto gY
	}
	if fk != 0 {
		goto gZ
	}
	cG = float64(4096)
g0:
	if base.F64_gt(cG, float64(-2.147483649e+09)) == 0 {
		goto bn
	}
	if base.F64_lt(cG, float64(2.147483648e+09)) == 0 {
		goto bn
	}
	jo = base.I32_trunc_sat_f64_s(cG)
g1:
	s = jo
g2:
	if s < jn {
		s = s << 1
		goto g2
	}
	if uint32(s) < 8193 {
		goto g3
	}
	xi = Fn2503(m, s, 0)
	a = m.M
	bI = xi
K:
	jq = 2147483647
	if uint32(bI) < uint32(jq) {
		goto g4
	}
	fm = jq
g5:
	vj = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vj, float64(0)) != 0 {
		goto bo
	}
	xq = 0
	jr = *(*int32)(unsafe.Add(a, _consts[48]))
	if jr == xq {
		goto bo
	}
	js = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, js+fm, js+base.I32_trunc_sat_f64_u(vj), jr)
bo:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	xr = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fm)
	*(*int32)(unsafe.Add(a, _consts[49])) = s
gY:
	tx = 0
	*(*int64)(unsafe.Add(a, uint32(jm)+8)) = tx
	*(*int64)(unsafe.Add(a, uint32(jm))) = tx
	xs = 0
	NR = *(*float64)(unsafe.Add(a, _consts[47]))
	xt = *(*int32)(unsafe.Add(a, _consts[48]))
	xu = 29
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(NR)+xt))) = uint8(xu)
	jt = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = jt + 1
	ju = b + 848
	jv = jt + 5
	fn = *(*int32)(unsafe.Add(a, _consts[49]))
	if jv <= fn {
		goto g6
	}
	if fn != 0 {
		goto g7
	}
	cH = float64(4096)
g8:
	if base.F64_gt(cH, float64(-2.147483649e+09)) == 0 {
		goto bp
	}
	if base.F64_lt(cH, float64(2.147483648e+09)) == 0 {
		goto bp
	}
	jw = base.I32_trunc_sat_f64_s(cH)
g9:
	t = jw
ha:
	if t < jv {
		t = t << 1
		goto ha
	}
	if uint32(t) < 8193 {
		goto hb
	}
	xw = Fn2503(m, t, 0)
	a = m.M
	bJ = xw
L:
	jy = 2147483647
	if uint32(bJ) < uint32(jy) {
		goto hc
	}
	fp = jy
hd:
	vk = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vk, float64(0)) != 0 {
		goto bq
	}
	xE = 0
	jz = *(*int32)(unsafe.Add(a, _consts[48]))
	if jz == xE {
		goto bq
	}
	jA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jA+fp, jA+base.I32_trunc_sat_f64_u(vk), jz)
bq:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	xF = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fp)
	*(*int32)(unsafe.Add(a, _consts[49])) = t
g6:
	ty = 0
	*(*int64)(unsafe.Add(a, uint32(ju)+8)) = ty
	*(*int64)(unsafe.Add(a, uint32(ju))) = ty
	xG = 0
	NS = *(*float64)(unsafe.Add(a, _consts[47]))
	xH = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(NS)+xH))) = bD
	xI = *(*int32)(unsafe.Add(a, _consts[48]))
	fq = xI + 4
	goto bi
bj:
	wP = Fn2490(m, cE)
	a = m.M
	i8 = wP
	goto gJ
gH:
	cE = base.F64_convert_i32_s(fe)
	goto gI
gL:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[54]))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(i9<<1)+uint32(_consts[2]))))
	ff = i9 * 12
	az = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[3])))
	wR = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[4])))
	if uint32(wR) <= uint32(az) {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[3]))) = az + dy
	wS = 0
	wT = *(*int32)(unsafe.Add(a, _consts[5]))
	wU = 254
	*(*uint8)(unsafe.Add(a, uint32(wT+int32(uint32(az)>>4)))) = uint8(wU)
	if dy == wS {
		bG = az
		goto I
	}
	wV = 0
	wW = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, wW+az, wV, dy)
	bG = az
	goto I
he:
	wX = Fn2503(m, dy, 0)
	a = m.M
	bG = wX
	goto I
gM:
	fg = bG
	goto gN
bl:
	w3 = Fn2490(m, cF)
	a = m.M
	jg = w3
	goto gR
gP:
	cF = base.F64_convert_i32_s(fh)
	goto gQ
gT:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[54]))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(jh<<1)+uint32(_consts[2]))))
	fi = jh * 12
	aA = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[3])))
	w5 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[4])))
	if uint32(w5) <= uint32(aA) {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[3]))) = aA + dz
	w6 = 0
	w7 = *(*int32)(unsafe.Add(a, _consts[5]))
	w8 = 254
	*(*uint8)(unsafe.Add(a, uint32(w7+int32(uint32(aA)>>4)))) = uint8(w8)
	if dz == w6 {
		bH = aA
		goto J
	}
	w9 = 0
	xa = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, xa+aA, w9, dz)
	bH = aA
	goto J
hf:
	xb = Fn2503(m, dz, 0)
	a = m.M
	bH = xb
	goto J
gU:
	fj = bH
	goto gV
bn:
	xh = Fn2490(m, cG)
	a = m.M
	jo = xh
	goto g1
gZ:
	cG = base.F64_convert_i32_s(fk)
	goto g0
g3:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[54]))))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(jp<<1)+uint32(_consts[2]))))
	fl = jp * 12
	aB = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[3])))
	xj = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[4])))
	if uint32(xj) <= uint32(aB) {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[3]))) = aB + dA
	xk = 0
	xl = *(*int32)(unsafe.Add(a, _consts[5]))
	xm = 254
	*(*uint8)(unsafe.Add(a, uint32(xl+int32(uint32(aB)>>4)))) = uint8(xm)
	if dA == xk {
		bI = aB
		goto K
	}
	xn = 0
	xo = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, xo+aB, xn, dA)
	bI = aB
	goto K
hg:
	xp = Fn2503(m, dA, 0)
	a = m.M
	bI = xp
	goto K
g4:
	fm = bI
	goto g5
bp:
	xv = Fn2490(m, cH)
	a = m.M
	jw = xv
	goto g9
g7:
	cH = base.F64_convert_i32_s(fn)
	goto g8
hb:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[54]))))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(jx<<1)+uint32(_consts[2]))))
	fo = jx * 12
	aC = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[3])))
	xx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[4])))
	if uint32(xx) <= uint32(aC) {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[3]))) = aC + dB
	xy = 0
	xz = *(*int32)(unsafe.Add(a, _consts[5]))
	xA = 254
	*(*uint8)(unsafe.Add(a, uint32(xz+int32(uint32(aC)>>4)))) = uint8(xA)
	if dB == xy {
		bJ = aC
		goto L
	}
	xB = 0
	xC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, xC+aC, xB, dB)
	bJ = aC
	goto L
hh:
	xD = Fn2503(m, dB, 0)
	a = m.M
	bJ = xD
	goto L
hc:
	fp = bJ
	goto hd
fW:
	NU = *(*float64)(unsafe.Add(a, _consts[46]))
	dF = base.I32_trunc_sat_f64_u(NU)
	jI = c + dF
	fu = dC << 3
	jJ = jI + fu
	x0 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	x1 = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	if x0 != x1 {
		dG = dF
		goto D
	}
	jK = fu + 8
	jL = jI + jK
	x2 = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	if x2 != jM {
		dG = dF
		goto D
	}
	if 55295 < jM {
		dG = dF
		goto D
	}
	jN = b + 848
	x3 = 3
	x4 = 0
	x5 = m.G0
	jO = 16
	fv = x5 - jO
	m.G0 = fv
	jP = 1
	Fn1009(m, fv, jP)
	a = m.M
	x6 = *(*int32)(unsafe.Add(a, _consts[0]))
	NV = *(*float64)(unsafe.Add(a, _consts[47]))
	x7 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(x6+base.I32_trunc_sat_f64_u(NV)+x7))) = uint8(x3)
	tA = 0
	*(*int64)(unsafe.Add(a, uint32(jN))) = tA
	*(*int64)(unsafe.Add(a, uint32(jN)+8)) = tA
	x8 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = x8 + jP
	m.G0 = fv + jO
	jQ = b + 848
	x9 = 0
	NW = *(*float64)(unsafe.Add(a, _consts[46]))
	ya = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(NW)+fu)))
	yb = m.G0
	jR = 16
	fw = yb - jR
	m.G0 = fw
	jS = 2
	Fn1009(m, fw, jS)
	a = m.M
	tB = 0
	*(*int64)(unsafe.Add(a, uint32(jQ))) = tB
	*(*int64)(unsafe.Add(a, uint32(jQ)+8)) = tB
	jT = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = jT + jS
	yc = *(*int32)(unsafe.Add(a, _consts[0]))
	NX = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(jT+(yc+base.I32_trunc_sat_f64_u(NX))))) = uint16(ya)
	m.G0 = fw + jR
	jU = b + 848
	yd = 0
	NY = *(*float64)(unsafe.Add(a, _consts[46]))
	ye = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(NY)+jK)))
	yf = m.G0
	jV = 16
	fx = yf - jV
	m.G0 = fx
	jW = 2
	Fn1009(m, fx, jW)
	a = m.M
	tC = 0
	*(*int64)(unsafe.Add(a, uint32(jU))) = tC
	*(*int64)(unsafe.Add(a, uint32(jU)+8)) = tC
	jX = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = jX + jW
	yg = *(*int32)(unsafe.Add(a, _consts[0]))
	NZ = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(jX+(yg+base.I32_trunc_sat_f64_u(NZ))))) = uint16(ye)
	m.G0 = fx + jV
	goto b
fV:
	jB = b + 848
	xJ = 0
	xK = *(*int32)(unsafe.Add(a, _consts[48]))
	jC = xK + 1
	fr = *(*int32)(unsafe.Add(a, _consts[49]))
	if jC <= fr {
		goto hi
	}
	if fr != 0 {
		goto hj
	}
	cI = float64(4096)
hk:
	if base.F64_gt(cI, float64(-2.147483649e+09)) == 0 {
		goto br
	}
	if base.F64_lt(cI, float64(2.147483648e+09)) == 0 {
		goto br
	}
	jD = base.I32_trunc_sat_f64_s(cI)
hl:
	u = jD
hm:
	if u < jC {
		u = u << 1
		goto hm
	}
	if uint32(u) < 8193 {
		goto hn
	}
	xM = Fn2503(m, u, 0)
	a = m.M
	bK = xM
M:
	jF = 2147483647
	if uint32(bK) < uint32(jF) {
		goto ho
	}
	ft = jF
hp:
	vl = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vl, float64(0)) != 0 {
		goto bs
	}
	xU = 0
	jG = *(*int32)(unsafe.Add(a, _consts[48]))
	if jG == xU {
		goto bs
	}
	jH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jH+ft, jH+base.I32_trunc_sat_f64_u(vl), jG)
bs:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	xV = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(ft)
	*(*int32)(unsafe.Add(a, _consts[49])) = u
hi:
	tz = 0
	*(*int64)(unsafe.Add(a, uint32(jB)+8)) = tz
	*(*int64)(unsafe.Add(a, uint32(jB))) = tz
	xW = 0
	NT = *(*float64)(unsafe.Add(a, _consts[47]))
	xX = *(*int32)(unsafe.Add(a, _consts[48]))
	xY = 28
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(NT)+xX))) = uint8(xY)
	xZ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = xZ + 1
	goto b
br:
	xL = Fn2490(m, cI)
	a = m.M
	jD = xL
	goto hl
hj:
	cI = base.F64_convert_i32_s(fr)
	goto hk
hn:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[54]))))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(jE<<1)+uint32(_consts[2]))))
	fs = jE * 12
	aD = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[3])))
	xN = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[4])))
	if uint32(xN) <= uint32(aD) {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[3]))) = aD + dE
	xO = 0
	xP = *(*int32)(unsafe.Add(a, _consts[5]))
	xQ = 254
	*(*uint8)(unsafe.Add(a, uint32(xP+int32(uint32(aD)>>4)))) = uint8(xQ)
	if dE == xO {
		bK = aD
		goto M
	}
	xR = 0
	xS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, xS+aD, xR, dE)
	bK = aD
	goto M
hq:
	xT = Fn2503(m, dE, 0)
	a = m.M
	bK = xT
	goto M
ho:
	ft = bK
	goto hp
fX:
	kp = b + 848
	yP = 0
	yQ = *(*int32)(unsafe.Add(a, _consts[48]))
	kq = yQ + 1
	fH = *(*int32)(unsafe.Add(a, _consts[49]))
	if kq <= fH {
		goto hr
	}
	if fH != 0 {
		goto hs
	}
	cL = float64(4096)
ht:
	if base.F64_gt(cL, float64(-2.147483649e+09)) == 0 {
		goto bt
	}
	if base.F64_lt(cL, float64(2.147483648e+09)) == 0 {
		goto bt
	}
	kr = base.I32_trunc_sat_f64_s(cL)
hu:
	x = kr
hv:
	if x < kq {
		x = x << 1
		goto hv
	}
	if uint32(x) < 8193 {
		goto hw
	}
	yS = Fn2503(m, x, 0)
	a = m.M
	bO = yS
N:
	kt = 2147483647
	if uint32(bO) < uint32(kt) {
		goto hx
	}
	fJ = kt
hy:
	vq = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vq, float64(0)) != 0 {
		goto bu
	}
	y0 = 0
	ku = *(*int32)(unsafe.Add(a, _consts[48]))
	if ku == y0 {
		goto bu
	}
	kv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, kv+fJ, kv+base.I32_trunc_sat_f64_u(vq), ku)
bu:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	y1 = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(fJ)
	*(*int32)(unsafe.Add(a, _consts[49])) = x
hr:
	tF = 0
	*(*int64)(unsafe.Add(a, uint32(kp)+8)) = tF
	*(*int64)(unsafe.Add(a, uint32(kp))) = tF
	y2 = 0
	N5 = *(*float64)(unsafe.Add(a, _consts[47]))
	y3 = *(*int32)(unsafe.Add(a, _consts[48]))
	y4 = 5
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(N5)+y3))) = uint8(y4)
	y5 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = y5 + 1
	Fn1188(m, b+848, dC, dD)
	a = m.M
	goto b
ba:
	yk = Fn2490(m, cJ)
	a = m.M
	j1 = yk
	goto f1
fZ:
	cJ = base.F64_convert_i32_s(fy)
	goto f0
f3:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[54]))))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(j2<<1)+uint32(_consts[2]))))
	fz = j2 * 12
	aE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[3])))
	ym = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[4])))
	if uint32(ym) <= uint32(aE) {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[3]))) = aE + dH
	yn = 0
	yo = *(*int32)(unsafe.Add(a, _consts[5]))
	yp = 254
	*(*uint8)(unsafe.Add(a, uint32(yo+int32(uint32(aE)>>4)))) = uint8(yp)
	if dH == yn {
		bL = aE
		goto E
	}
	yq = 0
	yr = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, yr+aE, yq, dH)
	bL = aE
	goto E
hz:
	ys = Fn2503(m, dH, 0)
	a = m.M
	bL = ys
	goto E
f4:
	fA = bL
	goto f5
bc:
	yy = Fn2490(m, cK)
	a = m.M
	j9 = yy
	goto f9
f7:
	cK = base.F64_convert_i32_s(fC)
	goto f8
gb:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[54]))))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(ka<<1)+uint32(_consts[2]))))
	fD = ka * 12
	aF = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[3])))
	yA = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[4])))
	if uint32(yA) <= uint32(aF) {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[3]))) = aF + dI
	yB = 0
	yC = *(*int32)(unsafe.Add(a, _consts[5]))
	yD = 254
	*(*uint8)(unsafe.Add(a, uint32(yC+int32(uint32(aF)>>4)))) = uint8(yD)
	if dI == yB {
		bM = aF
		goto F
	}
	yE = 0
	yF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, yF+aF, yE, dI)
	bM = aF
	goto F
hA:
	yG = Fn2503(m, dI, 0)
	a = m.M
	bM = yG
	goto F
gc:
	fE = bM
	goto gd
gh:
	kk = ki
	goto gi
gj:
	fF = 2147483647
	goto gk
gl:
	fG = 2147483647
	goto gm
bt:
	yR = Fn2490(m, cL)
	a = m.M
	kr = yR
	goto hu
hs:
	cL = base.F64_convert_i32_s(fH)
	goto ht
hw:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[54]))))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(ks<<1)+uint32(_consts[2]))))
	fI = ks * 12
	aG = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[3])))
	yT = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[4])))
	if uint32(yT) <= uint32(aG) {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[3]))) = aG + dL
	yU = 0
	yV = *(*int32)(unsafe.Add(a, _consts[5]))
	yW = 254
	*(*uint8)(unsafe.Add(a, uint32(yV+int32(uint32(aG)>>4)))) = uint8(yW)
	if dL == yU {
		bO = aG
		goto N
	}
	yX = 0
	yY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, yY+aG, yX, dL)
	bO = aG
	goto N
hB:
	yZ = Fn2503(m, dL, 0)
	a = m.M
	bO = yZ
	goto N
hx:
	fJ = bO
	goto hy
a8:
	y8 = Fn2490(m, cM)
	a = m.M
	ky = y8
	goto fQ
fO:
	cM = base.F64_convert_i32_s(fK)
	goto fP
fS:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[54]))))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(kz<<1)+uint32(_consts[2]))))
	fL = kz * 12
	aH = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[3])))
	za = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[4])))
	if uint32(za) <= uint32(aH) {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[3]))) = aH + dM
	zb = 0
	zc = *(*int32)(unsafe.Add(a, _consts[5]))
	zd = 254
	*(*uint8)(unsafe.Add(a, uint32(zc+int32(uint32(aH)>>4)))) = uint8(zd)
	if dM == zb {
		bP = aH
		goto C
	}
	ze = 0
	zf = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, zf+aH, ze, dM)
	bP = aH
	goto C
hC:
	zg = Fn2503(m, dM, 0)
	a = m.M
	bP = zg
	goto C
fT:
	fM = bP
	goto fU
fC:
	vs = float64(34)
	goto fD
a:
	return
a5:
	if base.F64_lt(bw, float64(0)) != 0 {
		goto hD
	}
	kE = 2147483647
hE:
	if base.F64_ne(bw, bw) != 0 {
		goto hF
	}
	kF = kE
hG:
	kG = kF
	goto fE
hD:
	kE = -2147483648
	goto hE
hF:
	kF = 0
	goto hG
a6:
	zq = Fn2490(m, cN)
	a = m.M
	kJ = zq
	goto fI
fG:
	cN = base.F64_convert_i32_s(fN)
	goto fH
fK:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[54]))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(kK<<1)+uint32(_consts[2]))))
	fO = kK * 12
	aI = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[3])))
	zs = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[4])))
	if uint32(zs) <= uint32(aI) {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[3]))) = aI + dN
	zt = 0
	zu = *(*int32)(unsafe.Add(a, _consts[5]))
	zv = 254
	*(*uint8)(unsafe.Add(a, uint32(zu+int32(uint32(aI)>>4)))) = uint8(zv)
	if dN == zt {
		bQ = aI
		goto B
	}
	zw = 0
	zx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, zx+aI, zw, dN)
	bQ = aI
	goto B
hH:
	zy = Fn2503(m, dN, 0)
	a = m.M
	bQ = zy
	goto B
fL:
	fP = bQ
	goto fM
eU:
	AA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lq = b + 848
	AB = 0
	AC = *(*int32)(unsafe.Add(a, _consts[48]))
	lr = AC + 1
	f2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if lr <= f2 {
		goto hI
	}
	if f2 != 0 {
		goto hJ
	}
	cR = float64(4096)
hK:
	if base.F64_gt(cR, float64(-2.147483649e+09)) == 0 {
		goto bv
	}
	if base.F64_lt(cR, float64(2.147483648e+09)) == 0 {
		goto bv
	}
	ls = base.I32_trunc_sat_f64_s(cR)
hL:
	D = ls
hM:
	if D < lr {
		D = D << 1
		goto hM
	}
	if uint32(D) < 8193 {
		goto hN
	}
	AE = Fn2503(m, D, 0)
	a = m.M
	bV = AE
O:
	lu = 2147483647
	if uint32(bV) < uint32(lu) {
		goto hO
	}
	f4 = lu
hP:
	vy = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vy, float64(0)) != 0 {
		goto bw
	}
	AM = 0
	lv = *(*int32)(unsafe.Add(a, _consts[48]))
	if lv == AM {
		goto bw
	}
	lw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, lw+f4, lw+base.I32_trunc_sat_f64_u(vy), lv)
bw:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	AN = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(f4)
	*(*int32)(unsafe.Add(a, _consts[49])) = D
hI:
	tN = 0
	*(*int64)(unsafe.Add(a, uint32(lq)+8)) = tN
	*(*int64)(unsafe.Add(a, uint32(lq))) = tN
	AO = 0
	Of = *(*float64)(unsafe.Add(a, _consts[47]))
	AP = *(*int32)(unsafe.Add(a, _consts[48]))
	if AA != 0 {
		goto hQ
	}
	lx = 20
hR:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Of)+AP))) = uint8(lx)
	AQ = 0
	ly = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ly + 1
	lz = b + 848
	lA = ly + 3
	f5 = *(*int32)(unsafe.Add(a, _consts[49]))
	if lA <= f5 {
		goto hS
	}
	if f5 != 0 {
		goto hT
	}
	cS = float64(4096)
hU:
	if base.F64_gt(cS, float64(-2.147483649e+09)) == 0 {
		goto bx
	}
	if base.F64_lt(cS, float64(2.147483648e+09)) == 0 {
		goto bx
	}
	lB = base.I32_trunc_sat_f64_s(cS)
hV:
	E = lB
hW:
	if E < lA {
		E = E << 1
		goto hW
	}
	if uint32(E) < 8193 {
		goto hX
	}
	AS = Fn2503(m, E, 0)
	a = m.M
	bW = AS
P:
	lD = 2147483647
	if uint32(bW) < uint32(lD) {
		goto hY
	}
	f7 = lD
hZ:
	vz = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vz, float64(0)) != 0 {
		goto by
	}
	A0 = 0
	lE = *(*int32)(unsafe.Add(a, _consts[48]))
	if lE == A0 {
		goto by
	}
	lF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, lF+f7, lF+base.I32_trunc_sat_f64_u(vz), lE)
by:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	A1 = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(f7)
	*(*int32)(unsafe.Add(a, _consts[49])) = E
hS:
	tO = 0
	*(*int64)(unsafe.Add(a, uint32(lz)+8)) = tO
	*(*int64)(unsafe.Add(a, uint32(lz))) = tO
	A2 = 0
	lG = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = lG + 2
	Og = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(lG+(c+base.I32_trunc_sat_f64_u(Og))))) = uint16(dO)
	goto b
eW:
	kP = -1
	goto eX
bz:
	N9 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bx = N9
	goto f
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = iI
	tI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = tI
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = M7
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = M8
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = tI
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = M9
	Fn1121(m, b+848, b+320, b+304)
	a = m.M
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	goto bz
eY:
	if bu&4398046511104 != 0 {
		kQ = b + 848
		*(*int64)(unsafe.Add(a, uint32(kQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(kQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bu)), float64(2.251799813685248e+15))
		goto bz
	}
	bx = base.F64_convert_i32_u(base.I32_wrap_i64(bu))
	goto f
aX:
	zM = Fn2490(m, cO)
	a = m.M
	kU = zM
	goto e2
e0:
	cO = base.F64_convert_i32_s(fR)
	goto e1
e4:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[54]))))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(kV<<1)+uint32(_consts[2]))))
	fS = kV * 12
	aK = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[3])))
	zO = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[4])))
	if uint32(zO) <= uint32(aK) {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[3]))) = aK + dP
	zP = 0
	zQ = *(*int32)(unsafe.Add(a, _consts[5]))
	zR = 254
	*(*uint8)(unsafe.Add(a, uint32(zQ+int32(uint32(aK)>>4)))) = uint8(zR)
	if dP == zP {
		bR = aK
		goto y
	}
	zS = 0
	zT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, zT+aK, zS, dP)
	bR = aK
	goto y
h0:
	zU = Fn2503(m, dP, 0)
	a = m.M
	bR = zU
	goto y
e5:
	fT = bR
	goto e6
e7:
	kZ = 39
	goto e8
fa:
	k0 = -2147483648
	goto fb
fc:
	k1 = 0
	goto fd
aZ:
	z3 = Fn2490(m, cP)
	a = m.M
	k5 = z3
	goto fh
ff:
	cP = base.F64_convert_i32_s(fV)
	goto fg
fj:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[54]))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(k6<<1)+uint32(_consts[2]))))
	fW = k6 * 12
	aM = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[3])))
	z5 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[4])))
	if uint32(z5) <= uint32(aM) {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[3]))) = aM + dQ
	z6 = 0
	z7 = *(*int32)(unsafe.Add(a, _consts[5]))
	z8 = 254
	*(*uint8)(unsafe.Add(a, uint32(z7+int32(uint32(aM)>>4)))) = uint8(z8)
	if dQ == z6 {
		bS = aM
		goto z
	}
	z9 = 0
	Aa = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Aa+aM, z9, dQ)
	bS = aM
	goto z
h1:
	Ab = Fn2503(m, dQ, 0)
	a = m.M
	bS = Ab
	goto z
fk:
	fX = bS
	goto fl
fo:
	lb = -1
	goto fp
bA:
	Od = *(*float64)(unsafe.Add(a, uint32(b)+848))
	h = Od
	goto g
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = e2
	tL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = tL
	Na = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Na
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Nb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = tL
	Nc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Nc
	Fn1121(m, b+848, b+288, b+272)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto a
	}
	goto bA
fq:
	if bv&4398046511104 != 0 {
		lc = b + 848
		*(*int64)(unsafe.Add(a, uint32(lc)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(lc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bv)), float64(2.251799813685248e+15))
		goto bA
	}
	h = base.F64_convert_i32_u(base.I32_wrap_i64(bv))
	goto g
a2:
	if base.F64_lt(h, float64(0)) != 0 {
		goto h2
	}
	ld = 2147483647
h3:
	if base.F64_ne(h, h) != 0 {
		goto h4
	}
	le = ld
h5:
	lf = le
	goto fr
h2:
	ld = -2147483648
	goto h3
h4:
	le = 0
	goto h5
a3:
	Am = Fn2490(m, cQ)
	a = m.M
	li = Am
	goto fv
ft:
	cQ = base.F64_convert_i32_s(fY)
	goto fu
fx:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[54]))))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(lj<<1)+uint32(_consts[2]))))
	fZ = lj * 12
	aO = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[3])))
	Ao = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[4])))
	if uint32(Ao) <= uint32(aO) {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[3]))) = aO + dR
	Ap = 0
	Aq = *(*int32)(unsafe.Add(a, _consts[5]))
	Ar = 254
	*(*uint8)(unsafe.Add(a, uint32(Aq+int32(uint32(aO)>>4)))) = uint8(Ar)
	if dR == Ap {
		bU = aO
		goto A
	}
	As = 0
	At = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, At+aO, As, dR)
	bU = aO
	goto A
h6:
	Au = Fn2503(m, dR, 0)
	a = m.M
	bU = Au
	goto A
fy:
	f0 = bU
	goto fz
fA:
	f1 = 2147483647
	goto fB
bv:
	AD = Fn2490(m, cR)
	a = m.M
	ls = AD
	goto hL
hJ:
	cR = base.F64_convert_i32_s(f2)
	goto hK
hN:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[54]))))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(lt<<1)+uint32(_consts[2]))))
	f3 = lt * 12
	aP = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[3])))
	AF = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[4])))
	if uint32(AF) <= uint32(aP) {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[3]))) = aP + dS
	AG = 0
	AH = *(*int32)(unsafe.Add(a, _consts[5]))
	AI = 254
	*(*uint8)(unsafe.Add(a, uint32(AH+int32(uint32(aP)>>4)))) = uint8(AI)
	if dS == AG {
		bV = aP
		goto O
	}
	AJ = 0
	AK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, AK+aP, AJ, dS)
	bV = aP
	goto O
h7:
	AL = Fn2503(m, dS, 0)
	a = m.M
	bV = AL
	goto O
hO:
	f4 = bV
	goto hP
hQ:
	lx = 38
	goto hR
bx:
	AR = Fn2490(m, cS)
	a = m.M
	lB = AR
	goto hV
hT:
	cS = base.F64_convert_i32_s(f5)
	goto hU
hX:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[54]))))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(lC<<1)+uint32(_consts[2]))))
	f6 = lC * 12
	aQ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[3])))
	AT = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[4])))
	if uint32(AT) <= uint32(aQ) {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[3]))) = aQ + dT
	AU = 0
	AV = *(*int32)(unsafe.Add(a, _consts[5]))
	AW = 254
	*(*uint8)(unsafe.Add(a, uint32(AV+int32(uint32(aQ)>>4)))) = uint8(AW)
	if dT == AU {
		bW = aQ
		goto P
	}
	AX = 0
	AY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, AY+aQ, AX, dT)
	bW = aQ
	goto P
h8:
	AZ = Fn2503(m, dT, 0)
	a = m.M
	bW = AZ
	goto P
hY:
	f7 = bW
	goto hZ
aK:
	A5 = Fn2490(m, cT)
	a = m.M
	lK = A5
	goto ea
d8:
	cT = base.F64_convert_i32_s(f8)
	goto d9
ec:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[54]))))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(lL<<1)+uint32(_consts[2]))))
	f9 = lL * 12
	aR = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[3])))
	A7 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[4])))
	if uint32(A7) <= uint32(aR) {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[3]))) = aR + dU
	A8 = 0
	A9 = *(*int32)(unsafe.Add(a, _consts[5]))
	Ba = 254
	*(*uint8)(unsafe.Add(a, uint32(A9+int32(uint32(aR)>>4)))) = uint8(Ba)
	if dU == A8 {
		bX = aR
		goto s
	}
	Bb = 0
	Bc = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Bc+aR, Bb, dU)
	bX = aR
	goto s
h9:
	Bd = Fn2503(m, dU, 0)
	a = m.M
	bX = Bd
	goto s
ed:
	ga = bX
	goto ee
aM:
	Bj = Fn2490(m, cU)
	a = m.M
	lS = Bj
	goto ei
eg:
	cU = base.F64_convert_i32_s(gb)
	goto eh
ek:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[54]))))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(lT<<1)+uint32(_consts[2]))))
	gc = lT * 12
	aS = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[3])))
	Bl = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[4])))
	if uint32(Bl) <= uint32(aS) {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[3]))) = aS + dV
	Bm = 0
	Bn = *(*int32)(unsafe.Add(a, _consts[5]))
	Bo = 254
	*(*uint8)(unsafe.Add(a, uint32(Bn+int32(uint32(aS)>>4)))) = uint8(Bo)
	if dV == Bm {
		bY = aS
		goto t
	}
	Bp = 0
	Bq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Bq+aS, Bp, dV)
	bY = aS
	goto t
ia:
	Br = Fn2503(m, dV, 0)
	a = m.M
	bY = Br
	goto t
el:
	gd = bY
	goto em
aO:
	Bw = Fn2490(m, cV)
	a = m.M
	l3 = Bw
	goto eq
eo:
	cV = base.F64_convert_i32_s(ge)
	goto ep
es:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[54]))))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(l4<<1)+uint32(_consts[2]))))
	gf = l4 * 12
	aT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[3])))
	By = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[4])))
	if uint32(By) <= uint32(aT) {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[3]))) = aT + dW
	Bz = 0
	BA = *(*int32)(unsafe.Add(a, _consts[5]))
	BB = 254
	*(*uint8)(unsafe.Add(a, uint32(BA+int32(uint32(aT)>>4)))) = uint8(BB)
	if dW == Bz {
		bZ = aT
		goto u
	}
	BC = 0
	BD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, BD+aT, BC, dW)
	bZ = aT
	goto u
ib:
	BE = Fn2503(m, dW, 0)
	a = m.M
	bZ = BE
	goto u
et:
	gg = bZ
	goto eu
aQ:
	BN = Fn2490(m, cW)
	a = m.M
	mb = BN
	goto ez
ex:
	cW = base.F64_convert_i32_s(gh)
	goto ey
eB:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[54]))))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(mc<<1)+uint32(_consts[2]))))
	gi = mc * 12
	aU = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[3])))
	BP = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[4])))
	if uint32(BP) <= uint32(aU) {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[3]))) = aU + dX
	BQ = 0
	BR = *(*int32)(unsafe.Add(a, _consts[5]))
	BS = 254
	*(*uint8)(unsafe.Add(a, uint32(BR+int32(uint32(aU)>>4)))) = uint8(BS)
	if dX == BQ {
		b0 = aU
		goto v
	}
	BT = 0
	BU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, BU+aU, BT, dX)
	b0 = aU
	goto v
ic:
	BV = Fn2503(m, dX, 0)
	a = m.M
	b0 = BV
	goto v
eC:
	gj = b0
	goto eD
aS:
	B1 = Fn2490(m, cX)
	a = m.M
	mj = B1
	goto eH
eF:
	cX = base.F64_convert_i32_s(gk)
	goto eG
eJ:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[54]))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(mk<<1)+uint32(_consts[2]))))
	gl = mk * 12
	aV = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[3])))
	B3 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[4])))
	if uint32(B3) <= uint32(aV) {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[3]))) = aV + dY
	B4 = 0
	B5 = *(*int32)(unsafe.Add(a, _consts[5]))
	B6 = 254
	*(*uint8)(unsafe.Add(a, uint32(B5+int32(uint32(aV)>>4)))) = uint8(B6)
	if dY == B4 {
		b1 = aV
		goto w
	}
	B7 = 0
	B8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, B8+aV, B7, dY)
	b1 = aV
	goto w
id:
	B9 = Fn2503(m, dY, 0)
	a = m.M
	b1 = B9
	goto w
eK:
	gm = b1
	goto eL
aU:
	Ce = Fn2490(m, cY)
	a = m.M
	mr = Ce
	goto eP
eN:
	cY = base.F64_convert_i32_s(gn)
	goto eO
eR:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[54]))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(ms<<1)+uint32(_consts[2]))))
	gp = ms * 12
	aW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[3])))
	Cg = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[4])))
	if uint32(Cg) <= uint32(aW) {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[3]))) = aW + dZ
	Ch = 0
	Ci = *(*int32)(unsafe.Add(a, _consts[5]))
	Cj = 254
	*(*uint8)(unsafe.Add(a, uint32(Ci+int32(uint32(aW)>>4)))) = uint8(Cj)
	if dZ == Ch {
		b2 = aW
		goto x
	}
	Ck = 0
	Cl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Cl+aW, Ck, dZ)
	b2 = aW
	goto x
ie:
	Cm = Fn2503(m, dZ, 0)
	a = m.M
	b2 = Cm
	goto x
eS:
	gq = b2
	goto eT
ay:
	if base.F64_lt(by, float64(0)) != 0 {
		goto ig
	}
	mz = 2147483647
ih:
	if base.F64_ne(by, by) != 0 {
		goto ii
	}
	mA = mz
ij:
	d0 = mA
	goto do
ig:
	mz = -2147483648
	goto ih
ii:
	mA = 0
	goto ij
az:
	Cx = Fn2490(m, cZ)
	a = m.M
	mD = Cx
	goto ds
dq:
	cZ = base.F64_convert_i32_s(gr)
	goto dr
du:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[54]))))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(mE<<1)+uint32(_consts[2]))))
	gs = mE * 12
	aX = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[3])))
	Cz = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[4])))
	if uint32(Cz) <= uint32(aX) {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[3]))) = aX + d1
	CA = 0
	CB = *(*int32)(unsafe.Add(a, _consts[5]))
	CC = 254
	*(*uint8)(unsafe.Add(a, uint32(CB+int32(uint32(aX)>>4)))) = uint8(CC)
	if d1 == CA {
		b3 = aX
		goto n
	}
	CD = 0
	CE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, CE+aX, CD, d1)
	b3 = aX
	goto n
ik:
	CF = Fn2503(m, d1, 0)
	a = m.M
	b3 = CF
	goto n
dv:
	gt = b3
	goto dw
aB:
	CL = Fn2490(m, c0)
	a = m.M
	mL = CL
	goto dA
dy:
	c0 = base.F64_convert_i32_s(gu)
	goto dz
dC:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[54]))))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(mM<<1)+uint32(_consts[2]))))
	gv = mM * 12
	aY = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[3])))
	CN = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[4])))
	if uint32(CN) <= uint32(aY) {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[3]))) = aY + d2
	CO = 0
	CP = *(*int32)(unsafe.Add(a, _consts[5]))
	CQ = 254
	*(*uint8)(unsafe.Add(a, uint32(CP+int32(uint32(aY)>>4)))) = uint8(CQ)
	if d2 == CO {
		b4 = aY
		goto o
	}
	CR = 0
	CS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, CS+aY, CR, d2)
	b4 = aY
	goto o
il:
	CT = Fn2503(m, d2, 0)
	a = m.M
	b4 = CT
	goto o
dD:
	gw = b4
	goto dE
aD:
	CZ = Fn2490(m, c1)
	a = m.M
	mU = CZ
	goto dI
dG:
	c1 = base.F64_convert_i32_s(gx)
	goto dH
dK:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[54]))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(mV<<1)+uint32(_consts[2]))))
	gy = mV * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[3])))
	C1 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[4])))
	if uint32(C1) <= uint32(aZ) {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[3]))) = aZ + d3
	C2 = 0
	C3 = *(*int32)(unsafe.Add(a, _consts[5]))
	C4 = 254
	*(*uint8)(unsafe.Add(a, uint32(C3+int32(uint32(aZ)>>4)))) = uint8(C4)
	if d3 == C2 {
		b5 = aZ
		goto p
	}
	C5 = 0
	C6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, C6+aZ, C5, d3)
	b5 = aZ
	goto p
im:
	C7 = Fn2503(m, d3, 0)
	a = m.M
	b5 = C7
	goto p
dL:
	gz = b5
	goto dM
aF:
	Dh = Fn2490(m, c2)
	a = m.M
	m4 = Dh
	goto dQ
dO:
	c2 = base.F64_convert_i32_s(gB)
	goto dP
dS:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[54]))))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(m5<<1)+uint32(_consts[2]))))
	gC = m5 * 12
	a0 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[3])))
	Dj = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[4])))
	if uint32(Dj) <= uint32(a0) {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[3]))) = a0 + d4
	Dk = 0
	Dl = *(*int32)(unsafe.Add(a, _consts[5]))
	Dm = 254
	*(*uint8)(unsafe.Add(a, uint32(Dl+int32(uint32(a0)>>4)))) = uint8(Dm)
	if d4 == Dk {
		b6 = a0
		goto q
	}
	Dn = 0
	Do = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Do+a0, Dn, d4)
	b6 = a0
	goto q
in:
	Dp = Fn2503(m, d4, 0)
	a = m.M
	b6 = Dp
	goto q
dT:
	gD = b6
	goto dU
aH:
	Dy = Fn2490(m, c3)
	a = m.M
	nc = Dy
	goto dZ
dX:
	c3 = base.F64_convert_i32_s(gE)
	goto dY
d1:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[54]))))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(nd<<1)+uint32(_consts[2]))))
	gF = nd * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[3])))
	DA = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[4])))
	if uint32(DA) <= uint32(a1) {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[3]))) = a1 + d5
	DB = 0
	DC = *(*int32)(unsafe.Add(a, _consts[5]))
	DD = 254
	*(*uint8)(unsafe.Add(a, uint32(DC+int32(uint32(a1)>>4)))) = uint8(DD)
	if d5 == DB {
		b7 = a1
		goto r
	}
	DE = 0
	DF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, DF+a1, DE, d5)
	b7 = a1
	goto r
io:
	DG = Fn2503(m, d5, 0)
	a = m.M
	b7 = DG
	goto r
d2:
	gG = b7
	goto d3
d5:
	ni = -1
	goto d6
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = e3
	DP = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(DP)
	eW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eW
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Nh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eW
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Nj
	Fn1126(m, b+816, b+384, b+368, b+352)
	a = m.M
	DQ = m.ExcPending
	if DQ != 0 {
		goto a
	}
	goto b
aw:
	if base.F64_lt(bz, float64(0)) != 0 {
		goto ip
	}
	nk = 2147483647
iq:
	if base.F64_ne(bz, bz) != 0 {
		goto ir
	}
	nl = nk
is:
	b8 = nl
	goto di
ip:
	nk = -2147483648
	goto iq
ir:
	nl = 0
	goto is
dj:
	vL = base.F64_convert_i32_s(b8)
	Oz = *(*float64)(unsafe.Add(a, _consts[45]))
	nm = *(*int32)(unsafe.Add(a, uint32(c+d7*24+base.I32_trunc_sat_f64_u(Oz))+16))
	if nm != -1 {
		goto it
	}
	n7 = d7
iu:
	Fn1189(m, b+848, n7, e)
	a = m.M
	Fl = m.ExcPending
	if Fl != 0 {
		goto a
	}
	e5 = vL
	goto dk
it:
	gH = nm
	gI = d7
	d8 = gH
	nn = gI
iv:
	OA = *(*float64)(unsafe.Add(a, _consts[51]))
	t7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t7
	t8 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t7
	no = base.I32_trunc_sat_f64_u(OA)
	Fn2586(m, b+848, no, b+640)
	a = m.M
	DT = m.ExcPending
	if DT != 0 {
		goto a
	}
	DU = *(*int32)(unsafe.Add(a, uint32(c+no)))
	bA = base.F64_add(base.F64_convert_i32_u(DU), float64(-1))
	if base.F64_gt(bA, float64(-2.147483649e+09)) == 0 {
		goto bB
	}
	if base.F64_lt(bA, float64(2.147483648e+09)) == 0 {
		goto bB
	}
	d9 = base.I32_trunc_sat_f64_s(bA)
iw:
	nr = b + 848
	DV = 0
	DW = *(*int32)(unsafe.Add(a, _consts[48]))
	ns = DW + 1
	gJ = *(*int32)(unsafe.Add(a, _consts[49]))
	if ns <= gJ {
		goto ix
	}
	if gJ != 0 {
		goto iy
	}
	c4 = float64(4096)
iz:
	if base.F64_gt(c4, float64(-2.147483649e+09)) == 0 {
		goto bC
	}
	if base.F64_lt(c4, float64(2.147483648e+09)) == 0 {
		goto bC
	}
	nt = base.I32_trunc_sat_f64_s(c4)
iA:
	R = nt
iB:
	if R < ns {
		R = R << 1
		goto iB
	}
	if uint32(R) < 8193 {
		goto iC
	}
	DY = Fn2503(m, R, 0)
	a = m.M
	b9 = DY
Q:
	nv = 2147483647
	if uint32(b9) < uint32(nv) {
		goto iD
	}
	gL = nv
iE:
	vM = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vM, float64(0)) != 0 {
		goto bD
	}
	D6 = 0
	nw = *(*int32)(unsafe.Add(a, _consts[48]))
	if nw == D6 {
		goto bD
	}
	nx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nx+gL, nx+base.I32_trunc_sat_f64_u(vM), nw)
bD:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	D7 = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gL)
	*(*int32)(unsafe.Add(a, _consts[49])) = R
ix:
	t9 = 0
	*(*int64)(unsafe.Add(a, uint32(nr)+8)) = t9
	*(*int64)(unsafe.Add(a, uint32(nr))) = t9
	D8 = 0
	OB = *(*float64)(unsafe.Add(a, _consts[47]))
	D9 = *(*int32)(unsafe.Add(a, _consts[48]))
	Ea = 11
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OB)+D9))) = uint8(Ea)
	gM = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gM + 1
	ny = b + 848
	nz = gM + 5
	gN = *(*int32)(unsafe.Add(a, _consts[49]))
	if nz <= gN {
		goto iF
	}
	if gN != 0 {
		goto iG
	}
	c5 = float64(4096)
iH:
	if base.F64_gt(c5, float64(-2.147483649e+09)) == 0 {
		goto bE
	}
	if base.F64_lt(c5, float64(2.147483648e+09)) == 0 {
		goto bE
	}
	nA = base.I32_trunc_sat_f64_s(c5)
iI:
	S = nA
iJ:
	if S < nz {
		S = S << 1
		goto iJ
	}
	if uint32(S) < 8193 {
		goto iK
	}
	Ec = Fn2503(m, S, 0)
	a = m.M
	ca = Ec
R:
	nC = 2147483647
	if uint32(ca) < uint32(nC) {
		goto iL
	}
	gP = nC
iM:
	vN = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vN, float64(0)) != 0 {
		goto bF
	}
	Ek = 0
	nD = *(*int32)(unsafe.Add(a, _consts[48]))
	if nD == Ek {
		goto bF
	}
	nE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nE+gP, nE+base.I32_trunc_sat_f64_u(vN), nD)
bF:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	El = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gP)
	*(*int32)(unsafe.Add(a, _consts[49])) = S
iF:
	ua = 0
	*(*int64)(unsafe.Add(a, uint32(ny)+8)) = ua
	*(*int64)(unsafe.Add(a, uint32(ny))) = ua
	Em = 0
	OC = *(*float64)(unsafe.Add(a, _consts[47]))
	En = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OC)+En))) = gM + 9
	Eo = *(*int32)(unsafe.Add(a, _consts[48]))
	nF = Eo + 4
	*(*int32)(unsafe.Add(a, _consts[48])) = nF
	OD = *(*float64)(unsafe.Add(a, _consts[52]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(nF)
	ub = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ub
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ub
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Nk
	nG = base.I32_trunc_sat_f64_u(OD)
	Fn2586(m, b+848, nG, b+624)
	a = m.M
	Ep = m.ExcPending
	if Ep != 0 {
		goto a
	}
	e4 = base.F64_convert_i32_s(d9)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = e4
	uc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uc
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = uc
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Nl
	Fn2586(m, b+848, nG, b+608)
	a = m.M
	Eq = m.ExcPending
	if Eq != 0 {
		goto a
	}
	nH = b + 848
	Er = 0
	Es = *(*int32)(unsafe.Add(a, _consts[48]))
	nI = Es + 4
	gQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if nI <= gQ {
		goto iN
	}
	if gQ != 0 {
		goto iO
	}
	c6 = float64(4096)
iP:
	if base.F64_gt(c6, float64(-2.147483649e+09)) == 0 {
		goto bG
	}
	if base.F64_lt(c6, float64(2.147483648e+09)) == 0 {
		goto bG
	}
	nJ = base.I32_trunc_sat_f64_s(c6)
iQ:
	T = nJ
iR:
	if T < nI {
		T = T << 1
		goto iR
	}
	if uint32(T) < 8193 {
		goto iS
	}
	Eu = Fn2503(m, T, 0)
	a = m.M
	cb = Eu
S:
	nL = 2147483647
	if uint32(cb) < uint32(nL) {
		goto iT
	}
	gS = nL
iU:
	vO = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vO, float64(0)) != 0 {
		goto bH
	}
	EC = 0
	nM = *(*int32)(unsafe.Add(a, _consts[48]))
	if nM == EC {
		goto bH
	}
	nN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nN+gS, nN+base.I32_trunc_sat_f64_u(vO), nM)
bH:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	ED = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gS)
	*(*int32)(unsafe.Add(a, _consts[49])) = T
iN:
	ud = 0
	*(*int64)(unsafe.Add(a, uint32(nH)+8)) = ud
	*(*int64)(unsafe.Add(a, uint32(nH))) = ud
	EE = 0
	OE = *(*float64)(unsafe.Add(a, _consts[47]))
	EF = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OE)+EF))) = EE
	EG = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = EG + 4
	Fn1189(m, b+848, nn, e)
	a = m.M
	EH = m.ExcPending
	if EH != 0 {
		goto a
	}
	nO = b + 848
	EI = 0
	EJ = *(*int32)(unsafe.Add(a, _consts[48]))
	nP = EJ + 1
	gT = *(*int32)(unsafe.Add(a, _consts[49]))
	if nP <= gT {
		goto iV
	}
	if gT != 0 {
		goto iW
	}
	c7 = float64(4096)
iX:
	if base.F64_gt(c7, float64(-2.147483649e+09)) == 0 {
		goto bI
	}
	if base.F64_lt(c7, float64(2.147483648e+09)) == 0 {
		goto bI
	}
	nQ = base.I32_trunc_sat_f64_s(c7)
iY:
	U = nQ
iZ:
	if U < nP {
		U = U << 1
		goto iZ
	}
	if uint32(U) < 8193 {
		goto i0
	}
	EL = Fn2503(m, U, 0)
	a = m.M
	cc = EL
T:
	nS = 2147483647
	if uint32(cc) < uint32(nS) {
		goto i1
	}
	gV = nS
i2:
	vP = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vP, float64(0)) != 0 {
		goto bJ
	}
	ET = 0
	nT = *(*int32)(unsafe.Add(a, _consts[48]))
	if nT == ET {
		goto bJ
	}
	nU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nU+gV, nU+base.I32_trunc_sat_f64_u(vP), nT)
bJ:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	EU = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gV)
	*(*int32)(unsafe.Add(a, _consts[49])) = U
iV:
	ue = 0
	*(*int64)(unsafe.Add(a, uint32(nO)+8)) = ue
	*(*int64)(unsafe.Add(a, uint32(nO))) = ue
	EV = 0
	OF = *(*float64)(unsafe.Add(a, _consts[47]))
	EW = *(*int32)(unsafe.Add(a, _consts[48]))
	EX = 12
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OF)+EW))) = uint8(EX)
	EY = *(*int32)(unsafe.Add(a, _consts[48]))
	nV = EY + 1
	*(*int32)(unsafe.Add(a, _consts[48])) = nV
	OG = *(*float64)(unsafe.Add(a, _consts[52]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(nV)
	uf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uf
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = uf
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Nm
	nW = base.I32_trunc_sat_f64_u(OG)
	Fn2586(m, b+848, nW, b+592)
	a = m.M
	EZ = m.ExcPending
	if EZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = vL
	ug = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ug
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ug
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Nn
	Fn2586(m, b+848, nW, b+576)
	a = m.M
	E0 = m.ExcPending
	if E0 != 0 {
		goto a
	}
	nX = b + 848
	E1 = 0
	E2 = *(*int32)(unsafe.Add(a, _consts[48]))
	nY = E2 + 4
	gW = *(*int32)(unsafe.Add(a, _consts[49]))
	if nY <= gW {
		goto i3
	}
	if gW != 0 {
		goto i4
	}
	c8 = float64(4096)
i5:
	if base.F64_gt(c8, float64(-2.147483649e+09)) == 0 {
		goto bK
	}
	if base.F64_lt(c8, float64(2.147483648e+09)) == 0 {
		goto bK
	}
	nZ = base.I32_trunc_sat_f64_s(c8)
i6:
	V = nZ
i7:
	if V < nY {
		V = V << 1
		goto i7
	}
	if uint32(V) < 8193 {
		goto i8
	}
	E4 = Fn2503(m, V, 0)
	a = m.M
	cd = E4
U:
	n1 = 2147483647
	if uint32(cd) < uint32(n1) {
		goto i9
	}
	gY = n1
ja:
	vQ = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vQ, float64(0)) != 0 {
		goto bL
	}
	Fc = 0
	n2 = *(*int32)(unsafe.Add(a, _consts[48]))
	if n2 == Fc {
		goto bL
	}
	n3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, n3+gY, n3+base.I32_trunc_sat_f64_u(vQ), n2)
bL:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Fd = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(gY)
	*(*int32)(unsafe.Add(a, _consts[49])) = V
i3:
	uh = 0
	*(*int64)(unsafe.Add(a, uint32(nX)+8)) = uh
	*(*int64)(unsafe.Add(a, uint32(nX))) = uh
	Fe = 0
	OH = *(*float64)(unsafe.Add(a, _consts[47]))
	Ff = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OH)+Ff))) = Fe
	Fg = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Fg + 4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	OI = *(*float64)(unsafe.Add(a, _consts[51]))
	n4 = base.I32_trunc_sat_f64_u(OI)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(n4)
	if -1 < d9 {
		ef = d9
		goto jb
	}
	if base.F64_gt(e4, float64(0)) != 0 {
		goto jc
	}
	n5 = 0
jd:
	ef = n5
jb:
	if 2147483646 < uint32(ef) {
		goto bM
	}
	if base.F64_ne(e4, base.F64_convert_i32_u(ef)) != 0 {
		goto bM
	}
	Fh = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Fh)
	ui = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ui
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ui
	No = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = No
	Fn2578(m, n4, ef, b+512)
	a = m.M
	Fi = m.ExcPending
	if Fi != 0 {
		goto a
	}
je:
	OJ = *(*float64)(unsafe.Add(a, _consts[45]))
	n6 = *(*int32)(unsafe.Add(a, uint32(c+d8*24+base.I32_trunc_sat_f64_u(OJ))+16))
	if n6 != -1 {
		gH = n6
		gI = d8
		d8 = gH
		nn = gI
		goto iv
	}
	n7 = d8
	goto iu
bB:
	if base.F64_lt(bA, float64(0)) != 0 {
		goto jf
	}
	np = 2147483647
jg:
	if base.F64_ne(bA, bA) != 0 {
		goto jh
	}
	nq = np
ji:
	d9 = nq
	goto iw
jf:
	np = -2147483648
	goto jg
jh:
	nq = 0
	goto ji
bC:
	DX = Fn2490(m, c4)
	a = m.M
	nt = DX
	goto iA
iy:
	c4 = base.F64_convert_i32_s(gJ)
	goto iz
iC:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[54]))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(nu<<1)+uint32(_consts[2]))))
	gK = nu * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[3])))
	DZ = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[4])))
	if uint32(DZ) <= uint32(a2) {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[3]))) = a2 + ea
	D0 = 0
	D1 = *(*int32)(unsafe.Add(a, _consts[5]))
	D2 = 254
	*(*uint8)(unsafe.Add(a, uint32(D1+int32(uint32(a2)>>4)))) = uint8(D2)
	if ea == D0 {
		b9 = a2
		goto Q
	}
	D3 = 0
	D4 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, D4+a2, D3, ea)
	b9 = a2
	goto Q
jj:
	D5 = Fn2503(m, ea, 0)
	a = m.M
	b9 = D5
	goto Q
iD:
	gL = b9
	goto iE
bE:
	Eb = Fn2490(m, c5)
	a = m.M
	nA = Eb
	goto iI
iG:
	c5 = base.F64_convert_i32_s(gN)
	goto iH
iK:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[54]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(nB<<1)+uint32(_consts[2]))))
	gO = nB * 12
	a3 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[3])))
	Ed = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[4])))
	if uint32(Ed) <= uint32(a3) {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[3]))) = a3 + eb
	Ee = 0
	Ef = *(*int32)(unsafe.Add(a, _consts[5]))
	Eg = 254
	*(*uint8)(unsafe.Add(a, uint32(Ef+int32(uint32(a3)>>4)))) = uint8(Eg)
	if eb == Ee {
		ca = a3
		goto R
	}
	Eh = 0
	Ei = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Ei+a3, Eh, eb)
	ca = a3
	goto R
jk:
	Ej = Fn2503(m, eb, 0)
	a = m.M
	ca = Ej
	goto R
iL:
	gP = ca
	goto iM
bG:
	Et = Fn2490(m, c6)
	a = m.M
	nJ = Et
	goto iQ
iO:
	c6 = base.F64_convert_i32_s(gQ)
	goto iP
iS:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[54]))))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(nK<<1)+uint32(_consts[2]))))
	gR = nK * 12
	a4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[3])))
	Ev = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[4])))
	if uint32(Ev) <= uint32(a4) {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[3]))) = a4 + ec
	Ew = 0
	Ex = *(*int32)(unsafe.Add(a, _consts[5]))
	Ey = 254
	*(*uint8)(unsafe.Add(a, uint32(Ex+int32(uint32(a4)>>4)))) = uint8(Ey)
	if ec == Ew {
		cb = a4
		goto S
	}
	Ez = 0
	EA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, EA+a4, Ez, ec)
	cb = a4
	goto S
jl:
	EB = Fn2503(m, ec, 0)
	a = m.M
	cb = EB
	goto S
iT:
	gS = cb
	goto iU
bI:
	EK = Fn2490(m, c7)
	a = m.M
	nQ = EK
	goto iY
iW:
	c7 = base.F64_convert_i32_s(gT)
	goto iX
i0:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[54]))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(nR<<1)+uint32(_consts[2]))))
	gU = nR * 12
	a5 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[3])))
	EM = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[4])))
	if uint32(EM) <= uint32(a5) {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[3]))) = a5 + ed
	EN = 0
	EO = *(*int32)(unsafe.Add(a, _consts[5]))
	EP = 254
	*(*uint8)(unsafe.Add(a, uint32(EO+int32(uint32(a5)>>4)))) = uint8(EP)
	if ed == EN {
		cc = a5
		goto T
	}
	EQ = 0
	ER = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ER+a5, EQ, ed)
	cc = a5
	goto T
jm:
	ES = Fn2503(m, ed, 0)
	a = m.M
	cc = ES
	goto T
i1:
	gV = cc
	goto i2
bK:
	E3 = Fn2490(m, c8)
	a = m.M
	nZ = E3
	goto i6
i4:
	c8 = base.F64_convert_i32_s(gW)
	goto i5
i8:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[54]))))
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(n0<<1)+uint32(_consts[2]))))
	gX = n0 * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[3])))
	E5 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[4])))
	if uint32(E5) <= uint32(a6) {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[3]))) = a6 + ee
	E6 = 0
	E7 = *(*int32)(unsafe.Add(a, _consts[5]))
	E8 = 254
	*(*uint8)(unsafe.Add(a, uint32(E7+int32(uint32(a6)>>4)))) = uint8(E8)
	if ee == E6 {
		cd = a6
		goto U
	}
	E9 = 0
	Fa = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Fa+a6, E9, ee)
	cd = a6
	goto U
jn:
	Fb = Fn2503(m, ee, 0)
	a = m.M
	cd = Fb
	goto U
i9:
	gY = cd
	goto ja
jc:
	n5 = -1
	goto jd
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e4
	Fj = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(Fj)
	eX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eX
	Np = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Nq
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eX
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Nr
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Ns
	Fn1126(m, b+832, b+560, b+544, b+528)
	a = m.M
	Fk = m.ExcPending
	if Fk != 0 {
		goto a
	}
	goto je
dm:
	n9 = -1
	goto dn
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = e5
	Fo = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(Fo)
	eY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eY
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Nv
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eY
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Nx
	Fn1126(m, b+816, b+496, b+480, b+464)
	a = m.M
	Fp = m.ExcPending
	if Fp != 0 {
		goto a
	}
	goto b
dg:
	oc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if oc == -1 {
		goto b
	}
	od = oc
	g0 = -1
jo:
	ce = g0 + 1
	oe = *(*int32)(unsafe.Add(a, uint32(c+e7+od*24)+16))
	if oe != -1 {
		od = oe
		g0 = ce
		goto jo
	}
	of = 0
	eh = g0 + 2
	ei = of
	g1 = ce
	g2 = ce
jp:
	OM = *(*float64)(unsafe.Add(a, _consts[45]))
	og = base.I32_trunc_sat_f64_u(OM)
	g3 = *(*int32)(unsafe.Add(a, uint32(aw+og)+12))
	if uint32(eh) < 2 {
		goto df
	}
	cf = c + og
	if 4294967292 < uint32(of-ce+ei) {
		ok = g3
		goto jq
	}
	oh = g3
	oi = g2 & -4
jr:
	ej = 24
	Fr = *(*int32)(unsafe.Add(a, uint32(cf+oh*ej)+16))
	Fs = *(*int32)(unsafe.Add(a, uint32(cf+Fr*ej)+16))
	Ft = *(*int32)(unsafe.Add(a, uint32(cf+Fs*ej)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(cf+Ft*ej)+16))
	oj = oi + -4
	if oj != 0 {
		oh = g4
		oi = oj
		goto jr
	}
	if (ce-ei)&3 == 0 {
		op = g4
		goto js
	}
	ok = g4
jq:
	ol = ok
	om = g1 & 3
jt:
	on = *(*int32)(unsafe.Add(a, uint32(cf+ol*24)+16))
	oo = om + -1
	if oo != 0 {
		ol = on
		om = oo
		goto jt
	}
	op = on
js:
	Fn1189(m, b+848, op, e)
	a = m.M
	Fu = m.ExcPending
	if Fu != 0 {
		goto a
	}
	oq = -1
	or = 1
	if or < eh {
		eh = eh + oq
		ei = ei + or
		g1 = g1 + 3
		g2 = g2 + oq
		goto jp
	}
	goto b
cI:
	Fx = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if Fx != 0 {
		goto ju
	}
	ot = 0
jv:
	W = ot
	goto i
cH:
	Fw = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	W = base.B2i32(Fw < 65536)
	goto i
ju:
	ot = 2
	goto jv
h:
	O9 = *(*float64)(unsafe.Add(a, _consts[51]))
	ev = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	uy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uy
	uz = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uz
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = uy
	pX = base.I32_trunc_sat_f64_u(O9)
	Fn2586(m, b+848, pX, b+224)
	a = m.M
	Hr = m.ExcPending
	if Hr != 0 {
		goto a
	}
	Hs = *(*int32)(unsafe.Add(a, uint32(c+pX)))
	bB = base.F64_add(base.F64_convert_i32_u(Hs), float64(-1))
	if base.F64_gt(bB, float64(-2.147483649e+09)) == 0 {
		goto bN
	}
	if base.F64_lt(bB, float64(2.147483648e+09)) == 0 {
		goto bN
	}
	g = base.I32_trunc_sat_f64_s(bB)
jw:
	ew = int32(uint32(ev) >> 16)
	if f != 1 {
		goto jx
	}
	if i != 0 {
		goto bO
	}
	Ht = 0
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	Pa = *(*float64)(unsafe.Add(a, _consts[45]))
	k = ex + ek*24 + base.I32_trunc_sat_f64_u(Pa)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ey + -1 {
	case 0:
		goto jy
	case 1:
		goto jz
	case 2:
		bc = 1
		goto d
	default:
	}
	if ey&251 != 0 {
		goto jA
	}
	l = 0
c:
	if l == 0 {
		goto jB
	}
	qf = b + 848
	HC = 11
	HD = 0
	HE = m.G0
	qg = 16
	hC = HE - qg
	m.G0 = hC
	qh = 1
	Fn1009(m, hC, qh)
	a = m.M
	HF = *(*int32)(unsafe.Add(a, _consts[0]))
	Pe = *(*float64)(unsafe.Add(a, _consts[47]))
	HG = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(HF+base.I32_trunc_sat_f64_u(Pe)+HG))) = uint8(HC)
	uA = 0
	*(*int64)(unsafe.Add(a, uint32(qf))) = uA
	*(*int64)(unsafe.Add(a, uint32(qf)+8)) = uA
	HH = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = HH + qh
	m.G0 = hC + qg
	if el == 0 {
		goto jC
	}
	qi = b + 848
	HI = 0
	HJ = *(*int32)(unsafe.Add(a, _consts[48]))
	HK = m.G0
	qj = 16
	hD = HK - qj
	m.G0 = hD
	qk = 4
	Fn1009(m, hD, qk)
	a = m.M
	HL = *(*int32)(unsafe.Add(a, _consts[0]))
	Pf = *(*float64)(unsafe.Add(a, _consts[47]))
	HM = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(HL+base.I32_trunc_sat_f64_u(Pf)+HM))) = HJ + 8
	uB = 0
	*(*int64)(unsafe.Add(a, uint32(qi))) = uB
	*(*int64)(unsafe.Add(a, uint32(qi)+8)) = uB
	HN = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = HN + qk
	m.G0 = hD + qj
	Fn1012(m, b+848, g)
	a = m.M
	HO = m.ExcPending
	if HO != 0 {
		goto a
	}
bO:
	if ew != 0 {
		qn = b + 848
		HW = 19
		HX = 0
		HY = m.G0
		qo = 16
		hG = HY - qo
		m.G0 = hG
		qp = 1
		Fn1009(m, hG, qp)
		a = m.M
		HZ = *(*int32)(unsafe.Add(a, _consts[0]))
		Ph = *(*float64)(unsafe.Add(a, _consts[47]))
		H0 = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*uint8)(unsafe.Add(a, uint32(HZ+base.I32_trunc_sat_f64_u(Ph)+H0))) = uint8(HW)
		uD = 0
		*(*int64)(unsafe.Add(a, uint32(qn))) = uD
		*(*int64)(unsafe.Add(a, uint32(qn)+8)) = uD
		H1 = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*int32)(unsafe.Add(a, _consts[48])) = H1 + qp
		m.G0 = hG + qo
		qq = b + 848
		qr = ev & 65535
		H2 = 0
		H3 = m.G0
		qs = 16
		hH = H3 - qs
		m.G0 = hH
		qt = 2
		Fn1009(m, hH, qt)
		a = m.M
		uE = 0
		*(*int64)(unsafe.Add(a, uint32(qq))) = uE
		*(*int64)(unsafe.Add(a, uint32(qq)+8)) = uE
		qu = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*int32)(unsafe.Add(a, _consts[48])) = qu + qt
		H4 = *(*int32)(unsafe.Add(a, _consts[0]))
		Pi = *(*float64)(unsafe.Add(a, _consts[47]))
		*(*uint16)(unsafe.Add(a, uint32(qu+(H4+base.I32_trunc_sat_f64_u(Pi))))) = uint16(qr)
		m.G0 = hH + qs
		qv = b + 848
		H5 = qr + ew
		H6 = 0
		H7 = m.G0
		qw = 16
		hI = H7 - qw
		m.G0 = hI
		qx = 2
		Fn1009(m, hI, qx)
		a = m.M
		uF = 0
		*(*int64)(unsafe.Add(a, uint32(qv))) = uF
		*(*int64)(unsafe.Add(a, uint32(qv)+8)) = uF
		qy = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*int32)(unsafe.Add(a, _consts[48])) = qy + qx
		H8 = *(*int32)(unsafe.Add(a, _consts[0]))
		Pj = *(*float64)(unsafe.Add(a, _consts[47]))
		*(*uint16)(unsafe.Add(a, uint32(qy+(H8+base.I32_trunc_sat_f64_u(Pj))))) = uint16(H5)
		m.G0 = hI + qw
	}
	Fn1189(m, b+848, ek, e)
	a = m.M
	H9 = m.ExcPending
	if H9 != 0 {
		goto a
	}
	Fn1416(m, b+848, g)
	a = m.M
	Ia = m.ExcPending
	if Ia != 0 {
		goto a
	}
	goto b
jD:
	o5 = b + 848
	Gg = 10
	Gh = 0
	Gi = m.G0
	o6 = 16
	hf = Gi - o6
	m.G0 = hf
	o7 = 1
	Fn1009(m, hf, o7)
	a = m.M
	Gj = *(*int32)(unsafe.Add(a, _consts[0]))
	OY = *(*float64)(unsafe.Add(a, _consts[47]))
	Gk = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(Gj+base.I32_trunc_sat_f64_u(OY)+Gk))) = uint8(Gg)
	us = 0
	*(*int64)(unsafe.Add(a, uint32(o5))) = us
	*(*int64)(unsafe.Add(a, uint32(o5)+8)) = us
	Gl = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Gl + o7
	m.G0 = hf + o6
	eo = 0
	goto j
cJ:
	oU = 1
	if W != oU {
		goto jD
	}
	oV = b + 848
	FX = 7
	FY = 0
	FZ = m.G0
	oW = 16
	hc = FZ - oW
	m.G0 = hc
	oX = 1
	Fn1009(m, hc, oX)
	a = m.M
	F0 = *(*int32)(unsafe.Add(a, _consts[0]))
	OU = *(*float64)(unsafe.Add(a, _consts[47]))
	F1 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(F0+base.I32_trunc_sat_f64_u(OU)+F1))) = uint8(FX)
	up = 0
	*(*int64)(unsafe.Add(a, uint32(oV))) = up
	*(*int64)(unsafe.Add(a, uint32(oV)+8)) = up
	F2 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = F2 + oX
	m.G0 = hc + oW
	eo = oU
	goto j
bP:
	if en == -1 {
		goto e
	}
	if 65535 < en {
		goto e
	}
	oz = b + 848
	FD = 32
	FE = 0
	FF = m.G0
	oA = 16
	g7 = FF - oA
	m.G0 = g7
	oB = 1
	Fn1009(m, g7, oB)
	a = m.M
	FG = *(*int32)(unsafe.Add(a, _consts[0]))
	OP = *(*float64)(unsafe.Add(a, _consts[47]))
	FH = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(FG+base.I32_trunc_sat_f64_u(OP)+FH))) = uint8(FD)
	uk = 0
	*(*int64)(unsafe.Add(a, uint32(oz))) = uk
	*(*int64)(unsafe.Add(a, uint32(oz)+8)) = uk
	FI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = FI + oB
	m.G0 = g7 + oA
	oC = b + 848
	FJ = 0
	FK = m.G0
	oD = 16
	g8 = FK - oD
	m.G0 = g8
	oE = 1
	Fn1009(m, g8, oE)
	a = m.M
	FL = *(*int32)(unsafe.Add(a, _consts[0]))
	OQ = *(*float64)(unsafe.Add(a, _consts[47]))
	FM = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(FL+base.I32_trunc_sat_f64_u(OQ)+FM))) = uint8(e)
	ul = 0
	*(*int64)(unsafe.Add(a, uint32(oC))) = ul
	*(*int64)(unsafe.Add(a, uint32(oC)+8)) = ul
	FN = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = FN + oE
	m.G0 = g8 + oD
	oF = b + 848
	FO = 0
	FP = m.G0
	oG = 16
	g9 = FP - oG
	m.G0 = g9
	oH = 2
	Fn1009(m, g9, oH)
	a = m.M
	um = 0
	*(*int64)(unsafe.Add(a, uint32(oF))) = um
	*(*int64)(unsafe.Add(a, uint32(oF)+8)) = um
	oI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = oI + oH
	FQ = *(*int32)(unsafe.Add(a, _consts[0]))
	OR = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(oI+(FQ+base.I32_trunc_sat_f64_u(OR))))) = uint16(i)
	m.G0 = g9 + oG
	if f == -1 {
		goto jE
	}
	at = base.F64_convert_i32_s(f)
jF:
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto bQ
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto bQ
	}
	oL = base.I32_trunc_sat_f64_s(at)
jG:
	oM = b + 848
	FR = 0
	FS = m.G0
	oN = 16
	ha = FS - oN
	m.G0 = ha
	oO = 2
	Fn1009(m, ha, oO)
	a = m.M
	un = 0
	*(*int64)(unsafe.Add(a, uint32(oM))) = un
	*(*int64)(unsafe.Add(a, uint32(oM)+8)) = un
	oP = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = oP + oO
	FT = *(*int32)(unsafe.Add(a, _consts[0]))
	OS = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(oP+(FT+base.I32_trunc_sat_f64_u(OS))))) = uint16(oL)
	m.G0 = ha + oN
	oQ = b + 848
	FU = 0
	FV = m.G0
	oR = 16
	hb = FV - oR
	m.G0 = hb
	oS = 2
	Fn1009(m, hb, oS)
	a = m.M
	uo = 0
	*(*int64)(unsafe.Add(a, uint32(oQ))) = uo
	*(*int64)(unsafe.Add(a, uint32(oQ)+8)) = uo
	oT = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = oT + oS
	FW = *(*int32)(unsafe.Add(a, _consts[0]))
	OT = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(oT+(FW+base.I32_trunc_sat_f64_u(OT))))) = uint16(en)
	m.G0 = hb + oR
	goto b
cK:
	OO = *(*float64)(unsafe.Add(a, _consts[46]))
	ox = c + base.I32_trunc_sat_f64_u(OO) + g6<<3
	FB = *(*int32)(unsafe.Add(a, uint32(ox)))
	if FB != 1 {
		goto e
	}
	FC = *(*int32)(unsafe.Add(a, uint32(ox)+4))
	if FC < 1114111 {
		goto jH
	}
	oy = 0
jI:
	en = oy
	goto bP
cL:
	ON = *(*float64)(unsafe.Add(a, _consts[46]))
	em = c + base.I32_trunc_sat_f64_u(ON) + g6<<3
	Fy = *(*int32)(unsafe.Add(a, uint32(em)))
	if Fy != 0 {
		goto e
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(em+12)))
	if Fz < 1114111 {
		goto e
	}
	ov = *(*int32)(unsafe.Add(a, uint32(em)+4))
	FA = *(*int32)(unsafe.Add(a, uint32(em+8)))
	if FA-ov == 2 {
		goto jJ
	}
	ow = -1
jK:
	en = ow
	goto bP
jJ:
	ow = ov + 1
	goto jK
jH:
	oy = -1
	goto jI
bQ:
	if base.F64_lt(at, float64(0)) != 0 {
		goto jL
	}
	oJ = 2147483647
jM:
	if base.F64_ne(at, at) != 0 {
		goto jN
	}
	oK = oJ
jO:
	oL = oK
	goto jG
jE:
	at = float64(65535)
	goto jF
jL:
	oJ = -2147483648
	goto jM
jN:
	oK = 0
	goto jO
cM:
	o2 = b + 848
	Ga = 9
	Gb = 0
	Gc = m.G0
	o3 = 16
	he = Gc - o3
	m.G0 = he
	o4 = 1
	Fn1009(m, he, o4)
	a = m.M
	Gd = *(*int32)(unsafe.Add(a, _consts[0]))
	OX = *(*float64)(unsafe.Add(a, _consts[47]))
	Ge = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(Gd+base.I32_trunc_sat_f64_u(OX)+Ge))) = uint8(Ga)
	ur = 0
	*(*int64)(unsafe.Add(a, uint32(o2))) = ur
	*(*int64)(unsafe.Add(a, uint32(o2)+8)) = ur
	Gf = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Gf + o4
	m.G0 = he + o3
	eo = oY
	goto j
ao:
	Go = Fn2490(m, c9)
	a = m.M
	pa = Go
	goto cQ
cO:
	c9 = base.F64_convert_i32_s(hg)
	goto cP
cS:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[54]))))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(pb<<1)+uint32(_consts[2]))))
	hh = pb * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[3])))
	Gq = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[4])))
	if uint32(Gq) <= uint32(a8) {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[3]))) = a8 + ep
	Gr = 0
	Gs = *(*int32)(unsafe.Add(a, _consts[5]))
	Gt = 254
	*(*uint8)(unsafe.Add(a, uint32(Gs+int32(uint32(a8)>>4)))) = uint8(Gt)
	if ep == Gr {
		cg = a8
		goto k
	}
	Gu = 0
	Gv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Gv+a8, Gu, ep)
	cg = a8
	goto k
jP:
	Gw = Fn2503(m, ep, 0)
	a = m.M
	cg = Gw
	goto k
cT:
	hi = cg
	goto cU
aq:
	GB = Fn2490(m, da)
	a = m.M
	pi = GB
	goto cY
cW:
	da = base.F64_convert_i32_s(hj)
	goto cX
c0:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[54]))))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(pj<<1)+uint32(_consts[2]))))
	hk = pj * 12
	a9 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[3])))
	GD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[4])))
	if uint32(GD) <= uint32(a9) {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[3]))) = a9 + eq
	GE = 0
	GF = *(*int32)(unsafe.Add(a, _consts[5]))
	GG = 254
	*(*uint8)(unsafe.Add(a, uint32(GF+int32(uint32(a9)>>4)))) = uint8(GG)
	if eq == GE {
		ch = a9
		goto l
	}
	GH = 0
	GI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, GI+a9, GH, eq)
	ch = a9
	goto l
jQ:
	GJ = Fn2503(m, eq, 0)
	a = m.M
	ch = GJ
	goto l
c1:
	hl = ch
	goto c2
as:
	if base.F64_lt(au, float64(0)) != 0 {
		goto jR
	}
	po = 2147483647
jS:
	if base.F64_ne(au, au) != 0 {
		goto jT
	}
	pp = po
jU:
	pq = pp
	goto c5
c3:
	au = float64(65535)
	goto c4
jR:
	po = -2147483648
	goto jS
jT:
	pp = 0
	goto jU
at:
	GP = Fn2490(m, db)
	a = m.M
	pt = GP
	goto c9
c7:
	db = base.F64_convert_i32_s(hm)
	goto c8
db:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[54]))))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(pu<<1)+uint32(_consts[2]))))
	hn = pu * 12
	ba = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[3])))
	GR = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[4])))
	if uint32(GR) <= uint32(ba) {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[3]))) = ba + er
	GS = 0
	GT = *(*int32)(unsafe.Add(a, _consts[5]))
	GU = 254
	*(*uint8)(unsafe.Add(a, uint32(GT+int32(uint32(ba)>>4)))) = uint8(GU)
	if er == GS {
		ci = ba
		goto m
	}
	GV = 0
	GW = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, GW+ba, GV, er)
	ci = ba
	goto m
jV:
	GX = Fn2503(m, er, 0)
	a = m.M
	ci = GX
	goto m
dc:
	ho = ci
	goto dd
de:
	if W != 2 {
		goto b
	}
	G6 = 0
	O4 = *(*float64)(unsafe.Add(a, _consts[46]))
	O5 = *(*float64)(unsafe.Add(a, _consts[45]))
	pD = g5 + base.I32_trunc_sat_f64_u(O5)
	hr = *(*int32)(unsafe.Add(a, uint32(pD)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(pD)+4))
	pE = hr + hs
	G7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O4)+pE<<3+-4)))
	if 255 < G7 {
		goto jW
	}
	pF = b + 848
	G8 = 0
	G9 = *(*int32)(unsafe.Add(a, _consts[48]))
	pG = G9 + 32
	ht = *(*int32)(unsafe.Add(a, _consts[49]))
	if pG <= ht {
		goto jX
	}
	if ht != 0 {
		goto jY
	}
	dc = float64(4096)
jZ:
	if base.F64_gt(dc, float64(-2.147483649e+09)) == 0 {
		goto bR
	}
	if base.F64_lt(dc, float64(2.147483648e+09)) == 0 {
		goto bR
	}
	pH = base.I32_trunc_sat_f64_s(dc)
j0:
	aa = pH
j1:
	if aa < pG {
		aa = aa << 1
		goto j1
	}
	if uint32(aa) < 8193 {
		goto j2
	}
	Hb = Fn2503(m, aa, 0)
	a = m.M
	cj = Hb
V:
	pJ = 2147483647
	if uint32(cj) < uint32(pJ) {
		goto j3
	}
	hv = pJ
j4:
	vU = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vU, float64(0)) != 0 {
		goto bS
	}
	Hj = 0
	pK = *(*int32)(unsafe.Add(a, _consts[48]))
	if pK == Hj {
		goto bS
	}
	pL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, pL+hv, pL+base.I32_trunc_sat_f64_u(vU), pK)
bS:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Hk = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(hv)
	*(*int32)(unsafe.Add(a, _consts[49])) = aa
jX:
	ux = 0
	*(*int64)(unsafe.Add(a, uint32(pF)+8)) = ux
	*(*int64)(unsafe.Add(a, uint32(pF))) = ux
	Hl = 0
	O6 = *(*float64)(unsafe.Add(a, _consts[47]))
	et = c + base.I32_trunc_sat_f64_u(O6) + hp
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(et)+24)) = eZ
	*(*int64)(unsafe.Add(a, uint32(et)+16)) = eZ
	*(*int64)(unsafe.Add(a, uint32(et)+8)) = eZ
	*(*int64)(unsafe.Add(a, uint32(et))) = eZ
	Hm = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Hm + 32
	if hr < 1 {
		goto b
	}
	O7 = *(*float64)(unsafe.Add(a, _consts[46]))
	eu = hs
	iM = O7
j5:
	pM = base.I32_trunc_sat_f64_u(iM)
	pN = eu << 3
	pO = *(*int32)(unsafe.Add(a, uint32(c+pM+pN)))
	pP = c + pN
	Hn = *(*int32)(unsafe.Add(a, uint32(pP+pM)+4))
	if Hn < pO {
		vW = iM
		goto j6
	}
	ck = pO
j7:
	O8 = *(*float64)(unsafe.Add(a, _consts[47]))
	pQ = ck>>3 + hp + base.I32_trunc_sat_f64_u(O8)
	pR = 2147483647
	if uint32(pQ) < uint32(pR) {
		goto j8
	}
	pS = pR
j9:
	pT = c + pS
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(pT))))
	pU = 1
	Hp = int32(int64(Ho) | int64(pU<<(uint(ck&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(pT))) = uint8(Hp)
	pV = ck + pU
	if pV < ck {
		goto ka
	}
	hw = pV
kb:
	vV = *(*float64)(unsafe.Add(a, _consts[46]))
	Hq = *(*int32)(unsafe.Add(a, uint32(pP+base.I32_trunc_sat_f64_u(vV))+4))
	if hw <= Hq {
		ck = hw
		goto j7
	}
	vW = vV
j6:
	pW = eu + 1
	if pW < eu {
		goto kc
	}
	hx = pW
kd:
	if hx < pE {
		eu = hx
		iM = vW
		goto j5
	}
	goto b
jW:
	Fn1188(m, b+848, hs, hr)
	a = m.M
	goto b
bR:
	Ha = Fn2490(m, dc)
	a = m.M
	pH = Ha
	goto j0
jY:
	dc = base.F64_convert_i32_s(ht)
	goto jZ
j2:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[54]))))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(pI<<1)+uint32(_consts[2]))))
	hu = pI * 12
	bb = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[3])))
	Hc = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[4])))
	if uint32(Hc) <= uint32(bb) {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[3]))) = bb + es
	Hd = 0
	He = *(*int32)(unsafe.Add(a, _consts[5]))
	Hf = 254
	*(*uint8)(unsafe.Add(a, uint32(He+int32(uint32(bb)>>4)))) = uint8(Hf)
	if es == Hd {
		cj = bb
		goto V
	}
	Hg = 0
	Hh = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Hh+bb, Hg, es)
	cj = bb
	goto V
ke:
	Hi = Fn2503(m, es, 0)
	a = m.M
	cj = Hi
	goto V
j3:
	hv = cj
	goto j4
j8:
	pS = pQ
	goto j9
ka:
	hw = 2147483647
	goto kb
kc:
	hx = 2147483647
	goto kd
bN:
	if base.F64_lt(bB, float64(0)) != 0 {
		goto kf
	}
	pY = 2147483647
kg:
	if base.F64_ne(bB, bB) != 0 {
		goto kh
	}
	pZ = pY
ki:
	g = pZ
	goto jw
kf:
	pY = -2147483648
	goto kg
kh:
	pZ = 0
	goto ki
W:
	Pk = *(*float64)(unsafe.Add(a, _consts[51]))
	uG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uG
	uH = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = uG
	qz = base.I32_trunc_sat_f64_u(Pk)
	Fn2586(m, b+848, qz, b+208)
	a = m.M
	Id = m.ExcPending
	if Id != 0 {
		goto a
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(c+qz)))
	bC = base.F64_add(base.F64_convert_i32_u(Ie), float64(-1))
	if base.F64_gt(bC, float64(-2.147483649e+09)) == 0 {
		goto bT
	}
	if base.F64_lt(bC, float64(2.147483648e+09)) == 0 {
		goto bT
	}
	ab = base.I32_trunc_sat_f64_s(bC)
kj:
	if base.F64_eq(e6, float64(0)) != 0 {
		goto kk
	}
	qC = b + 848
	If = 0
	Ig = *(*int32)(unsafe.Add(a, _consts[48]))
	qD = Ig + 1
	hK = *(*int32)(unsafe.Add(a, _consts[49]))
	if qD <= hK {
		goto kl
	}
	if hK != 0 {
		goto km
	}
	df = float64(4096)
kn:
	if base.F64_gt(df, float64(-2.147483649e+09)) == 0 {
		goto bU
	}
	if base.F64_lt(df, float64(2.147483648e+09)) == 0 {
		goto bU
	}
	qE = base.I32_trunc_sat_f64_s(df)
ko:
	ac = qE
kp:
	if ac < qD {
		ac = ac << 1
		goto kp
	}
	if uint32(ac) < 8193 {
		goto kq
	}
	Ii = Fn2503(m, ac, 0)
	a = m.M
	cl = Ii
X:
	qG = 2147483647
	if uint32(cl) < uint32(qG) {
		goto kr
	}
	hM = qG
ks:
	vY = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vY, float64(0)) != 0 {
		goto bV
	}
	Iq = 0
	qH = *(*int32)(unsafe.Add(a, _consts[48]))
	if qH == Iq {
		goto bV
	}
	qI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, qI+hM, qI+base.I32_trunc_sat_f64_u(vY), qH)
bV:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Ir = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(hM)
	*(*int32)(unsafe.Add(a, _consts[49])) = ac
kl:
	uI = 0
	*(*int64)(unsafe.Add(a, uint32(qC)+8)) = uI
	*(*int64)(unsafe.Add(a, uint32(qC))) = uI
	Is = 0
	Pl = *(*float64)(unsafe.Add(a, _consts[47]))
	It = *(*int32)(unsafe.Add(a, _consts[48]))
	Iu = 15
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pl)+It))) = uint8(Iu)
	qJ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = qJ + 1
	qK = b + 848
	qL = qJ + 3
	hN = *(*int32)(unsafe.Add(a, _consts[49]))
	if qL <= hN {
		goto kt
	}
	if hN != 0 {
		goto ku
	}
	dg = float64(4096)
kv:
	if base.F64_gt(dg, float64(-2.147483649e+09)) == 0 {
		goto bW
	}
	if base.F64_lt(dg, float64(2.147483648e+09)) == 0 {
		goto bW
	}
	qM = base.I32_trunc_sat_f64_s(dg)
kw:
	ad = qM
kx:
	if ad < qL {
		ad = ad << 1
		goto kx
	}
	if uint32(ad) < 8193 {
		goto ky
	}
	Iw = Fn2503(m, ad, 0)
	a = m.M
	cm = Iw
Y:
	qO = 2147483647
	if uint32(cm) < uint32(qO) {
		goto kz
	}
	hP = qO
kA:
	vZ = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(vZ, float64(0)) != 0 {
		goto bX
	}
	IE = 0
	qP = *(*int32)(unsafe.Add(a, _consts[48]))
	if qP == IE {
		goto bX
	}
	qQ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, qQ+hP, qQ+base.I32_trunc_sat_f64_u(vZ), qP)
bX:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	IF = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(hP)
	*(*int32)(unsafe.Add(a, _consts[49])) = ad
kt:
	uJ = 0
	*(*int64)(unsafe.Add(a, uint32(qK)+8)) = uJ
	*(*int64)(unsafe.Add(a, uint32(qK))) = uJ
	IG = 0
	qR = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = qR + 2
	Pm = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(qR+(c+base.I32_trunc_sat_f64_u(Pm))))) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pn = *(*float64)(unsafe.Add(a, _consts[51]))
	qS = base.I32_trunc_sat_f64_u(Pn)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(qS)
	iO = base.F64_convert_i32_s(ab)
	if -1 < ab {
		eD = ab
		goto kB
	}
	if base.F64_gt(iO, float64(0)) != 0 {
		goto kC
	}
	qT = 0
kD:
	eD = qT
kB:
	if 2147483646 < uint32(eD) {
		goto bY
	}
	if base.F64_ne(iO, base.F64_convert_i32_u(eD)) != 0 {
		goto bY
	}
	IH = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(IH)
	uK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = uK
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ny
	Fn2578(m, qS, eD, b+144)
	a = m.M
	II = m.ExcPending
	if II != 0 {
		goto a
	}
kE:
	qU = b + 848
	IL = 0
	IM = *(*int32)(unsafe.Add(a, _consts[48]))
	qV = IM + 1
	hQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if qV <= hQ {
		goto kF
	}
	if hQ != 0 {
		goto kG
	}
	dh = float64(4096)
kH:
	if base.F64_gt(dh, float64(-2.147483649e+09)) == 0 {
		goto bZ
	}
	if base.F64_lt(dh, float64(2.147483648e+09)) == 0 {
		goto bZ
	}
	qW = base.I32_trunc_sat_f64_s(dh)
kI:
	ae = qW
kJ:
	if ae < qV {
		ae = ae << 1
		goto kJ
	}
	if uint32(ae) < 8193 {
		goto kK
	}
	IO = Fn2503(m, ae, 0)
	a = m.M
	cn = IO
Z:
	qY = 2147483647
	if uint32(cn) < uint32(qY) {
		goto kL
	}
	hS = qY
kM:
	v0 = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(v0, float64(0)) != 0 {
		goto b0
	}
	IW = 0
	qZ = *(*int32)(unsafe.Add(a, _consts[48]))
	if qZ == IW {
		goto b0
	}
	q0 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, q0+hS, q0+base.I32_trunc_sat_f64_u(v0), qZ)
b0:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	IX = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(hS)
	*(*int32)(unsafe.Add(a, _consts[49])) = ae
kF:
	uL = 0
	*(*int64)(unsafe.Add(a, uint32(qU)+8)) = uL
	*(*int64)(unsafe.Add(a, uint32(qU))) = uL
	IY = 0
	Po = *(*float64)(unsafe.Add(a, _consts[47]))
	IZ = *(*int32)(unsafe.Add(a, _consts[48]))
	I0 = 16
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Po)+IZ))) = uint8(I0)
	q1 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = q1 + 1
	q2 = b + 848
	q3 = q1 + 3
	hT = *(*int32)(unsafe.Add(a, _consts[49]))
	if q3 <= hT {
		goto kN
	}
	if hT != 0 {
		goto kO
	}
	di = float64(4096)
kP:
	if base.F64_gt(di, float64(-2.147483649e+09)) == 0 {
		goto b1
	}
	if base.F64_lt(di, float64(2.147483648e+09)) == 0 {
		goto b1
	}
	q4 = base.I32_trunc_sat_f64_s(di)
kQ:
	af = q4
kR:
	if af < q3 {
		af = af << 1
		goto kR
	}
	if uint32(af) < 8193 {
		goto kS
	}
	I2 = Fn2503(m, af, 0)
	a = m.M
	co = I2
aa:
	q6 = 2147483647
	if uint32(co) < uint32(q6) {
		goto kT
	}
	hV = q6
kU:
	v1 = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(v1, float64(0)) != 0 {
		goto b2
	}
	Ja = 0
	q7 = *(*int32)(unsafe.Add(a, _consts[48]))
	if q7 == Ja {
		goto b2
	}
	q8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, q8+hV, q8+base.I32_trunc_sat_f64_u(v1), q7)
b2:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Jb = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(hV)
	*(*int32)(unsafe.Add(a, _consts[49])) = af
kN:
	uM = 0
	*(*int64)(unsafe.Add(a, uint32(q2)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(q2))) = uM
	Jc = 0
	q9 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = q9 + 2
	Pp = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(q9+(c+base.I32_trunc_sat_f64_u(Pp))))) = uint16(j)
	ra = b + 848
	Jd = *(*int32)(unsafe.Add(a, _consts[48]))
	rb = Jd + 1
	hW = *(*int32)(unsafe.Add(a, _consts[49]))
	if rb <= hW {
		goto kV
	}
	if hW != 0 {
		goto kW
	}
	dj = float64(4096)
kX:
	if base.F64_gt(dj, float64(-2.147483649e+09)) == 0 {
		goto b3
	}
	if base.F64_lt(dj, float64(2.147483648e+09)) == 0 {
		goto b3
	}
	rc = base.I32_trunc_sat_f64_s(dj)
kY:
	ag = rc
kZ:
	if ag < rb {
		ag = ag << 1
		goto kZ
	}
	if uint32(ag) < 8193 {
		goto k0
	}
	Jf = Fn2503(m, ag, 0)
	a = m.M
	cp = Jf
ab:
	re = 2147483647
	if uint32(cp) < uint32(re) {
		goto k1
	}
	hY = re
k2:
	v2 = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(v2, float64(0)) != 0 {
		goto b4
	}
	Jn = 0
	rf = *(*int32)(unsafe.Add(a, _consts[48]))
	if rf == Jn {
		goto b4
	}
	rg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, rg+hY, rg+base.I32_trunc_sat_f64_u(v2), rf)
b4:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Jo = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(hY)
	*(*int32)(unsafe.Add(a, _consts[49])) = ag
kV:
	uN = 0
	*(*int64)(unsafe.Add(a, uint32(ra)+8)) = uN
	*(*int64)(unsafe.Add(a, uint32(ra))) = uN
	Jp = 0
	Pq = *(*float64)(unsafe.Add(a, _consts[47]))
	Jq = *(*int32)(unsafe.Add(a, _consts[48]))
	rh = 1
	Jr = el ^ rh
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pq)+Jq))) = uint8(Jr)
	ri = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ri + rh
	rj = b + 848
	rk = ri + 3
	hZ = *(*int32)(unsafe.Add(a, _consts[49]))
	if rk <= hZ {
		goto k3
	}
	if hZ != 0 {
		goto k4
	}
	dk = float64(4096)
k5:
	if base.F64_gt(dk, float64(-2.147483649e+09)) == 0 {
		goto b5
	}
	if base.F64_lt(dk, float64(2.147483648e+09)) == 0 {
		goto b5
	}
	rl = base.I32_trunc_sat_f64_s(dk)
k6:
	ah = rl
k7:
	if ah < rk {
		ah = ah << 1
		goto k7
	}
	if uint32(ah) < 8193 {
		goto k8
	}
	Jt = Fn2503(m, ah, 0)
	a = m.M
	cq = Jt
ac:
	rn = 2147483647
	if uint32(cq) < uint32(rn) {
		goto k9
	}
	h1 = rn
la:
	v3 = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(v3, float64(0)) != 0 {
		goto b6
	}
	JB = 0
	ro = *(*int32)(unsafe.Add(a, _consts[48]))
	if ro == JB {
		goto b6
	}
	rp = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, rp+h1, rp+base.I32_trunc_sat_f64_u(v3), ro)
b6:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	JC = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(h1)
	*(*int32)(unsafe.Add(a, _consts[49])) = ah
k3:
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(rj)+8)) = uO
	*(*int64)(unsafe.Add(a, uint32(rj))) = uO
	JD = 0
	rq = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = rq + 2
	Pr = *(*float64)(unsafe.Add(a, _consts[47]))
	rr = 65534
	if i < rr {
		goto lb
	}
	rs = rr
lc:
	*(*uint16)(unsafe.Add(a, uint32(rq+(c+base.I32_trunc_sat_f64_u(Pr))))) = uint16(rs)
	v4 = float64(65535)
	if 65534 < f {
		goto ld
	}
	v5 = base.F64_convert_i32_s(f)
le:
	if f == -1 {
		goto lf
	}
	av = v5
lg:
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto b7
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto b7
	}
	rv = base.I32_trunc_sat_f64_s(av)
lh:
	rw = b + 848
	JE = 0
	JF = *(*int32)(unsafe.Add(a, _consts[48]))
	rx = JF + 2
	h2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if rx <= h2 {
		goto li
	}
	if h2 != 0 {
		goto lj
	}
	dl = float64(4096)
lk:
	if base.F64_gt(dl, float64(-2.147483649e+09)) == 0 {
		goto b8
	}
	if base.F64_lt(dl, float64(2.147483648e+09)) == 0 {
		goto b8
	}
	ry = base.I32_trunc_sat_f64_s(dl)
ll:
	ai = ry
lm:
	if ai < rx {
		ai = ai << 1
		goto lm
	}
	if uint32(ai) < 8193 {
		goto ln
	}
	JH = Fn2503(m, ai, 0)
	a = m.M
	cr = JH
ad:
	rA = 2147483647
	if uint32(cr) < uint32(rA) {
		goto lo
	}
	h4 = rA
lp:
	v6 = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(v6, float64(0)) != 0 {
		goto b9
	}
	JP = 0
	rB = *(*int32)(unsafe.Add(a, _consts[48]))
	if rB == JP {
		goto b9
	}
	rC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, rC+h4, rC+base.I32_trunc_sat_f64_u(v6), rB)
b9:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	JQ = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(h4)
	*(*int32)(unsafe.Add(a, _consts[49])) = ai
li:
	uP = 0
	*(*int64)(unsafe.Add(a, uint32(rw)+8)) = uP
	*(*int64)(unsafe.Add(a, uint32(rw))) = uP
	JR = 0
	Ps = *(*float64)(unsafe.Add(a, _consts[47]))
	rD = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ps)+rD))) = uint16(rv)
	rE = rD + 2
	*(*int32)(unsafe.Add(a, _consts[48])) = rE
	Pt = *(*float64)(unsafe.Add(a, _consts[52]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(rE)
	uQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = uQ
	ND = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ND
	rF = base.I32_trunc_sat_f64_u(Pt)
	Fn2586(m, b+848, rF, b+128)
	a = m.M
	JS = m.ExcPending
	if JS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(g)
	uR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uR
	NE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = NE
	Fn2586(m, b+848, rF, b+112)
	a = m.M
	JT = m.ExcPending
	if JT != 0 {
		goto a
	}
	rG = b + 848
	JU = 0
	JV = *(*int32)(unsafe.Add(a, _consts[48]))
	rH = JV + 4
	h5 = *(*int32)(unsafe.Add(a, _consts[49]))
	if rH <= h5 {
		goto lq
	}
	if h5 != 0 {
		goto lr
	}
	dm = float64(4096)
ls:
	if base.F64_gt(dm, float64(-2.147483649e+09)) == 0 {
		goto ca
	}
	if base.F64_lt(dm, float64(2.147483648e+09)) == 0 {
		goto ca
	}
	rI = base.I32_trunc_sat_f64_s(dm)
lt:
	aj = rI
lu:
	if aj < rH {
		aj = aj << 1
		goto lu
	}
	if uint32(aj) < 8193 {
		goto lv
	}
	JX = Fn2503(m, aj, 0)
	a = m.M
	cs = JX
ae:
	rK = 2147483647
	if uint32(cs) < uint32(rK) {
		goto lw
	}
	h7 = rK
lx:
	v7 = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(v7, float64(0)) != 0 {
		goto cb
	}
	J5 = 0
	rL = *(*int32)(unsafe.Add(a, _consts[48]))
	if rL == J5 {
		goto cb
	}
	rM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, rM+h7, rM+base.I32_trunc_sat_f64_u(v7), rL)
cb:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	J6 = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(h7)
	*(*int32)(unsafe.Add(a, _consts[49])) = aj
lq:
	uS = 0
	*(*int64)(unsafe.Add(a, uint32(rG)+8)) = uS
	*(*int64)(unsafe.Add(a, uint32(rG))) = uS
	J7 = 0
	Pu = *(*float64)(unsafe.Add(a, _consts[47]))
	J8 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pu)+J8))) = J7
	J9 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = J9 + 4
cc:
	if ew == 0 {
		goto ly
	}
	r4 = b + 848
	KB = 0
	KC = *(*int32)(unsafe.Add(a, _consts[48]))
	r5 = KC + 1
	id = *(*int32)(unsafe.Add(a, _consts[49]))
	if r5 <= id {
		goto lz
	}
	if id != 0 {
		goto lA
	}
	dn = float64(4096)
lB:
	if base.F64_gt(dn, float64(-2.147483649e+09)) == 0 {
		goto cd
	}
	if base.F64_lt(dn, float64(2.147483648e+09)) == 0 {
		goto cd
	}
	r6 = base.I32_trunc_sat_f64_s(dn)
lC:
	ak = r6
lD:
	if ak < r5 {
		ak = ak << 1
		goto lD
	}
	if uint32(ak) < 8193 {
		goto lE
	}
	KE = Fn2503(m, ak, 0)
	a = m.M
	ct = KE
af:
	r8 = 2147483647
	if uint32(ct) < uint32(r8) {
		goto lF
	}
	ig = r8
lG:
	v8 = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(v8, float64(0)) != 0 {
		goto ce
	}
	KM = 0
	r9 = *(*int32)(unsafe.Add(a, _consts[48]))
	if r9 == KM {
		goto ce
	}
	sa = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, sa+ig, sa+base.I32_trunc_sat_f64_u(v8), r9)
ce:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	KN = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(ig)
	*(*int32)(unsafe.Add(a, _consts[49])) = ak
lz:
	uY = 0
	*(*int64)(unsafe.Add(a, uint32(r4)+8)) = uY
	*(*int64)(unsafe.Add(a, uint32(r4))) = uY
	KO = 0
	PA = *(*float64)(unsafe.Add(a, _consts[47]))
	KP = *(*int32)(unsafe.Add(a, _consts[48]))
	KQ = 19
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PA)+KP))) = uint8(KQ)
	sb = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = sb + 1
	sc = b + 848
	sd = sb + 3
	ih = *(*int32)(unsafe.Add(a, _consts[49]))
	if sd <= ih {
		goto lH
	}
	if ih != 0 {
		goto lI
	}
	do = float64(4096)
lJ:
	if base.F64_gt(do, float64(-2.147483649e+09)) == 0 {
		goto cf
	}
	if base.F64_lt(do, float64(2.147483648e+09)) == 0 {
		goto cf
	}
	se = base.I32_trunc_sat_f64_s(do)
lK:
	al = se
lL:
	if al < sd {
		al = al << 1
		goto lL
	}
	if uint32(al) < 8193 {
		goto lM
	}
	KS = Fn2503(m, al, 0)
	a = m.M
	cu = KS
ag:
	sg = 2147483647
	if uint32(cu) < uint32(sg) {
		goto lN
	}
	ij = sg
lO:
	v9 = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(v9, float64(0)) != 0 {
		goto cg
	}
	K0 = 0
	sh = *(*int32)(unsafe.Add(a, _consts[48]))
	if sh == K0 {
		goto cg
	}
	si = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, si+ij, si+base.I32_trunc_sat_f64_u(v9), sh)
cg:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	K1 = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(ij)
	*(*int32)(unsafe.Add(a, _consts[49])) = al
lH:
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(sc)+8)) = uZ
	*(*int64)(unsafe.Add(a, uint32(sc))) = uZ
	K2 = 0
	sj = *(*int32)(unsafe.Add(a, _consts[48]))
	sk = 2
	*(*int32)(unsafe.Add(a, _consts[48])) = sj + sk
	PB = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(sj+(c+base.I32_trunc_sat_f64_u(PB))))) = uint16(ev)
	sl = b + 848
	K3 = *(*int32)(unsafe.Add(a, _consts[48]))
	sm = K3 + sk
	ik = *(*int32)(unsafe.Add(a, _consts[49]))
	if sm <= ik {
		goto lP
	}
	if ik != 0 {
		goto lQ
	}
	dp = float64(4096)
lR:
	if base.F64_gt(dp, float64(-2.147483649e+09)) == 0 {
		goto ch
	}
	if base.F64_lt(dp, float64(2.147483648e+09)) == 0 {
		goto ch
	}
	sn = base.I32_trunc_sat_f64_s(dp)
lS:
	am = sn
lT:
	if am < sm {
		am = am << 1
		goto lT
	}
	if uint32(am) < 8193 {
		goto lU
	}
	K5 = Fn2503(m, am, 0)
	a = m.M
	cv = K5
ah:
	sp = 2147483647
	if uint32(cv) < uint32(sp) {
		goto lV
	}
	im = sp
lW:
	wa = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(wa, float64(0)) != 0 {
		goto ci
	}
	Ld = 0
	sq = *(*int32)(unsafe.Add(a, _consts[48]))
	if sq == Ld {
		goto ci
	}
	sr = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, sr+im, sr+base.I32_trunc_sat_f64_u(wa), sq)
ci:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Le = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(im)
	*(*int32)(unsafe.Add(a, _consts[49])) = am
lP:
	u0 = 0
	*(*int64)(unsafe.Add(a, uint32(sl)+8)) = u0
	*(*int64)(unsafe.Add(a, uint32(sl))) = u0
	Lf = 0
	ss = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ss + 2
	PC = *(*float64)(unsafe.Add(a, _consts[47]))
	Lg = ew + ev
	*(*uint16)(unsafe.Add(a, uint32(ss+(c+base.I32_trunc_sat_f64_u(PC))))) = uint16(Lg)
ly:
	Fn1189(m, b+848, ek, e)
	a = m.M
	Lh = m.ExcPending
	if Lh != 0 {
		goto a
	}
	if base.F64_eq(e6, float64(0)) != 0 {
		goto lX
	}
	st = b + 848
	Li = 0
	Lj = *(*int32)(unsafe.Add(a, _consts[48]))
	su = Lj + 1
	in = *(*int32)(unsafe.Add(a, _consts[49]))
	if su <= in {
		goto lY
	}
	if in != 0 {
		goto lZ
	}
	dq = float64(4096)
l0:
	if base.F64_gt(dq, float64(-2.147483649e+09)) == 0 {
		goto cj
	}
	if base.F64_lt(dq, float64(2.147483648e+09)) == 0 {
		goto cj
	}
	sv = base.I32_trunc_sat_f64_s(dq)
l1:
	an = sv
l2:
	if an < su {
		an = an << 1
		goto l2
	}
	if uint32(an) < 8193 {
		goto l3
	}
	Ll = Fn2503(m, an, 0)
	a = m.M
	cw = Ll
ai:
	sx = 2147483647
	if uint32(cw) < uint32(sx) {
		goto l4
	}
	ip = sx
l5:
	wb = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(wb, float64(0)) != 0 {
		goto ck
	}
	Lt = 0
	sy = *(*int32)(unsafe.Add(a, _consts[48]))
	if sy == Lt {
		goto ck
	}
	sz = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, sz+ip, sz+base.I32_trunc_sat_f64_u(wb), sy)
ck:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Lu = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(ip)
	*(*int32)(unsafe.Add(a, _consts[49])) = an
lY:
	u1 = 0
	*(*int64)(unsafe.Add(a, uint32(st)+8)) = u1
	*(*int64)(unsafe.Add(a, uint32(st))) = u1
	Lv = 0
	PD = *(*float64)(unsafe.Add(a, _consts[47]))
	Lw = *(*int32)(unsafe.Add(a, _consts[48]))
	Lx = 17
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PD)+Lw))) = uint8(Lx)
	sA = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = sA + 1
	sB = b + 848
	sC = sA + 3
	iq = *(*int32)(unsafe.Add(a, _consts[49]))
	if sC <= iq {
		goto l6
	}
	if iq != 0 {
		goto l7
	}
	dr = float64(4096)
l8:
	if base.F64_gt(dr, float64(-2.147483649e+09)) == 0 {
		goto cl
	}
	if base.F64_lt(dr, float64(2.147483648e+09)) == 0 {
		goto cl
	}
	sD = base.I32_trunc_sat_f64_s(dr)
l9:
	ao = sD
ma:
	if ao < sC {
		ao = ao << 1
		goto ma
	}
	if uint32(ao) < 8193 {
		goto mb
	}
	Lz = Fn2503(m, ao, 0)
	a = m.M
	cx = Lz
aj:
	sF = 2147483647
	if uint32(cx) < uint32(sF) {
		goto mc
	}
	is = sF
md:
	wc = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(wc, float64(0)) != 0 {
		goto cm
	}
	LH = 0
	sG = *(*int32)(unsafe.Add(a, _consts[48]))
	if sG == LH {
		goto cm
	}
	sH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, sH+is, sH+base.I32_trunc_sat_f64_u(wc), sG)
cm:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	LI = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(is)
	*(*int32)(unsafe.Add(a, _consts[49])) = ao
l6:
	u2 = 0
	*(*int64)(unsafe.Add(a, uint32(sB)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(sB))) = u2
	LJ = 0
	sI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = sI + 2
	PE = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(sI+(c+base.I32_trunc_sat_f64_u(PE))))) = uint16(j)
	sJ = b + 848
	LK = *(*int32)(unsafe.Add(a, _consts[48]))
	sK = LK + 1
	it = *(*int32)(unsafe.Add(a, _consts[49]))
	if sK <= it {
		goto me
	}
	if it != 0 {
		goto mf
	}
	ds = float64(4096)
mg:
	if base.F64_gt(ds, float64(-2.147483649e+09)) == 0 {
		goto cn
	}
	if base.F64_lt(ds, float64(2.147483648e+09)) == 0 {
		goto cn
	}
	sL = base.I32_trunc_sat_f64_s(ds)
mh:
	ap = sL
mi:
	if ap < sK {
		ap = ap << 1
		goto mi
	}
	if uint32(ap) < 8193 {
		goto mj
	}
	LM = Fn2503(m, ap, 0)
	a = m.M
	cy = LM
ak:
	sN = 2147483647
	if uint32(cy) < uint32(sN) {
		goto mk
	}
	iv = sN
ml:
	wd = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(wd, float64(0)) != 0 {
		goto co
	}
	LU = 0
	sO = *(*int32)(unsafe.Add(a, _consts[48]))
	if sO == LU {
		goto co
	}
	sP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, sP+iv, sP+base.I32_trunc_sat_f64_u(wd), sO)
co:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	LV = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(iv)
	*(*int32)(unsafe.Add(a, _consts[49])) = ap
me:
	u3 = 0
	*(*int64)(unsafe.Add(a, uint32(sJ)+8)) = u3
	*(*int64)(unsafe.Add(a, uint32(sJ))) = u3
	LW = 0
	PF = *(*float64)(unsafe.Add(a, _consts[47]))
	LX = *(*int32)(unsafe.Add(a, _consts[48]))
	LY = 30
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PF)+LX))) = uint8(LY)
	sQ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = sQ + 1
	sR = b + 848
	sS = sQ + 3
	iw = *(*int32)(unsafe.Add(a, _consts[49]))
	if sS <= iw {
		goto mm
	}
	if iw != 0 {
		goto mn
	}
	dt = float64(4096)
mo:
	if base.F64_gt(dt, float64(-2.147483649e+09)) == 0 {
		goto cp
	}
	if base.F64_lt(dt, float64(2.147483648e+09)) == 0 {
		goto cp
	}
	sT = base.I32_trunc_sat_f64_s(dt)
mp:
	aq = sT
mq:
	if aq < sS {
		aq = aq << 1
		goto mq
	}
	if uint32(aq) < 8193 {
		goto mr
	}
	L0 = Fn2503(m, aq, 0)
	a = m.M
	cz = L0
al:
	sV = 2147483647
	if uint32(cz) < uint32(sV) {
		goto ms
	}
	iy = sV
mt:
	we = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(we, float64(0)) != 0 {
		goto cq
	}
	Mg = 0
	sW = *(*int32)(unsafe.Add(a, _consts[48]))
	if sW == Mg {
		goto cq
	}
	sX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, sX+iy, sX+base.I32_trunc_sat_f64_u(we), sW)
cq:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Mh = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(iy)
	*(*int32)(unsafe.Add(a, _consts[49])) = aq
mm:
	u4 = 0
	*(*int64)(unsafe.Add(a, uint32(sR)+8)) = u4
	*(*int64)(unsafe.Add(a, uint32(sR))) = u4
	Mi = 0
	sY = *(*int32)(unsafe.Add(a, _consts[48]))
	sZ = 2
	*(*int32)(unsafe.Add(a, _consts[48])) = sY + sZ
	PG = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(sY+(c+base.I32_trunc_sat_f64_u(PG))))) = uint16(j)
	s0 = b + 848
	Mj = *(*int32)(unsafe.Add(a, _consts[48]))
	s1 = Mj + sZ
	iz = *(*int32)(unsafe.Add(a, _consts[49]))
	if s1 <= iz {
		goto mu
	}
	if iz != 0 {
		goto mv
	}
	du = float64(4096)
mw:
	if base.F64_gt(du, float64(-2.147483649e+09)) == 0 {
		goto cr
	}
	if base.F64_lt(du, float64(2.147483648e+09)) == 0 {
		goto cr
	}
	s2 = base.I32_trunc_sat_f64_s(du)
mx:
	ar = s2
my:
	if ar < s1 {
		ar = ar << 1
		goto my
	}
	if uint32(ar) < 8193 {
		goto mz
	}
	Ml = Fn2503(m, ar, 0)
	a = m.M
	cA = Ml
am:
	s4 = 2147483647
	if uint32(cA) < uint32(s4) {
		goto mA
	}
	iB = s4
mB:
	wf = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(wf, float64(0)) != 0 {
		goto cs
	}
	Mt = 0
	s5 = *(*int32)(unsafe.Add(a, _consts[48]))
	if s5 == Mt {
		goto cs
	}
	s6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, s6+iB, s6+base.I32_trunc_sat_f64_u(wf), s5)
cs:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	Mu = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(iB)
	*(*int32)(unsafe.Add(a, _consts[49])) = ar
mu:
	u5 = 0
	*(*int64)(unsafe.Add(a, uint32(s0)+8)) = u5
	*(*int64)(unsafe.Add(a, uint32(s0))) = u5
	Mv = 0
	PH = *(*float64)(unsafe.Add(a, _consts[47]))
	s7 = *(*int32)(unsafe.Add(a, _consts[48]))
	s8 = 65534
	if i < s8 {
		goto mC
	}
	s9 = s8
mD:
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PH)+s7))) = uint16(s9)
	Mw = 0
	ta = s7 + 2
	*(*int32)(unsafe.Add(a, _consts[48])) = ta
	PI = *(*float64)(unsafe.Add(a, _consts[52]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(ta)
	u6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u6
	NF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = NF
	tb = base.I32_trunc_sat_f64_u(PI)
	Fn2586(m, b+848, tb, b+96)
	a = m.M
	Mx = m.ExcPending
	if Mx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(ab)
	u7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u7
	NG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = NG
	Fn2586(m, b+848, tb, b+80)
	a = m.M
	My = m.ExcPending
	if My != 0 {
		goto a
	}
	tc = b + 848
	Mz = 0
	MA = *(*int32)(unsafe.Add(a, _consts[48]))
	td = MA + 4
	iC = *(*int32)(unsafe.Add(a, _consts[49]))
	if td <= iC {
		goto mE
	}
	if iC != 0 {
		goto mF
	}
	dv = float64(4096)
mG:
	if base.F64_gt(dv, float64(-2.147483649e+09)) == 0 {
		goto ct
	}
	if base.F64_lt(dv, float64(2.147483648e+09)) == 0 {
		goto ct
	}
	te = base.I32_trunc_sat_f64_s(dv)
mH:
	as = te
mI:
	if as < td {
		as = as << 1
		goto mI
	}
	if uint32(as) < 8193 {
		goto mJ
	}
	MC = Fn2503(m, as, 0)
	a = m.M
	cB = MC
an:
	tg = 2147483647
	if uint32(cB) < uint32(tg) {
		goto mK
	}
	iE = tg
mL:
	wg = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(wg, float64(0)) != 0 {
		goto cu
	}
	MK = 0
	th = *(*int32)(unsafe.Add(a, _consts[48]))
	if th == MK {
		goto cu
	}
	ti = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ti+iE, ti+base.I32_trunc_sat_f64_u(wg), th)
cu:
	*(*int64)(unsafe.Add(a, _consts[50])) = 195
	ML = 0
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(iE)
	*(*int32)(unsafe.Add(a, _consts[49])) = as
mE:
	u8 = 0
	*(*int64)(unsafe.Add(a, uint32(tc)+8)) = u8
	*(*int64)(unsafe.Add(a, uint32(tc))) = u8
	MM = 0
	PJ = *(*float64)(unsafe.Add(a, _consts[47]))
	MN = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PJ)+MN))) = MM
	MO = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = MO + 4
mM:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	PM = *(*float64)(unsafe.Add(a, _consts[51]))
	tr = base.I32_trunc_sat_f64_u(PM)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(tr)
	iP = base.F64_convert_i32_s(g)
	if -1 < g {
		eT = g
		goto mN
	}
	if base.F64_gt(iP, float64(0)) != 0 {
		goto mO
	}
	ts = 0
mP:
	eT = ts
mN:
	if 2147483646 < uint32(eT) {
		goto cv
	}
	if base.F64_ne(iP, base.F64_convert_i32_u(eT)) != 0 {
		goto cv
	}
	MZ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(MZ)
	vb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vb
	NH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = NH
	Fn2578(m, tr, eT, b+16)
	a = m.M
	M0 = m.ExcPending
	if M0 != 0 {
		goto a
	}
	goto b
jx:
	Ic = 0
	eA = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = eA + 1
	if 65535 < eA {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if 0 < i {
		goto mQ
	}
	de = float64(0)
mR:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = de
	vX = float64(0)
	if base.F64_gt(de, vX)|base.F64_lt(de, vX) != 0 {
		j = eA
		e6 = de
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if f != -1 {
		goto mS
	}
	iN = float64(0)
mT:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = iN
	j = eA
	e6 = iN
	goto W
jB:
	Ib = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = hJ + 1
	if hJ < 65536 {
		j = hJ
		e6 = float64(0)
		goto W
	}
	goto av
d:
	l = bc
	goto c
jz:
	Hv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if Hv != 0 {
		goto mU
	}
	l = 65535
	goto c
jy:
	Hu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 65535 < Hu {
		goto mV
	}
	p0 = 1
mW:
	l = p0
	goto c
mV:
	p0 = 2
	goto mW
mU:
	Pb = *(*float64)(unsafe.Add(a, _consts[46]))
	Hw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Hx = *(*int32)(unsafe.Add(a, uint32(ex+base.I32_trunc_sat_f64_u(Pb)+Hw<<3)))
	if 65535 < Hx {
		goto mX
	}
	p1 = 1
mY:
	l = p1
	goto c
mX:
	p1 = 2
	goto mY
jA:
	if ey&253 == 5 {
		l = 0
		goto c
	}
	switch ey + -6 {
	case 0, 3:
		goto mZ
	default:
		bc = 0
		goto d
	case 2:
		goto m0
	case 4:
	}
	qa = 0
	qb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if qb == qa {
		bc = qa
		goto d
	}
	HA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	HB = Fn1190(m, HA)
	a = m.M
	qc = HB * qb
	qd = 65535
	if qc < qd {
		goto m1
	}
	qe = qd
m2:
	bc = qe
	goto d
mZ:
	p5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p5 == -1 {
		bc = 0
		goto d
	}
	hA = p5
	p6 = 0
m3:
	Hz = Fn1190(m, hA)
	a = m.M
	p7 = Hz + p6
	p8 = 65535
	if p7 < p8 {
		goto m4
	}
	hB = p8
m5:
	Pd = *(*float64)(unsafe.Add(a, _consts[45]))
	p9 = *(*int32)(unsafe.Add(a, uint32(ex+hA*24+base.I32_trunc_sat_f64_u(Pd))+16))
	if p9 != -1 {
		hA = p9
		p6 = hB
		goto m3
	}
	bc = hB
	goto d
m0:
	p2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p2 == -1 {
		goto cw
	}
	hy = p2
	hz = 65535
m6:
	p3 = Fn1190(m, hy)
	a = m.M
	if p3 < hz {
		goto m7
	}
	ez = hz
m8:
	Pc = *(*float64)(unsafe.Add(a, _consts[45]))
	p4 = *(*int32)(unsafe.Add(a, uint32(ex+hy*24+base.I32_trunc_sat_f64_u(Pc))+16))
	if p4 != -1 {
		hy = p4
		hz = ez
		goto m6
	}
	if ez == 65535 {
		goto cw
	}
	dd = base.F64_convert_i32_s(ez)
m9:
	if base.F64_gt(dd, float64(-2.147483649e+09)) == 0 {
		goto cx
	}
	if base.F64_lt(dd, float64(2.147483648e+09)) == 0 {
		goto cx
	}
	l = base.I32_trunc_sat_f64_s(dd)
	goto c
cw:
	dd = float64(0)
	goto m9
m7:
	ez = p3
	goto m8
cx:
	Hy = Fn2490(m, dd)
	a = m.M
	l = Hy
	goto c
m4:
	hB = p7
	goto m5
m1:
	qe = qc
	goto m2
jC:
	Fn1012(m, b+848, g)
	a = m.M
	HP = m.ExcPending
	if HP != 0 {
		goto a
	}
	ql = b + 848
	HQ = 0
	HR = *(*int32)(unsafe.Add(a, _consts[48]))
	hE = 4
	HS = m.G0
	qm = 16
	hF = HS - qm
	m.G0 = hF
	Fn1009(m, hF, hE)
	a = m.M
	HT = *(*int32)(unsafe.Add(a, _consts[0]))
	Pg = *(*float64)(unsafe.Add(a, _consts[47]))
	HU = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(HT+base.I32_trunc_sat_f64_u(Pg)+HU))) = HR + hE
	uC = 0
	*(*int64)(unsafe.Add(a, uint32(ql))) = uC
	*(*int64)(unsafe.Add(a, uint32(ql)+8)) = uC
	HV = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = HV + hE
	m.G0 = hF + qm
	goto bO
mQ:
	de = float64(1)
	goto mR
mS:
	iN = float64(1)
	goto mT
bT:
	if base.F64_lt(bC, float64(0)) != 0 {
		goto na
	}
	qA = 2147483647
nb:
	if base.F64_ne(bC, bC) != 0 {
		goto nc
	}
	qB = qA
nd:
	ab = qB
	goto kj
na:
	qA = -2147483648
	goto nb
nc:
	qB = 0
	goto nd
kk:
	Fn1416(m, b+784, ab)
	a = m.M
	Ka = m.ExcPending
	if Ka != 0 {
		goto a
	}
	if el == 0 {
		goto ne
	}
	rN = b + 848
	Kb = 13
	Kc = 0
	Kd = m.G0
	rO = 16
	h8 = Kd - rO
	m.G0 = h8
	rP = 1
	Fn1009(m, h8, rP)
	a = m.M
	Ke = *(*int32)(unsafe.Add(a, _consts[0]))
	Pv = *(*float64)(unsafe.Add(a, _consts[47]))
	Kf = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(Ke+base.I32_trunc_sat_f64_u(Pv)+Kf))) = uint8(Kb)
	uT = 0
	*(*int64)(unsafe.Add(a, uint32(rN))) = uT
	*(*int64)(unsafe.Add(a, uint32(rN)+8)) = uT
	Kg = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Kg + rP
	m.G0 = h8 + rO
	rQ = b + 848
	Kh = 0
	Ki = m.G0
	rR = 16
	h9 = Ki - rR
	m.G0 = h9
	rS = 2
	Fn1009(m, h9, rS)
	a = m.M
	uU = 0
	*(*int64)(unsafe.Add(a, uint32(rQ))) = uU
	*(*int64)(unsafe.Add(a, uint32(rQ)+8)) = uU
	rT = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = rT + rS
	Kj = *(*int32)(unsafe.Add(a, _consts[0]))
	Pw = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(rT+(Kj+base.I32_trunc_sat_f64_u(Pw))))) = uint16(j)
	m.G0 = h9 + rR
	rU = b + 848
	Kk = 0
	Kl = *(*int32)(unsafe.Add(a, _consts[48]))
	Km = m.G0
	rV = 16
	ia = Km - rV
	m.G0 = ia
	rW = 4
	Fn1009(m, ia, rW)
	a = m.M
	Kn = *(*int32)(unsafe.Add(a, _consts[0]))
	Px = *(*float64)(unsafe.Add(a, _consts[47]))
	Ko = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(Kn+base.I32_trunc_sat_f64_u(Px)+Ko))) = Kl + 8
	uV = 0
	*(*int64)(unsafe.Add(a, uint32(rU))) = uV
	*(*int64)(unsafe.Add(a, uint32(rU)+8)) = uV
	Kp = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Kp + rW
	m.G0 = ia + rV
	Fn1012(m, b+848, g)
	a = m.M
	Kq = m.ExcPending
	if Kq != 0 {
		goto a
	}
	goto cc
bU:
	Ih = Fn2490(m, df)
	a = m.M
	qE = Ih
	goto ko
km:
	df = base.F64_convert_i32_s(hK)
	goto kn
kq:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[54]))))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(qF<<1)+uint32(_consts[2]))))
	hL = qF * 12
	bd = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[3])))
	Ij = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[4])))
	if uint32(Ij) <= uint32(bd) {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[3]))) = bd + eB
	Ik = 0
	Il = *(*int32)(unsafe.Add(a, _consts[5]))
	Im = 254
	*(*uint8)(unsafe.Add(a, uint32(Il+int32(uint32(bd)>>4)))) = uint8(Im)
	if eB == Ik {
		cl = bd
		goto X
	}
	In = 0
	Io = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Io+bd, In, eB)
	cl = bd
	goto X
nf:
	Ip = Fn2503(m, eB, 0)
	a = m.M
	cl = Ip
	goto X
kr:
	hM = cl
	goto ks
bW:
	Iv = Fn2490(m, dg)
	a = m.M
	qM = Iv
	goto kw
ku:
	dg = base.F64_convert_i32_s(hN)
	goto kv
ky:
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[54]))))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(qN<<1)+uint32(_consts[2]))))
	hO = qN * 12
	be = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[3])))
	Ix = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[4])))
	if uint32(Ix) <= uint32(be) {
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[3]))) = be + eC
	Iy = 0
	Iz = *(*int32)(unsafe.Add(a, _consts[5]))
	IA = 254
	*(*uint8)(unsafe.Add(a, uint32(Iz+int32(uint32(be)>>4)))) = uint8(IA)
	if eC == Iy {
		cm = be
		goto Y
	}
	IB = 0
	IC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, IC+be, IB, eC)
	cm = be
	goto Y
ng:
	ID = Fn2503(m, eC, 0)
	a = m.M
	cm = ID
	goto Y
kz:
	hP = cm
	goto kA
kC:
	qT = -1
	goto kD
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = iO
	IJ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(IJ)
	e0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e0
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Nz
	NA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = NA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e0
	NB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = NC
	Fn1126(m, b+832, b+192, b+176, b+160)
	a = m.M
	IK = m.ExcPending
	if IK != 0 {
		goto a
	}
	goto kE
bZ:
	IN = Fn2490(m, dh)
	a = m.M
	qW = IN
	goto kI
kG:
	dh = base.F64_convert_i32_s(hQ)
	goto kH
kK:
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+7)>>3))+uint32(_consts[54]))))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(qX<<1)+uint32(_consts[2]))))
	hR = qX * 12
	bf = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[3])))
	IP = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[4])))
	if uint32(IP) <= uint32(bf) {
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[3]))) = bf + eE
	IQ = 0
	IR = *(*int32)(unsafe.Add(a, _consts[5]))
	IS = 254
	*(*uint8)(unsafe.Add(a, uint32(IR+int32(uint32(bf)>>4)))) = uint8(IS)
	if eE == IQ {
		cn = bf
		goto Z
	}
	IT = 0
	IU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, IU+bf, IT, eE)
	cn = bf
	goto Z
nh:
	IV = Fn2503(m, eE, 0)
	a = m.M
	cn = IV
	goto Z
kL:
	hS = cn
	goto kM
b1:
	I1 = Fn2490(m, di)
	a = m.M
	q4 = I1
	goto kQ
kO:
	di = base.F64_convert_i32_s(hT)
	goto kP
kS:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+7)>>3))+uint32(_consts[54]))))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(q5<<1)+uint32(_consts[2]))))
	hU = q5 * 12
	bg = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[3])))
	I3 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[4])))
	if uint32(I3) <= uint32(bg) {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[3]))) = bg + eF
	I4 = 0
	I5 = *(*int32)(unsafe.Add(a, _consts[5]))
	I6 = 254
	*(*uint8)(unsafe.Add(a, uint32(I5+int32(uint32(bg)>>4)))) = uint8(I6)
	if eF == I4 {
		co = bg
		goto aa
	}
	I7 = 0
	I8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, I8+bg, I7, eF)
	co = bg
	goto aa
ni:
	I9 = Fn2503(m, eF, 0)
	a = m.M
	co = I9
	goto aa
kT:
	hV = co
	goto kU
b3:
	Je = Fn2490(m, dj)
	a = m.M
	rc = Je
	goto kY
kW:
	dj = base.F64_convert_i32_s(hW)
	goto kX
k0:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag+7)>>3))+uint32(_consts[54]))))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(rd<<1)+uint32(_consts[2]))))
	hX = rd * 12
	bh = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[3])))
	Jg = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[4])))
	if uint32(Jg) <= uint32(bh) {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[3]))) = bh + eG
	Jh = 0
	Ji = *(*int32)(unsafe.Add(a, _consts[5]))
	Jj = 254
	*(*uint8)(unsafe.Add(a, uint32(Ji+int32(uint32(bh)>>4)))) = uint8(Jj)
	if eG == Jh {
		cp = bh
		goto ab
	}
	Jk = 0
	Jl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Jl+bh, Jk, eG)
	cp = bh
	goto ab
nj:
	Jm = Fn2503(m, eG, 0)
	a = m.M
	cp = Jm
	goto ab
k1:
	hY = cp
	goto k2
b5:
	Js = Fn2490(m, dk)
	a = m.M
	rl = Js
	goto k6
k4:
	dk = base.F64_convert_i32_s(hZ)
	goto k5
k8:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah+7)>>3))+uint32(_consts[54]))))
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(rm<<1)+uint32(_consts[2]))))
	h0 = rm * 12
	bi = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[3])))
	Ju = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[4])))
	if uint32(Ju) <= uint32(bi) {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[3]))) = bi + eH
	Jv = 0
	Jw = *(*int32)(unsafe.Add(a, _consts[5]))
	Jx = 254
	*(*uint8)(unsafe.Add(a, uint32(Jw+int32(uint32(bi)>>4)))) = uint8(Jx)
	if eH == Jv {
		cq = bi
		goto ac
	}
	Jy = 0
	Jz = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Jz+bi, Jy, eH)
	cq = bi
	goto ac
nk:
	JA = Fn2503(m, eH, 0)
	a = m.M
	cq = JA
	goto ac
k9:
	h1 = cq
	goto la
lb:
	rs = i
	goto lc
b7:
	if base.F64_lt(av, float64(0)) != 0 {
		goto nl
	}
	rt = 2147483647
nm:
	if base.F64_ne(av, av) != 0 {
		goto nn
	}
	ru = rt
no:
	rv = ru
	goto lh
ld:
	v5 = v4
	goto le
lf:
	av = v4
	goto lg
nl:
	rt = -2147483648
	goto nm
nn:
	ru = 0
	goto no
b8:
	JG = Fn2490(m, dl)
	a = m.M
	ry = JG
	goto ll
lj:
	dl = base.F64_convert_i32_s(h2)
	goto lk
ln:
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[54]))))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(rz<<1)+uint32(_consts[2]))))
	h3 = rz * 12
	bj = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[3])))
	JI = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[4])))
	if uint32(JI) <= uint32(bj) {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[3]))) = bj + eI
	JJ = 0
	JK = *(*int32)(unsafe.Add(a, _consts[5]))
	JL = 254
	*(*uint8)(unsafe.Add(a, uint32(JK+int32(uint32(bj)>>4)))) = uint8(JL)
	if eI == JJ {
		cr = bj
		goto ad
	}
	JM = 0
	JN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, JN+bj, JM, eI)
	cr = bj
	goto ad
np:
	JO = Fn2503(m, eI, 0)
	a = m.M
	cr = JO
	goto ad
lo:
	h4 = cr
	goto lp
ca:
	JW = Fn2490(m, dm)
	a = m.M
	rI = JW
	goto lt
lr:
	dm = base.F64_convert_i32_s(h5)
	goto ls
lv:
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+7)>>3))+uint32(_consts[54]))))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(rJ<<1)+uint32(_consts[2]))))
	h6 = rJ * 12
	bk = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[3])))
	JY = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[4])))
	if uint32(JY) <= uint32(bk) {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[3]))) = bk + eJ
	JZ = 0
	J0 = *(*int32)(unsafe.Add(a, _consts[5]))
	J1 = 254
	*(*uint8)(unsafe.Add(a, uint32(J0+int32(uint32(bk)>>4)))) = uint8(J1)
	if eJ == JZ {
		cs = bk
		goto ae
	}
	J2 = 0
	J3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, J3+bk, J2, eJ)
	cs = bk
	goto ae
nq:
	J4 = Fn2503(m, eJ, 0)
	a = m.M
	cs = J4
	goto ae
lw:
	h7 = cs
	goto lx
ne:
	rX = b + 848
	Kr = 31
	Ks = 0
	Kt = m.G0
	rY = 16
	ib = Kt - rY
	m.G0 = ib
	rZ = 1
	Fn1009(m, ib, rZ)
	a = m.M
	Ku = *(*int32)(unsafe.Add(a, _consts[0]))
	Py = *(*float64)(unsafe.Add(a, _consts[47]))
	Kv = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(Ku+base.I32_trunc_sat_f64_u(Py)+Kv))) = uint8(Kr)
	uW = 0
	*(*int64)(unsafe.Add(a, uint32(rX))) = uW
	*(*int64)(unsafe.Add(a, uint32(rX)+8)) = uW
	Kw = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = Kw + rZ
	m.G0 = ib + rY
	r0 = b + 848
	Kx = 0
	Ky = m.G0
	r1 = 16
	ic = Ky - r1
	m.G0 = ic
	r2 = 2
	Fn1009(m, ic, r2)
	a = m.M
	uX = 0
	*(*int64)(unsafe.Add(a, uint32(r0))) = uX
	*(*int64)(unsafe.Add(a, uint32(r0)+8)) = uX
	r3 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = r3 + r2
	Kz = *(*int32)(unsafe.Add(a, _consts[0]))
	Pz = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(r3+(Kz+base.I32_trunc_sat_f64_u(Pz))))) = uint16(j)
	m.G0 = ic + r1
	Fn1012(m, b+848, g)
	a = m.M
	KA = m.ExcPending
	if KA != 0 {
		goto a
	}
	goto cc
cd:
	KD = Fn2490(m, dn)
	a = m.M
	r6 = KD
	goto lC
lA:
	dn = base.F64_convert_i32_s(id)
	goto lB
lE:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+7)>>3))+uint32(_consts[54]))))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(r7<<1)+uint32(_consts[2]))))
	ie = r7 * 12
	bl = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[3])))
	KF = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[4])))
	if uint32(KF) <= uint32(bl) {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[3]))) = bl + eK
	KG = 0
	KH = *(*int32)(unsafe.Add(a, _consts[5]))
	KI = 254
	*(*uint8)(unsafe.Add(a, uint32(KH+int32(uint32(bl)>>4)))) = uint8(KI)
	if eK == KG {
		ct = bl
		goto af
	}
	KJ = 0
	KK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, KK+bl, KJ, eK)
	ct = bl
	goto af
nr:
	KL = Fn2503(m, eK, 0)
	a = m.M
	ct = KL
	goto af
lF:
	ig = ct
	goto lG
cf:
	KR = Fn2490(m, do)
	a = m.M
	se = KR
	goto lK
lI:
	do = base.F64_convert_i32_s(ih)
	goto lJ
lM:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+7)>>3))+uint32(_consts[54]))))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(sf<<1)+uint32(_consts[2]))))
	ii = sf * 12
	bm = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[3])))
	KT = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[4])))
	if uint32(KT) <= uint32(bm) {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[3]))) = bm + eL
	KU = 0
	KV = *(*int32)(unsafe.Add(a, _consts[5]))
	KW = 254
	*(*uint8)(unsafe.Add(a, uint32(KV+int32(uint32(bm)>>4)))) = uint8(KW)
	if eL == KU {
		cu = bm
		goto ag
	}
	KX = 0
	KY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, KY+bm, KX, eL)
	cu = bm
	goto ag
ns:
	KZ = Fn2503(m, eL, 0)
	a = m.M
	cu = KZ
	goto ag
lN:
	ij = cu
	goto lO
ch:
	K4 = Fn2490(m, dp)
	a = m.M
	sn = K4
	goto lS
lQ:
	dp = base.F64_convert_i32_s(ik)
	goto lR
lU:
	so = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am+7)>>3))+uint32(_consts[54]))))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(so<<1)+uint32(_consts[2]))))
	il = so * 12
	bn = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[3])))
	K6 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[4])))
	if uint32(K6) <= uint32(bn) {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[3]))) = bn + eM
	K7 = 0
	K8 = *(*int32)(unsafe.Add(a, _consts[5]))
	K9 = 254
	*(*uint8)(unsafe.Add(a, uint32(K8+int32(uint32(bn)>>4)))) = uint8(K9)
	if eM == K7 {
		cv = bn
		goto ah
	}
	La = 0
	Lb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Lb+bn, La, eM)
	cv = bn
	goto ah
nt:
	Lc = Fn2503(m, eM, 0)
	a = m.M
	cv = Lc
	goto ah
lV:
	im = cv
	goto lW
lX:
	tj = b + 848
	MP = 14
	MQ = 0
	MR = m.G0
	tk = 16
	iF = MR - tk
	m.G0 = iF
	tl = 1
	Fn1009(m, iF, tl)
	a = m.M
	MS = *(*int32)(unsafe.Add(a, _consts[0]))
	PK = *(*float64)(unsafe.Add(a, _consts[47]))
	MT = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(MS+base.I32_trunc_sat_f64_u(PK)+MT))) = uint8(MP)
	u9 = 0
	*(*int64)(unsafe.Add(a, uint32(tj))) = u9
	*(*int64)(unsafe.Add(a, uint32(tj)+8)) = u9
	MU = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = MU + tl
	m.G0 = iF + tk
	tm = b + 848
	MV = 0
	MW = m.G0
	tn = 16
	iG = MW - tn
	m.G0 = iG
	to = 2
	Fn1009(m, iG, to)
	a = m.M
	va = 0
	*(*int64)(unsafe.Add(a, uint32(tm))) = va
	*(*int64)(unsafe.Add(a, uint32(tm)+8)) = va
	tp = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = tp + to
	MX = *(*int32)(unsafe.Add(a, _consts[0]))
	PL = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*uint16)(unsafe.Add(a, uint32(tp+(MX+base.I32_trunc_sat_f64_u(PL))))) = uint16(j)
	m.G0 = iG + tn
	if f == 1 {
		goto nu
	}
	tq = ab
nv:
	Fn1012(m, b+848, tq)
	a = m.M
	MY = m.ExcPending
	if MY != 0 {
		goto a
	}
	goto mM
cj:
	Lk = Fn2490(m, dq)
	a = m.M
	sv = Lk
	goto l1
lZ:
	dq = base.F64_convert_i32_s(in)
	goto l0
l3:
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+7)>>3))+uint32(_consts[54]))))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(sw<<1)+uint32(_consts[2]))))
	io = sw * 12
	bo = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[3])))
	Lm = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[4])))
	if uint32(Lm) <= uint32(bo) {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[3]))) = bo + eN
	Ln = 0
	Lo = *(*int32)(unsafe.Add(a, _consts[5]))
	Lp = 254
	*(*uint8)(unsafe.Add(a, uint32(Lo+int32(uint32(bo)>>4)))) = uint8(Lp)
	if eN == Ln {
		cw = bo
		goto ai
	}
	Lq = 0
	Lr = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Lr+bo, Lq, eN)
	cw = bo
	goto ai
nw:
	Ls = Fn2503(m, eN, 0)
	a = m.M
	cw = Ls
	goto ai
l4:
	ip = cw
	goto l5
cl:
	Ly = Fn2490(m, dr)
	a = m.M
	sD = Ly
	goto l9
l7:
	dr = base.F64_convert_i32_s(iq)
	goto l8
mb:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao+7)>>3))+uint32(_consts[54]))))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(sE<<1)+uint32(_consts[2]))))
	ir = sE * 12
	bp = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[3])))
	LA = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[4])))
	if uint32(LA) <= uint32(bp) {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[3]))) = bp + eO
	LB = 0
	LC = *(*int32)(unsafe.Add(a, _consts[5]))
	LD = 254
	*(*uint8)(unsafe.Add(a, uint32(LC+int32(uint32(bp)>>4)))) = uint8(LD)
	if eO == LB {
		cx = bp
		goto aj
	}
	LE = 0
	LF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, LF+bp, LE, eO)
	cx = bp
	goto aj
nx:
	LG = Fn2503(m, eO, 0)
	a = m.M
	cx = LG
	goto aj
mc:
	is = cx
	goto md
cn:
	LL = Fn2490(m, ds)
	a = m.M
	sL = LL
	goto mh
mf:
	ds = base.F64_convert_i32_s(it)
	goto mg
mj:
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+7)>>3))+uint32(_consts[54]))))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(sM<<1)+uint32(_consts[2]))))
	iu = sM * 12
	bq = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[3])))
	LN = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[4])))
	if uint32(LN) <= uint32(bq) {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[3]))) = bq + eP
	LO = 0
	LP = *(*int32)(unsafe.Add(a, _consts[5]))
	LQ = 254
	*(*uint8)(unsafe.Add(a, uint32(LP+int32(uint32(bq)>>4)))) = uint8(LQ)
	if eP == LO {
		cy = bq
		goto ak
	}
	LR = 0
	LS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, LS+bq, LR, eP)
	cy = bq
	goto ak
ny:
	LT = Fn2503(m, eP, 0)
	a = m.M
	cy = LT
	goto ak
mk:
	iv = cy
	goto ml
cp:
	LZ = Fn2490(m, dt)
	a = m.M
	sT = LZ
	goto mp
mn:
	dt = base.F64_convert_i32_s(iw)
	goto mo
mr:
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq+7)>>3))+uint32(_consts[54]))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(sU<<1)+uint32(_consts[2]))))
	ix = sU * 12
	br = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[3])))
	L4 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[4])))
	if uint32(L4) <= uint32(br) {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[3]))) = br + eQ
	Ma = 0
	Mb = *(*int32)(unsafe.Add(a, _consts[5]))
	Mc = 254
	*(*uint8)(unsafe.Add(a, uint32(Mb+int32(uint32(br)>>4)))) = uint8(Mc)
	if eQ == Ma {
		cz = br
		goto al
	}
	Md = 0
	Me = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Me+br, Md, eQ)
	cz = br
	goto al
nz:
	Mf = Fn2503(m, eQ, 0)
	a = m.M
	cz = Mf
	goto al
ms:
	iy = cz
	goto mt
cr:
	Mk = Fn2490(m, du)
	a = m.M
	s2 = Mk
	goto mx
mv:
	du = base.F64_convert_i32_s(iz)
	goto mw
mz:
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+7)>>3))+uint32(_consts[54]))))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(s3<<1)+uint32(_consts[2]))))
	iA = s3 * 12
	bs = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[3])))
	Mm = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[4])))
	if uint32(Mm) <= uint32(bs) {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[3]))) = bs + eR
	Mn = 0
	Mo = *(*int32)(unsafe.Add(a, _consts[5]))
	Mp = 254
	*(*uint8)(unsafe.Add(a, uint32(Mo+int32(uint32(bs)>>4)))) = uint8(Mp)
	if eR == Mn {
		cA = bs
		goto am
	}
	Mq = 0
	Mr = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Mr+bs, Mq, eR)
	cA = bs
	goto am
nA:
	Ms = Fn2503(m, eR, 0)
	a = m.M
	cA = Ms
	goto am
mA:
	iB = cA
	goto mB
mC:
	s9 = i
	goto mD
ct:
	MB = Fn2490(m, dv)
	a = m.M
	te = MB
	goto mH
mF:
	dv = base.F64_convert_i32_s(iC)
	goto mG
mJ:
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[54]))))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(tf<<1)+uint32(_consts[2]))))
	iD = tf * 12
	bt = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[3])))
	MD = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[4])))
	if uint32(MD) <= uint32(bt) {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[3]))) = bt + eS
	ME = 0
	MF = *(*int32)(unsafe.Add(a, _consts[5]))
	MG = 254
	*(*uint8)(unsafe.Add(a, uint32(MF+int32(uint32(bt)>>4)))) = uint8(MG)
	if eS == ME {
		cB = bt
		goto an
	}
	MH = 0
	MI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, MI+bt, MH, eS)
	cB = bt
	goto an
nB:
	MJ = Fn2503(m, eS, 0)
	a = m.M
	cB = MJ
	goto an
mK:
	iE = cB
	goto mL
nu:
	tq = g
	goto nv
mO:
	ts = -1
	goto mP
cv:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = iP
	M1 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(M1)
	e1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e1
	NI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = NJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e1
	NK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = NK
	NL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = NL
	Fn1126(m, b+832, b+64, b+48, b+32)
	a = m.M
	M2 = m.ExcPending
	if M2 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1296(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}

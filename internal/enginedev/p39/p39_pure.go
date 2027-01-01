package p39

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p38"
	"unsafe"
)

func Fn27(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cK, b, cL, cM, cN, w, e, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, R, cY, cZ, c0, c1, c2, c3, c4, d, c5, c6, c7, S, T, c8 int32
	var c9, da, db, dc, dd, de, U, V, W, df, X, Y, Z, aa, dg, dh int32
	var ab, ac, ad, di, dj, dk, ae, af, ag, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, ah, ai, aj, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var ak, al, am, dF, dG, dH, dI, dJ, dK, an, ao, ap, dL, aq, ar, as int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, at, au, av, dV, dW, dX, dY int32
	var dZ, aw, ax, ay, az, d0, d1, aA, aB, aC, d2, aD, aE, aF, d3, d4 int32
	var d5, aG, aH, aI, d6, aJ, aK, aL, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, aM, aN, aO, em, en, aP, eo, ep, eq int32
	var er, es, aQ, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var c, eC, eD, aR, aS, eE, eF, aT, aU, eG, eH, aV, aW, eI, eJ, aX int64
	var aY, eK, eL, aZ, a0, eM, eN, a1, a2, eO, eP, a3, a4, eQ, eR, a5 int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, x, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	var fT, a6, a7, a8, fU, fV, fW, fX, fY, a9, fZ, f0, f1, ba, bb, f2 int64
	var f3, bc, f4, f5, f6, bd, f7, f8, f9, ga, gb, be, gc, bf, bg, gd int64
	var ge, gf, gg, bh, bi, gh, gi, gj, gk, gl, gm, bj, bk, gn, gp, bl int64
	var bm, gq, gr, gs, gt, gu, bn, gv, gw, gx, gy, gz, gA, gB, gC, gD int64
	var bo, bp, bq, br, gE, gF, bs, bt, bu, bv, gG, gH, bw, bx, gI, gJ int64
	var gK, gL, gM, by, gN, gO, gP, bz, bA, gQ, gR, gS, gT, gU, gV, gW int64
	var gX, bB, bC, bD, bE, bF, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, bG, bH int64
	var hm, hn, ho, hp, bI, bJ, hq, hr, hs, ht, bK, hu, hv, hw, hx, hy int64
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, bL, h8, bM, bN, h9, ia, ib, ic, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ip, bO, iq, ir, is, it, iu, iv, iw, ix int64
	var bP, bQ, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int64
	var iM, iN, iO, iP, iQ, iR, bR, bS, iS, iT, iU, iV, iW, bT, iX, iY int64
	var iZ, i0, i1, i2, i3, z, A, bU, bV, bW, bX, i4, i5, i6, i7, bY int64
	var bZ, i8, i9, ja, jb, b0, b1, jc, jd, je, jf, b2, jg, b3, b4, jh int64
	var ji, b5, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int64
	var jx, jy, jz, jA int64
	var v, jB, jC, f, b6, B, b7, g, b8, C, b9, ca, h, cb, D, cc float64
	var i, cd, E, ce, j, cf, F, cg, k, ch, G, ci, cj, ck, l, cl float64
	var H, cm, n, cn, I, co, o, cp, J, cq, p, cr, K, cs, q, ct float64
	var L, cu, r, cv, N, cw, y, cx, s, cy, O, cz, t, cA, P, cB float64
	var cC, cD, cE, u, cF, Q, cG, cH, jD, cI, cJ float64
	_, _ = cO, cP
	cK = m.G0
	b = cK - 5104
	m.G0 = b
	if 33030144 <= uint32(b+3056) {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cL-(b+3056)) < 131073 {
		goto i
	}
	Fn1437(m, b+3056)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
i:
	c = 0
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
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eD
	Fn3826(m, b+3040, b+2384, 86328, 1583360)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if aR != 1 {
		goto n
	}
	if base.F64_eq(v, float64(3)) != 0 {
		goto j
	}
	if base.F64_eq(v, float64(27)) != 0 {
		goto d
	}
	if base.F64_eq(v, float64(5)) != 0 {
		goto d
	}
	if base.F64_ne(v, float64(4)) != 0 {
		goto e
	}
o:
	jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jo
	Fn3826(m, b+3008, b+256, 146200, 1586672)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jq
	Fn3826(m, b+2992, b+240, 95008, 1586744)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ju
	Fn381(m, b+2784, l1, b+224, b+208)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
b:
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jA
	Fn1151(m, l0, l1, b+32, b+16, b)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
c:
	m.G0 = b + 5104
	return
a:
	return
p:
	Fn3714(m, 42, 85048)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn3714(m, 42, 85048)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i3
	Fn3826(m, b+2784, b+720, 148144, 1604456)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = A
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bU
	bV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	aP = Fn3824(m, b+704, b+688)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	if aP != 0 {
		goto r
	}
	cH = float64(1)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = cH
	if aP != 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if eo == 0 {
		goto p
	}
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bW
	bX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bX
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	Fn1569(m, b+2784, b+672, 211824, b+656, 1604528, 1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = i7
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bY
	bZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bZ
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i9
	Fn1569(m, b+2784, b+640, 211840, b+624, 1604600, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jb
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b0
	b1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b1
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jd
	Fn1569(m, b+2976, b+608, 161136, b+592, 1604672, 1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	je = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jf
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(l1)
	es = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = es + l1
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2]))))
	jD = *(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b2
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jg
	Fn3826(m, b+2784, b+576, 91560, 1604744)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = b4
	jh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b3
	Fn26(m, b+2784, l1, b+560, b+544)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if 1 < uint64(b5+-1) {
		goto u
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
g:
	if bK == 0 {
		goto q
	}
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bR
	bS = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bS
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	Fn1787(m, b+2912, b+800, b+784, -1554927784)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if iU == 1 {
		aM = b + 2912
		goto v
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iW
	Fn1533(m, b+2768, b+768)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aM = b + 2768
v:
	u = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
x:
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_s(aO | 128)
	iX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	Fn1569(m, b+2784, b+752, 48512, b+736, 1604384, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = i1
	goto k
y:
	Fn3714(m, 42, 85048)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn3714(m, 42, 85048)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn3714(m, 42, 85048)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3714(m, 42, 85048)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn3714(m, 42, 85048)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn3714(m, 42, 85048)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn3714(m, 42, 85048)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	d9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d9 == 0 {
		goto y
	}
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bP
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bQ
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iy
	Fn1569(m, b+2784, b+480, 147208, b+464, 1604816, 1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iJ
	Fn3826(m, b+2960, b+448, 149184, 1606976)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l4)))
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iP
	Fn415(m, l0, l1, b+432, b+416, b+400, b+384)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto c
G:
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if bK != 9 {
		goto H
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hv
	Fn2006(m, b+2784, b+1152)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hx
I:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if hC == 1 {
		at = b + 3024
		goto J
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hE
	Fn1533(m, b+2784, b+1136)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	at = b + 2784
J:
	o = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
L:
	if av&128 == 0 {
		goto M
	}
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hK
	Fn424(m, l0, l1, b+1120, b+1104, b+1088)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto c
N:
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gD
	Fn3826(m, b+3024, b+1712, 148144, 1587680)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bo
	bp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bq
	dy = Fn3824(m, b+1696, b+1680)
	a = m.M
	if dy != 0 {
		goto O
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gF
	Fn3826(m, b+2784, b+1648, 154488, 1587752)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bt
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bu
	bv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bs
	dA = Fn3824(m, b+1632, b+1616)
	a = m.M
	if dA != 0 {
		goto P
	}
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gH
	Fn408(m, b+2784, l1, b+1296)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dC == 0 {
		goto z
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bw
	bx = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bx
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bw
	Fn1787(m, b+2912, b+1280, b+1264, -1554927784)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if gK == 1 {
		ak = b + 2912
		goto Q
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gM
	Fn1533(m, b+2768, b+1248)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ak = b + 2768
Q:
	k = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
S:
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_s(am | 128)
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = by
	Fn1569(m, b+2784, b+1232, 48512, b+1216, 1588112, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
T:
	gl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gm
	Fn3826(m, b+3024, b+1888, 148144, 1587464)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bj
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bj
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gp
	dr = Fn3824(m, b+1872, b+1856)
	a = m.M
	if dr != 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ds == 0 {
		goto A
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bl
	bm = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bm
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bl
	Fn1787(m, b+2912, b+1840, b+1824, -1554927784)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if gs == 1 {
		ah = b + 2912
		goto U
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gu
	Fn1533(m, b+2768, b+1808)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ah = b + 2768
U:
	j = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
W:
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_s(aj | 128)
	gv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bn
	Fn1569(m, b+2784, b+1792, 48512, b+1776, 1587536, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gB
	Fn409(m, b+2784, l1, b+1760)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
X:
	fK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fN
	Fn3826(m, b+3008, b+2208, 147224, 1587032)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if fO == 1 {
		U = b + 3024
		goto Y
	}
	fP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fQ
	Fn1533(m, b+2784, b+2192)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	U = b + 2784
Y:
	f = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aa:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if fR == 1 {
		X = b + 3008
		goto ab
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fT
	Fn1533(m, b+2768, b+2176)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	X = b + 2768
ab:
	g = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	aa = Z & W
	if aa != 0 {
		goto ae
	}
	ca = float64(0)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = ca
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aa == 0 {
		goto ag
	}
	if a6 == 0 {
		goto E
	}
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = a7
	a8 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = a8
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a7
	Fn1787(m, b+2912, b+2160, b+2144, -1554927784)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if fW == 1 {
		ab = b + 2912
		goto ah
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fY
	Fn1533(m, b+2784, b+2128)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ab = b + 2784
ah:
	h = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aj:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_s(ad | 4)
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a9
	Fn1569(m, b+2976, b+2112, 48512, b+2096, 1587104, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
ag:
	if a6 == 0 {
		goto D
	}
	ba = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bb
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bb
	Fn1787(m, b+2784, b+2080, b+2064, -1554927784)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bc
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = f4
	if bc == 1 {
		ae = b + 2912
		goto ak
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f6
	Fn1533(m, b+2784, b+2048)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ae = b + 2784
ak:
	i = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
am:
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_s(ag | 2048)
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bd
	Fn1569(m, b+3024, b+2032, 48512, b+2016, 1587176, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gb
	Fn3826(m, b+2784, b+2000, 146200, 1587248)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = be
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gc
	if base.I32_wrap_i64(be) == 0 {
		goto C
	}
	bf = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bf
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bg
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bg
	Fn1569(m, b+2784, b+1984, 171256, b+1968, 1587320, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gg
	do = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if do == 0 {
		goto B
	}
	bh = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bi
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bi
	Fn1569(m, b+2784, b+1952, 176288, b+1936, 1587392, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gk
	goto b
an:
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fx
	Fn3826(m, b+3008, b+2336, 86568, 1586816)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fB
	Fn3826(m, b+2976, b+2320, 158616, 1586888)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fD
	Fn3826(m, b+2960, b+2304, 3152, 1586960)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fJ
	Fn392(m, b+2784, l1, b+2288, b+2272, b+2256)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
d:
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ft
	Fn366(m, b+2784, l1, b+192)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
j:
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e8
	Fn3826(m, b+3008, b+176, 146200, 1585232)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fa
	Fn3826(m, b+2992, b+160, 95008, 1585304)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fe
	Fn381(m, b+2784, l1, b+144, b+128)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(l1)
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fg
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c4 + l1
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	jC = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fj
	Fn3826(m, b+2976, b+112, 148144, 1586024)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fl
	Fn3826(m, b+2960, b+96, 90520, 1586096)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fr
	Fn392(m, b+2784, l1, b+80, b+64, b+48)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	S = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+3728)) = uint8(S)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+3720)) = x
	Fn3743(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+3760)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+3752)) = x
	Fn3743(m, l1)
	a = m.M
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+3648)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(d)+3640)) = x
	*(*uint8)(unsafe.Add(a, uint32(d)+3600)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(d)+3592)) = x
	goto b
e:
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aS
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eF
	aT = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aS
	cQ = Fn3824(m, b+2368, b+2352)
	a = m.M
	if cQ != 0 {
		goto an
	}
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aU
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eH
	aV = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aU
	cR = Fn3824(m, b+2240, b+2224)
	a = m.M
	if cR != 0 {
		goto X
	}
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aW
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eJ
	aX = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aW
	cS = Fn3824(m, b+1920, b+1904)
	a = m.M
	if cS != 0 {
		goto T
	}
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aY
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eL
	aZ = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aY
	cT = Fn3824(m, b+1744, b+1728)
	a = m.M
	if cT != 0 {
		goto N
	}
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a0
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eN
	a1 = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a0
	cU = Fn3824(m, b+1200, b+1184)
	a = m.M
	if cU != 0 {
		goto G
	}
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a2
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eP
	a3 = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	cV = Fn3824(m, b+512, b+496)
	a = m.M
	if cV != 0 {
		goto F
	}
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a4
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eR
	a5 = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	cW = Fn3824(m, b+368, b+352)
	a = m.M
	if cW == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = eT
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(l1)
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	R = cX + l1
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))))
	jB = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eW
	Fn3826(m, b+2976, b+336, 148144, 1607048)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eY
	Fn3826(m, b+2960, b+320, 90520, 1607120)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e4
	Fn392(m, b+2784, l1, b+304, b+288, b+272)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
n:
	w = base.I32_trunc_sat_f64_u(v)
	e = base.I32_wrap_i64(aR)
	cO = base.B2i32(e != 1)
	if e != 1 {
		goto ao
	}
	if w == 3 {
		goto j
	}
ao:
	if e != 1 {
		goto ap
	}
	if w == 27 {
		goto d
	}
ap:
	cP = base.B2i32(e != 1)
	if e != 1 {
		goto aq
	}
	if w == 5 {
		goto d
	}
aq:
	if e != 1 {
		goto e
	}
	if w == 4 {
		goto o
	}
	goto e
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		V = 0
		goto ar
	}
	b6 = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), b6)), f)
	if base.F64_lt(B, float64(0)) != 0 {
		goto as
	}
	b7 = B
at:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b7))
ar:
	W = V
	goto aa
as:
	b7 = base.F64_add(B, b6)
	goto at
ac:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		Y = 0
		goto au
	}
	b8 = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), b8)), g)
	if base.F64_lt(C, float64(0)) != 0 {
		goto av
	}
	b9 = C
aw:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b9))
au:
	Z = Y
	goto ad
av:
	b9 = base.F64_add(C, b8)
	goto aw
ae:
	ca = float64(1)
	goto af
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ac = 0
		goto ax
	}
	cb = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), cb)), h)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ay
	}
	cc = D
az:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
ax:
	ad = ac
	goto aj
ay:
	cc = base.F64_add(D, cb)
	goto az
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		af = 0
		goto aA
	}
	cd = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cd)), i)
	if base.F64_lt(E, float64(0)) != 0 {
		goto aB
	}
	ce = E
aC:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
aA:
	ag = af
	goto am
aB:
	ce = base.F64_add(E, cd)
	goto aC
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ai = 0
		goto aD
	}
	cf = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cf)), j)
	if base.F64_lt(F, float64(0)) != 0 {
		goto aE
	}
	cg = F
aF:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
aD:
	aj = ai
	goto W
aE:
	cg = base.F64_add(F, cf)
	goto aF
O:
	hs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ht
	Fn408(m, b+2784, l1, b+1664)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
P:
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bz
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bA
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bA
	Fn1147(m, b+2944, l1, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gX
	Fn3826(m, b+2784, b+1536, 145080, 1588184)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bB
	Fn3826(m, b+2784, b+1520, 147224, 1588256)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bD
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if 1 < uint64(bF+-1) {
		goto aG
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto h
	}
l:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hb
	Fn1393(m, l0, l1, b+1456, b+1440, b+1424)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto c
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		al = 0
		goto aH
	}
	ch = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ch)), k)
	if base.F64_lt(G, float64(0)) != 0 {
		goto aI
	}
	ci = G
aJ:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ci))
aH:
	am = al
	goto S
aI:
	ci = base.F64_add(G, ch)
	goto aJ
aK:
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hd
	Fn408(m, b+2784, l1, b+1408)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hj
	Fn1151(m, b+2784, l1, b+1392, b+1376, b+1360)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hl
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bG
	bH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bG
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hn
	dP = Fn3824(m, b+1344, b+1328)
	a = m.M
	if dP != 0 {
		goto aL
	}
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hp
	Fn3826(m, b+2784, b+1312, 148128, 1598120)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bI
aM:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr
	goto c
h:
	g0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g0 == 1 {
		an = l4
		goto aN
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g2
	Fn1533(m, b+2784, b+1488)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	an = b + 2784
aN:
	l = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aO
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aP:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if g3 == 1 {
		aq = b + 2928
		goto aQ
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = g5
	Fn1533(m, b+2768, b+1472)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aq = b + 2768
aQ:
	n = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aR
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aS:
	if as&ap == 0 {
		goto aK
	}
	goto l
aG:
	if bF == 0 {
		goto h
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gZ
	dJ = Fn3700(m, b+1504)
	a = m.M
	if dJ != 0 {
		goto l
	}
	goto h
aO:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ao = 0
		goto aT
	}
	cl = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cl)), l)
	if base.F64_lt(H, float64(0)) != 0 {
		goto aU
	}
	cm = H
aV:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cm))
aT:
	ap = ao
	goto aP
aU:
	cm = base.F64_add(H, cl)
	goto aV
aR:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ar = 0
		goto aW
	}
	cn = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cn)), n)
	if base.F64_lt(I, float64(0)) != 0 {
		goto aX
	}
	co = I
aY:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(co))
aW:
	as = ar
	goto aS
aX:
	co = base.F64_add(I, cn)
	goto aY
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = 0
	goto aM
H:
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hz
	Fn3826(m, b+2784, b+1168, 48512, 1598192)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hB
	goto I
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		au = 0
		goto aZ
	}
	cp = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cp)), o)
	if base.F64_lt(J, float64(0)) != 0 {
		goto a0
	}
	cq = J
a1:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cq))
aZ:
	av = au
	goto L
a0:
	cq = base.F64_add(J, cp)
	goto a1
M:
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dW != 9 {
		goto a2
	}
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hM
	Fn2006(m, b+2784, b+1056)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hO
a3:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if hT == 1 {
		aw = b + 3024
		goto a4
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hV
	Fn1533(m, b+2784, b+1040)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aw = b + 2784
a4:
	p = *(*float64)(unsafe.Add(a, uint32(aw)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto a5
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	az = int32(uint32(ay)>>7) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(az)
	hW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hZ
	Fn3826(m, b+2784, b+1024, 147224, 1604240)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if h2 == 1 {
		aA = b + 3024
		goto a7
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h4
	Fn1533(m, b+2784, b+1008)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aA = b + 2784
a7:
	q = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto a8
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
a9:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if h5 == 1 {
		aD = b + 3008
		goto ba
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h7
	Fn1533(m, b+2768, b+992)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aD = b + 2768
ba:
	r = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bb
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bc:
	bL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bL
	if aF&aC != 0 {
		goto bd
	}
	y = float64(0)
be:
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = y
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = h8
	cx = float64(0)
	if base.F64_gt(y, cx)|base.F64_lt(y, cx) != 0 {
		goto bf
	}
	bM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bN
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ie = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bN
	Fn1147(m, b+2784, l1, b+976, b+960, b+944, b+928)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ij
	Fn3826(m, b+2992, b+912, 147224, 1604312)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if ik == 1 {
		aG = b + 3008
		goto bg
	}
	il = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = im
	Fn1533(m, b+2784, b+896)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	aG = b + 2784
bg:
	s = *(*float64)(unsafe.Add(a, uint32(aG)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bh
	}
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bi:
	in = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if in == 1 {
		aJ = b + 2992
		goto bj
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ip
	Fn1533(m, b+2768, b+880)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aJ = b + 2768
bj:
	t = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bk
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 2
	if aL&aI != 0 {
		goto bm
	}
	cC = float64(0)
bn:
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = cC
bf:
	if az == 0 {
		goto k
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if 1 < uint64(bO+-1) {
		goto bo
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto m
	}
	goto g
a2:
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hQ
	Fn3826(m, b+2784, b+1072, 48512, 1604168)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hS
	goto a3
a5:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ax = 0
		goto bp
	}
	cr = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cr)), p)
	if base.F64_lt(K, float64(0)) != 0 {
		goto bq
	}
	cs = K
br:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cs))
bp:
	ay = ax
	goto a6
bq:
	cs = base.F64_add(K, cr)
	goto br
a8:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aB = 0
		goto bs
	}
	ct = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ct)), q)
	if base.F64_lt(L, float64(0)) != 0 {
		goto bt
	}
	cu = L
bu:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cu))
bs:
	aC = aB
	goto a9
bt:
	cu = base.F64_add(L, ct)
	goto bu
bb:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aE = 0
		goto bv
	}
	cv = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cv)), r)
	if base.F64_lt(N, float64(0)) != 0 {
		goto bw
	}
	cw = N
bx:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cw))
bv:
	aF = aE
	goto bc
bw:
	cw = base.F64_add(N, cv)
	goto bx
bd:
	y = float64(1)
	goto be
bh:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aH = 0
		goto by
	}
	cy = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cy)), s)
	if base.F64_lt(O, float64(0)) != 0 {
		goto bz
	}
	cz = O
bA:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
by:
	aI = aH
	goto bi
bz:
	cz = base.F64_add(O, cy)
	goto bA
bk:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aK = 0
		goto bB
	}
	cA = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cA)), t)
	if base.F64_lt(P, float64(0)) != 0 {
		goto bC
	}
	cB = P
bD:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cB))
bB:
	aL = aK
	goto bl
bC:
	cB = base.F64_add(P, cA)
	goto bD
bm:
	cC = float64(1)
	goto bn
m:
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ix
	Fn424(m, l0, l1, b+848, b+832, b+816)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto c
bo:
	if bO == 0 {
		goto g
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ir
	d7 = Fn3700(m, b+864)
	a = m.M
	if d7 == 0 {
		goto g
	}
	goto m
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aN = 0
		goto bE
	}
	cF = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cF)), u)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto bF
	}
	cG = Q
bG:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
bE:
	aO = aN
	goto x
bF:
	cG = base.F64_add(Q, cF)
	goto bG
r:
	cH = float64(0)
	goto s
u:
	if b5 == 0 {
		goto f
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jk
	ev = Fn3700(m, b+528)
	a = m.M
	if ev != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cV, b, cW, cX, cY, cZ, c0, c1, c2, an, ao, ap, g, aq, ar, L int32
	var c3, c4, as, at, au, av, aw, h, ax, N, c5, c6, c7, c8, c9, da int32
	var db, q, dc, dd, ay, az, aA, de, aB, aC, aD, df, aE, dg, aF, v int32
	var dh, di, aG, aH, dj, dk, dl, dm, aI, aJ, aK, dn, aL, c, aM, aN int32
	var do, dp, dq, dr, w, aO, ds, x, dt, du, aP, aQ, dv, y, r, dw int32
	var aR, z, A, aS, dx, dy, dz, aT, dA, dB, dC, dD, dE, aU, aV, dF int32
	var dG, dH, aW, aX, aY, dI, aZ, a0, dJ, a1, a2, dK, dL, dM, dN, dO int32
	var B, a3, dP, dQ, dR, dS, a4, a5, a6, O, P, dT, dU, dV, dW, dX int32
	var a7, a8, a9, Q, C, dY, dZ, d0, s, D, ba, d1, d2, d3, d4, d5 int32
	var d6, d7, bb, bc, bd, R, E, d8, d9, ea, t, F, be, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, bf, ek, el, em, en, eo int32
	var e, ep, eq, er, es, et, eu, bg, bh, ev, ew, bi, bj, ex, ey, S int64
	var bk, ez, eA, bl, G, bm, eB, eC, eD, eE, eF, i, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bn, bo, eW, bp int64
	var eX, eY, eZ, e0, e1, H, e2, e3, e4, e5, e6, e7, e8, e9, T, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, bq, br, fC, fD, bs int64
	var fE, fF, fG, bt, fH, fI, fJ, fK, fL, bu, U, fM, fN, fO, bv, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, bw, f0, f1, bx, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, by, bz, bA, bB, bC, ge int64
	var gf, gg, gh, bD, bE, gi, gj, gk, gl, bF, bG, gm, gn, gp, gq, gr int64
	var gs, bH, gt, gu, gv, bI, bJ, gw, gx, gy, gz, bK, bL, gA, gB, bM int64
	var bN, gC, gD, gE, gF, gG, gH, bO, gI, gJ, gK, bP, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, V, gT, bQ, gU, gV, gW, gX, bR, gY, bS, gZ, bT int64
	var g0, g1, g2, g3, g4, g5, g6, bU, g7, g8, g9, ha, hb, hc, bV, hd int64
	var he, hf, bW, hg, hh, hi, bX, bY, hj, hk, hl, hm, bZ, hn, ho, b0 int64
	var hp, hq, b1, b2, W, X, b3, b4, hr, hs, ht, hu, hv, hw, b5, b6 int64
	var b7, b8, b9, ca, hx, hy, hz, hA, hB, hC, hD, hE, cb, cc, cd, hF int64
	var hG, hH, hI, hJ, hK, hL, ce, hM, hN, hO, cf, hP, cg, hQ, hR, hS int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, ch, h1, h2, h3, h4, h5, h6, h7 int64
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ci, I, ii, ij, ik, il, im int64
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC int64
	var iD, iE, cj, ck, iF, iG, iH, iI, cl, cm, iJ, iK int64
	var k, cn, Y, co, d, iL, iM, f, cp, Z, cq, iN, aa, l, cr, ab float64
	var cs, n, ct, ac, cu, iO, iP, cv, cw, o, cx, ad, cy, ae, iQ, cz float64
	var iR, af, cA, ag, cB, cC, cD, cE, ah, J, iS, K, ai, iT, iU, cF float64
	var iV, j, cG, aj, cH, cI, cJ, p, cK, ak, cL, cM, u, cN, al, cO float64
	var cP, cQ, iW, iX, iY, am, cR, iZ, i0, i1, i2, i3, cS, cT, i4, i5 float64
	var i6, i7, i8, i9, ja, cU float64
	_ = dc
	cV = m.G0
	b = cV - 4576
	m.G0 = b
	if 33030144 <= uint32(b+2496) {
		goto t
	}
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cW-(b+2496)) < 131073 {
		goto t
	}
	Fn1437(m, b+2496)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
t:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eq
	Fn3826(m, b+2464, b+1904, 147280, 1163096)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eu
	Fn3826(m, b+4560, b+1888, 147304, 1163168)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bg
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ew
	Fn3826(m, b+4560, b+1872, 147352, 1163240)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bi
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ey
	Fn3826(m, b+4560, b+1856, 140600, 1163312)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = S
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = S
	if S == 1 {
		an = b + 2416
		goto I
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eA
	Fn1533(m, b+4560, b+1840)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	an = b + 4560
I:
	k = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
K:
	d = base.F64_convert_i32_u(l1)
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = ap & -62914561
	if aq < 1 {
		goto u
	}
	ar = g + l1
	L = aq
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(L)
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+1088)))
	iL = *(*float64)(unsafe.Add(a, uint32(ar)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = iL
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = G
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bm
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eC
	Fn2474(m, b+2400, b+1824, b+1808, b+1792)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if eD == 1 {
		as = b + 2400
		goto M
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eF
	Fn1533(m, b+4560, b+1776)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	as = b + 4560
M:
	iM = *(*float64)(unsafe.Add(a, uint32(as)))
	f = base.F64_sub(float64(31), iM)
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	av = *(*int32)(unsafe.Add(a, uint32(b)+2440))
	if av != 72 {
		goto P
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto v
	}
	h = base.I32_trunc_sat_f64_u(f)
Q:
	if 2147483646 < uint32(h) {
		goto w
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto w
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	ax = base.I32_trunc_sat_f64_u(iN)
	N = g + ax
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(c5) <= uint32(h) {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(c6) <= uint32(h) {
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+c7+h<<3)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = i
k:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bo
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eW
	if base.I32_wrap_i64(bo) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(ax)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bp
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eX
	Fn2167(m, b+4560, b+1664, h)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eZ
S:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = e1
l:
	q = int32(1) << (uint(au) % 32)
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	H = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	dc = base.B2i32(H != 1)
	if H != 1 {
		goto x
	}
	if base.F64_ne(aa, float64(-1)) != 0 {
		goto x
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if e2 == 1 {
		ay = b + 2480
		goto T
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e4
	Fn1533(m, b+4560, b+1648)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ay = b + 4560
T:
	l = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
V:
	if aA&q == 0 {
		goto W
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if e5 == 1 {
		aB = b + 2448
		goto X
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e7
	Fn1533(m, b+4560, b+1632)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aB = b + 4560
X:
	n = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
Z:
	if aD&q == 0 {
		goto d
	}
W:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_s(q)
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e9
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = T
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fc
	Fn1188(m, b+4560, b+1616, b+1600)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fe
	aE = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	if aE == 72 {
		goto aa
	}
	if aE != 0 {
		goto ab
	}
	Fn3714(m, 42, 85048)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ao = 0
		goto ac
	}
	cn = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cn)), k)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto ad
	}
	co = Y
ae:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(co))
ac:
	ap = ao
	goto K
ad:
	co = base.F64_add(Y, cn)
	goto ae
y:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fY
	Fn3826(m, b+4560, b+1328, 147456, 1164032)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fZ
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 2
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	af = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(bw) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(iR) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = af
	cA = float64(0)
	if base.F64_gt(af, cA)|base.F64_lt(af, cA) != 0 {
		goto af
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f1
	Fn3826(m, b+2352, b+1312, 147480, 1164104)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ag
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if bx != 1 {
		goto ag
	}
	x = base.B2i32(w != 1) | base.F64_ne(cB, ag)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(x)
af:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gb
	Fn1229(m, b+2480, l1, b+1264, b+1248, b+1232)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gd
	Fn3826(m, b+4560, b+1216, 147504, 1164176)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = by
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if bA != 1 {
		goto ah
	}
	if base.F64_eq(cC, float64(0)) != 0 {
		goto c
	}
ah:
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cE = *(*float64)(unsafe.Add(a, uint32(l3)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC != 1 {
		goto ai
	}
	if bB != 1 {
		goto b
	}
	if base.F64_eq(cD, cE) != 0 {
		goto n
	}
b:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gs
	Fn3826(m, b+4560, b+1104, 147456, 1164248)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bH
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gt
	if base.I32_wrap_i64(bH) != 7 {
		goto c
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.I32_trunc_sat_f64_u(iT) == 0 {
		goto aj
	}
c:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if dz == 7 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4607182418800017408
al:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gv
	Fn265(m, b+2464, l1, b+1088)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
am:
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dB == 0 {
		goto an
	}
	bI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bJ
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gw
	Fn1569(m, b+4560, b+1072, 147504, b+1056, 1164320, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gz
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bK
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bL
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gA
	Fn1569(m, b+4560, b+1040, 147520, b+1024, 1164392, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
o:
	m.G0 = b + 4576
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
	goto y
ao:
	Fn3714(m, 42, 85048)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bu = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	c = g + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = U
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(l3))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	iQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = iQ
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fM
	cz = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv != 1 {
		goto ap
	}
	if U != 1 {
		goto e
	}
	if base.F64_ne(cz, ae) != 0 {
		goto e
	}
z:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fU
	goto y
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		at = 0
		goto aq
	}
	cp = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), cp)), f)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto ar
	}
	cq = Z
as:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cq))
aq:
	au = at
	goto O
ar:
	cq = base.F64_add(Z, cp)
	goto as
j:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bn
	goto k
P:
	if av&-129 != 67 {
		goto at
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eN
	Fn1689(m, b+4560, b+1728, b+1712)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eP
	goto l
v:
	if base.F64_gt(f, float64(0)) != 0 {
		goto au
	}
	aw = 0
av:
	h = aw
	goto Q
au:
	aw = -1
	goto av
w:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eJ
	Fn2481(m, b+2416, b+1696, b+1680)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto l
R:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
at:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eT
	Fn2481(m, b+4560, b+1760, b+1744)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eV
	goto l
d:
	aL = L & int32(int64(q)^int64(int32(-1)))
	if aL != 0 {
		L = aL
		goto L
	}
	goto u
x:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = H
	if H != 1 {
		goto A
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fx != 1 {
		goto A
	}
	iP = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	aG = base.F64_le(aa, iP)
	if aG != 0 {
		goto aw
	}
	cv = float64(0)
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cv
	if aG != 0 {
		goto B
	}
	goto d
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		az = 0
		goto ay
	}
	cr = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cr)), l)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto az
	}
	cs = ab
aA:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cs))
ay:
	aA = az
	goto V
az:
	cs = base.F64_add(ab, cr)
	goto aA
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aC = 0
		goto aB
	}
	ct = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), ct)), n)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto aC
	}
	cu = ac
aD:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cu))
aB:
	aD = aC
	goto Z
aC:
	cu = base.F64_add(ac, ct)
	goto aD
ab:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fw
	Fn1774(m, b+2384, b+1520, b+1504, b+1488)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto d
aa:
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto C
	}
	v = base.I32_trunc_sat_f64_u(f)
aE:
	if 2147483646 < uint32(v) {
		goto D
	}
	if base.F64_ne(f, base.F64_convert_i32_u(v)) != 0 {
		goto D
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fg
	Fn3791(m, base.I32_trunc_sat_f64_u(iO), v, b+1536)
	a = m.M
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fi
aF:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fq
	goto d
C:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aG
	}
	aF = 0
aH:
	v = aF
	goto aE
aG:
	aF = -1
	goto aH
D:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fo
	Fn1774(m, b+2368, b+1584, b+1568, b+1552)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aF
B:
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dk == 0 {
		goto ao
	}
	bq = 4684306012662923264
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = br
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = br
	Fn1787(m, b+4560, b+1440, b+1424, 917785176)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bs
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fE
	if bs == 1 {
		aI = b + 2368
		goto aI
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fG
	Fn1533(m, b+4544, b+1408)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aI = b + 4544
aI:
	o = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aK:
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_s(int32(int64(aK) | int64(q)))
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bt
	Fn1569(m, b+4560, b+1392, 147440, b+1376, 1163528, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fL
	goto d
A:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fB
	aH = Fn3820(m, b+1472, b+1456)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	if aH < 1 {
		goto aL
	}
	cw = float64(0)
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cw
	if 0 < aH {
		goto d
	}
	goto B
aw:
	cv = float64(1)
	goto ax
aL:
	cw = float64(1)
	goto aM
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aJ = 0
		goto aN
	}
	cx = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cx)), o)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto aO
	}
	cy = ad
aP:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cy))
aN:
	aK = aJ
	goto aK
aO:
	cy = base.F64_add(ad, cx)
	goto aP
ap:
	aM = base.I32_wrap_i64(U)
	aN = base.I32_wrap_i64(bv)
	if aN&-129 != 67 {
		goto aQ
	}
	if aM&127 == 67 {
		goto aR
	}
aQ:
	if aN != aM {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cz) == base.I32_trunc_sat_f64_u(ae) {
		goto z
	}
	goto e
aR:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fS
	do = Fn3807(m, b+1360, b+1344)
	a = m.M
	if do == 0 {
		goto e
	}
	goto z
ag:
	aO = base.I32_wrap_i64(bx)
	if aO&-129 != 67 {
		goto aS
	}
	if w&127 == 67 {
		f2 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
		*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f2
		f3 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
		*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f3
		f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f4
		f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f5
		ds = Fn3807(m, b+1296, b+1280)
		a = m.M
		x = base.B2i32(ds == 0)
		goto m
	}
aS:
	if aO != w {
		x = 1
		goto m
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(cB) != base.I32_trunc_sat_f64_u(ag))
	goto m
aT:
	Fn3714(m, 42, 85048)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if ej == 7 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4607182418800017408
aV:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iE
	Fn265(m, b+4560, l1, b+944)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
aW:
	el = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if el == 0 {
		goto aT
	}
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cj
	ck = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ck
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iF
	Fn1569(m, b+4560, b+928, 147520, b+912, 1349792, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iI
	cl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cl
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cm
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iJ
	Fn1569(m, b+4560, b+896, 147504, b+880, 1349864, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
	goto o
q:
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(c+O))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hm
	i2 = *(*float64)(unsafe.Add(a, uint32(c+P)))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i2
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bZ
	i3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = i3
	if bZ != 6 {
		goto aX
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ho
	Fn1937(m, b+2048, b+496)
	a = m.M
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(b0+-1) {
		goto aY
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto E
	}
F:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[16]))))
	Q = a7 * 12
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	dY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	if uint32(dY) <= uint32(C) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17]))) = C + a9
	dZ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(dZ+int32(uint32(C)>>4)))) = uint8(a8)
	s = C
a0:
	D = g + s
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s + 16
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hE
	Fn3788(m, s, ba, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(s)
	cc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cc
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cd
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cb
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hH
	Fn1786(m, b+4560, b+368, b+352, b+336)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hJ
a1:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hL
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	i4 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = i4
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ce
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hO
	Fn3826(m, b+4560, b+320, 85768, 1349432)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cf
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hP
	if base.I32_wrap_i64(cf) != 7 {
		goto a3
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(i5) == 0 {
		goto a4
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = d
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	i6 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hQ
	Fn3826(m, b+2336, b+304, 85768, 1349504)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if d4 != 72 {
		goto a5
	}
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	d5 = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(i7))+12))
	if d5 == 0 {
		goto a6
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hS
	Fn3826(m, b+2272, b+224, 88560, 1349576)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hY
	Fn2474(m, b+2288, b+208, b+192, b+176)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
a7:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = h5
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = d
	ih = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ih
	i8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i8
a9:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iq
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ef == 0 {
		goto ba
	}
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iu
	Fn1569(m, b+4560, b+48, 147520, b+32, 1349648, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iA
	Fn1569(m, b+4560, b+16, 147504, b, 1349720, 1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iC
	goto o
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	O = 9664
	P = 9656
	goto q
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	O = 10016
	P = 10008
	goto q
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	iZ = *(*float64)(unsafe.Add(a, uint32(c)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = iZ
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bV
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hf
	dR = Fn3824(m, b+672, b+656)
	a = m.M
	if dR != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	i0 = *(*float64)(unsafe.Add(a, uint32(c)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = i0
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bW
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hi
	dS = Fn3824(m, b+640, b+624)
	a = m.M
	if dS != 0 {
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = d
	bX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bX
	i1 = *(*float64)(unsafe.Add(a, uint32(c)+1176))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = i1
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1184)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bY
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hl
	a4 = Fn3824(m, b+608, b+592)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	if a4 != 0 {
		goto bc
	}
	a5 = 9664
bd:
	if a4 != 0 {
		goto be
	}
	a6 = 9656
bf:
	O = a5
	P = a6
	goto q
G:
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hc
	goto o
an:
	Fn3714(m, 42, 85048)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if bA == 1 {
		j = cC
		goto bg
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gD
	Fn1533(m, b+4560, b+1008)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	iV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	j = iV
bg:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto bh
	}
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bi:
	if aV&3 == 0 {
		goto r
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gH
	Fn260(m, b+4560, b+992, b+976)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if 1 < uint64(bO+-1) {
		goto bj
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto r
	}
	goto p
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = d
	bD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bD
	ah = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	J = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	bE = base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.I64_extend_i32_u(y) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ah
	if r != 1 {
		goto bk
	}
	if y&255 != 1 {
		goto i
	}
	if base.F64_ne(J, ah) != 0 {
		goto i
	}
	goto c
ai:
	aP = base.I32_wrap_i64(bB)
	aQ = base.I32_wrap_i64(bC)
	if aQ&-129 != 67 {
		goto bl
	}
	if aP&-129 == 67 {
		goto bm
	}
bl:
	if aQ != aP {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cD) == base.I32_trunc_sat_f64_u(cE) {
		goto n
	}
	goto b
bm:
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gh
	dv = Fn3807(m, b+1200, b+1184)
	a = m.M
	if dv == 0 {
		goto b
	}
	goto n
H:
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = d
	bG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bG
	ai = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.I64_extend_i32_u(A) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ai
	if z&255 != 1 {
		goto bn
	}
	if A&255 != 1 {
		goto b
	}
	if base.F64_ne(K, ai) != 0 {
		goto b
	}
	goto c
i:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	iS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	bF = base.I64_extend_i32_u(aR) & 255
	z = aR
	K = iS
	goto H
bk:
	if r&127 != 67 {
		goto bo
	}
	if y&127 == 67 {
		goto bp
	}
bo:
	if r != y&255 {
		bF = bE
		z = r
		K = J
		goto H
	}
	if base.I32_trunc_sat_f64_u(J) != base.I32_trunc_sat_f64_u(ah) {
		goto i
	}
	goto c
bp:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gl
	dw = Fn3807(m, b+1168, b+1152)
	a = m.M
	if dw != 0 {
		goto c
	}
	goto i
bn:
	if z&127 != 67 {
		goto bq
	}
	if A&127 == 67 {
		goto br
	}
bq:
	aS = 255
	if z&aS != A&aS {
		goto b
	}
	if base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(ai) {
		goto b
	}
	goto c
br:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gq
	dx = Fn3807(m, b+1136, b+1120)
	a = m.M
	if dx != 0 {
		goto c
	}
	goto b
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aT = base.I32_trunc_sat_f64_u(iU)
	if aT != 0 {
		goto bs
	}
	cF = float64(0)
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cF
	if aT == 0 {
		goto am
	}
	goto al
bs:
	cF = float64(1)
	goto bt
bh:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aU = 0
		goto bu
	}
	cG = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cG)), j)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto bv
	}
	cH = aj
bw:
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
bu:
	aV = aU
	goto bi
bv:
	cH = base.F64_add(aj, cG)
	goto bw
r:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gK
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bP
	if bP == 1 {
		aW = b + 2464
		goto bx
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gM
	Fn1533(m, b+4560, b+864)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aW = b + 4560
bx:
	p = *(*float64)(unsafe.Add(a, uint32(aW)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto by
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
bz:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gO
	Fn1533(m, b+4544, b+848)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	u = base.F64_neg(cM)
	if base.F64_lt(base.F64_abs(cM), float64(9.223372036854776e+18)) == 0 {
		goto bA
	}
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bB:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(a0 & aY)
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gS
	Fn3826(m, b+4560, b+832, 147520, 1164680)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = V
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gT
	cP = *(*float64)(unsafe.Add(a, uint32(l3)))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bQ != 1 {
		goto bC
	}
	if V != 1 {
		goto g
	}
	if base.F64_eq(cP, cQ) != 0 {
		goto s
	}
g:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g4
	Fn265(m, b+4560, l1, b+736)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g6
	Fn987(m, b+2320, l1, b+720)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	am = *(*float64)(unsafe.Add(a, uint32(c)+1128))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.I64_extend_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if bU != 1 {
		goto bD
	}
	if B != 1 {
		goto f
	}
	if base.F64_ne(cR, am) != 0 {
		goto f
	}
	goto h
bj:
	if bO == 0 {
		goto p
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gJ
	dG = Fn3700(m, b+960)
	a = m.M
	if dG == 0 {
		goto p
	}
	goto r
by:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aX = 0
		goto bE
	}
	cK = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cK)), p)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bF
	}
	cL = ak
bG:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
bE:
	aY = aX
	goto bz
bF:
	cL = base.F64_add(ak, cK)
	goto bG
bA:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aZ = 0
		goto bH
	}
	cN = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cN)), u)
	if base.F64_lt(al, float64(0)) != 0 {
		goto bI
	}
	cO = al
bJ:
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
bH:
	a0 = aZ
	goto bB
bI:
	cO = base.F64_add(al, cN)
	goto bJ
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	iW = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gY
	Fn3826(m, b+4560, b+784, 85768, 1164752)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bS
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gZ
	if base.I32_wrap_i64(bS) != 7 {
		goto bK
	}
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(iX) == 0 {
		goto G
	}
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	iY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iY
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bT
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g2
	dM = Fn3824(m, b+768, b+752)
	a = m.M
	if dM != 0 {
		goto G
	}
	goto g
bC:
	a1 = base.I32_wrap_i64(V)
	a2 = base.I32_wrap_i64(bQ)
	if a2&-129 != 67 {
		goto bL
	}
	if a1&-129 == 67 {
		goto bM
	}
bL:
	if a2 != a1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(cP) == base.I32_trunc_sat_f64_u(cQ) {
		goto s
	}
	goto g
bM:
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gX
	dK = Fn3807(m, b+816, b+800)
	a = m.M
	if dK == 0 {
		goto g
	}
	goto s
bD:
	a3 = base.I32_wrap_i64(bU)
	if a3&-129 != 67 {
		goto bN
	}
	if B&127 == 67 {
		goto bO
	}
bN:
	if a3 != B {
		goto f
	}
	if base.I32_trunc_sat_f64_u(cR) == base.I32_trunc_sat_f64_u(am) {
		goto h
	}
	goto f
bO:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ha
	dP = Fn3807(m, b+704, b+688)
	a = m.M
	if dP == 0 {
		goto f
	}
	goto h
bc:
	a5 = 10032
	goto bd
be:
	a6 = 10024
	goto bf
aX:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	Fn3826(m, b+2304, b+576, 86128, 1688336)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = b8
	b9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b9
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hA
	Fn2479(m, b+4560, b+560, b+544, b+528, b+512)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hC
	goto a2
E:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	Fn3826(m, b+4560, b+464, 86128, 1349360)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = W
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = b3
	b4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hu
	Fn2479(m, b+4560, b+448, b+432, b+416, b+400)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hw
	goto a1
aY:
	if b0 == 0 {
		goto F
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hq
	dT = Fn3700(m, b+480)
	a = m.M
	if dT == 0 {
		goto F
	}
	goto E
aZ:
	d0 = Fn3716(m, a9, a8)
	a = m.M
	s = d0
	goto a0
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = d
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	i9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ci
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = im
	Fn2479(m, b+4560, b+112, b+96, b+80, b+64)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = io
	goto a9
a5:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h7
	Fn3826(m, b+2256, b+288, 88560, 1688408)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = id
	Fn2474(m, b+4560, b+272, b+256, b+240)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ig
	goto a8
a6:
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	bc = 72
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[16]))))
	R = bb * 12
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[17])))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	if uint32(d8) <= uint32(E) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[17]))) = E + bd
	d9 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(E)>>4)))) = uint8(bc)
	t = E
bQ:
	F = g + t
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = t + 16
	be = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h0
	Fn3788(m, t, be, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(t)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h3
	Fn1784(m, b+2288, b+144, b+128)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto a7
bP:
	ea = Fn3716(m, bd, bc)
	a = m.M
	t = ea
	goto bQ
ba:
	Fn3714(m, 42, 85048)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	ja = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	bf = base.I32_trunc_sat_f64_u(ja)
	if bf != 0 {
		goto bR
	}
	cU = float64(0)
bS:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cU
	if bf == 0 {
		goto aW
	}
	goto aV
bR:
	cU = float64(1)
	goto bS
}
func Fn334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cH, b, cI, cJ, Y, Z, A, p, cK, cL, cM, cN, f, cO, aa, cP int32
	var ab, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, e, d, ac, q int32
	var ad, c1, ae, af, ag, c2, ah, ai, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, aj, B, dd, de, df, ak, dg, dh, di, dj, dk, dl, dm, al int32
	var dn, do, dp, dq, dr, ds, am, an, ao, C, r, dt, du, dv, s, D int32
	var dw, dx, dy, dz, dA, dB, dC, ap, aq, dD, ar, as, at, dE, au, av int32
	var dF, dG, dH, dI, dJ, dK, aw, dL, dM, dN, dO, dP, dQ, dR, ax, ay int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, az, d0, aA, d1, d2, aB, d3, aC int32
	var d4, d5, d6, d7, d8, d9, ea, aD, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, t, aE, em, aF, aG, aH, en, aI, aJ, eo, ep, eq, er int32
	var es, et, eu, aK, ev, ew, ex, ey, ez, eA, eB, eC, eD, aL, aM, aN int32
	var E, u, eE, eF, eG, v, F, eH, eI, eJ, eK, eL int32
	var c, eM, eN, eO, eP, eQ, eR, eS, aO, aP, eT, eU, w, eV, eW, eX int64
	var eY, eZ, e0, e1, e2, aQ, aR, aS, e3, aT, e4, e5, e6, e7, e8, e9 int64
	var aU, fa, fb, fc, aV, aW, fd, fe, ff, fg, aX, aY, fh, fi, aZ, a0 int64
	var fj, fk, fl, fm, a1, fn, fo, fp, fq, G, a2, H, fr, fs, ft, fu int64
	var a3, fv, I, fw, fx, fy, fz, fA, a4, fB, fC, fD, fE, fF, a5, fG int64
	var J, fH, fI, fJ, fK, fL, a6, fM, fN, fO, fP, fQ, fR, fS, fT, fU int64
	var a7, fV, fW, a8, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var a9, ba, f9, ga, gb, gc, gd, bb, ge, gf, gg, gh, gi, gj, bc, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, K, L, gv, gw, gx, gy, gz int64
	var gA, gB, gC, gD, gE, bd, gF, be, bf, gG, gH, bg, gI, gJ, gK, gL int64
	var gM, bh, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, bi, bj, bk int64
	var gY, gZ, g0, g1, g2, x, bl, g3, g4, g5, g6, g7, g8, g9, ha, hb int64
	var hc, bm, hd, he, hf, y, bn, hg, hh, hi, hj, hk, hl, bo, bp, N int64
	var O, bq, br, hm, hn, ho, hp, bs, bt, bu, hq, hr, hs, P, z, bv int64
	var bw, bx, ht, hu, hv, hw, hx, hy, hz, hA, hB, by, bz, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, bA, hO, hP, hQ, bB, bC, j int64
	var bD, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, bE, bF, h1, h2, h3 int64
	var h4, h5, h6, bG, bH, o, Q, h7, h8, h9, ia, bI, bJ, bK, ib, ic int64
	var id, ie, ig, R, ih, ii, ij, ik, il, bL, im, in, io, ip, iq, ir int64
	var is, it, iu, bM, iv, iw, bN, ix, iy, bO, bP, iz, iA, iB, iC, iD int64
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, bQ, iO, iP, iQ, iR, iS int64
	var iT, bR, iU, iV, iW, iX, bS, bT, bU, bV, iY, iZ, i0, i1, i2, i3 int64
	var bW, bX, bY, bZ, i4, i5, i6, i7, b0 int64
	var i8, b1, b2, k, b3, S, b4, i9, g, b5, T, b6, ja, jb, b7, b8 float64
	var jc, b9, ca, cb, cc, cd, ce, cf, cg, jd, je, ch, ci, jf, jg, cj float64
	var ck, l, cl, U, cm, jh, h, cn, V, co, ji, cp, cq, jj, cr, cs float64
	var jk, ct, jl, cu, cv, cw, cx, n, cy, W, cz, jm, i, cA, X, cB float64
	var jn, cC, cD, jo, jp, cE, cF, jq, jr, cG float64
	cH = m.G0
	b = cH - 6864
	m.G0 = b
	if 33030144 <= uint32(b+2720) {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cI-(b+2720)) < 131073 {
		goto i
	}
	Fn1437(m, b+2720)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
i:
	c = 0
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
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[16]))))
	A = Y * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	if uint32(cK) <= uint32(p) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17]))) = p + Z
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	cM = 37
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(p)>>4)))) = uint8(cM)
	f = p
C:
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cO+f))) = l1
	aa = 0
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = cP + f + aa
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(aa)
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cQ+f)+4)) = 1
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eN
	Fn3826(m, b+2704, b+2176, 86568, 1508408)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eP
	cS = Fn3806(m, b+2160, 161120, 10)
	a = m.M
	if cS == 0 {
		goto b
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eR
	Fn3826(m, b+2688, b+2144, 98560, 1508480)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if eS&4294967167 != 67 {
		goto j
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aO
	aP = 4686450335214993408
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aO
	Fn1988(m, b+2672, b+2128, -2085094342)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eU
	Fn3826(m, b+2656, b+2112, 98560, 1508552)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = w
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eY
	Fn2474(m, b+2640, b+2096, b+2080, b+2064)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e0
	Fn3826(m, b+2624, b+2048, 209864, 1508624)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if cY != 2 {
		goto j
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.I32_trunc_sat_f64_u(i8) == 0 {
		goto b
	}
j:
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e2
	Fn3826(m, b+4816, b+2032, 161200, 1508696)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aQ
	Fn3826(m, b+4816, b+2016, 170160, 1508768)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aS
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = e3
	aT = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aT
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + f
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	b1 = base.F64_convert_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = b1
	q = e + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))))
	b2 = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = base.I64_extend_i32_u(ad) & 255
	if aS == 1 {
		ae = b + 2672
		goto D
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e5
	Fn1533(m, b+4816, b+2000)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ae = b + 4816
D:
	k = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
F:
	if ad&255 == 1 {
		g = b2
		goto G
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e7
	Fn1533(m, b+4800, b+1984)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	g = i9
G:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
I:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[38]))))
	if c3 != 1 {
		goto b
	}
	ja = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	if base.F64_ne(ja, base.F64_convert_i32_s(ai&ag)) != 0 {
		goto b
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e9
	Fn3826(m, b+4816, b+1968, 148400, 1508840)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aU
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fa
	if base.I32_wrap_i64(aU) != 7 {
		goto k
	}
	jb = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	if base.I32_trunc_sat_f64_u(jb) != 0 {
		goto k
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fc
	Fn3826(m, b+4816, b+1952, 120056, 1508912)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aW
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aW
	Fn336(m, b+2608, c6, b+1936)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fg
	Fn3826(m, b+4816, b+1920, 169760, 1508984)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aX
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fi
	Fn337(m, b+4816, b+1904)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = a0
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fl
	Fn2474(m, b+2592, b+1888, b+1872, b+1856)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(a1+-1) {
		goto J
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto l
	}
m:
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = g2
	Fn3826(m, b+4816, b+1104, 155784, 1512368)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = x
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = x
	if 1 < uint64(x+-1) {
		goto K
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto d
	}
n:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = g8
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	g9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ha
	Fn338(m, b+4816, dQ, b+1072)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(ax)
	ay = e + ax
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[40]))))
	jj = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bm
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hf
	Fn2491(m, b+4816, b+1056, b+1040)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = y
	if 1 < uint64(y+-1) {
		goto L
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto o
	}
e:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bo
	Fn3826(m, b+4816, b+976, 91008, 1512440)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = N
	bq = 4684354116296638464
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = N
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hn
	Fn2474(m, b+4816, b+960, b+944, b+928)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hp
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 33030144 <= uint32(b+4816) {
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dY-(b+4816)) < 131073 {
		goto p
	}
	Fn1437(m, b+4816)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
p:
	az = e + dX
	jk = *(*float64)(unsafe.Add(a, uint32(az)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = jk
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bs
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bt
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(az)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bu
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bt
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hs
	Fn2476(m, b+4768, b+912, b+896, b+880)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ct
	aA = base.I32_wrap_i64(P)
	if uint32(aA) < 3 {
		goto M
	}
	Fn3743(m, f)
	a = m.M
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = ct
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[45]))
	aB = Fn3694(m, d1, 6)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = aB + d3
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aC))) = d2 + 1056
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(aB)
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = z
	bv = 4679805711570436096
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = z
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bw
	bx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = z
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ht
	Fn1872(m, b+4816, b+864, b+848, b+832)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hv
	if aA == 0 {
		goto N
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hz
	Fn1569(m, b+4816, b+816, 170208, b+800, 1512656, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hB
	by = 4684354116296638464
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bz
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bz
	hE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hF
	Fn85(m, b+4816, d6, b+784, b+768, b+752)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d8 == 0 {
		goto O
	}
	hG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hJ
	Fn1569(m, b+4816, b+736, 148400, b+720, 1512728, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hL
k:
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hN
	Fn3826(m, b+4816, b+704, 209648, 1512800)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bA
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hO
	if base.I32_wrap_i64(bA) == 7 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
q:
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h0
	Fn3826(m, b+4816, b+608, 209648, 1512944)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	h1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h4
	Fn2494(m, b+4816, b+592, b+576, b+560)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h6
	Fn3826(m, b+4816, b+544, 161200, 1513016)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bG
	Fn3826(m, b+4816, b+528, 98312, 1513088)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = o
	if 1 < uint64(o+-1) {
		goto Q
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) == 1 {
		goto r
	}
f:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = R
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ih
	if 1 < uint64(R+-1) {
		goto R
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto s
	}
b:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	m.G0 = b + 6864
	return
a:
	return
B:
	cN = Fn3716(m, Z, 37)
	a = m.M
	f = cN
	goto C
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		af = 0
		goto S
	}
	b3 = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), b3)), k)
	if base.F64_lt(S, float64(0)) != 0 {
		goto T
	}
	b4 = S
U:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b4))
S:
	ag = af
	goto F
T:
	b4 = base.F64_add(S, b3)
	goto U
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ah = 0
		goto V
	}
	b5 = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), b5)), g)
	if base.F64_lt(T, float64(0)) != 0 {
		goto W
	}
	b6 = T
X:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b6))
V:
	ai = ah
	goto I
W:
	b6 = base.F64_add(T, b5)
	goto X
t:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bR
	*(*float64)(unsafe.Add(a, uint32(l4))) = cG
	iU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iX
	Fn3826(m, b+2544, b+144, 134296, 1513520)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bS = 4684965719639588864
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	iY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iY
	i0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i1
	Fn2479(m, b+4816, b+128, b+112, b+96, b+80)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i3
	Fn3826(m, b+4816, b+64, 134296, 1513592)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bX
	bY = 4680548431674998784
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i4
	i6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i7
	Fn2479(m, b+4816, b+48, b+32, b+16, b)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto b
u:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	bR = iT
	cG = jr
	goto t
g:
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	aM = 72
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[16]))))
	E = aL * 12
	u = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17])))
	eE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	if uint32(eE) <= uint32(u) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17]))) = u + aN
	eF = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(eF+int32(uint32(u)>>4)))) = uint8(aM)
	v = u
Z:
	F = e + v
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(v)
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iQ
	Fn1786(m, b+2560, b+192, b+176, b+160)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto u
aa:
	Fn3714(m, 42, 85048)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn3714(m, 42, 85048)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn3714(m, 42, 85048)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn3714(m, 42, 85048)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fq
	Fn3826(m, b+4816, b+1824, 170208, 1509056)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = G
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = a2
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l3))) = a2
	H = G & 4294967295
	if H == 7 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 4607182418800017408
ad:
	B = base.I32_wrap_i64(H)
	if B != 33 {
		goto ae
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fs
	Fn1906(m, b+2448, b+1808)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fu
	dd = Fn3806(m, b+1792, 26712, 6)
	a = m.M
	ca = base.F64_convert_i32_s(dd)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = ca
	a3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a3
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fv
ag:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = I
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fw
	if 1 < uint64(I+-1) {
		goto ah
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto v
	}
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = J
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fH
	if 1 < uint64(J+-1) {
		goto ai
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) == 1 {
		goto w
	}
c:
	gD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gE
	Fn3826(m, b+4816, b+1296, 161200, 1512152)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bd
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gF
	if base.I32_wrap_i64(bd) == 0 {
		goto aj
	}
	be = 4685086665918644224
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bf
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bf
	Fn1787(m, b+4816, b+1280, b+1264, 775144822)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bg
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gI
	ap = e + dB
	ck = *(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = ck
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(aq) & 255
	if bg == 1 {
		ar = b + 2512
		goto ak
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gK
	Fn1533(m, b+4800, b+1248)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ar = b + 4800
ak:
	l = *(*float64)(unsafe.Add(a, uint32(ar)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
am:
	if aq&255 == 1 {
		h = ck
		goto an
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gM
	Fn1533(m, b+4784, b+1232)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	h = jh
an:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_s(av | at)
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bh
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bh
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gP
	Fn1569(m, b+4816, b+1216, 170160, b+1200, 1512224, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gR
	dG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dG == 0 {
		goto aq
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gV
	Fn1569(m, b+4816, b+1184, 148400, b+1168, 1512296, 1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gX
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 33030144 <= uint32(b+4816) {
		goto x
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dJ-(b+4816)) < 131073 {
		goto x
	}
	Fn1437(m, b+4816)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
x:
	aw = e + dI
	ji = *(*float64)(unsafe.Add(a, uint32(aw)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ji
	bi = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bi
	bj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bj
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bk
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bj
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g0
	Fn2476(m, b+4768, b+1152, b+1136, b+1120)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
J:
	if a1 == 0 {
		goto m
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fo
	db = Fn3700(m, b+1840)
	a = m.M
	if db == 0 {
		goto m
	}
	goto l
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 2
	jc = *(*float64)(unsafe.Add(a, uint32(l3)))
	aj = base.I32_trunc_sat_f64_u(jc)
	if aj != 0 {
		goto ar
	}
	b9 = float64(0)
as:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = b9
	if aj == 0 {
		goto ag
	}
	goto ad
ar:
	b9 = float64(1)
	goto as
ae:
	ca = base.F64_convert_i32_u(base.B2i32(2 < uint32(B&-5)) & base.B2i32(B&-129 != 67))
	goto af
v:
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fA
	Fn3826(m, b+4816, b+1760, 47120, 1509128)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a4
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fB
	ak = base.I32_wrap_i64(a4)
	if ak != 33 {
		goto at
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fD
	Fn1906(m, b+2432, b+1744)
	a = m.M
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fF
	dg = Fn3806(m, b+1728, 26696, 8)
	a = m.M
	ce = base.F64_convert_i32_s(dg)
au:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = ce
	a5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a5
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fG
	goto h
ah:
	if I == 0 {
		goto h
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fy
	de = Fn3700(m, b+1776)
	a = m.M
	if de == 0 {
		goto h
	}
	goto v
at:
	if ak == 6 {
		goto av
	}
	cd = float64(0)
aw:
	ce = cd
	goto au
av:
	cd = float64(1)
	goto aw
w:
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fL
	Fn3826(m, b+4816, b+1696, 89080, 1509200)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a6
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fM
	if base.I32_wrap_i64(a6) != 1 {
		goto ax
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fO
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	jd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_add(jd, float64(1))
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dk == 0 {
		goto az
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fU
	Fn1569(m, b+4816, b+1664, 89080, b+1648, 1509272, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	al = e + dm
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = a7
	je = *(*float64)(unsafe.Add(a, uint32(al)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = je
	if a7 != 6 {
		goto aA
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fW
	Fn1937(m, b+2416, b+1568)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(a8+-1) {
		goto aB
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) == 1 {
		goto y
	}
z:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	an = 72
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[16]))))
	C = am * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17])))
	dt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	if uint32(dt) <= uint32(r) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17]))) = r + ao
	du = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(r)>>4)))) = uint8(an)
	s = r
aD:
	D = e + s
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(s)
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gg
	Fn1786(m, b+2560, b+1472, b+1456, b+1440)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
aE:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	jg = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	bc = gj
	cj = jg
aF:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bc
	*(*float64)(unsafe.Add(a, uint32(l2))) = cj
	if H != 32 {
		goto aG
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gq
	Fn1909(m, b+4816, b+1344, b+1328, b+1312)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gs
	goto c
ai:
	if J == 0 {
		goto c
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fJ
	dh = Fn3700(m, b+1712)
	a = m.M
	if dh == 0 {
		goto c
	}
	goto w
ax:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fQ
	Fn1524(m, b+4816, b+1680)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto ay
az:
	Fn3714(m, 42, 85048)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f8
	Fn3826(m, b+2512, b+1632, 86128, 1696472)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a9
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gc
	Fn2474(m, b+4816, b+1616, b+1600, b+1584)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	jf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	bc = gd
	cj = jf
	goto aF
y:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f0
	Fn3826(m, b+2528, b+1536, 86128, 1512080)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f6
	Fn2474(m, b+2560, b+1520, b+1504, b+1488)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aE
aB:
	if a8 == 0 {
		goto z
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fY
	dn = Fn3700(m, b+1552)
	a = m.M
	if dn == 0 {
		goto z
	}
	goto y
aC:
	dv = Fn3716(m, ao, an)
	a = m.M
	s = dv
	goto aD
aG:
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gu
	Fn3826(m, b+4816, b+1424, 47120, 1696544)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = L
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gA
	Fn2479(m, b+4816, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gC
	goto c
aq:
	Fn3714(m, 42, 85048)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn3714(m, 42, 85048)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		as = 0
		goto aH
	}
	cl = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cl)), l)
	if base.F64_lt(U, float64(0)) != 0 {
		goto aI
	}
	cm = U
aJ:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cm))
aH:
	at = as
	goto am
aI:
	cm = base.F64_add(U, cl)
	goto aJ
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		au = 0
		goto aK
	}
	cn = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), cn)), h)
	if base.F64_lt(V, float64(0)) != 0 {
		goto aL
	}
	co = V
aM:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(co))
aK:
	av = au
	goto ap
aL:
	co = base.F64_add(V, cn)
	goto aM
d:
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = g6
	goto n
K:
	if x == 0 {
		goto d
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g4
	dP = Fn3700(m, b+1088)
	a = m.M
	if dP != 0 {
		goto n
	}
	goto d
o:
	hi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hl
	Fn339(m, b+4816, b+1008, b+992)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto e
L:
	if y == 0 {
		goto e
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hh
	dT = Fn3700(m, b+1024)
	a = m.M
	if dT == 0 {
		goto e
	}
	goto o
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 2
	jl = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	aD = base.I32_trunc_sat_f64_u(jl)
	if aD != 0 {
		goto aN
	}
	cu = float64(1)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cu
	if aD != 0 {
		goto q
	}
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hQ
	bB = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bB
	bC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bC
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = j
	bD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	Fn1522(m, b+4816, b+688, b+672, b+656)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hS
	ec = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	if ec == 0 {
		goto ab
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hW
	Fn1569(m, b+4816, b+640, 209648, b+624, 1512872, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hY
	goto q
aN:
	cu = float64(0)
	goto aO
r:
	h9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ia
	Fn3826(m, b+4816, b+496, 161200, 1513160)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	Fn3826(m, b+4816, b+480, 170160, 1513232)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bK
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ib
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	t = e + el
	cx = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = cx
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(aE) & 255
	if bK == 1 {
		aF = b + 2624
		goto aP
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = id
	Fn1533(m, b+4816, b+464)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	aF = b + 4816
aP:
	n = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aQ
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aR:
	if aE&255 == 1 {
		i = cx
		goto aS
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ig
	Fn1533(m, b+4800, b+448)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	i = jm
aS:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aT
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aU:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	jn = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(base.B2i32(eo == 1) & base.F64_eq(jn, base.F64_convert_i32_s(aJ&aH)))
	goto f
Q:
	if o == 0 {
		goto f
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h8
	ei = Fn3700(m, b+512)
	a = m.M
	if ei == 0 {
		goto f
	}
	goto r
aQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aG = 0
		goto aV
	}
	cy = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cy)), n)
	if base.F64_lt(W, float64(0)) != 0 {
		goto aW
	}
	cz = W
aX:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
aV:
	aH = aG
	goto aR
aW:
	cz = base.F64_add(W, cy)
	goto aX
aT:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aI = 0
		goto aY
	}
	cA = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cA)), i)
	if base.F64_lt(X, float64(0)) != 0 {
		goto aZ
	}
	cB = X
a0:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cB))
aY:
	aJ = aI
	goto aU
aZ:
	cB = base.F64_add(X, cA)
	goto a0
s:
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = il
	Fn3826(m, b+4816, b+416, 89080, 1513304)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bL
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = im
	if base.I32_wrap_i64(bL) != 1 {
		goto a1
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = io
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	jo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_add(jo, float64(1))
	es = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if es == 0 {
		goto aa
	}
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iu
	Fn1569(m, b+4816, b+384, 89080, b+368, 1513376, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = e + eu
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bM
	jp = *(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = jp
	if bM != 6 {
		goto a3
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iw
	Fn1937(m, b+2240, b+288)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(bN+-1) {
		goto a4
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto A
	}
	goto g
R:
	if R == 0 {
		goto b
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ij
	ep = Fn3700(m, b+432)
	a = m.M
	if ep == 0 {
		goto b
	}
	goto s
a1:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iq
	Fn1524(m, b+4816, b+400)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto a2
a3:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iG
	Fn3826(m, b+2512, b+352, 86128, 1696616)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iM
	Fn2474(m, b+4816, b+336, b+320, b+304)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	jq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	bR = iN
	cG = jq
	goto t
A:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	Fn3826(m, b+2528, b+256, 86128, 1513448)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iE
	Fn2474(m, b+2560, b+240, b+224, b+208)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto u
a4:
	if bN == 0 {
		goto g
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iy
	ev = Fn3700(m, b+272)
	a = m.M
	if ev == 0 {
		goto g
	}
	goto A
Y:
	eG = Fn3716(m, aN, aM)
	a = m.M
	v = eG
	goto Z
}
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bE, b, bF, bG, d, E, F, t, o, bH, bI, bJ, bK, f, bL, p int32
	var G, H, bM, I, bN, J, K, bO, e, bP, L, bQ, bR, N, O, u int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, P, Q, R, S, l, b2 int32
	var T, b3, b4, b5, b6, b7, b8, U, q, V, b9, W, X, ca, Y, Z int32
	var cb, cc, aa, ab, h, cd, ac, ce, cf, cg, ch, ad, ci, cj, ck, cl int32
	var cm, cn, co, cp, ae, cq, cr, cs, ct, cu, v, af, cv, ag, cw, cx int32
	var cy, cz, ah, cA, ai, cB, cC, cD, aj, cE, ak, cF, cG, cH, al, am int32
	var cI, an, ao, ap, cJ, aq, ar, cK, cL, as, g, cM, cN, at, cO, cP int32
	var cQ, cR, cS int32
	var c, au, av, cT, aw, ax, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var ay, c4, c5, c6, c7, c8, c9, da, db, dc, dd, w, de, df, dg, dh int64
	var di, dj, dk, dl, dm, az, dn, do, dp, dq, aA, dr, ds, dt, du, x int64
	var aB, aC, aD, aE, dv, dw, dx, dy, dz, dA, dB, dC, y, dD, dE, dF int64
	var aF, aG, dG, dH, dI, dJ, aH, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, aI, dU, dV, dW, dX, r, dY, dZ, d0, d1, d2, aJ, d3, d4, d5 int64
	var aK, d6, d7, d8, d9, ea, eb, ec, ed, aL, aM, aN, aO, ee, ef, z int64
	var eg, aP, aQ, aR, eh, ei, ej, aS, aT, ek, el, em, en, s, aU, aV int64
	var aW, eo, ep, eq, er, es, et, eu, aX, aY, aZ, a0, a1, ev, ew, ex int64
	var ey, ez, eA, eB, a2, a3, a4, a5, a6, eC, eD, eE, eF, eG, a7, a8 int64
	var eH, eI, a9, eJ, eK, eL, eM, eN, ba, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, bb, e5, e6, e7, bc, bd int64
	var e8, e9, fa, fb, fc, fd, be int64
	var fe, ff, bf, bg, bh, bi, bj, bk, bl, bm, bn, fg, fh, bo, bp, bq float64
	var br, bs, fi, i, bt, A, bu, fj, j, bv, B, bw, fk, fl, fm, fn float64
	var fo, bx, by, fp, fq, bz, n, bA, C, bB, fr, k, bC, D, bD, fs float64
	var ft, fu float64
	bE = m.G0
	b = bE - 5792
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bF-(b+1648)) < 131073 {
		goto f
	}
	Fn1437(m, b+1648)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[16]))))
	t = E * 12
	o = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	if uint32(bH) <= uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17]))) = o + F
	bI = *(*int32)(unsafe.Add(a, _consts[19]))
	bJ = 37
	*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(o)>>4)))) = uint8(bJ)
	f = o
o:
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bL+f))) = l1
	p = f + 32
	G = 0
p:
	H = 0
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	I = bM + p
	*(*uint8)(unsafe.Add(a, uint32(I+-16))) = uint8(H)
	au = 0
	*(*int64)(unsafe.Add(a, uint32(I+-24))) = au
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	J = bN + p
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(J+-8))) = au
	K = G + 2
	if 2 != K {
		p = p + 32
		G = K
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bO+f)+4)) = 2
	e = d + f
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	L = d + bP
	av = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[51]))))
	fe = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = av
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cT
	Fn3826(m, b+1600, b+1216, 85760, 1443032)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ax
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aw
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c1
	Fn3653(m, b+3744, b+1200, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(N)
	O = d + N
	ff = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = ff
	u = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = base.I64_extend_i32_u(u) & 255
	if 1 < uint32((u+-1)&255) {
		goto q
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto g
	}
b:
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cR == 0 {
		goto r
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fd
s:
	m.G0 = b + 5792
	return
a:
	return
n:
	bK = Fn3716(m, F, 37)
	a = m.M
	f = bK
	goto o
t:
	Fn3714(m, 42, 85048)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ay+-1) {
		goto u
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto h
	}
	goto b
q:
	if u&255 == 0 {
		goto b
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c3
	bS = Fn3700(m, b+1120)
	a = m.M
	if bS == 0 {
		goto b
	}
	goto g
h:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c7
	Fn328(m, b+1632, bU, b+1088)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c9
	Fn3826(m, b+1616, b+1072, 197760, 1443104)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = db
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dd
	Fn336(m, b+1536, bX, b+1056)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = w
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = de
	if 1 < uint64(w+-1) {
		goto v
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l5)))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		goto c
	}
i:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l5))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dm
	Fn2491(m, b+1520, b+1024, b+1008)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(az+-1) {
		goto w
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto d
	}
	goto b
u:
	if ay == 0 {
		goto b
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c5
	bT = Fn3700(m, b+1104)
	a = m.M
	if bT == 0 {
		goto b
	}
	goto h
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 4663679724281659392
	goto i
v:
	if w == 0 {
		goto c
	}
	df = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dg
	bZ = Fn3700(m, b+1040)
	a = m.M
	if bZ != 0 {
		goto i
	}
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(P)
	Q = d + P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[38]))))
	bn = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = base.I64_extend_i32_u(R) & 255
	S = 2
	Fn1521(m, b+3744, S)
	a = m.M
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dq
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	l = d + base.I32_trunc_sat_f64_u(fg)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(R)
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = bn
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if T != 0 {
		goto x
	}
	b3 = Fn3794(m, 197920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(b3)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dt
	Fn2030(m, b+3744, b+976, 1076048, b+960)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
y:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	x = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = du
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = x
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto z
	}
	Fn3743(m, f)
	a = m.M
z:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	Fn3826(m, b+3744, b+944, 169760, 1443176)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aD
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dw
	Fn337(m, b+1584, b+928)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dC
	Fn2474(m, b+3744, b+912, b+896, b+880)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = y
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dD
	if 1 < uint64(y+-1) {
		goto A
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto j
	}
k:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = d + cc
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dN
	fk = *(*float64)(unsafe.Add(a, uint32(aa)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fk
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dR
	ab = 3
	Fn1521(m, b+1440, ab)
	a = m.M
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	h = d + base.I32_trunc_sat_f64_u(fl)
	cd = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cd)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4684776053883797504
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fm
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dS)
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fn
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dT)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if ac != 0 {
		goto B
	}
	ce = Fn3794(m, 197952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(ce)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dW
	Fn2030(m, b+3744, b+784, 1076192, b+768)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
C:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dX
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = r
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d2
	Fn2479(m, l4, b+752, b+736, b+720, b+704)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = d + ch
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[40]))))
	fo = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d5
	Fn2491(m, l6, b+688, b+672)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aK+-1) {
		goto D
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l6)))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto l
	}
e:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ed
	Fn3826(m, b+1488, b+608, 91008, 1443248)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aM
	aN = 4684354116296638464
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ef
	Fn2474(m, b+3744, b+592, b+576, b+560)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = z
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eg
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = fp
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto E
	}
	Fn3743(m, f)
	a = m.M
E:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 33030144 <= uint32(b+3744) {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(co-(b+3744)) < 131073 {
		goto m
	}
	Fn1437(m, b+3744)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
m:
	ae = d + cn
	fq = *(*float64)(unsafe.Add(a, uint32(ae)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = fq
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aP
	aQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aQ
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = aR
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ej
	Fn2476(m, b+3696, b+544, b+528, b+512)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aS = 4684354116296638464
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aT
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = en
	Fn85(m, b+3744, cr, b+496, b+480, b+464)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	cu = 0
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	af = Fn3694(m, cu, 6)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = af + cv
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ag))) = v + 1345
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(af)
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = s
	aU = 4679805711570436096
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aV
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eo
	Fn1872(m, b+1472, b+448, b+432, b+416)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if ct == 0 {
		goto t
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = es
	Fn1569(m, b+1456, b+400, 170208, b+384, 1443464, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	Fn3826(m, b+3744, b+368, 134296, 1443536)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aX
	cz = 0
	ah = Fn3694(m, cz, 6)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = ah + cA
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ai))) = v + 1346
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(ah)
	aZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aZ
	a0 = 4684965719639588864
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ez
	Fn2479(m, b+3744, b+352, b+336, b+320, b+304)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eB
	Fn3826(m, b+3744, b+288, 134296, 1443680)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a2
	cD = 0
	aj = Fn3694(m, cD, 6)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = aj + cE
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak))) = v + 1347
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(aj)
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a4
	a5 = 4680548431674998784
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eG
	Fn2479(m, b+3744, b+272, b+256, b+240, b+224)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a7 = 4685086665918644224
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a8
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	Fn1787(m, b+3744, b+208, b+192, 775144822)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a9
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eJ
	al = d + cG
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[35]))))
	bz = *(*float64)(unsafe.Add(a, uint32(al)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = base.I64_extend_i32_u(am) & 255
	if a9 == 1 {
		an = b + 1488
		goto F
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eL
	Fn1533(m, b+3744, b+176)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	an = b + 3744
F:
	n = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
H:
	if am&255 == 1 {
		k = bz
		goto I
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eN
	Fn1533(m, b+3728, b+160)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	k = fr
I:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_s(ar | ap)
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ba
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eQ
	Fn1569(m, b+3712, b+144, 170160, b+128, 1076264, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(l5)))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eT
	Fn346(m, b+3744, b+112, b+96, b+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
L:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e0
	as = 4
	Fn1521(m, b+3744, as)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e2
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	g = d + base.I32_trunc_sat_f64_u(fs)
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ft
	cM = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4684776053883797504
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4607182418800017408
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(e3)
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cN)
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = fu
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(e4)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	if at != 0 {
		goto M
	}
	cO = Fn3794(m, 197992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(cO)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e7
	Fn2030(m, b+3744, b+64, 1076336, b+48)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
N:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bd
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn2494(m, b+3744, b+32, b+16, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
w:
	if az == 0 {
		goto d
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = do
	b1 = Fn3700(m, b+992)
	a = m.M
	if b1 != 0 {
		goto b
	}
	goto d
x:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(T)
	goto y
j:
	aF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aF
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = bq
	q = d + U
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aG
	br = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = br
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))))
	bs = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = base.I64_extend_i32_u(V) & 255
	if aG == 1 {
		i = br
		goto O
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dH
	Fn1533(m, b+3744, b+848)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	i = fi
O:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
Q:
	if V&255 == 1 {
		j = bs
		goto R
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dJ
	Fn1533(m, b+3728, b+832)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	j = fj
R:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_s(Z | X)
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aH
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aH
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dM
	Fn1569(m, b+3744, b+816, 170160, b+800, 1076120, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto L
A:
	if y == 0 {
		goto k
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dF
	b8 = Fn3700(m, b+864)
	a = m.M
	if b8 == 0 {
		goto k
	}
	goto j
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		W = 0
		goto U
	}
	bt = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bt)), i)
	if base.F64_lt(A, float64(0)) != 0 {
		goto V
	}
	bu = A
W:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bu))
U:
	X = W
	goto Q
V:
	bu = base.F64_add(A, bt)
	goto W
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Y = 0
		goto X
	}
	bv = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bv)), j)
	if base.F64_lt(B, float64(0)) != 0 {
		goto Y
	}
	bw = B
Z:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bw))
X:
	Z = Y
	goto T
Y:
	bw = base.F64_add(B, bv)
	goto Z
B:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ac)
	goto C
l:
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eb
	Fn339(m, b+3744, b+640, b+624)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto e
D:
	if aK == 0 {
		goto e
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	cj = Fn3700(m, b+656)
	a = m.M
	if cj == 0 {
		goto e
	}
	goto l
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ao = 0
		goto aa
	}
	bA = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bA)), n)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ab
	}
	bB = C
ac:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bB))
aa:
	ap = ao
	goto H
ab:
	bB = base.F64_add(C, bA)
	goto ac
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aq = 0
		goto ad
	}
	bC = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bC)), k)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ae
	}
	bD = D
af:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bD))
ad:
	ar = aq
	goto K
ae:
	bD = base.F64_add(D, bC)
	goto af
M:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(at)
	goto N
r:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto s
}
func Fn1049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c3, b, c4, c5, e, ab, ac, F, o, c6, c7, c8, c9, i, da, p int32
	var ad, ae, db, af, dc, ag, ah, dd, c, ai, aj, de, df, ak, al, am int32
	var dg, dh, di, dj, dk, dl, dm, an, ao, ap, G, q, dn, do, dp, l int32
	var r, aq, dq, dr, ds, s, ar, as, dt, at, du, dv, dw, dx, dy, dz int32
	var dA, au, av, dB, dC, dD, aw, dE, dF, dG, dH, dI, dJ, ax, ay, j int32
	var az, dK, dL, H, aA, aB, aC, I, t, dM, dN, dO, dP, k, dQ, aD int32
	var u, aE, v, dR, aF, dS, dT, aG, dU, dV, aH, dW, dX, dY, dZ, d0 int32
	var aI, d1, aJ, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var aK, aL, ef, eg, eh, aM, ei, aN, aO, ej, ek, el, em, en, aP, aQ int32
	var eo, aR, ep, aS, eq, aT, er, es, et, eu, ev, ew, J, K, aU, ex int32
	var aV, ey, aW, aX, ez, eA, eB, eC, eD, eE, L, aY, N, eF, aZ, a0 int32
	var a1, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, O int32
	var eU, eV int32
	var d, a2, a3, a4, eW, a5, a6, eX, eY, a7, eZ, e0, a8, a9, e1, e2 int64
	var e3, e4, P, ba, bb, bc, bd, be, e5, e6, e7, e8, e9, fa, fb, fc int64
	var bf, fd, fe, ff, fg, fh, fi, fj, bg, bh, bi, bj, bk, fk, fl, fm int64
	var bl, fn, fo, fp, fq, fr, fs, w, bm, ft, fu, bn, bo, fv, fw, fx int64
	var fy, fz, fA, bp, bq, br, bs, bt, bu, fB, fC, bv, bw, x, fD, fE int64
	var fF, fG, fH, fI, bx, by, bz, bA, y, fJ, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, bB, fT, bC, fU, fV, fW, bD, bE, bF, bG, fX, fY, bH int64
	var fZ, Q, bI, f0, f1, f2, f3, bJ, bK, f4, f5, f6, f7, f8, bL, f9 int64
	var ga, gb, bM, gc, gd, bN, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int64
	var gp, bO, gq, bP, bQ, bR, gr, bS, bT, R, gs, gt, gu, bU, gv, gw int64
	var gx, gy, gz, gA, gB, gC, bV, bW, S, T, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, bX, gL, bY, bZ, gM, gN, gO, gP, gQ, b0, b1, z, gR, gS int64
	var b2, b3, b4, gT, gU, gV, gW, gX, b5, gY, b6, b7, A, gZ, g0, g1 int64
	var g2, g3, g4, b8, b9, U, V, B, g5, g6, g7, g8, g9, ha, ca, hb int64
	var hc, cb, hd, cc, he, hf, hg, hh, cd, ce, cf, hi, hj, C, hk, hl int64
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, W, X, hx, hy, hz int64
	var hA, hB, hC, hD, hE, cg, hF, ch, ci, hG, hH, Y, hI, hJ, cj, ck int64
	var hK, hL, Z, hM, hN, hO, hP, hQ, cl, cm, cn, co, aa, hR, hS, hT int64
	var cp, f, cq, cr, hU, hV, cs, ct, hW, cu, hX, hY, hZ, g, cv, cw int64
	var h0, h1, cx, h2, h3, h4, cy, h5, cz, cA, h6, h7, h8, h9, h, cB int64
	var cC, ia, ib int64
	var ic, id, ie, cD, ig, cE, ih, ii, ij, ik, n, D, cF, cG, cH, cI float64
	var il, cJ, cK, cL, im, in, io, cM, E, ip, iq, ir, is, it, iu, cN float64
	var iv, cO, cP, cQ, iw, ix, iy, iz, iA, iB, cR, cS, cT, cU, iC, iD float64
	var iE, iF, cV, iG, cW, cX, cY, cZ, c0, c1, c2, iH, iI, iJ, iK, iL float64
	var iM float64
	_ = dt
	c3 = m.G0
	b = c3 - 4720
	m.G0 = b
	if 33030144 <= uint32(b+2656) {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c4-(b+2656)) < 131073 {
		goto l
	}
	Fn1437(m, b+2656)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
l:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[16]))))
	F = ab * 12
	o = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	if uint32(c6) <= uint32(o) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17]))) = o + ac
	c7 = *(*int32)(unsafe.Add(a, _consts[19]))
	c8 = 37
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(o)>>4)))) = uint8(c8)
	i = o
v:
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(da+i))) = l1
	p = i + 32
	ad = 0
w:
	ae = 0
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	af = db + p
	*(*uint8)(unsafe.Add(a, uint32(af+-16))) = uint8(ae)
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(af+-24))) = a2
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = dc + p
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(ag+-8))) = a2
	ah = ad + 2
	if 2 != ah {
		p = p + 32
		ad = ah
		goto w
	}
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dd+i)+4)) = 2
	c = e + i
	ic = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ic
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(a3)
	if uint32(base.I32_wrap_i64(a3)) < 3 {
		goto x
	}
	Fn3743(m, i)
	a = m.M
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(ai)
	aj = e + ai
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+912)))
	id = *(*float64)(unsafe.Add(a, uint32(aj)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a4
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eW
	Fn3826(m, b+2608, b+1984, 85768, 1375208)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if df == 7 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 4607182418800017408
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(al)
	am = e + al
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(am)+912)))
	ig = *(*float64)(unsafe.Add(a, uint32(am)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a5
	if a5 == 0 {
		goto A
	}
	a6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a6
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eY
	a7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a6
	Fn1569(m, b+2544, b+1968, 85864, b+1952, 1375280, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
B:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e0
	Fn3826(m, b+2640, b+1936, 182656, 1375352)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a8
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e2
	Fn2481(m, b+4704, b+1920, b+1904)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = e4
	cE = *(*float64)(unsafe.Add(a, uint32(l4)))
	P = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if P != 0 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(cE) != 0 {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if dj != 72 {
		goto C
	}
	ih = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dk = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ih))+12))
	if dk == 0 {
		goto D
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ba
	Fn3826(m, b+2576, b+1520, 88560, 1375424)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bd
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ii = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = be
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bd
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e7
	Fn2474(m, b+4704, b+1504, b+1488, b+1472)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = e9
E:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fj
c:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fS
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	im = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bB
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fT
	Fn3826(m, b+4704, b+1408, 88368, 1375784)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bC
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fU
	if base.I32_wrap_i64(bC) != 0 {
		goto b
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.I32_trunc_sat_f64_u(in) != 0 {
		goto b
	}
	fV = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fV
	fW = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fW
	Fn3826(m, b+4704, b+1392, 92344, 1375856)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bD
	Fn3826(m, b+4704, b+1376, 92360, 1375928)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bF
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fY
	Fn2485(m, l2, b+1360, b+1344)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	io = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bH
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fZ
	Fn3826(m, b+4704, b+1328, 84520, 1376000)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Q
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bI
	if Q&4294967167 != 67 {
		goto F
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = f1
G:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = f3
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bK
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = base.I64_extend_i32_u(ax) & 255
	ay = 4
	Fn1521(m, b+4704, ay)
	a = m.M
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = f5
	E = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	j = e + base.I32_trunc_sat_f64_u(E)
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = ip
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(f6)
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = iq
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(f7)
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = ir
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(f8)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = cM
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	if az != 0 {
		goto H
	}
	dK = Fn3794(m, 182888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(dK)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bL
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gb
	Fn2030(m, b+4704, b+1312, 1070504, b+1296)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
I:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = E
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	H = base.I32_wrap_i64(bM)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	if uint32(H) < 3 {
		goto J
	}
	Fn3743(m, i)
	a = m.M
J:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	is = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = base.I64_extend_i32_u(aA) & 255
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[16]))))
	I = aB * 12
	t = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	dM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	if uint32(dM) <= uint32(t) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17]))) = t + aC
	dN = *(*int32)(unsafe.Add(a, _consts[19]))
	dO = 72
	*(*uint8)(unsafe.Add(a, uint32(dN+int32(uint32(t)>>4)))) = uint8(dO)
	k = t
L:
	dQ = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	u = aD + k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	aE = k + 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	base.MemoryFill(m, aD+aE, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = E
	Fn1521(m, b+4704, 2)
	a = m.M
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gd
	it = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	v = e + base.I32_trunc_sat_f64_u(it)
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = E
	dR = 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(dR)
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	if aF != 0 {
		goto M
	}
	dS = Fn3794(m, 182936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(dS)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bN
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gg
	Fn2030(m, b+4704, b+1280, 1070576, b+1264)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
N:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gi
	aG = 0
	Fn3791(m, k, aG, b+1248)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+k))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(k)
	if aA&255 == aG {
		goto O
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gm
	Fn1569(m, b+4704, b+1232, 88368, b+1216, 1376072, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gp
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	iu = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bO
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gq
	Fn3826(m, b+4704, b+1200, 88696, 1376144)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bP
	aH = Fn3806(m, b+1184, 88712, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	if aH != 0 {
		goto P
	}
	cN = float64(1)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = cN
	if aH != 0 {
		goto R
	}
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	iv = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bR
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gr
	Fn3826(m, b+4704, b+1168, 88696, 1376216)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bS
	dX = Fn3806(m, b+1152, 88728, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	if dX != 0 {
		goto S
	}
	cO = float64(1)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = cO
R:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = R
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gs
	if 1 < uint64(R+-1) {
		goto U
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) == 1 {
		goto n
	}
b:
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ix = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bX
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gL
	Fn3826(m, b+4704, b+992, 88696, 1376504)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bY
	d6 = Fn3806(m, b+976, 88712, 9)
	a = m.M
	if d6 != 0 {
		goto V
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gN
	d7 = Fn3806(m, b+944, 88728, 8)
	a = m.M
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gO
	iy = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = iy
	if d7 == 0 {
		goto W
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gQ
	Fn3826(m, b+4704, b+928, 88744, 1376648)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = b1
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b0
	Fn1050(m, b+4704, d9, b+912)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gS
	eb = Fn3824(m, b+896, b+880)
	a = m.M
	if eb == 0 {
		goto X
	}
	iz = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = iz
	b2 = 4680834854454034432
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b3
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gT
	Fn1888(m, b+4704, b+864, b+848)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if base.F64_eq(iA, float64(0)) != 0 {
		goto Y
	}
X:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gV
	Fn3712(m, b+752)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
u:
	c9 = Fn3716(m, ac, 37)
	a = m.M
	i = c9
	goto v
o:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h
	cB = 4685543512999985152
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cB
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	Fn1519(m, b+2192, b+672, b+656, b+640, b+624)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ib
	Fn3712(m, b+608)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h8 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h9
	m.G0 = b + 4720
	return
Z:
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	iM = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h5
	Fn3826(m, b+4704, b+240, 88744, 1377512)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cA
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	Fn1050(m, b+4704, eR, b+224)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h7
	Fn3712(m, b+208)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	iL = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cx
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h2
	Fn3826(m, b+4704, b+272, 3152, 1377440)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h4
	O = b + 2560
	goto p
q:
	Fn3714(m, 42, 87936)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn3714(m, 42, 85048)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g
	cv = 4685532517883707392
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cv
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	Fn1519(m, b+2272, b+832, b+816, b+800, b+784)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h1
	Fn3712(m, b+768)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn3714(m, 42, 85048)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn3714(m, 42, 85048)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn3714(m, 42, 85048)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	ie = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	ak = base.I32_trunc_sat_f64_u(ie)
	if ak != 0 {
		goto ad
	}
	cD = float64(0)
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cD
	if ak == 0 {
		goto B
	}
	goto z
ad:
	cD = float64(1)
	goto ae
m:
	n = *(*float64)(unsafe.Add(a, uint32(c)+24))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = n
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bl != 1 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	ar = base.B2i32(s != 1) | base.F64_ne(D, n)
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(ar)
	if ar != 0 {
		goto d
	}
	goto c
C:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bg
	Fn3826(m, b+2496, b+1584, 88560, 1689200)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bj
	ik = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = ik
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bi
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bk
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fm
	Fn2474(m, b+2624, b+1568, b+1552, b+1536)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
D:
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fa
	ij = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = ij
	an = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	ao = 72
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[16]))))
	G = an * 12
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17])))
	dn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	if uint32(dn) <= uint32(q) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17]))) = q + ap
	do = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(q)>>4)))) = uint8(ao)
	l = q
ah:
	r = e + l
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l + 16
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fc
	Fn3788(m, l, aq, b+1456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(l)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bf
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ff
	Fn1784(m, b+4704, b+1440, b+1424)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fh
	goto E
ag:
	dp = Fn3716(m, ap, ao)
	a = m.M
	l = dp
	goto ah
d:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fs
	Fn3826(m, b+4704, b+1856, 182624, 1375496)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = w
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = w
	if 1 < uint64(w+-1) {
		goto ai
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) != 1 {
		goto f
	}
r:
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bv
	il = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = il
	if bv != 32 {
		goto aj
	}
	bw = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bw
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cJ
	av = e + au
	x = int64(*(*uint8)(unsafe.Add(a, uint32(av)+3696)))
	cK = *(*float64)(unsafe.Add(a, uint32(av)+3688))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = x
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = x
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fG
	Fn1909(m, b+4704, b+1632, b+1616, b+1600)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fI
ak:
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cE
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto al
	}
	Fn3743(m, i)
	a = m.M
al:
	fP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fQ
	goto c
af:
	as = base.I32_wrap_i64(bl)
	if as&-129 != 67 {
		goto am
	}
	if s&127 == 67 {
		goto an
	}
am:
	if as == s {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 4607182418800017408
	goto d
an:
	fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fq
	at = Fn3807(m, b+1888, b+1872)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	if at != 0 {
		goto ap
	}
	cG = float64(1)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = cG
	if at != 0 {
		goto c
	}
	goto d
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	dt = base.B2i32(base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(n))
	if base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(n) {
		goto ar
	}
	cF = float64(0)
as:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = cF
	if base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(n) {
		goto d
	}
	goto c
ar:
	cF = float64(1)
	goto as
ap:
	cG = float64(0)
	goto aq
f:
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dw == 0 {
		goto ac
	}
	bn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bn
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bo
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fv
	Fn1569(m, b+4704, b+1824, 182624, b+1808, 1375568, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fy
	fz = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fz
	fA = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fA
	Fn3826(m, b+2560, b+1792, 84560, 1375640)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bp
	Fn3826(m, b+2512, b+1776, 84576, 1375712)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	br = 4685517674476732416
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bt
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fC
	Fn2474(m, b+2592, b+1760, b+1744, b+1728)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto r
ai:
	if w == 0 {
		goto f
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fu
	dv = Fn3700(m, b+1840)
	a = m.M
	if dv != 0 {
		goto r
	}
	goto f
aj:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bx
	Fn3826(m, b+2480, b+1712, 47120, 1689272)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = e + dD
	cL = *(*float64)(unsafe.Add(a, uint32(aw)+3688))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cL
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bA
	y = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+3696)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = y
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bA
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fM
	Fn2479(m, b+4704, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fO
	goto ak
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676840878466138112
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(az)
	goto I
K:
	dP = Fn3716(m, aC, 72)
	a = m.M
	k = dP
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aF)
	goto N
P:
	cN = float64(0)
	goto Q
S:
	cO = float64(0)
	goto T
n:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[45]))
	aI = Fn3694(m, dZ, 6)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = aI + d1
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d0 + 501
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(aI)
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bU
	iw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = iw
	if bU != 32 {
		goto at
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gA
	Fn1909(m, b+4704, b+1040, b+1024, b+1008)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gC
	goto b
U:
	if R == 0 {
		goto b
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gu
	dY = Fn3700(m, b+1136)
	a = m.M
	if dY == 0 {
		goto b
	}
	goto n
at:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bV
	Fn3826(m, b+4704, b+1120, 47120, 1689344)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = S
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gI
	Fn2479(m, b+4704, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gK
	goto b
V:
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	iK = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cu
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hX
	Fn3826(m, b+4704, b+960, 3152, 1376576)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hZ
	O = b + 2592
	goto p
W:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gX
	Fn3826(m, b+4704, b+736, 88696, 1376720)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = b5
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gY
	if b5&4294967167 != 67 {
		goto au
	}
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b6
	iB = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = iB
	if b6 != 32 {
		goto av
	}
	b7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = b7
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = base.F64_convert_i32_u(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cR
	aL = e + aK
	A = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+3696)))
	cS = *(*float64)(unsafe.Add(a, uint32(aL)+3688))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g2
	Fn1909(m, b+4704, b+352, b+336, b+320)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = g4
g:
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	iF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hF
	Fn3826(m, b+4704, b+304, 88696, 1377368)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	ev = Fn3806(m, b+288, 88712, 9)
	a = m.M
	if ev != 0 {
		goto aa
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hH
	ew = Fn3806(m, b+256, 88728, 8)
	a = m.M
	if ew != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cV = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cV
	aU = e + J
	*(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[67]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = base.I64_extend_i32_u(K)
	*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[68]))) = uint8(K)
	if uint32(K) < 3 {
		goto aw
	}
	Fn3743(m, J)
	a = m.M
aw:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = e + ex
	ey = 2
	*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[69]))) = uint8(ey)
	*(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[70]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 37
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(aW)
	aX = e + aW
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[71]))))
	iG = *(*float64)(unsafe.Add(a, uint32(aX)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Y
	if 1 < uint64(Y+-1) {
		goto ax
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) != 1 {
		goto h
	}
s:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = Z
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hM
	if 1 < uint64(Z+-1) {
		goto ay
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) != 1 {
		goto i
	}
t:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aa
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hR
	if 1 < uint64(aa+-1) {
		goto az
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) != 1 {
		goto e
	}
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(a0)
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 37
	a1 = e + a0
	iJ = *(*float64)(unsafe.Add(a, uint32(a1)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = iJ
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b))) = hW
	Fn3712(m, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(aN)
	aO = e + aN
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[10]))))
	cU = *(*float64)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(l2))) = cU
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ca
	if ca != 7 {
		goto aA
	}
	if base.I32_trunc_sat_f64_u(cU) == 0 {
		goto k
	}
aA:
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hc
	Fn3826(m, b+4704, b+720, 183432, 1376792)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cb
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 4636737291354636288
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = cc
	if cb != cc {
		goto aB
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_gt(iC, float64(100)) == 0 {
		goto k
	}
	goto o
av:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b8
	Fn3826(m, b+4704, b+432, 47120, 1689416)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = V
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = e + eh
	cT = *(*float64)(unsafe.Add(a, uint32(aM)+3688))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = U
	B = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+3696)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g8
	Fn2479(m, b+4704, b+416, b+400, b+384, b+368)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ha
	goto g
k:
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cd
	iD = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(l2))) = iD
	if cd == 0 {
		goto ab
	}
	ce = 4680835953965662208
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cf
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	Fn1569(m, b+4704, b+592, 88696, b+576, 1376864, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = C
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hk
	if C == 0 {
		goto q
	}
	if C != 7 {
		goto aC
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.I32_trunc_sat_f64_u(iE) == 0 {
		goto q
	}
aC:
	en = 0
	aP = *(*int32)(unsafe.Add(a, _consts[45]))
	aQ = Fn3694(m, en, 6)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = aQ + eo
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aR))) = aP + 502
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(aQ)
	ep = 0
	aS = Fn3694(m, ep, 6)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = aS + eq
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aT))) = aP + 503
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(aS)
	if base.I32_wrap_i64(C) != 32 {
		goto aD
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hq
	Fn1909(m, b+4704, b+480, b+464, b+448)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hs
	goto g
aB:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hh
	ek = Fn3820(m, b+704, b+688)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == -1 {
		goto o
	}
	goto k
aD:
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hw
	Fn3826(m, b+4704, b+560, 47120, 1689488)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hC
	Fn2479(m, b+4704, b+544, b+528, b+512, b+496)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hE
	goto g
h:
	cj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cj
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	hK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hL
	eA = Fn3824(m, b+176, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_s(eA)
	goto s
ax:
	if Y == 0 {
		goto h
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hJ
	ez = Fn3700(m, b+192)
	a = m.M
	if ez != 0 {
		goto s
	}
	goto h
i:
	hP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hQ
	Fn3826(m, b+4704, b+128, 146928, 1377584)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cm
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cn
	co = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	eD = Fn3824(m, b+112, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	if eD != 0 {
		goto aE
	}
	c0 = float64(1)
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = c0
	goto t
ay:
	if Z == 0 {
		goto i
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hO
	eB = Fn3700(m, b+144)
	a = m.M
	if eB != 0 {
		goto t
	}
	goto i
aE:
	c0 = float64(0)
	goto aF
e:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(L)
	aY = e + L
	iH = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[75]))) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 37
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[76]))) = uint8(cp)
	if uint32(base.I32_wrap_i64(cp)) < 3 {
		goto aG
	}
	Fn3743(m, L)
	a = m.M
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(N)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f
	cq = 4685551484459286528
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cq
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	Fn1519(m, b+4704, b+64, b+48, b+32, b+16)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hV
	aZ = e + N
	iI = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[77]))) = iI
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[78]))) = uint8(cs)
	if uint32(base.I32_wrap_i64(cs)) < 3 {
		goto j
	}
	Fn3743(m, N)
	a = m.M
	goto j
az:
	if aa == 0 {
		goto e
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hT
	eE = Fn3700(m, b+80)
	a = m.M
	if eE != 0 {
		goto j
	}
	goto e
	goto e
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var r, cc, b, aY, k, g, l, W, X, Y, Z, aa, at, cd, ce, aZ int32
	var Q, ab, au, ac, av, cf, aw, ax, a0, a1, cg, ch, a2, ay, az, R int32
	var a3, ci, cj, a4, ck, a5, cl, a6, a7, ad, ae, af, ag, ah, a8, aA int32
	var cm, a9, cn, co, ba, aB, aC, S, bb, cp, cq, bc, cr, bd, cs, be int32
	var bf, i, h, e, d, c, bg, bh, bi, ct, cu, cv, bj, cw, bk, cx int32
	var aD, bl, cy, cz, cA, cB, cC, cD, aE, bm, ai, bn, cE, bo, bp, bq int32
	var aj, br, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, bs, bt, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, E, F, cY, cZ, c0, c1, aF, aG, aH int32
	var u, aI, G, w, c2, c3, c4, bu, c5, c6, c7, c8, o, c9, aJ, H int32
	var x, s, bv, aK, da, db, dc, dd, de, df, dg, dh, q, di, dj, dk int32
	var aL, I, y, t, bw, aM, dl, dm, dn, do, dp, dq, dr, z, ds, dt int32
	var du, dv, ak, al, am, dw, dx, T, U, V, A, J, K, L, N, aN int32
	var bx, dy, dz, dA, aO, aP, aQ, dB, by, bz, aR, bA, bB, dC, aS, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL int32
	var bC, an, ao, ap, bD, aT, aq, ar, j, f, bE, aU, bF, bG, aV, bH float64
	var dM, dN, dO, aW, bI, p, O, P, dP, dQ, dR float64
	var n, as, bJ, bK, v, dS, dT, dU, dV, dW, dX, dY, dZ, d0, bL, d1 int64
	var d2, d3, d4, bM, bN, d5, d6, d7, d8, bO, bP, d9, ea, eb, ec, ed int64
	var ee, bQ, bR, ef, eg, bS, bT, bU, bV, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, bW, bX, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, aX, eU, eV, eW, eX, eY, eZ, e0, B, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, bY, bZ, fj int64
	var b0, fk, fl, fm, fn, fo, fp, fq, b1, fr, fs, ft, b2, C, b3, b4 int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, b5, D, b6, b7, fT, b8, fU int64
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var b9, gs, gt, ca, gu, gv, gw, gx, gy, gz, gA, gB, gC, cb, gD, gE int64
	_, _, _, _, _, _, _, _, _, _, _ = ch, ci, cm, co, cp, cz, cB, cC, cH, cY, dw
	r = 0
	bC = float64(0)
	cc = m.G0
	b = cc - 3792
	m.G0 = b
	aY = -1
	k = r
	g = r
	l = r
	W = r
	an = bC
	X = r
	Y = r
	Z = r
	aa = r
	ao = bC
	at = r
E:
	switch aY + -1 {
	case 0:
		ad = W
		aq = an
		ae = X
		af = Y
		ag = Z
		ah = aa
		ar = ao
		a8 = at
		goto p
	case 1:
		i = W
		j = an
		h = X
		e = Y
		d = Z
		c = aa
		f = ao
		bg = at
		goto q
	default:
	}
	if 33030144 <= uint32(b+1664) {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cd-(b+1664)) < 131073 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = ao
	Fn1437(m, b+1664)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
r:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = n
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = n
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
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = n
	as = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = as
	ap = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ap
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = Q + l1
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	bD = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = as
	ac = Q + au
	aT = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[79])))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[80]))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bD
	*(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[79]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = as
	cf = 7
	*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[80]))) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = aT
	aw = b + 1640
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = Q
	ax = b + 1656
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = ap
	Fn3743(m, au)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[81]))
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = aZ
	cg = *(*int32)(unsafe.Add(a, _consts[82]))
	if a0 < cg {
		a5 = a1
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = ap
	ch = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[81]))
	ay = *(*int32)(unsafe.Add(a, _consts[82]))
	if a2 <= ay {
		a3 = ay
		goto F
	}
	az = ay
G:
	if az != 0 {
		goto H
	}
	R = 8
I:
	if R < a2 {
		az = R
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = R
	a3 = R
F:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[83]))
	a4 = Fn1433(m, cj, a3*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[83])) = a4
	if a4 != 0 {
		goto J
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 3792
	return
K:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gE
	goto e
L:
	if ca == 0 {
		goto M
	}
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gC
	goto e
a:
	dB = int32(m.ExcTag)
	gA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dB == 0 {
		goto N
	}
	m.ExcPending = 1
O:
	return
j:
	b9 = 37
	*(*int64)(unsafe.Add(a, uint32(N))) = b9
	*(*int64)(unsafe.Add(a, uint32(J))) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(aN)
	bx = L + aN
	*(*float64)(unsafe.Add(a, uint32(bx)+uint32(_consts[79]))) = O
	*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[80]))) = uint8(A)
	if uint32(A&255) < 3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = P
	Fn3743(m, aN)
	a = m.M
P:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+1628))
	if dy != 1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = P
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b))) = gt
	Fn3712(m, b)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(c))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eg
	Fn3826(m, b+1632, b+880, 122232, 1387016)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bS
	bT = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bT
	bU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bU
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bV
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bT
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bU
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ek
	Fn1295(m, b+1512, cJ, b+864, b+848, b+832, b+816)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+1520))
	if cL != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	Fn3714(m, 42, 85048)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
S:
	cH = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = aA + -1
	bQ = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = 1
	T = k
	U = g
	V = l
	A = ad
	O = aq
	J = ae
	K = af
	L = ag
	N = ah
	P = ar
	goto j
q:
	if bg != 0 {
		goto T
	}
	bJ = 37
	*(*int64)(unsafe.Add(a, uint32(c))) = bJ
	*(*int64)(unsafe.Add(a, uint32(h))) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = f
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(bh)
	bi = d + bh
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[86]))) = uint8(ct)
	*(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[87]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[45]))
	bj = Fn3694(m, cu, 6)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = bj + cw
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(bk))) = cv + 540
	bK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bK
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1576)) = base.F64_convert_i32_u(bj)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d0
	Fn1392(m, b+1592, b+144, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bL = 37
	*(*int64)(unsafe.Add(a, uint32(c))) = bL
	*(*int64)(unsafe.Add(a, uint32(h))) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = f
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(aD)
	bl = d + aD
	cy = 7
	*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[42]))) = uint8(cy)
	*(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[88]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	Fn3743(m, aD)
	a = m.M
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = cA + -2
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = 2
	T = k
	U = g
	V = l
	A = i
	O = j
	J = h
	K = e
	L = d
	N = c
	P = f
	goto j
p:
	aA = *(*int32)(unsafe.Add(a, _consts[81]))
	if a8 != 0 {
		goto S
	}
	cm = 0
	a9 = aA + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = a9
	cn = *(*int32)(unsafe.Add(a, _consts[82]))
	if aA < cn {
		bd = a9
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = ar
	co = 0
	ba = *(*int32)(unsafe.Add(a, _consts[81]))
	aB = *(*int32)(unsafe.Add(a, _consts[82]))
	if ba <= aB {
		bb = aB
		goto U
	}
	aC = aB
V:
	if aC != 0 {
		goto W
	}
	S = 8
X:
	if S < ba {
		aC = S
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = S
	bb = S
U:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[83]))
	bc = Fn1433(m, cq, bb*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[83])) = bc
	if bc != 0 {
		goto Y
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cl = *(*int32)(unsafe.Add(a, _consts[83]))
	a6 = cl + a5*164 + -164
	a7 = b + 980
	if a7 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	ad = av
	aq = aT
	ae = aw
	af = ab
	ag = Q
	ah = ax
	ar = ap
	a8 = 0
	goto p
J:
	ck = *(*int32)(unsafe.Add(a, _consts[81]))
	a5 = ck
	goto s
H:
	R = az << 1
	goto I
Z:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cs = *(*int32)(unsafe.Add(a, _consts[83]))
	be = cs + bd*164 + -164
	bf = b + 980
	if bf == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	i = ad
	j = aq
	h = ae
	e = af
	d = ag
	c = ah
	f = ar
	bg = 0
	goto q
Y:
	cr = *(*int32)(unsafe.Add(a, _consts[81]))
	bd = cr
	goto t
W:
	S = aC << 1
	goto X
aa:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cB = 8
	d3 = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d3
	cC = 0
	d4 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d4
	bM = 37
	*(*int64)(unsafe.Add(a, uint32(c))) = bM
	cD = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = cD + -1
	*(*int64)(unsafe.Add(a, uint32(h))) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = f
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = base.F64_convert_i32_u(aE)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bE
	bm = d + aE
	aU = *(*float64)(unsafe.Add(a, uint32(bm)+uint32(_consts[73])))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = base.I64_extend_i32_u(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = aU
	bF = *(*float64)(unsafe.Add(a, _consts[84]))
	bN = *(*int64)(unsafe.Add(a, _consts[85]))
	if bN != 1 {
		goto ab
	}
	if ai != 1 {
		goto f
	}
	if base.F64_ne(bF, aU) != 0 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ee
	Fn3712(m, b+896)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = bG
	bO = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bO
	bq = d + bp
	aV = *(*float64)(unsafe.Add(a, uint32(bq)+uint32(_consts[60])))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[89]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = base.I64_extend_i32_u(aj)
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = aV
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1560))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	if bP != 1 {
		goto ac
	}
	if aj != 1 {
		goto c
	}
	if base.F64_ne(bH, aV) != 0 {
		goto c
	}
	goto d
f:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = bo
	bG = base.F64_convert_i32_u(bo)
	goto u
ab:
	bn = base.I32_wrap_i64(bN)
	if bn&-129 != 67 {
		goto ad
	}
	if ai&127 == 67 {
		goto ae
	}
ad:
	if bn != ai {
		bp = aE
		bG = bE
		goto u
	}
	if base.I32_trunc_sat_f64_u(bF) != base.I32_trunc_sat_f64_u(aU) {
		goto f
	}
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	d5 = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d8
	cE = Fn3807(m, b+960, b+944)
	a = m.M
	if cE != 0 {
		goto d
	}
	goto f
ac:
	br = base.I32_wrap_i64(bP)
	if br&-129 != 67 {
		goto af
	}
	if aj&127 == 67 {
		goto ag
	}
af:
	if br != aj {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bH) == base.I32_trunc_sat_f64_u(aV) {
		goto d
	}
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ec
	cF = Fn3807(m, b+928, b+912)
	a = m.M
	if cF == 0 {
		goto c
	}
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	el = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eo
	Fn1569(m, b+1648, b+800, 147208, b+784, 1387088, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = es
	Fn1569(m, b+1368, b+768, 5712, b+752, 1387160, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bW = 37
	*(*int64)(unsafe.Add(a, uint32(c))) = bW
	*(*int64)(unsafe.Add(a, uint32(h))) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = f
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(bs)
	bt = d + bs
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[80]))))
	dM = *(*float64)(unsafe.Add(a, uint32(bt)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	et = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bX
	Fn1569(m, b+1528, b+736, 88368, b+720, 1387232, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	eA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eB
	Fn3826(m, b+1352, b+704, 144488, 1387304)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eD
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if cR != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	Fn3714(m, 42, 85048)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eH
	Fn1569(m, b+1544, b+688, 144488, b+672, 1387376, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	eK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eL
	Fn3826(m, b+1336, b+656, 88496, 1387448)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eN
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if cV != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	Fn3714(m, 42, 85048)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eR
	Fn1569(m, b+1320, b+640, 88496, b+624, 1387520, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eT
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	if aX == 0 {
		ak = k
		al = g
		am = l
		goto g
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1496))
	E = base.I32_trunc_sat_f64_u(dN)
	if aX != 7 {
		goto aj
	}
	if E == 0 {
		ak = k
		al = g
		am = l
		goto g
	}
aj:
	F = base.I32_wrap_i64(aX)
	cY = base.B2i32(F != 72)
	if F != 72 {
		goto ak
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d+E)))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(cZ)
	aF = b + 1648
v:
	aG = d + E
	aH = F & -129
	dO = *(*float64)(unsafe.Add(a, uint32(aF)))
	aW = base.F64_convert_i32_u(E)
	u = l
	bI = dO
al:
	p = base.F64_add(bI, float64(-1))
	if base.F64_ge(p, float64(0)) == 0 {
		ak = k
		al = g
		am = u
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = p
	if F != 72 {
		goto am
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto w
	}
	G = u
	w = base.I32_trunc_sat_f64_u(p)
an:
	if 2147483646 < uint32(w) {
		goto x
	}
	if base.F64_ne(p, base.F64_convert_i32_u(w)) != 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(c2) <= uint32(w) {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(c3) <= uint32(w) {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+c4+w<<3)))
	if B == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(B) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = B
l:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bZ
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fj
	if base.I32_wrap_i64(bZ) != 0 {
		goto ap
	}
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+1240)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b0
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fk
	Fn2167(m, b+1256, b+480, w)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fm
ap:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fo
	o = G
m:
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fq
	Fn3826(m, b+1176, b+464, 144384, 1387592)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b1
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fr
	if b1&4294967167 != 67 {
		u = o
		bI = p
		goto al
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = p
	if F != 72 {
		goto aq
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto y
	}
	H = k
	x = base.I32_trunc_sat_f64_u(p)
ar:
	if 2147483646 < uint32(x) {
		goto z
	}
	if base.F64_ne(p, base.F64_convert_i32_u(x)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	s = b + 1448
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = bv + E
	da = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(da) <= uint32(x) {
		goto as
	}
	db = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(x) < uint32(db) {
		goto at
	}
as:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(s))) = b2
h:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+1456))
	if dd != 0 {
		goto au
	}
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fu
	Fn2167(m, b+1160, b+352, x)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fw
au:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fy
	q = H
n:
	di = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	if di != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	Fn3714(m, 42, 85048)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto b
g:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = dx + -1
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = 2
	T = ak
	U = al
	V = am
	A = i
	O = j
	J = h
	K = e
	L = d
	N = c
	P = f
	goto j
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eV
	Fn2475(m, b+1304, b+608)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(c)))
	if eY == 1 {
		aF = b + 1648
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e0
	Fn1533(m, b+1288, b+592)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aF = b + 1288
	goto v
k:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bY
	goto l
am:
	if aH != 67 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fa
	Fn1689(m, b+1208, b+544, b+528)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fc
	o = u
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	if base.F64_gt(p, float64(0)) != 0 {
		goto ax
	}
	aI = 0
ay:
	G = aI
	w = aI
	goto an
ax:
	aI = -1
	goto ay
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e4
	Fn2481(m, b+1224, b+512, b+496)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e6
	o = G
	goto m
ao:
	if B&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+3752)) = G
		*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
		*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
		bu = b + 1272
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1272)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto l
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fg
	Fn2481(m, b+1192, b+576, b+560)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fi
	o = u
	goto m
aq:
	if aH != 67 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fG
	Fn1689(m, b+1464, b+416, b+400)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	q = k
	goto n
y:
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	if base.F64_gt(p, float64(0)) != 0 {
		goto aA
	}
	aJ = 0
aB:
	H = aJ
	x = aJ
	goto ar
aA:
	aJ = -1
	goto aB
z:
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fC
	Fn2481(m, b+1464, b+384, b+368)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	q = H
	goto n
at:
	dc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	C = *(*int64)(unsafe.Add(a, uint32(bv+dc+x<<3)))
	if C == 0 {
		b3 = 0
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = b3
		*(*int64)(unsafe.Add(a, uint32(s))) = b3
		goto h
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(s))) = C
		goto h
	}
	if C&4398046511104 != 0 {
		Fn3695(m, s, C)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto h
az:
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fK
	Fn2481(m, b+1464, b+448, b+432)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	q = k
	goto n
av:
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fO
	Fn1569(m, b+1128, b+336, 144488, b+320, 1387664, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = p
	if F != 72 {
		goto aC
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto A
	}
	I = g
	y = base.I32_trunc_sat_f64_u(p)
aD:
	if 2147483646 < uint32(y) {
		goto B
	}
	if base.F64_ne(p, base.F64_convert_i32_u(y)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	t = b + 1112
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = bw + E
	dl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(dl) <= uint32(y) {
		goto aE
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if uint32(y) < uint32(dm) {
		goto aF
	}
aE:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(t))) = b5
i:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b7
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fT
	if base.I32_wrap_i64(b7) != 0 {
		goto aG
	}
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+1080)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b8
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fU
	Fn2167(m, b+1096, b+208, y)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fW
aG:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fY
	z = I
o:
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gi
	Fn3826(m, b+1016, b+192, 92848, 1387736)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gk
	dt = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	if dt != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	Fn3714(m, 42, 85048)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
aC:
	if aH != 67 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f8
	Fn1689(m, b+1048, b+272, b+256)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ga
	z = g
	goto o
A:
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	if base.F64_gt(p, float64(0)) != 0 {
		goto aJ
	}
	aL = 0
aK:
	I = aL
	y = aL
	goto aD
aJ:
	aL = -1
	goto aK
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f2
	Fn2481(m, b+1064, b+240, b+224)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f4
	z = I
	goto o
aF:
	dn = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	D = *(*int64)(unsafe.Add(a, uint32(bw+dn+y<<3)))
	if D == 0 {
		b6 = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = b6
		*(*int64)(unsafe.Add(a, uint32(t))) = b6
		goto i
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = D
		goto i
	}
	if D&4398046511104 != 0 {
		Fn3695(m, t, D)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto i
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ge
	Fn2481(m, b+1032, b+304, b+288)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gg
	z = g
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = f
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gp
	Fn1569(m, b+1000, b+176, 88496, b+160, 1387808, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ak = q
	al = z
	am = o
	goto g
Q:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+1628))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if dA != 2 {
		goto L
	}
	if ca == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3748)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3744)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3752)) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+3759)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3768)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3772)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3776)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3780)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = P
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gx
	aO = b + 32
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if aP < 6 {
		goto C
	}
	if aP&2147483519 == 67 {
		goto C
	}
	dP = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(aP != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dP) != 0) != 0 {
		aQ = aO
		goto aL
	}
C:
	aQ = b + 16
aL:
	gy = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gz
	goto e
N:
	by = int32(gA)
	m.G0 = b
	bz = *(*int32)(unsafe.Add(a, uint32(by+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = b + 980
	bB = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bB == 0 {
		goto D
	}
	if bA == 0 {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if dC == bA {
		goto aM
	}
	aS = 0
aN:
	if aS != 0 {
		dQ = *(*float64)(unsafe.Add(a, uint32(b)+3784))
		dD = *(*int32)(unsafe.Add(a, uint32(b)+3780))
		dE = *(*int32)(unsafe.Add(a, uint32(b)+3776))
		dF = *(*int32)(unsafe.Add(a, uint32(b)+3772))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+3768))
		dR = *(*float64)(unsafe.Add(a, uint32(b)+3760))
		dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3759)))
		dI = *(*int32)(unsafe.Add(a, uint32(b)+3752))
		dJ = *(*int32)(unsafe.Add(a, uint32(b)+3748))
		dK = *(*int32)(unsafe.Add(a, uint32(b)+3744))
		aY = aS
		k = dJ
		g = dK
		l = dI
		W = dH
		an = dR
		X = dG
		Y = dF
		Z = dE
		aa = dD
		ao = dQ
		at = bz
		goto E
	}
	Fn21(m, aR, bz)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	aS = bB
	goto aN
M:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto e
}
func Fn2341(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bv, a, bw, bx, by, e, f, bz, bA, bB, bC, bD, U, g, V, B int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, W, h, X, C int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, Y, i, Z, D, bZ, b0, b1 int32
	var b2, b3, b4, b5, E, b6, b7, F, v, aa, b8, b9, ca, cb, ab, cc int32
	var ac, j, ad, G, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, ae, k int32
	var af, H, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, I, cx, cy, J int32
	var cz, cA, ag, ah, cB, cC, ai, l, aj, K, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, L, cN, cO, N, cP, cQ, O, w, ak, cR, cS, cT int32
	var al, am, n, an, P, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var d, c2, c3, c4, c5, c6, ao, c7, c8, c9, Q, da, db, dc, dd, de int64
	var df, dg, dh, o, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, ap, aq, dy, ar, dz, dA, dB, dC, x, dD, dE, dF int64
	var dG, dH, as, dI, dJ, at, dK, dL, R, dM, dN, dO, p, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, au, av, d5 int64
	var aw, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, ax, ay, q, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, az, aA int64
	var ew, aB, ex, ey, ez, aC, aD, eA, eB, eC, eD, eE, eF, aE, aF, eG int64
	var eH, eI, aG, eJ, eK, eL, y, aH, aI, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, aJ, eU, eV, eW, eX, eY, r, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, aK, aL, fh, aM, fi, fj int64
	var fk, fl, fm, fn, fo, aN, aO, aP, aQ, s, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, aR, aS, fH, aT int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, aU, aV, fV int64
	var fW, fX, fY, fZ, f0, aW, aX, f1, f2, aY, f3, f4, aZ, f5, f6, a0 int64
	var f7, f8, a1, a2, a3, f9, ga, gb, gc, gd, ge, gf, gg, a4, a5, t int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, a6, a7, gA, a8, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, a9, ba, gO, gP, gQ, gR, gS, gT, bb, bc, gU, gV, bd int64
	var gW, be, bf, gX, gY, gZ, g0, g1, g2, bg, bh, g3, g4, g5, bi, g6 int64
	var g7, g8, z, bj, bk, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, bl int64
	var u, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, hA, bm, bn, hB, bo, hC, hD, hE, hF, hG, A, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, bp int64
	var c, hP, hQ, S, hR, bq, br, hS, hT, hU, hV, hW, bs, T, hX, hY float64
	var hZ, h0, bt, bu, h1, h2, h3, h4, h5, h6 float64
	_ = bz
	bv = m.G0
	a = bv - 4608
	m.G0 = a
	if 33030144 <= uint32(a+2544) {
		goto E
	}
	bw = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bw-(a+2544)) < 131073 {
		goto E
	}
	Fn1437(m, a+2544)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
E:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = d
	c2 = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c2
	c3 = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = d
	c4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c5
	Fn2474(m, a+2528, a+1824, a+1808, a+1792)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	ao = c6
	c = float64(0)
V:
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = c
	f = base.I32_wrap_i64(ao)
	bz = base.B2i32(f != 72)
	if f != 72 {
		goto W
	}
	hP = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	bA = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(hP))))
	Q = 1
	S = base.F64_convert_i32_u(bA)
X:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = Q
	if Q != 1 {
		goto Y
	}
	if base.F64_lt(c, S) != 0 {
		goto F
	}
Z:
	bp = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bp
	*(*int64)(unsafe.Add(b, uint32(l0))) = bp
	m.G0 = a + 4608
	return
a:
	return
W:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c8
	Fn2475(m, a+4592, a+1776)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	hQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	Q = c9
	S = hQ
	goto X
F:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = c
	de = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = de
	df = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = dh
	if f != 72 {
		goto aa
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto G
	}
	g = base.I32_trunc_sat_f64_u(c)
ab:
	if 2147483646 < uint32(g) {
		goto H
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto H
	}
	hR = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	V = base.I32_trunc_sat_f64_u(hR)
	B = e + V
	bE = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(bE) <= uint32(g) {
		goto g
	}
	bF = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(bF) <= uint32(g) {
		goto g
	}
	bG = *(*int32)(unsafe.Add(b, uint32(B)+4))
	o = *(*int64)(unsafe.Add(b, uint32(e+bG+g<<3)))
	if o == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(o) {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = o
h:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aq
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dy
	if base.I32_wrap_i64(aq) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(V)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ar
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dz
	Fn2167(m, a+2416, a+1632, g)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
ad:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dB
i:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dC
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = x
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = x
	dE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	dF = *(*int64)(unsafe.Add(b, uint32(l2)))
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dE
	Fn2479(m, a+2496, a+1616, a+1600, a+1584, a+1568)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(b, uint32(a)+2504))
	if bM == 0 {
		goto ae
	}
	as = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = as
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dJ
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = as
	Fn1569(m, a+2480, a+1552, 3104, a+1536, 1710584, 1)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dL
	Fn3826(m, a+4592, a+1520, 3120, 1710656)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = R
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = dM
	if 1 < uint64(R+-1) {
		goto af
	}
	bq = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto I
	}
d:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eT
	Fn3826(m, a+4592, a+1072, 3152, 1710800)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aJ
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = eU
	ab = base.I32_wrap_i64(aJ)
	if ab != 33 {
		goto ag
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eW
	Fn1906(m, a+2112, a+1056)
	b = m.M
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eY
	cc = Fn3806(m, a+1040, 416304, 8)
	b = m.M
	T = base.F64_convert_i32_s(cc)
ah:
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = T
	if base.F64_eq(T, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = c
	if f != 72 {
		goto ai
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto J
	}
	j = base.I32_trunc_sat_f64_u(c)
aj:
	if 2147483646 < uint32(j) {
		goto K
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto K
	}
	hX = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	ad = base.I32_trunc_sat_f64_u(hX)
	G = e + ad
	cd = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(cd) <= uint32(j) {
		goto j
	}
	ce = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(ce) <= uint32(j) {
		goto j
	}
	cf = *(*int32)(unsafe.Add(b, uint32(G)+4))
	r = *(*int64)(unsafe.Add(b, uint32(e+cf+j<<3)))
	if r == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(r) {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = r
k:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aL
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fh
	if base.I32_wrap_i64(aL) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(ad)
	aM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aM
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fi
	Fn2167(m, a+4592, a+928, j)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fk
al:
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fm
l:
	ck = *(*int32)(unsafe.Add(b, uint32(a)+2440))
	if ck != 5 {
		goto b
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fo
	Fn3826(m, a+4592, a+912, 3152, 1710872)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aN
	Fn3826(m, a+4592, a+896, 368, 1710944)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aP
	if f != 72 {
		goto am
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto L
	}
	k = base.I32_trunc_sat_f64_u(c)
an:
	if 2147483646 < uint32(k) {
		goto M
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto M
	}
	hY = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	af = base.I32_trunc_sat_f64_u(hY)
	H = e + af
	cn = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(cn) <= uint32(k) {
		goto m
	}
	co = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(co) <= uint32(k) {
		goto m
	}
	cp = *(*int32)(unsafe.Add(b, uint32(H)+4))
	s = *(*int64)(unsafe.Add(b, uint32(e+cp+k<<3)))
	if s == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(s) {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = s
n:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aS
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fH
	if base.I32_wrap_i64(aS) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(af)
	aT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aT
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fI
	Fn2167(m, a+4592, a+784, k)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fK
ap:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = fM
o:
	cu = *(*int32)(unsafe.Add(b, uint32(a)+2392))
	if cu != 5 {
		goto aq
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fO
	Fn1725(m, a+4592, a+752)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fQ
ar:
	I = *(*int32)(unsafe.Add(b, uint32(a)+2376))
	if I < 6 {
		goto p
	}
	hZ = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hZ) == 0) != 0 {
		goto p
	}
	if I|128 == 195 {
		goto p
	}
	aU = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aV
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aV
	Fn1775(m, a+4592, a+736, a+720)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = fY
as:
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aW
	aX = 4690640436589494272
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aW
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f2
	Fn1720(m, a+2336, a+704, a+688)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(a)+2344))
	if J < 6 {
		goto q
	}
	h0 = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h0) == 0) != 0 {
		goto q
	}
	if J|128 == 195 {
		goto q
	}
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aY
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f4
	aZ = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aY
	Fn1775(m, a+2320, a+672, a+656)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
at:
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = a0
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f8
	a1 = 4690640848906354688
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a0
	Fn1720(m, a+2016, a+640, a+624)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	bu = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	if a3 != 1 {
		goto au
	}
	if a2 != 1 {
		goto c
	}
	if base.F64_ne(bt, bu) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = c
	hf = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = hf
	hg = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = hi
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	al = base.I32_wrap_i64(bl)
	if al != 72 {
		goto av
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto N
	}
	n = base.I32_trunc_sat_f64_u(c)
aw:
	if 2147483646 < uint32(n) {
		goto O
	}
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto O
	}
	h6 = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	an = base.I32_trunc_sat_f64_u(h6)
	P = e + an
	cU = *(*int32)(unsafe.Add(b, uint32(P)))
	if uint32(cU) <= uint32(n) {
		goto r
	}
	cV = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(cV) <= uint32(n) {
		goto r
	}
	cW = *(*int32)(unsafe.Add(b, uint32(P)+4))
	u = *(*int64)(unsafe.Add(b, uint32(e+cW+n<<3)))
	if u == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(u) {
		goto ax
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = u
s:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bn
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = hB
	if base.I32_wrap_i64(bn) != 0 {
		goto ay
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(an)
	bo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bo
	hC = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hC
	Fn2167(m, a+4592, a+80, n)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = hE
ay:
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = hG
t:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = A
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hI
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	hJ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a))) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hO
	Fn3653(m, a+4592, a+64, a+48, a+32, a+16, a)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ao = bl
	c = base.F64_add(c, float64(1))
	goto V
Y:
	da = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dd
	bC = Fn3820(m, a+1760, a+1744)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != -1 {
		goto Z
	}
	goto F
g:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = ap
	goto h
aa:
	if f&-129 != 67 {
		goto az
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dp
	Fn1689(m, a+4592, a+1696, a+1680)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dr
	goto i
G:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aA
	}
	U = 0
aB:
	g = U
	goto ab
aA:
	U = -1
	goto aB
H:
	di = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dl
	Fn2481(m, a+2432, a+1664, a+1648)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto i
ac:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
az:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dv
	Fn2481(m, a+4592, a+1728, a+1712)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dx
	goto i
e:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	if eb&4294967167 != 67 {
		goto d
	}
	ec = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ec
	ed = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ef
	Fn3826(m, a+4592, a+1376, 3120, 1710728)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ax
	if f != 72 {
		goto aC
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto P
	}
	i = base.I32_trunc_sat_f64_u(c)
aD:
	if 2147483646 < uint32(i) {
		goto Q
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto Q
	}
	hT = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	Z = base.I32_trunc_sat_f64_u(hT)
	D = e + Z
	bZ = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(bZ) <= uint32(i) {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(b0) <= uint32(i) {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(D)+4))
	q = *(*int64)(unsafe.Add(b, uint32(e+b1+i<<3)))
	if q == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(q) {
		goto aE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = q
v:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aA
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = ew
	if base.I32_wrap_i64(aA) != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(Z)
	aB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aB
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ex
	Fn2167(m, a+2384, a+1264, i)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
aF:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ez
w:
	E = *(*int32)(unsafe.Add(b, uint32(a)+2408))
	if E < 6 {
		goto x
	}
	hU = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hU) == 0) != 0 {
		goto x
	}
	if E|128 == 195 {
		goto x
	}
	aC = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aD
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aD
	Fn1775(m, a+4592, a+1248, a+1232)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eD
aG:
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aE
	aF = 4690639749394726912
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aE
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eH
	Fn1720(m, a+2368, a+1216, a+1200)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	F = 2
	Fn1521(m, a+2352, F)
	b = m.M
	hV = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	v = e + base.I32_trunc_sat_f64_u(hV)
	hW = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	*(*float64)(unsafe.Add(b, uint32(v)+24)) = hW
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*uint8)(unsafe.Add(b, uint32(v)+16)) = uint8(eI)
	*(*uint8)(unsafe.Add(b, uint32(v)+17)) = uint8(F)
	*(*int64)(unsafe.Add(b, uint32(v)+32)) = 4607182418800017408
	*(*uint16)(unsafe.Add(b, uint32(v))) = uint16(F)
	aa = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[96])))
	if aa != 0 {
		goto aH
	}
	b8 = Fn3794(m, 401416)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(b8)
	aG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aG
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eL
	Fn2030(m, a+4592, a+1184, 1701080, a+1168)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
aI:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = y
	aH = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aI
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = y
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aI
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eR
	Fn3653(m, a+4592, a+1152, a+1136, a+1120, a+1104, a+1088)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
f:
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = av
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = d5
	if base.I32_wrap_i64(av) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(X)
	aw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aw
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d6
	Fn2167(m, a+4592, a+1392, h)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = d8
aJ:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ea
	goto e
y:
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = au
	goto f
ae:
	Fn3714(m, 42, 363744)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = c
	if f != 72 {
		goto aK
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto R
	}
	h = base.I32_trunc_sat_f64_u(c)
aL:
	if 2147483646 < uint32(h) {
		goto S
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto S
	}
	hS = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	X = base.I32_trunc_sat_f64_u(hS)
	C = e + X
	bQ = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(bQ) <= uint32(h) {
		goto y
	}
	bR = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bR) <= uint32(h) {
		goto y
	}
	bS = *(*int32)(unsafe.Add(b, uint32(C)+4))
	p = *(*int64)(unsafe.Add(b, uint32(e+bS+h<<3)))
	if p == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(p) {
		goto aM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = p
	goto f
af:
	if R == 0 {
		goto d
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dO
	bP = Fn3700(m, a+1504)
	b = m.M
	if bP == 0 {
		goto d
	}
	goto I
aK:
	if f&-129 != 67 {
		goto aN
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dW
	Fn1689(m, a+4592, a+1456, a+1440)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = dY
	goto e
R:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aO
	}
	W = 0
aP:
	h = W
	goto aL
aO:
	W = -1
	goto aP
S:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dS
	Fn2481(m, a+2448, a+1424, a+1408)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto e
aM:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
aN:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = d2
	Fn2481(m, a+4592, a+1488, a+1472)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = d4
	goto e
u:
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = az
	goto v
aC:
	if f&-129 != 67 {
		goto aQ
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = en
	Fn1689(m, a+4592, a+1328, a+1312)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ep
	goto w
P:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aR
	}
	Y = 0
aS:
	i = Y
	goto aD
aR:
	Y = -1
	goto aS
Q:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ej
	Fn2481(m, a+2400, a+1296, a+1280)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto w
aE:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto v
aQ:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = et
	Fn2481(m, a+4592, a+1360, a+1344)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ev
	goto w
x:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eF
	goto aG
aH:
	*(*uint16)(unsafe.Add(b, uint32(v)+6)) = uint16(aa)
	goto aI
ag:
	if ab == 6 {
		goto aT
	}
	bs = float64(0)
aU:
	T = bs
	goto ah
aT:
	bs = float64(1)
	goto aU
j:
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = aK
	goto k
ai:
	if f&-129 != 67 {
		goto aV
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e8
	Fn1689(m, a+4592, a+992, a+976)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fa
	goto l
J:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aW
	}
	ac = 0
aX:
	j = ac
	goto aj
aW:
	ac = -1
	goto aX
K:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = e2
	Fn2481(m, a+4592, a+960, a+944)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = e4
	goto l
ak:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto k
aV:
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fe
	Fn2481(m, a+4592, a+1024, a+1008)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fg
	goto l
m:
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = aR
	goto n
am:
	if f&-129 != 67 {
		goto aY
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fy
	Fn1689(m, a+4592, a+848, a+832)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = fA
	goto o
L:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aZ
	}
	ae = 0
a0:
	k = ae
	goto an
aZ:
	ae = -1
	goto a0
M:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fs
	Fn2481(m, a+4592, a+816, a+800)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = fu
	goto o
ao:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto n
aY:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fE
	Fn2481(m, a+4592, a+880, a+864)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = fG
	goto o
aq:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fS
	Fn3826(m, a+4592, a+768, 401456, 1711016)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fU
	goto ar
p:
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = f0
	goto as
q:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = f6
	goto at
c:
	gd = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = gd
	ge = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gg
	Fn3826(m, a+4592, a+576, 3152, 1711088)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = a4
	if f != 72 {
		goto a1
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto T
	}
	l = base.I32_trunc_sat_f64_u(c)
a2:
	if 2147483646 < uint32(l) {
		goto U
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto U
	}
	h1 = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	aj = base.I32_trunc_sat_f64_u(h1)
	K = e + aj
	cD = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(cD) <= uint32(l) {
		goto z
	}
	cE = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(cE) <= uint32(l) {
		goto z
	}
	cF = *(*int32)(unsafe.Add(b, uint32(K)+4))
	t = *(*int64)(unsafe.Add(b, uint32(e+cF+l<<3)))
	if t == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(t) {
		goto a3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = t
A:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = a7
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gA
	if base.I32_wrap_i64(a7) != 0 {
		goto a4
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(aj)
	a8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a8
	gB = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gB
	Fn2167(m, a+4592, a+464, l)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gD
a4:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gF
B:
	cK = *(*int32)(unsafe.Add(b, uint32(a)+2392))
	if cK != 5 {
		goto a5
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gH
	Fn1725(m, a+4592, a+432)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gJ
a6:
	L = *(*int32)(unsafe.Add(b, uint32(a)+2376))
	if L < 6 {
		goto C
	}
	h2 = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if base.B2i32(L == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h2) == 0) != 0 {
		goto C
	}
	if L|128 == 195 {
		goto C
	}
	a9 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = a9
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ba
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ba
	Fn1775(m, a+4592, a+416, a+400)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gR
a7:
	bb = 4690640436589494272
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bb
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bc
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gV
	Fn1720(m, a+4592, a+384, a+368)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bd
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gW
	N = base.I32_wrap_i64(bd)
	if N < 6 {
		goto D
	}
	h3 = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h3) == 0) != 0 {
		goto D
	}
	if N|128 == 195 {
		goto D
	}
	be = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = be
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bf
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bf
	Fn1775(m, a+4592, a+352, a+336)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = g0
a8:
	bg = 4690640848906354688
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bg
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bh
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bh
	Fn1720(m, a+4592, a+320, a+304)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	h4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	O = 2
	Fn1521(m, a+2304, O)
	b = m.M
	h5 = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	w = e + base.I32_trunc_sat_f64_u(h5)
	*(*uint8)(unsafe.Add(b, uint32(w)+16)) = uint8(g5)
	*(*uint8)(unsafe.Add(b, uint32(w)+17)) = uint8(O)
	*(*int64)(unsafe.Add(b, uint32(w)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(b, uint32(w)+24)) = h4
	*(*uint16)(unsafe.Add(b, uint32(w))) = uint16(O)
	ak = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[97])))
	if ak != 0 {
		goto a9
	}
	cR = Fn3794(m, 401480)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(cR)
	bi = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bi
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g8
	Fn2030(m, a+4592, a+288, 1701152, a+272)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
ba:
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = z
	bj = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bj
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bk
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ha
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = z
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bk
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = he
	Fn3653(m, a+4592, a+256, a+240, a+224, a+208, a+192)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
au:
	ag = base.I32_wrap_i64(a2)
	ah = base.I32_wrap_i64(a3)
	if ah&-129 != 67 {
		goto bb
	}
	if ag&-129 == 67 {
		goto bc
	}
bb:
	if ah != ag {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bt) != base.I32_trunc_sat_f64_u(bu) {
		goto c
	}
	goto b
bc:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gc
	cB = Fn3807(m, a+608, a+592)
	b = m.M
	if cB != 0 {
		goto b
	}
	goto c
z:
	a6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = a6
	goto A
a1:
	if f&-129 != 67 {
		goto bd
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gr
	Fn1689(m, a+4592, a+528, a+512)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gt
	goto B
T:
	if base.F64_gt(c, float64(0)) != 0 {
		goto be
	}
	ai = 0
bf:
	l = ai
	goto a2
be:
	ai = -1
	goto bf
U:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gk
	Fn2481(m, a+4592, a+496, a+480)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gm
	goto B
a3:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto A
bd:
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gx
	Fn2481(m, a+4592, a+560, a+544)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gz
	goto B
a5:
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gL
	Fn3826(m, a+4592, a+448, 401456, 1711160)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gN
	goto a6
C:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gT
	goto a7
D:
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = g2
	goto a8
a9:
	*(*uint16)(unsafe.Add(b, uint32(w)+6)) = uint16(ak)
	goto ba
r:
	bm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = bm
	goto s
av:
	if al&-129 != 67 {
		goto bg
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hs
	Fn1689(m, a+4592, a+144, a+128)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = hu
	goto t
N:
	if base.F64_gt(c, float64(0)) != 0 {
		goto bh
	}
	am = 0
bi:
	n = am
	goto aw
bh:
	am = -1
	goto bi
O:
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hm
	Fn2481(m, a+4592, a+112, a+96)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ho
	goto t
ax:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto s
bg:
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hy
	Fn2481(m, a+4592, a+176, a+160)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = hA
	goto t
}
func Fn3852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.M
	var a, b, c, i, j, d, e, f, g int32
	if l2 == 0 {
		goto a
	}
	a = l0
	b = l1
	c = l2
b:
	i = int32(*(*uint8)(unsafe.Add(h, uint32(a))))
	j = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	d = i - j
	if d != 0 {
		g = d
		goto c
	}
	e = 1
	f = c + -1
	if f != 0 {
		a = a + e
		b = b + e
		c = f
		goto b
	}
a:
	g = 0
c:
	return g
}

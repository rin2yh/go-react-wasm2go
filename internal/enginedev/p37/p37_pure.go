package p37

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p36"
	"math"
	"unsafe"
)

func Fn32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dz, b, dA, dB, dC, dD, E, j, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, ah, ai, aj, dU, ak, al, am, dV int32
	var dW, dX, dY, F, an, dZ, ao, ap, aq, d0, ar, as, d1, at, au, d2 int32
	var d3, av, d4, d5, d6, d7, d8, d9, aw, ax, ay, ea, az, aA, aB, eb int32
	var aC, aD, aE, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, aF int32
	var aG, aH, eo, aI, aJ, aK, ep, eq, er, es, G, aL, et, aM, aN, aO int32
	var eu, aP, aQ, aR, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, aS, aT, aU, eI, aV, aW, aX, eJ, eK, eL, eM, H, aY, eN, aZ int32
	var a0, a1, eO, a2, a3, a4, eP, eQ, a5, eR, eS, eT, a6, a7, a8, eU int32
	var a9, ba, bb, eV, eW, eX, bc, eY, eZ, e0, e1, e2, bd, be, bf, e3 int32
	var e4, e5, e6, e7, e8, bg, e9, bh, fa, fb, fc, fd, fe, bi, bj, bk int32
	var ff, bl, bm, bn, fg, fh, fi, fj, I, bo, fk, bp, bq, br, fl, bs int32
	var bt, fm, fn, fo, bu, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC int32
	var c, fD, fE, fF, fG, bv, bw, fH, fI, bx, by, fJ, fK, bz, bA, fL int64
	var fM, bB, bC, fN, fO, bD, bE, fP, fQ, bF, bG, fR, fS, bH, bI, fT int64
	var fU, bJ, bK, fV, fW, bL, bM, fX, fY, bN, bO, fZ, f0, bP, f1, f2 int64
	var f3, f4, f5, bQ, f6, f7, f8, bR, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, bS, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, bT, gv int64
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, J, gF, gG, gH, gI, gJ, bU int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, bV, bW int64
	var gY, gZ, g0, g1, g2, g3, bX, bY, g4, g5, g6, g7, g8, g9, ha, hb int64
	var hc, hd, he, bZ, hf, hg, hh, b0, hi, hj, hk, hl, hm, hn, ho, hp int64
	var hq, hr, hs, ht, hu, hv, hw, b1, b2, hx, hy, hz, hA, hB, hC, hD int64
	var hE, hF, hG, hH, hI, b3, b4, b5, b6, hJ, hK, b7, b8, b9, ca, hL int64
	var hM, cb, cc, cd, ce, hN, hO, hP, hQ, hR, hS, hT, hU, hV, cf, hW int64
	var hX, hY, cg, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, id, ch, ci, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int64
	var ir, is, it, iu, iv, iw, ix, cj, iy, iz, iA, ck, iB, iC, iD, iE int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, cl, cm, iN, iO, cn, iP, iQ, co int64
	var cp, cq, iR, iS, iT, iU, cr, cs, iV, iW, iX, iY, iZ, ct, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, cu, cv, jb, jc, jd, je, jf int64
	var jg, cw, cx, jh, ji, cy, jj, jk, jl, jm, jn, jo, jp, jq, jr, js int64
	var jt, ju, jv, jw, cz, jx, jy, jz, cA, jA, jB, jC, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, jL, jM, jN, jO, cB, cC, jP, jQ, jR, jS, jT, jU int64
	var jV, jW, cD, jX, jY, jZ, d, cE, cF, j0, j1, e, cG, cH, j2, j3 int64
	var j4, j5 int64
	var D, k, cI, K, cJ, l, cK, L, cL, cM, cN, n, cO, N, cP, j6 float64
	var f, cQ, O, cR, j7, j8, o, cS, P, cT, p, cU, Q, cV, q, cW float64
	var R, cX, r, cY, S, cZ, s, c0, T, c1, c2, t, c3, U, c4, j9 float64
	var g, c5, V, c6, ka, c7, u, c8, W, c9, v, da, X, db, dc, w float64
	var dd, Y, de, kb, h, df, Z, dg, kc, dh, x, di, aa, dj, y, dk float64
	var ab, dl, dm, z, dn, ac, do, dp, kd, A, dq, ad, dr, B, ds, ae float64
	var dt, du, C, dv, af, dw, ke, i, dx, ag, dy, kf, kg float64
	_, _, _ = dE, dF, dP
	dz = m.G0
	b = dz - 5056
	m.G0 = b
	if 33030144 <= uint32(b+3008) {
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dA-(b+3008)) < 131073 {
		goto e
	}
	Fn1427(m, b+3008)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
e:
	c = 0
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
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fE
	Fn1283(m, b+2992, l1, b+2176)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fG
	Fn3806(m, b+2992, b+2160, 86328, 1529360)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if bv != 1 {
		goto k
	}
	if base.F64_eq(D, float64(1)) != 0 {
		goto f
	}
	if base.F64_eq(D, float64(3)) != 0 {
		goto g
	}
	if base.F64_eq(D, float64(26)) != 0 {
		goto c
	}
	if base.F64_ne(D, float64(27)) != 0 {
		goto d
	}
c:
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j5
	Fn405(m, b+2640, l1, b+320)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 5056
	return
a:
	return
l:
	Fn3694(m, 42, 85048)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3694(m, 42, 85048)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3694(m, 42, 85048)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 85048)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3694(m, 42, 85048)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e
	cG = 4686511358110334976
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cG
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e
	Fn1509(m, b+2416, b+1504, b+1488, b+1472, b+1456)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = j3
	Fn3692(m, b+1440)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3694(m, 42, 85048)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	cE = 4686511358110334976
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cE
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	Fn1509(m, b+2576, b+1968, b+1952, b+1936, b+1920)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = j1
	Fn3692(m, b+1904)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3694(m, 42, 85048)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn3694(m, 42, 85048)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(l1)
	fo = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = fo + l1
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[2]))))
	kg = *(*float64)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cD
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jZ
	Fn414(m, b+2640, l1, b+384, b+368)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	jd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = je
	Fn431(m, b+2640, l1, b+704)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jg
	Fn428(m, b+2640, l1, b+688)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cw
	cx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cx
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ji
	bg = Fn3804(m, b+672, b+656)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 2
	if bg != 0 {
		goto w
	}
	dp = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = dp
	if bg != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(l1)
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = e9 + l1
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[4]))))
	kd = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cy
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jl
	Fn400(m, b+2640, l1, b+640, b+624)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jn
y:
	fb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fb != 9 {
		goto z
	}
	jo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jp
	Fn1996(m, b+2640, b+592)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jr
A:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jw
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cz
	if cz == 1 {
		bi = l2
		goto B
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jy
	Fn1523(m, b+2640, b+576)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bi = b + 2640
B:
	A = *(*float64)(unsafe.Add(a, uint32(bi)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
D:
	if bk&65536 == 0 {
		goto E
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cA
	jA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jB
	if cA == 1 {
		bl = b + 2912
		goto F
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jD
	Fn1523(m, b+2640, b+560)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bl = b + 2640
F:
	B = *(*float64)(unsafe.Add(a, uint32(bl)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_s(bn&-65665 | 128)
	fg = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if fg == 0 {
		goto l
	}
	jE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jH
	Fn1559(m, b+2880, b+544, 48512, b+528, 1532384, 1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jJ
	Fn3806(m, b+2864, b+512, 123240, 1532456)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, _consts[1]))
	I = fj + l1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3376)))
	du = *(*float64)(unsafe.Add(a, uint32(I)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(bo) & 255
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if jK == 1 {
		bp = b + 2864
		goto I
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jM
	Fn1523(m, b+2640, b+496)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	bp = b + 2640
I:
	C = *(*float64)(unsafe.Add(a, uint32(bp)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
K:
	if bo&255 == 1 {
		i = du
		goto L
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jO
	Fn1523(m, b+2624, b+480)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	ke = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	i = ke
L:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
N:
	kf = *(*float64)(unsafe.Add(a, uint32(I)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = kf
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_s(bt & br)
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cB
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(I)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cC
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jQ
	fm = Fn3804(m, b+464, b+448)
	a = m.M
	if fm != 0 {
		goto O
	}
	jR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jS
	Fn1252(m, b+2640, b+432)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
O:
	jT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = jU
P:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jW
	goto b
Q:
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ja
	Fn3806(m, b+2640, b+816, 86568, 1532168)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	jb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jc
	Fn414(m, b+2640, l1, b+800, b+784)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
R:
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i8
	Fn23(m, b+2640, l1, b+864)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
S:
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = io
	Fn432(m, b+2640, l1, b+1200)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 != 9 {
		goto T
	}
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iq
	Fn1996(m, b+2640, b+1168)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = is
U:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ix
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cj
	if cj == 1 {
		a6 = l2
		goto V
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iz
	Fn1523(m, b+2640, b+1152)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	a6 = b + 2640
V:
	x = *(*float64)(unsafe.Add(a, uint32(a6)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
X:
	if a8&65536 == 0 {
		goto Y
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iA
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ck
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = iC
	if ck == 1 {
		a9 = b + 2928
		goto Z
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iE
	Fn1523(m, b+2640, b+1136)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	a9 = b + 2640
Z:
	y = *(*float64)(unsafe.Add(a, uint32(a9)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_s(bb&-65665 | 128)
	eV = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if eV == 0 {
		goto o
	}
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iI
	Fn1559(m, b+2896, b+1120, 48512, b+1104, 1531808, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iK
	Fn3806(m, b+2880, b+1088, 149152, 1531880)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iM
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cl
	cm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cl
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iO
	bc = Fn3804(m, b+1072, b+1056)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 2
	if bc != 0 {
		goto ac
	}
	dm = float64(1)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = dm
	if bc != 0 {
		goto ae
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eY == 0 {
		goto n
	}
	cn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cn
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iQ
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cn
	Fn1559(m, b+2848, b+1040, 211728, b+1024, 1531952, 1)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cp
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cp
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iS
	Fn1559(m, b+2832, b+1008, 211744, b+992, 1532024, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iU
ae:
	if a5 == 0 {
		goto m
	}
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cr
	cs = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cs
	iV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cr
	Fn1777(m, b+2816, b+976, b+960, -1554927784)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if iX == 1 {
		bd = b + 2816
		goto af
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iZ
	Fn1523(m, b+2624, b+944)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bd = b + 2624
af:
	z = *(*float64)(unsafe.Add(a, uint32(bd)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto ag
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
ah:
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_s(bf | 4)
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ct
	Fn1559(m, b+2640, b+928, 48512, b+912, 1532096, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = i4
ai:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i6
	goto b
aj:
	hF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hG
	Fn431(m, b+2640, l1, b+1664)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hI
	Fn3806(m, b+2640, b+1648, 149152, 1531304)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = b4
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = b5
	b6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b3
	ey = Fn3804(m, b+1632, b+1616)
	a = m.M
	if ey != 0 {
		goto i
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hK
	Fn3806(m, b+2640, b+1600, 155488, 1531376)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = b8
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = b9
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b7
	eA = Fn3804(m, b+1584, b+1568)
	a = m.M
	if eA != 0 {
		goto i
	}
	hL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hM
	Fn3806(m, b+2640, b+1552, 147936, 1531448)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cc
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cd
	ce = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cb
	eC = Fn3804(m, b+1536, b+1520)
	a = m.M
	if eC != 0 {
		goto q
	}
	Fn412(m, b+2640, l1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
i:
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eE != 9 {
		goto ak
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hO
	Fn1996(m, b+2640, b+1408)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hQ
al:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hV
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cf
	if cf == 1 {
		aS = l2
		goto am
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hX
	Fn1523(m, b+2640, b+1392)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	aS = b + 2640
am:
	u = *(*float64)(unsafe.Add(a, uint32(aS)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
ao:
	if aU&65536 == 0 {
		goto ap
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hY
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cg
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = h0
	if cg == 1 {
		aV = b + 2944
		goto aq
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h2
	Fn1523(m, b+2640, b+1376)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	aV = b + 2640
aq:
	v = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto ar
	}
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_s(aX&-65665 | 128)
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+2968))
	if eJ == 0 {
		goto p
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h6
	Fn1559(m, b+2912, b+1360, 48512, b+1344, 1531592, 1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h8
	Fn3806(m, b+2896, b+1328, 123240, 1531664)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(l1)
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	H = eM + l1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3376)))
	dc = *(*float64)(unsafe.Add(a, uint32(H)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = base.I64_extend_i32_u(aY) & 255
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if h9 == 1 {
		aZ = b + 2896
		goto at
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ib
	Fn1523(m, b+2640, b+1312)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aZ = b + 2640
at:
	w = *(*float64)(unsafe.Add(a, uint32(aZ)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
av:
	if aY&255 == 1 {
		h = dc
		goto aw
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = id
	Fn1523(m, b+2624, b+1296)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	h = kb
aw:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
ay:
	kc = *(*float64)(unsafe.Add(a, uint32(H)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = kc
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_s(a3 & a1)
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ch
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(H)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ci
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ig
	a4 = Fn3804(m, b+1280, b+1264)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 2
	if a4 != 0 {
		goto az
	}
	dh = float64(1)
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = dh
	if a4 != 0 {
		goto aB
	}
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ii
	Fn1252(m, b+2832, b+1248)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
aB:
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ik
aC:
	il = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = im
	goto b
aD:
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gX
	Fn3806(m, b+2976, b+2080, 149152, 1530944)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bV
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bV
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gZ
	ef = Fn3804(m, b+2064, b+2048)
	a = m.M
	if ef != 0 {
		goto aE
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g1
	Fn431(m, b+2640, l1, b+2032)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = g3
	Fn3806(m, b+2960, b+2016, 147936, 1531016)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bX
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bX
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g5
	ei = Fn3804(m, b+2000, b+1984)
	a = m.M
	if ei != 0 {
		goto s
	}
	Fn412(m, b+2640, l1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
aE:
	ek = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ek != 9 {
		goto aF
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g7
	Fn1996(m, b+2640, b+1872)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = g9
aG:
	he = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l2))) = he
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bZ
	if bZ == 1 {
		aF = l2
		goto aH
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hg
	Fn1523(m, b+2640, b+1856)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	aF = b + 2640
aH:
	r = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aI
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aJ:
	if aH&65536 == 0 {
		goto aK
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hh
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = b0
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hj
	if b0 == 1 {
		aI = b + 2944
		goto aL
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hl
	Fn1523(m, b+2640, b+1840)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	aI = b + 2640
aL:
	s = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aM
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_s(aK&-65665 | 128)
	ep = *(*int32)(unsafe.Add(a, uint32(b)+2968))
	if ep == 0 {
		goto r
	}
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hp
	Fn1559(m, b+2912, b+1824, 48512, b+1808, 1531160, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hr
	Fn3806(m, b+2896, b+1792, 123240, 1531232)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(l1)
	es = *(*int32)(unsafe.Add(a, _consts[1]))
	G = es + l1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3376)))
	c2 = *(*float64)(unsafe.Add(a, uint32(G)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = base.I64_extend_i32_u(aL) & 255
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if hs == 1 {
		aM = b + 2896
		goto aO
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hu
	Fn1523(m, b+2640, b+1776)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	aM = b + 2640
aO:
	t = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aQ:
	if aL&255 == 1 {
		g = c2
		goto aR
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hw
	Fn1523(m, b+2624, b+1760)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	g = j9
aR:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
aT:
	ka = *(*float64)(unsafe.Add(a, uint32(G)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = ka
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_s(aQ & aO)
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b1
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(G)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = b2
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hy
	aR = Fn3804(m, b+1744, b+1728)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 2
	if aR != 0 {
		goto aU
	}
	c7 = float64(1)
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = c7
	if aR != 0 {
		goto aW
	}
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hA
	Fn1252(m, b+2832, b+1712)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
aW:
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hC
aX:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hE
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(l1)
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	av = d3 + l1
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[2]))))
	j8 = *(*float64)(unsafe.Add(a, uint32(av)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bT
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gx
	Fn414(m, b+2640, l1, b+304, b+288)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gz
	Fn23(m, b+2640, l1, b+272)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d6 != 9 {
		goto aY
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gB
	Fn1996(m, b+2944, b+240)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
aZ:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gE
	J = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = J
	if J == 1 {
		aw = l2
		goto a0
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gG
	Fn1523(m, b+2640, b+224)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aw = b + 2640
a0:
	o = *(*float64)(unsafe.Add(a, uint32(aw)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto a1
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
a2:
	if ay&65536 == 0 {
		goto j
	}
	if J == 1 {
		az = l2
		goto a3
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gI
	Fn1523(m, b+2640, b+208)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	az = b + 2640
a3:
	p = *(*float64)(unsafe.Add(a, uint32(az)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto a4
	}
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
a5:
	if aB&128 != 0 {
		goto j
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gJ
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bU
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gL
	if bU == 1 {
		aC = b + 2896
		goto a6
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gN
	Fn1523(m, b+2640, b+192)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aC = b + 2640
a6:
	q = *(*float64)(unsafe.Add(a, uint32(aC)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto a7
	}
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_s(aE&-65665 | 128)
	ec = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if ec == 0 {
		goto t
	}
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gR
	Fn1559(m, b+2864, b+176, 48512, b+160, 1530656, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gT
a9:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gV
	goto b
f:
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dQ != 9 {
		goto ba
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f2
	Fn1996(m, b+2976, b+128)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
bb:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f5
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bQ
	if bQ == 1 {
		ah = l2
		goto bc
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f7
	Fn1523(m, b+2640, b+112)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ah = b + 2640
bc:
	k = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto bd
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
be:
	if aj&65536 == 0 {
		goto bf
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = f8
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bR
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ga
	if bR == 1 {
		ak = b + 2928
		goto bg
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gc
	Fn1523(m, b+2640, b+96)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ak = b + 2640
bg:
	l = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto bh
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_s(am&-65665 | 128)
	dV = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if dV == 0 {
		goto u
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	Fn1559(m, b+2896, b+80, 48512, b+64, 1529504, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gi
	Fn3806(m, b+2880, b+48, 123240, 1529576)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bS
	cM = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = cM
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	F = dY + l1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3376)))
	cN = *(*float64)(unsafe.Add(a, uint32(F)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = base.I64_extend_i32_u(an) & 255
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if gj == 1 {
		ao = b + 2880
		goto bj
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gl
	Fn1523(m, b+2640, b+32)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ao = b + 2640
bj:
	n = *(*float64)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto bk
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
bl:
	if an&255 == 1 {
		f = cN
		goto bm
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gn
	Fn1523(m, b+2624, b+16)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	f = j6
bm:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
bo:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 2
	at = 1
	j7 = *(*float64)(unsafe.Add(a, uint32(F)+3416))
	au = base.B2i32(d1 != at) | base.F64_ne(j7, base.F64_convert_i32_s(as&aq))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(au)
	if au != at {
		goto bp
	}
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gq
	Fn1252(m, b+2816, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
bp:
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gs
bq:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gu
	goto b
d:
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bw
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fI
	bx = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bw
	dG = Fn3804(m, b+2144, b+2128)
	a = m.M
	if dG != 0 {
		goto c
	}
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = by
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fK
	bz = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = by
	dH = Fn3804(m, b+2112, b+2096)
	a = m.M
	if dH != 0 {
		goto aD
	}
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bA
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fM
	bB = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bA
	dI = Fn3804(m, b+1696, b+1680)
	a = m.M
	if dI != 0 {
		goto aj
	}
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bC
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fO
	bD = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bC
	dJ = Fn3804(m, b+1232, b+1216)
	a = m.M
	if dJ != 0 {
		goto S
	}
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bE
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fQ
	bF = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bE
	dK = Fn3804(m, b+896, b+880)
	a = m.M
	if dK != 0 {
		goto R
	}
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bG
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fS
	bH = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bG
	dL = Fn3804(m, b+848, b+832)
	a = m.M
	if dL != 0 {
		goto Q
	}
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bI
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fU
	bJ = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	dM = Fn3804(m, b+768, b+752)
	a = m.M
	if dM != 0 {
		goto h
	}
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bK
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fW
	bL = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bK
	dN = Fn3804(m, b+736, b+720)
	a = m.M
	if dN != 0 {
		goto h
	}
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bM
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fY
	bN = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bM
	dO = Fn3804(m, b+416, b+400)
	a = m.M
	if dO != 0 {
		goto v
	}
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bO
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f0
	bP = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	dP = Fn3804(m, b+352, b+336)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
k:
	E = base.I32_trunc_sat_f64_u(D)
	j = base.I32_wrap_i64(bv)
	dE = base.B2i32(j != 1)
	if j != 1 {
		goto br
	}
	if E == 1 {
		goto f
	}
br:
	if j != 1 {
		goto bs
	}
	if E == 3 {
		goto g
	}
bs:
	dF = base.B2i32(j != 1)
	if j != 1 {
		goto bt
	}
	if E == 26 {
		goto c
	}
bt:
	if j != 1 {
		goto d
	}
	if E == 27 {
		goto c
	}
	goto d
ba:
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f4
	Fn3806(m, b+2976, b+144, 48512, 1529432)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto bb
bd:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ai = 0
		goto bu
	}
	cI = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cI)), k)
	if base.F64_lt(K, float64(0)) != 0 {
		goto bv
	}
	cJ = K
bw:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cJ))
bu:
	aj = ai
	goto be
bv:
	cJ = base.F64_add(K, cI)
	goto bw
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	goto bq
bh:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		al = 0
		goto bx
	}
	cK = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cK)), l)
	if base.F64_lt(L, float64(0)) != 0 {
		goto by
	}
	cL = L
bz:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
bx:
	am = al
	goto bi
by:
	cL = base.F64_add(L, cK)
	goto bz
bk:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ap = 0
		goto bA
	}
	cO = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cO)), n)
	if base.F64_lt(N, float64(0)) != 0 {
		goto bB
	}
	cP = N
bC:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
bA:
	aq = ap
	goto bl
bB:
	cP = base.F64_add(N, cO)
	goto bC
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ar = 0
		goto bD
	}
	cQ = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), cQ)), f)
	if base.F64_lt(O, float64(0)) != 0 {
		goto bE
	}
	cR = O
bF:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
bD:
	as = ar
	goto bo
bE:
	cR = base.F64_add(O, cQ)
	goto bF
aY:
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gD
	Fn3806(m, b+2944, b+256, 48512, 1530584)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aZ
a1:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ax = 0
		goto bG
	}
	cS = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cS)), o)
	if base.F64_lt(P, float64(0)) != 0 {
		goto bH
	}
	cT = P
bI:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cT))
bG:
	ay = ax
	goto a2
bH:
	cT = base.F64_add(P, cS)
	goto bI
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 0
	goto a9
a4:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aA = 0
		goto bJ
	}
	cU = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cU)), p)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto bK
	}
	cV = Q
bL:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
bJ:
	aB = aA
	goto a5
bK:
	cV = base.F64_add(Q, cU)
	goto bL
a7:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aD = 0
		goto bM
	}
	cW = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cW)), q)
	if base.F64_lt(R, float64(0)) != 0 {
		goto bN
	}
	cX = R
bO:
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
bM:
	aE = aD
	goto a8
bN:
	cX = base.F64_add(R, cW)
	goto bO
aF:
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hb
	Fn3806(m, b+2640, b+1888, 48512, 1531088)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hd
	goto aG
aI:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aG = 0
		goto bP
	}
	cY = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cY)), r)
	if base.F64_lt(S, float64(0)) != 0 {
		goto bQ
	}
	cZ = S
bR:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cZ))
bP:
	aH = aG
	goto aJ
bQ:
	cZ = base.F64_add(S, cY)
	goto bR
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 0
	goto aX
aM:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aJ = 0
		goto bS
	}
	c0 = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), c0)), s)
	if base.F64_lt(T, float64(0)) != 0 {
		goto bT
	}
	c1 = T
bU:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
bS:
	aK = aJ
	goto aN
bT:
	c1 = base.F64_add(T, c0)
	goto bU
aP:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aN = 0
		goto bV
	}
	c3 = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), c3)), t)
	if base.F64_lt(U, float64(0)) != 0 {
		goto bW
	}
	c4 = U
bX:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c4))
bV:
	aO = aN
	goto aQ
bW:
	c4 = base.F64_add(U, c3)
	goto bX
aS:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aP = 0
		goto bY
	}
	c5 = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), c5)), g)
	if base.F64_lt(V, float64(0)) != 0 {
		goto bZ
	}
	c6 = V
b0:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c6))
bY:
	aQ = aP
	goto aT
bZ:
	c6 = base.F64_add(V, c5)
	goto b0
aU:
	c7 = float64(0)
	goto aV
ak:
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hS
	Fn3806(m, b+2640, b+1424, 48512, 1531520)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hU
	goto al
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aT = 0
		goto b1
	}
	c8 = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), c8)), u)
	if base.F64_lt(W, float64(0)) != 0 {
		goto b2
	}
	c9 = W
b3:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c9))
b1:
	aU = aT
	goto ao
b2:
	c9 = base.F64_add(W, c8)
	goto b3
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 0
	goto aC
ar:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aW = 0
		goto b4
	}
	da = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), da)), v)
	if base.F64_lt(X, float64(0)) != 0 {
		goto b5
	}
	db = X
b6:
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(db))
b4:
	aX = aW
	goto as
b5:
	db = base.F64_add(X, da)
	goto b6
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		a0 = 0
		goto b7
	}
	dd = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), dd)), w)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto b8
	}
	de = Y
b9:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(de))
b7:
	a1 = a0
	goto av
b8:
	de = base.F64_add(Y, dd)
	goto b9
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		a2 = 0
		goto ca
	}
	df = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), df)), h)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto cb
	}
	dg = Z
cc:
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dg))
ca:
	a3 = a2
	goto ay
cb:
	dg = base.F64_add(Z, df)
	goto cc
az:
	dh = float64(0)
	goto aA
T:
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iu
	Fn3806(m, b+2640, b+1184, 48512, 1531736)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iw
	goto U
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		a7 = 0
		goto cd
	}
	di = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), di)), x)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto ce
	}
	dj = aa
cf:
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dj))
cd:
	a8 = a7
	goto X
ce:
	dj = base.F64_add(aa, di)
	goto cf
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	goto ai
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		ba = 0
		goto cg
	}
	dk = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), dk)), y)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto ch
	}
	dl = ab
ci:
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dl))
cg:
	bb = ba
	goto ab
ch:
	dl = base.F64_add(ab, dk)
	goto ci
ac:
	dm = float64(0)
	goto ad
ag:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		be = 0
		goto cj
	}
	dn = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), dn)), z)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto ck
	}
	do = ac
cl:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(do))
cj:
	bf = be
	goto ah
ck:
	do = base.F64_add(ac, dn)
	goto cl
w:
	dp = float64(0)
	goto x
z:
	js = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jt
	Fn3806(m, b+2640, b+608, 48512, 1532312)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jv
	goto A
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		bj = 0
		goto cm
	}
	dq = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), dq)), A)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto cn
	}
	dr = ad
co:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dr))
cm:
	bk = bj
	goto D
cn:
	dr = base.F64_add(ad, dq)
	goto co
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = 0
	goto P
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		bm = 0
		goto cp
	}
	ds = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), ds)), B)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto cq
	}
	dt = ae
cr:
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dt))
cp:
	bn = bm
	goto H
cq:
	dt = base.F64_add(ae, ds)
	goto cr
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		bq = 0
		goto cs
	}
	dv = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), dv)), C)
	if base.F64_lt(af, float64(0)) != 0 {
		goto ct
	}
	dw = af
cu:
	bq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dw))
cs:
	br = bq
	goto K
ct:
	dw = base.F64_add(af, dv)
	goto cu
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bs = 0
		goto cv
	}
	dx = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), dx)), i)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto cw
	}
	dy = ag
cx:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dy))
cv:
	bt = bs
	goto N
cw:
	dy = base.F64_add(ag, dx)
	goto cx
}
func Fn82(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var cq, b, cr, cs, ct, c, C, cu, D, f, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, ah, cM, ai, cN, aj int32
	var cO, cP, ak, cQ, al, am, an, cR, ao, ap, cS, cT, cU, cV, cW, aq int32
	var cX, cY, cZ, c0, c1, ar, as, at, c2, c3, c4, c5, c6, c7, c8, E int32
	var q, c9, da, db, dc, dd, de, df, dg, dh, di, dj, au, dk, av, aw int32
	var ax, dl, ay, az, dm, dn, do, aA, dp, aB, dq, dr, ds, aC, dt, aD int32
	var aE, aF, du, aG, aH, dv, dw, dx, dy, aI, aJ, aK, dz, dA, dB, dC int32
	var dD, dE, aL, aM, aN, dF, dG, dH, dI, aO, dJ, aP, aQ, aR, dK, aS int32
	var aT, dL, aU, aV, dM, dN, aW, dO, dP, dQ, aX, dR, dS, H, dT, aY int32
	var g, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, aZ, ec, h, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var d, a0, a1, I, eA, eB, eC, eD, eE, a2, eF, eG, eH, eI, eJ, J int64
	var eK, eL, eM, eN, eO, a3, eP, eQ, eR, eS, eT, K, eU, eV, eW, eX int64
	var eY, eZ, e0, e1, e2, e3, e4, e5, L, e6, e7, e8, e9, fa, fb, fc int64
	var a4, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, N, fw, a5, fx, fy, a6, a7, fz, fA, a8, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, fY, a9, fZ, f0, f1, f2, f3, ba, bb, f4, f5 int64
	var bc, bd, be, bf, f6, f7, bg, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, bh, i, gq, gr, gs, gt, gu, gv int64
	var gw, gx, gy, gz, gA, gB, bi, gC, gD, bj, gE, gF, gG, gH, gI, bk int64
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	var gZ, g0, g1, O, g2, g3, g4, g5, g6, g7, P, g8, g9, ha, hb, hc int64
	var bl, bm, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, Q, hs, ht, hu, hv, hw, R, hx, hy, hz, hA, hB, bn, bo, hC int64
	var hD, hE, hF, bp, hG, bq, hH, hI, hJ, hK, br, bs, hL, hM, hN, hO int64
	var S, hP, hQ, hR, bt, bu, hS, hT, hU, hV, z, hW, hX, T, hY, hZ int64
	var bv, bw, h0, h1, h2, h3, j, h4, h5, h6, h7, U, bx, h8, h9, ia int64
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, by int64
	var F, A, ip, iq, e, ir, bz, bA, bB, r, bC, V, bD, is, k, bE float64
	var W, bF, it, bG, bH, iu, bI, bJ, s, bK, X, bL, bM, bN, iv, B float64
	var iw, bO, t, bP, Y, bQ, ix, l, bR, Z, bS, iy, bT, u, bU, aa float64
	var bV, iz, n, bW, ab, bX, bY, bZ, v, b0, ac, b1, b2, b3, b4, b5 float64
	var w, b6, ad, b7, b8, b9, ca, x, cb, ae, cc, iA, o, cd, af, ce float64
	var iB, cf, cg, ch, ci, cj, iC, p, ck, ag, cl, cm, G, y, cn, co float64
	var iD, iE, cp, iF float64
	_, _ = c9, da
	cq = m.G0
	b = cq - 4256
	m.G0 = b
	if 33030144 <= uint32(b+2176) {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cr-(b+2176)) < 131073 {
		goto p
	}
	Fn1427(m, b+2176)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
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
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ct + l1
	F = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = -4615739258092021350
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = uint8(cu)
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	a0 = base.I64_extend_i32_u(D)
	if a0&127 != 67 {
		goto q
	}
	f = base.I32_trunc_sat_f64_u(A)
	cv = *(*int32)(unsafe.Add(a, _consts[10]))
	if cv != f {
		goto E
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = cw
E:
	cx = *(*int32)(unsafe.Add(a, _consts[12]))
	if cx != f {
		goto F
	}
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = cy
F:
	cz = *(*int32)(unsafe.Add(a, _consts[14]))
	if cz != f {
		goto G
	}
	cA = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = cA
G:
	cB = *(*int32)(unsafe.Add(a, _consts[16]))
	if cB != f {
		goto H
	}
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = cC
H:
	cD = *(*int32)(unsafe.Add(a, _consts[18]))
	if cD != f {
		goto I
	}
	cE = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = cE
I:
	cF = *(*int32)(unsafe.Add(a, _consts[20]))
	if cF != f {
		goto J
	}
	cG = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = cG
J:
	cH = *(*int32)(unsafe.Add(a, _consts[22]))
	if cH != f {
		goto K
	}
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cI
K:
	cJ = *(*int32)(unsafe.Add(a, _consts[24]))
	if cJ != f {
		goto q
	}
	cK = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cK
q:
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = uint8(cL)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = int64(-9223372036854775807 - 1)
	ip = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = a1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	cM = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = uint8(cM)
	Fn3723(m, l1)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	cN = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = uint8(cN)
	iq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = a1
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	ir = *(*float64)(unsafe.Add(a, uint32(c)+3064))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3072)))
	I = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = I
	eA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eA
	if 1 < uint64(I+-1) {
		goto L
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l6)))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto r
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = J
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eK
	if 1 < uint64(J+-1) {
		goto M
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto s
	}
h:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = K
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eU
	if 1 < uint64(K+-1) {
		goto N
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto t
	}
i:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = L
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e6
	if 1 < uint64(L+-1) {
		goto O
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto u
	}
j:
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c5 != 9 {
		goto P
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fn
	Fn1996(m, b+2160, b+1472)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
Q:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fv
	Fn3806(m, b+4240, b+1456, 86328, 1331648)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = N
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fw
	B = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if N != 1 {
		goto R
	}
	if base.F64_eq(B, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(B, float64(11)) != 0 {
		goto c
	}
	if base.F64_eq(B, float64(15)) != 0 {
		goto c
	}
	if base.F64_ne(B, float64(23)) != 0 {
		goto k
	}
b:
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hF
	Fn3806(m, b+4240, b+336, 123240, 1335320)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bp
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hG
	bq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bq
	ca = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = base.I64_extend_i32_u(aO) & 255
	if bp == 1 {
		aP = b + 2160
		goto S
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hI
	Fn1523(m, b+4240, b+320)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	aP = b + 4240
S:
	x = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
U:
	if aO&255 == 1 {
		o = ca
		goto V
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hK
	Fn1523(m, b+4224, b+304)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	o = iA
V:
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	aU = 1
	iB = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	aV = base.B2i32(dL != aU) | base.F64_ne(iB, base.F64_convert_i32_s(aT&aR))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aV)
	if aV != aU {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	cf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = br
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cf
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bs
	if br != bs {
		goto Z
	}
	aW = base.F64_ge(cf, float64(0))
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aW)
Y:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = S
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hP
	if 1 < uint64(S+-1) {
		goto ab
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto v
	}
w:
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	p = iC
ac:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	if 1 < uint64(z+-1) {
		goto ad
	}
	ck = float64(0)
	if base.F64_gt(p, ck)|base.F64_lt(p, ck) == 1 {
		goto x
	}
	j = z
	y = p
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = j
	if 1 < uint64(j+-1) {
		goto ae
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto y
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.I64_extend_i32_u(C) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 0
	if C&255 != 1 {
		goto af
	}
	if base.F64_ge(F, float64(0)) == 0 {
		goto e
	}
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = uint8(eu)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = F
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a0 & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 0
	if D&255 != 1 {
		goto ag
	}
	if base.F64_ge(A, float64(0)) == 0 {
		goto f
	}
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = uint8(ex)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = A
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = ip
	if uint32(ah&255) < 3 {
		goto ah
	}
	Fn3723(m, l1)
	a = m.M
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = iq
	if uint32(ai&255) < 3 {
		goto ai
	}
	Fn3723(m, l1)
	a = m.M
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+3072)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+3064)) = ir
	if uint32(aj&255) < 3 {
		goto aj
	}
	Fn3723(m, l1)
	a = m.M
aj:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	m.G0 = b + 4256
	return
a:
	return
r:
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eE
	Fn3806(m, b+2144, b+1776, 123240, 1326464)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = e
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	bB = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(ak) & 255
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if eF == 1 {
		al = b + 2144
		goto ak
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eH
	Fn1523(m, b+4240, b+1760)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	al = b + 4240
ak:
	r = *(*float64)(unsafe.Add(a, uint32(al)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
am:
	if ak&255 == 1 {
		k = bB
		goto an
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eJ
	Fn1523(m, b+4224, b+1744)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	k = is
an:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ap:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 2
	it = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.B2i32(cS != 1) | base.F64_ne(it, base.F64_convert_i32_s(ap&an)))
	goto g
L:
	if I == 0 {
		goto g
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eC
	cO = Fn3680(m, b+1792)
	a = m.M
	if cO == 0 {
		goto g
	}
	goto r
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		am = 0
		goto aq
	}
	bC = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bC)), r)
	if base.F64_lt(V, float64(0)) != 0 {
		goto ar
	}
	bD = V
as:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bD))
aq:
	an = am
	goto am
ar:
	bD = base.F64_add(V, bC)
	goto as
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ao = 0
		goto at
	}
	bE = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bE)), k)
	if base.F64_lt(W, float64(0)) != 0 {
		goto au
	}
	bF = W
av:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bF))
at:
	ap = ao
	goto ap
au:
	bF = base.F64_add(W, bE)
	goto av
s:
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eO
	Fn3806(m, b+2128, b+1712, 159592, 1326536)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 0
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a3
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if eP != a3 {
		goto aw
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aq = base.F64_gt(iu, float64(0))
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(aq)
	goto h
M:
	if J == 0 {
		goto h
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eM
	cT = Fn3680(m, b+1728)
	a = m.M
	if cT == 0 {
		goto h
	}
	goto s
aw:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eT
	cV = Fn3800(m, b+1696, b+1680)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aq = base.B2i32(cV == -1)
	goto ax
t:
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cY != 9 {
		goto ay
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eY
	Fn1996(m, b+2112, b+1632)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
az:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if e3 == 1 {
		ar = b + 2112
		goto aA
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e5
	Fn1523(m, b+4240, b+1616)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ar = b + 4240
aA:
	s = *(*float64)(unsafe.Add(a, uint32(ar)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(at & 1)
	goto i
N:
	if K == 0 {
		goto i
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eW
	cX = Fn3680(m, b+1664)
	a = m.M
	if cX == 0 {
		goto i
	}
	goto t
ay:
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e0
	Fn3806(m, b+4240, b+1648, 48512, 1326608)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e2
	goto az
aB:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		as = 0
		goto aD
	}
	bK = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), bK)), s)
	if base.F64_lt(X, float64(0)) != 0 {
		goto aE
	}
	bL = X
aF:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bL))
aD:
	at = as
	goto aC
aE:
	bL = base.F64_add(X, bK)
	goto aF
u:
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fc
	Fn3806(m, b+2080, b+1584, 159592, 1331504)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a4
	iv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = iv
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fd
	fh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a4
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fl
	Fn1132(m, b+4240, l1, b+1568, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto j
O:
	if L == 0 {
		goto j
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e8
	c2 = Fn3680(m, b+1600)
	a = m.M
	if c2 == 0 {
		goto j
	}
	goto u
P:
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fp
	Fn3806(m, b+4240, b+1488, 48512, 1331576)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fr
	goto Q
aG:
	Fn3694(m, 42, 85048)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hq
	Fn1215(m, b+4240, l1, b+752, b+736, b+720, b+704, b+688, b+672)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hr
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = Q
	if 1 < uint64(Q+-1) {
		goto aI
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l6)))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto z
	}
m:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = R
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hx
	if 1 < uint64(R+-1) {
		goto aJ
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto A
	}
	goto b
aK:
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f3
	Fn3806(m, b+4240, b+1408, 147208, 1332368)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ba
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f5
	Fn3806(m, b+4240, b+1392, 149152, 1332440)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bd
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = be
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bc
	di = Fn3804(m, b+1376, b+1360)
	a = m.M
	if di != 0 {
		goto aL
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f7
	Fn3806(m, b+4240, b+1152, 148248, 1332512)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bg
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = e
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	bO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = base.I64_extend_i32_u(au) & 255
	if bg == 1 {
		av = b + 2112
		goto aM
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ga
	Fn1523(m, b+4240, b+1136)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	av = b + 4240
aM:
	t = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto aN
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aO:
	if au&255 == 1 {
		l = bO
		goto aP
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gc
	Fn1523(m, b+4224, b+1120)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	l = ix
aP:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aQ
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aR:
	if az&ax == 0 {
		goto aS
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gp
	Fn1215(m, b+4240, l1, b+1104, b+1088, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
aT:
	iy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gB
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = iy
aU:
	O = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = O
	g2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = g2
	if 1 < uint64(O+-1) {
		goto aV
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l6)))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto B
	}
n:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = P
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g8
	if 1 < uint64(P+-1) {
		goto aW
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto C
	}
	goto b
c:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fY
	Fn1215(m, b+4240, l1, b+464, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	iw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a9
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	Fn77(m, b+4240, l1, b+368, b+352)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto b
k:
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a5
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fy
	a6 = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a5
	db = Fn3804(m, b+1440, b+1424)
	a = m.M
	if db != 0 {
		goto aK
	}
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a7
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fA
	a8 = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	dc = Fn3804(m, b+784, b+768)
	a = m.M
	if dc != 0 {
		goto aH
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fM
	Fn1215(m, b+4240, l1, b+560, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
R:
	E = base.I32_trunc_sat_f64_u(B)
	q = base.I32_wrap_i64(N)
	c9 = base.B2i32(q != 1)
	if q != 1 {
		goto aX
	}
	if E == 0 {
		goto c
	}
aX:
	if q != 1 {
		goto aY
	}
	if E == 11 {
		goto c
	}
aY:
	da = base.B2i32(q != 1)
	if q != 1 {
		goto aZ
	}
	if E == 15 {
		goto c
	}
aZ:
	if q != 1 {
		goto k
	}
	if E == 23 {
		goto b
	}
	goto k
aL:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if dr == 0 {
		goto aG
	}
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bi
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gD
	bj = 4684333775331524608
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bi
	Fn1777(m, b+2064, b+1344, b+1328, 1683317157)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bT
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(aC) & 255
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if gE == 1 {
		aD = b + 2064
		goto a0
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gG
	Fn1523(m, b+4224, b+1312)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aD = b + 4224
a0:
	u = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto a1
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
a2:
	if aC&255 == 1 {
		n = bT
		goto a3
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gI
	Fn1523(m, b+1808, b+1296)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	n = iz
a3:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto a4
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_s(aH | aF)
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bk
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bk
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gL
	Fn1559(m, b+4240, b+1280, 148248, b+1264, 1335104, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gZ
	Fn1215(m, b+4240, l1, b+1248, b+1232, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g1
	goto aU
aN:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aw = 0
		goto a6
	}
	bP = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), bP)), t)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto a7
	}
	bQ = Y
a8:
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bQ))
a6:
	ax = aw
	goto aO
a7:
	bQ = base.F64_add(Y, bP)
	goto a8
aQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ay = 0
		goto a9
	}
	bR = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bR)), l)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto ba
	}
	bS = Z
bb:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bS))
a9:
	az = ay
	goto aR
ba:
	bS = base.F64_add(Z, bR)
	goto bb
aS:
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[40]))
	aA = Fn3674(m, dn, 6)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = aA + dp
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aB))) = do + 831
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aA)
	bh = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bh
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gA
	Fn1139(m, b+4240, b+1008, l1, b+992, b+976, b+960, b+944, b+928, b+912, b+896)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aT
a1:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aE = 0
		goto bc
	}
	bU = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), bU)), u)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto bd
	}
	bV = aa
be:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bV))
bc:
	aF = aE
	goto a2
bd:
	bV = base.F64_add(aa, bU)
	goto be
a4:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aG = 0
		goto bf
	}
	bW = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bW)), n)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bg
	}
	bX = ab
bh:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bX))
bf:
	aH = aG
	goto a5
bg:
	bX = base.F64_add(ab, bW)
	goto bh
B:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if g5 == 1 {
		aI = b + 2048
		goto bi
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g7
	Fn1523(m, b+4240, b+864)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aI = b + 4240
bi:
	v = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bj
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(aK & 2048)
	goto n
aV:
	if O == 0 {
		goto n
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g4
	dx = Fn3680(m, b+880)
	a = m.M
	if dx == 0 {
		goto n
	}
	goto B
bj:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aJ = 0
		goto bl
	}
	b0 = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), b0)), v)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bm
	}
	b1 = ac
bn:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b1))
bl:
	aK = aJ
	goto bk
bm:
	b1 = base.F64_add(ac, b0)
	goto bn
C:
	hb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hc
	Fn3806(m, b+4240, b+832, 147936, 1335176)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bl
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = he
	Fn1176(m, b+4240, l1, b+816, b+800)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto b
aW:
	if P == 0 {
		goto b
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ha
	dz = Fn3680(m, b+848)
	a = m.M
	if dz == 0 {
		goto b
	}
	goto C
z:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if hu == 1 {
		aL = b + 2048
		goto bo
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hw
	Fn1523(m, b+4240, b+640)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aL = b + 4240
bo:
	w = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bp
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(aN & 2048)
	goto m
aI:
	if Q == 0 {
		goto m
	}
	hs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ht
	dD = Fn3680(m, b+656)
	a = m.M
	if dD == 0 {
		goto m
	}
	goto z
bp:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		aM = 0
		goto br
	}
	b6 = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), b6)), w)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bs
	}
	b7 = ad
bt:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b7))
br:
	aN = aM
	goto bq
bs:
	b7 = base.F64_add(ad, b6)
	goto bt
A:
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hB
	Fn3806(m, b+4240, b+608, 147936, 1335248)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bn
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hD
	Fn80(m, b+4240, l1, b+592, b+576)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
aJ:
	if R == 0 {
		goto b
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hz
	dF = Fn3680(m, b+624)
	a = m.M
	if dF == 0 {
		goto b
	}
	goto A
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		aQ = 0
		goto bu
	}
	cb = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), cb)), x)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto bv
	}
	cc = ae
bw:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
bu:
	aR = aQ
	goto U
bv:
	cc = base.F64_add(ae, cb)
	goto bw
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aS = 0
		goto bx
	}
	cd = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cd)), o)
	if base.F64_lt(af, float64(0)) != 0 {
		goto by
	}
	ce = af
bz:
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
bx:
	aT = aS
	goto X
by:
	ce = base.F64_add(af, cd)
	goto bz
Z:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hO
	dM = Fn3800(m, b+288, b+272)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aW = base.B2i32(dM < 1)
	goto aa
v:
	ci = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ci
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bu
	if bt != bu {
		goto bA
	}
	aX = base.F64_ge(ci, float64(0))
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	cj = base.F64_convert_i32_u(aX)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = cj
	p = cj
	goto ac
ab:
	if S == 0 {
		goto w
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hR
	dO = Fn3680(m, b+256)
	a = m.M
	if dO == 0 {
		goto w
	}
	goto v
bA:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hV
	dP = Fn3800(m, b+240, b+224)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aX = base.B2i32(dP < 1)
	goto bB
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = ag
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	T = base.I64_extend_i32_u(H) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = T
	if 1 < uint32((H+-1)&255) {
		goto bC
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) != 1 {
		goto o
	}
	j = T
	y = ag
	goto d
ad:
	if z == 0 {
		j = 0
		y = p
		goto d
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hX
	dS = Fn3680(m, b+208)
	a = m.M
	if dS == 0 {
		j = z
		y = p
		goto d
	}
	goto x
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = e
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	bv = base.I64_extend_i32_u(aY)
	bw = bv & 255
	G = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if bv&127 != 67 {
		goto bD
	}
	g = base.I32_trunc_sat_f64_u(G)
	dU = *(*int32)(unsafe.Add(a, _consts[10]))
	if dU != g {
		goto bE
	}
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dV
bE:
	dW = *(*int32)(unsafe.Add(a, _consts[12]))
	if dW != g {
		goto bF
	}
	dX = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dX
bF:
	dY = *(*int32)(unsafe.Add(a, _consts[14]))
	if dY != g {
		goto bG
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dZ
bG:
	d0 = *(*int32)(unsafe.Add(a, _consts[16]))
	if d0 != g {
		goto bH
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = d1
bH:
	d2 = *(*int32)(unsafe.Add(a, _consts[18]))
	if d2 != g {
		goto bI
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = d3
bI:
	d4 = *(*int32)(unsafe.Add(a, _consts[20]))
	if d4 != g {
		goto bJ
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = d5
bJ:
	d6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if d6 != g {
		goto bK
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = d7
bK:
	d8 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d8 != g {
		goto bL
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = d9
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = G
bM:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h3
	ea = Fn3800(m, b+176, b+160)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aZ = base.B2i32(ea == -1)
bN:
	j = 2
	y = base.F64_convert_i32_u(aZ)
	goto d
bC:
	if H&255 == 0 {
		goto o
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hZ
	dT = Fn3680(m, b+192)
	a = m.M
	if dT != 0 {
		j = T
		y = ag
		goto d
	}
	goto o
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = G
	if aY&255 != 1 {
		goto bM
	}
	aZ = base.F64_gt(G, float64(0.05))
	goto bN
y:
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = h6
	iD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = iD
	h7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = h7
	iE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = iE
	cp = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	if U&127 != 67 {
		goto D
	}
	h = base.I32_trunc_sat_f64_u(cp)
	ed = *(*int32)(unsafe.Add(a, _consts[10]))
	if ed != h {
		goto bO
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = ee
bO:
	ef = *(*int32)(unsafe.Add(a, _consts[12]))
	if ef != h {
		goto bP
	}
	eg = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = eg
bP:
	eh = *(*int32)(unsafe.Add(a, _consts[14]))
	if eh != h {
		goto bQ
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = ei
bQ:
	ej = *(*int32)(unsafe.Add(a, _consts[16]))
	if ej != h {
		goto bR
	}
	ek = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ek
bR:
	el = *(*int32)(unsafe.Add(a, _consts[18]))
	if el != h {
		goto bS
	}
	em = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = em
bS:
	en = *(*int32)(unsafe.Add(a, _consts[20]))
	if en != h {
		goto bT
	}
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = eo
bT:
	ep = *(*int32)(unsafe.Add(a, _consts[22]))
	if ep != h {
		goto bU
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = eq
bU:
	er = *(*int32)(unsafe.Add(a, _consts[24]))
	if er != h {
		goto D
	}
	es = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = es
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = cp
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bx
	iF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = iF
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ig
	Fn362(m, b+4240, l1, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto l
ae:
	if j == 0 {
		goto l
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h5
	ec = Fn3680(m, b+144)
	a = m.M
	if ec == 0 {
		goto l
	}
	goto y
af:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ik
	ev = Fn3800(m, b+48, b+32)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if 0 < ev {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = F
	if uint32(C&255) < 3 {
		goto e
	}
	Fn3723(m, l1)
	a = m.M
	goto e
ag:
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = io
	ey = Fn3800(m, b+16, b)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if 0 < ey {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = A
	if uint32(D&255) < 3 {
		goto f
	}
	Fn3723(m, l1)
	a = m.M
	goto f
}
func Fn1200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dk, b, dl, dm, h, T, U, A, q, dn, do, dp, dq, d, dr, r int32
	var V, W, ds, X, dt, Y, Z, du, dv, aa, dw, ab, dx, e, c, ac int32
	var ad, dy, ae, af, dz, ag, dA, ah, dB, dC, dD, dE, ai, aj, dF, dG int32
	var ak, dH, dI, dJ, dK, dL, dM, al, am, dN, dO, B, dP, dQ, dR, an int32
	var dS, dT, ao, ap, dU, aq, dV, ar, dW, dX, dY, dZ, d0, d1, d2, as int32
	var at, d3, au, d4, av, d5, aw, ax, C, s, d6, d7, d8, d9, l, ea int32
	var ay, t, az, aA, eb, aB, aC, D, u, ec, ed, ee, ef, n, eg, aD int32
	var v, aE, eh, ei, aF, ej, w, ek, aG, el, em, en, eo, aH, ep, eq int32
	var er, es, et, E, F, eu, ev, ew, aI, ex, aJ, ey, ez, eA, o, G int32
	var eB, f, aK, eC, aL, H, eD, eE, eF, eG, eH, eI, eJ, aM, eK, eL int32
	var eM, eN, eO, eP, eQ, aN, eR, aO, eS, eT, aP, eU, aQ, eV, aR, aS int32
	var eW, aT, aU, eX, aV, aW, eY, aX, aY, eZ, aZ, a0, e0, a1, a2, e1 int32
	var a3, a4, a5, a6, e2, a7, e3, a8, a9, e4, ba, e5, bb, e6, bc, bd int32
	var e7, be, e8, bf, e9, bg, bh, fa, bi, fb, bj, fc, bk, bl, fd, bm int32
	var fe, bn, ff, bo, bp, fg, bq, fh, br, fi, bs, bt, fj, bu, fk, bv int32
	var fl, bw, bx, fm, by, bz, fn, bA, fo, bB, fp, fq, fr, fs, bC, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, bD, fM, fN, bE, fO, fP, fQ, fR, fS, fT, fU, fV int32
	var g, bF, bG, fW, fX, fY, fZ, f0, f1, f2, bH, bI, f3, f4, f5, f6 int64
	var f7, f8, I, f9, ga, gb, bJ, bK, bL, bM, i, gc, gd, ge, gf, gg int64
	var gh, gi, bN, x, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var bO, bP, gw, gx, gy, gz, gA, gB, J, gC, bQ, gD, gE, gF, gG, gH int64
	var gI, bR, bS, gJ, gK, bT, bU, gL, gM, bV, bW, gN, gO, gP, gQ, gR int64
	var gS, p, gT, gU, bX, gV, gW, gX, gY, gZ, bY, g0, g1, y, bZ, g2 int64
	var g3, b0, g4, g5, g6, g7, g8, b1, g9, ha, z, b2, hb, hc, b3, hd int64
	var he, hf, b4, b5, b6, b7, hg, hh, hi, hj, hk, hl, b8, hm, hn, ho int64
	var b9, ca, cb, k, cc, cd, ce, cf, hp, hq, hr, hs, ht, hu, cg, ch int64
	var hv, hw, ci, cj, hx, hy, hz, hA, K, hB, hC, hD, ck, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, cl, cm, cn, co, cp, hM, hN, hO, hP, cq, cr int64
	var cs, hQ, hR, hS, hT, ct, cu, cv, hU, hV, hW, hX, cw, cx, cy, hY int64
	var hZ, h0, h1, cz, cA, cB, h2, h3, h4, h5, cC, cD, cE, h6, h7, h8 int64
	var h9, cF, ia, ib, ic, id, ie, ig, cG, ih, ii, ij, ik, il, im, cH int64
	var in, io, ip, iq, ir, is, cI, it, iu, iv, iw, ix, iy, cJ, iz, iA int64
	var iB, iC, iD, iE, cK, iF, iG, iH, iI, iJ, iK, cL, iL, iM, iN, iO int64
	var iP, iQ, cM, iR, iS, iT, iU, iV, iW, iX, cN, iY, iZ, i0, i1, i2 int64
	var i3, cO, i4, cP, i5, i6, i7, i8, i9, ja, jb, cQ, cR, cS, cT, cU int64
	var jc, jd, je, jf, jg, L, jh, ji, jj, cV, cW, cX, cY, jk, j, cZ int64
	var c0, jl, jm, jn, jo, jp, jq, c1 int64
	var c2, c3, c4, c5, c6, jr, js, N, c7, O, jt, ju, P, jv, jw, c8 float64
	var Q, jx, c9, R, jy, jz, da, S, jA, jB, db, dc, jC, jD, dd, de float64
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT float64
	var df, dg, dh, di, dj, jU float64
	dk = m.G0
	b = dk - 4416
	m.G0 = b
	if 33030144 <= uint32(b+2368) {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dl-(b+2368)) < 131073 {
		goto h
	}
	Fn1427(m, b+2368)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	h = *(*int32)(unsafe.Add(a, _consts[40]))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[44]))))
	A = T * 12
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	dn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	if uint32(dn) <= uint32(q) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45]))) = q + U
	do = *(*int32)(unsafe.Add(a, _consts[47]))
	dp = 37
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(q)>>4)))) = uint8(dp)
	d = q
s:
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dr+d))) = l1
	r = d + 32
	V = 0
t:
	W = 0
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	X = ds + r
	*(*uint8)(unsafe.Add(a, uint32(X+-16))) = uint8(W)
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(X+-24))) = bF
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = dt + r
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(Y+-8))) = bF
	Z = V + 2
	if 24 != Z {
		r = r + 32
		V = Z
		goto t
	}
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(du+d)+4)) = 24
	dv = 0
	aa = Fn3674(m, dv, 6)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = aa + dw
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ab))) = h + 150
	dx = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	ac = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = base.F64_convert_i32_u(aa)
	Fn3723(m, d)
	a = m.M
	ad = Fn3674(m, dx, ac)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = ad + dy
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ae))) = h + 151
	af = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = base.F64_convert_i32_u(ad)
	Fn3723(m, d)
	a = m.M
	dz = 0
	ag = Fn3674(m, dz, af)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = ag + dA
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ah))) = h + 144
	dB = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(dB)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = base.F64_convert_i32_u(ag)
	Fn3723(m, d)
	a = m.M
	dC = Fn1861(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(dC)
	bG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bG
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fW
	Fn3806(m, b+2336, b+1720, 84088, 1057832)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	switch ai {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 33:
		goto A
	case 67:
		goto i
	default:
	}
	if ai == 195 {
		goto i
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4673071752606121984
b:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f2
	aj = Fn3786(m, b+1688, 536, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 2
	if aj != 0 {
		goto B
	}
	c2 = float64(1)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = c2
	if aj != 0 {
		goto D
	}
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bH
	bI = 4680514896570351616
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bH
	Fn1978(m, b+2288, b+1672, 1159059753)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f4
	Fn3806(m, b+2272, b+1656, 84160, 1123496)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	if ak != 33 {
		goto E
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f6
	Fn1896(m, b+2160, b+1640)
	a = m.M
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f8
	dH = Fn3786(m, b+1624, 26696, 8)
	a = m.M
	c4 = base.F64_convert_i32_s(dH)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = c4
D:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = I
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = f9
	if 1 < uint64(I+-1) {
		goto G
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto j
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(al)
	am = e + al
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	js = *(*float64)(unsafe.Add(a, uint32(am)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bN
	if bN == 0 {
		goto H
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = x
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = x
	Fn1559(m, b+2192, b+1448, 95312, b+1432, 1123640, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gm
	gn = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gn
	gp = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gp
	Fn3806(m, b+2352, b+1416, 92344, 1123712)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if B != 33 {
		goto I
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gr
	Fn1896(m, b+2048, b+1400)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gt
	dP = Fn3786(m, b+1384, 26712, 6)
	a = m.M
	N = base.F64_convert_i32_s(dP)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = N
	if base.F64_eq(N, float64(0)) != 0 {
		goto k
	}
	gu = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gu
	gv = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gv
	Fn3806(m, b+2192, b+1368, 92344, 1123784)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bO
	Fn3806(m, b+2304, b+1352, 92360, 1123856)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	if an != 33 {
		goto K
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gx
	Fn1896(m, b+2032, b+1336)
	a = m.M
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gz
	dS = Fn3786(m, b+1320, 26696, 8)
	a = m.M
	O = base.F64_convert_i32_s(dS)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = O
	if base.F64_eq(O, float64(0)) != 0 {
		goto k
	}
	gA = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gA
	gB = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gB
	Fn3806(m, b+2192, b+1208, 92344, 1123928)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = J
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gC
	jt = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = jt
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto M
	}
	Fn3723(m, d)
	a = m.M
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(ao)
	ap = e + ao
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	ju = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bQ
	dU = 0
	aq = Fn3674(m, dU, 6)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = aq + dV
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ar))) = h + 154
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(aq)
	if bQ == 0 {
		goto N
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gG
	Fn1559(m, b+2192, b+1192, 95312, b+1176, 1124072, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gI
O:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[44]))))
	C = aw * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	if uint32(d6) <= uint32(s) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45]))) = s + ax
	d7 = *(*int32)(unsafe.Add(a, _consts[47]))
	d8 = 72
	*(*uint8)(unsafe.Add(a, uint32(d7+int32(uint32(s)>>4)))) = uint8(d8)
	l = s
Q:
	ea = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	t = ay + l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	az = l + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	base.MemoryFill(m, ay+az, int32(0), int32(32))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(e+l))) = aA
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = base.F64_convert_i32_u(l)
	eb = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(eb)
	Fn3723(m, d)
	a = m.M
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[44]))))
	D = aB * 12
	u = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	ec = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	if uint32(ec) <= uint32(u) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45]))) = u + aC
	ed = *(*int32)(unsafe.Add(a, _consts[47]))
	ee = 72
	*(*uint8)(unsafe.Add(a, uint32(ed+int32(uint32(u)>>4)))) = uint8(ee)
	n = u
S:
	eg = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	v = aD + n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eg
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	aE = n + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	base.MemoryFill(m, aD+aE, int32(0), int32(32))
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(e+n))) = eh
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = base.F64_convert_i32_u(n)
	ei = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(ei)
	Fn3723(m, d)
	a = m.M
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 4607182418800017408
	ej = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(ej)
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = p
	Fn3723(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4613937818241073152
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	gT = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gT
	gU = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gU
	Fn3806(m, b+2192, b+1160, 95328, 1124288)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bX
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gV
	aG = base.I32_wrap_i64(bX)
	if aG != 33 {
		goto T
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gX
	Fn1896(m, b+2000, b+1144)
	a = m.M
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gZ
	el = Fn3786(m, b+1128, 26696, 8)
	a = m.M
	Q = base.F64_convert_i32_s(el)
U:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = Q
	if base.F64_ne(Q, float64(0)) != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 7
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bY
	em = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(em)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = bY
W:
	Fn3723(m, d)
	a = m.M
X:
	g2 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g2
	g3 = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g3
	Fn3806(m, b+2192, b+1096, 95344, 1124432)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = b0
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = g4
	aH = base.I32_wrap_i64(b0)
	if aH != 33 {
		goto Y
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g6
	Fn1896(m, b+1984, b+1080)
	a = m.M
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g8
	ep = Fn3786(m, b+1064, 26696, 8)
	a = m.M
	R = base.F64_convert_i32_s(ep)
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = R
	if base.F64_ne(R, float64(0)) != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 7
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b1
	eq = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(eq)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = b1
ab:
	Fn3723(m, d)
	a = m.M
ac:
	hb = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hb
	hc = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hc
	Fn3806(m, b+2192, b+1032, 86936, 1124576)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = b3
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hd
	if base.I32_wrap_i64(b3) == 0 {
		goto ad
	}
	he = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = he
	hf = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hf
	Fn3806(m, b+2192, b+1016, 86936, 1124648)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b4
ae:
	jz = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = jz
	E = base.I32_wrap_i64(b6)
	if uint32(E) < 3 {
		goto af
	}
	Fn3723(m, d)
	a = m.M
af:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4617315517961601024
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(F)
	b7 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = b7
	eu = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(eu)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b7
	if E != 33 {
		goto ag
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hh
	Fn1896(m, b+1968, b+1000)
	a = m.M
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hj
	ev = Fn3786(m, b+984, 26696, 8)
	a = m.M
	S = base.F64_convert_i32_s(ev)
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = S
	if base.F64_eq(S, float64(0)) != 0 {
		goto ai
	}
	ew = 0
	aI = Fn3674(m, ew, 6)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = aI + ex
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h + 156
	ey = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(ey)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = base.F64_convert_i32_u(aI)
l:
	Fn3723(m, d)
	a = m.M
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aR)
	aS = e + aR
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	jE = *(*float64)(unsafe.Add(a, uint32(aS)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cn
	if cn == 0 {
		goto aj
	}
	co = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = co
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cp
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cp
	Fn1559(m, b+2192, b+744, 95464, b+728, 1126736, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aT)
	aU = e + aT
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	jF = *(*float64)(unsafe.Add(a, uint32(aU)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cq
	if cq == 0 {
		goto ak
	}
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cr
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cs
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cs
	Fn1559(m, b+2192, b+712, 95496, b+696, 1126808, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aV)
	aW = e + aV
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	jG = *(*float64)(unsafe.Add(a, uint32(aW)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ct
	if ct == 0 {
		goto al
	}
	cu = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cu
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cv
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cv
	Fn1559(m, b+2192, b+680, 95528, b+664, 1126880, 1)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aX)
	aY = e + aX
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	jH = *(*float64)(unsafe.Add(a, uint32(aY)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cw
	if cw == 0 {
		goto am
	}
	cx = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cx
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cy
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cy
	Fn1559(m, b+2192, b+648, 95552, b+632, 1126952, 1)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aZ)
	a0 = e + aZ
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	jI = *(*float64)(unsafe.Add(a, uint32(a0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cz
	if cz == 0 {
		goto an
	}
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cA
	cB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cB
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cB
	Fn1559(m, b+2192, b+616, 95584, b+600, 1127024, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(a1)
	a2 = e + a1
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	jJ = *(*float64)(unsafe.Add(a, uint32(a2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cC
	if cC == 0 {
		goto ao
	}
	cD = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cE
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cE
	Fn1559(m, b+2192, b+584, 95608, b+568, 1127096, 1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(a3)
	a4 = e + a3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+16)))
	jK = *(*float64)(unsafe.Add(a, uint32(a4)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cF
	a5 = 0
	a6 = Fn3674(m, a5, 6)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = a6 + e2
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(a7))) = h + 159
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(a6)
	if cF == 0 {
		goto ap
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = id
	Fn1559(m, b+2192, b+552, 95648, b+536, 1127240, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(a8)
	a9 = e + a8
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+16)))
	jL = *(*float64)(unsafe.Add(a, uint32(a9)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cG
	e4 = 0
	ba = Fn3674(m, e4, 6)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = ba + e5
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bb))) = h + 160
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(ba)
	if cG == 0 {
		goto aq
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ik
	Fn1559(m, b+2192, b+520, 95680, b+504, 1127456, 1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bc)
	bd = e + bc
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+16)))
	jM = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cH
	e7 = 0
	be = Fn3674(m, e7, 6)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = be + e8
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bf))) = h + 161
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(be)
	if cH == 0 {
		goto ar
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iq
	Fn1559(m, b+2192, b+488, 95832, b+472, 1127528, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bg)
	bh = e + bg
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	jN = *(*float64)(unsafe.Add(a, uint32(bh)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cI
	fa = 0
	bi = Fn3674(m, fa, 6)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = bi + fb
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bj))) = h + 162
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(bi)
	if cI == 0 {
		goto as
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iw
	Fn1559(m, b+2192, b+456, 95872, b+440, 1127600, 1)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bk)
	bl = e + bk
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+16)))
	jO = *(*float64)(unsafe.Add(a, uint32(bl)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cJ
	fd = 0
	bm = Fn3674(m, fd, 6)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = bm + fe
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bn))) = h + 163
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(bm)
	if cJ == 0 {
		goto at
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iC
	Fn1559(m, b+2192, b+424, 95896, b+408, 1127672, 1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bo)
	bp = e + bo
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+16)))
	jP = *(*float64)(unsafe.Add(a, uint32(bp)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cK
	fg = 0
	bq = Fn3674(m, fg, 6)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, _consts[1]))
	br = bq + fh
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(br))) = h + 164
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(bq)
	if cK == 0 {
		goto au
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iI
	Fn1559(m, b+2192, b+392, 95928, b+376, 1127744, 1)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bs)
	bt = e + bs
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(bt)+16)))
	jQ = *(*float64)(unsafe.Add(a, uint32(bt)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cL
	fj = 0
	bu = Fn3674(m, fj, 6)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = bu + fk
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bv))) = h + 165
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(bu)
	if cL == 0 {
		goto av
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iO
	Fn1559(m, b+2192, b+360, 95960, b+344, 1127960, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bw)
	bx = e + bw
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(bx)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cM
	jR = *(*float64)(unsafe.Add(a, uint32(bx)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jR
	iR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	jS = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iR
	if cM == 0 {
		goto aw
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iV
	Fn1559(m, b+2192, b+328, 96072, b+312, 1128032, 1)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(by)
	bz = e + by
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	jT = *(*float64)(unsafe.Add(a, uint32(bz)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cN
	fn = 0
	bA = Fn3674(m, fn, 6)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = bA + fo
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bB))) = h + 166
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(bA)
	if cN == 0 {
		goto ax
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i1
	Fn1559(m, b+2192, b+296, 96096, b+280, 1128176, 1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = i3
	fq = Fn1861(m)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(fq)
	cO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cO
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i4
	Fn3806(m, b+2192, b+264, 84088, 1058120)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cP
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = i5
	bC = base.I32_wrap_i64(cP)
	switch bC {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	case 33:
		goto aE
	case 67:
		goto n
	default:
	}
	if bC == 195 {
		goto n
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4673071752606121984
c:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jb
	bD = Fn3786(m, b+232, 536, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 2
	if bD != 0 {
		goto aF
	}
	df = float64(1)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = df
	if bD != 0 {
		goto aH
	}
	cQ = 4680514896570351616
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cQ
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	Fn1978(m, b+2192, b+216, 1159059753)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	Fn3806(m, b+2192, b+200, 94128, 1128248)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cU
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jc
	bE = base.I32_wrap_i64(cU)
	if bE != 33 {
		goto aI
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = je
	Fn1896(m, b+1816, b+184)
	a = m.M
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jg
	fO = Fn3786(m, b+168, 26696, 8)
	a = m.M
	dh = base.F64_convert_i32_s(fO)
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = dh
aH:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = L
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jh
	if 1 < uint64(L+-1) {
		goto aK
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto o
	}
f:
	fU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fU == 0 {
		goto aL
	}
	jp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jq
aM:
	m.G0 = b + 4416
	return
a:
	return
r:
	dq = Fn3696(m, U, 37)
	a = m.M
	d = dq
	goto s
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4658498825491578880
	goto b
A:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fY
	Fn1896(m, b+2192, b+1704)
	a = m.M
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = f0
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4680518744861048832
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4673067354559610880
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4647925921678884864
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4680517645349421056
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4641803840935428096
	goto b
B:
	c2 = float64(0)
	goto C
E:
	if ak == 6 {
		goto aN
	}
	c3 = float64(0)
aO:
	c4 = c3
	goto F
aN:
	c3 = float64(1)
	goto aO
j:
	bJ = 4680514896570351616
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bK
	Fn1978(m, b+2192, b+1592, 1159059753)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bL
	Fn3806(m, b+2192, b+1576, 84160, 1123568)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = i
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gc
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = i
	Fn1509(m, b+2240, b+1560, b+1544, b+1528, b+1512)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gi
	Fn2464(m, b+2192, b+1496, b+1480, b+1464)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto e
G:
	if I == 0 {
		goto e
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gb
	dI = Fn3680(m, b+1608)
	a = m.M
	if dI == 0 {
		goto e
	}
	goto j
g:
	Fn3694(m, 42, 86776)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4658498825491578880
	goto c
ax:
	Fn3694(m, 42, 85048)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn3694(m, 42, 85048)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn3694(m, 42, 85048)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn3694(m, 42, 85048)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn3694(m, 42, 85048)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn3694(m, 42, 85048)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn3694(m, 42, 85048)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn3694(m, 42, 85048)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn3694(m, 42, 85048)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn3694(m, 42, 85048)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn3694(m, 42, 85048)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn3694(m, 42, 85048)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn3694(m, 42, 85048)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn3694(m, 42, 85048)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn3694(m, 42, 85048)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn3694(m, 42, 85048)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn3694(m, 42, 85048)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn3694(m, 42, 85048)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn3694(m, 42, 85048)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	N = base.F64_convert_i32_u(base.B2i32(2 < uint32(B&-5)) & base.B2i32(B&-129 != 67))
	goto J
k:
	dX = *(*int32)(unsafe.Add(a, _consts[51]))
	if dX != 0 {
		P = float64(73712)
		goto aR
	}
	dY = Fn1819(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	P = base.F64_convert_i32_u(dY)
aR:
	d0 = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(d0)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = P
	Fn3723(m, d)
	a = m.M
	bR = 4681083344081911808
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bR
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bS
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gK
	Fn1777(m, b+2192, b+1304, b+1288, 1774603585)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bT
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gM
	Fn2475(m, b+2192, b+1272, b+1256)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	jv = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = jv
	if uint32(base.I32_wrap_i64(bV)) < 3 {
		goto aS
	}
	Fn3723(m, d)
	a = m.M
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(as)
	at = e + as
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	jw = *(*float64)(unsafe.Add(a, uint32(at)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bW
	d3 = 0
	au = Fn3674(m, d3, 6)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	av = au + d4
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(av))) = h + 155
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(au)
	if bW == 0 {
		goto aQ
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gQ
	Fn1559(m, b+2192, b+1240, 95312, b+1224, 1124216, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gS
	goto O
K:
	if an == 6 {
		goto aT
	}
	c7 = float64(0)
aU:
	O = c7
	goto L
aT:
	c7 = float64(1)
	goto aU
P:
	d9 = Fn3696(m, ax, 72)
	a = m.M
	l = d9
	goto Q
R:
	ef = Fn3696(m, aC, 72)
	a = m.M
	n = ef
	goto S
T:
	if aG == 6 {
		goto aV
	}
	c8 = float64(0)
aW:
	Q = c8
	goto U
aV:
	c8 = float64(1)
	goto aW
V:
	g0 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = g0
	g1 = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g1
	Fn3806(m, b+2192, b+1112, 95328, 1124360)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = y
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = y
	jx = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = jx
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto X
	}
	goto W
Y:
	if aH == 6 {
		goto aX
	}
	c9 = float64(0)
aY:
	R = c9
	goto Z
aX:
	c9 = float64(1)
	goto aY
aa:
	g9 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g9
	ha = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ha
	Fn3806(m, b+2192, b+1048, 95344, 1124504)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = z
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = z
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = jy
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto ac
	}
	goto ab
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	goto ae
ag:
	if E == 6 {
		goto aZ
	}
	da = float64(0)
a0:
	S = da
	goto ah
aZ:
	da = float64(1)
	goto a0
ai:
	hk = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hk
	hl = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hl
	Fn3806(m, b+2192, b+968, 86952, 1126232)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b8
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hm
	if base.I32_wrap_i64(b8) == 0 {
		goto a1
	}
	hn = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hn
	ho = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ho
	Fn3806(m, b+2192, b+952, 86952, 1126304)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b9
	o = b + 1952
	G = b + 936
	eB = m.G0
	f = eB - 48
	m.G0 = f
	aK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aK == 6 {
		goto a2
	}
	if aK != 33 {
		goto a3
	}
	eC = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	jA = *(*float64)(unsafe.Add(a, uint32(G)))
	H = aL + base.I32_trunc_sat_f64_u(jA)
	eD = *(*int32)(unsafe.Add(a, uint32(H)))
	if eD == eC {
		goto a4
	}
	eE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if eE != 0 {
		goto a5
	}
a4:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cb
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cb
d:
	cd = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ce
	*(*int64)(unsafe.Add(a, uint32(f))) = ce
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cd
	Fn1891(m, o, f)
	a = m.M
p:
	m.G0 = f + 48
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(cf+-1) {
		goto a6
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) == 1 {
		goto q
	}
	goto g
a1:
	eT = 0
	aP = Fn3674(m, eT, 6)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = aP + eU
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h + 158
	de = base.F64_convert_i32_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = de
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = de
	cm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cm
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(cm)
	eV = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if uint32(eV) < 3 {
		goto m
	}
	goto l
a2:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	jB = *(*float64)(unsafe.Add(a, uint32(G)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+base.I32_trunc_sat_f64_u(jB))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[52]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(eI)>>4) & 1)
	goto p
a3:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto p
a5:
	eF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(aL+eF)))
	if k == 0 {
		cc = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = cc
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = cc
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn3675(m, f+32, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
q:
	aM = b + 2192
	Fn1511(m, aM, 4)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hu
	Fn3806(m, aM, b+904, 376, 1126376)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ch
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cg
	Fn1786(m, b+2192, b+888, b+872)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = -2251799813685248
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cj
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cj
	Fn2513(m, b+2208, b+856, b+840, b+824, 0, b+1944)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hA
	Fn3806(m, b+2192, b+808, 87232, 1126448)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = K
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hB
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = jC
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto a7
	}
	Fn3723(m, d)
	a = m.M
a7:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hD
	Fn3806(m, b+2192, b+792, 87200, 1126520)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ck
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hE
	hF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hF
	jD = *(*float64)(unsafe.Add(a, uint32(c)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jD
	if base.I32_wrap_i64(ck) == 0 {
		goto aP
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hJ
	Fn1559(m, b+2192, b+776, 87216, b+760, 1126592, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hL
	eQ = 0
	aN = Fn3674(m, eQ, 6)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = aN + eR
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aO))) = h + 157
	dd = base.F64_convert_i32_u(aN)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = dd
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = dd
	cl = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cl
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(cl)
	eS = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if 2 < uint32(eS) {
		goto l
	}
	goto m
a6:
	if cf == 0 {
		goto g
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hq
	eJ = Fn3680(m, b+920)
	a = m.M
	if eJ == 0 {
		goto g
	}
	goto q
aE:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i7
	Fn1896(m, b+2192, b+248)
	a = m.M
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = i9
	goto c
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4680518744861048832
	goto c
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4673067354559610880
	goto c
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4647925921678884864
	goto c
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4680517645349421056
	goto c
az:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4641803840935428096
	goto c
aF:
	df = float64(0)
	goto aG
aI:
	if bE == 6 {
		goto a8
	}
	dg = float64(0)
a9:
	dh = dg
	goto aJ
a8:
	dg = float64(1)
	goto a9
o:
	cV = 4680514896570351616
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cV
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	Fn1978(m, b+2192, b+136, 1159059753)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	Fn3806(m, b+2192, b+120, 94128, 1128320)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jk
	jU = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = jU
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	Fn1509(m, b+2192, b+104, b+88, b+72, b+56)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c0
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	Fn2464(m, b+2192, b+40, b+24, b+8)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto f
aK:
	if L == 0 {
		goto f
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jj
	fP = Fn3680(m, b+152)
	a = m.M
	if fP == 0 {
		goto f
	}
	goto o
aL:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
	goto aM
}
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var C, b, D, E, F, G, H, j, k, l, I, n, J, K, L, N int32
	var O, o, p, P, e, Q, R, S, T, U, V int32
	var c, g, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, q, r, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, s, t, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var u int64
	var v, w, d, x, h, y, f, z, a2, a3, A, B, i, a4, a5, a6 float64
	C = m.G0
	b = C - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+464)) < 131073 {
		goto d
	}
	Fn1427(m, b+464)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	W = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	if 1 < uint64(g+-1) {
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(l6)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
b:
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l6))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn3806(m, b+448, b+128, 146088, 1332152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aA
h:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R != 7 {
		goto i
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(a4) == 0 {
		goto j
	}
i:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	Fn3806(m, b+304, b+112, 149136, 1332224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	T = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if T != 7 {
		goto k
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto l
	}
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn3806(m, b+304, b+96, 159592, 1332296)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = a6
m:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn82(m, b+304, l1, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a0
		a1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
		*(*int64)(unsafe.Add(a, uint32(l3))) = a1
		goto h
	}
a:
	return
e:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn3806(m, b+432, b+272, 148856, 1331720)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if ab == 1 {
		j = b + 432
		goto n
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	Fn1523(m, b+320, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = b + 320
n:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
p:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	if l&10256 != 0 {
		goto q
	}
	f = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = f
	z = float64(0)
	if base.F64_gt(f, z)|base.F64_lt(f, z) != 0 {
		goto s
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn3806(m, b+400, b+240, 159568, 1331792)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	n = base.B2i32(ag != 1) | base.F64_ne(a2, float64(0))
	if n == 1 {
		goto t
	}
	i = base.F64_convert_i32_u(n)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = i
s:
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	goto b
g:
	if g == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	F = Fn3680(m, b+288)
	a = m.M
	if F == 0 {
		goto b
	}
	goto e
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		k = 0
		goto u
	}
	x = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), x)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto v
	}
	y = h
w:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
u:
	l = k
	goto p
v:
	y = base.F64_add(h, x)
	goto w
q:
	f = float64(1)
	goto r
t:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	Fn3806(m, b+384, b+224, 147936, 1331864)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if K != 7 {
		goto x
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		i = float64(1)
		goto f
	}
x:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	Fn3806(m, b+368, b+208, 147936, 1331936)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	Fn3806(m, b+352, b+192, 146088, 1332008)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	Fn3806(m, b+336, b+176, 146088, 1332080)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	B = *(*float64)(unsafe.Add(a, uint32(b)+336))
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if r != 1 {
		goto y
	}
	e = base.B2i32(q != 1) | base.F64_ne(A, B)
c:
	i = base.F64_convert_i32_u(e)
	goto f
y:
	o = base.I32_wrap_i64(q)
	p = base.I32_wrap_i64(r)
	if p&-129 != 67 {
		goto z
	}
	if o&-129 == 67 {
		ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
		as = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
		P = Fn3787(m, b+160, b+144)
		a = m.M
		e = base.B2i32(P == 0)
		goto c
	}
z:
	if p != o {
		e = 1
		goto c
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(B))
	goto c
j:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2512
	return
l:
	aM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	goto m
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, dv, b, z, a2, d, c, e, n, o, aa, dw, dx, dy, a3, a4 int32
	var dz, dA, a5, ay, az, ae, a6, dB, dC, a7, dD, a8, dE, a9, ba, bb int32
	var r, t, aA, dF, x, dG, bc, bd, dH, be, dI, bf, bg, dJ, bh, A int32
	var an, dK, dL, bi, dM, dN, dO, dP, dQ, dR, dS, dT, bj, bk, dU, dV int32
	var bl, aB, aC, af, bm, dW, dX, bn, dY, bo, dZ, bp, bq, ab, I, ac int32
	var J, K, br, bs, bt, aD, ao, d0, d1, d2, d3, ag, d4, bu, ap, bv int32
	var d5, d6, d7, bw, bx, aE, aq, d8, d9, ea, eb, ah, ec, by, ar, bz int32
	var ed, ee, bA, bB, ef, eg, bC, aF, aG, ai, bD, eh, ei, bE, ej, bF int32
	var ek, bG, bH, B, L, N, O, P, bI, el, em, en, eo, ep, eq, er int32
	var es, et, eu, bJ, bK, aH, as, ev, ew, ex, ey, ad, bL, ez, at, eA int32
	var eB, eC, aI, aJ, aK, eD, eE, aL, eF, eG, bM, aM, aN, aj, bN, eH int32
	var eI, bO, eJ, bP, eK, bQ, bR, k, i, l, g, j, aO, eL, eM, eN int32
	var bS, bT, eO, bU, bV, ak, eP, bW, eQ, eR, eS, al, aP, eT, v, bX int32
	var eU, bY, aQ, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, bZ, b0, fi, fj, b1, aR int32
	var aS, am, b2, fk, fl, b3, fm, b4, fn, b5, b6, q, u, b7, fo, fp int32
	var fq, fr, fs, ft, fu, b8, fv, fw, fx, b9, fy, ca, fz, cb, fA, fB int32
	var fC, fD, R, S, T, U, V, fE, fF, C, D, E, F, G, fG, fH int32
	var aT, aU, aV, fI, cc, cd, aW, ce, cf, fJ, aX, fK, fL, fM, fN, fO int32
	var fP int32
	var p, w, aY, cg, fQ, ch, fR, W, fS, Q, ci, cj, ck, cl, cm, cn float64
	var fT, fU, h, fV, fW, co, fX, fY, fZ, f0, f1, cp, cq, cr, cs, f2 float64
	var f3, f4, s, f5, ct, cu, cv, cw, cx, cy, f6, X, H, f7, f8 float64
	var f, f9, ga, cz, cA, cB, gb, cC, gc, gd, ge, cD, cE, gf, gg, gh int64
	var gi, cF, cG, cH, cI, au, gj, gk, gl, gm, cJ, cK, gn, cL, gp, gq int64
	var gr, gs, gt, gu, gv, cM, gw, gx, cN, cO, gy, gz, cP, cQ, gA, gB int64
	var cR, cS, gC, aZ, gD, gE, cT, gF, gG, gH, gI, gJ, gK, gL, cU, cV int64
	var gM, gN, cW, cX, gO, gP, gQ, gR, gS, gT, gU, gV, av, gW, gX, gY int64
	var gZ, cY, cZ, g0, c0, c1, g1, g2, g3, g4, c2, g5, c3, c4, c5, g6 int64
	var g7, g8, c6, c7, g9, ha, hb, hc, c8, c9, hd, da, Y, db, dc, dd int64
	var de, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, df, dg, hq int64
	var hr, a0, hs, ht, hu, dh, hv, di, dj, hw, hx, hy, hz, hA, hB, dk int64
	var hC, dl, dm, hD, hE, hF, hG, hH, hI, y, hJ, hK, dn, do, dp, aw int64
	var hL, ax, dq, hM, hN, hO, hP, hQ, hR, hS, hT, dr, hU, a1, hV, hW int64
	var hX, ds, hY, hZ, h0, h1, dt, du, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ib, ic, id, ie, ig, ih int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dy, dA, dB, dT, dV, dW, ee, eg, eh, eo, eE, eG, eH, e3, e8, fh
	_, _, _, _ = fj, fk, fq, fE
	Z = 0
	dv = m.G0
	b = dv - 4320
	m.G0 = b
	z = b + 2184
	a2 = -1
	d = Z
	c = Z
	e = Z
	n = Z
	o = Z
	p = float64(0)
	aa = Z
I:
	switch a2 + -1 {
	case 0:
		bb = aa
		goto m
	case 1:
		ab = d
		I = c
		ac = e
		J = n
		K = o
		W = p
		br = aa
		goto n
	case 2:
		B = d
		L = c
		N = e
		O = n
		P = o
		Q = p
		bI = aa
		goto o
	case 3:
		k = d
		i = c
		l = e
		g = n
		j = o
		h = p
		aO = aa
		goto p
	case 4:
		q = n
		u = o
		s = p
		b7 = aa
		goto q
	default:
	}
	if 33030144 <= uint32(b+2208) {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dw-(b+2208)) < 131073 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	Fn1427(m, b+2208)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
r:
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
	dy = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[59]))
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, _consts[59])) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f
	dz = *(*int32)(unsafe.Add(a, _consts[60]))
	if a3 < dz {
		a8 = a4
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	dA = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[59]))
	ay = *(*int32)(unsafe.Add(a, _consts[60]))
	if a5 <= ay {
		a6 = ay
		goto J
	}
	az = ay
K:
	if az != 0 {
		goto L
	}
	ae = 8
M:
	if ae < a5 {
		az = ae
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = ae
	a6 = ae
J:
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[61]))
	a7 = Fn1423(m, dC, a6*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[61])) = a7
	if a7 != 0 {
		goto N
	}
	Fn2089(m)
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
O:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ih
	goto e
a:
	fI = int32(m.ExcTag)
	ie = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fI == 0 {
		goto P
	}
	m.ExcPending = 1
Q:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = H
	fG = Fn3774(m, 146384)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(fG)
	fH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fH == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = H
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ib
	aT = b + 96
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if aU < 6 {
		goto t
	}
	if aU&2147483519 == 67 {
		goto t
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(aU != 7)|base.B2i32(base.I32_trunc_sat_f64_u(f7) != 0) != 0 {
		aV = aT
		goto R
	}
t:
	aV = b + 80
R:
	ic = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = id
	goto e
c:
	fE = 0
	fF = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = fF + -1
	C = R
	D = S
	E = T
	F = U
	G = V
	H = X
	goto b
q:
	if b7 != 0 {
		goto S
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn1509(m, b+1416, b+64, b+48, b+32, b+16)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b))) = hK
	Fn3692(m, b)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto d
h:
	fh = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[59]))
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, _consts[59])) = b0
	fi = *(*int32)(unsafe.Add(a, _consts[60]))
	if bZ < fi {
		b4 = b0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	fj = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[59]))
	aR = *(*int32)(unsafe.Add(a, _consts[60]))
	if b1 <= aR {
		b2 = aR
		goto T
	}
	aS = aR
U:
	if aS != 0 {
		goto V
	}
	am = 8
W:
	if am < b1 {
		aS = am
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = am
	b2 = am
T:
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[61]))
	b3 = Fn1423(m, fl, b2*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[61])) = b3
	if b3 != 0 {
		goto X
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if aO != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cZ
	fV = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g0
	Fn3806(m, b+2064, b+720, 376, 1161296)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c0
	c1 = 4680579767756390400
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c0
	Fn1779(m, b+1664, b+704, b+688)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = g4
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	fW = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fW
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c2
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g5
	Fn3806(m, b+1632, b+672, 376, 1161368)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	bS = 0
	bT = Fn3674(m, bS, 6)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = bT + eO
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU))) = l + 252
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	co = base.F64_convert_i32_u(bT)
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = co
	bV = 2
	Fn1511(m, b+1968, bV)
	a = m.M
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ak = j + base.I32_trunc_sat_f64_u(fX)
	eP = 1538
	*(*uint16)(unsafe.Add(a, uint32(ak)+16)) = uint16(eP)
	*(*float64)(unsafe.Add(a, uint32(ak)+32)) = co
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	if bW != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	eQ = Fn3774(m, 146336)
	a = m.M
	c5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(eQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c5
	Fn2020(m, b+1600, b+656, 1063448, b+640)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
aa:
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c6
	c7 = 4680579767756390400
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c6
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hc
	Fn1778(m, b+1568, b+624, b+608, b+592)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = 4607182418800017408
	c8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c8
	fY = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = fY
	*(*int64)(unsafe.Add(a, uint32(k))) = c8
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	fZ = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fZ
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c9
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hd
	al = b + 1552
	aP = b + 576
	eT = m.G0
	v = eT - 48
	m.G0 = v
	bX = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if bX == 6 {
		goto ab
	}
	if bX != 33 {
		goto ac
	}
	eU = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	f0 = *(*float64)(unsafe.Add(a, uint32(aP)))
	aQ = bY + base.I32_trunc_sat_f64_u(f0)
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if eV == eU {
		goto ad
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if eW != 0 {
		goto ae
	}
ad:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = da
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = da
f:
	dc = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dd
	*(*int64)(unsafe.Add(a, uint32(v))) = dd
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dc
	Fn1891(m, al, v)
	a = m.M
v:
	m.G0 = v + 48
	de = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(de+-1) {
		goto af
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto i
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	Fn1511(m, b+1536, 4)
	a = m.M
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hl
	Fn3806(m, b+2000, b+544, 376, 1161440)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hp
	Fn1786(m, b+1520, b+528, b+512)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = -2251799813685248
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	df = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dg
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = df
	Fn2513(m, b+1496, b+496, b+480, b+464, 0, b+1512)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = e9 + -1
ah:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a0
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hs
	if 1 < uint64(a0+-1) {
		goto ai
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto w
	}
g:
	if aO == 0 {
		R = k
		S = i
		T = l
		U = g
		V = j
		X = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hI
	Fn3692(m, b+320)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto d
j:
	eE = 0
	aL = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 0
	cY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cY
	fU = *(*float64)(unsafe.Add(a, uint32(b)+1688))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = fU
	*(*int64)(unsafe.Add(a, uint32(B))) = cY
	*(*int32)(unsafe.Add(a, _consts[59])) = aL
	eF = *(*int32)(unsafe.Add(a, _consts[60]))
	if aL <= eF {
		bP = aL
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Q
	eG = 0
	bM = *(*int32)(unsafe.Add(a, _consts[59]))
	aM = *(*int32)(unsafe.Add(a, _consts[60]))
	if bM <= aM {
		bN = aM
		goto aj
	}
	aN = aM
ak:
	if aN != 0 {
		goto al
	}
	aj = 8
am:
	if aj < bM {
		aN = aj
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = aj
	bN = aj
aj:
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[61]))
	bO = Fn1423(m, eI, bN*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[61])) = bO
	if bO != 0 {
		goto an
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Q
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	Fn2475(m, b+1712, b+752, b+736)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gZ
	goto j
ao:
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = ep + -1
	gC = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gC
	aZ = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aZ
	if 1 < uint64(aZ+-1) {
		goto ap
	}
	ck = *(*float64)(unsafe.Add(a, _consts[63]))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) != 1 {
		C = d
		D = c
		E = e
		F = n
		G = o
		H = p
		goto b
	}
aq:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(cT+-1) {
		goto ar
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) != 1 {
		C = d
		D = c
		E = e
		F = n
		G = o
		H = p
		goto b
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gI
	Fn3806(m, b+2192, b+1216, 145392, 1161728)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if gJ&4294967167 != 67 {
		C = d
		D = c
		E = e
		F = n
		G = o
		H = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	eu = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[44]))))
	aH = bJ * 12
	as = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[45])))
	ev = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[46])))
	if uint32(ev) <= uint32(as) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[45]))) = as + bK
	ew = *(*int32)(unsafe.Add(a, _consts[47]))
	ex = 72
	*(*uint8)(unsafe.Add(a, uint32(ew+int32(uint32(as)>>4)))) = uint8(ex)
	ad = as
au:
	bL = 0
	ez = *(*int32)(unsafe.Add(a, _consts[1]))
	at = ez + ad
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ad + 16
	*(*int32)(unsafe.Add(a, uint32(at))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gL
	Fn3806(m, b+1288, b+1200, 145392, 1161800)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cV
	Fn3771(m, ad, 0, b+1184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gN
	Fn3806(m, b+1272, b+1168, 145392, 1161872)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cX
	Fn3771(m, ad, 1, b+1152)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(ad)
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eC == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gR
	aI = b + 1136
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if aJ < 6 {
		goto y
	}
	if aJ&2147483519 == 67 {
		goto y
	}
	fT = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(aJ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fT) != 0) != 0 {
		aK = aI
		goto aw
	}
y:
	aK = b + 1120
aw:
	gS = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gT
	goto e
o:
	if bI != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Q
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gv
	Fn1927(m, b+1760, b+848)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(cM+-1) {
		goto ay
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto z
	}
	goto k
A:
	ee = 0
	bA = *(*int32)(unsafe.Add(a, _consts[59]))
	bB = bA + 1
	*(*int32)(unsafe.Add(a, _consts[59])) = bB
	ef = *(*int32)(unsafe.Add(a, _consts[60]))
	if bA < ef {
		bF = bB
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	eg = 0
	bC = *(*int32)(unsafe.Add(a, _consts[59]))
	aF = *(*int32)(unsafe.Add(a, _consts[60]))
	if bC <= aF {
		bD = aF
		goto az
	}
	aG = aF
aA:
	if aG != 0 {
		goto aB
	}
	ai = 8
aC:
	if ai < bC {
		aG = ai
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = ai
	bD = ai
az:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[61]))
	bE = Fn1423(m, ei, bD*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[61])) = bE
	if bE != 0 {
		goto aD
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if br != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = W
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[44]))))
	aD = bs * 12
	ao = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[45])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[46])))
	if uint32(d0) <= uint32(ao) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[45]))) = ao + bt
	d1 = *(*int32)(unsafe.Add(a, _consts[47]))
	d2 = 72
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(ao)>>4)))) = uint8(d2)
	ag = ao
aG:
	d4 = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = bu + ag
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = d4
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 4
	bv = ag + 16
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	base.MemoryFill(m, bu+bv, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(I))) = 72
	*(*int32)(unsafe.Add(a, uint32(K+ag))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(ag)
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = K
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = au
	Fn1576(m, b+1792, b+944, b+928, b+912)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
aH:
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(I))) = 37
	*(*int32)(unsafe.Add(a, _consts[59])) = d7 + -1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = J
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gn
	fS = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fS
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[44]))))
	aE = bw * 12
	aq = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[45])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[46])))
	if uint32(d8) <= uint32(aq) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[45]))) = aq + bx
	d9 = *(*int32)(unsafe.Add(a, _consts[47]))
	ea = 72
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(aq)>>4)))) = uint8(ea)
	ah = aq
aJ:
	ec = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = by + ah
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ec
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 4
	bz = ah + 16
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(ar))) = d6
	base.MemoryFill(m, by+bz, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(K+ah))) = 0
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = W
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cL
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gt
	Fn1576(m, b+1776, b+896, b+880, b+864)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	R = ab
	S = I
	T = ac
	U = J
	V = K
	X = W
	goto c
m:
	if bb != 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	w = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = w
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	t = r + l1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	aY = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.I64_extend_i32_u(aA) & 255
	if 1 < uint32((aA+-1)&255) {
		goto aK
	}
	cg = float64(0)
	if base.F64_gt(aY, cg)|base.F64_lt(aY, cg) == 1 {
		goto C
	}
	goto h
s:
	dE = *(*int32)(unsafe.Add(a, _consts[61]))
	a9 = dE + a8*164 + -164
	ba = b + 1268
	if ba == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	bb = 0
	goto m
N:
	dD = *(*int32)(unsafe.Add(a, _consts[59]))
	a8 = dD
	goto s
L:
	ae = az << 1
	goto M
aL:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	x = *(*int32)(unsafe.Add(a, _consts[40]))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+2160))
	if dG == 6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	bc = 0
	bd = Fn3674(m, bc, 6)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, _consts[1]))
	be = bd + dH
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(be))) = x + 250
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2168)) = base.F64_convert_i32_u(bd)
aM:
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+2168))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = fQ
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cz
	cA = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cB
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cz
	Fn1777(m, b+2144, b+1088, b+1072, 132808088)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	bf = 0
	bg = Fn3674(m, bf, 6)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = bg + dJ
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh))) = x + 251
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	ch = base.F64_convert_i32_u(bg)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = ch
	A = b + 2136
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	Fn1511(m, b+2112, 2)
	a = m.M
	fR = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	an = r + base.I32_trunc_sat_f64_u(fR)
	dK = 6
	*(*uint8)(unsafe.Add(a, uint32(an)+16)) = uint8(dK)
	*(*float64)(unsafe.Add(a, uint32(an)+24)) = ch
	dL = 1
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(dL)
	bi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	if bi != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	dM = Fn3774(m, 146312)
	a = m.M
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cC
	Fn2020(m, b+1872, b+1056, 1063376, b+1040)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
aO:
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cD
	cE = 4680579767756390400
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cD
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gi
	Fn1778(m, b+1840, b+1024, b+1008, b+992)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	dP = Fn1837(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 7
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cF
	cG = 4673071752606121984
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(dP)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cG
	dR = Fn3786(m, b+976, 26712, 6)
	a = m.M
	if dR == 0 {
		goto A
	}
	cH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = cH
	cI = 4680189990884343808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cI
	dS = Fn3680(m, b+960)
	a = m.M
	if dS == 0 {
		goto A
	}
	dT = 0
	bj = *(*int32)(unsafe.Add(a, _consts[59]))
	bk = bj + 1
	*(*int32)(unsafe.Add(a, _consts[59])) = bk
	dU = *(*int32)(unsafe.Add(a, _consts[60]))
	if bj < dU {
		bo = bk
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	dV = 0
	bl = *(*int32)(unsafe.Add(a, _consts[59]))
	aB = *(*int32)(unsafe.Add(a, _consts[60]))
	if bl <= aB {
		bm = aB
		goto aP
	}
	aC = aB
aQ:
	if aC != 0 {
		goto aR
	}
	af = 8
aS:
	if af < bl {
		aC = af
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = af
	bm = af
aP:
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[61]))
	bn = Fn1423(m, dX, bm*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[61])) = bn
	if bn != 0 {
		goto aT
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if aA&255 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ga
	dF = Fn3680(m, b+1104)
	a = m.M
	if dF == 0 {
		goto h
	}
	goto C
aN:
	*(*uint16)(unsafe.Add(a, uint32(an)+6)) = uint16(bi)
	goto aO
D:
	dZ = *(*int32)(unsafe.Add(a, _consts[61]))
	bp = dZ + bo*164 + -164
	bq = b + 1268
	if bq == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	ab = z
	I = A
	ac = x
	J = t
	K = r
	W = w
	br = 0
	goto n
aT:
	dY = *(*int32)(unsafe.Add(a, _consts[59]))
	bo = dY
	goto D
aR:
	af = aC << 1
	goto aS
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	cJ = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cJ
	cK = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cK
	goto aH
aF:
	d3 = Fn3696(m, bt, 72)
	a = m.M
	ag = d3
	goto aG
aI:
	eb = Fn3696(m, bx, 72)
	a = m.M
	ah = eb
	goto aJ
B:
	ek = *(*int32)(unsafe.Add(a, _consts[61]))
	bG = ek + bF*164 + -164
	bH = b + 1268
	if bH == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	B = z
	L = A
	N = x
	O = t
	P = r
	Q = w
	bI = 0
	goto o
aD:
	ej = *(*int32)(unsafe.Add(a, _consts[59]))
	bF = ej
	goto B
aB:
	ai = aG << 1
	goto aC
aV:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cR = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cS
	goto j
z:
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cN
	cO = 4680510498523840512
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Q
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cN
	Fn1777(m, b+1744, b+816, b+800, 1865583036)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cQ
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gB
	Fn2475(m, b+2128, b+784, b+768)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto j
ay:
	if cM == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Q
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gx
	el = Fn3680(m, b+832)
	a = m.M
	if el == 0 {
		goto k
	}
	goto z
ap:
	if aZ == 0 {
		C = d
		D = c
		E = e
		F = n
		G = o
		H = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	gD = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gD
	eq = 0
	gE = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gE
	er = Fn3680(m, b+1248)
	a = m.M
	if er == eq {
		C = d
		D = c
		E = e
		F = n
		G = o
		H = p
		goto b
	}
	goto aq
ar:
	if cT == 0 {
		C = d
		D = c
		E = e
		F = n
		G = o
		H = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gG
	es = Fn3680(m, b+1232)
	a = m.M
	if es == 0 {
		C = d
		D = c
		E = e
		F = n
		G = o
		H = p
		goto b
	}
	goto as
at:
	ey = Fn3696(m, bK, 72)
	a = m.M
	ad = ey
	goto au
av:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gV
	goto e
x:
	eK = *(*int32)(unsafe.Add(a, _consts[61]))
	bQ = eK + bP*164 + -164
	bR = b + 1268
	if bR == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	k = B
	i = L
	l = N
	g = O
	j = P
	h = Q
	aO = 0
	goto p
an:
	eJ = *(*int32)(unsafe.Add(a, _consts[59]))
	bP = eJ
	goto x
al:
	aj = aN << 1
	goto am
aW:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = e4 + -1
	hg = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hg
	hh = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hh
	goto ah
Z:
	*(*uint16)(unsafe.Add(a, uint32(ak)+6)) = uint16(bW)
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 2
	eY = *(*int32)(unsafe.Add(a, _consts[1]))
	f1 = *(*float64)(unsafe.Add(a, uint32(aP)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+base.I32_trunc_sat_f64_u(f1))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[52]))))
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(int32(uint32(e0)>>4) & 1)
	goto v
ac:
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	goto v
ae:
	eX = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Y = *(*int64)(unsafe.Add(a, uint32(bY+eX)))
	if Y == 0 {
		db = 0
		*(*int64)(unsafe.Add(a, uint32(v)+40)) = db
		*(*int64)(unsafe.Add(a, uint32(v)+32)) = db
		goto f
	}
	if !(18444492273895866367 < uint64(Y)) {
		*(*int64)(unsafe.Add(a, uint32(v)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(v)+32)) = Y
		goto f
	}
	if Y&4398046511104 != 0 {
		Fn3675(m, v+32, Y)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	Fn3694(m, 42, 86776)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto d
af:
	if de == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	he = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hf
	e1 = Fn3680(m, b+560)
	a = m.M
	if e1 != 0 {
		goto ag
	}
	goto i
w:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if fb != 0 {
		goto aX
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(f2) == 0 {
		goto aY
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dh
	f3 = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dh
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hv
	Fn3806(m, b+1984, b+432, 376, 1161512)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = di
	dj = 4680579767756390400
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = di
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hz
	Fn1778(m, b+1480, b+416, b+400, b+384)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hB
	goto g
ai:
	if a0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hu
	fa = Fn3680(m, b+448)
	a = m.M
	if fa == 0 {
		goto g
	}
	goto w
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dk
	f4 = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dk
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hC
	Fn3806(m, b+1984, b+368, 376, 1161584)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dl
	dm = 4680579767756390400
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dl
	Fn1538(m, b+1448, b+352, b+336)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hG
	goto g
u:
	fn = *(*int32)(unsafe.Add(a, _consts[61]))
	b5 = fn + b4*164 + -164
	b6 = b + 1268
	if b6 == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	q = t
	u = r
	s = w
	b7 = 0
	goto q
X:
	fm = *(*int32)(unsafe.Add(a, _consts[59]))
	b4 = fm
	goto u
V:
	am = aS << 1
	goto W
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = fr + -1
	dn = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = s
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dp
	f5 = *(*float64)(unsafe.Add(a, uint32(q)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = do
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dp
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	Fn2475(m, b+1336, b+304, b+288)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ax
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dq
	if 1 < uint64(ax+-1) {
		goto a0
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto E
	}
l:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a1
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hV
	if 1 < uint64(a1+-1) {
		goto a1
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		goto F
	}
	R = d
	S = c
	T = e
	U = q
	V = u
	X = s
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hP
	Fn3806(m, b+2064, b+256, 146368, 1161656)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if b8 != 33 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hR
	Fn1896(m, b+1304, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hT
	fv = Fn3786(m, b+224, 26696, 8)
	a = m.M
	cw = base.F64_convert_i32_s(fv)
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = cw
	dr = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dr
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hU
	goto l
a0:
	if ax == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hN
	ft = Fn3680(m, b+272)
	a = m.M
	if ft == 0 {
		goto l
	}
	goto E
a2:
	if b8 == 6 {
		goto a4
	}
	cv = float64(0)
a5:
	cw = cv
	goto a3
a4:
	cv = float64(1)
	goto a5
F:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if ds == 0 {
		goto a6
	}
	if ds != 7 {
		goto G
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.I32_trunc_sat_f64_u(f6) != 0 {
		goto G
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	Fn3694(m, 42, 87936)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto d
a1:
	if a1 == 0 {
		R = d
		S = c
		T = e
		U = q
		V = u
		X = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hX
	fw = Fn3680(m, b+208)
	a = m.M
	if fw == 0 {
		R = d
		S = c
		T = e
		U = q
		V = u
		X = s
		goto c
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	b9 = 0
	fy = *(*int32)(unsafe.Add(a, _consts[40]))
	ca = Fn3674(m, b9, 6)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = ca + fz
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(cb))) = fy + 253
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(ca)
	fA = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if fA != 32 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h1
	Fn2065(m, b+1984, b+128, b+112)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	R = d
	S = c
	T = e
	U = q
	V = u
	X = s
	goto c
a7:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = du
	Fn3806(m, b+1920, b+192, 146368, 1672928)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = s
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h7
	Fn2464(m, b+1984, b+176, b+160, b+144)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	R = d
	S = c
	T = e
	U = q
	V = u
	X = s
	goto c
P:
	cc = int32(ie)
	m.G0 = b
	cd = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = b + 1268
	cf = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cf == 0 {
		goto H
	}
	if ce == 0 {
		goto H
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if fJ == ce {
		goto a8
	}
	aX = 0
a9:
	if aX != 0 {
		f8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
		fK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
		fL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
		fM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
		fN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		fO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		a2 = aX
		d = fN
		c = fO
		e = fM
		n = fL
		o = fK
		p = f8
		aa = cd
		goto I
	}
	Fn21(m, aW, cd)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	aX = cf
	goto a9
}
func Fn1297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cJ, b, cK, cL, j, d, cM, cN, cO, cP, cQ, cR, cS, cT, au, av int32
	var X, w, cU, cV, cW, cX, r, cY, aw, x, ax, s, ay, az, cZ, c0 int32
	var c1, c2, c3, c4, aA, c5, c6, c7, c8, c9, da, db, aB, aC, aD, Y int32
	var y, dc, dd, de, t, z, aE, df, aF, dg, A, B, dh, di, dj, dk int32
	var dl, aG, n, aH, Z, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var aI, l, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, aJ, aK, d3, d4, aL, d5, d6, aa, d7, aM, aN, d8, d9, ea int32
	var eb, ec, aO, aP, ab, C, ed, ee, ef, D, ac, eg, eh, ei, ej, ek int32
	var aQ, aR, ad, E, el, em, en, u, F, aS, eo, aT, ep, eq, aU, aV int32
	var ae, G, er, es, et, eu, p, aW, ev, H, ew, ex, ey, ez, aX, eA int32
	var aY, eB, aZ, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, a0, a1, af int32
	var I, eM, eN, eO, eP, q, a2, eQ, J, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, ag, ah, ai, e4, e5, e6, e7, e8, e9, fa int32
	var aj, ak, al int32
	var c, a3, fb, a4, a5, am, fc, fd, fe, ff, fg, a6, a7, fh, fi, a8 int64
	var fj, fk, fl, a9, ba, fm, fn, bb, K, fo, fp, fq, fr, fs, ft, fu int64
	var fv, bc, fw, fx, fy, fz, fA, bd, be, bf, bg, bh, fB, fC, fD, fE int64
	var fF, fG, fH, fI, fJ, bi, fK, fL, fM, fN, fO, bj, fP, fQ, fR, fS int64
	var fT, fU, fV, an, fW, ao, bk, bl, f, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, o, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, gm, bm, bn, gn, bo, gp, gq, gr, gs, gt, bp, bq, ap int64
	var gu, gv, gw, gx, gy, br, bs, gz, gA, gB, gC, bt, gD, bu, gE, gF int64
	var gG, gH, gI, gJ, bv, gK, bw, gL, gM, gN, gO, gP, gQ, bx, by, gR int64
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, bz, bA, g1, g2, bB, g3, g4 int64
	var g5, g6, g7, g8, g9, ha, bC, hb, hc, hd, he, hf, hg, hh, hi, hj int64
	var hk, hl, hm, hn, v, bD, ho, hp, hq, hr, bE, hs, ht, hu, hv, hw int64
	var bF, bG, bH, hx, hy, hz, hA, hB, bI, bJ, hC, hD, bK, hE, hF, bL int64
	var bM, aq, ar, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS int64
	var hT, hU, hV, bN, hW, hX, hY, hZ, h0, h1, h2, h3, h4, bO, bP, bQ int64
	var bR, h5, h6, bS, bT, as, at, h7, h8, h9, ia, ib, ic, id, ie, bU int64
	var ig, ih, ii, ij, ik, il, im, h, in, bV, io, L, ip, iq, ir, is int64
	var bW, it, iu, iv, iw, ix, N, bX, bY, bZ, iy, iz, iA, b0, iB, iC int64
	var iD, b1, iE, b2, O, iF, iG, iH, iI, iJ, iK, iL, iM, b3, b4, P int64
	var iN, iO, iP, iQ, iR, iS, b5, iT, iU, iV, iW, b6, b7, iX, iY, b8 int64
	var iZ, i0, i1, i2, i3, b9, Q, i4, ca, i5, i6, i7, i8, cb, i9, cc int64
	var R, ja, jb, jc, jd, je, jf, cd, ce, S, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, cf, T, js, jt, ju, cg, jv, jw, ch, U int64
	var jx, jy, jz, jA, jB, jC, jD, jE, ci, cj, V, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS int64
	var e, jT, ck, cl, jU, jV, jW, jX, jY, jZ, cm, cn, co, k, g, j0 float64
	var j1, j2, j3, cp, cq, j4, j5, j6, j7, j8, j9, ka, W, cr, kb, kc float64
	var cs, ct, i, kd, cu, cv, cw, cx, cy, cz, cA, cB, cC, ke, cD, cE float64
	var cF, cG, kf, kg, cH, cI, kh float64
	_ = dh
	cJ = m.G0
	b = cJ - 7184
	m.G0 = b
	if 33030144 <= uint32(b+3072) {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cK-(b+3072)) < 131073 {
		goto k
	}
	Fn1427(m, b+3072)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
k:
	c = 0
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
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	jT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = a3
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fb
	Fn3806(m, b+3008, b+2288, 156808, 1492712)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a4
	Fn3806(m, b+3040, b+2272, 204632, 1492784)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = am
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fc
	if 1 < uint64(am+-1) {
		goto K
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto l
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = e
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	jU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jU
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a8
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fl
	Fn3806(m, b+5120, b+2208, 207744, 1493000)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = a9
	Fn3806(m, b+5120, b+2192, 88696, 1493072)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = e
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	jV = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jV
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bb
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = K
	Fn2475(m, b+5120, b+2176, b+2160)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[44]))))
	X = au * 12
	w = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
	cU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[46])))
	if uint32(cU) <= uint32(w) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[45]))) = w + av
	cV = *(*int32)(unsafe.Add(a, _consts[47]))
	cW = 72
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(w)>>4)))) = uint8(cW)
	r = w
M:
	cY = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aw + r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	ax = r + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, aw+ax, int32(0), int32(32))
	s = j + r
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(r)
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fq
	az = Fn3786(m, b+2144, 207760, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_s(az)
	if az == ay {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = e
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fr
	jW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = jW
	if 33030144 <= uint32(b+5120) {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cZ-(b+5120)) < 131073 {
		goto n
	}
	Fn1427(m, b+5120)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
n:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ft
	Fn3806(m, b+7168, b+2128, 162056, 1493144)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fv
	Fn3806(m, b+2624, b+2112, 207776, 1493216)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	jX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bc
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fw
	Fn3806(m, b+2912, b+2096, 207744, 1493288)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fy
	Fn3806(m, b+2896, b+2080, 88696, 1493360)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fA
	aA = Fn3786(m, b+2064, 171160, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_s(aA)
	if aA == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if c5 == 0 {
		goto N
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = be
	bf = 4680822210070315008
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bg
	Fn1777(m, b+2832, b+2048, b+2032, -378767545)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = e
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	jY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bh
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fB
	Fn3806(m, b+2784, b+2016, 207744, 1493432)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fD
	Fn3806(m, b+2768, b+2000, 207792, 1493504)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fJ
	Fn2464(m, b+2864, b+1984, b+1968, b+1952)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
O:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = fV
m:
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	cm = base.F64_convert_i32_u(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = cm
	cn = *(*float64)(unsafe.Add(a, uint32(d)+40))
	an = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if an != 7 {
		goto P
	}
	if base.I32_trunc_sat_f64_u(cn) == 0 {
		goto e
	}
P:
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = an
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fW
	Fn3806(m, b+5120, b+1856, 207808, 1493720)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ao
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bk
	A = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	B = base.I32_wrap_i64(ao)
	dh = base.B2i32(B != 72)
	co = float64(0)
	k = co
	g = co
	f = bl
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = k
	if B != 72 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	di = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(j0))))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(di)
S:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if f1 != 1 {
		goto o
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if f2 != 1 {
		goto o
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.F64_lt(j1, j2) != 0 {
		goto p
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = e
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if aT == 0 {
		goto T
	}
	in = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = in
	kd = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = kd
	if aF == 0 {
		goto U
	}
	if base.F64_lt(cm, base.F64_convert_i32_u(aT)) != 0 {
		goto V
	}
	cu = float64(207904)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cu
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bV
	io = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = io
X:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = L
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = L
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = is
	Fn2464(m, b+5120, b+816, b+800, b+784)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = 2
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[44]))))
	ae = aU * 12
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	er = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	if uint32(er) <= uint32(G) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45]))) = G + aV
	es = *(*int32)(unsafe.Add(a, _consts[47]))
	et = 72
	*(*uint8)(unsafe.Add(a, uint32(es+int32(uint32(G)>>4)))) = uint8(et)
	p = G
Z:
	aW = 0
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ev + p
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	cv = float64(73768)
	ew = *(*int32)(unsafe.Add(a, _consts[75]))
	if ew != 0 {
		cw = cv
		goto aa
	}
	ex = Fn1831(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cw = base.F64_convert_i32_u(ex)
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = cw
	bW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bW
	it = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iv
	Fn2179(m, b+2432, b+768, b+752)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ix
	aX = 0
	Fn3771(m, p, aX, b+736)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, _consts[40]))
	aY = Fn3674(m, aX, 6)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = aY + eB
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eA + 1000
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(aY)
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = N
	bX = 4679805711570436096
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = N
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bY
	bZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iy
	Fn1862(m, b+2400, b+720, b+704, b+688)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iA
	Fn3771(m, p, 1, b+672)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(p)
	eD = *(*int32)(unsafe.Add(a, _consts[75]))
	if eD != 0 {
		cx = cv
		goto ab
	}
	eE = Fn1831(m)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cx = base.F64_convert_i32_u(eE)
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = cx
	b0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b0
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iD
	Fn1993(m, b+5120, b+656, b+640)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = b1
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iE
	if base.I32_wrap_i64(b1) != 32 {
		goto ac
	}
	b2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = e
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	cy = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = O
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iI
	Fn1899(m, b+5120, b+544, b+528, b+512)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iK
ad:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if 1 < uint64(b5+-1) {
		goto ae
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto q
	}
r:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jw
af:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if e6 != 32 {
		goto ag
	}
	ch = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	cH = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = U
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jA
	Fn1899(m, b+5120, b+320, b+304, b+288)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jC
ah:
	fa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fa == 0 {
		goto ai
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jO
	aj = b + 272
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if ak < 6 {
		goto s
	}
	if ak&2147483519 == 67 {
		goto s
	}
	kh = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.B2i32(ak != 7)|base.B2i32(base.I32_trunc_sat_f64_u(kh) != 0) != 0 {
		al = aj
		goto aj
	}
s:
	al = b + 256
aj:
	jP = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jQ
c:
	m.G0 = b + 7184
	return
a:
	return
l:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fg
	Fn3806(m, b+5120, b+2240, 204632, 1492856)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a6
	Fn3806(m, b+2976, b+2224, 112168, 1492928)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fi
	goto d
K:
	if am == 0 {
		goto d
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fe
	cO = Fn3680(m, b+2256)
	a = m.M
	if cO == 0 {
		goto d
	}
	goto l
L:
	cX = Fn3696(m, av, 72)
	a = m.M
	r = cX
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	jZ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bi
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fK
	Fn3806(m, b+2816, b+1936, 207744, 1493576)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fM
	Fn3806(m, b+2800, b+1920, 207792, 1493648)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	aC = 72
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[44]))))
	Y = aB * 12
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[45])))
	dc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46])))
	if uint32(dc) <= uint32(y) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[45]))) = y + aD
	dd = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(y)>>4)))) = uint8(aC)
	t = y
al:
	z = j + t
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t + 16
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fO
	Fn3768(m, t, aE, b+1904)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(t)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bj
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fR
	Fn1774(m, b+5120, b+1888, b+1872)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fT
	goto O
ak:
	de = Fn3696(m, aD, aC)
	a = m.M
	t = de
	goto al
R:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fY
	Fn2465(m, b+5120, b+1840)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f0
	goto S
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = k
	if B != 72 {
		goto am
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto t
	}
	n = base.I32_trunc_sat_f64_u(k)
an:
	if 2147483646 < uint32(n) {
		goto u
	}
	if base.F64_ne(k, base.F64_convert_i32_u(n)) != 0 {
		goto u
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	aH = base.I32_trunc_sat_f64_u(j3)
	Z = j + aH
	dm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(dm) <= uint32(n) {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(dn) <= uint32(n) {
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	o = *(*int64)(unsafe.Add(a, uint32(j+do+n<<3)))
	if o == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(o) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = o
g:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bn
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gn
	if base.I32_wrap_i64(bn) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(aH)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bo
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gp
	Fn2157(m, b+5120, b+1696, n)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gr
ap:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gt
h:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bp
	Fn3806(m, b+5120, b+1680, 207832, 1493792)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ap
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gu
	if 1 < uint64(ap+-1) {
		goto aq
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto i
	}
	i = g
	h = f
b:
	k = base.F64_add(k, float64(1))
	g = i
	f = h
	goto Q
o:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f6
	dk = Fn3800(m, b+1824, b+1808)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk != -1 {
		goto e
	}
	goto p
f:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = bm
	goto g
am:
	if B&-129 != 67 {
		goto ar
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ge
	Fn1679(m, b+5120, b+1760, b+1744)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gg
	goto h
t:
	if base.F64_gt(k, float64(0)) != 0 {
		goto as
	}
	aG = 0
at:
	n = aG
	goto an
as:
	aG = -1
	goto at
u:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ga
	Fn2471(m, b+2928, b+1728, b+1712)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto h
ao:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto g
ar:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gk
	Fn2471(m, b+5120, b+1792, b+1776)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gm
	goto h
i:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gy
	Fn3806(m, b+5120, b+1648, 197968, 1493864)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = br
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gA
	Fn2475(m, b+2704, b+1632, b+1616)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gC
	Fn3806(m, b+5120, b+1600, 107544, 1493936)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bt
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 0
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = bu
	if bt != bu {
		goto au
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.F64_gt(j4, float64(0)) != 0 {
		goto v
	}
	i = g
	h = f
	goto b
aq:
	if ap == 0 {
		goto i
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gw
	du = Fn3680(m, b+1664)
	a = m.M
	if du != 0 {
		i = g
		h = f
		goto b
	}
	goto i
v:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gJ
	Fn3806(m, b+5120, b+1552, 107568, 1494008)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bv
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 0
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = bw
	if bv != bw {
		goto av
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if base.F64_gt(j5, float64(0)) != 0 {
		goto w
	}
	i = g
	h = f
	goto b
au:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gH
	dy = Fn3800(m, b+1584, b+1568)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != -1 {
		i = g
		h = f
		goto b
	}
	goto v
w:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gQ
	Fn3806(m, b+5120, b+1504, 107584, 1494080)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bx
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gS
	Fn3806(m, b+2880, b+1488, 198048, 1494152)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if gT != 1 {
		goto x
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if gU != 1 {
		goto x
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.F64_lt(j6, j7) != 0 {
		goto y
	}
	i = g
	h = f
	goto b
av:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gO
	dB = Fn3800(m, b+1536, b+1520)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != -1 {
		i = g
		h = f
		goto b
	}
	goto w
y:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = g0
	Fn3806(m, b+5120, b+1440, 107560, 1494224)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bz
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = g2
	Fn3806(m, b+5120, b+1424, 206536, 1494296)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bB
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if g4 != 1 {
		goto z
	}
	if bB != 1 {
		goto z
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.F64_lt(j8, j9) != 0 {
		goto A
	}
	i = g
	h = f
	goto b
x:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gY
	dF = Fn3800(m, b+1472, b+1456)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != -1 {
		i = g
		h = f
		goto b
	}
	goto y
A:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ha
	Fn1298(m, b+2912, b+1376)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if f&4294967167 != 67 {
		goto aw
	}
	if bC&4294967167 != 67 {
		goto j
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = he
	Fn3780(m, b+5120, b+1328, b+1312)
	a = m.M
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hg
B:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hn
	v = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = v
	bD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bD
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(aI)
	W = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if v&-129 != 67 {
		goto C
	}
	l = base.I32_trunc_sat_f64_u(W)
	dN = *(*int32)(unsafe.Add(a, _consts[10]))
	if dN != l {
		goto ax
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dO
ax:
	dP = *(*int32)(unsafe.Add(a, _consts[12]))
	if dP != l {
		goto ay
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dQ
ay:
	dR = *(*int32)(unsafe.Add(a, _consts[14]))
	if dR != l {
		goto az
	}
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dS
az:
	dT = *(*int32)(unsafe.Add(a, _consts[16]))
	if dT != l {
		goto aA
	}
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = dU
aA:
	dV = *(*int32)(unsafe.Add(a, _consts[18]))
	if dV != l {
		goto aB
	}
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = dW
aB:
	dX = *(*int32)(unsafe.Add(a, _consts[20]))
	if dX != l {
		goto aC
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dY
aC:
	dZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if dZ != l {
		goto aD
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = d0
aD:
	d1 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d1 != l {
		goto C
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = d2
C:
	aJ = j + aI
	cr = *(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[76])))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[77]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.I64_extend_i32_u(aK) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = v
	if v != 1 {
		goto D
	}
	if aK&255 != 1 {
		goto D
	}
	if base.F64_gt(W, cr) != 0 {
		goto E
	}
aE:
	bI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bI
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(aM)
	aN = j + aM
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[78]))))
	kc = *(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bJ
	if bJ != 6 {
		goto aF
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hD
	Fn1927(m, b+2528, b+1200)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if 1 < uint64(bK+-1) {
		goto aG
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto F
	}
G:
	aO = 72
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[44]))))
	ab = A * 12
	C = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[45])))
	ed = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[46])))
	if uint32(ed) <= uint32(C) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[45]))) = C + aP
	ee = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*uint8)(unsafe.Add(a, uint32(ee+int32(uint32(C)>>4)))) = uint8(aO)
	D = C
aI:
	ac = j + D
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(D)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bN
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h0
	Fn1776(m, b+5120, b+1104, b+1088, b+1072)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = h2
aJ:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = h4
aK:
	bO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bO
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bP
	bQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bQ
	bR = 4679805711570436096
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bQ
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h6
	Fn1862(m, b+2720, b+1056, b+1040, b+1024)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ei == 0 {
		goto aL
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bS
	Fn3806(m, b+5120, b+1008, 88560, 1494800)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = as
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ia
	Fn2464(m, b+5120, b+992, b+976, b+960)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ic
aM:
	il = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = im
	i = W
	h = v
	goto b
z:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g8
	dJ = Fn3800(m, b+1408, b+1392)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != -1 {
		i = g
		h = f
		goto b
	}
	goto A
j:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hk
	Fn1593(m, b+5120, b+1360, b+1344)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hm
	goto B
aw:
	if f != 1 {
		goto j
	}
	if bC != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_add(g, ka)
	goto B
E:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bE
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hs
	aL = base.I32_wrap_i64(bE)
	if aL == 72 {
		goto aN
	}
	if aL == 0 {
		goto aO
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hw
	Fn1559(m, b+2848, b+848, 352, b+832, 1494512, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	aa = b + 2848
aP:
	hA = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hB
	goto e
D:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hr
	d3 = Fn3800(m, b+1296, b+1280)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 1 {
		goto aE
	}
	goto E
aO:
	Fn3694(m, 42, 85048)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kb))
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bF
	bG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bG
	bH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bF
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bH
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hz
	Fn1677(m, b+5120, b+896, b+880, b+864)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aa = b + 2960
	goto aP
aF:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hN
	Fn3806(m, b+2688, b+1264, 86128, 1694024)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hT
	Fn2464(m, b+5120, b+1248, b+1232, b+1216)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hV
	goto aK
F:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bL
	Fn3806(m, b+5120, b+1168, 86128, 1494728)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aq
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hJ
	Fn2464(m, b+5120, b+1152, b+1136, b+1120)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hL
	goto aJ
aG:
	if bK == 0 {
		goto G
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hF
	d8 = Fn3680(m, b+1184)
	a = m.M
	if d8 == 0 {
		goto G
	}
	goto F
aH:
	ef = Fn3696(m, aP, aO)
	a = m.M
	D = ef
	goto aI
aL:
	aQ = 72
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[44]))))
	ad = A * 12
	E = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[45])))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[46])))
	if uint32(el) <= uint32(E) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[45]))) = E + aR
	em = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*uint8)(unsafe.Add(a, uint32(em+int32(uint32(E)>>4)))) = uint8(aQ)
	u = E
aR:
	F = j + u
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = u + 16
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	id = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ie
	Fn3768(m, u, aS, b+944)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(u)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bU
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ii
	Fn1774(m, b+5120, b+928, b+912)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ik
	goto aM
aQ:
	en = Fn3696(m, aR, aQ)
	a = m.M
	u = en
	goto aR
T:
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	ke = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ke
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i4
	Fn2475(m, b+5120, b+240, b+224)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if 1 < uint64(ca+-1) {
		goto aS
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = e
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	kg = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = kg
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	js = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = js
	Fn2475(m, b+5120, b+16, b)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e5 == 0 {
		goto aT
	}
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ju
	goto c
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4686384364517326848
	goto X
V:
	cu = float64(207872)
	goto W
Y:
	eu = Fn3696(m, aV, 72)
	a = m.M
	p = eu
	goto Z
ac:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iM
	Fn3806(m, b+5120, b+624, 47120, 1694168)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = b4
	cz = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cz
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cz
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b3
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = P
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iQ
	Fn2469(m, b+5120, b+608, b+592, b+576, b+560)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iS
	goto ad
q:
	eL = 2
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[44]))))
	af = a0 * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[45])))
	eM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
	if uint32(eM) <= uint32(I) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[45]))) = I + a1
	eN = *(*int32)(unsafe.Add(a, _consts[47]))
	eO = 72
	*(*uint8)(unsafe.Add(a, uint32(eN+int32(uint32(I)>>4)))) = uint8(eO)
	q = I
aV:
	a2 = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	J = eQ + q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iW
	Fn3806(m, b+5120, b+480, 177168, 1494944)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b6
	eS = 0
	Fn3771(m, q, eS, b+464)
	a = m.M
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iY
	Fn3771(m, q, 1, b+448)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(q)
	eT = *(*int32)(unsafe.Add(a, _consts[75]))
	if eT != 0 {
		cC = float64(73768)
		goto aW
	}
	eU = Fn1831(m)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cC = base.F64_convert_i32_u(eU)
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cC
	b8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b8
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i1
	Fn2063(m, b+5120, b+432, b+416)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = i3
	goto af
ae:
	if b5 == 0 {
		goto r
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iU
	eK = Fn3680(m, b+496)
	a = m.M
	if eK == 0 {
		goto r
	}
	goto q
aU:
	eP = Fn3696(m, a1, 72)
	a = m.M
	q = eP
	goto aV
H:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i8
	Fn3806(m, b+5120, b+192, 177168, 1495016)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cb
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = i9
	if base.I32_wrap_i64(cb) != 32 {
		goto aX
	}
	cc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = e
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	cF = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cF
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = R
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jd
	Fn1899(m, b+3024, b+96, b+80, b+64)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
aY:
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e3 == 0 {
		goto aZ
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jn
	ag = b + 48
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ah < 6 {
		goto J
	}
	if ah&2147483519 == 67 {
		goto J
	}
	kf = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.B2i32(ah != 7)|base.B2i32(base.I32_trunc_sat_f64_u(kf) != 0) != 0 {
		ai = ag
		goto a0
	}
J:
	ai = b + 32
a0:
	jo = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jp
	goto c
aS:
	if ca == 0 {
		goto I
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i6
	eY = Fn3680(m, b+208)
	a = m.M
	if eY == 0 {
		goto I
	}
	goto H
aX:
	je = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jf
	Fn3806(m, b+5120, b+176, 47120, 1694312)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ce
	cG = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cG
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jj
	Fn2469(m, b+3024, b+160, b+144, b+128, b+112)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto aY
aZ:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jr
	goto c
aT:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	goto c
ag:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jE
	Fn3806(m, b+5120, b+400, 47120, 1694240)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cj
	cI = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cI
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cI
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ci
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jI
	Fn2469(m, b+5120, b+384, b+368, b+352, b+336)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jK
	goto ah
ai:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jS
	goto c
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, ae, b, s, i, k, af, ag, B, ah, l, ai, aj, C, n, ak int32
	var al, c, D, t, am, an, ao, E, ap, o, u, aq, d, F, ar, G int32
	var v, as, at, au, av, aw, ax, ay, az, aA, aB, aC, w, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL int32
	var j, aM, aN, H, e, I, aO, aP, f, aQ, p, x, aR, aS, J, g int64
	var K, L, aT, aU, aV, aW, aX, N, h, O, P, Q, R, S, aY, aZ int64
	var y, T, U, V, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, W, X, Y, bn, bo int64
	var z, Z, bp, q, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF int64
	var bG, bH, r, A, bI, bJ, bK, bL, bM, aa, ab, ac float64
	ad = 0
	j = 0
	ae = m.G0
	b = ae - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aN
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = s + base.I32_trunc_sat_f64_u(bG)
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == ad {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if af != 0 {
		goto n
	}
m:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	l = k
c:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	if uint32(l) < 2 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(ai) < 2 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(s+aj)+8))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto o
	}
	A = base.F64_reinterpret_i64(f)
	x = 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = A
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	n = b + 592
	ak = 0
	al = m.G0
	c = al - 48
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*float64)(unsafe.Add(a, uint32(b+432)))
	t = D + base.I32_trunc_sat_f64_u(bI)
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == ak {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if an != 0 {
		goto q
	}
p:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = J
d:
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	aT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	E = base.I32_wrap_i64(L)
	if E == 33 {
		goto r
	}
	if E != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 4607182418800017408
i:
	m.G0 = c + 48
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bJ, float64(0)) != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap == 0 {
		goto u
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	o = b + 592
	u = b + 416
	aq = m.G0
	d = aq - 48
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if F == 6 {
		goto v
	}
	if F != 33 {
		goto w
	}
	ar = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = *(*float64)(unsafe.Add(a, uint32(u)))
	v = G + base.I32_trunc_sat_f64_u(bK)
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if as == ar {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if at != 0 {
		goto y
	}
x:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = N
e:
	P = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	Fn1891(m, o, d)
	a = m.M
j:
	m.G0 = d + 48
	bM = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto z
	}
	R = 4673001383861944320
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	Fn1887(m, b+592, b+400, b+384)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+592))
	y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	T = y & 4294967295
	if T != 0 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		goto k
	}
	Fn1511(m, b+528, 4)
	a = m.M
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	V = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn1777(m, b+512, b+288, b+272, 132808088)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	Fn1786(m, b+592, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	Fn3639(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	m.G0 = b + 608
	return
n:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(s+ag)))
	if e == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
		l = k
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
		l = k
		goto c
	}
	if e&4398046511104 != 0 {
		B = b + 592
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		ah = *(*int32)(unsafe.Add(a, uint32(i)))
		l = ah
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = k
	goto c
A:
	Fn3694(m, 42, 26472)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3694(m, 42, 26544)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3694(m, 42, 26472)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn3694(m, 42, 26384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3694(m, 42, 26344)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3694(m, 42, 26296)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if f&4398046511104 == 0 {
		goto C
	}
	C = b + 592
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+592))
	r = bH
	p = aQ
D:
	if p == 0 {
		goto b
	}
	if p != 7 {
		A = r
		x = p
		goto h
	}
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto b
	}
	A = r
	x = p
	goto h
C:
	r = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto D
q:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(D+ao)))
	if g == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = K
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn3675(m, c+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
r:
	aU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aV
	Fn1895(m, n, c)
	a = m.M
	goto i
u:
	X = 4673038767257288704
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Fn1887(m, b+592, b+160, b+144)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+592))
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	Z = z & 4294967295
	if Z != 0 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto l
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn3639(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = *(*float64)(unsafe.Add(a, uint32(u)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+base.I32_trunc_sat_f64_u(bL))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[52]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(ax)>>4) & 1)
	goto j
w:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto j
y:
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(G+au)))
	if h == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = O
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = O
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto e
	}
	if h&4398046511104 != 0 {
		Fn3675(m, d+32, h)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
a:
	return
k:
	if T != 6 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aa
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	Fn3633(m, b+528, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+536))
	w = base.I32_wrap_i64(W)
	if w&-129 == 67 {
		goto g
	}
	if w < 6 {
		goto g
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ab) == 0) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*float64)(unsafe.Add(a, uint32(l0))) = ab
	goto f
l:
	if Z != 6 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ac
	bv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	Fn3633(m, b+528, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto f
}
func Fn1798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, a7, ct, cu, gZ, g0, g1, R, g2, g3, g4, g5, cv, cw, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, a8, he, a9, cx, cy, hf, hg, hh, S, hi int64
	var hj, hk, hl, cz, hm, hn, ho, cA, hp, hq, hr, hs, ht, hu, hv, hw int64
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, cB, cC, hG, hH, hI, hJ, hK int64
	var hL, cD, hM, hN, ba, bb, cE, cF, hO, hP, hQ, T, hR, hS, hT, hU int64
	var hV, hW, bc, hX, cG, cH, cI, hY, hZ, cJ, h0, h1, cK, cL, h2, h3 int64
	var ar, bd, t, cM, h4, h5, cN, cO, cP, cQ, h6, h7, h8, h9, ia, h int64
	var ib, ic, cR, id, ie, ig, ih, cS, cT, ii, ij, cU, ik, il, im, cV int64
	var cW, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, cX, iA int64
	var iB, cY, cZ, iC, iD, iE, iF, c0, c1, c2, c3, c4, be, iG, iH, iI int64
	var iJ, j, c5, iK, iL, iM, iN, c6, c7, iO, iP, c8, iQ, iR, c9, iS int64
	var iT, iU, iV, iW, da, iX, iY, iZ, db, i0, i1, i2, i3, i4, i5, i6 int64
	var bf, i7, i8, i9, ja, jb, dc, dd, jc, jd, as, je, jf, jg, jh, ji int64
	var jj, jk, jl, jm, jn, de, jo, jp, jq, jr, js, jt, ju, jv, jw, bg int64
	var U, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, df, dg int64
	var u, dh, jK, jL, jM, jN, di, dj, jO, jP, dk, jQ, jR, dl, jS, jT int64
	var jU, jV, jW, dm, jX, jY, bh, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, ka, bi, kb, bj, kc, kd, ke, kf, dn, kg, kh, ki, kj, kk int64
	var kl, km, kn, ko, kp, do, kq, kr, dp, ks, kt, ku, kv, kw, kx, ky int64
	var kz, kA, kB, kC, kD, bk, kE, kF, kG, kH int64
	var kI, b, v, kJ, dq, kK, kL, kM, dr, kN, kO, ds, kP, dt, at, kQ int32
	var kR, kS, du, kT, kU, kV, dv, dw, dx, kW, au, kX, dy, kY, bl, dz int32
	var dA, bm, kZ, k0, k1, k2, k3, bn, dB, k4, dC, dD, dE, dF, k5, V int32
	var D, bo, bp, dG, E, av, dH, dI, dJ, dK, bq, W, dL, br, dM, dN int32
	var dO, dP, aw, bs, X, dQ, dR, dS, bt, bu, dT, dU, dV, dW, dX, bv int32
	var ax, dY, dZ, k6, d0, ay, bw, k7, d1, B, d2, d3, Y, az, k8, k9 int32
	var i, r, w, p, la, n, F, aA, lb, bx, Z, d4, d5, d6, d7, aB int32
	var d8, lc, ld, d9, ea, aa, by, le, eb, lf, ec, ed, lg, ee, aC, lh int32
	var bz, bA, aD, ef, eg, li, aE, bB, aF, lj, eh, ab, ei, ej, lk, ek int32
	var el, ll, em, bC, lm, ln, en, bD, eo, ep, ac, eq, lo, lp, bE, bF int32
	var bG, lq, er, lr, G, ls, es, et, eu, lt, lu, aG, ev, lv, lw, ew int32
	var ex, ey, ez, eA, eB, aH, lx, bH, bI, ly, eC, eD, lz, eE, eF, lA int32
	var eG, eH, eI, lB, o, lC, x, aI, lD, lE, bJ, lF, lG, lH, lI, bK int32
	var lJ, lK, lL, lM, eJ, k, eK, eL, eM, eN, eO, lN, eP, eQ, lO, eR int32
	var lP, aJ, lQ, eS, lR, bL, eT, eU, lS, lT, eV, lU, eW, eX, lV, lW int32
	var lX, eY, eZ, lY, bM, lZ, l4, l5, bN, l6, l7, e0, l8, l9, c, y int32
	var s, g, H, aK, ma, bO, ad, e1, e2, e3, e4, aL, e5, mb, mc, e6 int32
	var e7, ae, bP, md, e8, me, e9, fa, mf, fb, aM, mg, bQ, bR, aN, fc int32
	var fd, mh, aO, bS, aP, mi, fe, af, ff, fg, mj, fh, fi, mk, fj, bT int32
	var ml, mm, fk, bU, fl, fm, ag, fn, mn, mo, bV, bW, bX, mp, fo, mq int32
	var I, mr, fp, ms, mt, mu, aQ, bY, mv, mw, fq, fr, fs, ft, fu, aR int32
	var mx, bZ, b0, my, fv, fw, mz, aS, fx, mA, fy, fz, mB, fA, fB, b1 int32
	var fC, mC, mD, mE, mF, fD, mG, fE, mH, mI, mJ, mK, fF, mL, mM, fG int32
	var fH, mN, aT, mO, fI, b2, fJ, mP, ah, fK, fL, fM, mQ, mR, fN, fO int32
	var mS, fP, mT, mU, J, fQ, fR, e, b3, K, aU, mV, b4, ai, fS, aV int32
	var fT, mW, mX, fU, fV, aj, b5, mY, fW, mZ, fX, fY, m0, fZ, aW, m1 int32
	var b6, b7, aX, f0, f1, m2, aY, b8, aZ, m3, f2, ak, f3, f4, m4, f5 int32
	var f6, m5, f7, b9, m6, m7, f8, ca, f9, ga, al, gb, m8, m9, cb, cc int32
	var cd, na, gc, nb, L, nc, gd, nd, ne, nf, a0, ce, ng, nh, ge, gf int32
	var gg, gh, gi, a1, ni, cf, cg, nj, gj, gk, nk, a2, gl, nl, gm, gn int32
	var nm, gp, gq, ch, gr, nn, no, np, gs, nq, gt, nr, ns, gu, gv, ci int32
	var am, nt, gw, cj, gx, nu, gy, gz, gA, nv, nw, gB, gC, nx, gD, ny int32
	var nz, nA, nB, nC, nD, nE, nF, an, ck, q, gE, gF, nG, gG, gH, gI int32
	var nH, nI, gJ, nJ, gK, gL, nK, nL, nM, gM, gN, nN, cl, nO, nP, nQ int32
	var cm, nR, nS, gO, nT, nU int32
	var cn, nV, a3, co, nW, a4, N, nX, nY, l, cp, cq, nZ, a5, gP, n0 float64
	var n1, cr, gQ, z, n2, f, n3, ao, O, n4, n5, n6, n7, A, n8, gR float64
	var d, n9, ap, P, oa, ob, oc, gS, od, oe, of, gT, og, gU, cs, oh float64
	var aq, Q, oi, gV, oj, ok, gW, gX, ol, a6, om, gY float64
	_ = lC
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
		goto aw
	}
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(a7) != 7 {
		a3 = cn
		R = a7
		goto y
	}
	if base.I32_trunc_sat_f64_u(cn) == 0 {
		a3 = cn
		R = a7
		goto y
	}
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ct
	cu = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cu
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	Fn1765(m, b+1680, b+96, b+80)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	nV = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a3 = nV
	R = g1
y:
	dq = base.I32_wrap_i64(R)
	if dq != 5 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a3
z:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cw
	g6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hb
	Fn1770(m, b+1696, b+48, b+32, b+16, b)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hd
b:
	m.G0 = b + 1712
	return
aw:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a8
	he = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = he
	if base.I32_wrap_i64(a8) == 7 {
		ba = a8
		goto A
	}
	if 11 < uint32(v+-80) {
		goto ay
	}
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(a9) != 7 {
		a4 = co
		S = a9
		goto B
	}
	if base.I32_trunc_sat_f64_u(co) == 0 {
		a4 = co
		S = a9
		goto B
	}
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cx
	cy = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cy
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cx
	Fn1765(m, b+1680, b+1488, b+1472)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	nW = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a4 = nW
	S = hh
B:
	dr = base.I32_wrap_i64(S)
	if dr != 5 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a4
C:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cz
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hm
	if cz&4294967167 != 67 {
		goto e
	}
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ho
	Fn1992(m, b+1696, b+1440)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if base.I32_wrap_i64(cA) != 1 {
		goto e
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cA
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = N
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ds == 72 {
		goto aA
	}
	if ds != 0 {
		goto aB
	}
	Fn3694(m, 42, 55944)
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
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a3
	if dq&-129 == 67 {
		g2 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g2
		g3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g3
		goto z
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g5
	Fn1506(m, b+1680, b+64)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto z
A:
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	au = base.I32_trunc_sat_f64_u(cp)
	if au == 0 {
		goto aC
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bb) != 7 {
		a5 = cq
		T = bb
		goto D
	}
	if base.I32_trunc_sat_f64_u(cq) == 0 {
		a5 = cq
		T = bb
		goto D
	}
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cE
	cF = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cF
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cE
	Fn1765(m, b+1680, b+1296, b+1280)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a5 = nZ
	T = hQ
D:
	dy = base.I32_wrap_i64(T)
	if dy != 5 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a5
E:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hW
	if v != 36 {
		goto aE
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gP = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	n0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dz = base.I32_trunc_sat_f64_u(n0)
	dA = *(*int32)(unsafe.Add(a, uint32(bl+dz)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bc
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hX
	bm = Fn1676(m, b+1248)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if bm == -1 {
		goto aF
	}
	if bm < dA {
		goto aG
	}
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cG
r:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if k3 != 0 {
		goto aH
	}
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.I32_trunc_sat_f64_u(n1) == 0 {
		goto aI
	}
aH:
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h3
	goto b
e:
	hK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hL
	Fn1767(m, b+1616, b+1424)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if base.I32_wrap_i64(cD) == 7 {
		ba = cD
		goto A
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hN
	goto b
ay:
	if v != 9 {
		goto e
	}
	kS = *(*int32)(unsafe.Add(a, _consts[1]))
	nY = *(*float64)(unsafe.Add(a, uint32(l1)))
	du = kS + base.I32_trunc_sat_f64_u(nY)
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(du)+20)))
	if kT != 0 {
		goto e
	}
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hF&4294967167 != 67 {
		goto e
	}
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cB
	cC = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cC
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cB
	kU = Fn3787(m, b+1520, b+1504)
	a = m.M
	if kU == 0 {
		goto e
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kV != 1 {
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
		goto aJ
	}
	if base.F64_lt(base.F64_div(float64(1), l), float64(0)) != 0 {
		goto e
	}
aJ:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto F
	}
	dx = base.I32_trunc_sat_f64_s(l)
aK:
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = dx
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hJ
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a4
	if dr&-129 == 67 {
		hi = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hi
		hj = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hj
		goto C
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hl
	Fn1506(m, b+1680, b+1456)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto C
s:
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hE
	goto b
aB:
	hx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hC
	Fn1764(m, b+1696, b+1344, b+1328, b+1312)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto s
aA:
	nX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(N, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto G
	}
	at = base.I32_trunc_sat_f64_u(N)
aL:
	if 2147483646 < uint32(at) {
		goto H
	}
	if base.F64_ne(N, base.F64_convert_i32_u(at)) != 0 {
		goto H
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hq
	Fn3771(m, base.I32_trunc_sat_f64_u(nX), at, b+1360)
	a = m.M
	goto s
G:
	if base.F64_gt(N, float64(0)) != 0 {
		goto aM
	}
	dt = 0
aN:
	at = dt
	goto aL
aM:
	dt = -1
	goto aN
H:
	hr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hw
	Fn1764(m, b+1696, b+1408, b+1392, b+1376)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto s
F:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aO
	}
	dv = 2147483647
aP:
	if base.F64_ne(l, l) != 0 {
		goto aQ
	}
	dw = dv
aR:
	dx = dw
	goto aK
aO:
	dv = -2147483648
	goto aP
aQ:
	dw = 0
	goto aR
h:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	H = g + au
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	if aK != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cp
	ma = *(*int32)(unsafe.Add(a, uint32(H)))
	bO = ma * 20
	ad = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e1 = bO + ad
	if s == 0 {
		goto aT
	}
	if bO < 1 {
		goto d
	}
	e2 = base.I32_trunc_sat_f64_u(d)
	e3 = 2147483647
	if uint32(e2) < uint32(e3) {
		goto aU
	}
	e4 = e3
aV:
	aL = ad
aW:
	e5 = g + aL
	mb = *(*int32)(unsafe.Add(a, uint32(e5+4)))
	if mb != e4 {
		goto aX
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(e5+18))))
	if mc&255 == 5 {
		I = aL
		goto k
	}
aX:
	e6 = aL + 20
	if e6 < e1 {
		aL = e6
		goto aW
	}
d:
	if v != 7 {
		goto aY
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c9
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = iS
	fC = base.I32_wrap_i64(c9)
	if fC == 7 {
		goto I
	}
	if fC != 33 {
		goto aZ
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iU
	Fn1769(m, b+1680, b+624)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
J:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = iZ
a0:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ja
	if c == 212292208 {
		goto a1
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	bg = jb
a2:
	if bg == 0 {
		goto j
	}
	U = bg
K:
	gT = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if U != 7 {
		goto a3
	}
	if base.I32_trunc_sat_f64_u(gT) == 0 {
		goto j
	}
a3:
	fP = base.I32_wrap_i64(U)
	if fP == 7 {
		df = U
		gU = gT
		goto L
	}
	if fP != 33 {
		goto a4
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
	Fn1770(m, b+1696, b+528, b+512, b+496, b+480)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	goto b
l:
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ic
	p = Fn1676(m, b+1088)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	F = n + au
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if aA != 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cp
	lb = *(*int32)(unsafe.Add(a, uint32(F)))
	bx = lb * 20
	Z = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d4 = bx + Z
	if w == 0 {
		goto a6
	}
	if bx < 1 {
		goto p
	}
	d5 = base.I32_trunc_sat_f64_u(f)
	d6 = 2147483647
	if uint32(d5) < uint32(d6) {
		goto a7
	}
	d7 = d6
a8:
	aB = Z
a9:
	d8 = n + aB
	lc = *(*int32)(unsafe.Add(a, uint32(d8+4)))
	if lc != d7 {
		goto ba
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(d8+18))))
	if ld&255 == 5 {
		G = aB
		goto m
	}
ba:
	d9 = aB + 20
	if d9 < d4 {
		aB = d9
		goto a9
	}
p:
	o = 0
f:
	if p == -1 {
		d = f
		j = h
		c = i
		y = r
		s = w
		goto h
	}
	if o != 0 {
		d = f
		j = h
		c = i
		y = r
		s = w
		goto h
	}
	lC = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	n4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = base.I32_trunc_sat_f64_u(n4)
	lD = *(*int32)(unsafe.Add(a, _consts[80]))
	if lD != 0 {
		goto bb
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(x+au)+5)))
	if lE&255 == 0 {
		goto t
	}
bb:
	bJ = x + aI
	lF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(lF) <= uint32(p) {
		goto M
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if uint32(lG) <= uint32(p) {
		goto M
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	im = *(*int64)(unsafe.Add(a, uint32(x+lH+p<<3)))
	if im != 0 {
		goto t
	}
M:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cV
	cW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cW
	in = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ir
	Fn1889(m, b+1696, b+960, b+944, i, b+928, b+912)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(n5, float64(0)) != 0 {
		goto t
	}
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iu
	goto b
N:
	bp = base.I32_trunc_sat_f64_u(z)
	dG = 2147483647
	if uint32(bp) < uint32(dG) {
		goto bc
	}
	E = dG
bd:
	av = *(*int32)(unsafe.Add(a, uint32(V+bp)))
	if bo != 67 {
		goto be
	}
	dH = 1
	dI = av << (uint(dH) % 32)
	if dH <= dI {
		goto bf
	}
	B = 374761393
n:
	d2 = (int32(uint32(B)>>15) ^ B) * -2048144777
	d3 = (int32(uint32(d2)>>13) ^ d2) * -1028477379
	Y = int32(uint32(d3)>>16) ^ d3
	if v == 72 {
		goto bg
	}
	d = z
	j = t
	c = Y
	y = D
	s = 0
	goto h
aC:
	Fn3694(m, 42, 6344)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a5
	if dy&-129 == 67 {
		hR = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hR
		hS = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hS
		goto E
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hU
	Fn1506(m, b+1680, b+1264)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto E
bh:
	dE = 0
	dF = 1
	if v == 72 {
		f = cr
		h = ar
		i = dE
		r = bn
		w = dF
		goto l
	}
	d = cr
	j = ar
	c = dE
	y = bn
	s = dF
	goto h
aI:
	dC = l2 + 8
	gQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dD = base.I32_wrap_i64(bd)
	if dD != 5 {
		z = gQ
		t = bd
		V = bl
		D = dC
		bo = dD
		goto N
	}
	d = gQ
	j = bd
	c = 0
	y = dC
	s = 1
	goto h
aE:
	bn = l2 + 8
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dB = base.I32_wrap_i64(ar)
	if dB == 5 {
		goto bh
	}
	k4 = *(*int32)(unsafe.Add(a, _consts[1]))
	z = cr
	t = ar
	V = k4
	D = bn
	bo = dB
	goto N
aF:
	if base.I32_wrap_i64(bc) != 195 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = gP
	k1 = *(*int32)(unsafe.Add(a, uint32(bl+base.I32_trunc_sat_f64_u(gP))))
	if k1 != 6 {
		goto u
	}
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cJ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h1
	cK = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cJ
	k2 = Fn3787(m, b+1200, b+1184)
	a = m.M
	if k2 == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(dA)
	goto r
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(dz)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(bm)
	cH = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cH
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cI
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hZ
	Fn1679(m, b+1584, b+1232, b+1216)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto r
u:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cL
	goto r
bc:
	E = bp
	goto bd
be:
	bv = E + av
	if av < 4 {
		ay = E
		bw = 374761393
		goto bi
	}
	ax = E
	dY = 374761393
bj:
	dZ = ax + 4
	k6 = *(*int32)(unsafe.Add(a, uint32(V+4+ax)))
	d0 = base.I32_rotl(k6*-1028477379+dY, int32(17)) * 668265263
	if ax+8 <= bv {
		ax = dZ
		dY = d0
		goto bj
	}
	ay = dZ
	bw = d0
bi:
	if bv == ay {
		B = bw
		goto n
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(V+ay)+4))
	d1 = -1
	B = base.I32_rotl(k7&int32(int64(d1<<(uint((bv-ay)<<3)%32))^int64(d1))*-1028477379+bw, int32(17)) * 668265263
	goto n
bf:
	dJ = dI + E
	dK = 0
	bq = dK
	W = E + 2
	dL = dK
	br = 374761393
bk:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(V+W+2))))
	dN = int32(int64(dM&255<<(uint(bq)%32)) | int64(dL))
	dO = bq + 8
	if dO != 32 {
		aw = dO
		bs = dN
		X = br
		goto bl
	}
	dP = 0
	aw = dP
	bs = dP
	X = base.I32_rotl(dN*-1028477379+br, int32(17)) * 668265263
bl:
	dQ = int32(uint32(dM) >> 8)
	if dQ == 0 {
		bt = aw
		bu = bs
		goto bm
	}
	dR = int32(int64(dQ<<(uint(aw)%32)) | int64(bs))
	dS = aw + 8
	if dS == 32 {
		goto bn
	}
	bt = dS
	bu = dR
bm:
	if dJ <= W {
		goto bo
	}
	dV = bt
	dW = bu
	dX = X
bp:
	bq = dV
	W = W + 2
	dL = dW
	br = dX
	goto bk
bo:
	if bt == 0 {
		B = X
		goto n
	}
	B = base.I32_rotl(bu*-1028477379+X, int32(17)) * 668265263
	goto n
bn:
	dT = base.I32_rotl(dR*-1028477379+X, int32(17)) * 668265263
	dU = 0
	if W < dJ {
		dV = dU
		dW = dU
		dX = dT
		goto bp
	}
	B = dT
	goto n
bg:
	az = 0
	if bo != 195 {
		f = z
		h = t
		i = Y
		r = D
		w = az
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = t
	if base.I32_wrap_i64(t) != 195 {
		f = z
		h = t
		i = Y
		r = D
		w = az
		goto l
	}
	if av != 6 {
		f = z
		h = t
		i = Y
		r = D
		w = az
		goto l
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cM
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h5
	cN = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cM
	k8 = Fn3787(m, b+1168, b+1152)
	a = m.M
	if k8 == 0 {
		f = z
		h = t
		i = Y
		r = D
		w = az
		goto l
	}
	n2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(n2))
	cO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cO
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cP
	cQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cO
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h7
	Fn1677(m, b+1696, b+1136, b+1120, b+1104)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ia
	goto b
a5:
	if w == 0 {
		goto bq
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if eu != 0 {
		goto br
	}
	o = 0
	goto f
m:
	if G != 0 {
		goto bs
	}
	o = 0
	goto f
a6:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if ea&8 != 0 {
		goto bt
	}
	if bx < 1 {
		goto p
	}
	aa = Z
bu:
	by = n + aa
	le = *(*int32)(unsafe.Add(a, uint32(by)))
	if le != i {
		goto bv
	}
	eb = *(*int32)(unsafe.Add(a, uint32(by+4)))
	if eb == base.I32_trunc_sat_f64_u(f) {
		G = aa
		goto m
	}
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(by+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eb)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cR
	id = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ie
	lf = Fn3787(m, b+992, b+976)
	a = m.M
	if lf != 0 {
		G = aa
		goto m
	}
bv:
	ec = aa + 20
	if ec < d4 {
		aa = ec
		goto bu
	}
	goto p
a7:
	d7 = d5
	goto a8
bt:
	if ea&32 == 0 {
		goto bw
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ih
	ed = b + 1696
	lg = 0
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	n3 = *(*float64)(unsafe.Add(a, uint32(b+1040)))
	aC = ee + base.I32_trunc_sat_f64_u(n3)
	lh = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bz = ee + lh
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+19)))
	aD = bA & 31
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	eg = int32(1) << (uint(bA) % 32)
	if eg < 16 {
		aE = lg
		goto O
	}
	if 15 < uint32(aD) {
		goto bx
	}
	ao = base.F64_convert_i32_u(int32(5) << (uint(aD) % 32))
by:
	if base.F64_gt(ao, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ao, float64(2.147483648e+09)) == 0 {
		goto P
	}
	aE = base.I32_trunc_sat_f64_s(ao)
O:
	bB = int32(int64(bz) + int64(int32(20)<<(uint(bA)%32)))
	if aE == 0 {
		goto bz
	}
	base.MemoryFill(m, bB, int32(0), aE)
bz:
	if ef < 1 {
		goto bA
	}
	aF = 0
bB:
	lj = *(*int32)(unsafe.Add(a, uint32(bz+aF*20)))
	eh = lj
bC:
	ab = eh & int32(int64(int32(2)<<(uint(aD)%32))+int64(int32(-1)))
	if eg < 32769 {
		goto bD
	}
	ei = 2
	ej = bB + int32(uint32(ab)>>(uint(ei)%32))*20 + ab<<(uint(ei)%32)&12
	lk = *(*int32)(unsafe.Add(a, uint32(ej)))
	if lk != 0 {
		goto Q
	}
	ek = aF + 1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	bC = ek
bE:
	if bC != ef {
		aF = bC
		goto bB
	}
bA:
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(ed))) = cS
	*(*int64)(unsafe.Add(a, uint32(ed)+8)) = cS
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	ln = lm & 223
	*(*uint8)(unsafe.Add(a, uint32(aC)+4)) = uint8(ln)
bw:
	en = n + Z
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(en)+19)))
	eo = int32(int64(en) + int64(int32(20)<<(uint(bD)%32)))
	ep = i
bF:
	ac = ep & int32(int64(int32(2)<<(uint(bD)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bD)%32) < 32769 {
		goto bG
	}
	eq = 2
	lo = *(*int32)(unsafe.Add(a, uint32(eo+int32(uint32(ac)>>(uint(eq)%32))*20+ac<<(uint(eq)%32)&12)))
	bE = lo
bH:
	if bE == 0 {
		goto p
	}
	bF = Z + -20 + bE*20
	bG = n + bF
	lq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if lq != i {
		goto bI
	}
	er = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if er == base.I32_trunc_sat_f64_u(f) {
		G = bF
		goto m
	}
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(bG)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(er)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cT
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ij
	lr = Fn3787(m, b+1024, b+1008)
	a = m.M
	if lr != 0 {
		G = bF
		goto m
	}
bI:
	ep = ac + 1
	goto bF
P:
	li = Fn3683(m, ao)
	a = m.M
	aE = li
	goto O
bx:
	ao = base.F64_convert_i32_s(int32(10) << (uint(aD) % 32))
	goto by
bJ:
	em = aF + 1
	*(*uint16)(unsafe.Add(a, uint32(el))) = uint16(em)
	bC = em
	goto bE
Q:
	eh = ab + 1
	goto bC
bD:
	el = bB + ab>>3*20 + ab<<1&14
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(el))))
	if ll == 0 {
		goto bJ
	}
	goto Q
bG:
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(eo+ac>>3*20+ac<<1&14))))
	bE = lp
	goto bH
bs:
	ls = *(*int32)(unsafe.Add(a, uint32(F)+12))
	O = base.F64_add(base.F64_div(base.F64_convert_i32_s(G-ls), float64(20)), float64(1))
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto bK
	}
	if base.F64_lt(O, float64(2.147483648e+09)) != 0 {
		o = base.I32_trunc_sat_f64_s(O)
		goto f
	}
bK:
	if base.F64_lt(O, float64(0)) != 0 {
		goto bL
	}
	es = 2147483647
bM:
	if base.F64_ne(O, O) != 0 {
		goto bN
	}
	et = es
bO:
	o = et
	goto f
bL:
	es = -2147483648
	goto bM
bN:
	et = 0
	goto bO
bq:
	if aA != 1 {
		goto bP
	}
	o = 0
	goto f
br:
	lt = *(*int32)(unsafe.Add(a, _consts[81]))
	lu = *(*int32)(unsafe.Add(a, uint32(n+lt+aA*24)+8))
	aG = lu + n + 17
	ev = eu
bQ:
	lv = *(*int32)(unsafe.Add(a, uint32(aG+-5)))
	if lv != base.I32_trunc_sat_f64_u(f) {
		goto bR
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if lw&255 == 5 {
		goto bS
	}
bR:
	ew = ev + -1
	if ew != 0 {
		aG = aG + 12
		ev = ew
		goto bQ
	}
	o = 0
	goto f
bS:
	d = f
	j = h
	c = i
	y = r
	s = 1
	goto h
bP:
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[81]))
	ez = aA * 24
	eA = ey + ez
	eB = n + eA
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(eB)+6)))
	if 11 < uint32(aH) {
		goto bT
	}
	if aH == 0 {
		o = ex
		goto f
	}
	lx = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	bH = n + lx + 8
	bI = 0
bU:
	ly = *(*int32)(unsafe.Add(a, uint32(bH)))
	if ly == i {
		goto bV
	}
	eC = bI + 1
	if aH != eC {
		bH = bH + 12
		bI = eC
		goto bU
	}
	o = 0
	goto f
R:
	lA = *(*int32)(unsafe.Add(a, uint32(n+eF+ez)+8))
	eG = n + lA + eE*12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if eH != base.I32_trunc_sat_f64_u(f) {
		goto bW
	}
	d = f
	j = h
	c = i
	y = r
	s = 0
	goto h
bV:
	eE = bI + 1
	eF = ey
	goto R
bT:
	eD = Fn2050(m, eA, aH, i)
	a = m.M
	if eD == 0 {
		o = ex
		goto f
	}
	lz = *(*int32)(unsafe.Add(a, _consts[81]))
	eE = eD
	eF = lz
	goto R
bW:
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(eG+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eH)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cU
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = il
	eI = 0
	lB = Fn3787(m, b+1072, b+1056)
	a = m.M
	if lB == eI {
		o = eI
		goto f
	}
	d = f
	j = h
	c = i
	y = r
	s = 0
	goto h
t:
	bK = x + aI
	lJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(lJ) <= uint32(p) {
		goto S
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if uint32(lK) <= uint32(p) {
		goto S
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	iv = *(*int64)(unsafe.Add(a, uint32(x+lL+p<<3)))
	if iv != 0 {
		goto bX
	}
S:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ix
	Fn1873(m, b+1696, b+896)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(n6, float64(0)) == 0 {
		iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iy
		iz = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = iz
		goto b
	}
bX:
	eJ = 2147483647
	if uint32(aI) < uint32(eJ) {
		goto bY
	}
	k = eJ
bZ:
	eK = p + 1
	eL = Fn3770(m, k, eK)
	a = m.M
	eM = 2147483647
	if uint32(eL) < uint32(eM) {
		goto b0
	}
	eN = eM
b1:
	eO = x + k
	lN = *(*int32)(unsafe.Add(a, uint32(eO)))
	if p < lN {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = eK
b2:
	eP = eN + p<<3
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eQ = base.I32_wrap_i64(cX)
	if eQ != 1 {
		goto v
	}
	if cX == 1 {
		eR = l3
		goto b3
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iB
	Fn1523(m, b+1696, b+880)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	eR = b + 1696
b3:
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cY
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cZ
	n7 = *(*float64)(unsafe.Add(a, uint32(eR)))
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cZ
	lP = Fn3804(m, b+864, b+848)
	a = m.M
	if base.F64_ne(base.F64_div(float64(1), n7), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	if lP == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(x+eP))) = -2243003720663040
T:
	iI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iJ
	goto b
bY:
	k = aI
	goto bZ
b0:
	eN = eL
	goto b1
v:
	iE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iF
	aJ = b + 832
	c0 = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	c1 = c0 + -1
	if 3 < uint64(c1) {
		goto U
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto U
	case 3:
		goto b4
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if 18444492273895866367 < uint64(c2) {
		goto b5
	}
	c3 = c2
b6:
	be = c3
V:
	*(*int64)(unsafe.Add(a, uint32(x+eP))) = be
	if uint32(eQ) < 3 {
		goto T
	}
	lS = 72
	if k == 0 {
		goto i
	}
	lT = 0
	eV = *(*int32)(unsafe.Add(a, _consts[82]))
	if eV == lT {
		goto i
	}
	if uint32(k) < uint32(eV) {
		goto b7
	}
	lU = *(*int32)(unsafe.Add(a, _consts[83]))
	eW = int32(uint32(k) >> 5)
	eX = lU + eW&134217472 + eW&224
	iG = *(*int64)(unsafe.Add(a, uint32(eX)))
	iH = *(*int64)(unsafe.Add(a, uint32(eX)+16))
	if iG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(iH^-1) == 0 {
		goto b8
	}
b7:
	lV = *(*int32)(unsafe.Add(a, _consts[84]))
	lW = 1
	*(*uint8)(unsafe.Add(a, uint32(lV+int32(uint32(k)>>9)))) = uint8(lW)
b8:
	lX = *(*int32)(unsafe.Add(a, _consts[47]))
	eY = lX + int32(uint32(k)>>4)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if eZ == 72 {
		goto i
	}
	if eZ == 246 {
		goto i
	}
	lY = *(*int32)(unsafe.Add(a, _consts[85]))
	bM = int32(uint32(k) >> 13)
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY+bM))))
	switch lZ + -1 {
	case 0:
		goto b9
	case 1:
		goto ca
	default:
	}
i:
	goto T
W:
	be = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gR)) | -2251799813685248
	goto V
U:
	n8 = *(*float64)(unsafe.Add(a, uint32(aJ)))
	gR = n8
	goto W
b4:
	A = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.F64_ge(A, float64(0)) == 0 {
		goto cb
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		gR = A
		goto W
	}
cb:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	eU = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
cc:
	be = base.I64_extend_i32_u(eU) | -2212217395085312
	goto V
b5:
	c3 = 9221120237041090560
	goto b6
X:
	lQ = 0
	eS = Fn3674(m, lQ, 4)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = eS + lR
	c4 = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.F64_lt(A, float64(0))
	if uint64(c4) < 4294967296 {
		goto cd
	}
	eT = 2
ce:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = eT
	eU = eS
	goto cc
cd:
	eT = 1
	goto ce
Y:
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(lS)
	goto i
ca:
	if k&8191 != 0 {
		goto i
	}
	goto Y
b9:
	l4 = 0
	l5 = *(*int32)(unsafe.Add(a, _consts[86]))
	bN = l5 + bM*12
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+2)))
	if l6&8 == l4 {
		e0 = bM
		goto cf
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	e0 = l7
cf:
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	l9 = base.I32_rem_u_s(k-e0<<13, l8)
	if l9 == 0 {
		goto Y
	}
	goto i
Z:
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kD
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	om = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	q = base.I32_trunc_sat_f64_u(om)
	gE = ck + q
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+12))
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gY = *(*float64)(unsafe.Add(a, uint32(l3)))
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(gE)+6)))
	if nG != 0 {
		goto cg
	}
	gG = ck + gF + an*20
	*(*uint8)(unsafe.Add(a, uint32(gG)+17)) = uint8(bk)
	*(*float64)(unsafe.Add(a, uint32(gG)+8)) = gY
ch:
	if uint32(base.I32_wrap_i64(bk)) < 3 {
		goto g
	}
	nH = 7
	if q == 0 {
		goto g
	}
	nI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[82]))
	if gJ == nI {
		goto g
	}
	if uint32(q) < uint32(gJ) {
		goto ci
	}
	nJ = *(*int32)(unsafe.Add(a, _consts[83]))
	gK = int32(uint32(q) >> 5)
	gL = nJ + gK&134217472 + gK&224
	kE = *(*int64)(unsafe.Add(a, uint32(gL)))
	kF = *(*int64)(unsafe.Add(a, uint32(gL)+16))
	if kE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(kF^-1) == 0 {
		goto cj
	}
ci:
	nK = *(*int32)(unsafe.Add(a, _consts[84]))
	nL = 1
	*(*uint8)(unsafe.Add(a, uint32(nK+int32(uint32(q)>>9)))) = uint8(nL)
cj:
	nM = *(*int32)(unsafe.Add(a, _consts[47]))
	gM = nM + int32(uint32(q)>>4)
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if gN == 7 {
		goto g
	}
	if gN == 246 {
		goto g
	}
	nN = *(*int32)(unsafe.Add(a, _consts[85]))
	cl = int32(uint32(q) >> 13)
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(nN+cl))))
	switch nO + -1 {
	case 0:
		goto ck
	case 1:
		goto cl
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
	do = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = do
	gD = base.I32_wrap_i64(do)
	if gD == 7 {
		goto aa
	}
	if gD != 33 {
		goto cm
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kr
	Fn1817(m, b+1696, b+176)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(dp+-1) {
		goto cn
	}
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	gX = float64(0)
	a6 = base.F64_convert_i32_u(base.F64_gt(gW, gX) | base.F64_lt(gW, gX) ^ 1)
w:
	if base.F64_eq(a6, float64(0)) != 0 {
		goto ab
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
	mO = *(*int32)(unsafe.Add(a, _consts[81]))
	oe = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fI = g + base.I32_trunc_sat_f64_u(oe)
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(fI)+6)))
	if b2 != 0 {
		goto co
	}
	fJ = fI + 12
cp:
	mP = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ah = aT + -1
	if b2 != 0 {
		goto cq
	}
	fK = 20
cr:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(g+mP+ah*fK+16))))
	if fL&1 == 0 {
		goto cs
	}
	of = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fM = g + base.I32_trunc_sat_f64_u(of)
	mQ = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(fM)+6)))
	if mR != 0 {
		goto ct
	}
	fN = ah*20 + 8
cu:
	fO = *(*int32)(unsafe.Add(a, uint32(g+fN+mQ)+4))
	if fO != 0 {
		goto cv
	}
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jn
	goto b
cw:
	aT = bY + 1
	goto q
ac:
	if b1 != 0 {
		aT = b1
		goto q
	}
	goto d
ad:
	if base.F64_lt(P, float64(0)) != 0 {
		goto cx
	}
	fA = 2147483647
cy:
	if base.F64_ne(P, P) != 0 {
		goto cz
	}
	fB = fA
cA:
	b1 = fB
	goto ac
aS:
	if s == 0 {
		goto cB
	}
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if fp == 0 {
		goto d
	}
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[81]))
	mu = *(*int32)(unsafe.Add(a, uint32(g+mt+aK*24)+8))
	aQ = mu + g + 17
	bY = ms
cC:
	mv = *(*int32)(unsafe.Add(a, uint32(aQ+-5)))
	if mv != base.I32_trunc_sat_f64_u(d) {
		goto cD
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if mw&255 == 5 {
		goto cw
	}
cD:
	fq = bY + 1
	if fp != fq {
		aQ = aQ + 12
		bY = fq
		goto cC
	}
	goto d
k:
	if I == 0 {
		goto d
	}
	mr = *(*int32)(unsafe.Add(a, uint32(H)+12))
	P = base.F64_add(base.F64_div(base.F64_convert_i32_s(I-mr), float64(20)), float64(1))
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	b1 = base.I32_trunc_sat_f64_s(P)
	goto ac
aT:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if e7&8 != 0 {
		goto cE
	}
	if bO < 1 {
		goto d
	}
	ae = ad
cF:
	bP = g + ae
	md = *(*int32)(unsafe.Add(a, uint32(bP)))
	if md != c {
		goto cG
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	if e8 == base.I32_trunc_sat_f64_u(d) {
		I = ae
		goto k
	}
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(bP+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(e8)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c5
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iL
	me = Fn3787(m, b+736, b+720)
	a = m.M
	if me != 0 {
		I = ae
		goto k
	}
cG:
	e9 = ae + 20
	if e9 < e1 {
		ae = e9
		goto cF
	}
	goto d
aU:
	e4 = e2
	goto aV
cE:
	if e7&32 == 0 {
		goto cH
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iN
	fa = b + 1696
	mf = 0
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	n9 = *(*float64)(unsafe.Add(a, uint32(b+784)))
	aM = fb + base.I32_trunc_sat_f64_u(n9)
	mg = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	bQ = fb + mg
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+19)))
	aN = bR & 31
	fc = *(*int32)(unsafe.Add(a, uint32(aM)))
	fd = int32(1) << (uint(bR) % 32)
	if fd < 16 {
		aO = mf
		goto ae
	}
	if 15 < uint32(aN) {
		goto cI
	}
	ap = base.F64_convert_i32_u(int32(5) << (uint(aN) % 32))
cJ:
	if base.F64_gt(ap, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(ap, float64(2.147483648e+09)) == 0 {
		goto af
	}
	aO = base.I32_trunc_sat_f64_s(ap)
ae:
	bS = int32(int64(bQ) + int64(int32(20)<<(uint(bR)%32)))
	if aO == 0 {
		goto cK
	}
	base.MemoryFill(m, bS, int32(0), aO)
cK:
	if fc < 1 {
		goto cL
	}
	aP = 0
cM:
	mi = *(*int32)(unsafe.Add(a, uint32(bQ+aP*20)))
	fe = mi
cN:
	af = fe & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if fd < 32769 {
		goto cO
	}
	ff = 2
	fg = bS + int32(uint32(af)>>(uint(ff)%32))*20 + af<<(uint(ff)%32)&12
	mj = *(*int32)(unsafe.Add(a, uint32(fg)))
	if mj != 0 {
		goto ag
	}
	fh = aP + 1
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	bT = fh
cP:
	if bT != fc {
		aP = bT
		goto cM
	}
cL:
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(fa))) = c6
	*(*int64)(unsafe.Add(a, uint32(fa)+8)) = c6
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	mm = ml & 223
	*(*uint8)(unsafe.Add(a, uint32(aM)+4)) = uint8(mm)
cH:
	fk = g + ad
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+19)))
	fl = int32(int64(fk) + int64(int32(20)<<(uint(bU)%32)))
	fm = c
cQ:
	ag = fm & int32(int64(int32(2)<<(uint(bU)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bU)%32) < 32769 {
		goto cR
	}
	fn = 2
	mn = *(*int32)(unsafe.Add(a, uint32(fl+int32(uint32(ag)>>(uint(fn)%32))*20+ag<<(uint(fn)%32)&12)))
	bV = mn
cS:
	if bV == 0 {
		goto d
	}
	bW = ad + -20 + bV*20
	bX = g + bW
	mp = *(*int32)(unsafe.Add(a, uint32(bX)))
	if mp != c {
		goto cT
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if fo == base.I32_trunc_sat_f64_u(d) {
		I = bW
		goto k
	}
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fo)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c7
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iP
	mq = Fn3787(m, b+768, b+752)
	a = m.M
	if mq != 0 {
		I = bW
		goto k
	}
cT:
	fm = ag + 1
	goto cQ
af:
	mh = Fn3683(m, ap)
	a = m.M
	aO = mh
	goto ae
cI:
	ap = base.F64_convert_i32_s(int32(10) << (uint(aN) % 32))
	goto cJ
cU:
	fj = aP + 1
	*(*uint16)(unsafe.Add(a, uint32(fi))) = uint16(fj)
	bT = fj
	goto cP
ag:
	fe = af + 1
	goto cN
cO:
	fi = bS + af>>3*20 + af<<1&14
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(fi))))
	if mk == 0 {
		goto cU
	}
	goto ag
cR:
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(fl+ag>>3*20+ag<<1&14))))
	bV = mo
	goto cS
cB:
	if aK == 1 {
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, _consts[81]))
	fs = aK * 24
	ft = fr + fs
	fu = g + ft
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(fu)+6)))
	if 11 < uint32(aR) {
		goto cV
	}
	if aR == 0 {
		goto d
	}
	mx = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	bZ = g + mx + 8
	b0 = 0
cW:
	my = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if my == c {
		goto cX
	}
	fv = b0 + 1
	if aR != fv {
		bZ = bZ + 12
		b0 = fv
		goto cW
	}
	goto d
ah:
	mA = *(*int32)(unsafe.Add(a, uint32(g+fx+fs)+8))
	fy = g + mA + aS*12
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if fz == base.I32_trunc_sat_f64_u(d) {
		aT = aS
		goto q
	}
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(fy+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fz)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c8
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iR
	mB = Fn3787(m, b+816, b+800)
	a = m.M
	if mB == 0 {
		goto d
	}
	aT = aS
	goto q
cX:
	aS = b0 + 1
	fx = fr
	goto ah
cV:
	fw = Fn2050(m, ft, aR, c)
	a = m.M
	if fw == 0 {
		goto d
	}
	mz = *(*int32)(unsafe.Add(a, _consts[81]))
	aS = fw
	fx = mz
	goto ah
cx:
	fA = -2147483648
	goto cy
cz:
	fB = 0
	goto cA
aY:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = db
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i0
	fE = base.I32_wrap_i64(db)
	if fE == 7 {
		goto ai
	}
	if fE != 33 {
		goto cY
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i2
	Fn1769(m, b+1680, b+656)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	ob = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bf = i3
	gS = ob
cZ:
	if base.I32_wrap_i64(bf) == 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gS
c0:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i8
	goto a0
I:
	mF = *(*int32)(unsafe.Add(a, _consts[1]))
	oa = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fD = mF + base.I32_trunc_sat_f64_u(oa)
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(fD)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iX
	mG = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(mG)
	goto J
aZ:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iW
	Fn1767(m, b+1696, b+608)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if mE == 7 {
		goto I
	}
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = da
	goto J
aj:
	Fn1880(m, b+1696, v)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	goto c0
ai:
	mK = *(*int32)(unsafe.Add(a, _consts[1]))
	oc = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fF = mK + base.I32_trunc_sat_f64_u(oc)
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(fF)+5)))
	mL = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	bf = i6
	gS = base.F64_convert_i32_s(mL)
	goto cZ
cY:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i5
	Fn1767(m, b+1696, b+640)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if mJ != 7 {
		goto aj
	}
	goto ai
a1:
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dc
	dd = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dd
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dc
	fG = Fn3787(m, b+592, b+576)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if base.I32_wrap_i64(as) != 7 {
		goto c1
	}
	od = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(od) == 0 {
		U = as
		goto K
	}
	if fG == 0 {
		U = as
		goto K
	}
c2:
	fH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fH < 6 {
		goto ak
	}
	if fH&-129 == 67 {
		goto ak
	}
	je = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jh
	Fn1771(m, b+1696, b+560, b+544)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
ak:
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jj
	goto b
c1:
	if fG == 0 {
		bg = as
		goto a2
	}
	goto c2
cs:
	if fL&8 != 0 {
		an = ah
		goto Z
	}
	jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jw
	goto b
co:
	fJ = g + mO + b2*24 + 8
	goto cp
cq:
	fK = 12
	goto cr
ct:
	fN = ah<<3 + ah&-8 + 8
	goto cu
cv:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(fO)
	de = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = de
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
	Fn2464(m, b+1696, b+704, b+688, b+672)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ju
	goto b
L:
	J = base.I32_trunc_sat_f64_u(d)
	fQ = 2147483647
	if uint32(J) < uint32(fQ) {
		goto c3
	}
	fR = fQ
c4:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = df
	cs = gU
c5:
	b3 = base.I32_trunc_sat_f64_u(cs)
	if b3 == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(y)))
	K = e + b3
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if aU != 0 {
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dg
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cs
	mV = *(*int32)(unsafe.Add(a, uint32(K)))
	b4 = mV * 20
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fS = b4 + ai
	if base.I32_wrap_i64(u) != 5 {
		goto c7
	}
	if b4 < 1 {
		goto c
	}
	aV = ai
c8:
	fT = e + aV
	mW = *(*int32)(unsafe.Add(a, uint32(fT+4)))
	if mW != fR {
		goto c9
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(fT+18))))
	if mX&255 == 5 {
		L = aV
		goto o
	}
c9:
	fU = aV + 20
	if fU < fS {
		aV = fU
		goto c8
	}
c:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dl
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jS
	gr = base.I32_wrap_i64(dl)
	if gr == 7 {
		goto al
	}
	if gr != 33 {
		goto da
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jU
	Fn1769(m, b+1680, b+288)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
am:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jY
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bh
	gt = base.I32_wrap_i64(bh)
	if gt == 7 {
		bj = bh
		goto an
	}
	if gt != 33 {
		goto db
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
	Fn1770(m, b+1696, b+256, b+240, b+224, b+208)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j8
	goto b
a4:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jI
	Fn1767(m, b+1600, b+464)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	og = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	df = jJ
	gU = og
	goto L
c3:
	fR = J
	goto c4
ao:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kd
	nt = *(*int32)(unsafe.Add(a, _consts[81]))
	oj = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gw = e + base.I32_trunc_sat_f64_u(oj)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(gw)+6)))
	if cj != 0 {
		goto dc
	}
	gx = gw + 12
dd:
	nu = *(*int32)(unsafe.Add(a, uint32(gx)))
	if cj != 0 {
		goto de
	}
	gy = 20
df:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(e+nu+am*gy+16))))
	if gz&1 == 0 {
		goto dg
	}
	ok = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gA = e + base.I32_trunc_sat_f64_u(ok)
	nv = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(gA)+6)))
	if nw != 0 {
		goto dh
	}
	gB = am*20 + 8
di:
	gC = *(*int32)(unsafe.Add(a, uint32(e+gB+nv)+4))
	if gC != 0 {
		goto dj
	}
	ke = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kf
	goto b
x:
	am = ci + -1
	goto ao
ap:
	if ch != 0 {
		ci = ch
		goto x
	}
	goto c
aq:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto dk
	}
	gp = 2147483647
dl:
	if base.F64_ne(Q, Q) != 0 {
		goto dm
	}
	gq = gp
dn:
	ch = gq
	goto ap
c6:
	if base.I32_wrap_i64(u) != 5 {
		goto do
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if gd == 0 {
		goto c
	}
	nd = 0
	ne = *(*int32)(unsafe.Add(a, _consts[81]))
	nf = *(*int32)(unsafe.Add(a, uint32(e+ne+aU*24)+8))
	a0 = e + 17 + nf
	ce = nd
dp:
	ng = *(*int32)(unsafe.Add(a, uint32(a0+-5)))
	if ng != J {
		goto dq
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if nh&255 == 5 {
		am = ce
		goto ao
	}
dq:
	ge = ce + 1
	if gd != ge {
		a0 = a0 + 12
		ce = ge
		goto dp
	}
	goto c
o:
	if L == 0 {
		goto c
	}
	nc = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Q = base.F64_add(base.F64_div(base.F64_convert_i32_s(L-nc), float64(20)), float64(1))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	ch = base.I32_trunc_sat_f64_s(Q)
	goto ap
c7:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if fV&8 != 0 {
		goto dr
	}
	if b4 < 1 {
		goto c
	}
	aj = ai
ds:
	b5 = e + aj
	mY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if mY != c {
		goto dt
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	if fW == J {
		L = aj
		goto o
	}
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(b5+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fW)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dh
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jL
	mZ = Fn3787(m, b+368, b+352)
	a = m.M
	if mZ != 0 {
		L = aj
		goto o
	}
dt:
	fX = aj + 20
	if fX < fS {
		aj = fX
		goto ds
	}
	goto c
dr:
	if fV&32 == 0 {
		goto du
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jN
	fY = b + 1696
	m0 = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[1]))
	oh = *(*float64)(unsafe.Add(a, uint32(b+416)))
	aW = fZ + base.I32_trunc_sat_f64_u(oh)
	m1 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	b6 = fZ + m1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+19)))
	aX = b7 & 31
	f0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	f1 = int32(1) << (uint(b7) % 32)
	if f1 < 16 {
		aY = m0
		goto ar
	}
	if 15 < uint32(aX) {
		goto dv
	}
	aq = base.F64_convert_i32_u(int32(5) << (uint(aX) % 32))
dw:
	if base.F64_gt(aq, float64(-2.147483649e+09)) == 0 {
		goto as
	}
	if base.F64_lt(aq, float64(2.147483648e+09)) == 0 {
		goto as
	}
	aY = base.I32_trunc_sat_f64_s(aq)
ar:
	b8 = int32(int64(b6) + int64(int32(20)<<(uint(b7)%32)))
	if aY == 0 {
		goto dx
	}
	base.MemoryFill(m, b8, int32(0), aY)
dx:
	if f0 < 1 {
		goto dy
	}
	aZ = 0
dz:
	m3 = *(*int32)(unsafe.Add(a, uint32(b6+aZ*20)))
	f2 = m3
dA:
	ak = f2 & int32(int64(int32(2)<<(uint(aX)%32))+int64(int32(-1)))
	if f1 < 32769 {
		goto dB
	}
	f3 = 2
	f4 = b8 + int32(uint32(ak)>>(uint(f3)%32))*20 + ak<<(uint(f3)%32)&12
	m4 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if m4 != 0 {
		goto at
	}
	f5 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(f4))) = f5
	b9 = f5
dC:
	if b9 != f0 {
		aZ = b9
		goto dz
	}
dy:
	di = 0
	*(*int64)(unsafe.Add(a, uint32(fY))) = di
	*(*int64)(unsafe.Add(a, uint32(fY)+8)) = di
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	m7 = m6 & 223
	*(*uint8)(unsafe.Add(a, uint32(aW)+4)) = uint8(m7)
du:
	f8 = e + ai
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+19)))
	f9 = int32(int64(f8) + int64(int32(20)<<(uint(ca)%32)))
	ga = c
dD:
	al = ga & int32(int64(int32(2)<<(uint(ca)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ca)%32) < 32769 {
		goto dE
	}
	gb = 2
	m8 = *(*int32)(unsafe.Add(a, uint32(f9+int32(uint32(al)>>(uint(gb)%32))*20+al<<(uint(gb)%32)&12)))
	cb = m8
dF:
	if cb == 0 {
		goto c
	}
	cc = ai + -20 + cb*20
	cd = e + cc
	na = *(*int32)(unsafe.Add(a, uint32(cd)))
	if na != c {
		goto dG
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if gc == J {
		L = cc
		goto o
	}
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(gc)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dj
	jO = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jP
	nb = Fn3787(m, b+400, b+384)
	a = m.M
	if nb != 0 {
		L = cc
		goto o
	}
dG:
	ga = al + 1
	goto dD
as:
	m2 = Fn3683(m, aq)
	a = m.M
	aY = m2
	goto ar
dv:
	aq = base.F64_convert_i32_s(int32(10) << (uint(aX) % 32))
	goto dw
dH:
	f7 = aZ + 1
	*(*uint16)(unsafe.Add(a, uint32(f6))) = uint16(f7)
	b9 = f7
	goto dC
at:
	f2 = ak + 1
	goto dA
dB:
	f6 = b8 + ak>>3*20 + ak<<1&14
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	if m5 == 0 {
		goto dH
	}
	goto at
dE:
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(f9+al>>3*20+al<<1&14))))
	cb = m9
	goto dF
do:
	if aU == 1 {
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, _consts[81]))
	gg = aU * 24
	gh = gf + gg
	gi = e + gh
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(gi)+6)))
	if 11 < uint32(a1) {
		goto dI
	}
	if a1 == 0 {
		goto c
	}
	ni = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	cf = e + ni + 8
	cg = 0
dJ:
	nj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if nj == c {
		goto dK
	}
	gj = cg + 1
	if a1 != gj {
		cf = cf + 12
		cg = gj
		goto dJ
	}
	goto c
au:
	nl = *(*int32)(unsafe.Add(a, uint32(e+gl+gg)+8))
	gm = e + nl + a2*12
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	if gn == J {
		ci = a2
		goto x
	}
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(gm+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(gn)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dk
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jR
	nm = Fn3787(m, b+448, b+432)
	a = m.M
	if nm == 0 {
		goto c
	}
	ci = a2
	goto x
dK:
	a2 = cg + 1
	gl = gf
	goto au
dI:
	gk = Fn2050(m, gh, a1, c)
	a = m.M
	if gk == 0 {
		goto c
	}
	nk = *(*int32)(unsafe.Add(a, _consts[81]))
	a2 = gk
	gl = nk
	goto au
dk:
	gp = -2147483648
	goto dl
dm:
	gq = 0
	goto dn
al:
	oi = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	gs = e + base.I32_trunc_sat_f64_u(oi)
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(gs)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jX
	nq = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(nq)
	goto am
da:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jW
	Fn1767(m, b+1696, b+272)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if np == 7 {
		goto al
	}
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dm
	goto am
an:
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	gu = base.I32_trunc_sat_f64_u(gV)
	if gu == b3 {
		goto j
	}
	gv = 0
	if base.B2i32(bj == 7)&base.B2i32(gu == gv) == gv {
		dg = bj
		cs = gV
		goto c5
	}
	goto j
db:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ka
	Fn1767(m, b+1696, b+192)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bi
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kb
	if bi == 0 {
		goto j
	}
	bj = bi
	goto an
dg:
	if gz&8 != 0 {
		goto j
	}
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ko
	goto b
dc:
	gx = e + nt + cj*24 + 8
	goto dd
de:
	gy = 12
	goto df
dh:
	gB = am<<3 + am&-8 + 8
	goto di
dj:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(gC)
	dn = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dn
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
	Fn2464(m, b+1696, b+336, b+320, b+304)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = km
	goto b
ab:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kB
	nE = Fn1532(m, b+128, b+112, c, 14)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	an = nE
	goto Z
aa:
	nC = *(*int32)(unsafe.Add(a, _consts[1]))
	ol = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nC+base.I32_trunc_sat_f64_u(ol))+4)))
	a6 = base.F64_convert_i32_u(nD & 1)
	goto w
cm:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kv
	Fn1767(m, b+1680, b+144)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if nB != 7 {
		goto ab
	}
	goto aa
cn:
	if base.B2i32(dp == 0) != 0 {
		a6 = base.F64_convert_i32_u(int32(1))
		goto w
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kt
	nz = Fn3680(m, b+160)
	a = m.M
	a6 = base.F64_convert_i32_u(base.B2i32(nz == 0))
	goto w
cg:
	gH = ck + gF
	gI = an << 3
	*(*float64)(unsafe.Add(a, uint32(gH+gI+an&-8+8))) = gY
	*(*uint8)(unsafe.Add(a, uint32(gH+an+gI&-64))) = uint8(bk)
	goto ch
av:
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(nH)
	goto g
cl:
	if q&8191 != 0 {
		goto g
	}
	goto av
ck:
	nP = 0
	nQ = *(*int32)(unsafe.Add(a, _consts[86]))
	cm = nQ + cl*12
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+2)))
	if nR&8 == nP {
		gO = cl
		goto dL
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	gO = nS
dL:
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	nU = base.I32_rem_u_s(q-gO<<13, nT)
	if nU == 0 {
		goto av
	}
	goto g
	goto g
}
func Fn3820(m *base.Module) int32 {
	return 34237504
}

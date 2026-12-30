package p36

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p35"
	"unsafe"
)

func Fn36(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dl, b, dm, dn, do, dp, s, o, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, p, dQ, v, w, x, dR, y, z, A, dS, dT, dU, dV, B int32
	var C, D, dW, dX, dY, dZ, d0, d1, d2, E, d3, F, d4, d5, G, d6 int32
	var d7, d8, H, I, J, d9, K, L, N, ea, O, P, Q, eb, R, S int32
	var T, ec, U, V, W, ed, X, Y, Z, ee, ef, a9, eg, ba, eh, ei int32
	var aa, ab, ac, ej, bb, ek, el, ad, ae, af, em, en, eo, ep, eq, er int32
	var es, bc, et, eu, ag, ah, ai, ev, aj, ak, al, ew, am, an, ao, ex int32
	var ap, aq, ar, ey, as, at, au, ez, av, aw, ax, eA, ay, az, aA, aB int32
	var eB, eC, eD, eE, eF, eG, aC, aD, aE, eH, aF, aG, aH, t, eI, eJ int32
	var eK, eL, aI, bd, be, j, e, bf, aJ, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, bg, k, f, bh, aK, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, aL, aM, aN, aO, e5, e6, e7, aP, aQ, aR, e8, e9, fa, fb, fc int32
	var fd, fe, bi, ff, fg, aS, aT, aU, fh, aV, aW, aX, fi, fj, fk, aY int32
	var aZ, a0 int32
	var c, fl, fm, fn, fo, fp, fq, a1, fr, bj, fs, ft, bk, bl, fu, fv int64
	var bm, bn, fw, fx, bo, bp, fy, fz, bq, br, fA, fB, bs, bt, fC, fD int64
	var bu, bv, fE, fF, bw, bx, fG, fH, by, bz, fI, fJ, bA, bB, fK, fL int64
	var bC, bD, fM, fN, bE, bF, fO, fP, bG, bH, fQ, fR, bI, bJ, fS, fT int64
	var bK, bL, fU, fV, bM, bN, fW, fX, bO, bP, fY, fZ, bQ, bR, f0, f1 int64
	var bS, bT, f2, f3, bU, bV, f4, f5, bW, bX, f6, f7, bY, bZ, f8, f9 int64
	var b0, b1, ga, gb, b2, gc, gd, q, b3, b4, b5, ge, gf, gg, gh, b6 int64
	var b7, gi, gj, gk, gl, gm, gn, gp, gq, a2, gr, gs, gt, b8, b9, gu int64
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, a3, gE, gF, gG, gH, gI, gJ int64
	var gK, a4, gL, gM, gN, gO, gP, gQ, gR, a5, gS, gT, gU, gV, gW, ca int64
	var gX, gY, cb, gZ, g0, cc, cd, g1, g2, ce, g3, g4, cf, g5, g6, cg int64
	var ch, g7, g8, g9, ci, ha, hb, hc, hd, he, hf, hg, hh, cj, ck, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, cl, cm, hu, hv, hw int64
	var hx, cn, co, hy, hz, hA, hB, cp, cq, hC, hD, hE, hF, cr, g, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, cs, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, ct, cu, cv, cw, h6, h7 int64
	var h8, h9, h, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, cx int64
	var cy, in, io, ip, iq, cz, cA, ir, is, it, iu, cB, cC, iv, iw, ix int64
	var iy, cD, cE, iz, iA, iB, iC, cF, cG, iD, iE, iF, iG, cH, cI, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, u, cJ, iR, iS, iT, iU, iV int64
	var iW, a6, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int64
	var jb, jc, jd, je, jf, jg, jh, cK, ji, jj, jk, cL, l, cM, cN, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB int64
	var jC, jD, jE, jF, jG, jH, jI, jJ, cO, jK, cP, n, cQ, cR, jL, jM int64
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, cS, ke, kf, cT, kg int64
	var kh, cU, ki, kj, cV, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, cW int64
	var cX, cY, cZ, ku, kv, kw, kx, i, ky, kz, kA, kB, kC, kD, kE, kF int64
	var kG, kH, kI, kJ, kK, kL, c0, c1, kM, kN, kO, kP, kQ, kR, a7, kS int64
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int64
	var r, k3, k4, k5, c2, c3, k6, c4, c5, c6, c7, c8, c9, k7, k8, k9 float64
	var da, la, lb, lc, ld, le, lf, lg, lh, db, li, lj, lk, ll, lm, ln float64
	var lo, lp, dc, a8, dd, de, df, dg, lq, lr, ls, dh, di, d, lt, lu float64
	var lv, lw, lx, dj, dk, ly float64
	_, _ = dq, dr
	dl = m.G0
	b = dl - 5872
	m.G0 = b
	if 33030144 <= uint32(b+3824) {
		goto v
	}
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dm-(b+3824)) < 131073 {
		goto v
	}
	Fn1427(m, b+3824)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
v:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
	fl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fm
	Fn3806(m, b+3792, b+2704, 86568, 1152512)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fq
	Fn3806(m, b+3600, b+2688, 86328, 1152584)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = a1
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = fr
	r = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	if a1 != 1 {
		goto am
	}
	if base.F64_eq(r, float64(31)) != 0 {
		goto w
	}
	if base.F64_eq(r, float64(24)) != 0 {
		goto x
	}
	if base.F64_eq(r, float64(9)) != 0 {
		goto y
	}
	if base.F64_ne(r, float64(10)) != 0 {
		goto h
	}
an:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kR
	Fn3806(m, b+3776, b+256, 84520, 1152800)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto b
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = a7
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = kS
	if 1 < uint64(a7+-1) {
		goto ao
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) != 1 {
		goto i
	}
z:
	fk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fk == 0 {
		goto ap
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kY
	aY = b + 224
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ < 6 {
		goto A
	}
	if aZ&2147483519 == 67 {
		goto A
	}
	ly = *(*float64)(unsafe.Add(a, uint32(aY)))
	if base.B2i32(aZ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ly) != 0) != 0 {
		a0 = aY
		goto aq
	}
A:
	a0 = b + 208
aq:
	kZ = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k0
a:
	m.G0 = b + 5872
	return
b:
	return
c:
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fh == 0 {
		goto ar
	}
	c0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c0
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c0
	kM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kN
	aV = b + 288
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aW < 6 {
		goto B
	}
	if aW&2147483519 == 67 {
		goto B
	}
	lx = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.B2i32(aW != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lx) != 0) != 0 {
		aX = aV
		goto as
	}
B:
	aX = b + 272
as:
	kO = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kP
	goto a
j:
	ks = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kt
	Fn3806(m, b+3600, b+448, 5712, 1154960)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto b
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cX
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cY
	cZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cW
	e9 = Fn3804(m, b+432, b+416)
	a = m.M
	if e9 != 0 {
		goto c
	}
	ku = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kv
	Fn3806(m, b+3600, b+400, 5712, 1155032)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto b
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = kx
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[1]))
	fd = Fn3674(m, fb, 6)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = fd + fe
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bi))) = fc + 233
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kB
	Fn36(m, b+3600, b+384, l2, b+368, b+352, b+336)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto b
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = kD
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fg == 0 {
		goto at
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kH
	aS = b + 320
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if aT < 6 {
		goto C
	}
	if aT&2147483519 == 67 {
		goto C
	}
	lw = *(*float64)(unsafe.Add(a, uint32(aS)))
	if base.B2i32(aT != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lw) != 0) != 0 {
		aU = aS
		goto au
	}
C:
	aU = b + 304
au:
	kI = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kJ
	goto a
D:
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cU
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kj
	cV = 4680680922826145792
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	Fn1710(m, b+3712, b+112, b+96)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e7 == 0 {
		goto av
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kn
	aP = b + 80
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ < 6 {
		goto E
	}
	if aQ&2147483519 == 67 {
		goto E
	}
	lv = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(aQ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lv) != 0) != 0 {
		aR = aP
		goto aw
	}
E:
	aR = b + 64
aw:
	ko = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kp
	goto a
d:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = kh
	goto D
F:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+3752))
	if aO < 6 {
		goto d
	}
	lu = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	if base.B2i32(aO == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lu) == 0) != 0 {
		goto d
	}
	if aO|128 == 195 {
		goto d
	}
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cS
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kf
	cT = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cS
	Fn1765(m, b+3728, b+144, b+128)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto b
	}
	goto D
G:
	t = base.I32_wrap_i64(q)
	if t != 72 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	eI = *(*int32)(unsafe.Add(a, _consts[2]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+p)))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(eJ)
	aI = b + 3776
H:
	ls = *(*float64)(unsafe.Add(a, uint32(aI)))
	dh = base.F64_convert_i32_u(p)
	bd = t & -129
	di = ls
ay:
	d = base.F64_add(di, float64(-1))
	if base.F64_ge(d, float64(0)) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = d
	if t != 72 {
		goto az
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto I
	}
	j = base.I32_trunc_sat_f64_u(d)
aA:
	if 2147483646 < uint32(j) {
		goto J
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto J
	}
	e = b + 3744
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = bf + p
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(eM) <= uint32(j) {
		goto aB
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(j) < uint32(eN) {
		goto aC
	}
aB:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cL
	*(*int64)(unsafe.Add(a, uint32(e))) = cL
e:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+3752))
	if eP != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = dh
	cN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cN
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jl
	Fn2157(m, b+3600, b+640, j)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto b
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = jn
aD:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jp
k:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jJ
	Fn3806(m, b+3600, b+624, 368, 1154816)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cO
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = jK
	if cO&4294967167 != 67 {
		di = d
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = d
	if t != 72 {
		goto aE
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto K
	}
	k = base.I32_trunc_sat_f64_u(d)
aF:
	if 2147483646 < uint32(k) {
		goto L
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto L
	}
	f = b + 3696
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = bh + p
	eV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(eV) <= uint32(k) {
		goto aG
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(k) < uint32(eW) {
		goto aH
	}
aG:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(f))) = cP
f:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+3704))
	if eY != 0 {
		goto aI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = dh
	cR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cR
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jL
	Fn2157(m, b+3600, b+512, k)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto b
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = jN
aI:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = jP
l:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j3
	Fn3806(m, b+3600, b+496, 368, 1154888)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto b
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = j5
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e4 == 0 {
		goto aJ
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j9
	aL = b + 480
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if aM < 6 {
		goto M
	}
	if aM&2147483519 == 67 {
		goto M
	}
	lt = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(aM != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lt) != 0) != 0 {
		aN = aL
		goto aK
	}
M:
	aN = b + 464
aK:
	ka = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kb
	goto a
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+3816))
	if aB != 33 {
		goto aL
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iM
	Fn1896(m, b+2816, b+976)
	a = m.M
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iO
	eB = Fn3786(m, b+960, 26696, 8)
	a = m.M
	a8 = base.F64_convert_i32_s(eB)
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = a8
	if base.F64_eq(a8, float64(0)) != 0 {
		goto aN
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iQ
	Fn3806(m, b+3600, b+912, 84520, 1154600)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = u
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = u
	if 1 < uint64(u+-1) {
		goto aO
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) != 1 {
		goto m
	}
N:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = a6
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = iX
	if 1 < uint64(a6+-1) {
		goto aP
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) != 1 {
		goto n
	}
O:
	eG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eG == 0 {
		goto aQ
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i3
	aC = b + 848
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aD < 6 {
		goto P
	}
	if aD&2147483519 == 67 {
		goto P
	}
	lq = *(*float64)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(aD != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lq) != 0) != 0 {
		aE = aC
		goto aR
	}
P:
	aE = b + 832
aR:
	i4 = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i5
	goto a
aS:
	eA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eA == 0 {
		goto aT
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cH
	cI = 4680667178930798592
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cH
	iH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iI
	ay = b + 1136
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az < 6 {
		goto Q
	}
	if az&2147483519 == 67 {
		goto Q
	}
	lp = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(az != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lp) != 0) != 0 {
		aA = ay
		goto aU
	}
Q:
	aA = b + 1120
aU:
	iJ = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iK
	goto a
aV:
	ez = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ez == 0 {
		goto aW
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cF
	cG = 4684125143000154112
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cF
	iD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iE
	av = b + 1200
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if aw < 6 {
		goto R
	}
	if aw&2147483519 == 67 {
		goto R
	}
	lo = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.B2i32(aw != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lo) != 0) != 0 {
		ax = av
		goto aX
	}
R:
	ax = b + 1184
aX:
	iF = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iG
	goto a
aY:
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ey == 0 {
		goto aZ
	}
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cD
	cE = 4680664979907543040
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cD
	iz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iA
	as = b + 1264
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if at < 6 {
		goto S
	}
	if at&2147483519 == 67 {
		goto S
	}
	ln = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.B2i32(at != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ln) != 0) != 0 {
		au = as
		goto a0
	}
S:
	au = b + 1248
a0:
	iB = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iC
	goto a
a1:
	ex = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ex == 0 {
		goto a2
	}
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cB
	cC = 4680663880395915264
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cB
	iv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iw
	ap = b + 1328
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq < 6 {
		goto T
	}
	if aq&2147483519 == 67 {
		goto T
	}
	lm = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(aq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lm) != 0) != 0 {
		ar = ap
		goto a3
	}
T:
	ar = b + 1312
a3:
	ix = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iy
	goto a
a4:
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ew == 0 {
		goto a5
	}
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cz
	cA = 4684124593244340224
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cz
	ir = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = is
	am = b + 1392
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if an < 6 {
		goto U
	}
	if an&2147483519 == 67 {
		goto U
	}
	ll = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.B2i32(an != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ll) != 0) != 0 {
		ao = am
		goto a6
	}
U:
	ao = b + 1376
a6:
	it = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iu
	goto a
a7:
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ev == 0 {
		goto a8
	}
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cx
	cy = 4680661681372659712
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cx
	in = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = io
	aj = b + 1456
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if ak < 6 {
		goto V
	}
	if ak&2147483519 == 67 {
		goto V
	}
	lk = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.B2i32(ak != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lk) != 0) != 0 {
		al = aj
		goto a9
	}
V:
	al = b + 1440
a9:
	ip = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iq
	goto a
ba:
	h4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = h5
	Fn3806(m, b+3600, b+1648, 5712, 1154456)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cu
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = cv
	cw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ct
	en = Fn3804(m, b+1632, b+1616)
	a = m.M
	if en != 0 {
		goto c
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h7
	Fn3806(m, b+3600, b+1600, 5712, 1154528)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto b
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = h9
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	er = Fn3674(m, ep, 6)
	a = m.M
	es = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = er + es
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bc))) = eq + 233
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = h
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = id
	Fn36(m, b+3744, b+1584, l2, b+1568, b+1552, b+1536)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eu == 0 {
		goto bb
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ii
	ag = b + 1520
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ah < 6 {
		goto W
	}
	if ah&2147483519 == 67 {
		goto W
	}
	lj = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.B2i32(ah != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lj) != 0) != 0 {
		ai = ag
		goto bc
	}
W:
	ai = b + 1504
bc:
	ij = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ik
	goto a
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	ej = *(*int32)(unsafe.Add(a, _consts[2]))
	bb = ej + l2
	lh = *(*float64)(unsafe.Add(a, uint32(bb)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = lh
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cs
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cs
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hV
	ek = Fn3804(m, b+1744, b+1728)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 195
	if ek != 0 {
		goto be
	}
	db = float64(142152)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = db
	el = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if el == 0 {
		goto bg
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hZ
	ad = b + 1712
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if ae < 6 {
		goto X
	}
	if ae&2147483519 == 67 {
		goto X
	}
	li = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(ae != 7)|base.B2i32(base.I32_trunc_sat_f64_u(li) != 0) != 0 {
		af = ad
		goto bh
	}
X:
	af = b + 1696
bh:
	h0 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h1
	goto a
bi:
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = Fn3674(m, ee, 6)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = a9 + eg
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ba))) = ef + 231
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(a9)
	cr = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cr
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hI
	Fn355(m, b+3600, b+1872, l2, b+1856, b+1840, b+1824)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = hK
	ei = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ei == 0 {
		goto bj
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hO
	aa = b + 1808
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab < 6 {
		goto Y
	}
	if ab&2147483519 == 67 {
		goto Y
	}
	lg = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.B2i32(ab != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lg) != 0) != 0 {
		ac = aa
		goto bk
	}
Y:
	ac = b + 1792
bk:
	hP = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hQ
	goto a
bl:
	ed = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ed == 0 {
		goto bm
	}
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cp
	cq = 4684124043488526336
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cp
	hC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hD
	X = b + 1936
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y < 6 {
		goto Z
	}
	if Y&2147483519 == 67 {
		goto Z
	}
	lf = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lf) != 0) != 0 {
		Z = X
		goto bn
	}
Z:
	Z = b + 1920
bn:
	hE = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hF
	goto a
bo:
	ec = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ec == 0 {
		goto bp
	}
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cn
	co = 4684123768610619392
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cn
	hy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hz
	U = b + 2000
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if V < 6 {
		goto aa
	}
	if V&2147483519 == 67 {
		goto aa
	}
	le = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.B2i32(V != 7)|base.B2i32(base.I32_trunc_sat_f64_u(le) != 0) != 0 {
		W = U
		goto bq
	}
aa:
	W = b + 1984
bq:
	hA = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hB
	goto a
br:
	eb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eb == 0 {
		goto bs
	}
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cl
	cm = 4680677624291262464
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cl
	hu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hv
	R = b + 2064
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S < 6 {
		goto ab
	}
	if S&2147483519 == 67 {
		goto ab
	}
	ld = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.B2i32(S != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ld) != 0) != 0 {
		T = R
		goto bt
	}
ab:
	T = b + 2048
bt:
	hw = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hx
	goto a
o:
	ea = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ea == 0 {
		goto bu
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hp
	O = b + 2128
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if P < 6 {
		goto ac
	}
	if P&2147483519 == 67 {
		goto ac
	}
	lc = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.B2i32(P != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lc) != 0) != 0 {
		Q = O
		goto bv
	}
ac:
	Q = b + 2112
bv:
	hq = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr
	goto a
bw:
	d9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d9 == 0 {
		goto bx
	}
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cj
	ck = 4680660581861031936
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cj
	hi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hj
	K = b + 2256
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L < 6 {
		goto ad
	}
	if L&2147483519 == 67 {
		goto ad
	}
	lb = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lb) != 0) != 0 {
		N = K
		goto by
	}
ad:
	N = b + 2240
by:
	hk = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hl
	goto a
bz:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gz
	Fn3806(m, b+3776, b+2576, 86520, 1152872)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gD
	Fn3806(m, b+3760, b+2560, 84520, 1152944)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = a3
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = gE
	if 1 < uint64(a3+-1) {
		goto bA
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) != 1 {
		goto p
	}
ae:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = a4
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = gL
	if 1 < uint64(a4+-1) {
		goto bB
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	c7 = float64(0)
	if base.F64_gt(c6, c7)|base.F64_lt(c6, c7) != 1 {
		goto q
	}
af:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gR
	Fn3806(m, b+3712, b+2496, 84520, 1153088)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = a5
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = gS
	if 1 < uint64(a5+-1) {
		goto bC
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	c9 = float64(0)
	if base.F64_gt(c8, c9)|base.F64_lt(c8, c9) != 1 {
		goto r
	}
ag:
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d8 == 0 {
		goto bD
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hd
	H = b + 2320
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I < 6 {
		goto ah
	}
	if I&2147483519 == 67 {
		goto ah
	}
	la = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.B2i32(I != 7)|base.B2i32(base.I32_trunc_sat_f64_u(la) != 0) != 0 {
		J = H
		goto bE
	}
ah:
	J = b + 2304
bE:
	he = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hf
	goto a
bF:
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dV == 0 {
		goto bG
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = b8
	b9 = 4684122943976898560
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b8
	gu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gv
	B = b + 2640
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C < 6 {
		goto ai
	}
	if C&2147483519 == 67 {
		goto ai
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(k6) != 0) != 0 {
		D = B
		goto bH
	}
ai:
	D = b + 2624
bH:
	gw = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gx
	goto a
y:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gn
	Fn3806(m, b+3776, b+192, 86488, 1152656)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gq
	Fn3806(m, b+3760, b+176, 84520, 1152728)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = a2
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = gr
	if 1 < uint64(a2+-1) {
		goto bI
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) != 1 {
		goto s
	}
	goto F
x:
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dR == 0 {
		goto bJ
	}
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = b6
	b7 = 4684122394221084672
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	gi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gj
	y = b + 48
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z < 6 {
		goto aj
	}
	if z&2147483519 == 67 {
		goto aj
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(k5) != 0) != 0 {
		A = y
		goto bK
	}
aj:
	A = b + 32
bK:
	gk = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gl
	goto a
w:
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dQ == 0 {
		goto bL
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = b4
	b5 = 4680666079419170816
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	ge = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gf
	v = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w < 6 {
		goto ak
	}
	if w&2147483519 == 67 {
		goto ak
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(k4) != 0) != 0 {
		x = v
		goto bM
	}
ak:
	x = b
bM:
	gg = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gh
	goto a
h:
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bj
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ft
	bk = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bj
	ds = Fn3804(m, b+2672, b+2656)
	a = m.M
	if ds != 0 {
		goto bF
	}
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bl
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fv
	bm = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bl
	dt = Fn3804(m, b+2608, b+2592)
	a = m.M
	if dt != 0 {
		goto bz
	}
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bn
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fx
	bo = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bn
	du = Fn3804(m, b+2288, b+2272)
	a = m.M
	if du != 0 {
		goto bw
	}
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bp
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fz
	bq = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bp
	dv = Fn3804(m, b+2224, b+2208)
	a = m.M
	if dv != 0 {
		goto o
	}
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = br
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fB
	bs = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = br
	dw = Fn3804(m, b+2192, b+2176)
	a = m.M
	if dw != 0 {
		goto o
	}
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bt
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fD
	bu = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bt
	dx = Fn3804(m, b+2160, b+2144)
	a = m.M
	if dx != 0 {
		goto o
	}
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bv
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fF
	bw = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bv
	dy = Fn3804(m, b+2096, b+2080)
	a = m.M
	if dy != 0 {
		goto br
	}
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bx
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fH
	by = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bx
	dz = Fn3804(m, b+2032, b+2016)
	a = m.M
	if dz != 0 {
		goto bo
	}
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bz
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fJ
	bA = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bz
	dA = Fn3804(m, b+1968, b+1952)
	a = m.M
	if dA != 0 {
		goto bl
	}
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bB
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fL
	bC = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bB
	dB = Fn3804(m, b+1904, b+1888)
	a = m.M
	if dB != 0 {
		goto bi
	}
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bD
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fN
	bE = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bD
	dC = Fn3804(m, b+1776, b+1760)
	a = m.M
	if dC != 0 {
		goto bd
	}
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bF
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fP
	bG = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bF
	dD = Fn3804(m, b+1680, b+1664)
	a = m.M
	if dD != 0 {
		goto ba
	}
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bH
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fR
	bI = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bH
	dE = Fn3804(m, b+1488, b+1472)
	a = m.M
	if dE != 0 {
		goto a7
	}
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bJ
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fT
	bK = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bJ
	dF = Fn3804(m, b+1424, b+1408)
	a = m.M
	if dF != 0 {
		goto a4
	}
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bL
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fV
	bM = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bL
	dG = Fn3804(m, b+1360, b+1344)
	a = m.M
	if dG != 0 {
		goto a1
	}
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bN
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fX
	bO = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bN
	dH = Fn3804(m, b+1296, b+1280)
	a = m.M
	if dH != 0 {
		goto aY
	}
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bP
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fZ
	bQ = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bP
	dI = Fn3804(m, b+1232, b+1216)
	a = m.M
	if dI != 0 {
		goto aV
	}
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bR
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f1
	bS = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bR
	dJ = Fn3804(m, b+1168, b+1152)
	a = m.M
	if dJ != 0 {
		goto aS
	}
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bT
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f3
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bT
	dK = Fn3804(m, b+1104, b+1088)
	a = m.M
	if dK != 0 {
		goto g
	}
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bV
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f5
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bV
	dL = Fn3804(m, b+1072, b+1056)
	a = m.M
	if dL != 0 {
		goto g
	}
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bX
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f7
	bY = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bX
	dM = Fn3804(m, b+1040, b+1024)
	a = m.M
	if dM != 0 {
		goto g
	}
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bZ
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f9
	b0 = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bZ
	dN = Fn3804(m, b+1008, b+992)
	a = m.M
	if dN != 0 {
		goto g
	}
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = b1
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gb
	b2 = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b1
	dO = Fn3804(m, b+816, b+800)
	a = m.M
	if dO == 0 {
		goto c
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gd
	Fn3806(m, b+3600, b+784, 88368, 1154744)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = q
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = b3
	if q == 0 {
		goto j
	}
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	p = base.I32_trunc_sat_f64_u(k3)
	if q != 7 {
		goto G
	}
	if p != 0 {
		goto G
	}
	goto j
am:
	s = base.I32_trunc_sat_f64_u(r)
	o = base.I32_wrap_i64(a1)
	dq = base.B2i32(o != 1)
	if o != 1 {
		goto bN
	}
	if s == 31 {
		goto w
	}
bN:
	if o != 1 {
		goto bO
	}
	if s == 24 {
		goto x
	}
bO:
	dr = base.B2i32(o != 1)
	if o != 1 {
		goto bP
	}
	if s == 9 {
		goto y
	}
bP:
	if o != 1 {
		goto h
	}
	if s == 10 {
		goto an
	}
	goto h
bL:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680666079419170816
	goto a
bJ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4684122394221084672
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = 4680678723802890240
	goto d
bI:
	if a2 == 0 {
		goto s
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gt
	dU = Fn3680(m, b+160)
	a = m.M
	if dU != 0 {
		goto F
	}
	goto s
bG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4684122943976898560
	goto a
p:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gI
	Fn3806(m, b+3728, b+2528, 368, 1153016)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto b
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = gK
	goto ae
bA:
	if a3 == 0 {
		goto p
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gG
	dY = Fn3680(m, b+2544)
	a = m.M
	if dY != 0 {
		goto ae
	}
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 0
	goto af
bB:
	if a4 == 0 {
		goto q
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gN
	d0 = Fn3680(m, b+2512)
	a = m.M
	if d0 != 0 {
		goto af
	}
	goto q
r:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gW
	E = 0
	d3 = Fn3786(m, b+2464, E, E)
	a = m.M
	if d3 == E {
		goto bQ
	}
	ci = 195
	da = float64(86552)
bR:
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = da
	goto ag
bC:
	if a5 == 0 {
		goto r
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gU
	d2 = Fn3680(m, b+2480)
	a = m.M
	if d2 != 0 {
		goto ag
	}
	goto r
bQ:
	F = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if F < 6 {
		goto t
	}
	k7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(k7) == 0) != 0 {
		goto t
	}
	if F|128 == 195 {
		goto t
	}
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ca
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gY
	cb = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ca
	Fn1765(m, b+3680, b+2448, b+2432)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
bS:
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cc
	cd = 4680683121849401344
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cc
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g2
	Fn1710(m, b+3664, b+2416, b+2400)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if G < 6 {
		goto u
	}
	k8 = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(k8) == 0) != 0 {
		goto u
	}
	if G|128 == 195 {
		goto u
	}
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ce
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = g4
	cf = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ce
	Fn1765(m, b+3648, b+2384, b+2368)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
bT:
	cg = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cg
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ch
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ch
	Fn1710(m, b+3600, b+2352, b+2336)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	ci = g9
	da = k9
	goto bR
t:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = g0
	goto bS
u:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = g6
	goto bT
bD:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hh
	goto a
bx:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680660581861031936
	goto a
bu:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ht
	goto a
bs:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680677624291262464
	goto a
bp:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4684123768610619392
	goto a
bm:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4684124043488526336
	goto a
bj:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hS
	goto a
be:
	db = float64(86240)
	goto bf
bg:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h3
	goto a
bb:
	il = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(l0))) = im
	goto a
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680661681372659712
	goto a
a5:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4684124593244340224
	goto a
a2:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680663880395915264
	goto a
aZ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680664979907543040
	goto a
aW:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4684125143000154112
	goto a
aT:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680667178930798592
	goto a
aL:
	if aB == 6 {
		goto bU
	}
	dc = float64(0)
bV:
	a8 = dc
	goto aM
bU:
	dc = float64(1)
	goto bV
aN:
	if aB&-129 != 67 {
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eH == 0 {
		goto bW
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jb
	aF = b + 944
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if aG < 6 {
		goto al
	}
	if aG&2147483519 == 67 {
		goto al
	}
	lr = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.B2i32(aG != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lr) != 0) != 0 {
		aH = aF
		goto bX
	}
al:
	aH = b + 928
bX:
	jc = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jd
	goto a
m:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iU
	Fn3806(m, b+3728, b+880, 368, 1154672)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = iW
	goto N
aO:
	if u == 0 {
		goto m
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iS
	eD = Fn3680(m, b+896)
	a = m.M
	if eD != 0 {
		goto N
	}
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 0
	goto O
aP:
	if a6 == 0 {
		goto n
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iZ
	eF = Fn3680(m, b+864)
	a = m.M
	if eF != 0 {
		goto O
	}
	goto n
aQ:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i7
	goto a
bW:
	je = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jf
	goto a
ax:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jh
	Fn2465(m, b+3600, b+768)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto b
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cK
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ji
	if cK == 1 {
		aI = b + 3776
		goto H
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jk
	Fn1523(m, b+3600, b+752)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto b
	}
	aI = b + 3600
	goto H
az:
	if bd != 67 {
		goto bY
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jz
	Fn1679(m, b+3600, b+704, b+688)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jB
	goto k
I:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bZ
	}
	be = 0
b0:
	j = be
	goto aA
bZ:
	be = -1
	goto b0
J:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jt
	Fn2471(m, b+3600, b+672, b+656)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto b
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jv
	goto k
aC:
	eO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	l = *(*int64)(unsafe.Add(a, uint32(bf+eO+j<<3)))
	if l == 0 {
		cM = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = cM
		*(*int64)(unsafe.Add(a, uint32(e))) = cM
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = l
		goto e
	}
	if l&4398046511104 != 0 {
		Fn3675(m, e, l)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
bY:
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jF
	Fn2471(m, b+3600, b+736, b+720)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto b
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jH
	goto k
aE:
	if bd != 67 {
		goto b1
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jX
	Fn1679(m, b+3712, b+576, b+560)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto b
	}
	goto l
K:
	if base.F64_gt(d, float64(0)) != 0 {
		goto b2
	}
	bg = 0
b3:
	k = bg
	goto aF
b2:
	bg = -1
	goto b3
L:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jT
	Fn2471(m, b+3712, b+544, b+528)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto b
	}
	goto l
aH:
	eX = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	n = *(*int64)(unsafe.Add(a, uint32(bh+eX+k<<3)))
	if n == 0 {
		cQ = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = cQ
		*(*int64)(unsafe.Add(a, uint32(f))) = cQ
		goto f
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = n
		goto f
	}
	if n&4398046511104 != 0 {
		Fn3675(m, f, n)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
b1:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j1
	Fn2471(m, b+3712, b+608, b+592)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto b
	}
	goto l
aJ:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kd
	goto a
av:
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kr
	goto a
at:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kL
	goto a
ar:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = 4680678723802890240
	goto z
ao:
	if a7 == 0 {
		goto i
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kU
	fj = Fn3680(m, b+240)
	a = m.M
	if fj != 0 {
		goto z
	}
	goto i
ap:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k2
	goto a
}
func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var cD, b, cE, cF, J, d, v, cG, cH, cI, cJ, K, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, X int32
	var c3, c4, aw, B, ax, L, c5, c6, c7, c8, c9, da, N, db, dc, dd int32
	var de, df, dg, dh, ay, Y, O, Z, di, az, aa, ab, i, j, ac, ad int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var ae, dz, dA, dB, dC, dD, dE, dF, aA, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, w, dO, e, aB, aC, dP, af, dQ, aD, aE, aF, l, dR, dS, dT int32
	var dU, dV, dW, dX, aG, dY, aH, P, dZ, d0, d1, aI, ag, g, d2, d3 int32
	var d4, aJ, aK, aL, ah, Q, d5, d6, d7, C, R, aM, d8, aN, n, d9 int32
	var ea, eb, ec, ed, aO, ee, aP, S, ef, eg, eh, ei, ej, ek, el, em int32
	var en, aQ, o, eo, ep, eq, er, es, et, eu, ev, ai, aj, ak, ew, ex int32
	var ey, ez, eA, al, eB, eC, eD, eE int32
	var c, eF, eG, eH, eI, eJ, eK, T, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, aR, aS, am, aT, eX, eY, aU, eZ, e0, aV, aW, aX int64
	var aY, aZ, a0, e1, e2, e3, e4, a1, a2, a3, a4, a5, a6, e5, e6, e7 int64
	var e8, e9, fa, a7, a8, a9, ba, fb, fc, fd, fe, ff, fg, bb, fh, fi int64
	var bc, bd, fj, fk, be, bf, U, bg, fl, fm, fn, fo, an, fp, fq, fr int64
	var fs, ft, fu, bh, bi, fv, fw, fx, bj, fy, fz, fA, fB, fC, fD, fE int64
	var fF, bk, fG, bl, bm, fH, fI, fJ, fK, fL, fM, bn, bo, fN, fO, bp int64
	var fP, bq, fQ, fR, fS, fT, fU, fV, fW, x, p, br, bs, fX, fY, fZ int64
	var f0, f1, f2, bt, f3, f4, f5, f6, bu, f7, f8, bv, f9, ga, bw, bx int64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, by, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, bz, bA, gv, gw, gx, gy, gz, gA, gB, gC, bB, gD int64
	var gE, gF, gG, ao, gH, gI, gJ, gK, gL, ap, gM, gN, gO, gP, gQ, D int64
	var gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, E, bC, g4 int64
	var g5, g6, g7, q, g8, aq, bD, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ar, bE, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, r, hI, hJ, hK int64
	var hL, hM, hN, hO, hP, k, bF, hQ, hR, hS, bG, s, hT, hU, hV, hW int64
	var hX, hY, bH, bI, hZ, bJ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int64
	var ir, is, it, iu, iv, iw, ix, iy, iz, bK, bL, iA, iB, bM, bN, iC int64
	var iD, bO, bP, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, bQ int64
	var bR, t, iQ, iR, iS, iT, iU, iV, bS, bT, iW, bU, iX, iY, iZ, i0 int64
	var i1, bV, bW, i2, bX, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, bY int64
	var bZ, jd, je, jf, jg, b0, b1, jh, ji, b2, jj, jk, b3, jl, jm, b4 int64
	var jn, jo, b5, f, jp, jq, jr, js int64
	var as, F, jt, ju, jv, b6, b7, b8, b9, ca, cb, at, cc, jw, cd, G float64
	var ce, cf, cg, jx, jy, jz, ch, y, jA, ci, cj, jB, ck, cl, jC, cm float64
	var cn, au, co, cp, cq, cr, cs, ct, cu, cv, jD, cw, V, cx, H, jE float64
	var jF, cy, jG, I, jH, cz, jI, av, jJ, u, cA, jK, W, h, z, jL float64
	var cB, jM, A, jN, cC, jO, jP, jQ float64
	_, _ = c7, de
	cD = m.G0
	b = cD - 4832
	m.G0 = b
	if 33030144 <= uint32(b+2768) {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cE-(b+2768)) < 131073 {
		goto z
	}
	Fn1427(m, b+2768)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
z:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	as = *(*float64)(unsafe.Add(a, uint32(l4)))
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	J = base.I32_wrap_i64(eF)
	switch J {
	case 0:
		goto ac
	default:
	case 7:
		goto ad
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = F
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	v = d + l1
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(v)+736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = eG
	jt = *(*float64)(unsafe.Add(a, uint32(v)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = jt
	Fn1511(m, b+2720, 2)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eK
	Fn3806(m, b+2672, b+1904, 85032, 1104488)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = T
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eQ
	Fn2469(m, b+2688, b+1888, b+1872, b+1856, b+1840)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eS
	Fn3806(m, b+2752, b+1824, 87736, 1104560)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eW
	Fn3806(m, b+4816, b+1808, 88008, 1104632)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aR
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if am == 0 {
		goto B
	}
	ju = *(*float64)(unsafe.Add(a, uint32(l5)))
	K = base.I32_trunc_sat_f64_u(ju)
	if am != 7 {
		goto ae
	}
	if K == 0 {
		goto B
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = F
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(v)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aT
	jv = *(*float64)(unsafe.Add(a, uint32(v)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = jv
	if aT != 6 {
		goto af
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eY
	Fn1927(m, b+2352, b+1712)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(aU+-1) {
		goto ag
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto C
	}
D:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a9
	ba = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a7
	fb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fb
	Fn2464(m, b+4816, b+1600, b+1584, b+1568)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fe
ah:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fg
ai:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(bb+-1) {
		goto aj
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto E
	}
b:
	fs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ft
	Fn3806(m, b+4816, b+1440, 88000, 1104920)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = fu
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bh
	jw = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_wrap_i64(bh)|base.I32_trunc_sat_f64_u(jw) != 0 {
		goto ak
	}
	cd = float64(0)
al:
	G = cd
F:
	bi = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = G
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = fv
	ce = float64(0)
	if base.F64_gt(G, ce)|base.F64_lt(G, ce) != 1 {
		goto am
	}
	Fn272(m, b+2640, l1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
am:
	fw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fx
	Fn273(m, b+2752, l1, b+1424)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(bj+-1) {
		goto an
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) == 1 {
		goto G
	}
i:
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bp
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = fP
	aw = 0
	bq = bp & 4294967295
	if bq != 7 {
		N = aw
		goto j
	}
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	B = base.I32_trunc_sat_f64_u(jy)
	ax = d + B
	L = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+6)))
	if L == 0 {
		N = B
		goto j
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fR
	c5 = Fn1796(m, b+1280)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		N = B
		goto j
	}
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[2]))
	c9 = *(*int32)(unsafe.Add(a, _consts[5]))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c8+c9+L*24)+22)))
	if da == 0 {
		goto ao
	}
	N = B
j:
	fS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fT
	Fn1594(m, b+4816, b+1264)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fV
	jz = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	dc = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jz))))
	ay = aw
	Y = N
	O = 65536
	Z = dc
ap:
	di = *(*int32)(unsafe.Add(a, _consts[6]))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if Z == 0 {
		cA = ch
		goto aq
	}
	az = d + Y
	aa = d + K
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	ab = base.I32_wrap_i64(am)
	y = ch
	i = ay + d + 9
	x = fW
	j = 0
	ac = d
ar:
	if O != 65536 {
		goto as
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	ad = d + base.I32_trunc_sat_f64_u(jA)
	dj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(dj) <= uint32(j) {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(dk) <= uint32(j) {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	p = *(*int64)(unsafe.Add(a, uint32(ac+dl)))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
l:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fY
au:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(az)+6)))
	if O == do {
		goto f
	}
	if bq != 7 {
		goto av
	}
	dp = *(*int32)(unsafe.Add(a, _consts[6]))
	if dp == di {
		goto f
	}
av:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f2
	Fn1877(m, b+2240, b+1248, b+1232)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(bt+-1) {
		goto aw
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto f
	}
	u = y
	r = x
d:
	aI = j + 1
	if Z != aI {
		y = u
		i = i + 12
		x = r
		j = aI
		ac = ac + 8
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = r
	cA = u
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = cA
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	jK = *(*float64)(unsafe.Add(a, uint32(l7)))
	ag = base.I32_trunc_sat_f64_u(jK)
	g = d + ag
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	W = base.F64_add(base.F64_convert_i32_u(d2), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = W
	if base.F64_ne(W, float64(1)) != 0 {
		goto ax
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+2696))
	if d3 == 0 {
		goto ay
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hL
	Fn1559(m, b+4816, b+256, 90728, b+240, 1105712, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hN
H:
	iy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iz
	Fn3806(m, b+4816, b+224, 86568, 1105856)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bK
	iA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iB
	Fn3806(m, b+4816, b+208, 88432, 1105928)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bM
	iC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iD
	Fn3806(m, b+4816, b+192, 88496, 1106000)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bP
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	Fn1049(m, b+4816, l1, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bQ
	bR = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bQ
	jM = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(jM, base.F64_convert_i32_u(en)) == 0 {
		goto az
	}
	A = float64(2)
aA:
	if base.F64_gt(A, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto I
	}
	o = base.I32_trunc_sat_f64_u(A)
aB:
	if 2147483646 < uint32(o) {
		goto J
	}
	if base.F64_ne(A, base.F64_convert_i32_u(o)) != 0 {
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(eo) <= uint32(o) {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ep) <= uint32(o) {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+eq+o<<3)))
	if t == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(t) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
n:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bT
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iW
	if base.I32_wrap_i64(bT) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(ag)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iX
	Fn2157(m, b+4816, b+48, o)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iZ
aD:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = i1
aE:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	Fn276(m, b+4816, l1, b+32)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = i2
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	cC = base.F64_add(jN, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cC
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bX
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bX
	jO = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(jO, base.F64_convert_i32_u(eu)) != 0 {
		A = cC
		goto aA
	}
az:
	ev = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ev == 0 {
		goto aF
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i8
	ai = b + 16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj < 6 {
		goto K
	}
	if aj&2147483519 == 67 {
		goto K
	}
	jP = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(aj != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jP) != 0) != 0 {
		ak = ai
		goto aG
	}
K:
	ak = b
aG:
	i9 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
aH:
	m.G0 = b + 4832
	return
a:
	return
L:
	if J < 6 {
		goto o
	}
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(as) == 0) != 0 {
		goto o
	}
	if J|128 == 195 {
		goto o
	}
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bY
	bZ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bZ
	jd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bY
	Fn1765(m, b+2752, b+2112, b+2096)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
aI:
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = b0
	b1 = 4680961848047042560
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b0
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ji
	Fn1710(m, b+2736, b+2080, b+2064)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+2744))
	if al < 6 {
		goto p
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.B2i32(al == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jQ) == 0) != 0 {
		goto p
	}
	if al|128 == 195 {
		goto p
	}
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = b2
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jk
	b3 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b2
	Fn1765(m, b+2720, b+2048, b+2032)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
aJ:
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b4
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jo
	b5 = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b4
	Fn1710(m, b+2704, b+2016, b+2000)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = jq
	Fn1509(m, b+2432, b+1984, b+1968, b+1952, b+1936)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = js
	Fn3692(m, b+1920)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if base.I32_trunc_sat_f64_u(as) == 0 {
		goto L
	}
	goto A
ac:
	if base.I32_trunc_sat_f64_u(as) != 0 {
		goto A
	}
	goto L
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	Fn3694(m, 42, 85048)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a1
	Fn3806(m, b+2560, b+1792, 84024, 1670336)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a5
	a6 = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a3
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e7
	Fn2469(m, b+4816, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fa
	goto ai
C:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aV
	Fn3806(m, b+2608, b+1680, 84024, 1104704)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aX = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e3
	Fn2469(m, b+2704, b+1664, b+1648, b+1632, b+1616)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto ah
ag:
	if aU == 0 {
		goto D
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e0
	cK = Fn3680(m, b+1696)
	a = m.M
	if cK == 0 {
		goto D
	}
	goto C
E:
	bc = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bd
	fj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bd
	Fn1779(m, b+4816, b+1536, b+1520)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = be
	Fn3806(m, b+4816, b+1504, 3120, 1104776)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = U
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = U
	if 1 < uint64(U+-1) {
		goto aL
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto M
	}
	goto b
aj:
	if bb == 0 {
		goto b
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fi
	cQ = Fn3680(m, b+1552)
	a = m.M
	if cQ == 0 {
		goto b
	}
	goto E
M:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fo
	Fn3806(m, b+4816, b+1472, 90656, 1104848)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = an
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fp
	if 1 < uint64(an+-1) {
		goto aM
	}
	at = float64(0)
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if base.F64_gt(cc, at)|base.F64_lt(cc, at) != 1 {
		goto b
	}
	G = at
	goto F
aL:
	if U == 0 {
		goto b
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fm
	cT = Fn3680(m, b+1488)
	a = m.M
	if cT == 0 {
		goto b
	}
	goto M
aM:
	if an == 0 {
		goto b
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fr
	cV = Fn3680(m, b+1456)
	a = m.M
	if cV != 0 {
		G = float64(0)
		goto F
	}
	goto b
ak:
	cd = float64(1)
	goto al
G:
	fA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fB
	Fn3806(m, b+2736, b+1392, 87736, 1105424)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fD
	Fn271(m, b+4816, b, b+1376)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fF
	Fn3806(m, b+4816, b+1360, 87736, 1105496)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bk
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fG
	X = base.I32_wrap_i64(bk)
	if X < 6 {
		goto q
	}
	jx = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.B2i32(X == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jx) == 0) != 0 {
		goto q
	}
	if X|128 == 195 {
		goto q
	}
	bl = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bm
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bm
	Fn1765(m, b+4816, b+1344, b+1328)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fK
aN:
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bn
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bn
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fO
	Fn1710(m, b+2656, b+1312, b+1296)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto i
an:
	if bj == 0 {
		goto i
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fz
	cZ = Fn3680(m, b+1408)
	a = m.M
	if cZ == 0 {
		goto i
	}
	goto G
q:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fM
	goto aN
ao:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	dg = *(*int32)(unsafe.Add(a, _consts[5]))
	dh = *(*int32)(unsafe.Add(a, uint32(df+dg+L*24)+8))
	ay = dh + 8
	Y = B
	O = L
	Z = dd
	goto ap
k:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bs
	goto l
as:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if dm&4 == 0 {
		u = y
		r = x
		goto d
	}
	br = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	if br == 5 {
		u = y
		r = x
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = br
	dn = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(dn)
	goto au
at:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto l
f:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = f6
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(v)+352)))
	jB = *(*float64)(unsafe.Add(a, uint32(v)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bu
	if bu != 6 {
		goto aO
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f8
	Fn1927(m, b+2224, b+1120)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(bv+-1) {
		goto aP
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto N
	}
O:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bz
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gw = *(*int64)(unsafe.Add(a, uint32(l5)))
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gv
	Fn2464(m, b+4816, b+1008, b+992, b+976)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gA
aQ:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gC
aR:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(bB+-1) {
		goto aS
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cn = float64(0)
	ae = base.F64_gt(cm, cn) | base.F64_lt(cm, cn) ^ 1
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	au = base.F64_convert_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = au
	co = float64(0)
	if base.F64_gt(au, co)|base.F64_lt(au, co) != 0 {
		goto aT
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gG
	dz = Fn3786(m, b+944, 87736, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_s(dz)
aT:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ao
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gH
	if 1 < uint64(ao+-1) {
		goto aU
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto r
	}
Q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ap
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gM
	if 1 < uint64(ap+-1) {
		goto aV
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) != 1 {
		goto s
	}
R:
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	D = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	dE = base.B2i32(1 < uint64(D+-1))
	if 1 < uint64(D+-1) {
		goto aW
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) != 1 {
		goto t
	}
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = D
	if dE == 0 {
		V = ct
		goto u
	}
	if D == 0 {
		goto v
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gY
	dI = Fn3680(m, b+848)
	a = m.M
	if dI == 0 {
		goto v
	}
e:
	u = F
	r = 37
	goto d
aw:
	if bt == 0 {
		u = y
		r = x
		goto d
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f4
	dr = Fn3680(m, b+1216)
	a = m.M
	if dr == 0 {
		u = y
		r = x
		goto d
	}
	goto f
aO:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gk
	Fn3806(m, b+4816, b+1200, 84024, 1670480)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = jC
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = by
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gs
	Fn2469(m, b+4816, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gu
	goto aR
N:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bw
	Fn3806(m, b+2544, b+1088, 84024, 1105568)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gg = *(*int64)(unsafe.Add(a, uint32(l5)))
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gf
	Fn2469(m, b+2592, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aQ
aP:
	if bv == 0 {
		goto O
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ga
	ds = Fn3680(m, b+1104)
	a = m.M
	if ds == 0 {
		goto O
	}
	goto N
aS:
	if base.B2i32(bB == 0) != 0 {
		ae = 1
		goto P
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gE
	dy = Fn3680(m, b+960)
	a = m.M
	ae = base.B2i32(dy == 0)
	goto P
r:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gL
	dB = Fn3786(m, b+912, 90696, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_s(dB)
	goto Q
aU:
	if ao == 0 {
		goto r
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gJ
	dA = Fn3680(m, b+928)
	a = m.M
	if dA != 0 {
		goto Q
	}
	goto r
s:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gQ
	dD = Fn3786(m, b+880, 90712, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_s(dD)
	goto R
aV:
	if ap == 0 {
		goto s
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gO
	dC = Fn3680(m, b+896)
	a = m.M
	if dC != 0 {
		goto R
	}
	goto s
v:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = g0
	g1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2584)))
	H = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if ab == 72 {
		goto aY
	}
	if ab != 7 {
		goto aZ
	}
	if Y != K {
		goto c
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(az)+6)))
	if O != dJ {
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if dK != base.I32_trunc_sat_f64_u(jE) {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dL != dM {
		goto c
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if dN&1 != 0 {
		goto c
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g3
	w = b + 2512
	dO = m.G0
	e = dO - 48
	m.G0 = e
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	jF = *(*float64)(unsafe.Add(a, uint32(b+752)))
	aC = aB + base.I32_trunc_sat_f64_u(jF)
	dP = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	af = aB + dP
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+6)))
	if dQ != 0 {
		goto a0
	}
	aD = af + j*20
	cy = *(*float64)(unsafe.Add(a, uint32(aD)+8))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+17)))
	if E != 58 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = cy
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = E
	bC = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bC
	*(*int64)(unsafe.Add(a, uint32(e))) = bC
	Fn3784(m, e+32, e)
	a = m.M
	g4 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(w))) = g5
S:
	m.G0 = e + 48
a2:
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2536)))
	if g1 != 1 {
		goto a3
	}
	aG = base.I32_wrap_i64(bE)
	if aG == 72 {
		goto a4
	}
	if aG != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	Fn3694(m, 42, 85048)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cx = float64(0)
	if base.F64_gt(V, cx)|base.F64_lt(V, cx) == 1 {
		goto e
	}
	goto v
t:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gU
	aA = Fn3786(m, b+832, 88000, 3)
	a = m.M
	if aA != 0 {
		goto a6
	}
	V = base.F64_convert_i32_u(aA)
	goto u
aW:
	if D == 0 {
		goto t
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gS
	dF = Fn3680(m, b+864)
	a = m.M
	if dF != 0 {
		goto aX
	}
	goto t
a6:
	gV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gW
	Fn3806(m, b+2528, b+816, 88000, 1105640)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	jD = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if dH|base.I32_trunc_sat_f64_u(jD) != 0 {
		goto a7
	}
	cw = float64(1)
a8:
	V = cw
	goto u
a7:
	cw = float64(0)
	goto a8
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = av
	goto a2
g:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	jI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	av = jI
	ar = hn
	goto w
c:
	hj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hm
	Fn2471(m, b+4816, b+736, b+720)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto g
aZ:
	if ab&-129 != 67 {
		goto c
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if he != 1 {
		goto c
	}
	hf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hi
	Fn1679(m, b+4816, b+704, b+688)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto g
aY:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if g7 != 1 {
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_gt(I, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto T
	}
	l = base.I32_trunc_sat_f64_u(I)
a9:
	if 2147483646 < uint32(l) {
		goto U
	}
	if base.F64_ne(I, base.F64_convert_i32_u(l)) != 0 {
		goto U
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(dR) <= uint32(l) {
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(dS) <= uint32(l) {
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dT+l<<3)))
	if q == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(q) {
		goto ba
	}
	av = base.F64_reinterpret_i64(q)
	ar = 1
	goto w
a0:
	aE = j << 3
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(af+j+aE&-64))))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = g6
	jG = *(*float64)(unsafe.Add(a, uint32(af+aE+j&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(w))) = jG
	goto S
a1:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(w))) = cy
	goto S
T:
	if base.F64_gt(I, float64(0)) != 0 {
		goto bb
	}
	aF = 0
bc:
	l = aF
	goto a9
bb:
	aF = -1
	goto bc
U:
	ha = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hd
	Fn2471(m, b+4816, b+800, b+784)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto g
h:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(K)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bD
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g9
	Fn2157(m, b+4816, b+768, l)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto g
ba:
	if q&4398046511104 == 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	jH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	cz = jH
	aq = g8
be:
	if base.I32_wrap_i64(aq) != 0 {
		av = cz
		ar = aq
		goto w
	}
	goto h
bd:
	cz = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	aq = int64(uint64(q)>>43) & 255
	goto be
a3:
	if bE == 0 {
		goto aK
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hH
	Fn1764(m, b+4816, b+672, b+656, b+640)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto e
a5:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hB
	Fn1764(m, b+4816, b+560, b+544, b+528)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto e
a4:
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto V
	}
	P = base.I32_trunc_sat_f64_u(H)
bf:
	if 2147483646 < uint32(P) {
		goto W
	}
	if base.F64_ne(H, base.F64_convert_i32_u(P)) != 0 {
		goto W
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hp
	Fn3771(m, base.I32_trunc_sat_f64_u(jJ), P, b+576)
	a = m.M
	goto e
V:
	if base.F64_gt(H, float64(0)) != 0 {
		goto bg
	}
	aH = 0
bh:
	P = aH
	goto bf
bg:
	aH = -1
	goto bh
W:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hv
	Fn1764(m, b+4816, b+624, b+608, b+592)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto e
ay:
	Fn3694(m, 42, 85048)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn3694(m, 42, 85048)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if base.F64_gt(W, float64(1)) == 0 {
		goto H
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aK = 72
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[8]))))
	ah = aJ * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	if uint32(d5) <= uint32(Q) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9]))) = Q + aL
	d6 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(Q)>>4)))) = uint8(aK)
	C = Q
bk:
	R = d + C
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = C + 16
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = aM
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hP
	Fn3768(m, C, aM, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(C)
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = k
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hQ
	Fn1905(m, b+2624, b+496, b+480, b+464)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	h = float64(0)
bl:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hS
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = h
	z = base.F64_add(h, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = z
	if base.F64_gt(z, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto X
	}
	n = base.I32_trunc_sat_f64_u(z)
bm:
	if 2147483646 < uint32(n) {
		goto Y
	}
	if base.F64_ne(z, base.F64_convert_i32_u(n)) != 0 {
		goto Y
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(d9) <= uint32(n) {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ea) <= uint32(n) {
		goto x
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+eb+n<<3)))
	if s == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(s) {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = s
y:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bI
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hZ
	if base.I32_wrap_i64(bI) != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(ag)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bJ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h0
	Fn2157(m, b+4816, b+416, n)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = h2
bo:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h4
bp:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	if aO == 72 {
		goto bq
	}
	if aO != 0 {
		goto br
	}
	Fn3694(m, 42, 85048)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	d7 = Fn3696(m, aL, aK)
	a = m.M
	C = d7
	goto bk
bs:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+2696))
	if eh == 0 {
		goto bi
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iv
	Fn1559(m, b+4816, b+288, 90728, b+272, 1105784, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ix
	goto H
X:
	if base.F64_gt(z, float64(0)) != 0 {
		goto bt
	}
	aN = 0
bu:
	n = aN
	goto bm
bt:
	aN = -1
	goto bu
x:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bH
	goto y
Y:
	hT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hW
	Fn1759(m, b+4816, b+448, b+432)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hY
	goto bp
bn:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto y
Z:
	cB = base.F64_add(h, float64(1))
	if base.F64_lt(cB, W) != 0 {
		h = cB
		goto bl
	}
	goto bs
br:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ip
	Fn1764(m, b+4816, b+336, b+320, b+304)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ir
	goto Z
bq:
	jL = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	S = base.I32_trunc_sat_f64_u(h)
bv:
	if 2147483646 < uint32(S) {
		goto ab
	}
	if base.F64_ne(h, base.F64_convert_i32_u(S)) != 0 {
		goto ab
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h6
	Fn3771(m, base.I32_trunc_sat_f64_u(jL), S, b+352)
	a = m.M
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = h8
bw:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ij
	goto Z
aa:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bx
	}
	aP = 0
by:
	S = aP
	goto bv
bx:
	aP = -1
	goto by
ab:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ie
	Fn1764(m, b+4816, b+400, b+384, b+368)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ih
	goto bw
I:
	if base.F64_gt(A, float64(0)) != 0 {
		goto bz
	}
	aQ = 0
bA:
	o = aQ
	goto aB
bz:
	aQ = -1
	goto bA
m:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bS
	goto n
J:
	iQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iT
	Fn1759(m, b+4816, b+80, b+64)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iV
	goto aE
aC:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto n
aF:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jc
	goto aH
o:
	jf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jg
	goto aI
p:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jm
	goto aJ
}
func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cr, b, cs, ct, q, V, cu, cv, cw, cx, W, X, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, Y, cI, cJ, cK, cL, t, cM, cN, cO, cP int32
	var cQ, cR, Z, aa, cS, u, ab, ac, d, ad, v, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, r, e, c1, c2, c3, ae, c4, c5, af, c6, c7, c8, c9 int32
	var da, ag, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, ah, ai int32
	var dn, do, dp, dq, dr, aj, ds, dt, ak, al, du, dv, dw, dx, dy, am int32
	var an, dz, dA, dB, dC, dD, dE, dF, dG, ao, ap, dH, dI, dJ, dK, dL int32
	var aq, ar, dM, dN, dO, dP, dQ, as, at, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var c, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, au, av, eh, ei int64
	var ej, ek, aw, el, em, en, eo, ep, eq, er, es, et, eu, ax, ev, ew int64
	var ex, ey, ez, eA, ay, az, eB, eC, aA, aB, aC, aD, eD, eE, w, eF int64
	var eG, eH, aE, eI, eJ, aF, eK, eL, aG, aH, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, aI, aJ, eU, eV, eW, eX, x, y, aK, aL, eY, eZ, aM, aN int64
	var e0, e1, e2, e3, e4, e5, e6, e7, f, e8, e9, fa, fb, fc, fd, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, aO, aP, fq, aQ, fr int64
	var fs, ft, fu, fv, aR, fw, fx, aS, aT, fy, fz, fA, fB, fC, fD, aU int64
	var aV, aW, fE, fF, fG, aX, aY, aZ, fH, fI, fJ, fK, fL, fM, a0, a1 int64
	var a2, fN, fO, fP, a3, a4, fQ, fR, a5, a6, a7, fS, fT, fU, fV, fW int64
	var fX, a8, a9, ba, fY, fZ, f0, f1, f2, f3, f4, f5, f6, bb, bc, bd int64
	var f7, f8, f9, be, ga, gb, gc, gd, ge, gf, z, bf, gg, gh, gi, gj int64
	var gk, gl, gm, gn, bg, bh, bi, bj, gp, gq, gr, gs, A, bk, gt, gu int64
	var gv, gw, gx, gy, gz, g, bl, gA, gB, gC, gD, gE, gF, gG, gH, B int64
	var C, bm, bn, gI, gJ, gK, gL, gM, gN, bo, bp, gO, gP, gQ, j, bq int64
	var gR, gS, gT, gU, gV, gW, gX, gY, D, E, br, bs, gZ, g0, g1, g2 int64
	var g3, g4, bt, bu, g5, g6, g7, s, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, bv, bw, bx, by, hj, hk, hl, hm, hn, ho, hp, hq, bz int64
	var bA, bB, bC, hr, hs, ht, hu, F, G, hv, bD, hw, hx, hy, k, hz int64
	var hA, hB, hC, hD, hE, hF, hG, H, I, bE, bF, hH, hI, hJ, hK, J int64
	var K, hL, bG, hM, hN, hO, l, hP, hQ, hR, hS, bH, hT, hU, hV, hW int64
	var hX, hY, L, N, bI, bJ, hZ, h0, bK, h1, h2, h3, h4, h5, h6, O int64
	var P, bL, bM, h7, h8, bN, h9, ia, ib, ic, bO, bP, id, ie, ig, ih int64
	var ii, ij, ik, il, bQ, bR, bS, im, in, io, bT, ip, iq, ir, is, it int64
	var iu, bU, bV int64
	var iv, bW, bX, bY, bZ, b0, b1, iw, ix, b2, b3, h, iy, b4, b5, iz float64
	var iA, b6, b7, iB, iC, iD, iE, b8, b9, Q, ca, R, iF, iG, i, cb float64
	var cc, iH, iI, n, cd, ce, iJ, iK, S, cf, cg, T, ch, iL, iM, o float64
	var U, ci, iN, iO, p, cj, ck, cl, cm, cn, co, iP, cp, cq, iQ float64
	cr = m.G0
	b = cr - 4880
	m.G0 = b
	if 33030144 <= uint32(b+2800) {
		goto x
	}
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cs-(b+2800)) < 131073 {
		goto x
	}
	Fn1427(m, b+2800)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
x:
	c = 0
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
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	V = q + l1
y:
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d7
	Fn3806(m, b+4864, b+2128, 96928, 1651328)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if d8 != 1 {
		goto g
	}
	iv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.F64_ne(iv, float64(1)) != 0 {
		goto g
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ec
	Fn3806(m, b+2768, b+2112, 156192, 1651400)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ee
	Fn2480(m, b+2752, b+2096)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eg
	Fn2480(m, b+2576, b+2080)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	au = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	av = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if av != 1 {
		goto P
	}
	if au != 1 {
		goto h
	}
	if base.F64_eq(bW, bX) != 0 {
		goto i
	}
h:
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aw+-1) {
		goto Q
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l5)))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) != 1 {
		goto j
	}
b:
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iu
	Fn3806(m, b+4864, b+16, 161648, 1653920)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bV
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn483(m, l2, l1, b)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d5 != 7 {
		goto y
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(iQ) != 0 {
		goto y
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 4880
	return
a:
	return
i:
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ax+-1) {
		goto R
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) != 1 {
		goto k
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(l1)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1312)))
	h = *(*float64)(unsafe.Add(a, uint32(V)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = base.I64_extend_i32_u(u) & 255
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab != 72 {
		goto T
	}
	if u&255 != 1 {
		goto l
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto z
	}
	d = base.I32_trunc_sat_f64_u(h)
U:
	if 2147483646 < uint32(d) {
		goto A
	}
	if base.F64_ne(h, base.F64_convert_i32_u(d)) != 0 {
		goto A
	}
	iy = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = base.I32_trunc_sat_f64_u(iy)
	v = q + ad
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(cT) <= uint32(d) {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(cU) <= uint32(d) {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int64)(unsafe.Add(a, uint32(q+cV+d<<3)))
	if f == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(f) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
n:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aP
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fq
	if base.I32_wrap_i64(aP) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(ad)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aQ
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fr
	Fn2157(m, b+4864, b+1920, d)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ft
W:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fv
o:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(aR+-1) {
		goto X
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		goto p
	}
	goto b
P:
	W = base.I32_wrap_i64(au)
	X = base.I32_wrap_i64(av)
	if X&-129 != 67 {
		goto Y
	}
	if W&-129 == 67 {
		goto Z
	}
Y:
	if X != W {
		goto h
	}
	if base.I32_trunc_sat_f64_u(bW) != base.I32_trunc_sat_f64_u(bX) {
		goto h
	}
	goto i
Z:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ek
	cy = Fn3787(m, b+2064, b+2048)
	a = m.M
	if cy != 0 {
		goto i
	}
	goto h
j:
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	Fn3806(m, b+2736, b+80, 156192, 1651472)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eq
	cB = Fn3786(m, b+64, 217288, 5)
	a = m.M
	if cB == 0 {
		goto g
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = es
	Fn3806(m, b+2720, b+48, 86568, 1651544)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eu
	cD = Fn3786(m, b+32, 101752, 6)
	a = m.M
	if cD != 0 {
		goto b
	}
	goto g
Q:
	if aw == 0 {
		goto j
	}
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = em
	cz = Fn3680(m, b+96)
	a = m.M
	if cz != 0 {
		goto b
	}
	goto j
k:
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ey
	cF = Fn3786(m, b+416, 46760, 5)
	a = m.M
	if cF == 0 {
		goto B
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eA
	Fn3806(m, b+4864, b+400, 86568, 1651616)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	cH = Fn3786(m, b+384, 101752, 6)
	a = m.M
	if cH == 0 {
		goto B
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eC
	Y = 368
	Fn3806(m, b+4864, b+Y, Y, 1651688)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aB
	aC = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	Fn449(m, b+4864, b, b+352, b+336)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eE
	Fn3806(m, b+4864, b+320, 368, 1651760)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = w
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = eF
	if w == 0 {
		goto aa
	}
	if w != 7 {
		goto C
	}
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.I32_trunc_sat_f64_u(iw) != 0 {
		goto C
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
ab:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eT
	Fn3806(m, b+4864, b+224, 86568, 1651904)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	cP = Fn3786(m, b+208, 101752, 6)
	a = m.M
	if cP == 0 {
		goto b
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eX
	Fn3806(m, b+4864, b+192, 157944, 1651976)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = y
	aK = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eY
	Fn2464(m, b+2512, b+176, b+160, b+144)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if aN != 1 {
		goto ac
	}
	if aM != 1 {
		goto b
	}
	if base.F64_eq(b2, b3) != 0 {
		goto q
	}
	goto b
R:
	if ax == 0 {
		goto k
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ew
	cE = Fn3680(m, b+2032)
	a = m.M
	if cE != 0 {
		goto S
	}
	goto k
B:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e7
	goto f
C:
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eH
	Fn3806(m, b+2688, b+304, 368, 1651832)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+2696))
	if t < 6 {
		goto r
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ix) == 0) != 0 {
		goto r
	}
	if t|128 == 195 {
		goto r
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aE
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eJ
	aF = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn1765(m, b+2672, b+288, b+272)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
ad:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eN
	Fn1710(m, b+4864, b+256, b+240)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eP
	goto ab
r:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eL
	goto ad
q:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
	goto f
ac:
	Z = base.I32_wrap_i64(aM)
	aa = base.I32_wrap_i64(aN)
	if aa&-129 != 67 {
		goto ae
	}
	if Z&-129 == 67 {
		goto af
	}
ae:
	if aa != Z {
		goto b
	}
	if base.I32_trunc_sat_f64_u(b2) == base.I32_trunc_sat_f64_u(b3) {
		goto q
	}
	goto b
af:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e3
	cS = Fn3787(m, b+128, b+112)
	a = m.M
	if cS == 0 {
		goto b
	}
	goto q
m:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aO
	goto n
l:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fn
	Fn2471(m, b+4864, b+1984, b+1968)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fp
	goto o
T:
	if ab&-129 != 67 {
		goto l
	}
	if u&255 != 1 {
		goto l
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fh
	Fn1679(m, b+4864, b+2016, b+2000)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fj
	goto o
z:
	if base.F64_gt(h, float64(0)) != 0 {
		goto ag
	}
	ac = 0
ah:
	d = ac
	goto U
ag:
	ac = -1
	goto ah
A:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fb
	Fn2471(m, b+4864, b+1952, b+1936)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fd
	goto o
V:
	if f&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r|128 != 195 {
		goto e
	}
	iz = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = q + base.I32_trunc_sat_f64_u(iz)
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch c1 + -4 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	}
e:
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ih
	goto f
X:
	if aR == 0 {
		goto p
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fx
	c0 = Fn3680(m, b+1904)
	a = m.M
	if c0 != 0 {
		goto b
	}
	goto p
al:
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = il
	Fn3806(m, b+4864, b+496, 162000, 1652048)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	iP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = iP
	bQ = 4683365930221174784
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	im = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = in
	Fn2464(m, b+2400, b+480, b+464, b+448)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if 1 < uint64(bT+-1) {
		goto am
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto b
	}
D:
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = is
	goto f
an:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bO
	bP = 4684389025790820352
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bP
	id = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bO
	dZ = Fn3787(m, b+528, b+512)
	a = m.M
	if dZ != 0 {
		goto al
	}
	goto e
E:
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	by = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if by != 1 {
		goto ao
	}
	if bx != 1 {
		goto c
	}
	if base.F64_eq(cf, cg) != 0 {
		goto s
	}
c:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(bH+-1) {
		goto ap
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto F
	}
d:
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ic
	goto f
G:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hi
	Fn3806(m, b+4864, b+1776, 121856, 1653272)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bv
	goto E
t:
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hg
	goto f
aq:
	if aX == 0 {
		goto t
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = he
	dF = Fn3680(m, b+1200)
	a = m.M
	if dF != 0 {
		goto b
	}
	goto t
ar:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a6
	a7 = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = a7
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a6
	df = Fn3787(m, b+1184, b+1168)
	a = m.M
	if df == 0 {
		goto e
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fX
	Fn3806(m, b+4864, b+1152, 157944, 1652120)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = iD
	a8 = 4683094900604928000
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ba
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fZ
	Fn2464(m, b+2704, b+1136, b+1120, b+1104)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f2
	di = Fn3786(m, b+1088, 162120, 10)
	a = m.M
	if di == 0 {
		goto u
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f6
	Fn3806(m, b+4864, b+1072, 162000, 1652192)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = iE
	bb = 4685113878831431680
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bd
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f8
	Fn2464(m, b+2352, b+1056, b+1040, b+1024)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(be+-1) {
		goto as
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto b
	}
u:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gf
	Fn3806(m, b+4864, b+992, 121632, 1652264)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Q
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if bf != 1 {
		goto at
	}
	if z != 1 {
		goto b
	}
	if base.F64_ne(ca, Q) != 0 {
		goto b
	}
H:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gn
	Fn3806(m, b+2640, b+944, 157944, 1652336)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bg = 4683056967453769728
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bj
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gp
	Fn2464(m, b+2608, b+928, b+912, b+896)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gs
	Fn3806(m, b+4864, b+880, 121080, 1652408)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	R = float64(0)
	A = 7
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if bk == 0 {
		i = R
		g = A
		goto v
	}
	if bk != 7 {
		goto au
	}
	iF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.I32_trunc_sat_f64_u(iF) == 0 {
		i = R
		g = A
		goto v
	}
au:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gu
	Fn3806(m, b+2592, b+864, 121080, 1652480)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gw
	aj = 0
	ds = Fn3786(m, b+848, aj, aj)
	a = m.M
	if ds != 0 {
		i = R
		g = A
		goto v
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gy
	Fn3806(m, b+4864, b+832, 121080, 1652552)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	iG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	i = iG
	g = gz
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = i
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if bl != 1 {
		goto av
	}
	if g != 1 {
		goto b
	}
	if base.F64_ne(cb, i) != 0 {
		goto b
	}
I:
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gH
	Fn3806(m, b+4864, b+784, 157944, 1652624)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = B
	bm = 4682578130139873280
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = B
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gI
	Fn2464(m, b+4864, b+768, b+752, b+736)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gN
	Fn3806(m, b+4864, b+720, 97600, 1652696)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	cc = float64(0)
	bo = 7
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if bp == 0 {
		n = cc
		j = bo
		goto J
	}
	if bp != 7 {
		goto aw
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.I32_trunc_sat_f64_u(iH) == 0 {
		n = cc
		j = bo
		goto J
	}
aw:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gP
	Fn3806(m, b+4864, b+704, 97600, 1652768)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	iI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	n = iI
	j = gQ
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = n
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if bq != 1 {
		goto ax
	}
	if j != 1 {
		goto b
	}
	if base.F64_ne(cd, n) != 0 {
		goto b
	}
K:
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gY
	Fn3806(m, b+4864, b+656, 157944, 1652840)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = D
	br = 4683117990349111296
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gZ
	Fn2464(m, b+4864, b+640, b+624, b+608)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g4
	Fn3806(m, b+4864, b+592, 121968, 1652912)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ce = float64(0)
	bt = 7
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if bu == 0 {
		S = ce
		s = bt
		goto L
	}
	if bu != 7 {
		goto ay
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.I32_trunc_sat_f64_u(iJ) == 0 {
		S = ce
		s = bt
		goto L
	}
ay:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g6
	Fn3806(m, b+4864, b+576, 121968, 1652984)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	iK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	S = iK
	s = g7
L:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = s
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ha
	dE = Fn3804(m, b+560, b+544)
	a = m.M
	if dE == 0 {
		goto b
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hc
	goto f
ak:
	if r != 195 {
		goto az
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ag = c9
aA:
	if ag != 115 {
		goto e
	}
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aY
	aZ = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aZ
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aY
	db = Fn3787(m, b+1888, b+1872)
	a = m.M
	if db == 0 {
		goto e
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fM
	Fn3806(m, b+4864, b+1856, 157944, 1653128)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = iB
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a1
	a2 = 4683110293767716864
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a0
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fO
	Fn2464(m, b+4864, b+1840, b+1824, b+1808)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a3
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fR
	Fn3806(m, b+4864, b+1792, 121856, 1653200)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if a5 == 0 {
		goto aB
	}
	if a5 != 7 {
		goto G
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.I32_trunc_sat_f64_u(iC) != 0 {
		goto G
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto E
aj:
	if r != 195 {
		goto aC
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	af = c4
aD:
	if af != 115 {
		goto e
	}
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aS
	aT = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aT
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aS
	c6 = Fn3787(m, b+1296, b+1280)
	a = m.M
	if c6 == 0 {
		goto e
	}
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fD
	Fn3806(m, b+4864, b+1264, 162000, 1653056)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = iA
	aU = 4685113878831431680
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aW
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fF
	Fn2464(m, b+2272, b+1248, b+1232, b+1216)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(aX+-1) {
		goto aq
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto b
	}
	goto t
ai:
	if r != 195 {
		goto aE
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ae = c2
aF:
	switch ae&65535 + -108 {
	case 0:
		goto ar
	case 1:
		goto an
	default:
		goto e
	}
aE:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ae = c3
	goto aF
aC:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	af = c5
	goto aD
az:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ag = da
	goto aA
as:
	if be == 0 {
		goto u
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gb
	dl = Fn3680(m, b+1008)
	a = m.M
	if dl != 0 {
		goto b
	}
	goto u
at:
	ah = base.I32_wrap_i64(z)
	ai = base.I32_wrap_i64(bf)
	if ai&-129 != 67 {
		goto aG
	}
	if ah&-129 == 67 {
		goto aH
	}
aG:
	if ai != ah {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ca) != base.I32_trunc_sat_f64_u(Q) {
		goto b
	}
	goto H
aH:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gj
	dn = Fn3787(m, b+976, b+960)
	a = m.M
	if dn == 0 {
		goto b
	}
	goto H
av:
	ak = base.I32_wrap_i64(g)
	al = base.I32_wrap_i64(bl)
	if al&-129 != 67 {
		goto aI
	}
	if ak&-129 == 67 {
		goto aJ
	}
aI:
	if al != ak {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cb) != base.I32_trunc_sat_f64_u(i) {
		goto b
	}
	goto I
aJ:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gD
	du = Fn3787(m, b+816, b+800)
	a = m.M
	if du == 0 {
		goto b
	}
	goto I
ax:
	am = base.I32_wrap_i64(j)
	an = base.I32_wrap_i64(bq)
	if an&-129 != 67 {
		goto aK
	}
	if am&-129 == 67 {
		goto aL
	}
aK:
	if an != am {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cd) != base.I32_trunc_sat_f64_u(n) {
		goto b
	}
	goto K
aL:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gU
	dz = Fn3787(m, b+688, b+672)
	a = m.M
	if dz == 0 {
		goto b
	}
	goto K
s:
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hq
	Fn3806(m, b+2624, b+1728, 157944, 1653344)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bB
	bC = 4680685320872656896
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bz
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hr
	Fn2464(m, b+4864, b+1712, b+1696, b+1680)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hu
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	T = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	Fn3806(m, b+4864, b+1664, 86568, 1653416)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = G
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hv
	ch = float64(0)
	bD = 7
	if G == 0 {
		o = ch
		k = bD
		goto M
	}
	if G != 7 {
		goto aM
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.I32_trunc_sat_f64_u(iL) == 0 {
		o = ch
		k = bD
		goto M
	}
aM:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hx
	Fn3806(m, b+4864, b+1648, 86568, 1653488)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	iM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	o = iM
	k = hy
M:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = F
	if F != 1 {
		goto aN
	}
	if k != 1 {
		goto c
	}
	if base.F64_eq(T, o) != 0 {
		goto w
	}
	goto c
ao:
	ao = base.I32_wrap_i64(bx)
	ap = base.I32_wrap_i64(by)
	if ap&-129 != 67 {
		goto aO
	}
	if ao&-129 == 67 {
		goto aP
	}
aO:
	if ap != ao {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cf) == base.I32_trunc_sat_f64_u(cg) {
		goto s
	}
	goto c
aP:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hm
	dH = Fn3787(m, b+1760, b+1744)
	a = m.M
	if dH == 0 {
		goto c
	}
	goto s
w:
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hG
	Fn3806(m, b+4864, b+1600, 157944, 1653560)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = H
	bE = 4682578130139873280
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = H
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hH
	Fn2464(m, b+4864, b+1584, b+1568, b+1552)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hK
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	U = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	Fn3806(m, b+4864, b+1536, 97600, 1653632)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = K
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hL
	ci = float64(0)
	bG = 7
	if K == 0 {
		p = ci
		l = bG
		goto N
	}
	if K != 7 {
		goto aQ
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.I32_trunc_sat_f64_u(iN) == 0 {
		p = ci
		l = bG
		goto N
	}
aQ:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hN
	Fn3806(m, b+4864, b+1520, 97600, 1653704)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	iO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	p = iO
	l = hO
N:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = J
	if J != 1 {
		goto aR
	}
	if l != 1 {
		goto c
	}
	if base.F64_ne(U, p) != 0 {
		goto c
	}
	goto d
aN:
	aq = base.I32_wrap_i64(k)
	ar = base.I32_wrap_i64(F)
	if ar&-129 != 67 {
		goto aS
	}
	if aq&-129 == 67 {
		goto aT
	}
aS:
	if ar != aq {
		goto c
	}
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(o) {
		goto w
	}
	goto c
aT:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hC
	dM = Fn3787(m, b+1632, b+1616)
	a = m.M
	if dM == 0 {
		goto c
	}
	goto w
aR:
	as = base.I32_wrap_i64(l)
	at = base.I32_wrap_i64(J)
	if at&-129 != 67 {
		goto aU
	}
	if as&-129 == 67 {
		goto aV
	}
aU:
	if at != as {
		goto c
	}
	if base.I32_trunc_sat_f64_u(U) != base.I32_trunc_sat_f64_u(p) {
		goto c
	}
	goto d
aV:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hS
	dR = Fn3787(m, b+1504, b+1488)
	a = m.M
	if dR != 0 {
		goto d
	}
	goto c
F:
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hY
	Fn3806(m, b+4864, b+1456, 162000, 1653776)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = N
	bI = 4683001991872380928
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = L
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hZ
	Fn2464(m, b+2192, b+1440, b+1424, b+1408)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(bK+-1) {
		goto aW
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto O
	}
	goto d
ap:
	if bH == 0 {
		goto d
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hU
	dS = Fn3680(m, b+1472)
	a = m.M
	if dS == 0 {
		goto d
	}
	goto F
O:
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h6
	Fn3806(m, b+4864, b+1376, 162000, 1653848)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = P
	bL = 4683365930221174784
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = O
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h7
	Fn2464(m, b+2160, b+1360, b+1344, b+1328)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(bN+-1) {
		goto aX
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) != 1 {
		goto b
	}
	goto d
aW:
	if bK == 0 {
		goto d
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h2
	dV = Fn3680(m, b+1392)
	a = m.M
	if dV == 0 {
		goto d
	}
	goto O
aX:
	if bN == 0 {
		goto b
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ia
	dY = Fn3680(m, b+1312)
	a = m.M
	if dY == 0 {
		goto b
	}
	goto d
am:
	if bT == 0 {
		goto b
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iq
	d2 = Fn3680(m, b+432)
	a = m.M
	if d2 == 0 {
		goto b
	}
	goto D
	goto D
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, cw, b, aq, x, E, F, G, H, I, ar, cx, cy, cz, as, at int32
	var X, J, cA, cB, cC, cD, o, cE, K, au, av, cF, aw, cG, ax, ay int32
	var cH, p, n, az, t, u, aA, cI, Y, aB, q, cJ, aC, L, cK, cL int32
	var aD, aE, aF, aG, aH, Z, N, cM, cN, cO, cP, A, cQ, aI, O, aJ int32
	var cR, cS, cT, cU, aK, aL, cV, cW, aM, aa, ab, B, aN, cX, cY, aO int32
	var cZ, aP, c0, aQ, aR, h, f, e, d, c, g, aS, c1, c2, c3, c4 int32
	var c5, aT, aU, c6, c7, c8, c9, aV, aW, aX, ac, P, da, db, dc, C int32
	var Q, aY, dd, de, df, aZ, a0, dg, dh, di, dj, dk, dl, dm, a1, a2 int32
	var dn, do, dp, a3, dq, a4, dr, ds, dt, du, ad, dv, dw, a5, dx, a6 int32
	var a7, dy, a8, a9, dz, ba, dA, dB, bb, dC, bc, R, dD, dE, bd, dF int32
	var dG, dH, ae, af, ag, dI, dJ, be, bf, dK, dL, dM, dN, bg, bh, dO int32
	var bi, dP, dQ, bj, dR, bk, dS, dT, bl, dU, dV, bm, bn, dW, dX, dY int32
	var dZ, d0, bo, bp, d1, d2, d3, bq, d4, br, d5, d6, d7, d8, d9, ea int32
	var bs, eb, bt, S, ec, ed, bu, ee, ef, eg, ah, ai, aj, eh, bv, bw int32
	var ak, bx, by, ei, al, ej, ek, el, em, en, eo, ep int32
	var bz, r, y, eq, bA, v, er, es, bB, et, D, i, j, eu, ev, ew float64
	var ex, bC, bD, ey, ez, eA, eB, am, bE, an, bF, eC, bG, eD, eE, bH float64
	var bI, eF, bJ, eG, eH, eI, eJ, bK, bL, eK, eL, eM, bM, eN, eO, eP float64
	var eQ float64
	var s, l, bN, bO, eR, eS, T, bP, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var z, k, U, e1, e2, e3, e4, e5, e6, e7, e8, e9, bQ, fa, bR, bS int64
	var fb, fc, fd, fe, ff, fg, fh, fi, bT, fj, fk, fl, fm, fn, fo, fp int64
	var bU, bV, fq, fr, fs, ft, fu, fv, fw, bW, fx, fy, fz, bX, bY, fA int64
	var fB, fC, fD, fE, fF, fG, fH, bZ, fI, b0, b1, b2, fJ, b3, b4, b5 int64
	var b6, b7, fK, b8, b9, fL, fM, fN, fO, ca, fP, fQ, fR, fS, fT, fU int64
	var fV, fW, fX, fY, ao, fZ, cb, V, f0, f1, f2, cc, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, gd, ap, ge, gf, gg, gh, gi, gj, gk, gl int64
	var gm, gn, cd, W, gp, gq, gr, gs, gt, ce, cf, cg, gu, gv, gw, gx int64
	var gy, ch, gz, gA, gB, ci, cj, gC, gD, gE, gF, ck, gG, cl, cm, cn int64
	var gH, co, cp, cq, cr, cs, gI, ct, cu, gJ, gK, gL, gM, gN, gO, cv int64
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	_, _, _, _, _ = cU, cW, cX, c2, c4
	w = 0
	bz = float64(0)
	cw = m.G0
	b = cw - 4224
	m.G0 = b
	aq = -1
	r = bz
	s = 0
	x = w
	y = bz
	E = w
	F = w
	G = w
	H = w
	I = w
	ar = w
p:
	if aq == 1 {
		i = r
		k = s
		h = x
		j = y
		f = E
		e = F
		d = G
		c = H
		g = I
		aS = ar
		goto f
	}
	if 33030144 <= uint32(b+2048) {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cx-(b+2048)) < 131073 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = I
	Fn1427(m, b+2048)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = I
	cz = 12
	as = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[8]))))
	X = as * cz
	J = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	cA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	if uint32(cA) <= uint32(J) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9]))) = J + at
	cB = *(*int32)(unsafe.Add(a, _consts[11]))
	cC = 37
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(J)>>4)))) = uint8(cC)
	o = J
r:
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cE+o))) = l1
	K = o + 32
	au = 0
s:
	av = 0
	cF = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = cF + K
	*(*uint8)(unsafe.Add(a, uint32(aw+-16))) = uint8(av)
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(aw+-24))) = bN
	cG = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = cG + K
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(ax+-8))) = bN
	ay = au + 2
	if 6 != ay {
		K = K + 32
		au = ay
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cH+o)+4)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	n = p + o
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(az)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	t = b + 2008
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
	u = b + 2024
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n
	aA = p + az
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+336)))
	eq = *(*float64)(unsafe.Add(a, uint32(aA)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bO
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eR
	Fn3806(m, b+1984, b+1128, 85768, 1098728)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	T = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*uint8)(unsafe.Add(a, uint32(n)+48)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eS
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = T
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o
	Fn3723(m, o)
	a = m.M
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(Y)
	aB = p + Y
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+624)))
	v = *(*float64)(unsafe.Add(a, uint32(aB)+616))
	*(*float64)(unsafe.Add(a, uint32(n)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(n)+64)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(q)
	if uint32(q) < 3 {
		aC = Y
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o
	Fn3723(m, o)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = cJ
u:
	L = p + aC
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(L)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bP
	er = *(*float64)(unsafe.Add(a, uint32(L)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = er
	if bP != 1 {
		goto v
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eU
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	es = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bB = base.F64_add(es, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bB
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+624)) = uint8(cL)
	*(*float64)(unsafe.Add(a, uint32(L)+616)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aD)
	aE = p + aD
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+336)))
	et = *(*float64)(unsafe.Add(a, uint32(aE)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(aF) & 255
	if T&4294967295 != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(bA) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[8]))))
	Z = aG * 12
	N = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	if uint32(cM) <= uint32(N) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9]))) = N + aH
	cN = *(*int32)(unsafe.Add(a, _consts[11]))
	cO = 72
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(N)>>4)))) = uint8(cO)
	A = N
y:
	cQ = 0
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	O = aI + A
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	aJ = A + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, aI+aJ, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(p+A))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(A)
h:
	if aF&255 != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o
	Fn3694(m, 42, 85048)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 4224
	return
A:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g1
	goto c
a:
	eh = int32(m.ExcTag)
	gY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eh == 0 {
		goto B
	}
	m.ExcPending = 1
C:
	return
f:
	if aS != 0 {
		goto D
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = U
	Fn2475(m, b+1760, b+872, b+856)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = c3 + -1
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e4
d:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aZ)
	a0 = c + aZ
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+336)))
	*(*int64)(unsafe.Add(a, uint32(f))) = fu
	ew = *(*float64)(unsafe.Add(a, uint32(a0)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = ew
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fw
	Fn3806(m, b+1664, b+840, 85888, 1099016)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bW
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fx
	if base.I32_wrap_i64(bW) != 72 {
		goto E
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	dh = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ex))))
	bD = base.F64_convert_i32_u(dh)
F:
	if base.F64_gt(bD, float64(0)) != 0 {
		goto i
	}
G:
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1944)))
	if ca != 7 {
		goto H
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(eB) == 0 {
		goto e
	}
H:
	ad = base.I32_wrap_i64(ca)
	if ad != 33 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fQ
	Fn1896(m, b+1504, b+776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fS
	dv = Fn3786(m, b+760, 26712, 6)
	a = m.M
	am = base.F64_convert_i32_s(dv)
J:
	*(*int64)(unsafe.Add(a, uint32(e))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = am
	if base.F64_eq(am, float64(0)) != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fU
	Fn3806(m, b+2016, b+744, 47120, 1099664)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 != 33 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fW
	Fn1896(m, b+1488, b+728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fY
	dx = Fn3786(m, b+712, 26696, 8)
	a = m.M
	an = base.F64_convert_i32_s(dx)
L:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = an
	if base.F64_eq(an, float64(0)) != 0 {
		goto e
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+1832)) = bF
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ao
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	Fn3723(m, g)
	a = m.M
M:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(a6)
	a7 = c + a6
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+704)))
	*(*int64)(unsafe.Add(a, uint32(f))) = fZ
	eC = *(*float64)(unsafe.Add(a, uint32(a7)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	dy = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = Fn3674(m, dy, 6)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = a9 + dz
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ba))) = a8 + 76
	cb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cb
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(a9)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = V
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	Fn2464(m, b+1456, b+696, b+680, b+664)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	dB = 0
	bb = Fn3674(m, dB, 6)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = bb + dC
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(bc))) = a8 + 77
	*(*int64)(unsafe.Add(a, uint32(e))) = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	bG = base.F64_convert_i32_u(bb)
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	Fn1511(m, b+2000, 2)
	a = m.M
	eD = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	R = c + base.I32_trunc_sat_f64_u(eD)
	dD = 6
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(dD)
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = bG
	dE = 1
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(dE)
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if bd != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	dF = Fn3774(m, 89696)
	a = m.M
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(dF)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cc
	Fn2020(m, b+1424, b+648, 1054160, b+632)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
O:
	dH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dH == 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f9
	ae = b + 616
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af < 6 {
		goto j
	}
	if af&2147483519 == 67 {
		goto j
	}
	eE = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.B2i32(af != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eE) != 0) != 0 {
		ag = ae
		goto Q
	}
j:
	ag = b + 600
Q:
	ga = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gb
	goto c
q:
	cD = Fn3696(m, at, 37)
	a = m.M
	o = cD
	goto r
v:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eW
	Fn1514(m, b+1792, b+1112)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto w
x:
	cP = Fn3696(m, aH, 72)
	a = m.M
	A = cP
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e0
	Fn1559(m, b+1776, b+1096, 85768, b+1080, 1098800, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	z = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*uint8)(unsafe.Add(a, uint32(n)+80)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(n)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = D
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o
	Fn3723(m, o)
	a = m.M
R:
	cT = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(cT)
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	cU = 0
	aK = *(*int32)(unsafe.Add(a, _consts[27]))
	aL = aK + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aL
	cV = *(*int32)(unsafe.Add(a, _consts[29]))
	if aK < cV {
		aP = aL
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o
	cW = 0
	aM = *(*int32)(unsafe.Add(a, _consts[27]))
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	if aM <= aa {
		aN = aa
		goto S
	}
	ab = aa
T:
	if ab != 0 {
		goto U
	}
	B = 8
V:
	if B < aM {
		ab = B
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = B
	aN = B
S:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[30]))
	aO = Fn1423(m, cY, aN*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = aO
	if aO != 0 {
		goto W
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c0 = *(*int32)(unsafe.Add(a, _consts[30]))
	aQ = c0 + aP*164 + -164
	aR = b + 1148
	if aR == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	i = D
	k = z
	h = q
	j = v
	f = t
	e = u
	d = n
	c = p
	g = o
	aS = 0
	goto f
W:
	cZ = *(*int32)(unsafe.Add(a, _consts[27]))
	aP = cZ
	goto k
U:
	B = ab << 1
	goto V
X:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = c5 + -1
	e5 = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e5
	e6 = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e6
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aT)
	aU = c + aT
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+336)))
	*(*int64)(unsafe.Add(a, uint32(f))) = e7
	eu = *(*float64)(unsafe.Add(a, uint32(aU)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e9
	Fn3806(m, b+1728, b+1064, 85888, 1098872)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bQ
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fa
	if base.I32_wrap_i64(bQ) != 72 {
		goto Y
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	c7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ev))+12))
	if c7 == 0 {
		goto Z
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bS
	Fn3806(m, b+1872, b+984, 88560, 1098944)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fg
	Fn2464(m, b+1904, b+968, b+952, b+936)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto d
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fp
	Fn3806(m, b+1856, b+1048, 88560, 1669472)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bV
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ft
	Fn2464(m, b+1680, b+1032, b+1016, b+1000)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto d
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aW = 72
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[8]))))
	ac = aV * 12
	P = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9])))
	da = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[10])))
	if uint32(da) <= uint32(P) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9]))) = P + aX
	db = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(P)>>4)))) = uint8(aW)
	C = P
ab:
	Q = c + C
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = C + 16
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fi
	Fn3768(m, C, aY, b+920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bT
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(C)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bT
	Fn1774(m, b+1712, b+904, b+888)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fn
	goto d
aa:
	dc = Fn3696(m, aX, aW)
	a = m.M
	C = dc
	goto ab
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fH
	Fn844(m, b+1632, dl, b+168, b+152)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(a1)
	a2 = c + a1
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(a2)+336)))
	ey = *(*float64)(unsafe.Add(a, uint32(a2)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bZ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fI
	Fn3806(m, b+1616, b+136, 85888, 1099448)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	Fn843(m, l4, b+120)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = c + dp
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b2
	ez = *(*float64)(unsafe.Add(a, uint32(a3)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fJ
	Fn3806(m, b+1840, b+104, 85888, 1099520)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if a4 == 0 {
		goto ac
	}
	if a4 != 72 {
		goto ad
	}
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b3
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b4
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b5
	b6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b6
	b7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b7
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eA))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	Fn1677(m, b+1552, b+88, b+72, b+56)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fO
	Fn3692(m, b+8)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
af:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fD
	dj = Fn3800(m, b+808, b+792)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != -1 {
		goto G
	}
	goto i
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fz
	Fn2465(m, b+1648, b+824)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bC
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bY
	if bX != bY {
		goto af
	}
	bD = bC
	goto F
ad:
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b8
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	Fn1559(m, b+1536, b+40, 352, b+24, 1099592, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto ae
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	Fn3694(m, 42, 85048)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
e:
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = bH
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ap
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	Fn3723(m, g)
	a = m.M
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gh
	Fn844(m, b+1408, dI, b+584, b+568)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 2
	be = 1
	bf = base.B2i32(h&255 == be) & base.F64_eq(j, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(bf)
	if bf != be {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gj
	Fn846(m, b+1392, dK, b+552)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if base.I32_wrap_i64(k) != 72 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	dM = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(i))))
	bI = base.F64_convert_i32_u(dM)
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bI
	bg = 0
	bJ = bI
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	bh = bg | base.F64_ne(bJ, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(bh)
	if bh != 1 {
		goto aj
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = c + dO
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(bi)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gn
	eG = *(*float64)(unsafe.Add(a, uint32(bi)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = Fn3674(m, dP, 6)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, _consts[2]))
	bk = bj + dR
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(bk))) = dQ + 81
	cd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(bj)
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	Fn2464(m, b+1376, b+520, b+504, b+488)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gt
aj:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = c + dT
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ce
	eH = *(*float64)(unsafe.Add(a, uint32(bl)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = eH
	if ce != 0 {
		goto ak
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	Fn3694(m, 42, 85048)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto b
I:
	am = base.F64_convert_i32_u(base.B2i32(2 < uint32(ad&-5)) & base.B2i32(ad&-129 != 67))
	goto J
K:
	if a5 == 6 {
		goto al
	}
	bE = float64(0)
am:
	an = bE
	goto L
al:
	bE = float64(1)
	goto am
N:
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(bd)
	goto O
P:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gd
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(bm)
	bn = c + bm
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+336)))
	*(*int64)(unsafe.Add(a, uint32(f))) = gw
	eI = *(*float64)(unsafe.Add(a, uint32(bn)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eI
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gy
	Fn3806(m, b+1328, b+440, 85888, 1101752)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ch
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gz
	if base.I32_wrap_i64(ch) != 72 {
		goto an
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	dX = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(eJ))))
	bL = base.F64_convert_i32_u(dX)
ao:
	if base.F64_gt(bL, float64(0)) != 0 {
		goto m
	}
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = Fn3674(m, d9, 6)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, _consts[2]))
	bt = bs + eb
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(bt))) = ea + 82
	*(*int64)(unsafe.Add(a, uint32(e))) = 6
	bM = base.F64_convert_i32_u(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bM
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	Fn1511(m, b+1184, 2)
	a = m.M
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gO
	eN = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	S = c + base.I32_trunc_sat_f64_u(eN)
	ec = 6
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(ec)
	*(*float64)(unsafe.Add(a, uint32(S)+24)) = bM
	ed = 1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(ed)
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if bu != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	ee = Fn3774(m, 89920)
	a = m.M
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(ee)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cv
	Fn2020(m, b+1152, b+376, 1054232, b+360)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
ar:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eg == 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gV
	ah = b + 344
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ai < 6 {
		goto n
	}
	if ai&2147483519 == 67 {
		goto n
	}
	eO = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.B2i32(ai != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eO) != 0) != 0 {
		aj = ah
		goto as
	}
n:
	aj = b + 328
as:
	gW = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gX
	goto c
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gl
	Fn2465(m, b+2000, b+536)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(f)))
	eF = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bg = base.B2i32(gm != 1)
	bJ = eF
	goto ai
ak:
	cf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cf
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cf
	Fn1559(m, b+1888, b+472, 85768, b+456, 1101680, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(bo)
	bp = c + bo
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+336)))
	eK = *(*float64)(unsafe.Add(a, uint32(bp)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ck
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ck
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gG
	Fn3806(m, b+1296, b+312, 85888, 1101824)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cm
	Fn843(m, l4, b+296)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = c + d3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(bq)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cn
	eL = *(*float64)(unsafe.Add(a, uint32(bq)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cn
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gH
	Fn3806(m, b+1840, b+280, 85888, 1101896)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if br == 0 {
		goto at
	}
	if br != 72 {
		goto au
	}
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = co
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cp
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cq
	cr = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cr
	cs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cs
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eM))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = co
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cr
	Fn1677(m, b+1232, b+264, b+248, b+232)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
av:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	gL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gM
	Fn3692(m, b+184)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gF
	dZ = Fn3800(m, b+408, b+392)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != -1 {
		goto ap
	}
	goto m
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gB
	Fn2465(m, b+1312, b+424)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bK
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cj
	if ci != cj {
		goto aw
	}
	bL = bK
	goto ao
au:
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ct
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ct
	Fn1559(m, b+1216, b+216, 352, b+200, 1101968, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto av
at:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	Fn3694(m, 42, 85048)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
aq:
	*(*uint16)(unsafe.Add(a, uint32(S)+6)) = uint16(bu)
	goto ar
B:
	bv = int32(gY)
	m.G0 = b
	bw = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = b + 1148
	by = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if by == 0 {
		goto o
	}
	if bx == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ei == bx {
		goto ax
	}
	al = 0
ay:
	if al != 0 {
		ej = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		ek = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		el = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		em = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		en = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		eP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		eo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))))
		eQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		aq = al
		r = eQ
		s = gZ
		x = eo
		y = eP
		E = en
		F = em
		G = el
		H = ek
		I = ej
		ar = bw
		goto p
	}
	Fn21(m, ak, bw)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	al = by
	goto ay
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, aN, bY, bZ, gt, gu, gv, I, gw, gx, gy, gz, gA, gB, gC, gD int64
	var gE, gF, gG, gH, gI, b0, gJ, gK, b1, gL, gM, gN, gO, gP, gQ, gR int64
	var b2, b3, gS, gT, b4, b5, gU, gV, gW, gX, gY, gZ, b6, g0, b7, b8 int64
	var g1, g2, b9, ca, g3, g4, cb, g5, g6, cc, g7, cd, ce, g8, g9, cf int64
	var cg, ha, hb, aO, hc, hd, he, ch, hf, ci, cj, hg, hh, aP, ck, cl int64
	var hi, hj, cm, cn, co, hk, hl, cp, cq, hm, hn, aQ, cr, cs, ho, hp int64
	var aR, hq, hr, hs, ct, ht, cu, cv, hu, hv, ag, cw, cx, hw, hx, ah int64
	var aS, cy, cz, hy, hz, ai, cA, cB, hA, hB, aj, aT, hC, hD, hE, hF int64
	var cC, cD, hG, hH, hI, hJ, hK, hL, cE, cF, hM, hN, hO, u, cG, hP int64
	var hQ, cH, hR, hS, cI, cJ, hT, hU, cK, cL, cM, cN, hV, hW, cO, cP int64
	var hX, hY, cQ, cR, cS, cT, hZ, h0, cU, cV, cW, cX, h1, h2, cY, cZ int64
	var c0, c1, h3, h4, c2, c3, j, c4, h5, h6, c5, h7, h8, c6, h9, ia int64
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, p int64
	var ir, c7, is, it, iu, iv, c8, c9, iw, ix, da, iy, iz, iA, iB, iC int64
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, q, iP, db, iQ int64
	var iR, iS, iT, dc, dd, iU, iV, de, iW, iX, iY, iZ, i0, i1, i2, i3 int64
	var i4, i5, i6, i7, i8, df, i9, ja, jb, jc, jd, je, jf int64
	var jg, b, y, J, aU, jh, dg, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, K, js, dh, di, jt, ju, d, jv, jw, jx, aV, jy, jz, jA, aW int32
	var jB, jC, jD, jE, jF, aX, jG, jH, jI, jJ, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, jK, dD int32
	var jL, jM, aY, jN, aZ, jO, jP, jQ, jR, jS, jT, jU, jV, L, jW, n int32
	var jX, o, jY, v, jZ, a0, j0, dE, a1, dF, z, ak, a2, dG, dH, dI int32
	var dJ, a3, dK, N, a4, dL, dM, dN, dO, al, a5, O, dP, dQ, dR, a6 int32
	var a7, dS, dT, dU, dV, dW, j1, j2, j3, j4, j5, j6, e, a8, j7, j8 int32
	var j9, ka, kb, dX, a9, dY, A, ba, dZ, d0, d1, d2, bb, d3, P, bc int32
	var d4, d5, d6, d7, am, bd, Q, d8, d9, ea, be, bf, eb, ec, ed, ee int32
	var ef, bg, an, eg, eh, kc, ei, ao, bh, kd, ej, bi, ek, el, R, em int32
	var en, w, eo, B, ap, ke, bj, C, ep, eq, er, es, aq, et, kf, kg int32
	var eu, ev, S, bk, kh, ew, ki, ex, ey, kj, ez, ar, kk, bl, bm, as int32
	var eA, eB, kl, at, bn, au, km, eC, T, eD, eE, kn, eF, eG, ko, eH int32
	var bo, kp, kq, bp, eI, eJ, eK, U, kr, eL, eM, ks, kt, bq, eN, eO int32
	var br, bs, ku, eP, kv, V, kw, eQ, eR, kx, ky, bt, D, kz, eS, kA int32
	var kB, av, eT, kC, kD, eU, eV, eW, eX, eY, aw, kE, bu, bv, kF, eZ int32
	var e0, kG, e1, e2, kH, e3, e4, kI, e5, e6, e7, kJ, kK, W, kL, X int32
	var ax, bw, bx, by, e8, e9, kM, kN, bz, fa, bA, kO, kP, kQ, kR, bB int32
	var ay, fb, fc, kS, fd, az, bC, kT, fe, bD, ff, fg, Y, fh, fi, x int32
	var fj, f, E, aA, kU, bE, Z, fk, fl, fm, fn, aB, fo, kV, kW, fp int32
	var fq, aa, bF, kX, fr, kY, fs, ft, kZ, fu, aC, k0, bG, bH, aD, fv int32
	var fw, k1, aE, bI, aF, k2, fx, ab, fy, fz, k3, fA, fB, k4, fC, bJ int32
	var k5, k6, fD, bK, fE, fF, ac, fG, k7, k8, bL, bM, bN, k9, fH, la int32
	var F, lb, fI, fJ, lc, ld, le, aG, bO, lf, lg, fK, fL, fM, fN, fO int32
	var aH, lh, bP, bQ, li, fP, fQ, lj, aI, fR, lk, fS, fT, ll, fU, bR int32
	var fV, bS, bT, lm, ln, lo, lp, lq, ad, lr, fW, bU, fX, ls, fY, lt int32
	var lu, aJ, fZ, aK, lv, lw int32
	var lx, ly, bV, lz, aL, lA, lB, f0, f1, bW, f2, f3, f4, f5, f6, f7 float64
	var f8, f9, k, ga, l, gb, gc, gd, h, lC, i, lD, aM, ge, gf, gg float64
	var gh, lE, r, gi, g, gj, gk, gl, gm, gn, gp, gq, lF, lG, lH, gr float64
	var s, lI, ae, G, lJ, gs, t, lK, af, H, lL, lM, lN, lO, bX float64
	c = 0
	jg = m.G0
	b = jg - 2160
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
	lx = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(lx)
	if base.B2i32(y == 7)&base.B2i32(J == 0) != 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU&-129 == 67 {
		goto p
	}
	if aU < 6 {
		goto p
	}
	ly = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(aU == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ly) == 0) != 0 {
		goto p
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aN) != 7 {
		aL = bV
		I = aN
		goto u
	}
	if base.I32_trunc_sat_f64_u(bV) == 0 {
		aL = bV
		I = aN
		goto u
	}
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bY
	bZ = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bZ
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bY
	Fn1765(m, b+2128, b+1568, b+1552)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	lz = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	aL = lz
	I = gv
u:
	dg = base.I32_wrap_i64(I)
	if dg != 5 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aL
v:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gB
	if y != 33 {
		goto ac
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gH
	Fn1894(m, b+2144, b+32, b+16, b)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	lA = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(lA, float64(0)) != 0 {
		goto d
	}
	Fn3694(m, 42, 62776)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn3694(m, 42, 4472)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	je = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jf
	m.G0 = b + 2160
	return
q:
	gs = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	fj = base.I32_trunc_sat_f64_u(gs)
	if fj == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	t = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	E = f + fj
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if aA != 0 {
		goto ae
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iP
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gs
	kU = *(*int32)(unsafe.Add(a, uint32(E)))
	bE = kU * 20
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fk = bE + Z
	if base.I32_wrap_i64(q) != 5 {
		goto af
	}
	if bE < 1 {
		goto c
	}
	fl = base.I32_trunc_sat_f64_u(t)
	fm = 2147483647
	if uint32(fl) < uint32(fm) {
		goto ag
	}
	fn = fm
ah:
	aB = Z
ai:
	fo = f + aB
	kV = *(*int32)(unsafe.Add(a, uint32(fo+4)))
	if kV != fn {
		goto aj
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(fo+18))))
	if kW&255 == 5 {
		F = aB
		goto g
	}
aj:
	fp = aB + 20
	if fp < fk {
		aB = fp
		goto ai
	}
c:
	fV = *(*int32)(unsafe.Add(a, _consts[2]))
	lL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bS = base.I32_trunc_sat_f64_u(lL)
	bT = fV + bS
	lm = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(lm) <= uint32(d) {
		goto w
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(ln) <= uint32(d) {
		goto w
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	iY = *(*int64)(unsafe.Add(a, uint32(fV+lo+d<<3)))
	if iY != 0 {
		aJ = bS
		goto r
	}
w:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i0
	Fn1873(m, b+2144, b+272)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lM = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(lM, float64(0)) != 0 {
		aJ = bS
		goto r
	}
	Fn3694(m, 42, 4504)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fh = (int32(uint32(Y)>>15) ^ Y) * -2048144777
	fi = (int32(uint32(fh)>>13) ^ fh) * -1028477379
	x = int32(uint32(fi)>>16) ^ fi
	goto q
ak:
	bB = z + a2
	if a2 < 4 {
		az = z
		bC = 374761393
		goto al
	}
	ay = z
	fb = 374761393
am:
	fc = ay + 4
	kS = *(*int32)(unsafe.Add(a, uint32(ak+4+ay)))
	fd = base.I32_rotl(kS*-1028477379+fb, int32(17)) * 668265263
	if ay+8 <= bB {
		ay = fc
		fb = fd
		goto am
	}
	az = fc
	bC = fd
al:
	if bB == az {
		bD = bC
		goto an
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ak+az)+4))
	fe = -1
	bD = base.I32_rotl(kT&int32(int64(fe<<(uint((bB-az)<<3)%32))^int64(fe))*-1028477379+bC, int32(17)) * 668265263
an:
	ff = (int32(uint32(bD)>>15) ^ bD) * -2048144777
	fg = (int32(uint32(ff)>>13) ^ ff) * -1028477379
	x = int32(uint32(fg)>>16) ^ fg
	goto q
b:
	Fn3694(m, 42, 4504)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.F64_eq(g, float64(0)) != 0 {
		goto ao
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iH
	Fn1814(m, b+2144, b+144, b+128, b+112, b+96, v)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
ap:
	if d == -1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	lJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = base.I32_trunc_sat_f64_u(lJ)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(W)
	kL = *(*int32)(unsafe.Add(a, _consts[2]))
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(kL+W))))
	if base.I64_extend_i32_s(d) < iO {
		goto aq
	}
	X = d + 1
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	bw = ax + W
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(bx) <= uint32(X) {
		bz = ax
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if uint32(by) <= uint32(X) {
		bz = ax
		goto x
	}
	if uint32(bx) < uint32(by) {
		goto ar
	}
	e8 = by
as:
	e9 = (e8 - X) << 3
	if e9 == 0 {
		goto at
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	base.MemoryFill(m, ax+kM+X<<3, int32(0), e9)
at:
	kN = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = kN
x:
	*(*int32)(unsafe.Add(a, uint32(bz+W))) = X
aq:
	fa = *(*int32)(unsafe.Add(a, _consts[2]))
	bA = fa + W
	kO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(kO) <= uint32(d) {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(kP) <= uint32(d) {
		goto y
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int64)(unsafe.Add(a, uint32(fa+kQ+d<<3))) = 0
y:
	goto d
z:
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = e + J
	j7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(j7) <= uint32(d) {
		goto A
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(j8) <= uint32(d) {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ik = *(*int64)(unsafe.Add(a, uint32(e+j9+d<<3)))
	if ik != 0 {
		goto f
	}
A:
	il = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = im
	Fn1873(m, b+2144, b+576)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	lG = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(lG, float64(0)) != 0 {
		goto f
	}
	in = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = io
	Fn1767(m, b+2064, b+560)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iq
	dX = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if dX == 5 {
		w = 0
		goto B
	}
	lH = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	a9 = base.I32_trunc_sat_f64_u(lH)
	dY = 2147483647
	if uint32(a9) < uint32(dY) {
		goto au
	}
	A = dY
av:
	ba = *(*int32)(unsafe.Add(a, uint32(e+a9)))
	if dX != 67 {
		goto aw
	}
	dZ = 1
	d0 = ba << (uint(dZ) % 32)
	if dZ <= d0 {
		goto ax
	}
	R = 374761393
s:
	em = (int32(uint32(R)>>15) ^ R) * -2048144777
	en = (int32(uint32(em)>>13) ^ em) * -1028477379
	w = int32(uint32(en)>>16) ^ en
B:
	gr = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	eo = base.I32_trunc_sat_f64_u(gr)
	if eo == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	s = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	B = e + eo
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if ap != 0 {
		goto ay
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ir
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gr
	ke = *(*int32)(unsafe.Add(a, uint32(B)))
	bj = ke * 20
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ep = bj + C
	if base.I32_wrap_i64(p) != 5 {
		goto az
	}
	if bj < 1 {
		goto b
	}
	eq = base.I32_trunc_sat_f64_u(s)
	er = 2147483647
	if uint32(eq) < uint32(er) {
		goto aA
	}
	es = er
aB:
	aq = C
aC:
	et = e + aq
	kf = *(*int32)(unsafe.Add(a, uint32(et+4)))
	if kf != es {
		goto aD
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(et+18))))
	if kg&255 == 5 {
		D = aq
		goto h
	}
aD:
	eu = aq + 20
	if eu < ep {
		aq = eu
		goto aC
	}
	goto b
o:
	Fn3694(m, 42, 16)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3694(m, 42, 48)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = aL
	if dg&-129 == 67 {
		gw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gw
		gx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gx
		goto v
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gz
	Fn1506(m, b+2128, b+1536)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto v
ac:
	if 11 < uint32(y+-80) {
		goto aE
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if gI&4294967167 == 67 {
		goto aF
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b0
aG:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b1
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gL
	if base.I32_wrap_i64(b1) == 1 {
		goto aH
	}
	d = -1
i:
	b7 = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b8
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b8
	Fn1878(m, b+2144, b+1408, b+1392)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	bW = float64(0)
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(f2, bW) != 0 {
		f5 = bW
		goto aI
	}
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b9
	ca = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ca
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b9
	Fn1777(m, b+2048, b+1376, b+1360, -2091850227)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(cb+-1) {
		goto aJ
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f4 = float64(0)
	aV = base.F64_gt(f3, f4) | base.F64_lt(f3, f4)
C:
	f5 = base.F64_convert_i32_s(aV)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f5
	cc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cc
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g7
	cd = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ce
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ce
	Fn1878(m, b+2144, b+1328, b+1312)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(f6, float64(0)) != 0 {
		f9 = bW
		goto aK
	}
	cf = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cg
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cg
	Fn1777(m, b+2144, b+1296, b+1280, 378559351)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aO
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hc
	if 1 < uint64(aO+-1) {
		goto aL
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f8 = float64(0)
	aW = base.F64_gt(f7, f8) | base.F64_lt(f7, f8)
D:
	f9 = base.F64_convert_i32_s(aW)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f9
	ch = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ch
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hf
	ci = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cj
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cj
	Fn1878(m, b+2144, b+1248, b+1232)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	k = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(k, float64(0)) != 0 {
		goto aM
	}
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ck
	cl = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cl
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hi
	Fn1777(m, b+2144, b+1216, b+1200, 344506837)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cm
aN:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hl
	cp = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cq
	hm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cq
	Fn1878(m, b+2144, b+1184, b+1168)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	ga = float64(0)
	l = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(l, ga) != 0 {
		gd = ga
		goto aO
	}
	cr = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cs
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cs
	Fn1777(m, b+2144, b+1152, b+1136, 1217607948)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aR
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hq
	if 1 < uint64(aR+-1) {
		goto aP
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gc = float64(0)
	aX = base.F64_gt(gb, gc) | base.F64_lt(gb, gc)
E:
	gd = base.F64_convert_i32_s(aX)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gd
	ct = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ct
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ht
	cu = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cv
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cv
	Fn1878(m, b+2144, b+1104, b+1088)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(h, float64(0)) != 0 {
		goto aQ
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ag
F:
	cy = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cy
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cz
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cz
	Fn1878(m, b+2144, b+1040, b+1024)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(i, float64(0)) != 0 {
		goto aR
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ai
G:
	dj = base.F64_gt(h, float64(-2.147483649e+09)) & base.F64_lt(h, float64(2.147483648e+09))
	if dj != 1 {
		goto aS
	}
	dm = base.I32_trunc_sat_f64_s(h)
aT:
	dn = base.F64_gt(i, float64(-2.147483649e+09)) & base.F64_lt(i, float64(2.147483648e+09))
	if dn != 1 {
		goto aU
	}
	dq = base.I32_trunc_sat_f64_s(i)
aV:
	if dq|dm == 0 {
		goto aW
	}
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto H
	}
	dt = base.I32_trunc_sat_f64_s(k)
aX:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto I
	}
	dw = base.I32_trunc_sat_f64_s(l)
aY:
	if dw|dt != 0 {
		goto aZ
	}
aW:
	if dj == 0 {
		goto a0
	}
	dz = base.I32_trunc_sat_f64_s(h)
a1:
	if dn == 0 {
		goto a2
	}
	dC = base.I32_trunc_sat_f64_s(i)
a3:
	hC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hF
	Fn1779(m, b+1936, b+976, b+960)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	dD = dC | dz
	aM = base.F64_convert_i32_s(dD)
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(cC+-1) {
		goto a4
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	gf = float64(0)
	if base.F64_gt(ge, gf)|base.F64_lt(ge, gf) == 1 {
		goto J
	}
	j = 2
	g = aM
e:
	L = base.F64_ne(g, float64(0))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(c4+-1) {
		goto a5
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	gk = float64(0)
	if base.F64_gt(gj, gk)|base.F64_lt(gj, gk) != 1 {
		n = L
		goto l
	}
	n = L | 2
l:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(c5+-1) {
		goto a6
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	gm = float64(0)
	if base.F64_gt(gl, gm)|base.F64_lt(gl, gm) != 1 {
		o = n
		goto m
	}
	o = n | 4
m:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(c6+-1) {
		goto a7
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	gp = float64(0)
	if base.F64_gt(gn, gp)|base.F64_lt(gn, gp) != 1 {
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
		goto a8
	}
	gq = float64(0)
	a0 = base.F64_gt(g, gq) | base.F64_lt(g, gq) ^ 1
K:
	if v != 14 {
		goto z
	}
	if a0 == 0 {
		goto z
	}
	id = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ie
	Fn1767(m, b+1920, b+432)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ij
	dE = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if dE == 5 {
		x = 0
		goto q
	}
	lF = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	a1 = base.I32_trunc_sat_f64_u(lF)
	dF = 2147483647
	if uint32(a1) < uint32(dF) {
		goto a9
	}
	z = dF
ba:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak+a1)))
	if dE != 67 {
		goto ak
	}
	dG = 1
	dH = a2 << (uint(dG) % 32)
	if dG <= dH {
		goto bb
	}
	Y = 374761393
	goto k
bc:
	Fn3694(m, 42, 4024)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if y == 72 {
		goto bd
	}
	d = -1
	goto i
aF:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gK
	Fn1992(m, b+2144, b+1424)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto aG
aH:
	gM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gR
	Fn1898(m, b+2144, b+80, b+64, b+48)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	lB = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(lB, float64(0)) != 0 {
		goto d
	}
	Fn3694(m, 42, 3896)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if base.I32_wrap_i64(b2) != 195 {
		goto t
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f0
	jo = *(*int32)(unsafe.Add(a, _consts[2]))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+base.I32_trunc_sat_f64_u(f0))))
	if jp != 6 {
		goto t
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b3
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gT
	b4 = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b3
	jq = Fn3787(m, b+1520, b+1504)
	a = m.M
	if jq == 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(J)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b5
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gW
	Fn1976(m, b+2144, b+1488, b+1472)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto d
t:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gY
	K = Fn1676(m, b+1456)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if K == -1 {
		d = -1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	f1 = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f1
	dh = *(*int32)(unsafe.Add(a, _consts[2]))
	gZ = int64(*(*uint32)(unsafe.Add(a, uint32(dh+J))))
	if !(gZ <= base.I64_extend_i32_s(K)) {
		d = K
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = f1
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b6
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g0
	di = Fn1977(m, b+1440)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if di == 0 {
		d = K
		goto i
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(dh+di)+16)))
	if ju&8 == 0 {
		goto bc
	}
	d = K
	goto i
aJ:
	if base.B2i32(cb == 0) != 0 {
		aV = 0
		goto C
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g6
	jx = Fn3680(m, b+1344)
	a = m.M
	aV = jx
	goto C
aL:
	if base.B2i32(aO == 0) != 0 {
		aW = 0
		goto D
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = he
	jA = Fn3680(m, b+1264)
	a = m.M
	aW = jA
	goto D
aM:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = co
	goto aN
aP:
	if base.B2i32(aR == 0) != 0 {
		aX = 0
		goto E
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hs
	jF = Fn3680(m, b+1120)
	a = m.M
	aX = jF
	goto E
L:
	Fn3694(m, 42, 4080)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cw
	cx = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cx
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hw
	Fn1777(m, b+2144, b+1072, b+1056, -1892672149)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ah
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aS
	switch base.I32_wrap_i64(ah) {
	case 0:
	default:
		goto L
	case 6:
		goto F
	}
	lC = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(lC) != 0 {
		goto L
	}
	goto F
M:
	Fn3694(m, 42, 4112)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cA
	cB = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cB
	hA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hA
	Fn1777(m, b+2144, b+1008, b+992, 1512546099)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aj
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aT
	switch base.I32_wrap_i64(aj) {
	case 0:
	default:
		goto M
	case 6:
		goto G
	}
	lD = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(lD) != 0 {
		goto M
	}
	goto G
aS:
	if base.F64_lt(h, float64(0)) != 0 {
		goto be
	}
	dk = 2147483647
bf:
	if base.F64_ne(h, h) != 0 {
		goto bg
	}
	dl = dk
bh:
	dm = dl
	goto aT
be:
	dk = -2147483648
	goto bf
bg:
	dl = 0
	goto bh
aU:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bi
	}
	do = 2147483647
bj:
	if base.F64_ne(i, i) != 0 {
		goto bk
	}
	dp = do
bl:
	dq = dp
	goto aV
bi:
	do = -2147483648
	goto bj
bk:
	dp = 0
	goto bl
aZ:
	Fn3694(m, 42, 4144)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if base.F64_lt(k, float64(0)) != 0 {
		goto bm
	}
	dr = 2147483647
bn:
	if base.F64_ne(k, k) != 0 {
		goto bo
	}
	ds = dr
bp:
	dt = ds
	goto aX
bm:
	dr = -2147483648
	goto bn
bo:
	ds = 0
	goto bp
I:
	if base.F64_lt(l, float64(0)) != 0 {
		goto bq
	}
	du = 2147483647
br:
	if base.F64_ne(l, l) != 0 {
		goto bs
	}
	dv = du
bt:
	dw = dv
	goto aY
bq:
	du = -2147483648
	goto br
bs:
	dv = 0
	goto bt
a0:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bu
	}
	dx = 2147483647
bv:
	if base.F64_ne(h, h) != 0 {
		goto bw
	}
	dy = dx
bx:
	dz = dy
	goto a1
bu:
	dx = -2147483648
	goto bv
bw:
	dy = 0
	goto bx
a2:
	if base.F64_lt(i, float64(0)) != 0 {
		goto by
	}
	dA = 2147483647
bz:
	if base.F64_ne(i, i) != 0 {
		goto bA
	}
	dB = dA
bB:
	dC = dB
	goto a3
by:
	dA = -2147483648
	goto bz
bA:
	dB = 0
	goto bB
J:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aP
	if 1 < uint64(aP+-1) {
		goto bC
	}
	gg = float64(0)
	aY = base.F64_gt(k, gg) | base.F64_lt(k, gg) ^ 1
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aQ
	if 1 < uint64(aQ+-1) {
		goto bD
	}
	gh = float64(0)
	aZ = base.F64_gt(l, gh) | base.F64_lt(l, gh) ^ 1
O:
	if base.B2i32(dD == 0)&aY&aZ != 1 {
		u = 2
		r = aM
		goto bE
	}
	cE = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cE
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cF
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cF
	Fn1878(m, b+2144, b+896, b+880)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	lE = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	u = hO
	r = lE
bE:
	if base.F64_ne(f6, float64(0)) != 0 {
		goto bF
	}
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cG
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hQ
	cH = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cG
	Fn1777(m, b+2064, b+864, b+848, 378559351)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hS
bF:
	if base.F64_ne(f2, float64(0)) != 0 {
		goto bG
	}
	cI = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cJ
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cJ
	Fn1777(m, b+2144, b+832, b+816, -2091850227)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cK
bG:
	cM = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cM
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cN
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cN
	Fn1878(m, b+2144, b+800, b+784)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(r, float64(0)) != 0 {
		goto bH
	}
	if base.F64_eq(gi, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto bI
	}
	cO = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cO
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cP
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cP
	Fn1777(m, b+2144, b+704, b+688, -1892672149)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cQ
bI:
	if base.F64_ne(i, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	cS = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cS
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cT
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cT
	Fn1777(m, b+2144, b+672, b+656, 1512546099)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cU
	j = u
	g = r
	goto e
a4:
	cD = 2
	if cC == 0 {
		j = cD
		g = aM
		goto e
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hH
	jL = Fn3680(m, b+944)
	a = m.M
	if jL == 0 {
		j = cD
		g = aM
		goto e
	}
	goto J
bC:
	if base.B2i32(aP == 0) != 0 {
		aY = 1
		goto N
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hJ
	jM = Fn3680(m, b+928)
	a = m.M
	aY = base.B2i32(jM == 0)
	goto N
bD:
	if base.B2i32(aQ == 0) != 0 {
		aZ = 1
		goto O
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hL
	jN = Fn3680(m, b+912)
	a = m.M
	aZ = base.B2i32(jN == 0)
	goto O
bH:
	if base.F64_ne(gi, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto bJ
	}
	cW = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cX
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cX
	Fn1777(m, b+2144, b+768, b+752, 344506837)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cY
bJ:
	if base.F64_ne(l, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	c0 = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c1
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c1
	Fn1777(m, b+2144, b+736, b+720, 1217607948)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c2
	j = u
	g = r
	goto e
a5:
	if c4 == 0 {
		n = L
		goto l
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h6
	jW = Fn3680(m, b+640)
	a = m.M
	if jW == 0 {
		n = L
		goto l
	}
	n = L | 2
	goto l
a6:
	if c5 == 0 {
		o = n
		goto m
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h8
	jX = Fn3680(m, b+624)
	a = m.M
	if jX == 0 {
		o = n
		goto m
	}
	o = n | 4
	goto m
a7:
	if c6 == 0 {
		v = o
		goto n
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ia
	jY = Fn3680(m, b+608)
	a = m.M
	if jY == 0 {
		v = o
		goto n
	}
	v = o | 8
	goto n
a8:
	if base.B2i32(j == 0) != 0 {
		a0 = 1
		goto K
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ic
	jZ = Fn3680(m, b+592)
	a = m.M
	a0 = base.B2i32(jZ == 0)
	goto K
a9:
	z = a1
	goto ba
bb:
	dI = dH + z
	dJ = 0
	a3 = dJ
	dK = dJ
	N = z + 2
	a4 = 374761393
bK:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(ak+N+2))))
	dM = int32(int64(dL&255<<(uint(a3)%32)) | int64(dK))
	dN = a3 + 8
	if dN != 32 {
		al = dN
		a5 = dM
		O = a4
		goto bL
	}
	dO = 0
	al = dO
	a5 = dO
	O = base.I32_rotl(dM*-1028477379+a4, int32(17)) * 668265263
bL:
	dP = int32(uint32(dL) >> 8)
	if dP == 0 {
		a6 = al
		a7 = a5
		goto bM
	}
	dQ = int32(int64(dP<<(uint(al)%32)) | int64(a5))
	dR = al + 8
	if dR == 32 {
		goto bN
	}
	a6 = dR
	a7 = dQ
bM:
	if dI <= N {
		goto bO
	}
	dU = a6
	dV = a7
	dW = O
bP:
	a3 = dU
	dK = dV
	N = N + 2
	a4 = dW
	goto bK
bO:
	if a6 == 0 {
		Y = O
		goto k
	}
	Y = base.I32_rotl(a7*-1028477379+O, int32(17)) * 668265263
	goto k
bN:
	dS = base.I32_rotl(dQ*-1028477379+O, int32(17)) * 668265263
	dT = 0
	if N < dI {
		dU = dT
		dV = dT
		dW = dS
		goto bP
	}
	Y = dS
	goto k
au:
	A = a9
	goto av
aw:
	bg = A + ba
	if ba < 4 {
		ao = A
		bh = 374761393
		goto bQ
	}
	an = A
	eg = 374761393
bR:
	eh = an + 4
	kc = *(*int32)(unsafe.Add(a, uint32(e+4+an)))
	ei = base.I32_rotl(kc*-1028477379+eg, int32(17)) * 668265263
	if an+8 <= bg {
		an = eh
		eg = ei
		goto bR
	}
	ao = eh
	bh = ei
bQ:
	if bg == ao {
		bi = bh
		goto bS
	}
	kd = *(*int32)(unsafe.Add(a, uint32(e+ao)+4))
	ej = -1
	bi = base.I32_rotl(kd&int32(int64(ej<<(uint((bg-ao)<<3)%32))^int64(ej))*-1028477379+bh, int32(17)) * 668265263
bS:
	ek = (int32(uint32(bi)>>15) ^ bi) * -2048144777
	el = (int32(uint32(ek)>>13) ^ ek) * -1028477379
	w = int32(uint32(el)>>16) ^ el
	goto B
ax:
	d1 = A + d0
	d2 = 0
	bb = d2
	d3 = d2
	P = A + 2
	bc = 374761393
bT:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(e+P+2))))
	d5 = int32(int64(d4&255<<(uint(bb)%32)) | int64(d3))
	d6 = bb + 8
	if d6 != 32 {
		am = d6
		bd = d5
		Q = bc
		goto bU
	}
	d7 = 0
	am = d7
	bd = d7
	Q = base.I32_rotl(d5*-1028477379+bc, int32(17)) * 668265263
bU:
	d8 = int32(uint32(d4) >> 8)
	if d8 == 0 {
		be = am
		bf = bd
		goto bV
	}
	d9 = int32(int64(d8<<(uint(am)%32)) | int64(bd))
	ea = am + 8
	if ea == 32 {
		goto bW
	}
	be = ea
	bf = d9
bV:
	if d1 <= P {
		goto bX
	}
	ed = be
	ee = bf
	ef = Q
bY:
	bb = ed
	d3 = ee
	P = P + 2
	bc = ef
	goto bT
bX:
	if be == 0 {
		R = Q
		goto s
	}
	R = base.I32_rotl(bf*-1028477379+Q, int32(17)) * 668265263
	goto s
bW:
	eb = base.I32_rotl(d9*-1028477379+Q, int32(17)) * 668265263
	ec = 0
	if P < d1 {
		ed = ec
		ee = ec
		ef = eb
		goto bY
	}
	R = eb
	goto s
P:
	if e7 == 0 {
		goto b
	}
	goto f
Q:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bZ
	}
	e5 = 2147483647
b0:
	if base.F64_ne(G, G) != 0 {
		goto b1
	}
	e6 = e5
b2:
	e7 = e6
	goto P
ay:
	if base.I32_wrap_i64(p) != 5 {
		goto b3
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if eS == 0 {
		goto b
	}
	kA = *(*int32)(unsafe.Add(a, _consts[5]))
	kB = *(*int32)(unsafe.Add(a, uint32(e+kA+ap*24)+8))
	av = kB + e + 17
	eT = eS
b4:
	kC = *(*int32)(unsafe.Add(a, uint32(av+-5)))
	if kC != base.I32_trunc_sat_f64_u(s) {
		goto b5
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if kD&255 == 5 {
		goto f
	}
b5:
	eU = eT + -1
	if eU == 0 {
		goto b
	}
	av = av + 12
	eT = eU
	goto b4
h:
	if D == 0 {
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(D-kz), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	e7 = base.I32_trunc_sat_f64_s(G)
	goto P
az:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if ev&8 != 0 {
		goto b6
	}
	if bj < 1 {
		goto b
	}
	S = C
b7:
	bk = e + S
	kh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if kh != w {
		goto b8
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if ew == base.I32_trunc_sat_f64_u(s) {
		D = S
		goto h
	}
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(bk+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(ew)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c7
	is = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = it
	ki = Fn3787(m, b+464, b+448)
	a = m.M
	if ki != 0 {
		D = S
		goto h
	}
b8:
	ex = S + 20
	if ex < ep {
		S = ex
		goto b7
	}
	goto b
aA:
	es = eq
	goto aB
b6:
	if ev&32 == 0 {
		goto b9
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iv
	ey = b + 2144
	kj = 0
	ez = *(*int32)(unsafe.Add(a, _consts[2]))
	lI = *(*float64)(unsafe.Add(a, uint32(b+512)))
	ar = ez + base.I32_trunc_sat_f64_u(lI)
	kk = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bl = ez + kk
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+19)))
	as = bm & 31
	eA = *(*int32)(unsafe.Add(a, uint32(ar)))
	eB = int32(1) << (uint(bm) % 32)
	if eB < 16 {
		at = kj
		goto R
	}
	if 15 < uint32(as) {
		goto ca
	}
	ae = base.F64_convert_i32_u(int32(5) << (uint(as) % 32))
cb:
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto S
	}
	at = base.I32_trunc_sat_f64_s(ae)
R:
	bn = int32(int64(bl) + int64(int32(20)<<(uint(bm)%32)))
	if at == 0 {
		goto cc
	}
	base.MemoryFill(m, bn, int32(0), at)
cc:
	if eA < 1 {
		goto cd
	}
	au = 0
ce:
	km = *(*int32)(unsafe.Add(a, uint32(bl+au*20)))
	eC = km
cf:
	T = eC & int32(int64(int32(2)<<(uint(as)%32))+int64(int32(-1)))
	if eB < 32769 {
		goto cg
	}
	eD = 2
	eE = bn + int32(uint32(T)>>(uint(eD)%32))*20 + T<<(uint(eD)%32)&12
	kn = *(*int32)(unsafe.Add(a, uint32(eE)))
	if kn != 0 {
		goto T
	}
	eF = au + 1
	*(*int32)(unsafe.Add(a, uint32(eE))) = eF
	bo = eF
ch:
	if bo != eA {
		au = bo
		goto ce
	}
cd:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(ey))) = c8
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = c8
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	kq = kp & 223
	*(*uint8)(unsafe.Add(a, uint32(ar)+4)) = uint8(kq)
b9:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e+C)+19)))
	eI = int32(int64(int32(20)<<(uint(bp)%32)) + int64(C))
	eJ = int32(1) << (uint(bp) % 32)
	eK = int32(int64(int32(2)<<(uint(bp)%32)) + int64(int32(-1)))
	U = w & eK
	kr = *(*int32)(unsafe.Add(a, _consts[2]))
	eL = kr + eI
	if eJ < 32769 {
		goto ci
	}
	eM = 2
	ks = *(*int32)(unsafe.Add(a, uint32(eL+int32(uint32(U)>>(uint(eM)%32))*20+U<<(uint(eM)%32)&12)))
	bq = ks
cj:
	if bq == 0 {
		goto b
	}
	eN = bq
	eO = U
ck:
	br = C + -20 + eN*20
	bs = e + br
	ku = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ku != w {
		goto cl
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if eP == base.I32_trunc_sat_f64_u(s) {
		D = br
		goto h
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(eP)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c9
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ix
	kv = Fn3787(m, b+496, b+480)
	a = m.M
	if kv != 0 {
		D = br
		goto h
	}
cl:
	V = (eO + 1) & eK
	kw = *(*int32)(unsafe.Add(a, _consts[2]))
	eQ = kw + eI
	if eJ < 32769 {
		goto cm
	}
	eR = 2
	kx = *(*int32)(unsafe.Add(a, uint32(eQ+int32(uint32(V)>>(uint(eR)%32))*20+V<<(uint(eR)%32)&12)))
	bt = kx
cn:
	if bt != 0 {
		eN = bt
		eO = V
		goto ck
	}
	goto b
S:
	kl = Fn3683(m, ae)
	a = m.M
	at = kl
	goto R
ca:
	ae = base.F64_convert_i32_s(int32(10) << (uint(as) % 32))
	goto cb
co:
	eH = au + 1
	*(*uint16)(unsafe.Add(a, uint32(eG))) = uint16(eH)
	bo = eH
	goto ch
T:
	eC = T + 1
	goto cf
cg:
	eG = bn + T>>3*20 + T<<1&14
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	if ko == 0 {
		goto co
	}
	goto T
ci:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(eL+U>>3*20+U<<1&14))))
	bq = kt
	goto cj
cm:
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(eQ+V>>3*20+V<<1&14))))
	bt = ky
	goto cn
b3:
	if ap == 1 {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, _consts[5]))
	eW = ap * 24
	eX = eV + eW
	eY = e + eX
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(eY)+6)))
	if 11 < uint32(aw) {
		goto cp
	}
	if aw == 0 {
		goto b
	}
	kE = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	bu = e + kE + 8
	bv = 0
cq:
	kF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if kF == w {
		goto cr
	}
	eZ = bv + 1
	if aw != eZ {
		bu = bu + 12
		bv = eZ
		goto cq
	}
	goto b
U:
	kH = *(*int32)(unsafe.Add(a, uint32(e+e2+eW)+8))
	e3 = e + kH + e1*12
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if e4 == base.I32_trunc_sat_f64_u(s) {
		goto f
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(e3+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(e4)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = da
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iz
	kI = Fn3787(m, b+544, b+528)
	a = m.M
	if kI == 0 {
		goto b
	}
	goto f
cr:
	e1 = bv + 1
	e2 = eV
	goto U
cp:
	e0 = Fn2050(m, eX, aw, w)
	a = m.M
	if e0 == 0 {
		goto b
	}
	kG = *(*int32)(unsafe.Add(a, _consts[5]))
	e1 = e0
	e2 = kG
	goto U
bZ:
	e5 = -2147483648
	goto b0
b1:
	e6 = 0
	goto b2
ao:
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iN
	Fn1531(m, b+2144, b+192, b+176, b+160, v)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto ap
ar:
	e8 = bx
	goto as
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(aJ)
	bX = base.F64_convert_i32_s(d)
	if -1 < d {
		aK = d
		goto cs
	}
	if base.F64_gt(bX, float64(0)) != 0 {
		goto ct
	}
	fZ = 0
cu:
	aK = fZ
cs:
	if 2147483646 < uint32(aK) {
		goto V
	}
	if base.F64_ne(bX, base.F64_convert_i32_u(aK)) != 0 {
		goto V
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i8
	Fn3771(m, aJ, aK, b+208)
	a = m.M
	goto d
j:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i2
	lr = *(*int32)(unsafe.Add(a, _consts[5]))
	lN = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	fW = f + base.I32_trunc_sat_f64_u(lN)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(fW)+6)))
	if bU != 0 {
		goto cv
	}
	fX = fW + 12
cw:
	ls = *(*int32)(unsafe.Add(a, uint32(fX)))
	if bU != 0 {
		goto cx
	}
	fY = 20
cy:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(f+ls+(ad+-1)*fY+16))))
	if lt&2 == 0 {
		goto ad
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i6
	Fn1773(m, b+2144, b+304, b+288)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = base.I32_trunc_sat_f64_u(lO)
	goto r
W:
	if base.F64_lt(H, float64(0)) != 0 {
		goto cz
	}
	fU = 2147483647
cA:
	if base.F64_ne(H, H) != 0 {
		goto cB
	}
	bR = fU
cC:
	if bR != 0 {
		ad = bR
		goto j
	}
	goto c
ae:
	if base.I32_wrap_i64(q) != 5 {
		goto cD
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if fJ == 0 {
		goto c
	}
	lc = 0
	ld = *(*int32)(unsafe.Add(a, _consts[5]))
	le = *(*int32)(unsafe.Add(a, uint32(f+ld+aA*24)+8))
	aG = le + f + 17
	bO = lc
cE:
	lf = *(*int32)(unsafe.Add(a, uint32(aG+-5)))
	if lf != base.I32_trunc_sat_f64_u(t) {
		goto cF
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if lg&255 == 5 {
		goto cG
	}
cF:
	fK = bO + 1
	if fJ != fK {
		aG = aG + 12
		bO = fK
		goto cE
	}
	goto c
g:
	if F == 0 {
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(F-lb), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto W
	}
	fI = base.I32_trunc_sat_f64_s(H)
	if fI != 0 {
		ad = fI
		goto j
	}
	goto c
af:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if fq&8 != 0 {
		goto cH
	}
	if bE < 1 {
		goto c
	}
	aa = Z
cI:
	bF = f + aa
	kX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if kX != x {
		goto cJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if fr == base.I32_trunc_sat_f64_u(t) {
		F = aa
		goto g
	}
	db = int64(*(*uint8)(unsafe.Add(a, uint32(bF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fr)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = db
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iR
	kY = Fn3787(m, b+336, b+320)
	a = m.M
	if kY != 0 {
		F = aa
		goto g
	}
cJ:
	fs = aa + 20
	if fs < fk {
		aa = fs
		goto cI
	}
	goto c
ag:
	fn = fl
	goto ah
cH:
	if fq&32 == 0 {
		goto cK
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iT
	ft = b + 2144
	kZ = 0
	fu = *(*int32)(unsafe.Add(a, _consts[2]))
	lK = *(*float64)(unsafe.Add(a, uint32(b+384)))
	aC = fu + base.I32_trunc_sat_f64_u(lK)
	k0 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bG = fu + k0
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	aD = bH & 31
	fv = *(*int32)(unsafe.Add(a, uint32(aC)))
	fw = int32(1) << (uint(bH) % 32)
	if fw < 16 {
		aE = kZ
		goto X
	}
	if 15 < uint32(aD) {
		goto cL
	}
	af = base.F64_convert_i32_u(int32(5) << (uint(aD) % 32))
cM:
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	aE = base.I32_trunc_sat_f64_s(af)
X:
	bI = int32(int64(bG) + int64(int32(20)<<(uint(bH)%32)))
	if aE == 0 {
		goto cN
	}
	base.MemoryFill(m, bI, int32(0), aE)
cN:
	if fv < 1 {
		goto cO
	}
	aF = 0
cP:
	k2 = *(*int32)(unsafe.Add(a, uint32(bG+aF*20)))
	fx = k2
cQ:
	ab = fx & int32(int64(int32(2)<<(uint(aD)%32))+int64(int32(-1)))
	if fw < 32769 {
		goto cR
	}
	fy = 2
	fz = bI + int32(uint32(ab)>>(uint(fy)%32))*20 + ab<<(uint(fy)%32)&12
	k3 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if k3 != 0 {
		goto Z
	}
	fA = aF + 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	bJ = fA
cS:
	if bJ != fv {
		aF = bJ
		goto cP
	}
cO:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(ft))) = dc
	*(*int64)(unsafe.Add(a, uint32(ft)+8)) = dc
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	k6 = k5 & 223
	*(*uint8)(unsafe.Add(a, uint32(aC)+4)) = uint8(k6)
cK:
	fD = f + Z
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+19)))
	fE = int32(int64(fD) + int64(int32(20)<<(uint(bK)%32)))
	fF = x
cT:
	ac = fF & int32(int64(int32(2)<<(uint(bK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bK)%32) < 32769 {
		goto cU
	}
	fG = 2
	k7 = *(*int32)(unsafe.Add(a, uint32(fE+int32(uint32(ac)>>(uint(fG)%32))*20+ac<<(uint(fG)%32)&12)))
	bL = k7
cV:
	if bL == 0 {
		goto c
	}
	bM = Z + -20 + bL*20
	bN = f + bM
	k9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if k9 != x {
		goto cW
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if fH == base.I32_trunc_sat_f64_u(t) {
		F = bM
		goto g
	}
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fH)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dd
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iV
	la = Fn3787(m, b+368, b+352)
	a = m.M
	if la != 0 {
		F = bM
		goto g
	}
cW:
	fF = ac + 1
	goto cT
Y:
	k1 = Fn3683(m, af)
	a = m.M
	aE = k1
	goto X
cL:
	af = base.F64_convert_i32_s(int32(10) << (uint(aD) % 32))
	goto cM
cX:
	fC = aF + 1
	*(*uint16)(unsafe.Add(a, uint32(fB))) = uint16(fC)
	bJ = fC
	goto cS
Z:
	fx = ab + 1
	goto cQ
cR:
	fB = bI + ab>>3*20 + ab<<1&14
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(fB))))
	if k4 == 0 {
		goto cX
	}
	goto Z
cU:
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(fE+ac>>3*20+ac<<1&14))))
	bL = k8
	goto cV
cG:
	ad = bO + 1
	goto j
cD:
	if aA == 1 {
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, _consts[5]))
	fM = aA * 24
	fN = fL + fM
	fO = f + fN
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(fO)+6)))
	if 11 < uint32(aH) {
		goto cY
	}
	if aH == 0 {
		goto c
	}
	lh = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	bP = f + lh + 8
	bQ = 0
cZ:
	li = *(*int32)(unsafe.Add(a, uint32(bP)))
	if li == x {
		goto c0
	}
	fP = bQ + 1
	if aH != fP {
		bP = bP + 12
		bQ = fP
		goto cZ
	}
	goto c
aa:
	lk = *(*int32)(unsafe.Add(a, uint32(f+fR+fM)+8))
	fS = f + lk + aI*12
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fT == base.I32_trunc_sat_f64_u(t) {
		ad = aI
		goto j
	}
	de = int64(*(*uint8)(unsafe.Add(a, uint32(fS+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fT)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = de
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iX
	ll = Fn3787(m, b+416, b+400)
	a = m.M
	if ll != 0 {
		ad = aI
		goto j
	}
	goto c
c0:
	aI = bQ + 1
	fR = fL
	goto aa
cY:
	fQ = Fn2050(m, fN, aH, x)
	a = m.M
	if fQ == 0 {
		goto c
	}
	lj = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = fQ
	fR = lj
	goto aa
cz:
	fU = -2147483648
	goto cA
cB:
	bR = 0
	goto cC
cv:
	fX = f + lr + bU*24 + 8
	goto cw
cx:
	fY = 12
	goto cy
ct:
	fZ = -1
	goto cu
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = bX
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = df
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = df
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jd
	Fn1764(m, b+2048, b+256, b+240, b+224)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1861(m *base.Module) int32 {
	b := m.M
	var dz, dA, a, dB, dC, H, dD, o, I, J, dE, K, dF, p, L, N int32
	var dG, dH, dI, dJ, dK, dL, O, dM, q, P, Q, dN, R, dO, r, S int32
	var T, dP, dQ, dR, dS, dT, dU, U, dV, s, V, W, dW, X, dX, t int32
	var Y, Z, dY, dZ, d0, d1, aa, ab, ac, u, l, d2, d3, d4, k, v int32
	var ad, ae, af, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, ag, gk int32
	var w, ah, ai, gl, aj, gm, x, ak, al, gn, gp, gq, gr, gs, gt int32
	var c, d, e, f, g, h, am, i, j float64
	var an, ao, ap, aq, ar, y, as, at, au, av, aw, z, ax, ay, az, gu int64
	var gv, gw, gx, gy, aA, aB, aC, aD, aE, A, aF, aG, aH, aI, aJ, B int64
	var aK, aL, aM, gz, gA, gB, gC, gD, aN, aO, aP, aQ, aR, C, aS, aT int64
	var aU, aV, aW, D, aX, aY, aZ, gE, gF, gG, a0, E, a1, a2, a3, a4 int64
	var a5, a6, gH, gI, a7, a8, a9, ba, gJ, gK, bb, bc, n, gL, gM, bd int64
	var be, gN, gO, gP, gQ, bf, bg, bh, bi, gR, gS, gT, gU, gV, bj, bk int64
	var gW, gX, gY, gZ, bl, bm, g0, g1, g2, g3, bn, bo, g4, g5, g6, g7 int64
	var bp, bq, g8, g9, ha, hb, br, bs, hc, hd, he, hf, bt, bu, hg, hh int64
	var hi, hj, bv, bw, hk, hl, hm, hn, bx, by, ho, hp, hq, hr, bz, bA int64
	var hs, ht, hu, hv, bB, bC, bD, bE, hw, hx, hy, hz, hA, bF, bG, hB int64
	var hC, hD, hE, bH, bI, bJ, bK, hF, hG, bL, bM, bN, bO, hH, hI, bP int64
	var bQ, hJ, hK, hL, hM, bR, bS, hN, hO, hP, hQ, bT, bU, hR, hS, hT int64
	var hU, bV, bW, bX, bY, hV, hW, bZ, b0, b1, b2, hX, hY, b3, b4, b5 int64
	var b6, hZ, h0, b7, b8, h1, h2, h3, h4, b9, ca, cb, cc, h5, h6, cd int64
	var ce, cf, cg, h7, h8, ch, ci, h9, ia, ib, ic, cj, ck, cl, cm, id int64
	var ie, cn, co, cp, cq, ig, ih, cr, cs, ct, cu, ii, ij, cv, cw, cx int64
	var cy, ik, il, cz, cA, cB, cC, im, in, cD, cE, cF, cG, io, ip, cH int64
	var cI, cJ, cK, iq, ir, is, it, cL, iu, iv, iw, ix, iy, cM, cN, iz int64
	var iA, iB, iC, cO, cP, iD, iE, iF, iG, cQ, cR, iH, iI, iJ, iK, cS int64
	var cT, cU, cV, iL, iM, cW, cX, cY, cZ, iN, iO, iP, iQ, iR, c0, c1 int64
	var iS, iT, iU, iV, c2, c3, c4, c5, iW, iX, iY, iZ, i0, c6, c7, i1 int64
	var i2, i3, i4, c8, c9, da, db, i5, i6, i7, i8, i9, dc, dd, ja, jb int64
	var jc, jd, de, je, jf, jg, jh, ji, df, jj, jk, jl, jm, jn, dg, dh int64
	var di, jo, jp, jq, jr, js, dj, dk, dl, jt, ju, jv, jw, jx, dm, dn int64
	var do, dp, dq, F, dr, ds, dt, du, dv, G, dw, dx, dy, jy, jz, jA int64
	var jB, jC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dG, dJ, dK, dP, dS, dT, dY, ea, ek, eo, es, ew, eA, eE, eI, eM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eY, e2, e6, fd, fj, fA, fE, fI, ga, gd, ge, gh, gi, gn, gr, gs
	dz = 0
	dA = m.G0
	a = dA - 4416
	m.G0 = a
	dB = *(*int32)(unsafe.Add(b, _consts[42]))
	if dB == dz {
		goto A
	}
	c = *(*float64)(unsafe.Add(b, _consts[48]))
	an = *(*int64)(unsafe.Add(b, _consts[49]))
	ao = an + -1
	if 3 < uint64(ao) {
		goto b
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	ap = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ap) {
		goto C
	}
	aq = ap
D:
	y = aq
j:
	d = *(*float64)(unsafe.Add(b, _consts[50]))
	as = *(*int64)(unsafe.Add(b, _consts[51]))
	at = as + -1
	if 3 < uint64(at) {
		goto c
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	au = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(au) {
		goto F
	}
	av = au
G:
	z = av
k:
	if y == z {
		goto H
	}
	dG = 0
	dH = *(*int32)(unsafe.Add(b, _consts[42]))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_convert_i32_u(dH)
	ax = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = ax
	ay = 4677941489605541888
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = az
	gu = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = gu
	gv = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = gw
	Fn1531(m, a+4400, a+2720, a+2704, a+2688, 10)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = 0
	gx = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, _consts[50])) = gx
	dK = 8
	gy = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, _consts[51])) = gy
H:
	e = *(*float64)(unsafe.Add(b, _consts[56]))
	aA = *(*int64)(unsafe.Add(b, _consts[57]))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto d
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	aC = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aC) {
		goto J
	}
	aD = aC
K:
	A = aD
l:
	f = *(*float64)(unsafe.Add(b, _consts[58]))
	aF = *(*int64)(unsafe.Add(b, _consts[59]))
	aG = aF + -1
	if 3 < uint64(aG) {
		goto e
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto L
	}
	aH = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aH) {
		goto M
	}
	aI = aH
N:
	B = aI
m:
	if A == B {
		goto O
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(b, _consts[42]))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = base.F64_convert_i32_u(dQ)
	aK = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = aK
	aL = 4677943688628797440
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aM
	gz = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gz
	gA = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = gB
	Fn1531(m, a+4400, a+2672, a+2656, a+2640, 10)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = 0
	gC = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, _consts[58])) = gC
	dT = 8
	gD = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, _consts[59])) = gD
O:
	g = *(*float64)(unsafe.Add(b, _consts[64]))
	aN = *(*int64)(unsafe.Add(b, _consts[65]))
	aO = aN + -1
	if 3 < uint64(aO) {
		goto f
	}
	switch base.I32_wrap_i64(aO) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto P
	}
	aP = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aP) {
		goto Q
	}
	aQ = aP
R:
	C = aQ
n:
	h = *(*float64)(unsafe.Add(b, _consts[66]))
	aS = *(*int64)(unsafe.Add(b, _consts[67]))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto g
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto S
	}
	aU = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aU) {
		goto T
	}
	aV = aU
U:
	D = aV
o:
	if C == D {
		goto p
	}
	dY = 0
	dZ = *(*int32)(unsafe.Add(b, _consts[42]))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = base.F64_convert_i32_u(dZ)
	aX = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = aX
	aY = 4677944788140425216
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aZ
	gE = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = gE
	gF = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = gG
	Fn1798(m, a+4400, a+2624, a+2608, a+2592)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
V:
	gr = 8
	jB = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, _consts[67])) = jB
	gs = 0
	jC = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, _consts[66])) = jC
p:
	gt = *(*int32)(unsafe.Add(b, _consts[42]))
	m.G0 = a + 4416
	return gt
A:
	d1 = *(*int32)(unsafe.Add(b, _consts[2]))
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[43])))
	ab = 7
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(aa<<1)+uint32(_consts[8]))))
	u = aa * 12
	l = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[9])))
	d2 = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[10])))
	if uint32(d2) <= uint32(l) {
		goto W
	}
	*(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[9]))) = l + ac
	d3 = *(*int32)(unsafe.Add(b, _consts[11]))
	*(*uint8)(unsafe.Add(b, uint32(d3+int32(uint32(l)>>4)))) = uint8(ab)
	k = l
X:
	v = d1 + k
	*(*int32)(unsafe.Add(b, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(v))) = 281474984050688
	ad = k + 16
	ae = 2147483647
	if uint32(ad) < uint32(ae) {
		goto Y
	}
	af = ae
Z:
	*(*int32)(unsafe.Add(b, uint32(v)+12)) = af
	*(*int32)(unsafe.Add(b, _consts[42])) = k
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = base.F64_convert_i32_u(k)
	a0 = 4677945887652052992
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = a0
	E = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = E
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = E
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = a2
	Fn1811(m, a+4400, a+2576, a+2560, a+2544, 10)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	a3 = 4677948086675308544
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = a4
	a5 = 9218868437227405312
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = a5
	a6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = a6
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = gI
	Fn1811(m, a+4400, a+2528, a+2512, a+2496, 0)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	a7 = 4677950285698564096
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = a8
	a9 = 9221120237041090560
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = a9
	ba = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ba
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = gK
	Fn1811(m, a+4400, a+2480, a+2464, a+2448, 0)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bb = 4647925921678884864
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = bb
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = bc
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = n
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = gM
	Fn1811(m, a+4400, a+2432, a+2416, a+2400, 0)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = 4676812291163815936
	d9 = *(*int32)(unsafe.Add(b, _consts[73]))
	if d9 != 0 {
		goto aa
	}
	ea = Fn1813(m)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
aa:
	bd = 6
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = bd
	be = 4679800763768111104
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = be
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gQ
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bd
	Fn1811(m, a+4400, a+2384, a+2368, a+2352, 10)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = 4676822186768465920
	ed = *(*int32)(unsafe.Add(b, _consts[74]))
	if ed != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(b, _consts[74])) = 1
	bf = 4679801313523924992
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bf
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bg
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = bh
	Fn1767(m, a+4400, a+2336)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = 4645322278144311296
	ef = Fn1818(m)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = base.F64_convert_i32_u(ef)
	bi = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bi
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = gV
	Fn1531(m, a+4336, a+2320, a+2304, a+2288, 0)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
ab:
	bj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bj
	bk = 4679801313523924992
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bk
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bj
	Fn1811(m, a+4400, a+2272, a+2256, a+2240, 10)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = 4676828783838232576
	ej = *(*int32)(unsafe.Add(b, _consts[83]))
	if ej != 0 {
		goto ac
	}
	ek = Fn1819(m)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
ac:
	bl = 6
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bl
	bm = 4679801863279738880
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bm
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = g3
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bl
	Fn1811(m, a+4400, a+2224, a+2208, a+2192, 10)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = 4676819987745210368
	en = *(*int32)(unsafe.Add(b, _consts[84]))
	if en != 0 {
		goto ad
	}
	eo = Fn1810(m)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
ad:
	bn = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bn
	bo = 4679802413035552768
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bo
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = g7
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bn
	Fn1811(m, a+4400, a+2176, a+2160, a+2144, 10)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4677951385210191872
	er = *(*int32)(unsafe.Add(b, _consts[85]))
	if er != 0 {
		goto ae
	}
	es = Fn1808(m)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
ae:
	bp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bp
	bq = 4679800214012297216
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = bq
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bp
	Fn1811(m, a+4400, a+2128, a+2112, a+2096, 10)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = 4677954683745075200
	ev = *(*int32)(unsafe.Add(b, _consts[86]))
	if ev != 0 {
		goto af
	}
	ew = Fn1846(m)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
af:
	br = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = br
	bs = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = bs
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = br
	Fn1811(m, a+4400, a+2080, a+2064, a+2048, 10)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = 4677956882768330752
	ez = *(*int32)(unsafe.Add(b, _consts[87]))
	if ez != 0 {
		goto ag
	}
	eA = Fn1835(m)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
ag:
	bt = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = bt
	bu = 4679807360837877760
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = bu
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = hj
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bt
	Fn1811(m, a+4400, a+2032, a+2016, a+2000, 10)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = 4677960181303214080
	eD = *(*int32)(unsafe.Add(b, _consts[88]))
	if eD != 0 {
		goto ah
	}
	eE = Fn1844(m)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
ah:
	bv = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = bv
	bw = 4679810109616947200
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = bw
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = hn
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bv
	Fn1811(m, a+4400, a+1984, a+1968, a+1952, 10)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = 4677962380326469632
	eH = *(*int32)(unsafe.Add(b, _consts[89]))
	if eH != 0 {
		goto ai
	}
	eI = Fn1833(m)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
ai:
	bx = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bx
	by = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = by
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = hr
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bx
	Fn1811(m, a+4400, a+1936, a+1920, a+1904, 10)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = 4678704550675218432
	eL = *(*int32)(unsafe.Add(b, _consts[90]))
	if eL != 0 {
		goto aj
	}
	eM = Fn1848(m)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
aj:
	bz = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bz
	bA = 4679811209128574976
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = bA
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = hv
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bz
	Fn1811(m, a+4400, a+1888, a+1872, a+1856, 10)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = 4676817788721954816
	eP = *(*int32)(unsafe.Add(b, _consts[91]))
	if eP != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(b, _consts[91])) = 1
	bB = 4679802962791366656
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bB
	bC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bC
	bD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = bD
	Fn1767(m, a+4400, a+1840)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = 4645322278144311296
	eR = Fn1821(m)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = base.F64_convert_i32_u(eR)
	bE = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bE
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = hA
	Fn1531(m, a+4336, a+1824, a+1808, a+1792, 0)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
ak:
	bF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bF
	bG = 4679802962791366656
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = bG
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bF
	Fn1811(m, a+4400, a+1776, a+1760, a+1744, 10)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bH = 4677964579349725184
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = bH
	bI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = bI
	bJ = 4679763380372766720
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bJ
	bK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bK
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = hG
	Fn1811(m, a+4400, a+1728, a+1712, a+1696, 10)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bL = 4677967877884608512
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bL
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bM
	bN = 4679763930128580608
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = bN
	bO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bO
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = hI
	Fn1811(m, a+4400, a+1680, a+1664, a+1648, 10)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = 4677771065303236608
	eX = *(*int32)(unsafe.Add(b, _consts[92]))
	if eX != 0 {
		goto al
	}
	eY = Fn1822(m)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
al:
	bP = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bP
	bQ = 4679803512547180544
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = bQ
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bP
	Fn1811(m, a+4400, a+1632, a+1616, a+1600, 10)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = 4676832082373115904
	e1 = *(*int32)(unsafe.Add(b, _consts[93]))
	if e1 != 0 {
		goto am
	}
	e2 = Fn1824(m)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
am:
	bR = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = bR
	bS = 4679804062302994432
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = bS
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bR
	Fn1811(m, a+4400, a+1584, a+1568, a+1552, 10)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = 4676824385791721472
	e5 = *(*int32)(unsafe.Add(b, _consts[94]))
	if e5 != 0 {
		goto an
	}
	e6 = Fn1827(m)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
an:
	bT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = bT
	bU = 4679804612058808320
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = bU
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = hU
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bT
	Fn1811(m, a+4400, a+1536, a+1520, a+1504, 10)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	bV = 4677971176419491840
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = bV
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = bW
	bX = 4680282899616890880
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = bX
	bY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bY
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = hW
	Fn1811(m, a+4400, a+1488, a+1472, a+1456, 10)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bZ = 4677973375442747392
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = b0
	b1 = 4680282349861076992
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = b1
	b2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = b2
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = hY
	Fn1811(m, a+4400, a+1440, a+1424, a+1408, 10)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	b3 = 4677975574466002944
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = b4
	b5 = 4680283449372704768
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = b5
	b6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = b6
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = h0
	Fn1811(m, a+4400, a+1392, a+1376, a+1360, 10)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = 4676810092140560384
	fc = *(*int32)(unsafe.Add(b, _consts[95]))
	if fc != 0 {
		goto ao
	}
	fd = Fn1829(m)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
ao:
	b7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = b7
	b8 = 4679805161814622208
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = b8
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = h4
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = b7
	Fn1811(m, a+4400, a+1344, a+1328, a+1312, 10)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	b9 = 4677977773489258496
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = b9
	ca = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ca
	cb = 4679764479884394496
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = cb
	cc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cc
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = h6
	Fn1811(m, a+4400, a+1296, a+1280, a+1264, 10)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cd = 4677981072024141824
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = cd
	ce = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = ce
	cf = 4679765029640208384
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = cf
	cg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cg
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = h8
	Fn1811(m, a+4400, a+1248, a+1232, a+1216, 10)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = 4676840878466138112
	fi = *(*int32)(unsafe.Add(b, _consts[96]))
	if fi != 0 {
		goto ap
	}
	fj = Fn1831(m)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
ap:
	ch = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ch
	ci = 4679805711570436096
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = ci
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ch
	Fn1811(m, a+4400, a+1200, a+1184, a+1168, 10)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cj = 4677984370559025152
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = cj
	ck = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ck
	cl = 4679765579396022272
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = cl
	cm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cm
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ie
	Fn1811(m, a+4400, a+1152, a+1136, a+1120, 10)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cn = 4677987669093908480
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = cn
	co = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = co
	cp = 4679766129151836160
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = cp
	cq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cq
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ih
	Fn1811(m, a+4400, a+1104, a+1088, a+1072, 10)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cr = 4677990967628791808
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = cr
	cs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = cs
	ct = 4679766678907650048
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ct
	cu = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cu
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ij
	Fn1811(m, a+4400, a+1056, a+1040, a+1024, 10)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cv = 4677994266163675136
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = cv
	cw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = cw
	cx = 4679767228663463936
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = cx
	cy = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cy
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = il
	Fn1811(m, a+4400, a+1008, a+992, a+976, 10)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cz = 4677997564698558464
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = cz
	cA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = cA
	cB = 4679767778419277824
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = cB
	cC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cC
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = in
	Fn1811(m, a+4400, a+960, a+944, a+928, 10)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cD = 4678000863233441792
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = cD
	cE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = cE
	cF = 4679768328175091712
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = cF
	cG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cG
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ip
	Fn1811(m, a+4400, a+912, a+896, a+880, 10)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = 4678004161768325120
	fs = *(*int32)(unsafe.Add(b, _consts[97]))
	if fs != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(b, _consts[97])) = 1
	cH = 4679806261326249984
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = cH
	cI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cI
	Fn1767(m, a+4400, a+864)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
aq:
	cJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = cJ
	cK = 4679806261326249984
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = cK
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = it
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cJ
	Fn1811(m, a+4400, a+848, a+832, a+816, 10)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = 4676829883349860352
	fv = *(*int32)(unsafe.Add(b, _consts[98]))
	if fv != 0 {
		am = float64(73800)
		goto ar
	}
	fw = Fn2094(m)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	am = base.F64_convert_i32_u(fw)
ar:
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = am
	cL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = cL
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ix
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cL
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = iy
	Fn1811(m, a+4400, a+800, a+784, a+768, 10)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = 4676833181884743680
	fz = *(*int32)(unsafe.Add(b, _consts[99]))
	if fz != 0 {
		goto as
	}
	fA = Fn1838(m)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
as:
	cM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = cM
	cN = 4679808460349505536
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = cN
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cM
	Fn1811(m, a+4400, a+752, a+736, a+720, 10)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = 4676826584814977024
	fD = *(*int32)(unsafe.Add(b, _consts[100]))
	if fD != 0 {
		goto at
	}
	fE = Fn1840(m)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
at:
	cO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = cO
	cP = 4679809010105319424
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = cP
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = iG
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cO
	Fn1811(m, a+4400, a+704, a+688, a+672, 10)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = 4676843077489393664
	fH = *(*int32)(unsafe.Add(b, _consts[101]))
	if fH != 0 {
		goto au
	}
	fI = Fn1842(m)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
au:
	cQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = cQ
	cR = 4679809559861133312
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = cR
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = iK
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cQ
	Fn1811(m, a+4400, a+656, a+640, a+624, 10)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cS = 4678012957861347328
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = cS
	cT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = cT
	cU = 4680281800105263104
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = cU
	cV = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cV
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = iM
	Fn1811(m, a+4400, a+608, a+592, a+576, 10)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = 4676834281396371456
	fM = *(*int32)(unsafe.Add(b, _consts[102]))
	if fM != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(b, _consts[102])) = 1
	cW = 4679811758884388864
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = cW
	cX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cX
	cY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = cY
	Fn1767(m, a+4400, a+560)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = 4645322278144311296
	fO = Fn1851(m)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = base.F64_convert_i32_u(fO)
	cZ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cZ
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = iR
	Fn1531(m, a+4336, a+544, a+528, a+512, 0)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
av:
	c0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c0
	c1 = 4679811758884388864
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c1
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = iV
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c0
	Fn1811(m, a+4400, a+496, a+480, a+464, 10)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = 4676838679442882560
	fS = *(*int32)(unsafe.Add(b, _consts[103]))
	if fS != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(b, _consts[103])) = 1
	c2 = 4679812308640202752
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = c2
	c3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c3
	c4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c4
	Fn1767(m, a+4400, a+448)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = 4645322278144311296
	fU = Fn1852(m)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = base.F64_convert_i32_u(fU)
	c5 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c5
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = i0
	Fn1531(m, a+4336, a+432, a+416, a+400, 0)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
aw:
	c6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c6
	c7 = 4679812308640202752
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c7
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i4
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c6
	Fn1811(m, a+4400, a+384, a+368, a+352, 10)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = 4676836480419627008
	fY = *(*int32)(unsafe.Add(b, _consts[104]))
	if fY != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(b, _consts[104])) = 1
	c8 = 4679812858396016640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = c8
	c9 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c9
	da = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = da
	Fn1767(m, a+4400, a+336)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = 4645322278144311296
	f0 = Fn1854(m)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = base.F64_convert_i32_u(f0)
	db = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = db
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = db
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i9
	Fn1531(m, a+4336, a+320, a+304, a+288, 0)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
ax:
	dc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = dc
	dd = 4679812858396016640
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = dd
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = jd
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dc
	Fn1811(m, a+4400, a+272, a+256, a+240, 10)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = 4676593488349888512
	f4 = Fn1826(m)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = base.F64_convert_i32_u(f4)
	de = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = de
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ji
	Fn1811(m, a+4400, a+224, a+208, a+192, 10)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = 4677338957233520640
	f7 = Fn1837(m)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(f7)
	df = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = df
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = jn
	Fn1811(m, a+4400, a+176, a+160, a+144, 10)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = 0
	gb = *(*int32)(unsafe.Add(b, _consts[42]))
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_convert_i32_u(gb)
	dg = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = dg
	dh = 4677941489605541888
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = dh
	di = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = di
	jo = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = jo
	jp = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = jq
	Fn1531(m, a+4400, a+128, a+112, a+96, 10)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = 0
	jr = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, _consts[50])) = jr
	ge = 8
	js = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, _consts[51])) = js
	gf = *(*int32)(unsafe.Add(b, _consts[42]))
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = base.F64_convert_i32_u(gf)
	dj = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = dj
	dk = 4677943688628797440
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = dk
	dl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dl
	jt = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = jt
	ju = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = jv
	Fn1531(m, a+4400, a+80, a+64, a+48, 10)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = 0
	jw = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, _consts[58])) = jw
	gi = 8
	jx = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, _consts[59])) = jx
	i = *(*float64)(unsafe.Add(b, _consts[64]))
	dm = *(*int64)(unsafe.Add(b, _consts[65]))
	dn = dm + -1
	if 3 < uint64(dn) {
		goto h
	}
	switch base.I32_wrap_i64(dn) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ay
	}
	do = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(do) {
		goto az
	}
	dp = do
aA:
	F = dp
q:
	j = *(*float64)(unsafe.Add(b, _consts[66]))
	dr = *(*int64)(unsafe.Add(b, _consts[67]))
	ds = dr + -1
	if 3 < uint64(ds) {
		goto i
	}
	switch base.I32_wrap_i64(ds) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aB
	}
	dt = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dt) {
		goto aC
	}
	du = dt
aD:
	G = du
r:
	if F == G {
		goto p
	}
	gn = 0
	gp = *(*int32)(unsafe.Add(b, _consts[42]))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = base.F64_convert_i32_u(gp)
	dw = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = dw
	dx = 4677944788140425216
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = dx
	dy = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dy
	jy = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, uint32(a))) = jy
	jz = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = jA
	Fn1798(m, a+4400, a+32, a+16, a)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto V
b:
	y = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
B:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
aE:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
aF:
	y = base.I64_extend_i32_u(J) | -2212217395085312
	goto j
C:
	aq = 9221120237041090560
	goto D
s:
	dC = 0
	H = Fn3674(m, dC, 4)
	b = m.M
	dD = *(*int32)(unsafe.Add(b, _consts[2]))
	o = H + dD
	ar = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = ar
	*(*int32)(unsafe.Add(b, uint32(o))) = base.F64_lt(c, float64(0))
	if uint64(ar) < 4294967296 {
		goto aG
	}
	I = 2
aH:
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = I
	J = H
	goto aF
aG:
	I = 1
	goto aH
c:
	z = as<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
E:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aI
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
aI:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
aJ:
	z = base.I64_extend_i32_u(N) | -2212217395085312
	goto k
F:
	av = 9221120237041090560
	goto G
t:
	dE = 0
	K = Fn3674(m, dE, 4)
	b = m.M
	dF = *(*int32)(unsafe.Add(b, _consts[2]))
	p = K + dF
	aw = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = aw
	*(*int32)(unsafe.Add(b, uint32(p))) = base.F64_lt(d, float64(0))
	if uint64(aw) < 4294967296 {
		goto aK
	}
	L = 2
aL:
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = L
	N = K
	goto aJ
aK:
	L = 1
	goto aL
a:
	return 0
d:
	A = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
I:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
aM:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aN:
	A = base.I64_extend_i32_u(Q) | -2212217395085312
	goto l
J:
	aD = 9221120237041090560
	goto K
u:
	dL = 0
	O = Fn3674(m, dL, 4)
	b = m.M
	dM = *(*int32)(unsafe.Add(b, _consts[2]))
	q = O + dM
	aE = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = aE
	*(*int32)(unsafe.Add(b, uint32(q))) = base.F64_lt(e, float64(0))
	if uint64(aE) < 4294967296 {
		goto aO
	}
	P = 2
aP:
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = P
	Q = O
	goto aN
aO:
	P = 1
	goto aP
e:
	B = aF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
L:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aQ
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
aQ:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	T = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aR:
	B = base.I64_extend_i32_u(T) | -2212217395085312
	goto m
M:
	aI = 9221120237041090560
	goto N
v:
	dN = 0
	R = Fn3674(m, dN, 4)
	b = m.M
	dO = *(*int32)(unsafe.Add(b, _consts[2]))
	r = R + dO
	aJ = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = aJ
	*(*int32)(unsafe.Add(b, uint32(r))) = base.F64_lt(f, float64(0))
	if uint64(aJ) < 4294967296 {
		goto aS
	}
	S = 2
aT:
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = S
	T = R
	goto aR
aS:
	S = 1
	goto aT
f:
	C = aN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
P:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
aU:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	W = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aV:
	C = base.I64_extend_i32_u(W) | -2212217395085312
	goto n
Q:
	aQ = 9221120237041090560
	goto R
w:
	dU = 0
	U = Fn3674(m, dU, 4)
	b = m.M
	dV = *(*int32)(unsafe.Add(b, _consts[2]))
	s = U + dV
	aR = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = aR
	*(*int32)(unsafe.Add(b, uint32(s))) = base.F64_lt(g, float64(0))
	if uint64(aR) < 4294967296 {
		goto aW
	}
	V = 2
aX:
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = V
	W = U
	goto aV
aW:
	V = 1
	goto aX
g:
	D = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto o
S:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto g
	}
aY:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	Z = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aZ:
	D = base.I64_extend_i32_u(Z) | -2212217395085312
	goto o
T:
	aV = 9221120237041090560
	goto U
x:
	dW = 0
	X = Fn3674(m, dW, 4)
	b = m.M
	dX = *(*int32)(unsafe.Add(b, _consts[2]))
	t = X + dX
	aW = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = aW
	*(*int32)(unsafe.Add(b, uint32(t))) = base.F64_lt(h, float64(0))
	if uint64(aW) < 4294967296 {
		goto a0
	}
	Y = 2
a1:
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = Y
	Z = X
	goto aZ
a0:
	Y = 1
	goto a1
W:
	d4 = Fn3696(m, ac, ab)
	b = m.M
	k = d4
	goto X
Y:
	af = ad
	goto Z
h:
	F = dm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto q
ay:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto h
	}
a2:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	ai = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a3:
	F = base.I64_extend_i32_u(ai) | -2212217395085312
	goto q
az:
	dp = 9221120237041090560
	goto aA
y:
	gj = 0
	ag = Fn3674(m, gj, 4)
	b = m.M
	gk = *(*int32)(unsafe.Add(b, _consts[2]))
	w = ag + gk
	dq = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = dq
	*(*int32)(unsafe.Add(b, uint32(w))) = base.F64_lt(i, float64(0))
	if uint64(dq) < 4294967296 {
		goto a4
	}
	ah = 2
a5:
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = ah
	ai = ag
	goto a3
a4:
	ah = 1
	goto a5
i:
	G = dr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto r
aB:
	if base.F64_ge(j, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto i
	}
a6:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	al = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
a7:
	G = base.I64_extend_i32_u(al) | -2212217395085312
	goto r
aC:
	du = 9221120237041090560
	goto aD
z:
	gl = 0
	aj = Fn3674(m, gl, 4)
	b = m.M
	gm = *(*int32)(unsafe.Add(b, _consts[2]))
	x = aj + gm
	dv = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = dv
	*(*int32)(unsafe.Add(b, uint32(x))) = base.F64_lt(j, float64(0))
	if uint64(dv) < 4294967296 {
		goto a8
	}
	ak = 2
a9:
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = ak
	al = aj
	goto a7
a8:
	ak = 1
	goto a9
}

package p10

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p9"
	"unsafe"
)

func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, w, d, e, i, x, y, f, j, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L int32
	var c, N, O, k, P, Q, R, S, T, U, l, V, W, X, Y, Z int64
	var aa, n, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, o, as, at, au, av, aw, ax, ay, az, aA, aB, aC, p int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var g, q, h, r, aO, aP float64
	s = m.G0
	b = s - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t-(b+448)) < 131073 {
		goto e
	}
	Fn1428(m, b+448)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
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
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	Fn3808(m, l0, b+352, 169744, 1647080)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	d = w + l1
	g = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = g
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if k != 1 {
		goto f
	}
	if e != 1 {
		goto b
	}
	if base.F64_ne(q, g) != 0 {
		goto b
	}
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	Fn3808(m, b+2496, b+256, 155784, 1647224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aO
	n = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	Fn3808(m, b+400, b+240, 214712, 1647296)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	Fn3808(m, b+384, b+224, 169744, 1647368)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	Fn3808(m, b+368, b+208, 173872, 1647440)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn2470(m, b+2496, b+192, b+176, b+160, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aD
	if base.I32_wrap_i64(p) != 0 {
		goto h
	}
	Fn3696(m, 42, 84208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	Fn3808(m, b+2496, b+128, 155784, 1647512)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aP
	o = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	Fn3808(m, b+400, b+112, 92024, 1647584)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn3808(m, b+384, b+96, 173872, 1647656)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn2465(m, b+2496, b+80, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aC
	goto g
b:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	Fn3808(m, b+432, b+304, 169744, 1647152)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = h
	r = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if l != 1 {
		goto i
	}
	if f != 1 {
		goto d
	}
	if base.F64_ne(r, h) != 0 {
		goto d
	}
	goto c
f:
	i = base.I32_wrap_i64(k)
	if i&-129 != 67 {
		goto j
	}
	if e&127 == 67 {
		goto k
	}
j:
	if i != e {
		goto b
	}
	if base.I32_trunc_sat_f64_u(q) != base.I32_trunc_sat_f64_u(g) {
		goto b
	}
	goto c
k:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	x = Fn3789(m, b+336, b+320)
	a = m.M
	if x != 0 {
		goto c
	}
	goto b
i:
	j = base.I32_wrap_i64(l)
	if j&-129 != 67 {
		goto l
	}
	if f&127 == 67 {
		goto m
	}
l:
	if j != f {
		goto d
	}
	if base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(h) {
		goto c
	}
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	z = Fn3789(m, b+288, b+272)
	a = m.M
	if z == 0 {
		goto d
	}
	goto c
h:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	Fn1560(m, b+2496, b+32, 120104, b+16, 1647728, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn3808(m, b+2496, b, 120104, 1647800)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 2512
	return
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var vl, b, vm, vn, vo, af, c, n, vp, vq, vr, hr, vs, vt, vu, vv int32
	var hs, vw, vx, vy, vz, vA, vB, vC, vD, ht, hu, vE, vF, hv, vG, vH int32
	var vI, vJ, vK, hw, vL, vM, vN, vO, vP, hx, vQ, vR, vS, hy, vT, vU int32
	var hz, bI, hA, cA, vV, vW, vX, vY, vZ, v0, cB, v1, hB, v2, v3, v4 int32
	var v5, v6, v7, hC, d5, d6, cC, d7, v8, d8, hD, hE, v9, ag, cD, d9 int32
	var wa, wb, wc, ea, wd, we, wf, wg, wh, wi, wj, eb, wk, ec, wl, wm int32
	var wn, wo, wp, r, hF, hG, wq, ed, wr, hH, hI, hJ, aJ, hK, ee, ws int32
	var wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI int32
	var hL, wJ, hM, wK, hN, hO, hP, bJ, hQ, cE, wL, wM, wN, wO, wP, wQ int32
	var cF, wR, wS, wT, wU, wV, wW, wX, hR, ef, cG, eg, wY, bF, hS, wZ int32
	var w0, ah, ai, eh, ei, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, ej int32
	var xb, xc, xd, xe, xf, xg, s, hT, hU, xh, ek, xi, hV, hW, hX, aK int32
	var hY, el, xj, xk, xl, xm, xn, xo, xp, hZ, h0, aL, h1, em, xq, xr int32
	var xs, xt, xu, xv, xw, xx, xy, xz, xA, aj, o, xB, xC, xD, h2, xE int32
	var xF, h3, xG, h4, xH, xI, xJ, h5, xK, h6, xL, xM, xN, h7, xO, h8 int32
	var xP, xQ, xR, h9, xS, ia, xT, xU, xV, ib, xW, xX, xY, ic, xZ, en int32
	var x0, x1, id, x2, x3, x4, x5, x6, ie, ig, ih, x7, ii, x8, ij, x9 int32
	var ik, ya, il, yb, im, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym int32
	var yn, yo, yp, eo, yq, in, yr, ys, yt, yu, yv, yw, ep, yx, io, yy int32
	var yz, yA, yB, yC, yD, yE, yF, yG, yH, ip, bK, iq, cH, yI, yJ, yK int32
	var yL, yM, yN, cI, yO, ir, yP, yQ, yR, yS, yT, yU, is, eq, er, cJ int32
	var es, yV, et, it, iu, yW, ak, cK, eu, yX, yY, yZ, ev, y0, y1, y2 int32
	var y3, y4, y5, y6, ew, y7, ex, y8, y9, za, zb, zc, t, iv, iw, zd int32
	var ey, ze, ix, iy, iz, aM, iA, ez, zf, zg, zh, zi, zj, zk, zl, zm int32
	var zn, zo, zp, zq, zr, zs, eA, zt, zu, zv, zw, zx, iB, zy, iC, zz int32
	var iD, iE, iF, bL, iG, cL, zA, zB, zC, zD, zE, zF, cM, zG, zH, zI int32
	var zJ, zK, zL, zM, iH, eB, eC, cN, zN, iI, iJ, zO, zP, al, am, eD int32
	var eE, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, eF, z0, z1, z2, z3 int32
	var z4, z5, u, iK, iL, z6, eG, z7, iM, iN, iO, aN, iP, eH, z8, z9 int32
	var Aa, Ab, Ac, Ad, Ae, iQ, iR, aO, iS, eI, Af, Ag, Ah, Ai, Aj, Ak int32
	var Al, Am, An, Ao, iT, iU, Ap, cO, Aq, Ar, As, iV, iW, At, Au, Av int32
	var iX, Aw, iY, Ax, Ay, Az, AA, AB, iZ, AC, i0, AD, i1, AE, AF, AG int32
	var i2, bM, i3, cP, AH, AI, AJ, AK, AL, AM, cQ, AN, i4, AO, AP, AQ int32
	var AR, AS, AT, i5, eJ, eK, cR, eL, AU, eM, i6, i7, AV, an, cS, eN int32
	var AW, AX, AY, eO, AZ, A0, A1, A2, A3, A4, A5, eP, A6, eQ, A7, A8 int32
	var A9, Ba, Bb, v, i8, i9, Bc, eR, Bd, ja, jb, jc, aP, jd, eS, Be int32
	var Bf, Bg, Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, eT, Bs, Bt int32
	var Bu, Bv, je, Bw, jf, Bx, jg, jh, ji, bN, jj, cT, By, Bz, BA, BB int32
	var BC, BD, cU, BE, BF, BG, BH, BI, BJ, BK, jk, eU, eV, cV, BL, cW int32
	var jl, BM, BN, ao, ap, eW, eX, BO, BP, BQ, BR, BS, BT, BU, BV, BW int32
	var BX, eY, BY, BZ, B0, B1, B2, B3, w, jm, jn, B4, eZ, B5, jo, jp int32
	var jq, aQ, jr, e0, B6, B7, B8, B9, Ca, Cb, Cc, js, jt, aR, ju, e1 int32
	var Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, bO, ad, Co, Cp, Cq int32
	var jv, Cr, jw, Cs, Ct, Cu, jx, Cv, jy, Cw, Cx, Cy, jz, Cz, CA, CB int32
	var jA, CC, CD, CE, jB, jC, jD, CF, jE, CG, jF, CH, jG, CI, jH, CJ int32
	var CK, jI, bP, jJ, cX, CL, CM, CN, CO, CP, CQ, cY, CR, jK, CS, CT int32
	var CU, CV, CW, CX, jL, e2, e3, cZ, e4, CY, e5, jM, jN, CZ, aq, c0 int32
	var e6, C0, C1, C2, e7, C3, C4, C5, C6, C7, C8, C9, e8, Da, e9, Db int32
	var Dc, Dd, De, Df, x, jO, jP, Dg, fa, Dh, jQ, jR, jS, aS, jT, fb int32
	var Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx int32
	var Dy, jU, Dz, jV, DA, jW, jX, jY, bQ, jZ, c1, DB, DC, DD, DE, DF int32
	var DG, c2, DH, DI, DJ, DK, DL, DM, DN, j0, fc, fd, c3, DO, bG, j1 int32
	var DP, DQ, ar, as, fe, ff, DR, DS, DT, DU, DV, DW, DX, DY, DZ, D0 int32
	var fg, D1, D2, D3, D4, D5, D6, y, j2, j3, D7, fh, D8, j4, j5, j6 int32
	var aT, j7, fi, D9, Ea, Eb, Ec, Ed, Ee, Ef, j8, j9, aU, ka, fj, Eg int32
	var Eh, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq, Er, Es, Et, kb, kc, kd int32
	var ke, Eu, kf, Ev, kg, kh, ki, Ew, kj, Ex, kk, kl, Ey, km, Ez, kn int32
	var ko, kp, EA, kq, EB, kr, EC, ks, ED, kt, EE, fk, EF, EG, bR, EH int32
	var c4, EI, fl, EJ, EK, fm, EL, ku, kv, fn, c5, EM, EN, EO, EP, bS int32
	var EQ, kw, c6, kx, ER, ES, ky, bT, kz, c7, ET, EU, EV, EW, EX, EY int32
	var c8, EZ, kA, E0, E1, E2, E3, E4, E5, kB, fo, fp, c9, fq, E6, fr int32
	var kC, kD, E7, at, da, fs, E8, E9, Fa, ft, Fb, Fc, Fd, Fe, Ff, Fg int32
	var Fh, fu, Fi, fv, Fj, Fk, Fl, Fm, Fn, z, kE, kF, Fo, fw, Fp, kG int32
	var kH, kI, aV, kJ, fx, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA int32
	var FB, FC, FD, fy, FE, FF, kK, FG, kL, FH, kM, kN, kO, bU, kP, db int32
	var FI, FJ, FK, FL, FM, FN, dc, FO, FP, FQ, FR, FS, FT, FU, kQ, fz int32
	var fA, dd, FV, kR, FW, FX, au, av, fB, fC, FY, FZ, F0, F1, F2, F3 int32
	var F4, F5, F6, F7, fD, F8, F9, Ga, Gb, Gc, Gd, A, kS, kT, Ge, fE int32
	var Gf, kU, kV, kW, aW, kX, fF, Gg, Gh, Gi, Gj, Gk, Gl, Gm, kY, kZ int32
	var aX, k0, fG, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, k1, k2, Gx int32
	var de, Gy, Gz, GA, GB, fH, GC, GD, GE, GF, GG, k3, GH, k4, GI, k5 int32
	var GJ, k6, GK, GL, k7, GM, h, k8, bV, k9, df, GN, GO, GP, GQ, GR int32
	var GS, dg, GT, la, GU, GV, GW, GX, GY, GZ, lb, fI, fJ, dh, fK, G1 int32
	var fL, lc, ld, aw, di, fM, G2, G3, G4, fN, G5, G6, G7, G8, G9, Ha int32
	var Hb, fO, Hc, fP, Hd, He, Hf, Hg, Hh, B, le, lf, Hi, fQ, Hj, lg int32
	var lh, li, aY, lj, fR, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu int32
	var Hv, Hw, Hx, Hy, fS, Hz, HA, lk, ll, lm, bW, ln, dj, HB, HC, HD int32
	var HE, HF, HG, dk, HH, HI, HJ, HK, HL, HM, HN, lo, fT, dl, fU, HO int32
	var lp, ax, ay, fV, fW, HP, HQ, HR, HS, HT, HU, HV, HW, HX, HY, fX int32
	var HZ, H0, H1, H2, H3, H4, C, lq, lr, H5, fY, H6, ls, lt, lu, aZ int32
	var lv, fZ, H7, H8, H9, Ia, Ib, Ic, Id, lw, lx, a0, ly, f0, Ie, If int32
	var Ig, Ih, Ii, Ij, Ik, Il, Im, In, f1, lz, lA, Io, dm, Ip, Iq, lB int32
	var Ir, Is, It, lC, e, lD, bX, lE, dn, Iu, Iv, Iw, Ix, Iy, Iz, do int32
	var IA, lF, IB, IC, ID, IE, IF, IG, lG, f2, f3, dp, f4, IH, f5, lH int32
	var lI, II, az, dq, f6, IJ, IK, IL, f7, IM, IN, IO, IP, IQ, IR, IS int32
	var f8, IT, f9, IU, IV, IW, IX, IY, D, lJ, lK, IZ, ga, I0, lL, lM int32
	var lN, a1, lO, gb, I1, I2, I3, I4, I5, I6, I7, I8, I9, Ja, Jb, Jc int32
	var Jd, Je, gc, Jf, Jg, lP, Jh, lQ, Ji, lR, lS, lT, bY, lU, dr, Jj int32
	var Jk, Jl, Jm, Jn, Jo, ds, Jp, Jq, Jr, Js, Jt, Ju, Jv, lV, gd, dt int32
	var ge, Jw, lW, Jx, Jy, aA, aB, gf, gg, Jz, JA, JB, JC, JD, JE, JF int32
	var JG, JH, JI, gh, JJ, JK, JL, JM, JN, JO, E, lX, lY, JP, gi, JQ int32
	var lZ, l6, l7, a2, l8, gj, JR, JS, JT, JU, JV, JW, JX, l9, ma, a3 int32
	var mb, gk, JY, JZ, J0, J1, J2, J3, J4, J5, J6, J7, gl, mc, md, J8 int32
	var du, J9, me, Ka, Kb, mf, Kc, mg, Kd, mh int32
	var d, Ke, Kf, Kg, Kh, mi, mj, Ki, Kj, mk, ml, Kk, Kl, mm, mn, Km int64
	var Kn, mo, mp, Ko, Kp, mq, mr, Kq, Kr, ms, mt, Ks, Kt, mu, mv, Ku int64
	var Kv, mw, mx, Kw, Kx, my, mz, Ky, Kz, mA, mB, KA, KB, mC, mD, KC int64
	var KD, mE, mF, KE, KF, mG, mH, KG, KH, mI, mJ, KI, KJ, mK, mL, KK int64
	var KL, mM, mN, KM, KN, mO, mP, KO, KP, a4, a5, KQ, mQ, KR, KS, KT int64
	var KU, k, a6, mR, mS, KV, KW, KX, KY, KZ, K0, mT, K1, K2, K3, K4 int64
	var K5, K6, bZ, mU, K7, K8, K9, La, a7, Lb, Lc, Ld, Le, Lf, Lg, Lh int64
	var Li, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt, mV, mW, Lu, mX int64
	var Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH, gm, gn, LI int64
	var LJ, LK, LL, gp, LM, LN, LO, mY, LP, LQ, LR, LS, LT, LU, LV, LW int64
	var LX, LY, LZ, L0, mZ, m0, L2, L3, L5, L6, dv, m1, Ma, Mb, S, m2 int64
	var Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, Ml, Mm, Mn, l, m3, m4, Mo int64
	var Mp, Mq, Mr, Ms, Mt, Mu, f, a8, m5, m6, Mv, Mw, Mx, My, Mz, MA int64
	var m7, MB, MC, MD, ME, MF, MG, b0, m8, MH, MI, MJ, MK, ML, MM, a9 int64
	var MN, MO, MP, MQ, MR, MS, MT, MU, MV, MW, MX, MY, MZ, M0, M1, M2 int64
	var M3, M4, M5, m9, na, M6, nb, M7, M8, M9, Na, Nb, Nc, Nd, Ne, Nf int64
	var Ng, ba, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu int64
	var Nv, Nw, Nx, Ny, Nz, nc, nd, NA, ne, NB, NC, ND, NE, NF, NG, NH int64
	var NI, NJ, NK, NL, gq, gr, NM, NN, NO, NP, gs, NQ, NR, NS, b1, nf int64
	var ng, NT, NU, nh, NV, NW, NX, NY, NZ, N0, ni, N1, N2, nj, N3, N4 int64
	var N5, N6, N7, N8, nk, N9, Oa, nl, Ob, Oc, Od, Oe, Of, Og, nm, Oh int64
	var Oi, nn, Oj, Ok, Ol, Om, On, Oo, no, Op, Oq, np, nq, Or, Os, nr int64
	var ns, nt, Ot, Ou, Ov, Ow, nu, Ox, Oy, nv, Oz, OA, OB, OC, OD, OE int64
	var OF, OG, nw, nx, OH, OI, ny, nz, H, OJ, OK, nA, OL, OM, nB, nC int64
	var nD, ON, OO, OP, OQ, aC, OR, OS, OT, OU, OV, OW, OX, OY, OZ, O0 int64
	var O1, O2, O3, O4, O5, O6, O7, O8, O9, Pa, g, Pb, Pc, nE, nF, Pd int64
	var Pe, nG, nH, Pf, Pg, gt, Ph, Pi, Pj, gu, Pk, nI, Pl, Pm, Pn, nJ int64
	var nK, Po, Pp, nL, nM, Pq, Pr, gv, Ps, Pt, Pu, gw, Pv, nN, Pw, Px int64
	var gx, Py, Pz, nO, PA, PB, gy, PC, PD, PE, PF, gz, PG, PH, PI, PJ int64
	var PK, gA, gB, gC, gD, nP, nQ, PL, PM, nR, PN, PO, PP, PQ, gE, PR int64
	var PS, PT, PU, gF, PV, PW, PX, PY, PZ, gG, gH, gI, gJ, nS, nT, P0 int64
	var P1, P2, P3, P4, P5, P6, P7, P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, Qg int64
	var Qh, nU, nV, Qi, Qj, nW, nX, Qk, Ql, nY, nZ, Qm, Qn, n0, n1, Qo int64
	var Qp, n2, Qq, Qr, Qs, Qt, Qu, Qv, Qw, O, bb, n3, n4, Qx, Qy, Qz int64
	var QA, QB, QC, n5, QD, QE, QF, QG, QH, QI, b2, n6, QJ, QK, QL, QM int64
	var QN, QO, bc, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, QZ, Q0, Q1 int64
	var Q2, Q3, Q4, Q5, Q6, Q7, n7, n8, Q8, n9, Q9, Ra, Rb, Rc, Rd, Re int64
	var Rf, Rg, Rh, Ri, Rj, Rk, Rl, gK, gL, Rm, Rn, Ro, Rp, dw, oa, Rq int64
	var Rr, ob, gM, Rs, Rt, Ru, Rv, Rw, Rx, Ry, gN, gO, Rz, RA, RB, RC int64
	var gP, RD, RE, RF, oc, RG, RH, RI, RJ, od, oe, RK, RL, RM, RN, T int64
	var of, RO, RP, RQ, RR, RS, RT, RU, RV, RW, RX, RY, RZ, P, og, oh int64
	var R0, R1, R2, R3, R4, R5, R6, Q, bd, oi, oj, R7, R8, R9, Sa, Sb int64
	var Sc, ok, Sd, Se, Sf, Sg, Sh, Si, b3, ol, Sj, Sk, Sl, Sm, Sn, So int64
	var be, Sp, Sq, Sr, Ss, St, Su, Sv, Sw, Sx, Sy, Sz, SA, SB, SC, SD int64
	var SE, SF, SG, SH, om, on, SI, oo, SJ, SK, SL, SM, SN, SO, SP, SQ int64
	var SR, SS, bf, ST, SU, SV, SW, SX, SY, SZ, S0, S1, S2, S3, S4, S5 int64
	var S6, S7, S8, S9, Ta, Tb, op, oq, Tc, or, Td, Te, Tf, Tg, Th, Ti int64
	var Tj, Tk, Tl, Tm, Tn, gQ, gR, To, Tp, Tq, Tr, dx, os, Ts, Tt, ot int64
	var ou, Tu, Tv, Tw, Tx, gS, Ty, Tz, TA, ov, ow, TB, TC, ox, TD, TE int64
	var TF, TG, oy, oz, TH, TI, TJ, TK, TL, gT, TM, TN, TO, TP, TQ, TR int64
	var TS, TT, oA, TU, gU, TV, TW, TX, TY, TZ, T0, T1, aD, T2, T3, T4 int64
	var T5, T6, T7, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, U, oB, oC, Ug, Uh int64
	var oD, oE, Ui, oF, Uj, Uk, Ul, Um, Un, Uo, I, bg, oG, oH, Up, Uq int64
	var Ur, Us, Ut, Uu, oI, Uv, Uw, Ux, Uy, Uz, UA, b4, oJ, UB, UC, UD int64
	var UE, UF, UG, bh, UH, UI, UJ, UK, UL, UM, UN, UO, UP, UQ, UR, US int64
	var UT, UU, UV, UW, UX, UY, UZ, oK, oL, U0, oM, U1, U2, U3, U4, U5 int64
	var U6, U7, U8, U9, Va, Vb, Vc, Vd, gV, gW, Ve, Vf, Vg, Vh, dy, oN int64
	var Vi, Vj, oO, gX, Vk, Vl, Vm, Vn, Vo, Vp, Vq, oP, oQ, Vr, Vs, Vt int64
	var Vu, gY, Vv, Vw, Vx, oR, Vy, Vz, VA, VB, VC, VD, V, oS, VE, VF int64
	var VG, VH, VI, VJ, VK, VL, VM, VN, VO, VP, J, oT, oU, VQ, VR, VS int64
	var VT, VU, VV, VW, i, bi, oV, oW, VX, VY, VZ, V0, V1, V2, oX, V3 int64
	var V4, V5, V6, V7, V8, b5, oY, V9, Wa, Wb, Wc, Wd, We, bj, Wf, Wg int64
	var Wh, Wi, Wj, Wk, Wl, Wm, Wn, Wo, Wp, Wq, Wr, Ws, Wt, Wu, Wv, Ww int64
	var Wx, oZ, o0, Wy, o1, Wz, WA, WB, WC, WD, WE, WF, WG, WH, WI, bk int64
	var WJ, WK, WL, WM, WN, WO, WP, WQ, WR, WS, WT, WU, WV, WW, WX, WY int64
	var WZ, W0, W1, o2, o3, W2, o4, W3, W4, W5, W6, W7, W8, W9, Xa, Xb int64
	var Xc, Xd, gZ, g0, Xe, Xf, Xg, Xh, dz, o5, Xi, Xj, o6, o7, Xk, Xl int64
	var o8, Xm, Xn, o9, Xo, Xp, pa, Xq, Xr, Xs, Xt, Xu, Xv, pb, Xw, Xx int64
	var pc, Xy, Xz, XA, XB, XC, XD, pd, XE, XF, pe, pf, XG, XH, pg, ph int64
	var K, pi, pj, XI, XJ, pk, pl, XK, XL, XM, XN, aE, XO, XP, XQ, XR int64
	var XS, XT, XU, XV, XW, XX, XY, XZ, X0, X1, j, X2, X3, X4, X5, X6 int64
	var X7, pm, pn, X8, X9, dA, dB, Ya, po, Yb, Yc, Yd, Ye, Yf, Yg, F int64
	var bl, pp, pq, Yh, Yi, Yj, Yk, Yl, Ym, pr, Yn, Yo, Yp, Yq, Yr, Ys int64
	var b6, ps, Yt, Yu, Yv, Yw, Yx, Yy, bm, Yz, YA, YB, YC, YD, YE, YF int64
	var YG, YH, YI, YJ, YK, YL, YM, YN, YO, YP, YQ, YR, pt, pu, YS, pv int64
	var YT, YU, YV, YW, YX, YY, YZ, Y0, Y1, Y2, Y3, Y4, Y5, g1, g2, Y6 int64
	var Y7, Y8, Y9, dC, pw, Za, Zb, px, py, Zc, Zd, Ze, Zf, Zg, Zh, Zi int64
	var Zj, Zk, Zl, Zm, Zn, pz, pA, Zo, Zp, Zq, Zr, dD, pB, Zs, Zt, W int64
	var pC, Zu, Zv, Zw, Zx, Zy, Zz, ZA, ZB, ZC, ZD, ZE, ZF, G, pD, pE int64
	var ZG, ZH, ZI, ZJ, ZK, ZL, ZM, p, bn, pF, pG, ZN, ZO, ZP, ZQ, ZR int64
	var ZS, pH, ZT, ZU, ZV, ZW, ZX, ZY, b7, pI, ZZ, Z0, Z1, Z2, Z3, Z4 int64
	var bo, Z5, Z6, Z7, Z8, Z9, aaa, aab, aac, aad, aae, aaf, aag, aah, aai, aaj int64
	var aak, aal, aam, aan, pJ, pK, aao, pL, aap, aaq, aar, aas, aat, aau, aav, aaw int64
	var aax, aay, bp, aaz, aaA, aaB, aaC, aaD, aaE, aaF, aaG, aaH, aaI, aaJ, aaK, aaL int64
	var aaM, aaN, aaO, aaP, aaQ, aaR, pM, pN, aaS, pO, aaT, aaU, aaV, aaW, aaX, aaY int64
	var aaZ, aa0, aa1, aa2, aa3, g3, g4, aa4, aa5, aa6, aa7, dE, pP, aa8, aa9, pQ int64
	var pR, aba, abb, pS, abc, abd, abe, abf, abg, abh, abi, abj, pT, pU, pV, pW int64
	var abk, abl, abm, abn, abo, abp, pX, pY, abq, abr, abs, abt, abu, abv, abw, abx int64
	var aby, abz, pZ, abA, abB, p0, p1, abC, abD, abE, abF, aF, abG, abH, abI, abJ int64
	var abK, abL, abM, abN, abO, abP, abQ, abR, abS, abT, q, abU, g5, abV, abW, abX int64
	var abY, abZ, ab0, p2, ab1, ab2, dF, p3, ab3, ab4, ab5, ab6, ab7, p4, ab8, ab9 int64
	var p5, aca, acb, p6, acc, acd, p7, ace, acf, dG, p8, acg, ach, aci, acj, ack int64
	var acl, acm, acn, aco, p9, acp, acq, qa, qb, acr, acs, b8, qc, qd, act, acu int64
	var acv, acw, acx, acy, acz, acA, acB, qe, qf, acC, acD, qg, acE, acF, acG, acH int64
	var acI, acJ, acK, X, bq, qh, qi, acL, acM, acN, acO, acP, acQ, qj, acR, acS int64
	var acT, acU, acV, acW, b9, qk, acX, acY, acZ, ac0, ac1, ac2, br, ac3, ac4, ac5 int64
	var ac6, ac7, ac8, ac9, ada, adb, adc, add, ade, adf, adg, adh, adi, adj, adk, adl int64
	var ql, qm, adm, qn, adn, ado, adp, adq, adr, ads, adt, adu, adv, adw, adx, ady int64
	var adz, adA, adB, adC, adD, adE, adF, dH, qo, adG, adH, qp, g6, adI, adJ, adK int64
	var adL, adM, adN, adO, qq, qr, adP, adQ, adR, adS, g7, adT, adU, adV, g8, adW int64
	var adX, adY, adZ, ad0, Y, qs, ad1, ad2, ad3, ad4, ad5, ad6, ad7, ad8, ad9, aea int64
	var aeb, aec, Z, qt, qu, aed, aee, aef, aeg, aeh, aei, aej, L, bs, qv, qw int64
	var aek, ael, aem, aen, aeo, aep, qx, aeq, aer, aes, aet, aeu, aev, ca, qy, aew int64
	var aex, aey, aez, aeA, aeB, bt, aeC, aeD, aeE, aeF, aeG, aeH, aeI, aeJ, aeK, aeL int64
	var aeM, aeN, aeO, aeP, aeQ, aeR, aeS, aeT, aeU, qz, qA, aeV, qB, aeW, aeX, aeY int64
	var aeZ, ae0, ae1, ae2, ae3, ae4, ae5, bu, ae6, ae7, ae8, ae9, afa, afb, afc, afd int64
	var afe, aff, afg, afh, afi, afj, afk, afl, afm, afn, afo, qC, qD, afp, qE, afq int64
	var afr, afs, aft, afu, afv, afw, afx, afy, afz, afA, qF, qG, afB, afC, afD, afE int64
	var dI, qH, afF, afG, qI, qJ, afH, afI, afJ, afK, g9, afL, afM, afN, qK, qL int64
	var afO, afP, qM, afQ, afR, afS, afT, afU, afV, qN, qO, qP, afW, afX, afY, afZ int64
	var af0, af1, qQ, qR, af2, af3, qS, qT, N, af4, af5, aG, af6, af7, af8, af9 int64
	var aga, agb, agc, agd, age, agf, agg, agh, agi, agj, R, agk, agl, qU, agm, agn int64
	var qV, ago, agp, agq, agr, ags, agt, agu, bv, qW, qX, agv, agw, agx, agy, agz int64
	var agA, qY, agB, agC, agD, agE, agF, agG, cb, qZ, agH, agI, agJ, agK, agL, agM int64
	var bw, agN, agO, agP, agQ, agR, agS, agT, agU, agV, agW, agX, agY, agZ, ag0, ag1 int64
	var ag2, ag3, ag4, ag5, q0, q1, ag6, q2, ag7, ag8, ag9, aha, ahb, ahc, ahd, ahe int64
	var ahf, ahg, ahh, ahi, ahj, q3, q4, ahk, ahl, ahm, ahn, dJ, q5, aho, ahp, ha int64
	var ahq, ahr, ahs, aht, ahu, ahv, ahw, q6, q7, ahx, ahy, ahz, ahA, hb, ahB, ahC int64
	var ahD, hc, ahE, ahF, ahG, ahH, ahI, ahJ, ahK, dK, ahL, ahM, ahN, ahO, ahP, ahQ int64
	var ahR, ahS, ahT, ahU, ahV, ahW, q8, ahX, ahY, ahZ, ah0, ah1, ah2, ah3, bx, q9 int64
	var ra, ah4, ah5, ah6, ah7, ah8, ah9, rb, aia, aib, aic, aid, aie, aif, cc, rc int64
	var aig, aih, aii, aij, aik, ail, by, aim, ain, aio, aip, aiq, air, ais, ait, aiu int64
	var aiv, aiw, aix, aiy, aiz, aiA, aiB, aiC, aiD, aiE, rd, re, aiF, rf, aiG, aiH int64
	var aiI, aiJ, aiK, aiL, aiM, aiN, aiO, aiP, bz, aiQ, aiR, aiS, aiT, aiU, aiV, aiW int64
	var aiX, aiY, aiZ, ai0, ai1, ai2, ai3, ai4, ai5, ai6, ai7, ai8, rg, rh, ai9, ri int64
	var aja, ajb, ajc, ajd, aje, ajf, ajg, ajh, aji, ajj, ajk, rj, rk, ajl, ajm, ajn int64
	var ajo, hd, ajp, ajq, ajr, rl, rm, ajs, ajt, aju, ajv, he, ajw, ajx, ajy, ajz int64
	var ajA, hf, ajB, ajC, ajD, ajE, ajF, ajG, ajH, ajI, ajJ, ajK, ajL, ajM, ajN, ajO int64
	var ajP, ajQ, ajR, rn, ajS, ajT, ajU, ajV, ajW, ajX, ajY, aa, bA, ro, rp, ajZ int64
	var aj0, aj1, aj2, aj3, aj4, rq, aj5, aj6, aj7, aj8, aj9, aka, cd, rr, akb, akc int64
	var akd, ake, akf, akg, bB, akh, aki, akj, akk, akl, akm, akn, ako, akp, akq, akr int64
	var aks, akt, aku, akv, akw, akx, aky, akz, rs, rt, akA, ru, akB, akC, akD, akE int64
	var akF, akG, akH, akI, akJ, akK, akL, akM, akN, rv, rw, akO, akP, akQ, akR, dL int64
	var rx, akS, akT, ry, hg, akU, akV, akW, akX, akY, akZ, ak0, rz, rA, ak1, ak2 int64
	var ak3, ak4, hh, ak5, ak6, ak7, hi, ak8, ak9, ala, alb, alc, ab, rB, ald, ale int64
	var alf, alg, alh, ali, alj, alk, all, alm, aln, alo, ac, rC, rD, alp, alq, alr int64
	var als, alt, alu, alv, ae, bC, rE, rF, alw, alx, aly, alz, alA, alB, rG, alC int64
	var alD, alE, alF, alG, alH, ce, rH, alI, alJ, alK, alL, alM, alN, bD, alO, alP int64
	var alQ, alR, alS, alT, alU, alV, alW, alX, alY, alZ, al0, al1, al2, al3, al4, al5 int64
	var al6, rI, rJ, al7, rK, al8, al9, ama, amb, amc, amd, ame, amf, amg, amh, bE int64
	var ami, amj, amk, aml, amm, amn, amo, amp, amq, amr, ams, amt, amu, amv, amw, amx int64
	var amy, amz, amA, rL, rM, amB, rN, amC, amD, amE, amF, amG, amH, amI, amJ, amK int64
	var amL, amM, rO, rP, amN, amO, amP, amQ, hj, amR, amS, amT, rQ, rR, amU, amV int64
	var amW, amX, hk, amY, amZ, am0, rS, rT, am1, am2, hl, am3, am4, am5, am6, am7 int64
	var aH, am8, am9, ana, anb, anc, and, ane, anf, ang, anh, ani, anj, ank, anl, aI int64
	var rU int64
	var anm, ann, ano, rV, rW, anp, anq, anr, rX, ans, cf, ant, rY, rZ, anu, r0 float64
	var r1, anv, anw, bH, anx, r2, r3, anz, anA, anB, r4, anC, cg, anD, ch, anE float64
	var r5, r6, r7, anF, anG, r8, anH, r9, anI, sa, anJ, sb, anK, anL, sc, anM float64
	var dM, dN, sd, se, sf, anN, anO, anP, dO, anQ, anR, dP, sg, sh, si, sj float64
	var sk, sl, anS, sm, sn, anT, so, sp, hm, sq, sr, ss, anU, st, su, anV float64
	var anW, anX, sv, sw, anY, anZ, an0, sx, an1, ci, an2, sy, sz, an3, sA, sB float64
	var sC, sD, sE, sF, sG, an4, an5, an6, sH, sI, an7, an8, an9, sJ, aoa, cj float64
	var aob, ck, aoc, sK, sL, sM, sN, sO, sP, aod, dQ, sQ, aoe, sR, sS, sT float64
	var sU, sV, sW, sX, sY, sZ, s0, aof, aog, s1, s2, aoh, aoi, aoj, s3, aok float64
	var cl, aol, s4, s5, aom, s6, s7, s8, s9, ta, tb, tc, aon, aoo, td, aop float64
	var te, tf, aoq, aor, aos, tg, aot, cm, aou, cn, aov, th, ti, aow, dR, tj float64
	var aox, tk, tl, tm, aoy, tn, to, aoz, dS, dT, tp, tq, aoA, aoB, tr, ts float64
	var aoC, aoD, aoE, tt, aoF, co, aoG, tu, tv, aoH, tw, tx, ty, tz, tA, aoI float64
	var aoJ, hn, aoK, tB, tC, aoL, aoM, aoN, tD, aoO, cp, aoP, cq, aoQ, tE, tF float64
	var aoR, dU, tG, aoS, tH, tI, tJ, dV, dW, dX, dY, tK, tL, dZ, d0, tM float64
	var tN, tO, tP, d1, d2, tQ, tR, aoT, tS, tT, tU, tV, tW, tX, tY, aoU float64
	var tZ, t0, t1, t2, ho, t3, t4, d3, aoV, aoW, t5, t6, aoX, aoY, aoZ, t7 float64
	var ao0, cr, ao1, t8, t9, ao2, ua, ub, uc, ud, ue, uf, ug, ao3, ao4, ao5 float64
	var uh, ui, ao6, ao7, ao8, uj, ao9, cs, apa, ct, apb, uk, ul, um, un, uo float64
	var up, apc, d4, uq, apd, ur, us, ut, ape, apf, uu, uv, apg, aph, uw, ux float64
	var api, apj, apk, uy, apl, cu, apm, uz, uA, apn, uB, uC, uD, uE, uF, uG float64
	var uH, apo, app, apq, uI, uJ, apr, aps, apt, uK, apu, cv, apv, cw, apw, uL float64
	var uM, hp, uN, uO, uP, uQ, uR, apx, uS, apy, uT, uU, uV, apz, apA, uW float64
	var uX, apB, apC, apD, uY, apE, cx, apF, uZ, u0, apG, u1, u2, u3, u4, u5 float64
	var u6, u7, apH, apI, apJ, u8, u9, apK, apL, apM, va, apN, cy, apO, cz, apP float64
	var vb, vc, hq, vd, ve, vf, vg, vh, apQ, apR, vi, vj, vk float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vX, v4, wN, wU, xA, x7, yK, yR, zC, zJ, AJ, AQ, BA, BH, CF, CN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = CU, DD, DK, Eu, Ew, Ey, EA, EV, E2, FK, FR, GP, GW, HD, HK, Iw
	_, _, _ = ID, Jl, Js
	vl = m.G0
	b = vl - 15648
	m.G0 = b
	if 33030144 <= uint32(b+13600) {
		goto cK
	}
	vm = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(vm-(b+13600)) < 131073 {
		goto cK
	}
	Fn1428(m, b+13600)
	a = m.M
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
cK:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = d
	Ke = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Ke
	Kf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = Kf
	Kg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = Kg
	Kh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Kh
	Fn751(m, b+13136, l1, b+11088, b+11072)
	a = m.M
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	anm = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = c + base.I32_trunc_sat_f64_u(anm)
	vp = *(*int32)(unsafe.Add(a, uint32(n)))
	switch vp + -1 {
	case 0:
		goto eC
	case 1:
		goto eD
	case 2:
		goto eE
	case 3:
		goto eF
	case 4:
		goto eG
	case 5:
		goto eH
	default:
	case 7:
		goto eI
	}
b:
	agk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = agk
	agl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = agl
	Fn735(m, b+11360, b+2224)
	a = m.M
	GJ = m.ExcPending
	if GJ != 0 {
		goto a
	}
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if 1 < uint64(qU+-1) {
		goto eJ
	}
	k6 = *(*int32)(unsafe.Add(a, _consts[0]))
	uu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	uv = float64(0)
	if base.F64_gt(uu, uv)|base.F64_lt(uu, uv) == 1 {
		h = k6
		goto cL
	}
	e = k6
p:
	rn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = rn
	ajS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ajS
	lD = 0
	if base.I32_wrap_i64(rn) != 7 {
		do = lD
		goto aH
	}
	apz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bX = base.I32_trunc_sat_f64_u(apz)
	lE = e + bX
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(lE)+6)))
	if dn == 0 {
		do = bX
		goto aH
	}
	ajT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ajT
	ajU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ajU
	Iu = Fn1797(m, b+1136)
	a = m.M
	Iv = m.ExcPending
	if Iv != 0 {
		goto a
	}
	if Iu != 0 {
		do = bX
		goto aH
	}
	Iw = 0
	Ix = *(*int32)(unsafe.Add(a, _consts[0]))
	Iy = *(*int32)(unsafe.Add(a, _consts[68]))
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(Ix+Iy+dn*24)+22)))
	if Iz == 0 {
		goto eK
	}
	do = bX
aH:
	ajV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ajV
	ajW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ajW
	Fn1595(m, b+13136, b+1120)
	a = m.M
	IA = m.ExcPending
	if IA != 0 {
		goto a
	}
	ajX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ajX
	ajY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ajY
	apA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	lF = base.I32_trunc_sat_f64_u(apA)
	IB = *(*int32)(unsafe.Add(a, uint32(e+lF)))
	lG = lF
	f2 = lD
	f3 = do
	dp = 65536
	f4 = IB
eL:
	IH = *(*int32)(unsafe.Add(a, _consts[71]))
	if f4 != 0 {
		goto eM
	}
	lT = f2
	rC = 0
eN:
	rD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = rD
	alp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = alp
	if base.I32_wrap_i64(rD) != 7 {
		ds = 0
		goto aI
	}
	apH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bY = base.I32_trunc_sat_f64_u(apH)
	lU = e + bY
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(lU)+6)))
	if dr == 0 {
		ds = bY
		goto aI
	}
	alq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = alq
	alr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = alr
	Jj = Fn1797(m, b+592)
	a = m.M
	Jk = m.ExcPending
	if Jk != 0 {
		goto a
	}
	if Jj != 0 {
		ds = bY
		goto aI
	}
	Jl = 0
	Jm = *(*int32)(unsafe.Add(a, _consts[0]))
	Jn = *(*int32)(unsafe.Add(a, _consts[68]))
	Jo = int32(*(*uint8)(unsafe.Add(a, uint32(Jm+Jn+dr*24)+22)))
	if Jo == 0 {
		goto eO
	}
	ds = bY
aI:
	als = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = als
	alt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = alt
	Fn1595(m, b+13136, b+576)
	a = m.M
	Jp = m.ExcPending
	if Jp != 0 {
		goto a
	}
	alu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = alu
	alv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = alv
	apI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	Jq = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(apI))))
	lV = lT
	gd = Jq
	dt = 65536
	ge = ds
eP:
	Jw = *(*int32)(unsafe.Add(a, _consts[71]))
	if gd == 0 {
		goto i
	}
	lW = e + ge
	Jx = 0
	Jy = *(*int32)(unsafe.Add(a, _consts[72]))
	aA = lV + e + 9
	aB = Jx
	gf = e
	ae = rC
eQ:
	if dt != 65536 {
		goto eR
	}
	apJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	gg = e + base.I32_trunc_sat_f64_u(apJ)
	Jz = *(*int32)(unsafe.Add(a, uint32(gg)))
	if uint32(Jz) <= uint32(aB) {
		goto aJ
	}
	JA = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	if uint32(JA) <= uint32(aB) {
		goto aJ
	}
	JB = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	bC = *(*int64)(unsafe.Add(a, uint32(gf+JB)))
	if bC == 0 {
		goto aJ
	}
	if 18444492273895866367 < uint64(bC) {
		goto eS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bC
aK:
	alw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = alw
	alx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = alx
eT:
	JE = int32(*(*uint16)(unsafe.Add(a, uint32(lW)+6)))
	if dt == JE {
		goto K
	}
	JF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if JF != 7 {
		goto eU
	}
	JG = *(*int32)(unsafe.Add(a, _consts[71]))
	if JG == Jw {
		goto K
	}
eU:
	aly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aly
	alz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = alz
	alA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = alA
	alB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = alB
	Fn1878(m, b+11168, b+560, b+544)
	a = m.M
	JH = m.ExcPending
	if JH != 0 {
		goto a
	}
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	if 1 < uint64(rG+-1) {
		goto eV
	}
	u8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	u9 = float64(0)
	if base.F64_gt(u8, u9)|base.F64_lt(u8, u9) == 1 {
		goto K
	}
	aI = ae
H:
	mh = aB + 1
	if gd != mh {
		aA = aA + 12
		aB = mh
		gf = gf + 8
		ae = aI
		goto eQ
	}
i:
	rU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rU
	*(*int64)(unsafe.Add(a, uint32(l0))) = rU
	m.G0 = b + 15648
	return
a:
	return
f:
	qg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = qg
	acE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = acE
	ky = 0
	if base.I32_wrap_i64(qg) != 7 {
		c8 = ky
		goto aL
	}
	aoV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bT = base.I32_trunc_sat_f64_u(aoV)
	kz = c + bT
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(kz)+6)))
	if c7 == 0 {
		c8 = bT
		goto aL
	}
	acF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = acF
	acG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = acG
	ET = Fn1797(m, b+3616)
	a = m.M
	EU = m.ExcPending
	if EU != 0 {
		goto a
	}
	if ET != 0 {
		c8 = bT
		goto aL
	}
	EV = 0
	EW = *(*int32)(unsafe.Add(a, _consts[0]))
	EX = *(*int32)(unsafe.Add(a, _consts[68]))
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(EW+EX+c7*24)+22)))
	if EY == 0 {
		goto eW
	}
	c8 = bT
aL:
	acH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = acH
	acI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = acI
	Fn1595(m, b+13136, b+3600)
	a = m.M
	EZ = m.ExcPending
	if EZ != 0 {
		goto a
	}
	acJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = acJ
	acK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = acK
	aoW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	kA = base.I32_trunc_sat_f64_u(aoW)
	E0 = *(*int32)(unsafe.Add(a, uint32(c+kA)))
	kB = kA
	fo = ky
	fp = c8
	c9 = 65536
	fq = E0
eX:
	E6 = *(*int32)(unsafe.Add(a, _consts[71]))
	if fq != 0 {
		goto eY
	}
	kO = fo
	qt = 0
eZ:
	qu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = qu
	aed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aed
	if base.I32_wrap_i64(qu) != 7 {
		dc = 0
		goto aM
	}
	ao3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bU = base.I32_trunc_sat_f64_u(ao3)
	kP = c + bU
	db = int32(*(*uint16)(unsafe.Add(a, uint32(kP)+6)))
	if db == 0 {
		dc = bU
		goto aM
	}
	aee = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aee
	aef = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aef
	FI = Fn1797(m, b+3072)
	a = m.M
	FJ = m.ExcPending
	if FJ != 0 {
		goto a
	}
	if FI != 0 {
		dc = bU
		goto aM
	}
	FK = 0
	FL = *(*int32)(unsafe.Add(a, _consts[0]))
	FM = *(*int32)(unsafe.Add(a, _consts[68]))
	FN = int32(*(*uint8)(unsafe.Add(a, uint32(FL+FM+db*24)+22)))
	if FN == 0 {
		goto e0
	}
	dc = bU
aM:
	aeg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aeg
	aeh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aeh
	Fn1595(m, b+13136, b+3056)
	a = m.M
	FO = m.ExcPending
	if FO != 0 {
		goto a
	}
	aei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aei
	aej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aej
	ao4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	FP = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ao4))))
	kQ = kO
	fz = dc
	fA = FP
	dd = 65536
e1:
	FV = *(*int32)(unsafe.Add(a, _consts[71]))
	if fA == 0 {
		goto i
	}
	kR = c + fz
	FW = 0
	FX = *(*int32)(unsafe.Add(a, _consts[72]))
	au = kQ + c + 9
	av = FW
	L = qt
	fB = c
e2:
	if dd != 65536 {
		goto e3
	}
	ao5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	fC = c + base.I32_trunc_sat_f64_u(ao5)
	FY = *(*int32)(unsafe.Add(a, uint32(fC)))
	if uint32(FY) <= uint32(av) {
		goto aN
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	if uint32(FZ) <= uint32(av) {
		goto aN
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	bs = *(*int64)(unsafe.Add(a, uint32(fB+F0)))
	if bs == 0 {
		goto aN
	}
	if 18444492273895866367 < uint64(bs) {
		goto e4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bs
aO:
	aek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aek
	ael = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ael
e5:
	F3 = int32(*(*uint16)(unsafe.Add(a, uint32(kR)+6)))
	if dd == F3 {
		goto L
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if F4 != 7 {
		goto e6
	}
	F5 = *(*int32)(unsafe.Add(a, _consts[71]))
	if F5 == FV {
		goto L
	}
e6:
	aem = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aem
	aen = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aen
	aeo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aeo
	aep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aep
	Fn1878(m, b+11536, b+3040, b+3024)
	a = m.M
	F6 = m.ExcPending
	if F6 != 0 {
		goto a
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if 1 < uint64(qx+-1) {
		goto e7
	}
	uh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	ui = float64(0)
	if base.F64_gt(uh, ui)|base.F64_lt(uh, ui) == 1 {
		goto L
	}
	R = L
k:
	k5 = av + 1
	if fA != k5 {
		au = au + 12
		av = k5
		L = R
		fB = fB + 8
		goto e2
	}
	goto i
e8:
	pm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = pm
	pn = 4684358789221056512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = pn
	X8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = X8
	X9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = X9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = pn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = pm
	CK = Fn3789(m, b+8096, b+8080)
	a = m.M
	if CK == 0 {
		goto e9
	}
	dA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dA
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dA
	Ya = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ya
	po = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = po
	jI = 0
	if base.I32_wrap_i64(po) != 7 {
		cY = jI
		goto aP
	}
	aoA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bP = base.I32_trunc_sat_f64_u(aoA)
	jJ = c + bP
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(jJ)+6)))
	if cX == 0 {
		cY = bP
		goto aP
	}
	Yb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = Yb
	Yc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = Yc
	CL = Fn1797(m, b+8064)
	a = m.M
	CM = m.ExcPending
	if CM != 0 {
		goto a
	}
	if CL != 0 {
		cY = bP
		goto aP
	}
	CN = 0
	CO = *(*int32)(unsafe.Add(a, _consts[0]))
	CP = *(*int32)(unsafe.Add(a, _consts[68]))
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(CO+CP+cX*24)+22)))
	if CQ == 0 {
		goto fa
	}
	cY = bP
aP:
	Yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Yd
	Ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = Ye
	Fn1595(m, b+13136, b+8048)
	a = m.M
	CR = m.ExcPending
	if CR != 0 {
		goto a
	}
	Yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Yf
	Yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Yg
	aoB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	jK = base.I32_trunc_sat_f64_u(aoB)
	CS = *(*int32)(unsafe.Add(a, uint32(c+jK)))
	jL = jK
	e2 = jI
	e3 = cY
	cZ = 65536
	e4 = CS
fb:
	CY = *(*int32)(unsafe.Add(a, _consts[71]))
	if e4 != 0 {
		goto fc
	}
	jY = e2
	pD = 0
fd:
	pE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = pE
	ZG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ZG
	if base.I32_wrap_i64(pE) != 7 {
		c2 = 0
		goto aQ
	}
	aoI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bQ = base.I32_trunc_sat_f64_u(aoI)
	jZ = c + bQ
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(jZ)+6)))
	if c1 == 0 {
		c2 = bQ
		goto aQ
	}
	ZH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ZH
	ZI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = ZI
	DB = Fn1797(m, b+7504)
	a = m.M
	DC = m.ExcPending
	if DC != 0 {
		goto a
	}
	if DB != 0 {
		c2 = bQ
		goto aQ
	}
	DD = 0
	DE = *(*int32)(unsafe.Add(a, _consts[0]))
	DF = *(*int32)(unsafe.Add(a, _consts[68]))
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(DE+DF+c1*24)+22)))
	if DG == 0 {
		goto fe
	}
	c2 = bQ
aQ:
	ZJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = ZJ
	ZK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ZK
	Fn1595(m, b+13136, b+7488)
	a = m.M
	DH = m.ExcPending
	if DH != 0 {
		goto a
	}
	ZL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ZL
	ZM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ZM
	aoJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	DI = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aoJ))))
	j0 = jY
	fc = c2
	fd = DI
	c3 = 65536
ff:
	DO = *(*int32)(unsafe.Add(a, _consts[71]))
	if fd != 0 {
		goto fg
	}
	g5 = 7
fh:
	abV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = abV
	abW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = abW
	abX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = abX
	abY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = abY
	if g5 == 0 {
		goto cM
	}
	if g5 != 7 {
		goto fi
	}
	aoT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if base.I32_trunc_sat_f64_u(aoT) == 0 {
		goto cM
	}
fi:
	abZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = abZ
	ab0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ab0
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if 1 < uint64(p2+-1) {
		goto fj
	}
	tS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	tT = float64(0)
	fk = base.F64_gt(tS, tT) | base.F64_lt(tS, tT)
cN:
	dF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_s(fk)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = dF
	p3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = p3
	ab3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ab4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ab5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = ab5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = dF
	ab6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ab6
	ab7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ab7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = p3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ab4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ab3
	Fn445(m, b+13136, l1, b+6752, b+6736, b+6720, b+6704)
	a = m.M
	EF = m.ExcPending
	if EF != 0 {
		goto a
	}
	goto i
fk:
	oB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = oB
	oC = 4684386826767564800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = oC
	Ug = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = Ug
	Uh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = Uh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = oB
	AG = Fn3789(m, b+11024, b+11008)
	a = m.M
	if AG == 0 {
		goto b
	}
	oD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = oD
	oE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = oD
	Ui = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ui
	oF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = oF
	i2 = 0
	if base.I32_wrap_i64(oF) != 7 {
		cQ = i2
		goto aR
	}
	aof = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bM = base.I32_trunc_sat_f64_u(aof)
	i3 = c + bM
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(i3)+6)))
	if cP == 0 {
		cQ = bM
		goto aR
	}
	Uj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = Uk
	AH = Fn1797(m, b+10992)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	if AH != 0 {
		cQ = bM
		goto aR
	}
	AJ = 0
	AK = *(*int32)(unsafe.Add(a, _consts[0]))
	AL = *(*int32)(unsafe.Add(a, _consts[68]))
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(AK+AL+cP*24)+22)))
	if AM == 0 {
		goto fl
	}
	cQ = bM
aR:
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Um
	Fn1595(m, b+13136, b+10976)
	a = m.M
	AN = m.ExcPending
	if AN != 0 {
		goto a
	}
	Un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Uo
	aog = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	i4 = base.I32_trunc_sat_f64_u(aog)
	AO = *(*int32)(unsafe.Add(a, uint32(c+i4)))
	i5 = i4
	eJ = i2
	eK = cQ
	cR = 65536
	eL = AO
fm:
	AU = *(*int32)(unsafe.Add(a, _consts[71]))
	if eL != 0 {
		goto fn
	}
	ji = eJ
	oT = 0
fo:
	oU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = oU
	VQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = VQ
	if base.I32_wrap_i64(oU) != 7 {
		cU = 0
		goto aS
	}
	aon = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bN = base.I32_trunc_sat_f64_u(aon)
	jj = c + bN
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(jj)+6)))
	if cT == 0 {
		cU = bN
		goto aS
	}
	VR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = VR
	VS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = VS
	By = Fn1797(m, b+10416)
	a = m.M
	Bz = m.ExcPending
	if Bz != 0 {
		goto a
	}
	if By != 0 {
		cU = bN
		goto aS
	}
	BA = 0
	BB = *(*int32)(unsafe.Add(a, _consts[0]))
	BC = *(*int32)(unsafe.Add(a, _consts[68]))
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(BB+BC+cT*24)+22)))
	if BD == 0 {
		goto fp
	}
	cU = bN
aS:
	VT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = VT
	VU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = VU
	Fn1595(m, b+13136, b+10400)
	a = m.M
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	VV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = VW
	aoo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	BF = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aoo))))
	jk = ji
	eU = cU
	eV = BF
	cV = 65536
fq:
	BL = *(*int32)(unsafe.Add(a, _consts[71]))
	if eV == 0 {
		goto fr
	}
	cW = c + l1
	jl = c + eU
	BM = 0
	BN = *(*int32)(unsafe.Add(a, _consts[72]))
	td = base.F64_convert_i32_u(l1)
	ao = jk + c + 9
	ap = BM
	i = oT
	eW = c
fs:
	if cV != 65536 {
		goto ft
	}
	aop = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	eX = c + base.I32_trunc_sat_f64_u(aop)
	BO = *(*int32)(unsafe.Add(a, uint32(eX)))
	if uint32(BO) <= uint32(ap) {
		goto aT
	}
	BP = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	if uint32(BP) <= uint32(ap) {
		goto aT
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	bi = *(*int64)(unsafe.Add(a, uint32(eW+BQ)))
	if bi == 0 {
		goto aT
	}
	if 18444492273895866367 < uint64(bi) {
		goto fu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bi
aU:
	VX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = VY
fv:
	BT = int32(*(*uint16)(unsafe.Add(a, uint32(jl)+6)))
	if cV == BT {
		goto M
	}
	BU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if BU != 7 {
		goto fw
	}
	BV = *(*int32)(unsafe.Add(a, _consts[71]))
	if BV == BL {
		goto M
	}
fw:
	VZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = VZ
	V0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = V2
	Fn1878(m, b+12032, b+10384, b+10368)
	a = m.M
	BW = m.ExcPending
	if BW != 0 {
		goto a
	}
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if 1 < uint64(oX+-1) {
		goto fx
	}
	te = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	tf = float64(0)
	if base.F64_gt(te, tf)|base.F64_lt(te, tf) == 1 {
		goto M
	}
	j = i
d:
	jH = ap + 1
	if eV != jH {
		ao = ao + 12
		ap = jH
		i = j
		eW = eW + 8
		goto fs
	}
fr:
	X2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = X2
	X3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = X3
	X4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = X4
	X5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = X5
	X6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = X6
	X7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = X7
	Fn446(m, b+13136, l1, b+9552, b+9536, b+9520)
	a = m.M
	CJ = m.ExcPending
	if CJ != 0 {
		goto a
	}
	goto i
fy:
	n0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = n0
	n1 = 4684962421104705536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = n1
	Qo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Qo
	Qp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Qp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = n0
	yH = Fn3789(m, b+9472, b+9456)
	a = m.M
	if yH == 0 {
		goto b
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = n2
	Qq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Qq
	ip = 0
	if base.I32_wrap_i64(n2) != 7 {
		cI = ip
		goto aV
	}
	anW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bK = base.I32_trunc_sat_f64_u(anW)
	iq = c + bK
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(iq)+6)))
	if cH == 0 {
		cI = bK
		goto aV
	}
	Qr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Qr
	Qs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Qs
	yI = Fn1797(m, b+9440)
	a = m.M
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	if yI != 0 {
		cI = bK
		goto aV
	}
	yK = 0
	yL = *(*int32)(unsafe.Add(a, _consts[0]))
	yM = *(*int32)(unsafe.Add(a, _consts[68]))
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(yL+yM+cH*24)+22)))
	if yN == 0 {
		goto fz
	}
	cI = bK
aV:
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = Qt
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = Qu
	Fn1595(m, b+13136, b+9424)
	a = m.M
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Qv
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Qw
	anX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	ir = base.I32_trunc_sat_f64_u(anX)
	yP = *(*int32)(unsafe.Add(a, uint32(c+ir)))
	is = ir
	eq = ip
	er = cI
	cJ = 65536
	es = yP
fA:
	yV = *(*int32)(unsafe.Add(a, _consts[71]))
	if es != 0 {
		goto fB
	}
	iF = eq
	og = 0
fC:
	oh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = oh
	R0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = R0
	if base.I32_wrap_i64(oh) != 7 {
		cM = 0
		goto aW
	}
	an4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bL = base.I32_trunc_sat_f64_u(an4)
	iG = c + bL
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(iG)+6)))
	if cL == 0 {
		cM = bL
		goto aW
	}
	R1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = R2
	zA = Fn1797(m, b+8848)
	a = m.M
	zB = m.ExcPending
	if zB != 0 {
		goto a
	}
	if zA != 0 {
		cM = bL
		goto aW
	}
	zC = 0
	zD = *(*int32)(unsafe.Add(a, _consts[0]))
	zE = *(*int32)(unsafe.Add(a, _consts[68]))
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(zD+zE+cL*24)+22)))
	if zF == 0 {
		goto fD
	}
	cM = bL
aW:
	R3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = R4
	Fn1595(m, b+13136, b+8832)
	a = m.M
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = R6
	an5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	zH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(an5))))
	iH = iF
	eB = cM
	eC = zH
	cN = 65536
fE:
	zN = *(*int32)(unsafe.Add(a, _consts[71]))
	if eC == 0 {
		goto i
	}
	iI = c + l1
	iJ = c + eB
	zO = 0
	zP = *(*int32)(unsafe.Add(a, _consts[72]))
	al = iH + c + 9
	am = zO
	Q = og
	eD = c
fF:
	if cN != 65536 {
		goto fG
	}
	an6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	eE = c + base.I32_trunc_sat_f64_u(an6)
	zQ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if uint32(zQ) <= uint32(am) {
		goto aX
	}
	zR = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	if uint32(zR) <= uint32(am) {
		goto aX
	}
	zS = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	bd = *(*int64)(unsafe.Add(a, uint32(eD+zS)))
	if bd == 0 {
		goto aX
	}
	if 18444492273895866367 < uint64(bd) {
		goto fH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bd
aY:
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = R7
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = R8
fI:
	zV = int32(*(*uint16)(unsafe.Add(a, uint32(iJ)+6)))
	if cN == zV {
		goto N
	}
	zW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if zW != 7 {
		goto fJ
	}
	zX = *(*int32)(unsafe.Add(a, _consts[71]))
	if zX == zN {
		goto N
	}
fJ:
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Sa
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Sc
	Fn1878(m, b+11712, b+8816, b+8800)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	if 1 < uint64(ok+-1) {
		goto fK
	}
	sH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	sI = float64(0)
	if base.F64_gt(sH, sI)|base.F64_lt(sH, sI) == 1 {
		goto N
	}
	U = Q
m:
	i1 = am + 1
	if eC != i1 {
		al = al + 12
		am = i1
		Q = U
		eD = eD + 8
		goto fF
	}
	goto i
fL:
	nY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = nY
	nZ = 4684958297936101376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = nZ
	Qm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = Qm
	Qn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = Qn
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = nY
	yG = Fn3789(m, b+3648, b+3632)
	a = m.M
	if yG == 0 {
		goto b
	}
	goto f
fM:
	nW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = nW
	nX = 4684958023058194432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = nX
	Qk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = Qk
	Ql = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Ql
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = nW
	yF = Fn3789(m, b+2288, b+2272)
	a = m.M
	if yF != 0 {
		e = c
		goto p
	}
	goto b
fN:
	nU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = nU
	nV = 4683991002581565440
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = nV
	Qi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = Qi
	Qj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = Qj
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = nU
	yE = Fn3789(m, b+2256, b+2240)
	a = m.M
	if yE == 0 {
		goto b
	}
	e = c
	goto p
fO:
	mO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = mO
	mP = 4676659459047555072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = mP
	KO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = KO
	KP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = KP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = mO
	vU = Fn3789(m, b+6352, b+6336)
	a = m.M
	if vU == 0 {
		goto b
	}
	a4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a4
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a5
	KQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = KQ
	mQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = mQ
	hz = 0
	if base.I32_wrap_i64(mQ) != 7 {
		cB = hz
		goto aZ
	}
	ann = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bI = base.I32_trunc_sat_f64_u(ann)
	hA = c + bI
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(hA)+6)))
	if cA == 0 {
		cB = bI
		goto aZ
	}
	KR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = KR
	KS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = KS
	vV = Fn1797(m, b+6320)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	if vV != 0 {
		cB = bI
		goto aZ
	}
	vX = 0
	vY = *(*int32)(unsafe.Add(a, _consts[0]))
	vZ = *(*int32)(unsafe.Add(a, _consts[68]))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(vY+vZ+cA*24)+22)))
	if v0 == 0 {
		goto fP
	}
	cB = bI
aZ:
	KT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = KT
	KU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = KU
	Fn1595(m, b+13440, b+6304)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	ano = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	hB = base.I32_trunc_sat_f64_u(ano)
	v2 = *(*int32)(unsafe.Add(a, uint32(c+hB)))
	hC = hB
	d5 = hz
	d6 = cB
	cC = 65536
	d7 = v2
fQ:
	v8 = *(*int32)(unsafe.Add(a, _consts[71]))
	if d7 != 0 {
		goto fR
	}
	hP = d5
	m3 = 0
fS:
	m4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = m4
	Mo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Mo
	if base.I32_wrap_i64(m4) != 7 {
		cF = 0
		goto a0
	}
	anv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bJ = base.I32_trunc_sat_f64_u(anv)
	hQ = c + bJ
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(hQ)+6)))
	if cE == 0 {
		cF = bJ
		goto a0
	}
	Mp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Mp
	Mq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Mq
	wL = Fn1797(m, b+5760)
	a = m.M
	wM = m.ExcPending
	if wM != 0 {
		goto a
	}
	if wL != 0 {
		cF = bJ
		goto a0
	}
	wN = 0
	wO = *(*int32)(unsafe.Add(a, _consts[0]))
	wP = *(*int32)(unsafe.Add(a, _consts[68]))
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(wO+wP+cE*24)+22)))
	if wQ == 0 {
		goto fT
	}
	cF = bJ
a0:
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = Ms
	Fn1595(m, b+13136, b+5744)
	a = m.M
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	Mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Mt
	Mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Mu
	anw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	wS = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anw))))
	hR = hP
	ef = wS
	cG = 65536
	eg = cF
fU:
	wY = *(*int32)(unsafe.Add(a, _consts[71]))
	if ef == 0 {
		goto fV
	}
	bF = c + l1
	hS = c + eg
	wZ = 0
	w0 = *(*int32)(unsafe.Add(a, _consts[72]))
	bH = base.F64_convert_i32_u(l1)
	ah = hR + c + 9
	ai = wZ
	f = m3
	eh = c
fW:
	if cG != 65536 {
		goto fX
	}
	anx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	ei = c + base.I32_trunc_sat_f64_u(anx)
	w1 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if uint32(w1) <= uint32(ai) {
		goto a1
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if uint32(w2) <= uint32(ai) {
		goto a1
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	a8 = *(*int64)(unsafe.Add(a, uint32(eh+w3)))
	if a8 == 0 {
		goto a1
	}
	if 18444492273895866367 < uint64(a8) {
		goto fY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a8
a2:
	Mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Mv
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Mw
fZ:
	w6 = int32(*(*uint16)(unsafe.Add(a, uint32(hS)+6)))
	if cG == w6 {
		goto O
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if w7 != 7 {
		goto f0
	}
	w8 = *(*int32)(unsafe.Add(a, _consts[71]))
	if w8 == wY {
		goto O
	}
f0:
	Mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = Mx
	My = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = My
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Mz
	MA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = MA
	Fn1878(m, b+12656, b+5728, b+5712)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if 1 < uint64(m7+-1) {
		goto f1
	}
	r2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	r3 = float64(0)
	if base.F64_gt(r2, r3)|base.F64_lt(r2, r3) == 1 {
		goto O
	}
	g = f
c:
	im = ai + 1
	if ef != im {
		ah = ah + 12
		ai = im
		f = g
		eh = eh + 8
		goto fW
	}
fV:
	Pb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = Pb
	Pc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = Pc
	Fn3808(m, b+13136, b+4592, 87728, 1273544)
	a = m.M
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = nE
	yd = Fn3788(m, b+4576, 100696, 8)
	a = m.M
	if yd != 0 {
		goto f2
	}
	Pd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = Pd
	Pe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = Pe
	Fn3808(m, b+13136, b+4560, 87728, 1273616)
	a = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = nG
	yf = Fn3788(m, b+4544, 100744, 5)
	a = m.M
	if yf == 0 {
		goto f3
	}
f2:
	Pf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = Pg
	Fn3808(m, b+13136, b+4528, 119456, 1273688)
	a = m.M
	yg = m.ExcPending
	if yg != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gt
	Ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ph
	if base.B2i32(gt == 0) == 0 {
		goto f4
	}
	dO = float64(0)
a3:
	nI = 2
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = nI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dO
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Pl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nI
	Pm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = Pn
	Fn3808(m, b+13136, b+4496, 87728, 1273832)
	a = m.M
	yi = m.ExcPending
	if yi != 0 {
		goto a
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = nJ
	yj = Fn3788(m, b+4480, 100696, 8)
	a = m.M
	if yj != 0 {
		goto f5
	}
	Po = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = Po
	Pp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = Pp
	Fn3808(m, b+13136, b+4464, 87728, 1273904)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = nL
	yl = Fn3788(m, b+4448, 100744, 5)
	a = m.M
	if yl == 0 {
		goto f6
	}
f5:
	Pq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = Pq
	Pr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = Pr
	Fn3808(m, b+13136, b+4432, 119456, 1273976)
	a = m.M
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gv
	Ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ps
	if base.B2i32(gv == 0) == 0 {
		goto f7
	}
	dP = float64(0)
a4:
	nN = 2
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = nN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dP
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = Pw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nN
	Px = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Px
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gx
	if 1 < uint64(gx+-1) {
		goto f8
	}
	sg = *(*float64)(unsafe.Add(a, uint32(l3)))
	sh = float64(0)
	if base.F64_gt(sg, sh)|base.F64_lt(sg, sh) != 1 {
		goto a5
	}
cO:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gy
	PC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = PC
	if 1 < uint64(gy+-1) {
		goto f9
	}
	sk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	sl = float64(0)
	if base.F64_gt(sk, sl)|base.F64_lt(sk, sl) != 1 {
		goto a6
	}
cP:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gz
	PG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = PG
	if 1 < uint64(gz+-1) {
		goto ga
	}
	sm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	sn = float64(0)
	if base.F64_gt(sm, sn)|base.F64_lt(sm, sn) != 1 {
		goto a7
	}
cQ:
	nR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(nR+-1) {
		goto gb
	}
	so = *(*float64)(unsafe.Add(a, uint32(l3)))
	sp = float64(0)
	ep = base.F64_gt(so, sp) | base.F64_lt(so, sp) ^ 1
cR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 2
	hm = base.F64_convert_i32_u(ep)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = hm
	sq = float64(0)
	if base.F64_gt(hm, sq)|base.F64_lt(hm, sq) != 0 {
		goto gc
	}
	PP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = PP
	PQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = PQ
gc:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gE
	PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = PR
	if 1 < uint64(gE+-1) {
		goto gd
	}
	sr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	ss = float64(0)
	if base.F64_gt(sr, ss)|base.F64_lt(sr, ss) != 1 {
		goto a8
	}
cS:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gF
	PV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = PV
	if 1 < uint64(gF+-1) {
		goto ge
	}
	st = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	su = float64(0)
	if base.F64_gt(st, su)|base.F64_lt(st, su) != 1 {
		goto a9
	}
cT:
	P2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = P3
	P4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = P4
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = P5
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = P7
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = P9
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = Qa
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = Qb
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Qc
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = Qe
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = Qf
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = Qg
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = Qh
	Fn442(m, b+13136, l1, b+4128, b+4112, b+4096, b+4080, b+4064, b+4048, b+4032, b+4016)
	a = m.M
	yD = m.ExcPending
	if yD != 0 {
		goto a
	}
	goto i
eI:
	if af != 195 {
		goto gf
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	hy = vR
gg:
	switch hy&65535 + -109 {
	case 0:
		goto gh
	default:
		goto b
	case 7:
		goto fk
	}
eH:
	if af != 195 {
		goto gi
	}
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	hx = vO
gj:
	switch hx&65535 + -107 {
	case 0:
		goto gk
	default:
		goto b
	case 4:
		goto fy
	case 8:
		goto e8
	}
eG:
	if af != 195 {
		goto gl
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	hw = vJ
gm:
	switch hw&65535 + -101 {
	case 0:
		goto gn
	default:
		goto b
	case 4:
		goto fO
	case 11:
		goto gp
	case 15:
		goto gq
	}
eD:
	if af != 195 {
		goto gr
	}
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	hv = vE
gs:
	switch hv&65535 + -98 {
	case 0:
		goto gt
	default:
		goto b
	case 6:
		goto gu
	case 10:
		goto gv
	}
eC:
	if af != 195 {
		goto gw
	}
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	ht = vC
gx:
	hu = ht&65535 + -97
	if 15 < uint32(hu) {
		goto b
	}
	if int32(1)<<(uint(hu)%32)&32833 == 0 {
		goto b
	}
	e = c
	goto p
eF:
	if af != 195 {
		goto gy
	}
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	hs = vu
gz:
	switch hs&65535 + -97 {
	case 0:
		goto gA
	case 1:
		goto gB
	default:
		goto b
	case 11:
		goto gC
	case 12:
		goto gD
	case 15:
		goto gE
	case 18:
		goto gF
	}
eE:
	if af != 195 {
		goto gG
	}
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	hr = vq
gH:
	switch hr&65535 + -99 {
	case 0:
		goto gI
	case 1:
		goto fN
	default:
		goto b
	case 6:
		goto fL
	case 16:
		goto fM
	case 20:
		goto gJ
	}
gG:
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	hr = vr
	goto gH
gJ:
	mk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = mk
	ml = 4684958572814008320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = ml
	Kk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = Kk
	Kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = Kl
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = mk
	vt = Fn3789(m, b+3712, b+3696)
	a = m.M
	if vt != 0 {
		goto f
	}
	goto b
gI:
	mi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = mi
	mj = 4684351917273382912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = mj
	Ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Ki
	Kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = Kj
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = mi
	vs = Fn3789(m, b+3680, b+3664)
	a = m.M
	if vs != 0 {
		goto f
	}
	goto b
gy:
	vv = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	hs = vv
	goto gz
gD:
	mw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = mw
	mx = 4684354391174545408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = mx
	Kw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = Kw
	Kx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = Kx
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = mx
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = mw
	vB = Fn3789(m, b+3904, b+3888)
	a = m.M
	if vB != 0 {
		goto f
	}
	goto b
gB:
	mu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = mu
	mv = 4684352741907103744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = mv
	Ku = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = Ku
	Kv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = Kv
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = mu
	vA = Fn3789(m, b+3872, b+3856)
	a = m.M
	if vA != 0 {
		goto f
	}
	goto b
gA:
	ms = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = ms
	mt = 4684959122569822208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = mt
	Ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = Ks
	Kt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = Kt
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ms
	vz = Fn3789(m, b+3840, b+3824)
	a = m.M
	if vz != 0 {
		goto f
	}
	goto b
gC:
	mq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = mq
	mr = 4684354116296638464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = mr
	Kq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = Kq
	Kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = Kr
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = mq
	vy = Fn3789(m, b+3808, b+3792)
	a = m.M
	if vy != 0 {
		goto f
	}
	goto b
gE:
	mo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = mo
	mp = 4684958847691915264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = mp
	Ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = Ko
	Kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = Kp
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = mo
	vx = Fn3789(m, b+3776, b+3760)
	a = m.M
	if vx == 0 {
		goto b
	}
	e = c
	goto p
gF:
	mm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = mm
	mn = 4683038275756097536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = mn
	Km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = Km
	Kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = Kn
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = mm
	vw = Fn3789(m, b+3744, b+3728)
	a = m.M
	if vw == 0 {
		goto b
	}
	e = c
	goto p
gw:
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	ht = vD
	goto gx
gr:
	vF = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	hv = vF
	goto gs
gu:
	mC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = mC
	mD = 4684959947203543040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = mD
	KC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = KC
	KD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = KD
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = mC
	vI = Fn3789(m, b+4000, b+3984)
	a = m.M
	if vI != 0 {
		goto f
	}
	goto b
gt:
	mA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = mA
	mB = 4684959672325636096
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = mB
	KA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = KA
	KB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = KB
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = mA
	vH = Fn3789(m, b+3968, b+3952)
	a = m.M
	if vH != 0 {
		goto f
	}
	goto b
gv:
	my = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = my
	mz = 4684959397447729152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = mz
	Ky = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = Ky
	Kz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = Kz
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = mz
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = my
	vG = Fn3789(m, b+3936, b+3920)
	a = m.M
	if vG == 0 {
		goto b
	}
	e = c
	goto p
gl:
	vK = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	hw = vK
	goto gm
gq:
	mI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = mI
	mJ = 4684046527918768128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = mJ
	KI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = KJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = mI
	vN = Fn3789(m, b+6448, b+6432)
	a = m.M
	if vN != 0 {
		goto f
	}
	goto b
gp:
	mG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = mG
	mH = 4684961871348891648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = mH
	KG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = KG
	KH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = KH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = mG
	vM = Fn3789(m, b+6416, b+6400)
	a = m.M
	if vM != 0 {
		goto f
	}
	goto b
gn:
	mE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = mE
	mF = 4684961321593077760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = mF
	KE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = KE
	KF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = KF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = mE
	vL = Fn3789(m, b+6384, b+6368)
	a = m.M
	if vL != 0 {
		goto f
	}
	goto b
gi:
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	hx = vP
	goto gj
gk:
	mK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = mK
	mL = 4684964070372147200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = mL
	KK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = KK
	KL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = KL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = mK
	vQ = Fn3789(m, b+9504, b+9488)
	a = m.M
	if vQ != 0 {
		goto f
	}
	goto b
gf:
	vS = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	hy = vS
	goto gg
gh:
	mM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = mM
	mN = 4684964620127961088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = mN
	KM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = KM
	KN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = KN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = mM
	vT = Fn3789(m, b+11056, b+11040)
	a = m.M
	if vT != 0 {
		goto f
	}
	goto b
fP:
	v3 = int32(*(*uint16)(unsafe.Add(a, uint32(hA))))
	v4 = 0
	v5 = *(*int32)(unsafe.Add(a, _consts[0]))
	v6 = *(*int32)(unsafe.Add(a, _consts[68]))
	v7 = *(*int32)(unsafe.Add(a, uint32(v5+v6+cA*24)+8))
	hC = 0
	d5 = v7 + 8
	d6 = bI
	cC = cA
	d7 = v3
	goto fQ
fR:
	d8 = c + hC
	hD = c + d6
	hE = 0
	v9 = *(*int32)(unsafe.Add(a, _consts[72]))
	ag = hE
	cD = d5
	k = 0
	d9 = hE
gK:
	if cC != 65536 {
		goto gL
	}
	wa = *(*int32)(unsafe.Add(a, uint32(d8)))
	if uint32(wa) <= uint32(ag) {
		goto ba
	}
	wb = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if uint32(wb) <= uint32(ag) {
		goto ba
	}
	wc = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	a6 = *(*int64)(unsafe.Add(a, uint32(c+(d9+wc))))
	if a6 == 0 {
		goto ba
	}
	if 18444492273895866367 < uint64(a6) {
		goto gM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a6
bb:
	KV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = KV
	KW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = KW
gN:
	wf = int32(*(*uint16)(unsafe.Add(a, uint32(hD)+6)))
	if cC == wf {
		goto P
	}
	wg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if wg != 7 {
		goto gO
	}
	wh = *(*int32)(unsafe.Add(a, _consts[71]))
	if wh == v8 {
		goto P
	}
gO:
	KX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = KX
	KY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = KY
	KZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = KZ
	K0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = K0
	Fn1878(m, b+12736, b+6288, b+6272)
	a = m.M
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	if 1 < uint64(mT+-1) {
		goto gP
	}
	rV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	rW = float64(0)
	if base.F64_gt(rV, rW)|base.F64_lt(rV, rW) == 1 {
		goto P
	}
	l = k
g:
	hN = cD + 12
	hO = ag + 1
	if d7 != hO {
		ag = hO
		cD = hN
		k = l
		d9 = d9 + 8
		goto gK
	}
	hP = hN
	m3 = l
	goto fS
ba:
	mS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = mS
	goto bb
gL:
	ea = c + cD
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(ea+8))))
	if wd&4 == 0 {
		l = k
		goto g
	}
	mR = int64(*(*uint8)(unsafe.Add(a, uint32(ea+9))))
	if mR == 5 {
		l = k
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mR
	we = *(*int32)(unsafe.Add(a, uint32(ea+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(we)
	goto gN
gM:
	if a6&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a6)), float64(2.251799813685248e+15))
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(a6)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a6))
	goto bb
P:
	K3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = K3
	K4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = K4
	eb = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if eb == 72 {
		goto gQ
	}
	if eb != 7 {
		goto gR
	}
	anp = *(*float64)(unsafe.Add(a, uint32(l4)))
	if d6 != base.I32_trunc_sat_f64_u(anp) {
		goto q
	}
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(hD)+6)))
	if cC != wk {
		goto q
	}
	ec = c + cD
	wl = *(*int32)(unsafe.Add(a, uint32(ec+4)))
	anq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if wl != base.I32_trunc_sat_f64_u(anq) {
		goto q
	}
	wm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(ec+9))))
	if wm != wn {
		goto q
	}
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(ec+8))))
	if wo&1 != 0 {
		goto q
	}
	K5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = K5
	K6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = K6
	wp = m.G0
	r = wp - 48
	m.G0 = r
	hF = *(*int32)(unsafe.Add(a, _consts[0]))
	anr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	hG = hF + base.I32_trunc_sat_f64_u(anr)
	wq = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	ed = hF + wq
	wr = int32(*(*uint16)(unsafe.Add(a, uint32(hG)+6)))
	if wr != 0 {
		goto gS
	}
	hH = ed + ag*20
	rX = *(*float64)(unsafe.Add(a, uint32(hH)+8))
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(hH)+17)))
	if bZ != 58 {
		goto gT
	}
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bZ
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = rX
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = bZ
	mU = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = mU
	*(*int64)(unsafe.Add(a, uint32(r))) = mU
	Fn3786(m, r+32, r)
	a = m.M
	K7 = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = K7
	K8 = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K8
cU:
	m.G0 = r + 48
gU:
	LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = LC
	LD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = LD
	LE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = LE
	LF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = LF
	LG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = LG
	LH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = LH
	Fn3808(m, b+13136, b+6112, 84000, 1682504)
	a = m.M
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = gm
	LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = LI
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = LJ
	LK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = LL
	Fn2465(m, b+13136, b+6096, b+6080, b+6064)
	a = m.M
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gp
	LM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = LM
	if 1 < uint64(gp+-1) {
		goto gV
	}
	rY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	rZ = float64(0)
	if base.F64_gt(rY, rZ)|base.F64_lt(rY, rZ) == 1 {
		goto cV
	}
	l = k
	goto g
gP:
	if mT == 0 {
		l = k
		goto g
	}
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = K1
	K2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = K2
	wj = Fn3682(m, b+6256)
	a = m.M
	if wj == 0 {
		l = k
		goto g
	}
	goto P
Q:
	LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = LA
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = LB
	goto gU
R:
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = mW
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Lu
	if base.I32_wrap_i64(mW) != 0 {
		goto gW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = base.F64_convert_i32_u(hK)
	mX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = mX
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = Lv
	Fn2158(m, b+13136, b+6208, aJ)
	a = m.M
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Lw
	Lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Lx
gW:
	Ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ly
	Lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Lz
	goto Q
bc:
	mV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = mV
	goto R
q:
	Lo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = Lo
	Lp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = Lp
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = Lq
	Lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = Lr
	Fn2472(m, b+13136, b+6176, b+6160)
	a = m.M
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	Ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ls
	Lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Lt
	goto Q
gR:
	if eb&-129 != 67 {
		goto q
	}
	Lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if Lh != 1 {
		goto q
	}
	Li = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = Li
	Lj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = Lj
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = Lk
	Ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = Ll
	Fn1680(m, b+13136, b+6144, b+6128)
	a = m.M
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	Lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Lm
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Ln
	goto Q
gQ:
	La = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if La != 1 {
		goto q
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if base.F64_gt(cf, float64(-1)) == 0 {
		goto cW
	}
	if base.F64_lt(cf, float64(4.294967296e+09)) == 0 {
		goto cW
	}
	aJ = base.I32_trunc_sat_f64_u(cf)
gX:
	if 2147483646 < uint32(aJ) {
		goto cX
	}
	if base.F64_ne(cf, base.F64_convert_i32_u(aJ)) != 0 {
		goto cX
	}
	ant = *(*float64)(unsafe.Add(a, uint32(l4)))
	hK = base.I32_trunc_sat_f64_u(ant)
	ee = c + hK
	ws = *(*int32)(unsafe.Add(a, uint32(ee)))
	if uint32(ws) <= uint32(aJ) {
		goto bc
	}
	wt = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	if uint32(wt) <= uint32(aJ) {
		goto bc
	}
	wu = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	a7 = *(*int64)(unsafe.Add(a, uint32(c+wu+aJ<<3)))
	if a7 == 0 {
		goto bc
	}
	if 18444492273895866367 < uint64(a7) {
		goto gY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a7
	goto R
gS:
	hI = ag << 3
	K9 = int64(*(*uint8)(unsafe.Add(a, uint32(ed+ag+hI&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = K9
	ans = *(*float64)(unsafe.Add(a, uint32(ed+hI+ag&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ans
	goto cU
gT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = rX
	goto cU
cW:
	if base.F64_gt(cf, float64(0)) != 0 {
		goto gZ
	}
	hJ = 0
g0:
	aJ = hJ
	goto gX
gZ:
	hJ = -1
	goto g0
cX:
	Lb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = Lb
	Lc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = Lc
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = Ld
	Le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = Le
	Fn2472(m, b+13136, b+6240, b+6224)
	a = m.M
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Lf
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Lg
	goto Q
gY:
	if a7&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a7)), float64(2.251799813685248e+15))
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(a7)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a7))
	goto R
cV:
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if mY == 0 {
		l = k
		goto g
	}
	if mY != 7 {
		goto g1
	}
	anu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if base.I32_trunc_sat_f64_u(anu) == 0 {
		l = k
		goto g
	}
g1:
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = LP
	LQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = LQ
	wC = Fn3788(m, b+6032, 119456, 7)
	a = m.M
	if wC != 0 {
		l = k
		goto g
	}
	LR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = LR
	LS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = LS
	wD = Fn3788(m, b+6016, 3152, 5)
	a = m.M
	if wD != 0 {
		l = k
		goto g
	}
	LT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = LT
	LU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = LU
	wE = Fn3788(m, b+6000, 101232, 12)
	a = m.M
	if wE == 0 {
		goto g2
	}
	LV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = LV
	LW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = LW
g2:
	LX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = LX
	LY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = LY
	LZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = LZ
	L0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = L0
	Fn3808(m, b+13312, b+5984, 84000, 1682576)
	a = m.M
	wF = m.ExcPending
	if wF != 0 {
		goto a
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = mZ
	L2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = L2
	L3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = L3
	L5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = L5
	L6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = L6
	Fn2465(m, b+13136, b+5968, b+5952, b+5936)
	a = m.M
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dv
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dv
	if 1 < uint64(dv+-1) {
		goto g3
	}
	r0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	r1 = float64(0)
	if base.F64_gt(r0, r1)|base.F64_lt(r0, r1) != 1 {
		goto bd
	}
	l = k
	goto g
gV:
	if gp == 0 {
		l = k
		goto g
	}
	LN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = LN
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = LO
	wB = Fn3682(m, b+6048)
	a = m.M
	if wB == 0 {
		l = k
		goto g
	}
	goto cV
bd:
	if k == 6 {
		goto g4
	}
	wI = 0
	hL = Fn3676(m, wI, 6)
	a = m.M
	wJ = *(*int32)(unsafe.Add(a, _consts[0]))
	hM = hL + wJ
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(hM))) = v9 + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(hL)
g4:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = S
	m2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = S
	Mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = Mc
	Md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = Md
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = S
	Me = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = Mh
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = Mi
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = Mj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = S
	Mk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = Mk
	Ml = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = Ml
	Mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = Mm
	Mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = Mn
	Fn1311(m, b+13136, b+5904, l1, b+5888, b+5872, b+5856, b+5840, b+5824, b+5808, b+5792, b+5776)
	a = m.M
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	l = 6
	goto g
g3:
	if dv == 0 {
		goto bd
	}
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = Mb
	wH = Fn3682(m, b+5920)
	a = m.M
	if wH != 0 {
		l = k
		goto g
	}
	goto bd
fT:
	wT = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	wU = 0
	wV = *(*int32)(unsafe.Add(a, _consts[0]))
	wW = *(*int32)(unsafe.Add(a, _consts[68]))
	wX = *(*int32)(unsafe.Add(a, uint32(wV+wW+cE*24)+8))
	hR = wX + 8
	ef = wT
	cG = cE
	eg = bJ
	goto fU
a1:
	m6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = m6
	goto a2
fX:
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-1))))
	if w4&4 == 0 {
		g = f
		goto c
	}
	m5 = int64(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if m5 == 5 {
		g = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = m5
	w5 = *(*int32)(unsafe.Add(a, uint32(ah+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(w5)
	goto fZ
fY:
	if a8&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a8)), float64(2.251799813685248e+15))
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(a8)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a8))
	goto a2
O:
	MD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = MD
	ME = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ME
	ej = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ej == 72 {
		goto g5
	}
	if ej != 7 {
		goto g6
	}
	anz = *(*float64)(unsafe.Add(a, uint32(l5)))
	if eg != base.I32_trunc_sat_f64_u(anz) {
		goto r
	}
	xb = int32(*(*uint16)(unsafe.Add(a, uint32(hS)+6)))
	if cG != xb {
		goto r
	}
	xc = *(*int32)(unsafe.Add(a, uint32(ah+-5)))
	anA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if xc != base.I32_trunc_sat_f64_u(anA) {
		goto r
	}
	xd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if xd != xe {
		goto r
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-1))))
	if xf&1 != 0 {
		goto r
	}
	MF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = MF
	MG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = MG
	xg = m.G0
	s = xg - 48
	m.G0 = s
	hT = *(*int32)(unsafe.Add(a, _consts[0]))
	anB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	hU = hT + base.I32_trunc_sat_f64_u(anB)
	xh = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	ek = hT + xh
	xi = int32(*(*uint16)(unsafe.Add(a, uint32(hU)+6)))
	if xi != 0 {
		goto g7
	}
	hV = ek + ai*20
	r4 = *(*float64)(unsafe.Add(a, uint32(hV)+8))
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(hV)+17)))
	if b0 != 58 {
		goto g8
	}
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = b0
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = r4
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = b0
	m8 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = m8
	*(*int64)(unsafe.Add(a, uint32(s))) = m8
	Fn3786(m, s+32, s)
	a = m.M
	MH = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = MH
	MI = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = MI
cY:
	m.G0 = s + 48
	MK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ML
g9:
	Ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ne
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Nf
	hZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hZ != 72 {
		goto ha
	}
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if Ng != 1 {
		goto be
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if base.F64_gt(ch, float64(-1)) == 0 {
		goto cZ
	}
	if base.F64_lt(ch, float64(4.294967296e+09)) == 0 {
		goto cZ
	}
	aL = base.I32_trunc_sat_f64_u(ch)
hb:
	if 2147483646 < uint32(aL) {
		goto c0
	}
	if base.F64_ne(ch, base.F64_convert_i32_u(aL)) != 0 {
		goto c0
	}
	anE = *(*float64)(unsafe.Add(a, uint32(l4)))
	h1 = base.I32_trunc_sat_f64_u(anE)
	em = c + h1
	xq = *(*int32)(unsafe.Add(a, uint32(em)))
	if uint32(xq) <= uint32(aL) {
		goto bf
	}
	xr = *(*int32)(unsafe.Add(a, uint32(em)+8))
	if uint32(xr) <= uint32(aL) {
		goto bf
	}
	xs = *(*int32)(unsafe.Add(a, uint32(em)+4))
	ba = *(*int64)(unsafe.Add(a, uint32(c+xs+aL<<3)))
	if ba == 0 {
		goto bf
	}
	if 18444492273895866367 < uint64(ba) {
		goto hc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ba
bg:
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = nd
	NA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = NA
	if base.I32_wrap_i64(nd) != 0 {
		goto hd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = base.F64_convert_i32_u(h1)
	ne = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = ne
	NB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = NB
	Fn2158(m, b+13136, b+5456, aL)
	a = m.M
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	NC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = NC
	ND = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ND
hd:
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = NE
	NF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = NF
bh:
	NG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = NH
	NI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = NK
	NL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = NL
	Fn3808(m, b+13136, b+5440, 84000, 1682648)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = gq
	NM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = NP
	Fn2465(m, b+13136, b+5424, b+5408, b+5392)
	a = m.M
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gs
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = NQ
	if 1 < uint64(gs+-1) {
		goto he
	}
	r5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	r6 = float64(0)
	if base.F64_gt(r5, r6)|base.F64_lt(r5, r6) == 1 {
		goto c1
	}
	g = f
	goto c
f1:
	if m7 == 0 {
		g = f
		goto c
	}
	MB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = MC
	xa = Fn3682(m, b+5696)
	a = m.M
	if xa == 0 {
		g = f
		goto c
	}
	goto O
S:
	Nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Nc
	Nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Nd
	goto g9
T:
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = na
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = M6
	if base.I32_wrap_i64(na) != 0 {
		goto hf
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = base.F64_convert_i32_u(hY)
	nb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = nb
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = M7
	Fn2158(m, b+13136, b+5648, aK)
	a = m.M
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = M8
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = M9
hf:
	Na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Na
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Nb
	goto S
bi:
	m9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = m9
	goto T
r:
	M0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = M0
	M1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = M1
	M2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = M3
	Fn2472(m, b+13136, b+5616, b+5600)
	a = m.M
	xo = m.ExcPending
	if xo != 0 {
		goto a
	}
	M4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = M5
	goto S
g6:
	if ej&-129 != 67 {
		goto r
	}
	MT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if MT != 1 {
		goto r
	}
	MU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = MU
	MV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = MV
	MW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = MW
	MX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = MX
	Fn1680(m, b+13136, b+5584, b+5568)
	a = m.M
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	MY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = MY
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = MZ
	goto S
g5:
	MM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if MM != 1 {
		goto r
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if base.F64_gt(cg, float64(-1)) == 0 {
		goto c2
	}
	if base.F64_lt(cg, float64(4.294967296e+09)) == 0 {
		goto c2
	}
	aK = base.I32_trunc_sat_f64_u(cg)
hg:
	if 2147483646 < uint32(aK) {
		goto c3
	}
	if base.F64_ne(cg, base.F64_convert_i32_u(aK)) != 0 {
		goto c3
	}
	anD = *(*float64)(unsafe.Add(a, uint32(l5)))
	hY = base.I32_trunc_sat_f64_u(anD)
	el = c + hY
	xj = *(*int32)(unsafe.Add(a, uint32(el)))
	if uint32(xj) <= uint32(aK) {
		goto bi
	}
	xk = *(*int32)(unsafe.Add(a, uint32(el)+8))
	if uint32(xk) <= uint32(aK) {
		goto bi
	}
	xl = *(*int32)(unsafe.Add(a, uint32(el)+4))
	a9 = *(*int64)(unsafe.Add(a, uint32(c+xl+aK<<3)))
	if a9 == 0 {
		goto bi
	}
	if 18444492273895866367 < uint64(a9) {
		goto hh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a9
	goto T
g7:
	hW = ai << 3
	MJ = int64(*(*uint8)(unsafe.Add(a, uint32(ek+ai+hW&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = MJ
	anC = *(*float64)(unsafe.Add(a, uint32(ek+hW+ai&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = anC
	goto cY
g8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = r4
	goto cY
c2:
	if base.F64_gt(cg, float64(0)) != 0 {
		goto hi
	}
	hX = 0
hj:
	aK = hX
	goto hg
hi:
	hX = -1
	goto hj
c3:
	MN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = MO
	MP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = MP
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = MQ
	Fn2472(m, b+13136, b+5680, b+5664)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	MR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = MR
	MS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = MS
	goto S
hh:
	if a9&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a9)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(a9)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(a9))
	goto T
bf:
	nc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = nc
	goto bg
be:
	Nu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = Nx
	Fn2472(m, b+13136, b+5520, b+5504)
	a = m.M
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Ny
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Nz
	goto bh
ha:
	if hZ&-129 != 67 {
		goto be
	}
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if Nn != 1 {
		goto be
	}
	No = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = No
	Np = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = Nq
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = Nr
	Fn1680(m, b+13136, b+5552, b+5536)
	a = m.M
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Nt
	goto bh
cZ:
	if base.F64_gt(ch, float64(0)) != 0 {
		goto hk
	}
	h0 = 0
hl:
	aL = h0
	goto hb
hk:
	h0 = -1
	goto hl
c0:
	Nh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = Nj
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = Nk
	Fn2472(m, b+13136, b+5488, b+5472)
	a = m.M
	xt = m.ExcPending
	if xt != 0 {
		goto a
	}
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Nm
	goto bh
hc:
	if ba&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ba)), float64(2.251799813685248e+15))
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(ba)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ba))
	goto bg
c1:
	r7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	xA = base.B2i32(b1 == 0)
	if b1 == 0 {
		goto hm
	}
	if b1 != 7 {
		goto bj
	}
	if base.I32_trunc_sat_f64_u(r7) != 0 {
		goto bj
	}
hm:
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if nf == 0 {
		g = f
		goto c
	}
	if nf != 7 {
		goto bj
	}
	anF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if base.I32_trunc_sat_f64_u(anF) == 0 {
		g = f
		goto c
	}
bj:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if aj|128 != 195 {
		goto e
	}
	anG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	o = c + base.I32_trunc_sat_f64_u(anG)
	xB = *(*int32)(unsafe.Add(a, uint32(o)))
	switch xB + -4 {
	case 0:
		goto hn
	case 1:
		goto ho
	default:
	case 3:
		goto hp
	case 4:
		goto hq
	case 8:
		goto hr
	case 10:
		goto hs
	case 19:
		goto ht
	}
e:
	dM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	dN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if nD != 1 {
		goto hu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	ie = base.B2i32(nC != 1) | base.F64_ne(dM, dN)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(ie)
	if ie != 0 {
		goto U
	}
	g = f
	goto c
he:
	if gs == 0 {
		g = f
		goto c
	}
	NR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = NR
	NS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = NS
	xz = Fn3682(m, b+5376)
	a = m.M
	if xz == 0 {
		g = f
		goto c
	}
	goto c1
hv:
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = O5
	O6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = O7
	O8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = O8
	il = Fn3806(m, b+4800, b+4784)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	if il != 0 {
		goto hw
	}
	sf = float64(1)
hx:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = sf
	if il != 0 {
		goto hy
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bH
	*(*int64)(unsafe.Add(a, uint32(bF)+1464)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	anN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	yb = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anN))+1472)) = uint8(yb)
hy:
	O9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = O9
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Pa
	g = f
	goto c
hz:
	nA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = nA
	OL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = OL
	OM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = OM
	nB = 4680765035465670656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = nA
	x6 = Fn3789(m, b+4832, b+4816)
	a = m.M
	if x6 != 0 {
		goto hv
	}
	goto e
c4:
	nw = 4684965994517495808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = nw
	nx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = nx
	OH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = OH
	OI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = OI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = nx
	Fn1711(m, b+13136, b+5264, b+5248)
	a = m.M
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = nz
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = ny
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = H
	Fn1510(m, b+12448, b+5232, b+5216, b+5200, b+5184)
	a = m.M
	x4 = m.ExcPending
	if x4 != 0 {
		goto a
	}
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = OK
	Fn3694(m, b+5168)
	a = m.M
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	OF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = OF
	OG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = OG
	goto c4
hA:
	nu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = nu
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = Ox
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = Oy
	nv = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = nu
	x1 = Fn3789(m, b+4896, b+4880)
	a = m.M
	if x1 == 0 {
		goto e
	}
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = Oz
	OA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = OB
	OC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = OC
	id = Fn3806(m, b+4864, b+4848)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	if id != 0 {
		goto hB
	}
	sc = float64(1)
hC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = sc
	if id != 0 {
		goto hD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bH
	*(*int64)(unsafe.Add(a, uint32(bF)+1464)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	anM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	x2 = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anM))+1472)) = uint8(x2)
hD:
	OD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = OD
	OE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = OE
	g = f
	goto c
c5:
	if b1 == 0 {
		g = f
		goto c
	}
	if b1 != 7 {
		goto hE
	}
	if base.I32_trunc_sat_f64_u(r7) == 0 {
		g = f
		goto c
	}
hE:
	en = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if en < 6 {
		goto bk
	}
	anL = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(en == 7)&base.B2i32(base.I32_trunc_sat_f64_u(anL) == 0) != 0 {
		goto bk
	}
	if en|128 == 195 {
		goto bk
	}
	ns = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = ns
	nt = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = nt
	Ot = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Ou = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = Ou
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = Ot
	Fn1766(m, b+13136, b+5296, b+5280)
	a = m.M
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ov
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Ow
	goto c4
ht:
	if aj != 195 {
		goto hF
	}
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	ic = xX
hG:
	if ic != 100 {
		goto e
	}
	nq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = nq
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = Or
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = Os
	nr = 4682959660674711552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = nq
	xZ = Fn3789(m, b+5360, b+5344)
	a = m.M
	if xZ == 0 {
		goto e
	}
	goto c5
hq:
	if aj != 195 {
		goto hH
	}
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	ib = xU
hI:
	if ib != 99 {
		goto e
	}
	no = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = no
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = Op
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = Oq
	np = 4681041012884242432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = np
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = np
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = no
	xW = Fn3789(m, b+5328, b+5312)
	a = m.M
	if xW != 0 {
		goto c5
	}
	goto e
hr:
	if aj != 195 {
		goto hJ
	}
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	h9 = xQ
hK:
	if h9 != 100 {
		goto e
	}
	nm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = nm
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = Oi
	nn = 4681693023279513600
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = nm
	xS = Fn3789(m, b+5152, b+5136)
	a = m.M
	if xS == 0 {
		goto e
	}
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = Ol
	Om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = Om
	ia = Fn3806(m, b+5120, b+5104)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	if ia != 0 {
		goto hL
	}
	sb = float64(1)
hM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = sb
	if ia != 0 {
		goto hN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bH
	*(*int64)(unsafe.Add(a, uint32(bF)+1464)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	anK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	xT = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anK))+1472)) = uint8(xT)
hN:
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = On
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Oo
	g = f
	goto c
ho:
	if aj != 195 {
		goto hO
	}
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	h7 = xM
hP:
	if h7 != 118 {
		goto e
	}
	nk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = nk
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = N9
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = Oa
	nl = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = nk
	xO = Fn3789(m, b+5088, b+5072)
	a = m.M
	if xO == 0 {
		goto e
	}
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = Ob
	Oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = Oc
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = Od
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = Oe
	h8 = Fn3806(m, b+5056, b+5040)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	if h8 != 0 {
		goto hQ
	}
	sa = float64(1)
hR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = sa
	if h8 != 0 {
		goto hS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bH
	*(*int64)(unsafe.Add(a, uint32(bF)+1464)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	anJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	xP = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anJ))+1472)) = uint8(xP)
hS:
	Of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Of
	Og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Og
	g = f
	goto c
hs:
	if aj != 195 {
		goto hT
	}
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	h5 = xI
hU:
	if h5 != 100 {
		goto e
	}
	ni = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = ni
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = N1
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = N2
	nj = 4682962959209594880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = ni
	xK = Fn3789(m, b+5024, b+5008)
	a = m.M
	if xK == 0 {
		goto e
	}
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = N4
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = N6
	h6 = Fn3806(m, b+4992, b+4976)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	if h6 != 0 {
		goto hV
	}
	r9 = float64(1)
hW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = r9
	if h6 != 0 {
		goto hX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bH
	*(*int64)(unsafe.Add(a, uint32(bF)+1464)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	anI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	xL = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anI))+1472)) = uint8(xL)
hX:
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N7
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = N8
	g = f
	goto c
hp:
	if aj != 195 {
		goto hY
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	h3 = xE
hZ:
	if h3 != 99 {
		goto e
	}
	ng = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = ng
	NT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = NT
	NU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = NU
	nh = 4682945367023550464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = ng
	xG = Fn3789(m, b+4960, b+4944)
	a = m.M
	if xG == 0 {
		goto e
	}
	NV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = NV
	NW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = NY
	h4 = Fn3806(m, b+4928, b+4912)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	if h4 != 0 {
		goto h0
	}
	r8 = float64(1)
h1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = r8
	if h4 != 0 {
		goto h2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bH
	*(*int64)(unsafe.Add(a, uint32(bF)+1464)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	anH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	xH = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anH))+1472)) = uint8(xH)
h2:
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = NZ
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = N0
	g = f
	goto c
hn:
	if aj != 195 {
		goto h3
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	h2 = xC
h4:
	switch h2&65535 + -110 {
	case 0:
		goto hA
	default:
		goto e
	case 6:
		goto hz
	}
h3:
	xD = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	h2 = xD
	goto h4
hY:
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	h3 = xF
	goto hZ
h0:
	r8 = float64(0)
	goto h1
hT:
	xJ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	h5 = xJ
	goto hU
hV:
	r9 = float64(0)
	goto hW
hO:
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	h7 = xN
	goto hP
hQ:
	sa = float64(0)
	goto hR
hJ:
	xR = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	h9 = xR
	goto hK
hL:
	sb = float64(0)
	goto hM
hH:
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	ib = xV
	goto hI
hF:
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	ic = xY
	goto hG
hB:
	sc = float64(0)
	goto hC
U:
	if f == 6 {
		goto h5
	}
	x8 = 0
	ij = Fn3676(m, x8, 6)
	a = m.M
	x9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ik = ij + x9
	*(*int32)(unsafe.Add(a, uint32(ik)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ik))) = w0 + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(ij)
h5:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = aC
	OR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = OS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = aC
	OT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = OU
	OV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = OY
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = OZ
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = O4
	Fn1311(m, b+13136, b+4736, l1, b+4720, b+4704, b+4688, b+4672, b+4656, b+4640, b+4624, b+4608)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	g = 6
	goto c
hu:
	ig = base.I32_wrap_i64(nC)
	ih = base.I32_wrap_i64(nD)
	if ih&-129 != 67 {
		goto h6
	}
	if ig&-129 == 67 {
		goto h7
	}
h6:
	if ih == ig {
		goto h8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4607182418800017408
	goto U
h7:
	ON = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = ON
	OO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = OP
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = OQ
	ii = Fn3789(m, b+4768, b+4752)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	if ii != 0 {
		goto h9
	}
	se = float64(1)
ia:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = se
	if ii != 0 {
		g = f
		goto c
	}
	goto U
h8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 2
	x7 = base.B2i32(base.I32_trunc_sat_f64_u(dM) != base.I32_trunc_sat_f64_u(dN))
	if base.I32_trunc_sat_f64_u(dM) != base.I32_trunc_sat_f64_u(dN) {
		goto ib
	}
	sd = float64(0)
ic:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = sd
	if base.I32_trunc_sat_f64_u(dM) != base.I32_trunc_sat_f64_u(dN) {
		goto U
	}
	g = f
	goto c
ib:
	sd = float64(1)
	goto ic
h9:
	se = float64(0)
	goto ia
hw:
	sf = float64(0)
	goto hx
f3:
	Pi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = Pi
	Pj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = Pj
	Fn3808(m, b+13136, b+4512, 3152, 1273760)
	a = m.M
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gu
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Pk
	if base.B2i32(gu == 0) == 0 {
		goto id
	}
	dO = float64(0)
	goto a3
f4:
	anO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	dO = base.F64_convert_i32_u(base.B2i32(gt != 7) | base.B2i32(base.I32_trunc_sat_f64_u(anO) != 0))
	goto a3
id:
	anP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	dO = base.F64_convert_i32_u(base.B2i32(gu != 7) | base.B2i32(base.I32_trunc_sat_f64_u(anP) != 0))
	goto a3
f6:
	Pt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = Pu
	Fn3808(m, b+13136, b+4416, 3152, 1274048)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gw
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Pv
	if base.B2i32(gw == 0) == 0 {
		goto ie
	}
	dP = float64(0)
	goto a4
f7:
	anQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	dP = base.F64_convert_i32_u(base.B2i32(gv != 7) | base.B2i32(base.I32_trunc_sat_f64_u(anQ) != 0))
	goto a4
ie:
	anR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	dP = base.F64_convert_i32_u(base.B2i32(gw != 7) | base.B2i32(base.I32_trunc_sat_f64_u(anR) != 0))
	goto a4
a5:
	nO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(nO+-1) {
		goto ig
	}
	si = *(*float64)(unsafe.Add(a, uint32(l5)))
	sj = float64(0)
	eo = base.F64_gt(si, sj) | base.F64_lt(si, sj) ^ 1
c6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(eo)
	goto cO
f8:
	if gx == 0 {
		goto a5
	}
	Py = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = Py
	Pz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = Pz
	yo = Fn3682(m, b+4400)
	a = m.M
	if yo != 0 {
		goto cO
	}
	goto a5
ig:
	if base.B2i32(nO == 0) != 0 {
		eo = 1
		goto c6
	}
	PA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = PA
	PB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = PB
	yp = Fn3682(m, b+4384)
	a = m.M
	eo = base.B2i32(yp == 0)
	goto c6
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(l1)
	in = c + l1
	PF = int64(*(*uint8)(unsafe.Add(a, uint32(in)+uint32(_consts[509]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = PF
	anS = *(*float64)(unsafe.Add(a, uint32(in)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = anS
	goto cP
f9:
	if gy == 0 {
		goto a6
	}
	PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = PD
	PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = PE
	yq = Fn3682(m, b+4368)
	a = m.M
	if yq != 0 {
		goto cP
	}
	goto a6
a7:
	PJ = *(*int64)(unsafe.Add(a, _consts[512]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = PJ
	PK = *(*int64)(unsafe.Add(a, _consts[514]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = PK
	Fn3808(m, b+13136, b+4336, 84800, 1274120)
	a = m.M
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = gA
	Fn3808(m, b+13136, b+4320, 84816, 1274192)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gD
	nP = 4685094637377945600
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = nP
	nQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = gC
	PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = PM
	Fn2465(m, b+13136, b+4304, b+4288, b+4272)
	a = m.M
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(c+l1)+uint32(_consts[73]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 37
	anT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	yv = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anT))+uint32(_consts[509]))) = uint8(yv)
	goto cQ
ga:
	if gz == 0 {
		goto a7
	}
	PH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = PI
	yr = Fn3682(m, b+4352)
	a = m.M
	if yr != 0 {
		goto cQ
	}
	goto a7
gb:
	if base.B2i32(nR == 0) != 0 {
		ep = 1
		goto cR
	}
	PN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = PO
	yw = Fn3682(m, b+4256)
	a = m.M
	ep = base.B2i32(yw == 0)
	goto cR
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(l1)
	io = c + l1
	PU = int64(*(*uint8)(unsafe.Add(a, uint32(io)+uint32(_consts[530]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = PU
	anU = *(*float64)(unsafe.Add(a, uint32(io)+uint32(_consts[531])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = anU
	goto cS
gd:
	if gE == 0 {
		goto a8
	}
	PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = PS
	PT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = PT
	yx = Fn3682(m, b+4240)
	a = m.M
	if yx != 0 {
		goto cS
	}
	goto a8
a9:
	PY = *(*int64)(unsafe.Add(a, _consts[512]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = PY
	PZ = *(*int64)(unsafe.Add(a, _consts[514]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = PZ
	Fn3808(m, b+13136, b+4208, 84800, 1274264)
	a = m.M
	yz = m.ExcPending
	if yz != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = gG
	Fn3808(m, b+13136, b+4192, 84816, 1274336)
	a = m.M
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gJ
	nS = 4685105907372130304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = nS
	nT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = nT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = nT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = gI
	P0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = P1
	Fn2465(m, b+13136, b+4176, b+4160, b+4144)
	a = m.M
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(c+l1)+uint32(_consts[531]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 37
	anV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	yC = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(anV))+uint32(_consts[530]))) = uint8(yC)
	goto cT
ge:
	if gF == 0 {
		goto a9
	}
	PW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = PX
	yy = Fn3682(m, b+4224)
	a = m.M
	if yy != 0 {
		goto cT
	}
	goto a9
fz:
	yQ = int32(*(*uint16)(unsafe.Add(a, uint32(iq))))
	yR = 0
	yS = *(*int32)(unsafe.Add(a, _consts[0]))
	yT = *(*int32)(unsafe.Add(a, _consts[68]))
	yU = *(*int32)(unsafe.Add(a, uint32(yS+yT+cH*24)+8))
	is = 0
	eq = yU + 8
	er = bK
	cJ = cH
	es = yQ
	goto fA
ih:
	Fn3696(m, 42, 84208)
	a = m.M
	AF = m.ExcPending
	if AF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fB:
	et = c + is
	it = c + er
	iu = 0
	yW = *(*int32)(unsafe.Add(a, _consts[72]))
	ak = iu
	cK = eq
	O = 0
	eu = iu
ii:
	if cJ != 65536 {
		goto ij
	}
	yX = *(*int32)(unsafe.Add(a, uint32(et)))
	if uint32(yX) <= uint32(ak) {
		goto bl
	}
	yY = *(*int32)(unsafe.Add(a, uint32(et)+8))
	if uint32(yY) <= uint32(ak) {
		goto bl
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(et)+4))
	bb = *(*int64)(unsafe.Add(a, uint32(c+(eu+yZ))))
	if bb == 0 {
		goto bl
	}
	if 18444492273895866367 < uint64(bb) {
		goto ik
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bb
bm:
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Qx
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Qy
il:
	y2 = int32(*(*uint16)(unsafe.Add(a, uint32(it)+6)))
	if cJ == y2 {
		goto V
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if y3 != 7 {
		goto im
	}
	y4 = *(*int32)(unsafe.Add(a, _consts[71]))
	if y4 == yV {
		goto V
	}
im:
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = Qz
	QA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = QA
	QB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = QB
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = QC
	Fn1878(m, b+11808, b+9408, b+9392)
	a = m.M
	y5 = m.ExcPending
	if y5 != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	if 1 < uint64(n5+-1) {
		goto in
	}
	sv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	sw = float64(0)
	if base.F64_gt(sv, sw)|base.F64_lt(sv, sw) == 1 {
		goto V
	}
	P = O
n:
	iD = cK + 12
	iE = ak + 1
	if es != iE {
		ak = iE
		cK = iD
		O = P
		eu = eu + 8
		goto ii
	}
	iF = iD
	og = P
	goto fC
bl:
	n4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = n4
	goto bm
ij:
	ev = c + cK
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(ev+8))))
	if y0&4 == 0 {
		P = O
		goto n
	}
	n3 = int64(*(*uint8)(unsafe.Add(a, uint32(ev+9))))
	if n3 == 5 {
		P = O
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = n3
	y1 = *(*int32)(unsafe.Add(a, uint32(ev+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(y1)
	goto il
ik:
	if bb&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bb)), float64(2.251799813685248e+15))
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bb)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bb))
	goto bm
V:
	QF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = QG
	ew = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ew == 72 {
		goto io
	}
	if ew != 7 {
		goto ip
	}
	anY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if er != base.I32_trunc_sat_f64_u(anY) {
		goto s
	}
	y7 = int32(*(*uint16)(unsafe.Add(a, uint32(it)+6)))
	if cJ != y7 {
		goto s
	}
	ex = c + cK
	y8 = *(*int32)(unsafe.Add(a, uint32(ex+4)))
	anZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if y8 != base.I32_trunc_sat_f64_u(anZ) {
		goto s
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	za = int32(*(*uint8)(unsafe.Add(a, uint32(ex+9))))
	if y9 != za {
		goto s
	}
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(ex+8))))
	if zb&1 != 0 {
		goto s
	}
	QH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = QI
	zc = m.G0
	t = zc - 48
	m.G0 = t
	iv = *(*int32)(unsafe.Add(a, _consts[0]))
	an0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	iw = iv + base.I32_trunc_sat_f64_u(an0)
	zd = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	ey = iv + zd
	ze = int32(*(*uint16)(unsafe.Add(a, uint32(iw)+6)))
	if ze != 0 {
		goto iq
	}
	ix = ey + ak*20
	sx = *(*float64)(unsafe.Add(a, uint32(ix)+8))
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(ix)+17)))
	if b2 != 58 {
		goto ir
	}
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = b2
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = sx
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = b2
	n6 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = n6
	*(*int64)(unsafe.Add(a, uint32(t))) = n6
	Fn3786(m, t+32, t)
	a = m.M
	QJ = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = QK
c7:
	m.G0 = t + 48
	QM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = QN
is:
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Rh
	Ri = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Ri
	Rj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Rj
	Rk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = Rk
	Rl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = Rl
	Fn3808(m, b+13136, b+9232, 84000, 1683152)
	a = m.M
	zm = m.ExcPending
	if zm != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = gK
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = Rn
	Ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = Ro
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = Rp
	Fn2465(m, b+13136, b+9216, b+9200, b+9184)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dw
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dw
	if 1 < uint64(dw+-1) {
		goto it
	}
	sy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	sz = float64(0)
	if base.F64_gt(sy, sz)|base.F64_lt(sy, sz) == 1 {
		goto c8
	}
bn:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gM
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Rs
	if 1 < uint64(gM+-1) {
		goto iu
	}
	sB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	sC = float64(0)
	if base.F64_gt(sB, sC)|base.F64_lt(sB, sC) == 1 {
		goto c9
	}
bo:
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if 1 < uint64(oc+-1) {
		goto iv
	}
	sF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	sG = float64(0)
	if base.F64_gt(sF, sG)|base.F64_lt(sF, sG) == 1 {
		goto da
	}
	P = O
	goto n
in:
	if n5 == 0 {
		P = O
		goto n
	}
	QD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = QD
	QE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = QE
	y6 = Fn3682(m, b+9376)
	a = m.M
	if y6 == 0 {
		P = O
		goto n
	}
	goto V
W:
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Re
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Rf
	goto is
X:
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = n8
	Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Q8
	if base.I32_wrap_i64(n8) != 0 {
		goto iw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = base.F64_convert_i32_u(iA)
	n9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = n9
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = Q9
	Fn2158(m, b+13136, b+9328, aM)
	a = m.M
	zl = m.ExcPending
	if zl != 0 {
		goto a
	}
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Ra
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Rb
iw:
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Rd
	goto W
bp:
	n7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = n7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = n7
	goto X
s:
	Q2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = Q2
	Q3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = Q3
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = Q5
	Fn2472(m, b+13136, b+9296, b+9280)
	a = m.M
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Q6
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q7
	goto W
ip:
	if ew&-129 != 67 {
		goto s
	}
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if QV != 1 {
		goto s
	}
	QW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = QW
	QX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = QY
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = QZ
	Fn1680(m, b+13136, b+9264, b+9248)
	a = m.M
	zj = m.ExcPending
	if zj != 0 {
		goto a
	}
	Q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Q0
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q1
	goto W
io:
	QO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if QO != 1 {
		goto s
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if base.F64_gt(ci, float64(-1)) == 0 {
		goto db
	}
	if base.F64_lt(ci, float64(4.294967296e+09)) == 0 {
		goto db
	}
	aM = base.I32_trunc_sat_f64_u(ci)
ix:
	if 2147483646 < uint32(aM) {
		goto dc
	}
	if base.F64_ne(ci, base.F64_convert_i32_u(aM)) != 0 {
		goto dc
	}
	an2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	iA = base.I32_trunc_sat_f64_u(an2)
	ez = c + iA
	zf = *(*int32)(unsafe.Add(a, uint32(ez)))
	if uint32(zf) <= uint32(aM) {
		goto bp
	}
	zg = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	if uint32(zg) <= uint32(aM) {
		goto bp
	}
	zh = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	bc = *(*int64)(unsafe.Add(a, uint32(c+zh+aM<<3)))
	if bc == 0 {
		goto bp
	}
	if 18444492273895866367 < uint64(bc) {
		goto iy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bc
	goto X
iq:
	iy = ak << 3
	QL = int64(*(*uint8)(unsafe.Add(a, uint32(ey+ak+iy&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = QL
	an1 = *(*float64)(unsafe.Add(a, uint32(ey+iy+ak&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = an1
	goto c7
ir:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = sx
	goto c7
db:
	if base.F64_gt(ci, float64(0)) != 0 {
		goto iz
	}
	iz = 0
iA:
	aM = iz
	goto ix
iz:
	iz = -1
	goto iA
dc:
	QP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = QP
	QQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = QQ
	QR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = QS
	Fn2472(m, b+13136, b+9360, b+9344)
	a = m.M
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	QT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = QU
	goto W
iy:
	if bc&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bc)), float64(2.251799813685248e+15))
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bc)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bc))
	goto X
c8:
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if base.B2i32(ob == 0) == 0 {
		goto iB
	}
	sA = float64(0)
iC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = sA
	goto bn
it:
	if dw == 0 {
		goto bn
	}
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = Rr
	zo = Fn3682(m, b+9168)
	a = m.M
	if zo == 0 {
		goto bn
	}
	goto c8
iB:
	an3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	sA = base.F64_convert_i32_u(base.B2i32(ob != 7) | base.B2i32(base.I32_trunc_sat_f64_u(an3) != 0))
	goto iC
c9:
	Rv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Rv
	Rw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = Rx
	Ry = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = Ry
	Fn3808(m, b+13136, b+9136, 84000, 1683224)
	a = m.M
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = gN
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = RA
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = RC
	Fn2465(m, b+13136, b+9120, b+9104, b+9088)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gP
	RD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = RD
	if 1 < uint64(gP+-1) {
		goto iD
	}
	sD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	sE = float64(0)
	eA = base.F64_gt(sD, sE) | base.F64_lt(sD, sE) ^ 1
dd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(eA)
	goto bo
iu:
	if gM == 0 {
		goto bo
	}
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = Ru
	zp = Fn3682(m, b+9152)
	a = m.M
	if zp == 0 {
		goto bo
	}
	goto c9
iD:
	if base.B2i32(gP == 0) != 0 {
		eA = 1
		goto dd
	}
	RE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = RF
	zs = Fn3682(m, b+9072)
	a = m.M
	eA = base.B2i32(zs == 0)
	goto dd
da:
	RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = RI
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = RJ
	zu = Fn3788(m, b+9040, 120760, 8)
	a = m.M
	if zu == 0 {
		goto iE
	}
	zv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if zv == 0 {
		goto ih
	}
	od = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = od
	oe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = oe
	RK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	RL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = od
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = RL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = RK
	Fn1560(m, b+13136, b+9024, 120760, b+9008, 1274408, 1)
	a = m.M
	zw = m.ExcPending
	if zw != 0 {
		goto a
	}
	RM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = RN
	P = O
	goto n
iv:
	if oc == 0 {
		P = O
		goto n
	}
	RG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = RG
	RH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = RH
	zt = Fn3682(m, b+9056)
	a = m.M
	if zt == 0 {
		P = O
		goto n
	}
	goto da
iE:
	if O == 6 {
		goto iF
	}
	zx = 0
	iB = Fn3676(m, zx, 6)
	a = m.M
	zy = *(*int32)(unsafe.Add(a, _consts[0]))
	iC = iB + zy
	*(*int32)(unsafe.Add(a, uint32(iC)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(iC))) = yW + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(iB)
iF:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = T
	of = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = of
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = T
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = RP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = T
	RQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = RR
	RS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = RS
	RT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = RU
	RV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = RV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = of
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = T
	RW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = RZ
	Fn1311(m, b+13136, b+8992, l1, b+8976, b+8960, b+8944, b+8928, b+8912, b+8896, b+8880, b+8864)
	a = m.M
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	P = 6
	goto n
fD:
	zI = int32(*(*uint16)(unsafe.Add(a, uint32(iG))))
	zJ = 0
	zK = *(*int32)(unsafe.Add(a, _consts[0]))
	zL = *(*int32)(unsafe.Add(a, _consts[68]))
	zM = *(*int32)(unsafe.Add(a, uint32(zK+zL+cL*24)+8))
	iH = zM + 8
	eB = bL
	eC = zI
	cN = cL
	goto fE
iG:
	Fn3696(m, 42, 84208)
	a = m.M
	AE = m.ExcPending
	if AE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	oj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = oj
	goto aY
fG:
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(al+-1))))
	if zT&4 == 0 {
		U = Q
		goto m
	}
	oi = int64(*(*uint8)(unsafe.Add(a, uint32(al))))
	if oi == 5 {
		U = Q
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oi
	zU = *(*int32)(unsafe.Add(a, uint32(al+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(zU)
	goto fI
fH:
	if bd&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bd)), float64(2.251799813685248e+15))
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bd)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bd))
	goto aY
N:
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Sf
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Sg
	eF = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eF == 72 {
		goto iH
	}
	if eF != 7 {
		goto iI
	}
	an7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if eB != base.I32_trunc_sat_f64_u(an7) {
		goto t
	}
	z0 = int32(*(*uint16)(unsafe.Add(a, uint32(iJ)+6)))
	if cN != z0 {
		goto t
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(al+-5)))
	an8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if z1 != base.I32_trunc_sat_f64_u(an8) {
		goto t
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if z2 != z3 {
		goto t
	}
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(al+-1))))
	if z4&1 != 0 {
		goto t
	}
	Sh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = Si
	z5 = m.G0
	u = z5 - 48
	m.G0 = u
	iK = *(*int32)(unsafe.Add(a, _consts[0]))
	an9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	iL = iK + base.I32_trunc_sat_f64_u(an9)
	z6 = *(*int32)(unsafe.Add(a, uint32(iL)+12))
	eG = iK + z6
	z7 = int32(*(*uint16)(unsafe.Add(a, uint32(iL)+6)))
	if z7 != 0 {
		goto iJ
	}
	iM = eG + am*20
	sJ = *(*float64)(unsafe.Add(a, uint32(iM)+8))
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(iM)+17)))
	if b3 != 58 {
		goto iK
	}
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = b3
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = sJ
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = b3
	ol = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = ol
	*(*int64)(unsafe.Add(a, uint32(u))) = ol
	Fn3786(m, u+32, u)
	a = m.M
	Sj = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Sk
de:
	m.G0 = u + 48
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Sn
iL:
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = SQ
	SR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = SR
	iQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if iQ != 72 {
		goto iM
	}
	SS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if SS != 1 {
		goto bq
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.F64_gt(ck, float64(-1)) == 0 {
		goto df
	}
	if base.F64_lt(ck, float64(4.294967296e+09)) == 0 {
		goto df
	}
	aO = base.I32_trunc_sat_f64_u(ck)
iN:
	if 2147483646 < uint32(aO) {
		goto dg
	}
	if base.F64_ne(ck, base.F64_convert_i32_u(aO)) != 0 {
		goto dg
	}
	aoc = *(*float64)(unsafe.Add(a, uint32(l4)))
	iS = base.I32_trunc_sat_f64_u(aoc)
	eI = c + iS
	Af = *(*int32)(unsafe.Add(a, uint32(eI)))
	if uint32(Af) <= uint32(aO) {
		goto br
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	if uint32(Ag) <= uint32(aO) {
		goto br
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	bf = *(*int64)(unsafe.Add(a, uint32(c+Ah+aO<<3)))
	if bf == 0 {
		goto br
	}
	if 18444492273895866367 < uint64(bf) {
		goto iO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bf
bs:
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = oq
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Tc
	if base.I32_wrap_i64(oq) != 0 {
		goto iP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = base.F64_convert_i32_u(iS)
	or = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = or
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = or
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = Td
	Fn2158(m, b+13136, b+8544, aO)
	a = m.M
	Al = m.ExcPending
	if Al != 0 {
		goto a
	}
	Te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Tf
iP:
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Th
bt:
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Tj
	Tk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Tl
	Tm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = Tm
	Tn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = Tn
	Fn3808(m, b+13136, b+8528, 84000, 1683296)
	a = m.M
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = gQ
	To = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = To
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = Tr
	Fn2465(m, b+13136, b+8512, b+8496, b+8480)
	a = m.M
	An = m.ExcPending
	if An != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dx
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dx
	if 1 < uint64(dx+-1) {
		goto iQ
	}
	sK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	sL = float64(0)
	if base.F64_gt(sK, sL)|base.F64_lt(sK, sL) == 1 {
		goto dh
	}
bu:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gS
	Ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Ty
	if 1 < uint64(gS+-1) {
		goto iR
	}
	sO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	sP = float64(0)
	if base.F64_gt(sO, sP)|base.F64_lt(sO, sP) == 1 {
		goto di
	}
bv:
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if 1 < uint64(ox+-1) {
		goto iS
	}
	sS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	sT = float64(0)
	if base.F64_gt(sS, sT)|base.F64_lt(sS, sT) == 1 {
		goto dj
	}
	U = Q
	goto m
fK:
	if ok == 0 {
		U = Q
		goto m
	}
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = Sd
	Se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = Se
	zZ = Fn3682(m, b+8784)
	a = m.M
	if zZ == 0 {
		U = Q
		goto m
	}
	goto N
Y:
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = SP
	goto iL
Z:
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = on
	SI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = SI
	if base.I32_wrap_i64(on) != 0 {
		goto iT
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = base.F64_convert_i32_u(iP)
	oo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = oo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = oo
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = SJ
	Fn2158(m, b+13136, b+8736, aN)
	a = m.M
	Ae = m.ExcPending
	if Ae != 0 {
		goto a
	}
	SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = SK
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = SL
iT:
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = SN
	goto Y
bw:
	om = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = om
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = om
	goto Z
t:
	SC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = SC
	SD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = SE
	SF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = SF
	Fn2472(m, b+13136, b+8704, b+8688)
	a = m.M
	Ad = m.ExcPending
	if Ad != 0 {
		goto a
	}
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = SH
	goto Y
iI:
	if eF&-129 != 67 {
		goto t
	}
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if Sv != 1 {
		goto t
	}
	Sw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = Sw
	Sx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = Sy
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = Sz
	Fn1680(m, b+13136, b+8672, b+8656)
	a = m.M
	Ac = m.ExcPending
	if Ac != 0 {
		goto a
	}
	SA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = SA
	SB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = SB
	goto Y
iH:
	So = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if So != 1 {
		goto t
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.F64_gt(cj, float64(-1)) == 0 {
		goto dk
	}
	if base.F64_lt(cj, float64(4.294967296e+09)) == 0 {
		goto dk
	}
	aN = base.I32_trunc_sat_f64_u(cj)
iU:
	if 2147483646 < uint32(aN) {
		goto dl
	}
	if base.F64_ne(cj, base.F64_convert_i32_u(aN)) != 0 {
		goto dl
	}
	aob = *(*float64)(unsafe.Add(a, uint32(l5)))
	iP = base.I32_trunc_sat_f64_u(aob)
	eH = c + iP
	z8 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if uint32(z8) <= uint32(aN) {
		goto bw
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if uint32(z9) <= uint32(aN) {
		goto bw
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	be = *(*int64)(unsafe.Add(a, uint32(c+Aa+aN<<3)))
	if be == 0 {
		goto bw
	}
	if 18444492273895866367 < uint64(be) {
		goto iV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = be
	goto Z
iJ:
	iN = am << 3
	Sl = int64(*(*uint8)(unsafe.Add(a, uint32(eG+am+iN&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Sl
	aoa = *(*float64)(unsafe.Add(a, uint32(eG+iN+am&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aoa
	goto de
iK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = sJ
	goto de
dk:
	if base.F64_gt(cj, float64(0)) != 0 {
		goto iW
	}
	iO = 0
iX:
	aN = iO
	goto iU
iW:
	iO = -1
	goto iX
dl:
	Sp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = Sp
	Sq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = Ss
	Fn2472(m, b+13136, b+8768, b+8752)
	a = m.M
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	St = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = St
	Su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Su
	goto Y
iV:
	if be&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(be)), float64(2.251799813685248e+15))
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(be)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(be))
	goto Z
br:
	op = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = op
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = op
	goto bs
bq:
	S6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = S7
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = S9
	Fn2472(m, b+13136, b+8608, b+8592)
	a = m.M
	Ak = m.ExcPending
	if Ak != 0 {
		goto a
	}
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Tb
	goto bt
iM:
	if iQ&-129 != 67 {
		goto bq
	}
	SZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if SZ != 1 {
		goto bq
	}
	S0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = S1
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = S2
	S3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = S3
	Fn1680(m, b+13136, b+8640, b+8624)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto a
	}
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S5
	goto bt
df:
	if base.F64_gt(ck, float64(0)) != 0 {
		goto iY
	}
	iR = 0
iZ:
	aO = iR
	goto iN
iY:
	iR = -1
	goto iZ
dg:
	ST = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = ST
	SU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = SV
	SW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = SW
	Fn2472(m, b+13136, b+8576, b+8560)
	a = m.M
	Ai = m.ExcPending
	if Ai != 0 {
		goto a
	}
	SX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = SX
	SY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = SY
	goto bt
iO:
	if bf&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bf)), float64(2.251799813685248e+15))
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bf)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bf))
	goto bs
dh:
	sM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	sN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if ou != 1 {
		goto i0
	}
	cO = base.B2i32(ot != 1) | base.F64_ne(sM, sN)
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(cO)
	goto bu
iQ:
	if dx == 0 {
		goto bu
	}
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = Tt
	Ao = Fn3682(m, b+8464)
	a = m.M
	if Ao == 0 {
		goto bu
	}
	goto dh
i0:
	iT = base.I32_wrap_i64(ot)
	iU = base.I32_wrap_i64(ou)
	if iU&-129 != 67 {
		goto i1
	}
	if iT&-129 == 67 {
		Tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = Tu
		Tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = Tv
		Tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = Tw
		Tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = Tx
		Ap = Fn3789(m, b+8448, b+8432)
		a = m.M
		cO = base.B2i32(Ap == 0)
		goto bx
	}
i1:
	if iU != iT {
		cO = 1
		goto bx
	}
	cO = base.B2i32(base.I32_trunc_sat_f64_u(sM) != base.I32_trunc_sat_f64_u(sN))
	goto bx
di:
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if base.B2i32(ov == 0) == 0 {
		goto i2
	}
	dQ = float64(0)
i3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dQ
	sQ = float64(0)
	if base.F64_gt(dQ, sQ)|base.F64_lt(dQ, sQ) != 0 {
		goto i4
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.B2i32(ow == 0) == 0 {
		goto i5
	}
	sR = float64(0)
i6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = sR
i4:
	TB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = TC
	goto bv
iR:
	if gS == 0 {
		goto bv
	}
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = Tz
	TA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = TA
	Aq = Fn3682(m, b+8416)
	a = m.M
	if Aq == 0 {
		goto bv
	}
	goto di
i2:
	aod = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	dQ = base.F64_convert_i32_u(base.B2i32(ov != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aod) != 0))
	goto i3
i5:
	aoe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	sR = base.F64_convert_i32_u(base.B2i32(ow != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aoe) != 0))
	goto i6
dj:
	TF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = TG
	As = Fn3788(m, b+8384, 120760, 8)
	a = m.M
	if As == 0 {
		goto i7
	}
	sU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	sV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if oz != 1 {
		goto i8
	}
	if oy != 1 {
		goto J
	}
	if base.F64_ne(sU, sV) != 0 {
		goto J
	}
by:
	TL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = TL
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gT
	TM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = TN
	if 1 < uint64(gT+-1) {
		goto i9
	}
	sW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	sX = float64(0)
	if base.F64_gt(sW, sX)|base.F64_lt(sW, sX) == 1 {
		goto dm
	}
bz:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gU
	TV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = TV
	if 1 < uint64(gU+-1) {
		goto ja
	}
	sY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	sZ = float64(0)
	if base.F64_gt(sY, sZ)|base.F64_lt(sY, sZ) == 1 {
		goto dn
	}
bA:
	Az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if Az == 0 {
		goto iG
	}
	TY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = TY
	TZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = TZ
	T0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = T0
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = T1
	Fn1560(m, b+13136, b+8272, 120760, b+8256, 1274480, 1)
	a = m.M
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
	U = Q
	goto m
iS:
	if ox == 0 {
		U = Q
		goto m
	}
	TD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = TE
	Ar = Fn3682(m, b+8400)
	a = m.M
	if Ar == 0 {
		U = Q
		goto m
	}
	goto dj
i7:
	if Q == 6 {
		goto jb
	}
	AB = 0
	iZ = Fn3676(m, AB, 6)
	a = m.M
	AC = *(*int32)(unsafe.Add(a, _consts[0]))
	i0 = iZ + AC
	*(*int32)(unsafe.Add(a, uint32(i0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i0))) = zP + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(iZ)
jb:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = aD
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = T3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = aD
	T4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = T4
	T5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = T5
	T6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = T6
	T7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = T7
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = T8
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = T9
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = Ua
	Ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = Ub
	Uc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = Uc
	Ud = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = Uf
	Fn1311(m, b+13136, b+8240, l1, b+8224, b+8208, b+8192, b+8176, b+8160, b+8144, b+8128, b+8112)
	a = m.M
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	U = 6
	goto m
J:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(l1)
	Au = 2
	*(*uint8)(unsafe.Add(a, uint32(iI)+1472)) = uint8(Au)
	*(*int64)(unsafe.Add(a, uint32(iI)+1464)) = 4607182418800017408
	goto by
i8:
	iV = base.I32_wrap_i64(oy)
	iW = base.I32_wrap_i64(oz)
	if iW&-129 != 67 {
		goto jc
	}
	if iV&-129 == 67 {
		goto jd
	}
jc:
	if iW != iV {
		goto J
	}
	if base.I32_trunc_sat_f64_u(sU) != base.I32_trunc_sat_f64_u(sV) {
		goto J
	}
	goto by
jd:
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = TH
	TI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = TK
	At = Fn3789(m, b+8368, b+8352)
	a = m.M
	if At != 0 {
		goto by
	}
	goto J
dm:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if iX != 33 {
		goto je
	}
	TQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = TR
	Fn1897(m, b+11664, b+8320)
	a = m.M
	TS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = TT
	Aw = Fn3788(m, b+8304, 26696, 8)
	a = m.M
	iY = base.B2i32(Aw == 0)
jf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_convert_i32_u(iY)
	oA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oA
	TU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = TU
	goto bz
i9:
	if gT == 0 {
		goto bz
	}
	TO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = TP
	Av = Fn3682(m, b+8336)
	a = m.M
	if Av == 0 {
		goto bz
	}
	goto dm
je:
	iY = base.B2i32(iX != 6)
	goto jf
dn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 2
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if Ay != 5 {
		goto jg
	}
	s0 = float64(0)
jh:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = s0
	goto bA
ja:
	if gU == 0 {
		goto bA
	}
	TW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = TX
	Ax = Fn3682(m, b+8288)
	a = m.M
	if Ax == 0 {
		goto bA
	}
	goto dn
jg:
	s0 = float64(1)
	goto jh
fl:
	AP = int32(*(*uint16)(unsafe.Add(a, uint32(i3))))
	AQ = 0
	AR = *(*int32)(unsafe.Add(a, _consts[0]))
	AS = *(*int32)(unsafe.Add(a, _consts[68]))
	AT = *(*int32)(unsafe.Add(a, uint32(AR+AS+cP*24)+8))
	i5 = 0
	eJ = AT + 8
	eK = bM
	cR = cP
	eL = AP
	goto fm
fn:
	eM = c + i5
	i6 = c + eK
	i7 = 0
	AV = *(*int32)(unsafe.Add(a, _consts[72]))
	an = i7
	cS = eJ
	I = 0
	eN = i7
ji:
	if cR != 65536 {
		goto jj
	}
	AW = *(*int32)(unsafe.Add(a, uint32(eM)))
	if uint32(AW) <= uint32(an) {
		goto bB
	}
	AX = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	if uint32(AX) <= uint32(an) {
		goto bB
	}
	AY = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	bg = *(*int64)(unsafe.Add(a, uint32(c+(eN+AY))))
	if bg == 0 {
		goto bB
	}
	if 18444492273895866367 < uint64(bg) {
		goto jk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bg
bC:
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Uq
jl:
	A1 = int32(*(*uint16)(unsafe.Add(a, uint32(i6)+6)))
	if cR == A1 {
		goto aa
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if A2 != 7 {
		goto jm
	}
	A3 = *(*int32)(unsafe.Add(a, _consts[71]))
	if A3 == AU {
		goto aa
	}
jm:
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = Us
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = Uu
	Fn1878(m, b+12112, b+10960, b+10944)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730])))
	if 1 < uint64(oI+-1) {
		goto jn
	}
	s1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[731])))
	s2 = float64(0)
	if base.F64_gt(s1, s2)|base.F64_lt(s1, s2) == 1 {
		goto aa
	}
	J = I
l:
	jg = cS + 12
	jh = an + 1
	if eL != jh {
		an = jh
		cS = jg
		I = J
		eN = eN + 8
		goto ji
	}
	ji = jg
	oT = J
	goto fo
bB:
	oH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = oH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = oH
	goto bC
jj:
	eO = c + cS
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(eO+8))))
	if AZ&4 == 0 {
		J = I
		goto l
	}
	oG = int64(*(*uint8)(unsafe.Add(a, uint32(eO+9))))
	if oG == 5 {
		J = I
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oG
	A0 = *(*int32)(unsafe.Add(a, uint32(eO+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(A0)
	goto jl
jk:
	if bg&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bg)), float64(2.251799813685248e+15))
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bg)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bg))
	goto bC
aa:
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Uy
	eP = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if eP == 72 {
		goto jo
	}
	if eP != 7 {
		goto jp
	}
	aoh = *(*float64)(unsafe.Add(a, uint32(l4)))
	if eK != base.I32_trunc_sat_f64_u(aoh) {
		goto u
	}
	A6 = int32(*(*uint16)(unsafe.Add(a, uint32(i6)+6)))
	if cR != A6 {
		goto u
	}
	eQ = c + cS
	A7 = *(*int32)(unsafe.Add(a, uint32(eQ+4)))
	aoi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if A7 != base.I32_trunc_sat_f64_u(aoi) {
		goto u
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+9))))
	if A8 != A9 {
		goto u
	}
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+8))))
	if Ba&1 != 0 {
		goto u
	}
	Uz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = UA
	Bb = m.G0
	v = Bb - 48
	m.G0 = v
	i8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aoj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[732])))
	i9 = i8 + base.I32_trunc_sat_f64_u(aoj)
	Bc = *(*int32)(unsafe.Add(a, uint32(i9)+12))
	eR = i8 + Bc
	Bd = int32(*(*uint16)(unsafe.Add(a, uint32(i9)+6)))
	if Bd != 0 {
		goto jq
	}
	ja = eR + an*20
	s3 = *(*float64)(unsafe.Add(a, uint32(ja)+8))
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(ja)+17)))
	if b4 != 58 {
		goto jr
	}
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = b4
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = s3
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = b4
	oJ = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = oJ
	*(*int64)(unsafe.Add(a, uint32(v))) = oJ
	Fn3786(m, v+32, v)
	a = m.M
	UB = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = UC
do:
	m.G0 = v + 48
	UE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = UE
	UF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = UF
js:
	U8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Va
	Vb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = Vc
	Vd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = Vd
	Fn3808(m, b+13136, b+10784, 84000, 1682936)
	a = m.M
	Bl = m.ExcPending
	if Bl != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = gV
	Ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = Ve
	Vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = Vg
	Vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = Vh
	Fn2465(m, b+13136, b+10768, b+10752, b+10736)
	a = m.M
	Bm = m.ExcPending
	if Bm != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dy
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dy
	if 1 < uint64(dy+-1) {
		goto jt
	}
	s4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	s5 = float64(0)
	if base.F64_gt(s4, s5)|base.F64_lt(s4, s5) == 1 {
		goto dp
	}
bD:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gX
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Vk
	if 1 < uint64(gX+-1) {
		goto ju
	}
	s7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	s8 = float64(0)
	if base.F64_gt(s7, s8)|base.F64_lt(s7, s8) == 1 {
		goto dq
	}
bE:
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if 1 < uint64(oR+-1) {
		goto jv
	}
	tb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	tc = float64(0)
	if base.F64_gt(tb, tc)|base.F64_lt(tb, tc) == 1 {
		goto dr
	}
	J = I
	goto l
jn:
	if oI == 0 {
		J = I
		goto l
	}
	Uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = Uw
	A5 = Fn3682(m, b+10928)
	a = m.M
	if A5 == 0 {
		J = I
		goto l
	}
	goto aa
ab:
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = U6
	U7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = U7
	goto js
ac:
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = oL
	U0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = U0
	if base.I32_wrap_i64(oL) != 0 {
		goto jw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = base.F64_convert_i32_u(jd)
	oM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = oM
	U1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = U1
	Fn2158(m, b+13136, b+10880, aP)
	a = m.M
	Bk = m.ExcPending
	if Bk != 0 {
		goto a
	}
	U2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = U2
	U3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = U3
jw:
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = U4
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = U5
	goto ab
bF:
	oK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = oK
	goto ac
u:
	UU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = UU
	UV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = UX
	Fn2472(m, b+13136, b+10848, b+10832)
	a = m.M
	Bj = m.ExcPending
	if Bj != 0 {
		goto a
	}
	UY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = UY
	UZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = UZ
	goto ab
jp:
	if eP&-129 != 67 {
		goto u
	}
	UN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if UN != 1 {
		goto u
	}
	UO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = UQ
	UR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = UR
	Fn1680(m, b+13136, b+10816, b+10800)
	a = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	US = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = US
	UT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = UT
	goto ab
jo:
	UG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if UG != 1 {
		goto u
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.F64_gt(cl, float64(-1)) == 0 {
		goto ds
	}
	if base.F64_lt(cl, float64(4.294967296e+09)) == 0 {
		goto ds
	}
	aP = base.I32_trunc_sat_f64_u(cl)
jx:
	if 2147483646 < uint32(aP) {
		goto dt
	}
	if base.F64_ne(cl, base.F64_convert_i32_u(aP)) != 0 {
		goto dt
	}
	aol = *(*float64)(unsafe.Add(a, uint32(l4)))
	jd = base.I32_trunc_sat_f64_u(aol)
	eS = c + jd
	Be = *(*int32)(unsafe.Add(a, uint32(eS)))
	if uint32(Be) <= uint32(aP) {
		goto bF
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	if uint32(Bf) <= uint32(aP) {
		goto bF
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	bh = *(*int64)(unsafe.Add(a, uint32(c+Bg+aP<<3)))
	if bh == 0 {
		goto bF
	}
	if 18444492273895866367 < uint64(bh) {
		goto jy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bh
	goto ac
jq:
	jb = an << 3
	UD = int64(*(*uint8)(unsafe.Add(a, uint32(eR+an+jb&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = UD
	aok = *(*float64)(unsafe.Add(a, uint32(eR+jb+an&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aok
	goto do
jr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = s3
	goto do
ds:
	if base.F64_gt(cl, float64(0)) != 0 {
		goto jz
	}
	jc = 0
jA:
	aP = jc
	goto jx
jz:
	jc = -1
	goto jA
dt:
	UH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = UI
	UJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = UK
	Fn2472(m, b+13136, b+10912, b+10896)
	a = m.M
	Bh = m.ExcPending
	if Bh != 0 {
		goto a
	}
	UL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = UM
	goto ab
jy:
	if bh&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bh)), float64(2.251799813685248e+15))
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bh)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bh))
	goto ac
dp:
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.B2i32(oO == 0) == 0 {
		goto jB
	}
	s6 = float64(0)
jC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s6
	goto bD
jt:
	if dy == 0 {
		goto bD
	}
	Vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = Vj
	Bn = Fn3682(m, b+10720)
	a = m.M
	if Bn == 0 {
		goto bD
	}
	goto dp
jB:
	aom = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	s6 = base.F64_convert_i32_u(base.B2i32(oO != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aom) != 0))
	goto jC
dq:
	Vn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Vn
	Vo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Vo
	Vp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = Vp
	Vq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = Vq
	Fn3808(m, b+13248, b+10688, 84000, 1683008)
	a = m.M
	Bp = m.ExcPending
	if Bp != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = oP
	Vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = Vr
	Vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = Vt
	Vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = Vu
	Fn2465(m, b+13136, b+10672, b+10656, b+10640)
	a = m.M
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gY
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Vv
	if 1 < uint64(gY+-1) {
		goto jD
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	ta = float64(0)
	eT = base.F64_gt(s9, ta) | base.F64_lt(s9, ta) ^ 1
du:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(eT)
	goto bE
ju:
	if gX == 0 {
		goto bE
	}
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = Vl
	Vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = Vm
	Bo = Fn3682(m, b+10704)
	a = m.M
	if Bo == 0 {
		goto bE
	}
	goto dq
jD:
	if base.B2i32(gY == 0) != 0 {
		eT = 1
		goto du
	}
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = Vw
	Vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = Vx
	Br = Fn3682(m, b+10624)
	a = m.M
	eT = base.B2i32(Br == 0)
	goto du
dr:
	VA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = VB
	Bt = Fn3788(m, b+10592, 3152, 5)
	a = m.M
	if Bt != 0 {
		J = I
		goto l
	}
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = VC
	VD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = VD
	Bu = Fn3788(m, b+10576, 91744, 8)
	a = m.M
	if Bu != 0 {
		J = I
		goto l
	}
	if I == 6 {
		goto jE
	}
	Bv = 0
	je = Fn3676(m, Bv, 6)
	a = m.M
	Bw = *(*int32)(unsafe.Add(a, _consts[0]))
	jf = je + Bw
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(jf))) = AV + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(je)
jE:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = V
	oS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = V
	VE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = VE
	VF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = VF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = V
	VG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = VG
	VH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = VH
	VI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = VI
	VJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = VJ
	VK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = VL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = V
	VM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = VN
	VO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = VO
	VP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = VP
	Fn1311(m, b+13136, b+10560, l1, b+10544, b+10528, b+10512, b+10496, b+10480, b+10464, b+10448, b+10432)
	a = m.M
	Bx = m.ExcPending
	if Bx != 0 {
		goto a
	}
	J = 6
	goto l
jv:
	if oR == 0 {
		J = I
		goto l
	}
	Vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = Vy
	Vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = Vz
	Bs = Fn3682(m, b+10608)
	a = m.M
	if Bs == 0 {
		J = I
		goto l
	}
	goto dr
fp:
	BG = int32(*(*uint16)(unsafe.Add(a, uint32(jj))))
	BH = 0
	BI = *(*int32)(unsafe.Add(a, _consts[0]))
	BJ = *(*int32)(unsafe.Add(a, _consts[68]))
	BK = *(*int32)(unsafe.Add(a, uint32(BI+BJ+cT*24)+8))
	jk = BK + 8
	eU = bN
	eV = BG
	cV = cT
	goto fq
aT:
	oW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = oW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = oW
	goto aU
ft:
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(ao+-1))))
	if BR&4 == 0 {
		j = i
		goto d
	}
	oV = int64(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if oV == 5 {
		j = i
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oV
	BS = *(*int32)(unsafe.Add(a, uint32(ao+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(BS)
	goto fv
fu:
	if bi&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bi)), float64(2.251799813685248e+15))
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bi)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bi))
	goto aU
M:
	V5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V5
	V6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = V6
	eY = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eY == 72 {
		goto jF
	}
	if eY != 7 {
		goto jG
	}
	aoq = *(*float64)(unsafe.Add(a, uint32(l5)))
	if eU != base.I32_trunc_sat_f64_u(aoq) {
		goto v
	}
	BY = int32(*(*uint16)(unsafe.Add(a, uint32(jl)+6)))
	if cV != BY {
		goto v
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(ao+-5)))
	aor = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if BZ != base.I32_trunc_sat_f64_u(aor) {
		goto v
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if B0 != B1 {
		goto v
	}
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+-1))))
	if B2&1 != 0 {
		goto v
	}
	V7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = V7
	V8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = V8
	B3 = m.G0
	w = B3 - 48
	m.G0 = w
	jm = *(*int32)(unsafe.Add(a, _consts[0]))
	aos = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	jn = jm + base.I32_trunc_sat_f64_u(aos)
	B4 = *(*int32)(unsafe.Add(a, uint32(jn)+12))
	eZ = jm + B4
	B5 = int32(*(*uint16)(unsafe.Add(a, uint32(jn)+6)))
	if B5 != 0 {
		goto jH
	}
	jo = eZ + ap*20
	tg = *(*float64)(unsafe.Add(a, uint32(jo)+8))
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(jo)+17)))
	if b5 != 58 {
		goto jI
	}
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = b5
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = tg
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = b5
	oY = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = oY
	*(*int64)(unsafe.Add(a, uint32(w))) = oY
	Fn3786(m, w+32, w)
	a = m.M
	V9 = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = V9
	Wa = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Wa
dv:
	m.G0 = w + 48
	Wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Wc
	Wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Wd
jJ:
	WG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = WG
	WH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = WH
	js = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if js != 72 {
		goto jK
	}
	WI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if WI != 1 {
		goto bG
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_gt(cn, float64(-1)) == 0 {
		goto dw
	}
	if base.F64_lt(cn, float64(4.294967296e+09)) == 0 {
		goto dw
	}
	aR = base.I32_trunc_sat_f64_u(cn)
jL:
	if 2147483646 < uint32(aR) {
		goto dx
	}
	if base.F64_ne(cn, base.F64_convert_i32_u(aR)) != 0 {
		goto dx
	}
	aov = *(*float64)(unsafe.Add(a, uint32(l4)))
	ju = base.I32_trunc_sat_f64_u(aov)
	e1 = c + ju
	Cd = *(*int32)(unsafe.Add(a, uint32(e1)))
	if uint32(Cd) <= uint32(aR) {
		goto bH
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	if uint32(Ce) <= uint32(aR) {
		goto bH
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	bk = *(*int64)(unsafe.Add(a, uint32(c+Cf+aR<<3)))
	if bk == 0 {
		goto bH
	}
	if 18444492273895866367 < uint64(bk) {
		goto jM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bk
bI:
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o3
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = W2
	if base.I32_wrap_i64(o3) != 0 {
		goto jN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = base.F64_convert_i32_u(ju)
	o4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = o4
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = W3
	Fn2158(m, b+13136, b+10112, aR)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto a
	}
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = W4
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = W5
jN:
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = W6
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = W7
bJ:
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = W9
	Xa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Xa
	Xb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Xb
	Xc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = Xd
	Fn3808(m, b+13136, b+10096, 84000, 1683080)
	a = m.M
	Ck = m.ExcPending
	if Ck != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = gZ
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = Xf
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = Xg
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = Xh
	Fn2465(m, b+13136, b+10080, b+10064, b+10048)
	a = m.M
	Cl = m.ExcPending
	if Cl != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dz
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	if 1 < uint64(dz+-1) {
		goto jO
	}
	th = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	ti = float64(0)
	if base.F64_gt(th, ti)|base.F64_lt(th, ti) == 1 {
		goto dy
	}
bK:
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if 1 < uint64(o8+-1) {
		goto jP
	}
	tl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	tm = float64(0)
	if base.F64_gt(tl, tm)|base.F64_lt(tl, tm) == 1 {
		goto dz
	}
	j = i
	goto d
fx:
	if oX == 0 {
		j = i
		goto d
	}
	V3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = V3
	V4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = V4
	BX = Fn3682(m, b+10352)
	a = m.M
	if BX == 0 {
		j = i
		goto d
	}
	goto M
ad:
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = WF
	goto jJ
ae:
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o0
	Wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Wy
	if base.I32_wrap_i64(o0) != 0 {
		goto jQ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = base.F64_convert_i32_u(jr)
	o1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = o1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = o1
	Wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = Wz
	Fn2158(m, b+13136, b+10304, aQ)
	a = m.M
	Cc = m.ExcPending
	if Cc != 0 {
		goto a
	}
	WA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = WA
	WB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = WB
jQ:
	WC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = WD
	goto ad
bL:
	oZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = oZ
	goto ae
v:
	Ws = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = Ws
	Wt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = Wt
	Wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = Wu
	Wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = Wv
	Fn2472(m, b+13136, b+10272, b+10256)
	a = m.M
	Cb = m.ExcPending
	if Cb != 0 {
		goto a
	}
	Ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ww
	Wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Wx
	goto ad
jG:
	if eY&-129 != 67 {
		goto v
	}
	Wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if Wl != 1 {
		goto v
	}
	Wm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = Wm
	Wn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = Wo
	Wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = Wp
	Fn1680(m, b+13136, b+10240, b+10224)
	a = m.M
	Ca = m.ExcPending
	if Ca != 0 {
		goto a
	}
	Wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Wq
	Wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Wr
	goto ad
jF:
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if We != 1 {
		goto v
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_gt(cm, float64(-1)) == 0 {
		goto dA
	}
	if base.F64_lt(cm, float64(4.294967296e+09)) == 0 {
		goto dA
	}
	aQ = base.I32_trunc_sat_f64_u(cm)
jR:
	if 2147483646 < uint32(aQ) {
		goto dB
	}
	if base.F64_ne(cm, base.F64_convert_i32_u(aQ)) != 0 {
		goto dB
	}
	aou = *(*float64)(unsafe.Add(a, uint32(l5)))
	jr = base.I32_trunc_sat_f64_u(aou)
	e0 = c + jr
	B6 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if uint32(B6) <= uint32(aQ) {
		goto bL
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	if uint32(B7) <= uint32(aQ) {
		goto bL
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	bj = *(*int64)(unsafe.Add(a, uint32(c+B8+aQ<<3)))
	if bj == 0 {
		goto bL
	}
	if 18444492273895866367 < uint64(bj) {
		goto jS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bj
	goto ae
jH:
	jp = ap << 3
	Wb = int64(*(*uint8)(unsafe.Add(a, uint32(eZ+ap+jp&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Wb
	aot = *(*float64)(unsafe.Add(a, uint32(eZ+jp+ap&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aot
	goto dv
jI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = tg
	goto dv
dA:
	if base.F64_gt(cm, float64(0)) != 0 {
		goto jT
	}
	jq = 0
jU:
	aQ = jq
	goto jR
jT:
	jq = -1
	goto jU
dB:
	Wf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = Wg
	Wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = Wh
	Wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = Wi
	Fn2472(m, b+13136, b+10336, b+10320)
	a = m.M
	B9 = m.ExcPending
	if B9 != 0 {
		goto a
	}
	Wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Wk
	goto ad
jS:
	if bj&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bj)), float64(2.251799813685248e+15))
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bj)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bj))
	goto ae
bH:
	o2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = o2
	goto bI
bG:
	WW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = WW
	WX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = WX
	WY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = WY
	WZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = WZ
	Fn2472(m, b+13136, b+10176, b+10160)
	a = m.M
	Ci = m.ExcPending
	if Ci != 0 {
		goto a
	}
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = W0
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = W1
	goto bJ
jK:
	if js&-129 != 67 {
		goto bG
	}
	WP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if WP != 1 {
		goto bG
	}
	WQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = WQ
	WR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = WR
	WS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = WS
	WT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = WT
	Fn1680(m, b+13136, b+10208, b+10192)
	a = m.M
	Ch = m.ExcPending
	if Ch != 0 {
		goto a
	}
	WU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = WU
	WV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = WV
	goto bJ
dw:
	if base.F64_gt(cn, float64(0)) != 0 {
		goto jV
	}
	jt = 0
jW:
	aR = jt
	goto jL
jV:
	jt = -1
	goto jW
dx:
	WJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = WJ
	WK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = WK
	WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = WL
	WM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = WM
	Fn2472(m, b+13136, b+10144, b+10128)
	a = m.M
	Cg = m.ExcPending
	if Cg != 0 {
		goto a
	}
	WN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = WN
	WO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = WO
	goto bJ
jM:
	if bk&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bk)), float64(2.251799813685248e+15))
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bk)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bk))
	goto bI
dy:
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.B2i32(o6 == 0) == 0 {
		goto jX
	}
	dR = float64(0)
jY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dR
	tj = float64(0)
	if base.F64_gt(dR, tj)|base.F64_lt(dR, tj) != 0 {
		goto jZ
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.B2i32(o7 == 0) == 0 {
		goto j0
	}
	tk = float64(0)
j1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tk
jZ:
	Xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Xk
	Xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Xl
	goto bK
jO:
	if dz == 0 {
		goto bK
	}
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = Xi
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = Xj
	Cm = Fn3682(m, b+10032)
	a = m.M
	if Cm == 0 {
		goto bK
	}
	goto dy
jX:
	aow = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	dR = base.F64_convert_i32_u(base.B2i32(o6 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aow) != 0))
	goto jY
j0:
	aox = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	tk = base.F64_convert_i32_u(base.B2i32(o7 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aox) != 0))
	goto j1
dz:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if bO|128 != 195 {
		goto o
	}
	aoy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	ad = c + base.I32_trunc_sat_f64_u(aoy)
	Co = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch Co + -5 {
	case 0:
		goto j2
	default:
	case 3:
		goto j3
	case 7:
		goto j4
	case 18:
		goto j5
	}
o:
	dS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	dT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if pl != 1 {
		goto j6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	jB = base.B2i32(pk != 1) | base.F64_ne(dS, dT)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(jB)
	if jB != 0 {
		goto af
	}
	j = i
	goto d
jP:
	if o8 == 0 {
		j = i
		goto d
	}
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = Xm
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = Xn
	Cn = Fn3682(m, b+10016)
	a = m.M
	if Cn == 0 {
		j = i
		goto d
	}
	goto dz
j5:
	if bO != 195 {
		goto j7
	}
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	jA = CA
j8:
	if jA != 100 {
		goto o
	}
	pf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = pf
	XG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = XG
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = XH
	pg = 4682959660674711552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = pf
	CC = Fn3789(m, b+10000, b+9984)
	a = m.M
	if CC == 0 {
		goto o
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if ph == 0 {
		j = i
		goto d
	}
	if ph != 7 {
		goto j9
	}
	aoz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.I32_trunc_sat_f64_u(aoz) == 0 {
		j = i
		goto d
	}
j9:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = K
	pi = 4685038562284929024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = pi
	pj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = K
	Fn1510(m, b+11920, b+9968, b+9952, b+9936, b+9920)
	a = m.M
	CD = m.ExcPending
	if CD != 0 {
		goto a
	}
	XI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = XI
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = XJ
	Fn3694(m, b+9904)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j3:
	if bO != 195 {
		goto ka
	}
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	jz = Cx
kb:
	if jz != 99 {
		goto o
	}
	pd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = pd
	XE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = XE
	XF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = XF
	pe = 4681041012884242432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = pe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = pe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = pd
	Cz = Fn3789(m, b+9888, b+9872)
	a = m.M
	if Cz != 0 {
		j = i
		goto d
	}
	goto o
j4:
	if bO != 195 {
		goto kc
	}
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	jx = Ct
kd:
	if jx != 100 {
		goto o
	}
	pb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = pb
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = Xw
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = Xx
	pc = 4681693023279513600
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = pb
	Cv = Fn3789(m, b+9856, b+9840)
	a = m.M
	if Cv == 0 {
		goto o
	}
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = Xy
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = Xz
	XA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = XA
	XB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = XB
	jy = Fn3806(m, b+9824, b+9808)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	if jy != 0 {
		goto ke
	}
	to = float64(1)
kf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = to
	if jy != 0 {
		goto kg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = td
	Cw = 2
	*(*uint8)(unsafe.Add(a, uint32(cW)+1472)) = uint8(Cw)
	*(*int64)(unsafe.Add(a, uint32(cW)+1464)) = 4607182418800017408
kg:
	XC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = XC
	XD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = XD
	j = i
	goto d
j2:
	if bO != 195 {
		goto kh
	}
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	jv = Cp
ki:
	if jv != 118 {
		goto o
	}
	o9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = o9
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = Xo
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = Xp
	pa = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = o9
	Cr = Fn3789(m, b+9792, b+9776)
	a = m.M
	if Cr == 0 {
		goto o
	}
	Xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = Xq
	Xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = Xr
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902]))) = Xs
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903]))) = Xt
	jw = Fn3806(m, b+9760, b+9744)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	if jw != 0 {
		goto kj
	}
	tn = float64(1)
kk:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tn
	if jw != 0 {
		goto kl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = td
	Cs = 2
	*(*uint8)(unsafe.Add(a, uint32(cW)+1472)) = uint8(Cs)
	*(*int64)(unsafe.Add(a, uint32(cW)+1464)) = 4607182418800017408
kl:
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Xu
	Xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Xv
	j = i
	goto d
kh:
	Cq = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	jv = Cq
	goto ki
kj:
	tn = float64(0)
	goto kk
kc:
	Cu = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	jx = Cu
	goto kd
ke:
	to = float64(0)
	goto kf
ka:
	Cy = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	jz = Cy
	goto kb
j7:
	CB = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	jA = CB
	goto j8
af:
	if i == 6 {
		goto km
	}
	CG = 0
	jF = Fn3676(m, CG, 6)
	a = m.M
	CH = *(*int32)(unsafe.Add(a, _consts[0]))
	jG = jF + CH
	*(*int32)(unsafe.Add(a, uint32(jG)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(jG))) = BN + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(jF)
km:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = aE
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = XO
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = XP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = aE
	XQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = XQ
	XR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = XR
	XS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = XS
	XT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = XU
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = XV
	XW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = XW
	XX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921]))) = XX
	XY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922]))) = XY
	XZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = XZ
	X0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = X0
	X1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925]))) = X1
	Fn1311(m, b+13136, b+9696, l1, b+9680, b+9664, b+9648, b+9632, b+9616, b+9600, b+9584, b+9568)
	a = m.M
	CI = m.ExcPending
	if CI != 0 {
		goto a
	}
	j = 6
	goto d
j6:
	jC = base.I32_wrap_i64(pk)
	jD = base.I32_wrap_i64(pl)
	if jD&-129 != 67 {
		goto kn
	}
	if jC&-129 == 67 {
		goto ko
	}
kn:
	if jD == jC {
		goto kp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4607182418800017408
	goto af
ko:
	XK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926]))) = XK
	XL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927]))) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928]))) = XM
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[929]))) = XN
	jE = Fn3789(m, b+9728, b+9712)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	if jE != 0 {
		goto kq
	}
	tq = float64(1)
kr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tq
	if jE != 0 {
		j = i
		goto d
	}
	goto af
kp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	CF = base.B2i32(base.I32_trunc_sat_f64_u(dS) != base.I32_trunc_sat_f64_u(dT))
	if base.I32_trunc_sat_f64_u(dS) != base.I32_trunc_sat_f64_u(dT) {
		goto ks
	}
	tp = float64(0)
kt:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tp
	if base.I32_trunc_sat_f64_u(dS) != base.I32_trunc_sat_f64_u(dT) {
		goto af
	}
	j = i
	goto d
ks:
	tp = float64(1)
	goto kt
kq:
	tq = float64(0)
	goto kr
e9:
	qe = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[930]))) = qe
	qf = 4676906849163804672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[931]))) = qf
	acC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[932]))) = acC
	acD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[933]))) = acD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[934]))) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[935]))) = qe
	ES = Fn3789(m, b+6480, b+6464)
	a = m.M
	if ES == 0 {
		goto b
	}
	goto f
fa:
	CT = int32(*(*uint16)(unsafe.Add(a, uint32(jJ))))
	CU = 0
	CV = *(*int32)(unsafe.Add(a, _consts[0]))
	CW = *(*int32)(unsafe.Add(a, _consts[68]))
	CX = *(*int32)(unsafe.Add(a, uint32(CV+CW+cX*24)+8))
	jL = 0
	e2 = CX + 8
	e3 = bP
	cZ = cX
	e4 = CT
	goto fb
fc:
	e5 = c + jL
	jM = c + e3
	jN = 0
	CZ = *(*int32)(unsafe.Add(a, _consts[72]))
	aq = jN
	c0 = e2
	F = 0
	e6 = jN
ku:
	if cZ != 65536 {
		goto kv
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if uint32(C0) <= uint32(aq) {
		goto bM
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if uint32(C1) <= uint32(aq) {
		goto bM
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	bl = *(*int64)(unsafe.Add(a, uint32(c+(e6+C2))))
	if bl == 0 {
		goto bM
	}
	if 18444492273895866367 < uint64(bl) {
		goto kw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bl
bN:
	Yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Yh
	Yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Yi
kx:
	C5 = int32(*(*uint16)(unsafe.Add(a, uint32(jM)+6)))
	if cZ == C5 {
		goto ag
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if C6 != 7 {
		goto ky
	}
	C7 = *(*int32)(unsafe.Add(a, _consts[71]))
	if C7 == CY {
		goto ag
	}
ky:
	Yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[936]))) = Yj
	Yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[937]))) = Yk
	Yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[938]))) = Yl
	Ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[939]))) = Ym
	Fn1878(m, b+12320, b+8032, b+8016)
	a = m.M
	C8 = m.ExcPending
	if C8 != 0 {
		goto a
	}
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940])))
	if 1 < uint64(pr+-1) {
		goto kz
	}
	tr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[941])))
	ts = float64(0)
	if base.F64_gt(tr, ts)|base.F64_lt(tr, ts) == 1 {
		goto ag
	}
	G = F
j:
	jW = c0 + 12
	jX = aq + 1
	if e4 != jX {
		aq = jX
		c0 = jW
		F = G
		e6 = e6 + 8
		goto ku
	}
	jY = jW
	pD = G
	goto fd
bM:
	pq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = pq
	goto bN
kv:
	e7 = c + c0
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+8))))
	if C3&4 == 0 {
		G = F
		goto j
	}
	pp = int64(*(*uint8)(unsafe.Add(a, uint32(e7+9))))
	if pp == 5 {
		G = F
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pp
	C4 = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(C4)
	goto kx
kw:
	if bl&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bl)), float64(2.251799813685248e+15))
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bl)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bl))
	goto bN
ag:
	Yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Yp
	Yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Yq
	e8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e8 == 72 {
		goto kA
	}
	if e8 != 7 {
		goto kB
	}
	aoC = *(*float64)(unsafe.Add(a, uint32(l4)))
	if e3 != base.I32_trunc_sat_f64_u(aoC) {
		goto w
	}
	Da = int32(*(*uint16)(unsafe.Add(a, uint32(jM)+6)))
	if cZ != Da {
		goto w
	}
	e9 = c + c0
	Db = *(*int32)(unsafe.Add(a, uint32(e9+4)))
	aoD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if Db != base.I32_trunc_sat_f64_u(aoD) {
		goto w
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(e9+9))))
	if Dc != Dd {
		goto w
	}
	De = int32(*(*uint8)(unsafe.Add(a, uint32(e9+8))))
	if De&1 != 0 {
		goto w
	}
	Yr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942]))) = Yr
	Ys = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[943]))) = Ys
	Df = m.G0
	x = Df - 48
	m.G0 = x
	jO = *(*int32)(unsafe.Add(a, _consts[0]))
	aoE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[942])))
	jP = jO + base.I32_trunc_sat_f64_u(aoE)
	Dg = *(*int32)(unsafe.Add(a, uint32(jP)+12))
	fa = jO + Dg
	Dh = int32(*(*uint16)(unsafe.Add(a, uint32(jP)+6)))
	if Dh != 0 {
		goto kC
	}
	jQ = fa + aq*20
	tt = *(*float64)(unsafe.Add(a, uint32(jQ)+8))
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(jQ)+17)))
	if b6 != 58 {
		goto kD
	}
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = b6
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = tt
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = b6
	ps = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = ps
	*(*int64)(unsafe.Add(a, uint32(x))) = ps
	Fn3786(m, x+32, x)
	a = m.M
	Yt = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Yt
	Yu = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Yu
dC:
	m.G0 = x + 48
	Yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Yw
	Yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Yx
kE:
	Y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Y0
	Y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Y1
	Y2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Y2
	Y3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Y3
	Y4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[944]))) = Y4
	Y5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[945]))) = Y5
	Fn3808(m, b+13136, b+7856, 84000, 1682720)
	a = m.M
	Dp = m.ExcPending
	if Dp != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[946]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[947]))) = g1
	Y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948]))) = Y6
	Y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949]))) = Y7
	Y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950]))) = Y8
	Y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[951]))) = Y9
	Fn2465(m, b+13136, b+7840, b+7824, b+7808)
	a = m.M
	Dq = m.ExcPending
	if Dq != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dC
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dC
	if 1 < uint64(dC+-1) {
		goto kF
	}
	tu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	tv = float64(0)
	if base.F64_gt(tu, tv)|base.F64_lt(tu, tv) == 1 {
		goto dD
	}
bO:
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if 1 < uint64(py+-1) {
		goto kG
	}
	tx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	ty = float64(0)
	if base.F64_gt(tx, ty)|base.F64_lt(tx, ty) == 1 {
		goto dE
	}
	G = F
	goto j
kz:
	if pr == 0 {
		G = F
		goto j
	}
	Yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[952]))) = Yn
	Yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[953]))) = Yo
	C9 = Fn3682(m, b+8000)
	a = m.M
	if C9 == 0 {
		G = F
		goto j
	}
	goto ag
ah:
	YY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = YY
	YZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = YZ
	goto kE
ai:
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pu
	YS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = YS
	if base.I32_wrap_i64(pu) != 0 {
		goto kH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[954]))) = base.F64_convert_i32_u(jT)
	pv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[955]))) = pv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[956]))) = pv
	YT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[954])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[957]))) = YT
	Fn2158(m, b+13136, b+7952, aS)
	a = m.M
	Do = m.ExcPending
	if Do != 0 {
		goto a
	}
	YU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = YU
	YV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = YV
kH:
	YW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = YW
	YX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = YX
	goto ah
bP:
	pt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = pt
	goto ai
w:
	YM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[958]))) = YM
	YN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959]))) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960]))) = YO
	YP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961]))) = YP
	Fn2472(m, b+13136, b+7920, b+7904)
	a = m.M
	Dn = m.ExcPending
	if Dn != 0 {
		goto a
	}
	YQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = YQ
	YR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = YR
	goto ah
kB:
	if e8&-129 != 67 {
		goto w
	}
	YF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if YF != 1 {
		goto w
	}
	YG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962]))) = YG
	YH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[963]))) = YH
	YI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[964]))) = YI
	YJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[965]))) = YJ
	Fn1680(m, b+13136, b+7888, b+7872)
	a = m.M
	Dm = m.ExcPending
	if Dm != 0 {
		goto a
	}
	YK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = YK
	YL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = YL
	goto ah
kA:
	Yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if Yy != 1 {
		goto w
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_gt(co, float64(-1)) == 0 {
		goto dF
	}
	if base.F64_lt(co, float64(4.294967296e+09)) == 0 {
		goto dF
	}
	aS = base.I32_trunc_sat_f64_u(co)
kI:
	if 2147483646 < uint32(aS) {
		goto dG
	}
	if base.F64_ne(co, base.F64_convert_i32_u(aS)) != 0 {
		goto dG
	}
	aoG = *(*float64)(unsafe.Add(a, uint32(l4)))
	jT = base.I32_trunc_sat_f64_u(aoG)
	fb = c + jT
	Di = *(*int32)(unsafe.Add(a, uint32(fb)))
	if uint32(Di) <= uint32(aS) {
		goto bP
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if uint32(Dj) <= uint32(aS) {
		goto bP
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	bm = *(*int64)(unsafe.Add(a, uint32(c+Dk+aS<<3)))
	if bm == 0 {
		goto bP
	}
	if 18444492273895866367 < uint64(bm) {
		goto kJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bm
	goto ai
kC:
	jR = aq << 3
	Yv = int64(*(*uint8)(unsafe.Add(a, uint32(fa+aq+jR&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Yv
	aoF = *(*float64)(unsafe.Add(a, uint32(fa+jR+aq&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aoF
	goto dC
kD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = tt
	goto dC
dF:
	if base.F64_gt(co, float64(0)) != 0 {
		goto kK
	}
	jS = 0
kL:
	aS = jS
	goto kI
kK:
	jS = -1
	goto kL
dG:
	Yz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[966]))) = Yz
	YA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967]))) = YA
	YB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968]))) = YB
	YC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969]))) = YC
	Fn2472(m, b+13136, b+7984, b+7968)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	YD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = YD
	YE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = YE
	goto ah
kJ:
	if bm&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bm)), float64(2.251799813685248e+15))
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bm)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bm))
	goto ai
dD:
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.B2i32(px == 0) == 0 {
		goto kM
	}
	tw = float64(0)
kN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = tw
	goto bO
kF:
	if dC == 0 {
		goto bO
	}
	Za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970]))) = Za
	Zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[971]))) = Zb
	Dr = Fn3682(m, b+7792)
	a = m.M
	if Dr == 0 {
		goto bO
	}
	goto dD
kM:
	aoH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	tw = base.F64_convert_i32_u(base.B2i32(px != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aoH) != 0))
	goto kN
dE:
	Ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[972]))) = Ze
	Zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[973]))) = Zf
	Dt = Fn3788(m, b+7760, 3152, 5)
	a = m.M
	if Dt != 0 {
		G = F
		goto j
	}
	Zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[974]))) = Zg
	Zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975]))) = Zh
	Du = Fn3788(m, b+7744, 120408, 8)
	a = m.M
	if Du == 0 {
		goto kO
	}
	Zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Zi
	Zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Zj
kO:
	Zk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Zk
	Zl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Zl
	Zm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[976]))) = Zm
	Zn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[977]))) = Zn
	Fn3808(m, b+13280, b+7728, 84000, 1682792)
	a = m.M
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978]))) = pA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979]))) = pz
	Zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = Zo
	Zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981]))) = Zp
	Zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[982]))) = Zq
	Zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[983]))) = Zr
	Fn2465(m, b+13136, b+7712, b+7696, b+7680)
	a = m.M
	Dw = m.ExcPending
	if Dw != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dD
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dD
	if 1 < uint64(dD+-1) {
		goto kP
	}
	tz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	tA = float64(0)
	if base.F64_gt(tz, tA)|base.F64_lt(tz, tA) != 1 {
		goto bQ
	}
	G = F
	goto j
kG:
	if py == 0 {
		G = F
		goto j
	}
	Zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984]))) = Zc
	Zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[985]))) = Zd
	Ds = Fn3682(m, b+7776)
	a = m.M
	if Ds == 0 {
		G = F
		goto j
	}
	goto dE
bQ:
	if F == 6 {
		goto kQ
	}
	Dy = 0
	jU = Fn3676(m, Dy, 6)
	a = m.M
	Dz = *(*int32)(unsafe.Add(a, _consts[0]))
	jV = jU + Dz
	*(*int32)(unsafe.Add(a, uint32(jV)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(jV))) = CZ + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(jU)
kQ:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[986]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[989]))) = W
	pC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990]))) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[991]))) = W
	Zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[992]))) = Zu
	Zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = Zv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[995]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[997]))) = W
	Zw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[998]))) = Zw
	Zx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[999]))) = Zx
	Zy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1000]))) = Zy
	Zz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = Zz
	ZA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = ZA
	ZB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1003]))) = ZB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1004]))) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1005]))) = W
	ZC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1006]))) = ZC
	ZD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1007]))) = ZD
	ZE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1008]))) = ZE
	ZF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1009]))) = ZF
	Fn1311(m, b+13136, b+7648, l1, b+7632, b+7616, b+7600, b+7584, b+7568, b+7552, b+7536, b+7520)
	a = m.M
	DA = m.ExcPending
	if DA != 0 {
		goto a
	}
	G = 6
	goto j
kP:
	if dD == 0 {
		goto bQ
	}
	Zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1010]))) = Zs
	Zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1011]))) = Zt
	Dx = Fn3682(m, b+7664)
	a = m.M
	if Dx != 0 {
		G = F
		goto j
	}
	goto bQ
fe:
	DJ = int32(*(*uint16)(unsafe.Add(a, uint32(jZ))))
	DK = 0
	DL = *(*int32)(unsafe.Add(a, _consts[0]))
	DM = *(*int32)(unsafe.Add(a, _consts[68]))
	DN = *(*int32)(unsafe.Add(a, uint32(DL+DM+c1*24)+8))
	j0 = DN + 8
	fc = bQ
	fd = DJ
	c3 = c1
	goto ff
fg:
	bG = c + l1
	j1 = c + fc
	DP = 0
	DQ = *(*int32)(unsafe.Add(a, _consts[72]))
	hn = base.F64_convert_i32_u(l1)
	ar = j0 + c + 9
	as = DP
	p = pD
	fe = c
kR:
	if c3 != 65536 {
		goto kS
	}
	aoK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	ff = c + base.I32_trunc_sat_f64_u(aoK)
	DR = *(*int32)(unsafe.Add(a, uint32(ff)))
	if uint32(DR) <= uint32(as) {
		goto bR
	}
	DS = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	if uint32(DS) <= uint32(as) {
		goto bR
	}
	DT = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(fe+DT)))
	if bn == 0 {
		goto bR
	}
	if 18444492273895866367 < uint64(bn) {
		goto kT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bn
bS:
	ZN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ZN
	ZO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ZO
kU:
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(j1)+6)))
	if c3 == DW {
		goto aj
	}
	DX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if DX != 7 {
		goto kV
	}
	DY = *(*int32)(unsafe.Add(a, _consts[71]))
	if DY == DO {
		goto aj
	}
kV:
	ZP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1012]))) = ZP
	ZQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1013]))) = ZQ
	ZR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1014]))) = ZR
	ZS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1015]))) = ZS
	Fn1878(m, b+12240, b+7472, b+7456)
	a = m.M
	DZ = m.ExcPending
	if DZ != 0 {
		goto a
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1016])))
	if 1 < uint64(pH+-1) {
		goto kW
	}
	tB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017])))
	tC = float64(0)
	if base.F64_gt(tB, tC)|base.F64_lt(tB, tC) == 1 {
		goto aj
	}
	q = p
h:
	kt = as + 1
	if fd != kt {
		ar = ar + 12
		as = kt
		p = q
		fe = fe + 8
		goto kR
	}
	abU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	g5 = abU
	goto fh
bR:
	pG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = pG
	goto bS
kS:
	DU = int32(*(*uint8)(unsafe.Add(a, uint32(ar+-1))))
	if DU&4 == 0 {
		q = p
		goto h
	}
	pF = int64(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if pF == 5 {
		q = p
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pF
	DV = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(DV)
	goto kU
kT:
	if bn&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bn)), float64(2.251799813685248e+15))
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bn)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bn))
	goto bS
aj:
	ZV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ZV
	ZW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ZW
	fg = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fg == 72 {
		goto kX
	}
	if fg != 7 {
		goto kY
	}
	aoL = *(*float64)(unsafe.Add(a, uint32(l5)))
	if fc != base.I32_trunc_sat_f64_u(aoL) {
		goto x
	}
	D1 = int32(*(*uint16)(unsafe.Add(a, uint32(j1)+6)))
	if c3 != D1 {
		goto x
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	aoM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if D2 != base.I32_trunc_sat_f64_u(aoM) {
		goto x
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if D3 != D4 {
		goto x
	}
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+-1))))
	if D5&1 != 0 {
		goto x
	}
	ZX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018]))) = ZX
	ZY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019]))) = ZY
	D6 = m.G0
	y = D6 - 48
	m.G0 = y
	j2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aoN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018])))
	j3 = j2 + base.I32_trunc_sat_f64_u(aoN)
	D7 = *(*int32)(unsafe.Add(a, uint32(j3)+12))
	fh = j2 + D7
	D8 = int32(*(*uint16)(unsafe.Add(a, uint32(j3)+6)))
	if D8 != 0 {
		goto kZ
	}
	j4 = fh + as*20
	tD = *(*float64)(unsafe.Add(a, uint32(j4)+8))
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(j4)+17)))
	if b7 != 58 {
		goto k0
	}
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = b7
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = tD
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = b7
	pI = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = pI
	*(*int64)(unsafe.Add(a, uint32(y))) = pI
	Fn3786(m, y+32, y)
	a = m.M
	ZZ = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ZZ
	Z0 = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Z0
dH:
	m.G0 = y + 48
	Z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Z2
	Z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Z3
k1:
	aaw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aaw
	aax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aax
	j8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j8 != 72 {
		goto k2
	}
	aay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if aay != 1 {
		goto bT
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_gt(cq, float64(-1)) == 0 {
		goto dI
	}
	if base.F64_lt(cq, float64(4.294967296e+09)) == 0 {
		goto dI
	}
	aU = base.I32_trunc_sat_f64_u(cq)
k3:
	if 2147483646 < uint32(aU) {
		goto dJ
	}
	if base.F64_ne(cq, base.F64_convert_i32_u(aU)) != 0 {
		goto dJ
	}
	aoQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	ka = base.I32_trunc_sat_f64_u(aoQ)
	fj = c + ka
	Eg = *(*int32)(unsafe.Add(a, uint32(fj)))
	if uint32(Eg) <= uint32(aU) {
		goto bU
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	if uint32(Eh) <= uint32(aU) {
		goto bU
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	bp = *(*int64)(unsafe.Add(a, uint32(c+Ei+aU<<3)))
	if bp == 0 {
		goto bU
	}
	if 18444492273895866367 < uint64(bp) {
		goto k4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bp
bV:
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pN
	aaS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aaS
	if base.I32_wrap_i64(pN) != 0 {
		goto k5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020]))) = base.F64_convert_i32_u(ka)
	pO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021]))) = pO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022]))) = pO
	aaT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1023]))) = aaT
	Fn2158(m, b+13136, b+7200, aU)
	a = m.M
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	aaU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aaU
	aaV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aaV
k5:
	aaW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aaW
	aaX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aaX
bW:
	aaY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aaY
	aaZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aaZ
	aa0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aa0
	aa1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aa1
	aa2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1024]))) = aa2
	aa3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025]))) = aa3
	Fn3808(m, b+13136, b+7184, 84000, 1682864)
	a = m.M
	En = m.ExcPending
	if En != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027]))) = g3
	aa4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028]))) = aa4
	aa5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1029]))) = aa5
	aa6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1030]))) = aa6
	aa7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1031]))) = aa7
	Fn2465(m, b+13136, b+7168, b+7152, b+7136)
	a = m.M
	Eo = m.ExcPending
	if Eo != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dE
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dE
	if 1 < uint64(dE+-1) {
		goto k6
	}
	tE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	tF = float64(0)
	if base.F64_gt(tE, tF)|base.F64_lt(tE, tF) == 1 {
		goto dK
	}
bX:
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if 1 < uint64(pS+-1) {
		goto k7
	}
	tI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	tJ = float64(0)
	if base.F64_gt(tI, tJ)|base.F64_lt(tI, tJ) == 1 {
		goto dL
	}
	q = p
	goto h
kW:
	if pH == 0 {
		q = p
		goto h
	}
	ZT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1016])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1032]))) = ZT
	ZU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1033]))) = ZU
	D0 = Fn3682(m, b+7440)
	a = m.M
	if D0 == 0 {
		q = p
		goto h
	}
	goto aj
ak:
	aau = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aau
	aav = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aav
	goto k1
al:
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pK
	aao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aao
	if base.I32_wrap_i64(pK) != 0 {
		goto k8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1034]))) = base.F64_convert_i32_u(j7)
	pL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1035]))) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1036]))) = pL
	aap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1034])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1037]))) = aap
	Fn2158(m, b+13136, b+7392, aT)
	a = m.M
	Ef = m.ExcPending
	if Ef != 0 {
		goto a
	}
	aaq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aaq
	aar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aar
k8:
	aas = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aas
	aat = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aat
	goto ak
bY:
	pJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = pJ
	goto al
x:
	aai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1038]))) = aai
	aaj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1039]))) = aaj
	aak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1040]))) = aak
	aal = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1041]))) = aal
	Fn2472(m, b+13136, b+7360, b+7344)
	a = m.M
	Ee = m.ExcPending
	if Ee != 0 {
		goto a
	}
	aam = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aam
	aan = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aan
	goto ak
kY:
	if fg&-129 != 67 {
		goto x
	}
	aab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if aab != 1 {
		goto x
	}
	aac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1042]))) = aac
	aad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = aad
	aae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = aae
	aaf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1045]))) = aaf
	Fn1680(m, b+13136, b+7328, b+7312)
	a = m.M
	Ed = m.ExcPending
	if Ed != 0 {
		goto a
	}
	aag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aag
	aah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aah
	goto ak
kX:
	Z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if Z4 != 1 {
		goto x
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_gt(cp, float64(-1)) == 0 {
		goto dM
	}
	if base.F64_lt(cp, float64(4.294967296e+09)) == 0 {
		goto dM
	}
	aT = base.I32_trunc_sat_f64_u(cp)
k9:
	if 2147483646 < uint32(aT) {
		goto dN
	}
	if base.F64_ne(cp, base.F64_convert_i32_u(aT)) != 0 {
		goto dN
	}
	aoP = *(*float64)(unsafe.Add(a, uint32(l5)))
	j7 = base.I32_trunc_sat_f64_u(aoP)
	fi = c + j7
	D9 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if uint32(D9) <= uint32(aT) {
		goto bY
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	if uint32(Ea) <= uint32(aT) {
		goto bY
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	bo = *(*int64)(unsafe.Add(a, uint32(c+Eb+aT<<3)))
	if bo == 0 {
		goto bY
	}
	if 18444492273895866367 < uint64(bo) {
		goto la
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bo
	goto al
kZ:
	j5 = as << 3
	Z1 = int64(*(*uint8)(unsafe.Add(a, uint32(fh+as+j5&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Z1
	aoO = *(*float64)(unsafe.Add(a, uint32(fh+j5+as&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aoO
	goto dH
k0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = tD
	goto dH
dM:
	if base.F64_gt(cp, float64(0)) != 0 {
		goto lb
	}
	j6 = 0
lc:
	aT = j6
	goto k9
lb:
	j6 = -1
	goto lc
dN:
	Z5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1046]))) = Z5
	Z6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047]))) = Z6
	Z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1048]))) = Z7
	Z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1049]))) = Z8
	Fn2472(m, b+13136, b+7424, b+7408)
	a = m.M
	Ec = m.ExcPending
	if Ec != 0 {
		goto a
	}
	Z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Z9
	aaa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aaa
	goto ak
la:
	if bo&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bo)), float64(2.251799813685248e+15))
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bo)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bo))
	goto al
bU:
	pM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = pM
	goto bV
bT:
	aaM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1050]))) = aaM
	aaN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = aaN
	aaO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = aaO
	aaP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1053]))) = aaP
	Fn2472(m, b+13136, b+7264, b+7248)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto a
	}
	aaQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aaQ
	aaR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aaR
	goto bW
k2:
	if j8&-129 != 67 {
		goto bT
	}
	aaF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if aaF != 1 {
		goto bT
	}
	aaG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1054]))) = aaG
	aaH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1055]))) = aaH
	aaI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1056]))) = aaI
	aaJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = aaJ
	Fn1680(m, b+13136, b+7296, b+7280)
	a = m.M
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
	aaK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aaK
	aaL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aaL
	goto bW
dI:
	if base.F64_gt(cq, float64(0)) != 0 {
		goto ld
	}
	j9 = 0
le:
	aU = j9
	goto k3
ld:
	j9 = -1
	goto le
dJ:
	aaz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = aaz
	aaA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1059]))) = aaA
	aaB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1060]))) = aaB
	aaC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1061]))) = aaC
	Fn2472(m, b+13136, b+7232, b+7216)
	a = m.M
	Ej = m.ExcPending
	if Ej != 0 {
		goto a
	}
	aaD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aaD
	aaE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aaE
	goto bW
k4:
	if bp&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bp)), float64(2.251799813685248e+15))
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bp)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bp))
	goto bV
dK:
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.B2i32(pQ == 0) == 0 {
		goto lf
	}
	dU = float64(0)
lg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dU
	tG = float64(0)
	if base.F64_gt(dU, tG)|base.F64_lt(dU, tG) != 0 {
		goto lh
	}
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.B2i32(pR == 0) == 0 {
		goto li
	}
	tH = float64(0)
lj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tH
lh:
	aba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aba
	abb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = abb
	goto bX
k6:
	if dE == 0 {
		goto bX
	}
	aa8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1062]))) = aa8
	aa9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1063]))) = aa9
	Ep = Fn3682(m, b+7120)
	a = m.M
	if Ep == 0 {
		goto bX
	}
	goto dK
lf:
	aoR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	dU = base.F64_convert_i32_u(base.B2i32(pQ != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aoR) != 0))
	goto lg
li:
	aoS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	tH = base.F64_convert_i32_u(base.B2i32(pR != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aoS) != 0))
	goto lj
dL:
	abe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1064]))) = abe
	abf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = abf
	Er = Fn3788(m, b+7088, 3152, 5)
	a = m.M
	if Er != 0 {
		goto lk
	}
	abg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = abg
	abh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067]))) = abh
	Es = Fn3788(m, b+7040, 101232, 12)
	a = m.M
	if Es != 0 {
		goto ll
	}
	abi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068]))) = abi
	abj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069]))) = abj
	Et = Fn3788(m, b+6992, 120408, 8)
	a = m.M
	if Et == 0 {
		goto lm
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if pU != 1 {
		goto ln
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	kb = base.B2i32(pT != 1) | base.F64_ne(dV, dW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(kb)
	if kb != 0 {
		goto am
	}
bZ:
	abA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = abA
	abB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = abB
lm:
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if p1 != 1 {
		goto lo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	kn = base.B2i32(p0 != 1) | base.F64_ne(d1, d2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(kn)
	if kn != 0 {
		goto an
	}
	q = p
	goto h
k7:
	if pS == 0 {
		q = p
		goto h
	}
	abc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070]))) = abc
	abd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1071]))) = abd
	Eq = Fn3682(m, b+7104)
	a = m.M
	if Eq == 0 {
		q = p
		goto h
	}
	goto dL
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hn
	Ez = 2
	*(*uint8)(unsafe.Add(a, uint32(bG)+1472)) = uint8(Ez)
	pZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(bG)+1464)) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pZ
	goto bZ
ln:
	kk = base.I32_wrap_i64(pT)
	kl = base.I32_wrap_i64(pU)
	if kl&-129 != 67 {
		goto lp
	}
	if kk&-129 == 67 {
		goto lq
	}
lp:
	if kl != kk {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	Ey = base.B2i32(base.I32_trunc_sat_f64_u(dV) != base.I32_trunc_sat_f64_u(dW))
	if base.I32_trunc_sat_f64_u(dV) != base.I32_trunc_sat_f64_u(dW) {
		goto lr
	}
	tO = float64(0)
ls:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tO
	if base.I32_trunc_sat_f64_u(dV) != base.I32_trunc_sat_f64_u(dW) {
		goto am
	}
	goto bZ
ll:
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if pY != 1 {
		goto lt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	kg = base.B2i32(pX != 1) | base.F64_ne(dZ, d0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(kg)
	if kg != 0 {
		goto ao
	}
b0:
	abu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = abu
	abv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = abv
	q = p
	goto h
lk:
	dX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if pW != 1 {
		goto lu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	kc = base.B2i32(pV != 1) | base.F64_ne(dX, dY)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(kc)
	if kc != 0 {
		goto ap
	}
b1:
	abo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = abo
	abp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = abp
	q = p
	goto h
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hn
	Ev = 2
	*(*uint8)(unsafe.Add(a, uint32(bG)+1472)) = uint8(Ev)
	*(*int64)(unsafe.Add(a, uint32(bG)+1464)) = 4607182418800017408
	goto b1
lu:
	kd = base.I32_wrap_i64(pV)
	ke = base.I32_wrap_i64(pW)
	if ke&-129 != 67 {
		goto lv
	}
	if kd&-129 == 67 {
		goto lw
	}
lv:
	if ke == kd {
		goto lx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4607182418800017408
	goto ap
lw:
	abk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1072]))) = abk
	abl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1073]))) = abl
	abm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1074]))) = abm
	abn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1075]))) = abn
	kf = Fn3789(m, b+7072, b+7056)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	if kf != 0 {
		goto ly
	}
	tL = float64(1)
lz:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tL
	if kf != 0 {
		goto b1
	}
	goto ap
lx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	Eu = base.B2i32(base.I32_trunc_sat_f64_u(dX) != base.I32_trunc_sat_f64_u(dY))
	if base.I32_trunc_sat_f64_u(dX) != base.I32_trunc_sat_f64_u(dY) {
		goto lA
	}
	tK = float64(0)
lB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tK
	if base.I32_trunc_sat_f64_u(dX) != base.I32_trunc_sat_f64_u(dY) {
		goto ap
	}
	goto b1
lA:
	tK = float64(1)
	goto lB
ly:
	tL = float64(0)
	goto lz
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hn
	Ex = 2
	*(*uint8)(unsafe.Add(a, uint32(bG)+1472)) = uint8(Ex)
	*(*int64)(unsafe.Add(a, uint32(bG)+1464)) = 4607182418800017408
	goto b0
lt:
	kh = base.I32_wrap_i64(pX)
	ki = base.I32_wrap_i64(pY)
	if ki&-129 != 67 {
		goto lC
	}
	if kh&-129 == 67 {
		goto lD
	}
lC:
	if ki == kh {
		goto lE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4607182418800017408
	goto ao
lD:
	abq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1076]))) = abq
	abr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1077]))) = abr
	abs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1078]))) = abs
	abt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1079]))) = abt
	kj = Fn3789(m, b+7024, b+7008)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	if kj != 0 {
		goto lF
	}
	tN = float64(1)
lG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tN
	if kj != 0 {
		goto b0
	}
	goto ao
lE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	Ew = base.B2i32(base.I32_trunc_sat_f64_u(dZ) != base.I32_trunc_sat_f64_u(d0))
	if base.I32_trunc_sat_f64_u(dZ) != base.I32_trunc_sat_f64_u(d0) {
		goto lH
	}
	tM = float64(0)
lI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tM
	if base.I32_trunc_sat_f64_u(dZ) != base.I32_trunc_sat_f64_u(d0) {
		goto ao
	}
	goto b0
lH:
	tM = float64(1)
	goto lI
lF:
	tN = float64(0)
	goto lG
lq:
	abw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1080]))) = abw
	abx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = abx
	aby = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = abz
	km = Fn3789(m, b+6976, b+6960)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	if km != 0 {
		goto lJ
	}
	tP = float64(1)
lK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tP
	if km != 0 {
		goto bZ
	}
	goto am
lr:
	tO = float64(1)
	goto ls
lJ:
	tP = float64(0)
	goto lK
an:
	if p == 6 {
		goto lL
	}
	EB = 0
	kr = Fn3676(m, EB, 6)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, _consts[0]))
	ks = kr + EC
	*(*int32)(unsafe.Add(a, uint32(ks)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ks))) = DQ + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(kr)
lL:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1081]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1082]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1083]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1084]))) = aF
	abG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1085]))) = abG
	abH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1086]))) = abH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1087]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1088]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1089]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1090]))) = aF
	abI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1091]))) = abI
	abJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1092]))) = abJ
	abK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1093]))) = abK
	abL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1094]))) = abL
	abM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1095]))) = abM
	abN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1096]))) = abN
	abO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1097]))) = abO
	abP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1098]))) = abP
	abQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1099]))) = abQ
	abR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1100]))) = abR
	abS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101]))) = abS
	abT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1102]))) = abT
	Fn1311(m, b+13136, b+6912, l1, b+6896, b+6880, b+6864, b+6848, b+6832, b+6816, b+6800, b+6784)
	a = m.M
	ED = m.ExcPending
	if ED != 0 {
		goto a
	}
	q = 6
	goto h
lo:
	ko = base.I32_wrap_i64(p0)
	kp = base.I32_wrap_i64(p1)
	if kp&-129 != 67 {
		goto lM
	}
	if ko&-129 == 67 {
		goto lN
	}
lM:
	if kp == ko {
		goto lO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4607182418800017408
	goto an
lN:
	abC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = abC
	abD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103]))) = abD
	abE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104]))) = abE
	abF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105]))) = abF
	kq = Fn3789(m, b+6944, b+6928)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	if kq != 0 {
		goto lP
	}
	tR = float64(1)
lQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tR
	if kq != 0 {
		q = p
		goto h
	}
	goto an
lO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 2
	EA = base.B2i32(base.I32_trunc_sat_f64_u(d1) != base.I32_trunc_sat_f64_u(d2))
	if base.I32_trunc_sat_f64_u(d1) != base.I32_trunc_sat_f64_u(d2) {
		goto lR
	}
	tQ = float64(0)
lS:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tQ
	if base.I32_trunc_sat_f64_u(d1) != base.I32_trunc_sat_f64_u(d2) {
		goto an
	}
	q = p
	goto h
lR:
	tQ = float64(1)
	goto lS
lP:
	tR = float64(0)
	goto lQ
cM:
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if 1 < uint64(p4+-1) {
		goto lT
	}
	tU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	tV = float64(0)
	bR = base.F64_gt(tU, tV) | base.F64_lt(tU, tV)
dO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_s(bR)
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if 1 < uint64(p5+-1) {
		goto lU
	}
	tW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	tX = float64(0)
	c4 = base.F64_gt(tW, tX) | base.F64_lt(tW, tX)
dP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 2
	if c4 != bR {
		goto lV
	}
	tY = float64(0)
lW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = tY
	if c4 == bR {
		goto i
	}
	p6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if p6 == 0 {
		goto dQ
	}
	if p6 != 7 {
		goto lX
	}
	aoU = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aoU) == 0 {
		goto dQ
	}
lX:
	acc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = acc
	acd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = acd
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if 1 < uint64(p7+-1) {
		goto lY
	}
	tZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	t0 = float64(0)
	fl = base.F64_gt(tZ, t0) | base.F64_lt(tZ, t0)
dR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.F64_convert_i32_s(fl)
	dG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106]))) = dG
	p8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107]))) = p8
	acg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1108]))) = acg
	ach = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1109]))) = ach
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110]))) = dG
	aci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1111]))) = aci
	acj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ack = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1112]))) = p8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1113]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = ack
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = acj
	Fn445(m, b+13136, l1, b+6640, b+6624, b+6608, b+6592)
	a = m.M
	EJ = m.ExcPending
	if EJ != 0 {
		goto a
	}
	acl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = acl
	acm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = acm
lZ:
	acA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = acA
	acB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = acB
	goto i
fj:
	if base.B2i32(p2 == 0) != 0 {
		fk = 0
		goto cN
	}
	ab1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = ab1
	ab2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1117]))) = ab2
	EE = Fn3682(m, b+6768)
	a = m.M
	fk = EE
	goto cN
lT:
	if base.B2i32(p4 == 0) != 0 {
		bR = 0
		goto dO
	}
	ab8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1118]))) = ab8
	ab9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1119]))) = ab9
	EG = Fn3682(m, b+6688)
	a = m.M
	bR = EG
	goto dO
lU:
	if base.B2i32(p5 == 0) != 0 {
		c4 = 0
		goto dP
	}
	aca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1120]))) = aca
	acb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1121]))) = acb
	EH = Fn3682(m, b+6672)
	a = m.M
	c4 = EH
	goto dP
lV:
	tY = float64(1)
	goto lW
dQ:
	acn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = acn
	aco = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aco
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if 1 < uint64(p9+-1) {
		goto l0
	}
	t1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	t2 = float64(0)
	fm = base.F64_gt(t1, t2) | base.F64_lt(t1, t2)
dS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.F64_convert_i32_s(fm)
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if 1 < uint64(qa+-1) {
		goto l1
	}
	ho = float64(0)
	t3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_gt(t3, ho)|base.F64_lt(t3, ho) == 1 {
		goto dT
	}
	b8 = 195
	d3 = ho
b2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = b8
	qc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1122]))) = qc
	qd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1123]))) = qd
	act = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1124]))) = act
	acu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1125]))) = acu
	acv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1126]))) = acv
	acw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127]))) = acw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1128]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1129]))) = qc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1130]))) = qd
	acx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1131]))) = acx
	Fn445(m, b+13136, l1, b+6544, b+6528, b+6512, b+6496)
	a = m.M
	ER = m.ExcPending
	if ER != 0 {
		goto a
	}
	acy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = acy
	acz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = acz
	goto lZ
lY:
	if base.B2i32(p7 == 0) != 0 {
		fl = 0
		goto dR
	}
	ace = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1132]))) = ace
	acf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1133]))) = acf
	EI = Fn3682(m, b+6656)
	a = m.M
	fl = EI
	goto dR
l0:
	if base.B2i32(p9 == 0) != 0 {
		fm = 0
		goto dS
	}
	acp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1134]))) = acp
	acq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1135]))) = acq
	EK = Fn3682(m, b+6576)
	a = m.M
	fm = EK
	goto dS
dT:
	ku = int32(*(*uint8)(unsafe.Add(a, _consts[1136])))
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(ku<<1)+uint32(_consts[1137]))))
	fn = ku * 12
	c5 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1138])))
	EM = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1139])))
	if uint32(EM) <= uint32(c5) {
		goto l2
	}
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1138]))) = c5 + kv
	EN = *(*int32)(unsafe.Add(a, _consts[1140]))
	EO = 72
	*(*uint8)(unsafe.Add(a, uint32(EN+int32(uint32(c5)>>4)))) = uint8(EO)
	bS = c5
l3:
	EQ = 0
	kw = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = kw + bS
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = EQ
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = 4
	kx = bS + 16
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = kx
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	base.MemoryFill(m, kw+kx, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+bS))) = 0
	b8 = 72
	d3 = base.F64_convert_i32_u(bS)
	goto b2
l1:
	qb = 195
	t4 = float64(0)
	if qa == 0 {
		b8 = qb
		d3 = t4
		goto b2
	}
	acr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1141]))) = acr
	acs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142]))) = acs
	EL = Fn3682(m, b+6560)
	a = m.M
	if EL == 0 {
		b8 = qb
		d3 = t4
		goto b2
	}
	goto dT
l2:
	EP = Fn3698(m, kv, 72)
	a = m.M
	bS = EP
	goto l3
eW:
	E1 = int32(*(*uint16)(unsafe.Add(a, uint32(kz))))
	E2 = 0
	E3 = *(*int32)(unsafe.Add(a, _consts[0]))
	E4 = *(*int32)(unsafe.Add(a, _consts[68]))
	E5 = *(*int32)(unsafe.Add(a, uint32(E3+E4+c7*24)+8))
	kB = 0
	fo = E5 + 8
	fp = bT
	c9 = c7
	fq = E1
	goto eX
eY:
	fr = c + kB
	kC = c + fp
	kD = 0
	E7 = *(*int32)(unsafe.Add(a, _consts[72]))
	at = kD
	da = fo
	X = 0
	fs = kD
l4:
	if c9 != 65536 {
		goto l5
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if uint32(E8) <= uint32(at) {
		goto b3
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	if uint32(E9) <= uint32(at) {
		goto b3
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	bq = *(*int64)(unsafe.Add(a, uint32(c+(fs+Fa))))
	if bq == 0 {
		goto b3
	}
	if 18444492273895866367 < uint64(bq) {
		goto l6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bq
b4:
	acL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = acL
	acM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = acM
l7:
	Fd = int32(*(*uint16)(unsafe.Add(a, uint32(kC)+6)))
	if c9 == Fd {
		goto aq
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if Fe != 7 {
		goto l8
	}
	Ff = *(*int32)(unsafe.Add(a, _consts[71]))
	if Ff == E6 {
		goto aq
	}
l8:
	acN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = acN
	acO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = acP
	acQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = acQ
	Fn1878(m, b+11616, b+3584, b+3568)
	a = m.M
	Fg = m.ExcPending
	if Fg != 0 {
		goto a
	}
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143])))
	if 1 < uint64(qj+-1) {
		goto l9
	}
	t5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144])))
	t6 = float64(0)
	if base.F64_gt(t5, t6)|base.F64_lt(t5, t6) == 1 {
		goto aq
	}
	Z = X
y:
	kM = da + 12
	kN = at + 1
	if fq != kN {
		at = kN
		da = kM
		X = Z
		fs = fs + 8
		goto l4
	}
	kO = kM
	qt = Z
	goto eZ
b3:
	qi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = qi
	goto b4
l5:
	ft = c + da
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(ft+8))))
	if Fb&4 == 0 {
		Z = X
		goto y
	}
	qh = int64(*(*uint8)(unsafe.Add(a, uint32(ft+9))))
	if qh == 5 {
		Z = X
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = qh
	Fc = *(*int32)(unsafe.Add(a, uint32(ft+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(Fc)
	goto l7
l6:
	if bq&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bq)), float64(2.251799813685248e+15))
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bq))
	goto b4
aq:
	acT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = acT
	acU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = acU
	fu = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fu == 72 {
		goto ma
	}
	if fu != 7 {
		goto mb
	}
	aoX = *(*float64)(unsafe.Add(a, uint32(l4)))
	if fp != base.I32_trunc_sat_f64_u(aoX) {
		goto z
	}
	Fi = int32(*(*uint16)(unsafe.Add(a, uint32(kC)+6)))
	if c9 != Fi {
		goto z
	}
	fv = c + da
	Fj = *(*int32)(unsafe.Add(a, uint32(fv+4)))
	aoY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if Fj != base.I32_trunc_sat_f64_u(aoY) {
		goto z
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	Fl = int32(*(*uint8)(unsafe.Add(a, uint32(fv+9))))
	if Fk != Fl {
		goto z
	}
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(fv+8))))
	if Fm&1 != 0 {
		goto z
	}
	acV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = acV
	acW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = acW
	Fn = m.G0
	z = Fn - 48
	m.G0 = z
	kE = *(*int32)(unsafe.Add(a, _consts[0]))
	aoZ = *(*float64)(unsafe.Add(a, uint32(b+3488)))
	kF = kE + base.I32_trunc_sat_f64_u(aoZ)
	Fo = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	fw = kE + Fo
	Fp = int32(*(*uint16)(unsafe.Add(a, uint32(kF)+6)))
	if Fp != 0 {
		goto mc
	}
	kG = fw + at*20
	t7 = *(*float64)(unsafe.Add(a, uint32(kG)+8))
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(kG)+17)))
	if b9 != 58 {
		goto md
	}
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = b9
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = t7
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = b9
	qk = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = qk
	*(*int64)(unsafe.Add(a, uint32(z))) = qk
	Fn3786(m, z+32, z)
	a = m.M
	acX = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = acX
	acY = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = acY
dU:
	m.G0 = z + 48
	ac0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ac0
	ac1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ac1
me:
	adu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = adu
	adv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = adv
	adw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = adw
	adx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = adx
	ady = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ady
	adz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = adz
	Fn3808(m, b+13152, b+3408, 84000, 1683368)
	a = m.M
	Fx = m.ExcPending
	if Fx != 0 {
		goto a
	}
	adA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = adA
	adB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = adB
	adC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = adC
	adD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = adD
	adE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = adE
	adF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = adF
	Fn2465(m, b+13136, b+3392, b+3376, b+3360)
	a = m.M
	Fy = m.ExcPending
	if Fy != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dH
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dH
	if 1 < uint64(dH+-1) {
		goto mf
	}
	t8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	t9 = float64(0)
	if base.F64_gt(t8, t9)|base.F64_lt(t8, t9) == 1 {
		goto dV
	}
b5:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = g6
	adI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = adI
	if 1 < uint64(g6+-1) {
		goto mg
	}
	ub = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	uc = float64(0)
	if base.F64_gt(ub, uc)|base.F64_lt(ub, uc) == 1 {
		goto dW
	}
b6:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g8
	adW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = adW
	if 1 < uint64(g8+-1) {
		goto mh
	}
	uf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	ug = float64(0)
	if base.F64_gt(uf, ug)|base.F64_lt(uf, ug) == 1 {
		goto dX
	}
	Z = X
	goto y
l9:
	if qj == 0 {
		Z = X
		goto y
	}
	acR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = acR
	acS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = acS
	Fh = Fn3682(m, b+3552)
	a = m.M
	if Fh == 0 {
		Z = X
		goto y
	}
	goto aq
ar:
	ads = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ads
	adt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = adt
	goto me
as:
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qm
	adm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = adm
	if base.I32_wrap_i64(qm) != 0 {
		goto mi
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145]))) = base.F64_convert_i32_u(kJ)
	qn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1146]))) = qn
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = qn
	adn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = adn
	Fn2158(m, b+13136, b+3504, aV)
	a = m.M
	Fw = m.ExcPending
	if Fw != 0 {
		goto a
	}
	ado = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ado
	adp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = adp
mi:
	adq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = adq
	adr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = adr
	goto ar
b7:
	ql = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ql
	goto as
z:
	adg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = adg
	adh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = adh
	adi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = adi
	adj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = adj
	Fn2472(m, b+13136, b+3472, b+3456)
	a = m.M
	Fv = m.ExcPending
	if Fv != 0 {
		goto a
	}
	adk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = adk
	adl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = adl
	goto ar
mb:
	if fu&-129 != 67 {
		goto z
	}
	ac9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if ac9 != 1 {
		goto z
	}
	ada = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ada
	adb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = adb
	adc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = adc
	add = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = add
	Fn1680(m, b+13136, b+3440, b+3424)
	a = m.M
	Fu = m.ExcPending
	if Fu != 0 {
		goto a
	}
	ade = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ade
	adf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = adf
	goto ar
ma:
	ac2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if ac2 != 1 {
		goto z
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if base.F64_gt(cr, float64(-1)) == 0 {
		goto dY
	}
	if base.F64_lt(cr, float64(4.294967296e+09)) == 0 {
		goto dY
	}
	aV = base.I32_trunc_sat_f64_u(cr)
mj:
	if 2147483646 < uint32(aV) {
		goto dZ
	}
	if base.F64_ne(cr, base.F64_convert_i32_u(aV)) != 0 {
		goto dZ
	}
	ao1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	kJ = base.I32_trunc_sat_f64_u(ao1)
	fx = c + kJ
	Fq = *(*int32)(unsafe.Add(a, uint32(fx)))
	if uint32(Fq) <= uint32(aV) {
		goto b7
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	if uint32(Fr) <= uint32(aV) {
		goto b7
	}
	Fs = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	br = *(*int64)(unsafe.Add(a, uint32(c+Fs+aV<<3)))
	if br == 0 {
		goto b7
	}
	if 18444492273895866367 < uint64(br) {
		goto mk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = br
	goto as
mc:
	kH = at << 3
	acZ = int64(*(*uint8)(unsafe.Add(a, uint32(fw+at+kH&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = acZ
	ao0 = *(*float64)(unsafe.Add(a, uint32(fw+kH+at&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ao0
	goto dU
md:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = t7
	goto dU
dY:
	if base.F64_gt(cr, float64(0)) != 0 {
		goto ml
	}
	kI = 0
mm:
	aV = kI
	goto mj
ml:
	kI = -1
	goto mm
dZ:
	ac3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ac3
	ac4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ac4
	ac5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ac5
	ac6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ac6
	Fn2472(m, b+13136, b+3536, b+3520)
	a = m.M
	Ft = m.ExcPending
	if Ft != 0 {
		goto a
	}
	ac7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac7
	ac8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ac8
	goto ar
mk:
	if br&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(br)), float64(2.251799813685248e+15))
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(br)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(br))
	goto as
dV:
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if base.B2i32(qp == 0) == 0 {
		goto mn
	}
	ua = float64(0)
mo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ua
	goto b5
mf:
	if dH == 0 {
		goto b5
	}
	adG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = adG
	adH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = adH
	Fz = Fn3682(m, b+3344)
	a = m.M
	if Fz == 0 {
		goto b5
	}
	goto dV
mn:
	ao2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	ua = base.F64_convert_i32_u(base.B2i32(qp != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ao2) != 0))
	goto mo
dW:
	adL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = adL
	adM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = adM
	adN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = adN
	adO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = adO
	Fn3808(m, b+13136, b+3312, 84000, 1683440)
	a = m.M
	FB = m.ExcPending
	if FB != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = qq
	adP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = adP
	adQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = adQ
	adR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = adR
	adS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = adS
	Fn2465(m, b+13136, b+3296, b+3280, b+3264)
	a = m.M
	FC = m.ExcPending
	if FC != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g7
	adT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = adT
	if 1 < uint64(g7+-1) {
		goto mp
	}
	ud = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	ue = float64(0)
	fy = base.F64_gt(ud, ue) | base.F64_lt(ud, ue) ^ 1
d0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(fy)
	goto b6
mg:
	if g6 == 0 {
		goto b6
	}
	adJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = adJ
	adK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = adK
	FA = Fn3682(m, b+3328)
	a = m.M
	if FA == 0 {
		goto b6
	}
	goto dW
mp:
	if base.B2i32(g7 == 0) != 0 {
		fy = 1
		goto d0
	}
	adU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = adU
	adV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = adV
	FD = Fn3682(m, b+3248)
	a = m.M
	fy = base.B2i32(FD == 0)
	goto d0
dX:
	if X == 6 {
		goto mq
	}
	FF = 0
	kK = Fn3676(m, FF, 6)
	a = m.M
	FG = *(*int32)(unsafe.Add(a, _consts[0]))
	kL = kK + FG
	*(*int32)(unsafe.Add(a, uint32(kL)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(kL))) = E7 + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(kK)
mq:
	adZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = adZ
	ad0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ad0
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1147]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1148]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1149]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1150]))) = Y
	qs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1151]))) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1152]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = Y
	ad1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ad1
	ad2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ad2
	ad3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ad3
	ad4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ad4
	ad5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ad5
	ad6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ad6
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = qs
	ad7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ad7
	ad8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ad8
	ad9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ad9
	aea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aea
	Fn1311(m, b+13136, b+3216, l1, b+3200, b+3184, b+3168, b+3152, b+3136, b+3120, b+3104, b+3088)
	a = m.M
	FH = m.ExcPending
	if FH != 0 {
		goto a
	}
	aeb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aeb
	aec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aec
	Z = 6
	goto y
mh:
	if g8 == 0 {
		Z = X
		goto y
	}
	adX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = adX
	adY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = adY
	FE = Fn3682(m, b+3232)
	a = m.M
	if FE == 0 {
		Z = X
		goto y
	}
	goto dX
e0:
	FQ = int32(*(*uint16)(unsafe.Add(a, uint32(kP))))
	FR = 0
	FS = *(*int32)(unsafe.Add(a, _consts[0]))
	FT = *(*int32)(unsafe.Add(a, _consts[68]))
	FU = *(*int32)(unsafe.Add(a, uint32(FS+FT+db*24)+8))
	kQ = FU + 8
	fz = bU
	fA = FQ
	dd = db
	goto e1
aN:
	qw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = qw
	goto aO
e3:
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(au+-1))))
	if F1&4 == 0 {
		R = L
		goto k
	}
	qv = int64(*(*uint8)(unsafe.Add(a, uint32(au))))
	if qv == 5 {
		R = L
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = qv
	F2 = *(*int32)(unsafe.Add(a, uint32(au+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(F2)
	goto e5
e4:
	if bs&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bs)), float64(2.251799813685248e+15))
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bs)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bs))
	goto aO
L:
	aes = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aes
	aet = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aet
	fD = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fD == 72 {
		goto mr
	}
	if fD != 7 {
		goto ms
	}
	ao6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if fz != base.I32_trunc_sat_f64_u(ao6) {
		goto A
	}
	F8 = int32(*(*uint16)(unsafe.Add(a, uint32(kR)+6)))
	if dd != F8 {
		goto A
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(au+-5)))
	ao7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if F9 != base.I32_trunc_sat_f64_u(ao7) {
		goto A
	}
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if Ga != Gb {
		goto A
	}
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(au+-1))))
	if Gc&1 != 0 {
		goto A
	}
	aeu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = aeu
	aev = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aev
	Gd = m.G0
	A = Gd - 48
	m.G0 = A
	kS = *(*int32)(unsafe.Add(a, _consts[0]))
	ao8 = *(*float64)(unsafe.Add(a, uint32(b+2944)))
	kT = kS + base.I32_trunc_sat_f64_u(ao8)
	Ge = *(*int32)(unsafe.Add(a, uint32(kT)+12))
	fE = kS + Ge
	Gf = int32(*(*uint16)(unsafe.Add(a, uint32(kT)+6)))
	if Gf != 0 {
		goto mt
	}
	kU = fE + av*20
	uj = *(*float64)(unsafe.Add(a, uint32(kU)+8))
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(kU)+17)))
	if ca != 58 {
		goto mu
	}
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = ca
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = uj
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = ca
	qy = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = qy
	*(*int64)(unsafe.Add(a, uint32(A))) = qy
	Fn3786(m, A+32, A)
	a = m.M
	aew = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aew
	aex = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aex
d1:
	m.G0 = A + 48
	aez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aez
	aeA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aeA
mv:
	ae3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ae3
	ae4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae4
	kY = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if kY != 72 {
		goto mw
	}
	ae5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if ae5 != 1 {
		goto b8
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.F64_gt(ct, float64(-1)) == 0 {
		goto d2
	}
	if base.F64_lt(ct, float64(4.294967296e+09)) == 0 {
		goto d2
	}
	aX = base.I32_trunc_sat_f64_u(ct)
mx:
	if 2147483646 < uint32(aX) {
		goto d3
	}
	if base.F64_ne(ct, base.F64_convert_i32_u(aX)) != 0 {
		goto d3
	}
	apb = *(*float64)(unsafe.Add(a, uint32(l4)))
	k0 = base.I32_trunc_sat_f64_u(apb)
	fG = c + k0
	Gn = *(*int32)(unsafe.Add(a, uint32(fG)))
	if uint32(Gn) <= uint32(aX) {
		goto b9
	}
	Go = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	if uint32(Go) <= uint32(aX) {
		goto b9
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	bu = *(*int64)(unsafe.Add(a, uint32(c+Gp+aX<<3)))
	if bu == 0 {
		goto b9
	}
	if 18444492273895866367 < uint64(bu) {
		goto my
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bu
ca:
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qD
	afp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = afp
	if base.I32_wrap_i64(qD) != 0 {
		goto mz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153]))) = base.F64_convert_i32_u(k0)
	qE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154]))) = qE
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = qE
	afq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = afq
	Fn2158(m, b+13136, b+2768, aX)
	a = m.M
	Gt = m.ExcPending
	if Gt != 0 {
		goto a
	}
	afr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = afr
	afs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = afs
mz:
	aft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aft
	afu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = afu
cb:
	afv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = afv
	afw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = afw
	afx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = afx
	afy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = afy
	afz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = afz
	afA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = afA
	Fn3808(m, b+13136, b+2752, 84000, 1683512)
	a = m.M
	Gu = m.ExcPending
	if Gu != 0 {
		goto a
	}
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = qF
	afB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = afB
	afC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = afC
	afD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = afD
	afE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = afE
	Fn2465(m, b+13136, b+2736, b+2720, b+2704)
	a = m.M
	Gv = m.ExcPending
	if Gv != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dI
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dI
	if 1 < uint64(dI+-1) {
		goto mA
	}
	uk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	ul = float64(0)
	if base.F64_gt(uk, ul)|base.F64_lt(uk, ul) == 1 {
		goto d4
	}
cc:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g9
	afL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = afL
	if 1 < uint64(g9+-1) {
		goto mB
	}
	uo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	up = float64(0)
	if base.F64_gt(uo, up)|base.F64_lt(uo, up) == 1 {
		goto d5
	}
cd:
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if 1 < uint64(qM+-1) {
		goto mC
	}
	us = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	ut = float64(0)
	if base.F64_gt(us, ut)|base.F64_lt(us, ut) == 1 {
		goto d6
	}
	R = L
	goto k
e7:
	if qx == 0 {
		R = L
		goto k
	}
	aeq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aeq
	aer = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aer
	F7 = Fn3682(m, b+3008)
	a = m.M
	if F7 == 0 {
		R = L
		goto k
	}
	goto L
at:
	ae1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ae1
	ae2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ae2
	goto mv
au:
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qA
	aeV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aeV
	if base.I32_wrap_i64(qA) != 0 {
		goto mD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155]))) = base.F64_convert_i32_u(kX)
	qB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1156]))) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = qB
	aeW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aeW
	Fn2158(m, b+13136, b+2960, aW)
	a = m.M
	Gm = m.ExcPending
	if Gm != 0 {
		goto a
	}
	aeX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aeX
	aeY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aeY
mD:
	aeZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aeZ
	ae0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ae0
	goto at
ce:
	qz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = qz
	goto au
A:
	aeP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aeP
	aeQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aeQ
	aeR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aeR
	aeS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aeS
	Fn2472(m, b+13136, b+2928, b+2912)
	a = m.M
	Gl = m.ExcPending
	if Gl != 0 {
		goto a
	}
	aeT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aeT
	aeU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aeU
	goto at
ms:
	if fD&-129 != 67 {
		goto A
	}
	aeI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if aeI != 1 {
		goto A
	}
	aeJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aeJ
	aeK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aeK
	aeL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aeL
	aeM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aeM
	Fn1680(m, b+13136, b+2896, b+2880)
	a = m.M
	Gk = m.ExcPending
	if Gk != 0 {
		goto a
	}
	aeN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aeN
	aeO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aeO
	goto at
mr:
	aeB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if aeB != 1 {
		goto A
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if base.F64_gt(cs, float64(-1)) == 0 {
		goto d7
	}
	if base.F64_lt(cs, float64(4.294967296e+09)) == 0 {
		goto d7
	}
	aW = base.I32_trunc_sat_f64_u(cs)
mE:
	if 2147483646 < uint32(aW) {
		goto d8
	}
	if base.F64_ne(cs, base.F64_convert_i32_u(aW)) != 0 {
		goto d8
	}
	apa = *(*float64)(unsafe.Add(a, uint32(l5)))
	kX = base.I32_trunc_sat_f64_u(apa)
	fF = c + kX
	Gg = *(*int32)(unsafe.Add(a, uint32(fF)))
	if uint32(Gg) <= uint32(aW) {
		goto ce
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	if uint32(Gh) <= uint32(aW) {
		goto ce
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	bt = *(*int64)(unsafe.Add(a, uint32(c+Gi+aW<<3)))
	if bt == 0 {
		goto ce
	}
	if 18444492273895866367 < uint64(bt) {
		goto mF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bt
	goto au
mt:
	kV = av << 3
	aey = int64(*(*uint8)(unsafe.Add(a, uint32(fE+av+kV&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aey
	ao9 = *(*float64)(unsafe.Add(a, uint32(fE+kV+av&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ao9
	goto d1
mu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = uj
	goto d1
d7:
	if base.F64_gt(cs, float64(0)) != 0 {
		goto mG
	}
	kW = 0
mH:
	aW = kW
	goto mE
mG:
	kW = -1
	goto mH
d8:
	aeC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aeC
	aeD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aeD
	aeE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aeE
	aeF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aeF
	Fn2472(m, b+13136, b+2992, b+2976)
	a = m.M
	Gj = m.ExcPending
	if Gj != 0 {
		goto a
	}
	aeG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aeG
	aeH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aeH
	goto at
mF:
	if bt&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bt)), float64(2.251799813685248e+15))
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bt)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bt))
	goto au
b9:
	qC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = qC
	goto ca
b8:
	afj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = afj
	afk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = afk
	afl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = afl
	afm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = afm
	Fn2472(m, b+13136, b+2832, b+2816)
	a = m.M
	Gs = m.ExcPending
	if Gs != 0 {
		goto a
	}
	afn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = afn
	afo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = afo
	goto cb
mw:
	if kY&-129 != 67 {
		goto b8
	}
	afc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if afc != 1 {
		goto b8
	}
	afd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = afd
	afe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = afe
	aff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aff
	afg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = afg
	Fn1680(m, b+13136, b+2864, b+2848)
	a = m.M
	Gr = m.ExcPending
	if Gr != 0 {
		goto a
	}
	afh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = afh
	afi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = afi
	goto cb
d2:
	if base.F64_gt(ct, float64(0)) != 0 {
		goto mI
	}
	kZ = 0
mJ:
	aX = kZ
	goto mx
mI:
	kZ = -1
	goto mJ
d3:
	ae6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ae6
	ae7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ae7
	ae8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ae8
	ae9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ae9
	Fn2472(m, b+13136, b+2800, b+2784)
	a = m.M
	Gq = m.ExcPending
	if Gq != 0 {
		goto a
	}
	afa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = afa
	afb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = afb
	goto cb
my:
	if bu&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bu)), float64(2.251799813685248e+15))
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bu)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bu))
	goto ca
d4:
	um = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	un = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if qJ != 1 {
		goto mK
	}
	de = base.B2i32(qI != 1) | base.F64_ne(um, un)
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(de)
	goto cc
mA:
	if dI == 0 {
		goto cc
	}
	afF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = afF
	afG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = afG
	Gw = Fn3682(m, b+2688)
	a = m.M
	if Gw == 0 {
		goto cc
	}
	goto d4
mK:
	k1 = base.I32_wrap_i64(qI)
	k2 = base.I32_wrap_i64(qJ)
	if k2&-129 != 67 {
		goto mL
	}
	if k1&-129 == 67 {
		afH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		*(*int64)(unsafe.Add(a, uint32(b)+2680)) = afH
		afI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		*(*int64)(unsafe.Add(a, uint32(b)+2672)) = afI
		afJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		*(*int64)(unsafe.Add(a, uint32(b)+2656)) = afJ
		afK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		*(*int64)(unsafe.Add(a, uint32(b)+2664)) = afK
		Gx = Fn3789(m, b+2672, b+2656)
		a = m.M
		de = base.B2i32(Gx == 0)
		goto cf
	}
mL:
	if k2 != k1 {
		de = 1
		goto cf
	}
	de = base.B2i32(base.I32_trunc_sat_f64_u(um) != base.I32_trunc_sat_f64_u(un))
	goto cf
d5:
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if base.B2i32(qK == 0) == 0 {
		goto mM
	}
	d4 = float64(0)
mN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = d4
	uq = float64(0)
	if base.F64_gt(d4, uq)|base.F64_lt(d4, uq) != 0 {
		goto mO
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.B2i32(qL == 0) == 0 {
		goto mP
	}
	ur = float64(0)
mQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ur
mO:
	afO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = afO
	afP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = afP
	goto cd
mB:
	if g9 == 0 {
		goto cd
	}
	afM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = afM
	afN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = afN
	Gy = Fn3682(m, b+2640)
	a = m.M
	if Gy == 0 {
		goto cd
	}
	goto d5
mM:
	apc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	d4 = base.F64_convert_i32_u(base.B2i32(qK != 7) | base.B2i32(base.I32_trunc_sat_f64_u(apc) != 0))
	goto mN
mP:
	apd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	ur = base.F64_convert_i32_u(base.B2i32(qL != 7) | base.B2i32(base.I32_trunc_sat_f64_u(apd) != 0))
	goto mQ
d6:
	afS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = afS
	afT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = afT
	GA = Fn3788(m, b+2608, 91744, 8)
	a = m.M
	if GA != 0 {
		goto mR
	}
	afU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = afU
	afV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = afV
	GB = Fn3788(m, b+2592, 119664, 23)
	a = m.M
	if GB == 0 {
		goto mS
	}
mR:
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if qN == 0 {
		R = L
		goto k
	}
	if qN != 7 {
		goto mT
	}
	ape = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if base.I32_trunc_sat_f64_u(ape) == 0 {
		R = L
		goto k
	}
mT:
	fH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fH < 6 {
		goto cg
	}
	apf = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(fH == 7)&base.B2i32(base.I32_trunc_sat_f64_u(apf) == 0) != 0 {
		goto cg
	}
	if fH|128 == 195 {
		goto cg
	}
	qO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1157]))) = qO
	qP = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1158]))) = qP
	afW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	afX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = qP
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = afX
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = afW
	Fn1766(m, b+13136, b+2576, b+2560)
	a = m.M
	GC = m.ExcPending
	if GC != 0 {
		goto a
	}
	afY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = afY
	afZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = afZ
mU:
	qQ = 4684965994517495808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1159]))) = qQ
	qR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1160]))) = qR
	af2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = af2
	af3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = af3
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = qR
	Fn1711(m, b+13136, b+2544, b+2528)
	a = m.M
	GD = m.ExcPending
	if GD != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qT
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1161]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1162]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1163]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1164]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1165]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1166]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = qS
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = N
	Fn1510(m, b+11456, b+2512, b+2496, b+2480, b+2464)
	a = m.M
	GE = m.ExcPending
	if GE != 0 {
		goto a
	}
	af4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = af4
	af5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = af5
	Fn3694(m, b+2448)
	a = m.M
	GF = m.ExcPending
	if GF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
mC:
	if qM == 0 {
		R = L
		goto k
	}
	afQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = afQ
	afR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = afR
	Gz = Fn3682(m, b+2624)
	a = m.M
	if Gz == 0 {
		R = L
		goto k
	}
	goto d6
mS:
	if L == 6 {
		goto mV
	}
	GG = 0
	k3 = Fn3676(m, GG, 6)
	a = m.M
	GH = *(*int32)(unsafe.Add(a, _consts[0]))
	k4 = k3 + GH
	*(*int32)(unsafe.Add(a, uint32(k4)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(k4))) = FX + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(k3)
mV:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1169]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1170]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1171]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1172]))) = aG
	af6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = af6
	af7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = af7
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aG
	af8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = af8
	af9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = af9
	aga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aga
	agb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = agb
	agc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = agc
	agd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = agd
	age = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = age
	agf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = agf
	agg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = agg
	agh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = agh
	agi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = agi
	agj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = agj
	Fn1311(m, b+13136, b+2432, l1, b+2416, b+2400, b+2384, b+2368, b+2352, b+2336, b+2320, b+2304)
	a = m.M
	GI = m.ExcPending
	if GI != 0 {
		goto a
	}
	R = 6
	goto k
cg:
	af0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = af0
	af1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = af1
	goto mU
cL:
	qV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = qV
	ago = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ago
	k8 = 0
	if base.I32_wrap_i64(qV) != 7 {
		dg = k8
		goto ch
	}
	apg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bV = base.I32_trunc_sat_f64_u(apg)
	k9 = h + bV
	df = int32(*(*uint16)(unsafe.Add(a, uint32(k9)+6)))
	if df == 0 {
		dg = bV
		goto ch
	}
	agp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = agp
	agq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = agq
	GN = Fn1797(m, b+2192)
	a = m.M
	GO = m.ExcPending
	if GO != 0 {
		goto a
	}
	if GN != 0 {
		dg = bV
		goto ch
	}
	GP = 0
	GQ = *(*int32)(unsafe.Add(a, _consts[0]))
	GR = *(*int32)(unsafe.Add(a, _consts[68]))
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(GQ+GR+df*24)+22)))
	if GS == 0 {
		goto mW
	}
	dg = bV
ch:
	agr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = agr
	ags = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ags
	Fn1595(m, b+13136, b+2176)
	a = m.M
	GT = m.ExcPending
	if GT != 0 {
		goto a
	}
	agt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = agt
	agu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = agu
	aph = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	la = base.I32_trunc_sat_f64_u(aph)
	GU = *(*int32)(unsafe.Add(a, uint32(h+la)))
	lb = la
	fI = k8
	fJ = dg
	dh = 65536
	fK = GU
mX:
	G1 = *(*int32)(unsafe.Add(a, _consts[71]))
	if fK == 0 {
		lm = fI
		goto mY
	}
	fL = h + lb
	lc = h + fJ
	ld = 0
	aw = ld
	di = fI
	fM = ld
mZ:
	if dh != 65536 {
		goto m0
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if uint32(G2) <= uint32(aw) {
		goto ci
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	if uint32(G3) <= uint32(aw) {
		goto ci
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	bv = *(*int64)(unsafe.Add(a, uint32(h+(fM+G4))))
	if bv == 0 {
		goto ci
	}
	if 18444492273895866367 < uint64(bv) {
		goto m1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bv
cj:
	agv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = agv
	agw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = agw
m2:
	G7 = int32(*(*uint16)(unsafe.Add(a, uint32(lc)+6)))
	if dh == G7 {
		goto av
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if G8 != 7 {
		goto m3
	}
	G9 = *(*int32)(unsafe.Add(a, _consts[71]))
	if G9 == G1 {
		goto av
	}
m3:
	agx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = agx
	agy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = agy
	agz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = agz
	agA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = agA
	Fn1878(m, b+11344, b+2160, b+2144)
	a = m.M
	Ha = m.ExcPending
	if Ha != 0 {
		goto a
	}
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1173])))
	if 1 < uint64(qY+-1) {
		goto m4
	}
	uw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1174])))
	ux = float64(0)
	if base.F64_gt(uw, ux)|base.F64_lt(uw, ux) == 1 {
		goto av
	}
B:
	lk = di + 12
	ll = aw + 1
	if fK != ll {
		aw = ll
		di = lk
		fM = fM + 8
		goto mZ
	}
	lm = lk
mY:
	q8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = q8
	ahX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ahX
	if base.I32_wrap_i64(q8) != 7 {
		dk = 0
		goto ck
	}
	apo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	bW = base.I32_trunc_sat_f64_u(apo)
	ln = h + bW
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(ln)+6)))
	if dj == 0 {
		dk = bW
		goto ck
	}
	ahY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ahY
	ahZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ahZ
	HB = Fn1797(m, b+1696)
	a = m.M
	HC = m.ExcPending
	if HC != 0 {
		goto a
	}
	if HB != 0 {
		dk = bW
		goto ck
	}
	HD = 0
	HE = *(*int32)(unsafe.Add(a, _consts[0]))
	HF = *(*int32)(unsafe.Add(a, _consts[68]))
	HG = int32(*(*uint8)(unsafe.Add(a, uint32(HE+HF+dj*24)+22)))
	if HG == 0 {
		goto m5
	}
	dk = bW
ck:
	ah0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ah0
	ah1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ah1
	Fn1595(m, b+13136, b+1680)
	a = m.M
	HH = m.ExcPending
	if HH != 0 {
		goto a
	}
	ah2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ah2
	ah3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ah3
	app = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	HI = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(app))))
	lo = lm
	fT = HI
	dl = 65536
	fU = dk
m6:
	HO = *(*int32)(unsafe.Add(a, _consts[71]))
	if fT == 0 {
		goto i
	}
	lp = h + fU
	ax = lo + h + 9
	ay = 0
	fV = h
m7:
	if dl != 65536 {
		goto m8
	}
	apq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	fW = h + base.I32_trunc_sat_f64_u(apq)
	HP = *(*int32)(unsafe.Add(a, uint32(fW)))
	if uint32(HP) <= uint32(ay) {
		goto cl
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	if uint32(HQ) <= uint32(ay) {
		goto cl
	}
	HR = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	bx = *(*int64)(unsafe.Add(a, uint32(fV+HR)))
	if bx == 0 {
		goto cl
	}
	if 18444492273895866367 < uint64(bx) {
		goto m9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bx
cm:
	ah4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ah4
	ah5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ah5
na:
	HU = int32(*(*uint16)(unsafe.Add(a, uint32(lp)+6)))
	if dl == HU {
		goto aw
	}
	HV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if HV != 7 {
		goto nb
	}
	HW = *(*int32)(unsafe.Add(a, _consts[71]))
	if HW == HO {
		goto aw
	}
nb:
	ah6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ah6
	ah7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ah7
	ah8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ah8
	ah9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ah9
	Fn1878(m, b+11296, b+1664, b+1648)
	a = m.M
	HX = m.ExcPending
	if HX != 0 {
		goto a
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1175])))
	if 1 < uint64(rb+-1) {
		goto nc
	}
	uI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1176])))
	uJ = float64(0)
	if base.F64_gt(uI, uJ)|base.F64_lt(uI, uJ) == 1 {
		goto aw
	}
I:
	lC = ay + 1
	if fT != lC {
		ax = ax + 12
		ay = lC
		fV = fV + 8
		goto m7
	}
	goto i
eJ:
	if qU == 0 {
		GK = *(*int32)(unsafe.Add(a, _consts[0]))
		e = GK
		goto p
	}
	agm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = agm
	agn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = agn
	GL = 0
	k7 = *(*int32)(unsafe.Add(a, _consts[0]))
	GM = Fn3682(m, b+2208)
	a = m.M
	if GM == GL {
		e = k7
		goto p
	}
	h = k7
	goto cL
mW:
	GV = int32(*(*uint16)(unsafe.Add(a, uint32(k9))))
	GW = 0
	GX = *(*int32)(unsafe.Add(a, _consts[0]))
	GY = *(*int32)(unsafe.Add(a, _consts[68]))
	GZ = *(*int32)(unsafe.Add(a, uint32(GX+GY+df*24)+8))
	lb = 0
	fI = GZ + 8
	fJ = bV
	dh = df
	fK = GV
	goto mX
ci:
	qX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = qX
	goto cj
m0:
	fN = h + di
	G5 = int32(*(*uint8)(unsafe.Add(a, uint32(fN+8))))
	if G5&4 == 0 {
		goto B
	}
	qW = int64(*(*uint8)(unsafe.Add(a, uint32(fN+9))))
	if qW == 5 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = qW
	G6 = *(*int32)(unsafe.Add(a, uint32(fN+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(G6)
	goto m2
m1:
	if bv&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bv)), float64(2.251799813685248e+15))
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bv)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bv))
	goto cj
av:
	agD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = agD
	agE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = agE
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fO == 72 {
		goto nd
	}
	if fO != 7 {
		goto ne
	}
	api = *(*float64)(unsafe.Add(a, uint32(l4)))
	if fJ != base.I32_trunc_sat_f64_u(api) {
		goto C
	}
	Hc = int32(*(*uint16)(unsafe.Add(a, uint32(lc)+6)))
	if dh != Hc {
		goto C
	}
	fP = h + di
	Hd = *(*int32)(unsafe.Add(a, uint32(fP+4)))
	apj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if Hd != base.I32_trunc_sat_f64_u(apj) {
		goto C
	}
	He = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(fP+9))))
	if He != Hf {
		goto C
	}
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(fP+8))))
	if Hg&1 != 0 {
		goto C
	}
	agF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = agF
	agG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = agG
	Hh = m.G0
	B = Hh - 48
	m.G0 = B
	le = *(*int32)(unsafe.Add(a, _consts[0]))
	apk = *(*float64)(unsafe.Add(a, uint32(b+2064)))
	lf = le + base.I32_trunc_sat_f64_u(apk)
	Hi = *(*int32)(unsafe.Add(a, uint32(lf)+12))
	fQ = le + Hi
	Hj = int32(*(*uint16)(unsafe.Add(a, uint32(lf)+6)))
	if Hj != 0 {
		goto nf
	}
	lg = fQ + aw*20
	uy = *(*float64)(unsafe.Add(a, uint32(lg)+8))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(lg)+17)))
	if cb != 58 {
		goto ng
	}
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cb
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = uy
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = cb
	qZ = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = qZ
	*(*int64)(unsafe.Add(a, uint32(B))) = qZ
	Fn3786(m, B+32, B)
	a = m.M
	agH = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = agH
	agI = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = agI
d9:
	m.G0 = B + 48
	agK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = agK
	agL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = agL
nh:
	ahe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ahe
	ahf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ahf
	ahg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ahg
	ahh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ahh
	ahi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ahi
	ahj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ahj
	Fn3808(m, b+13136, b+1984, 84000, 1683584)
	a = m.M
	Hr = m.ExcPending
	if Hr != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = q3
	ahk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ahk
	ahl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ahl
	ahm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ahm
	ahn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ahn
	Fn2465(m, b+13136, b+1968, b+1952, b+1936)
	a = m.M
	Hs = m.ExcPending
	if Hs != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dJ
	if 1 < uint64(dJ+-1) {
		goto ni
	}
	uz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	uA = float64(0)
	if base.F64_gt(uz, uA)|base.F64_lt(uz, uA) == 1 {
		goto ea
	}
cn:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ha
	ahq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ahq
	if 1 < uint64(ha+-1) {
		goto nj
	}
	uC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	uD = float64(0)
	if base.F64_gt(uC, uD)|base.F64_lt(uC, uD) == 1 {
		goto eb
	}
co:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hc
	ahE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ahE
	if 1 < uint64(hc+-1) {
		goto nk
	}
	uG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	uH = float64(0)
	if base.F64_gt(uG, uH)|base.F64_lt(uG, uH) == 1 {
		goto ec
	}
	goto B
m4:
	if qY == 0 {
		goto B
	}
	agB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = agB
	agC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1174])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = agC
	Hb = Fn3682(m, b+2128)
	a = m.M
	if Hb == 0 {
		goto B
	}
	goto av
ax:
	ahc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ahc
	ahd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ahd
	goto nh
ay:
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = q1
	ag6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ag6
	if base.I32_wrap_i64(q1) != 0 {
		goto nl
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1177]))) = base.F64_convert_i32_u(lj)
	q2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1178]))) = q2
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = q2
	ag7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ag7
	Fn2158(m, b+13136, b+2080, aY)
	a = m.M
	Hq = m.ExcPending
	if Hq != 0 {
		goto a
	}
	ag8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ag8
	ag9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ag9
nl:
	aha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aha
	ahb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ahb
	goto ax
cp:
	q0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = q0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q0
	goto ay
C:
	ag0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ag0
	ag1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ag1
	ag2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ag2
	ag3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ag3
	Fn2472(m, b+13136, b+2048, b+2032)
	a = m.M
	Hp = m.ExcPending
	if Hp != 0 {
		goto a
	}
	ag4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ag4
	ag5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ag5
	goto ax
ne:
	if fO&-129 != 67 {
		goto C
	}
	agT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if agT != 1 {
		goto C
	}
	agU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = agU
	agV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = agV
	agW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = agW
	agX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = agX
	Fn1680(m, b+13136, b+2016, b+2000)
	a = m.M
	Ho = m.ExcPending
	if Ho != 0 {
		goto a
	}
	agY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = agY
	agZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = agZ
	goto ax
nd:
	agM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if agM != 1 {
		goto C
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if base.F64_gt(cu, float64(-1)) == 0 {
		goto ed
	}
	if base.F64_lt(cu, float64(4.294967296e+09)) == 0 {
		goto ed
	}
	aY = base.I32_trunc_sat_f64_u(cu)
nm:
	if 2147483646 < uint32(aY) {
		goto ee
	}
	if base.F64_ne(cu, base.F64_convert_i32_u(aY)) != 0 {
		goto ee
	}
	apm = *(*float64)(unsafe.Add(a, uint32(l4)))
	lj = base.I32_trunc_sat_f64_u(apm)
	fR = h + lj
	Hk = *(*int32)(unsafe.Add(a, uint32(fR)))
	if uint32(Hk) <= uint32(aY) {
		goto cp
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	if uint32(Hl) <= uint32(aY) {
		goto cp
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	bw = *(*int64)(unsafe.Add(a, uint32(h+Hm+aY<<3)))
	if bw == 0 {
		goto cp
	}
	if 18444492273895866367 < uint64(bw) {
		goto nn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bw
	goto ay
nf:
	lh = aw << 3
	agJ = int64(*(*uint8)(unsafe.Add(a, uint32(fQ+aw+lh&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = agJ
	apl = *(*float64)(unsafe.Add(a, uint32(fQ+lh+aw&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = apl
	goto d9
ng:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = uy
	goto d9
ed:
	if base.F64_gt(cu, float64(0)) != 0 {
		goto no
	}
	li = 0
np:
	aY = li
	goto nm
no:
	li = -1
	goto np
ee:
	agN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = agN
	agO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = agO
	agP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = agP
	agQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = agQ
	Fn2472(m, b+13136, b+2112, b+2096)
	a = m.M
	Hn = m.ExcPending
	if Hn != 0 {
		goto a
	}
	agR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = agR
	agS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = agS
	goto ax
nn:
	if bw&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bw)), float64(2.251799813685248e+15))
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bw))
	goto ay
ea:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 2
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	apn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if Hu|base.I32_trunc_sat_f64_u(apn) != 0 {
		goto nq
	}
	uB = float64(0)
nr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = uB
	goto cn
ni:
	if dJ == 0 {
		goto cn
	}
	aho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aho
	ahp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ahp
	Ht = Fn3682(m, b+1920)
	a = m.M
	if Ht == 0 {
		goto cn
	}
	goto ea
nq:
	uB = float64(1)
	goto nr
eb:
	aht = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aht
	ahu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ahu
	ahv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ahv
	ahw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ahw
	Fn3808(m, b+13136, b+1888, 84000, 1683656)
	a = m.M
	Hw = m.ExcPending
	if Hw != 0 {
		goto a
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = q6
	ahx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ahx
	ahy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ahy
	ahz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ahz
	ahA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ahA
	Fn2465(m, b+13136, b+1872, b+1856, b+1840)
	a = m.M
	Hx = m.ExcPending
	if Hx != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hb
	ahB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ahB
	if 1 < uint64(hb+-1) {
		goto ns
	}
	uE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	uF = float64(0)
	fS = base.F64_gt(uE, uF) | base.F64_lt(uE, uF) ^ 1
ef:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(fS)
	goto co
nj:
	if ha == 0 {
		goto co
	}
	ahr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ahr
	ahs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ahs
	Hv = Fn3682(m, b+1904)
	a = m.M
	if Hv == 0 {
		goto co
	}
	goto eb
ns:
	if base.B2i32(hb == 0) != 0 {
		fS = 1
		goto ef
	}
	ahC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ahC
	ahD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ahD
	Hy = Fn3682(m, b+1824)
	a = m.M
	fS = base.B2i32(Hy == 0)
	goto ef
ec:
	ahH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ahH
	ahI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ahI
	ahJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ahJ
	ahK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ahK
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1179]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1180]))) = dK
	ahL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ahL
	ahM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ahM
	ahN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ahN
	ahO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ahO
	ahP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ahP
	ahQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ahQ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dK
	ahR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ahR
	ahS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ahS
	ahT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ahT
	ahU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ahU
	Fn84(m, b+13136, l1, b+1792, b+1776, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	HA = m.ExcPending
	if HA != 0 {
		goto a
	}
	ahV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ahV
	ahW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ahW
	goto B
nk:
	if hc == 0 {
		goto B
	}
	ahF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ahF
	ahG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ahG
	Hz = Fn3682(m, b+1808)
	a = m.M
	if Hz == 0 {
		goto B
	}
	goto ec
m5:
	HJ = int32(*(*uint16)(unsafe.Add(a, uint32(ln))))
	HK = 0
	HL = *(*int32)(unsafe.Add(a, _consts[0]))
	HM = *(*int32)(unsafe.Add(a, _consts[68]))
	HN = *(*int32)(unsafe.Add(a, uint32(HL+HM+dj*24)+8))
	lo = HN + 8
	fT = HJ
	dl = dj
	fU = bW
	goto m6
cl:
	ra = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ra
	goto cm
m8:
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(ax+-1))))
	if HS&4 == 0 {
		goto I
	}
	q9 = int64(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if q9 == 5 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = q9
	HT = *(*int32)(unsafe.Add(a, uint32(ax+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(HT)
	goto na
m9:
	if bx&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bx)), float64(2.251799813685248e+15))
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bx)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bx))
	goto cm
aw:
	aic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aic
	aid = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aid
	fX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fX == 72 {
		goto nt
	}
	if fX != 7 {
		goto nu
	}
	apr = *(*float64)(unsafe.Add(a, uint32(l5)))
	if fU != base.I32_trunc_sat_f64_u(apr) {
		goto D
	}
	HZ = int32(*(*uint16)(unsafe.Add(a, uint32(lp)+6)))
	if dl != HZ {
		goto D
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(ax+-5)))
	aps = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if H0 != base.I32_trunc_sat_f64_u(aps) {
		goto D
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	H2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if H1 != H2 {
		goto D
	}
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+-1))))
	if H3&1 != 0 {
		goto D
	}
	aie = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aie
	aif = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aif
	H4 = m.G0
	C = H4 - 48
	m.G0 = C
	lq = *(*int32)(unsafe.Add(a, _consts[0]))
	apt = *(*float64)(unsafe.Add(a, uint32(b+1568)))
	lr = lq + base.I32_trunc_sat_f64_u(apt)
	H5 = *(*int32)(unsafe.Add(a, uint32(lr)+12))
	fY = lq + H5
	H6 = int32(*(*uint16)(unsafe.Add(a, uint32(lr)+6)))
	if H6 != 0 {
		goto nv
	}
	ls = fY + ay*20
	uK = *(*float64)(unsafe.Add(a, uint32(ls)+8))
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(ls)+17)))
	if cc != 58 {
		goto nw
	}
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cc
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = uK
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = cc
	rc = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = rc
	*(*int64)(unsafe.Add(a, uint32(C))) = rc
	Fn3786(m, C+32, C)
	a = m.M
	aig = *(*int64)(unsafe.Add(a, uint32(C)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aig
	aih = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aih
eg:
	m.G0 = C + 48
	aij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aij
	aik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aik
nx:
	aiN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aiN
	aiO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aiO
	lw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if lw != 72 {
		goto ny
	}
	aiP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if aiP != 1 {
		goto cq
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if base.F64_gt(cw, float64(-1)) == 0 {
		goto eh
	}
	if base.F64_lt(cw, float64(4.294967296e+09)) == 0 {
		goto eh
	}
	a0 = base.I32_trunc_sat_f64_u(cw)
nz:
	if 2147483646 < uint32(a0) {
		goto ei
	}
	if base.F64_ne(cw, base.F64_convert_i32_u(a0)) != 0 {
		goto ei
	}
	apw = *(*float64)(unsafe.Add(a, uint32(l4)))
	ly = base.I32_trunc_sat_f64_u(apw)
	f0 = h + ly
	Ie = *(*int32)(unsafe.Add(a, uint32(f0)))
	if uint32(Ie) <= uint32(a0) {
		goto cr
	}
	If = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	if uint32(If) <= uint32(a0) {
		goto cr
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(h+Ig+a0<<3)))
	if bz == 0 {
		goto cr
	}
	if 18444492273895866367 < uint64(bz) {
		goto nA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bz
cs:
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = rh
	ai9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ai9
	if base.I32_wrap_i64(rh) != 0 {
		goto nB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1181]))) = base.F64_convert_i32_u(ly)
	ri = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1182]))) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ri
	aja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1181])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aja
	Fn2158(m, b+13136, b+1392, a0)
	a = m.M
	Ik = m.ExcPending
	if Ik != 0 {
		goto a
	}
	ajb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ajb
	ajc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ajc
nB:
	ajd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ajd
	aje = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aje
ct:
	ajf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ajf
	ajg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ajg
	ajh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ajh
	aji = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aji
	ajj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ajj
	ajk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ajk
	Fn3808(m, b+13136, b+1376, 84000, 1683728)
	a = m.M
	Il = m.ExcPending
	if Il != 0 {
		goto a
	}
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rk
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = rk
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = rj
	ajl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ajl
	ajm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ajm
	ajn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ajn
	ajo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ajo
	Fn2465(m, b+13136, b+1360, b+1344, b+1328)
	a = m.M
	Im = m.ExcPending
	if Im != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = hd
	ajp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ajp
	if 1 < uint64(hd+-1) {
		goto nC
	}
	uL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	uM = float64(0)
	f1 = base.F64_gt(uL, uM) | base.F64_lt(uL, uM) ^ 1
ej:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	hp = base.F64_convert_i32_u(f1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = hp
	uN = float64(0)
	if base.F64_gt(hp, uN)|base.F64_lt(hp, uN) != 0 {
		goto nD
	}
	uO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	uP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if rm != 1 {
		goto nE
	}
	dm = base.B2i32(rl == 1) & base.F64_eq(uO, uP)
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_s(dm)
nD:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = he
	ajw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ajw
	if 1 < uint64(he+-1) {
		goto nF
	}
	uQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	uR = float64(0)
	if base.F64_gt(uQ, uR)|base.F64_lt(uQ, uR) != 1 {
		goto cv
	}
ek:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hf
	ajB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ajB
	if 1 < uint64(hf+-1) {
		goto nG
	}
	uU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	uV = float64(0)
	if base.F64_gt(uU, uV)|base.F64_lt(uU, uV) != 1 {
		goto cw
	}
	goto I
nc:
	if rb == 0 {
		goto I
	}
	aia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aia
	aib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aib
	HY = Fn3682(m, b+1632)
	a = m.M
	if HY == 0 {
		goto I
	}
	goto aw
az:
	aiL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aiL
	aiM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aiM
	goto nx
aA:
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = re
	aiF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aiF
	if base.I32_wrap_i64(re) != 0 {
		goto nH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1183]))) = base.F64_convert_i32_u(lv)
	rf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1184]))) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = rf
	aiG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1183])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aiG
	Fn2158(m, b+13136, b+1584, aZ)
	a = m.M
	Id = m.ExcPending
	if Id != 0 {
		goto a
	}
	aiH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aiH
	aiI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aiI
nH:
	aiJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aiJ
	aiK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aiK
	goto az
cx:
	rd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = rd
	goto aA
D:
	aiz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aiz
	aiA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aiA
	aiB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aiB
	aiC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aiC
	Fn2472(m, b+13136, b+1552, b+1536)
	a = m.M
	Ic = m.ExcPending
	if Ic != 0 {
		goto a
	}
	aiD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aiD
	aiE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aiE
	goto az
nu:
	if fX&-129 != 67 {
		goto D
	}
	ais = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if ais != 1 {
		goto D
	}
	ait = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ait
	aiu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aiu
	aiv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aiv
	aiw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aiw
	Fn1680(m, b+13136, b+1520, b+1504)
	a = m.M
	Ib = m.ExcPending
	if Ib != 0 {
		goto a
	}
	aix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aix
	aiy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aiy
	goto az
nt:
	ail = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if ail != 1 {
		goto D
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if base.F64_gt(cv, float64(-1)) == 0 {
		goto el
	}
	if base.F64_lt(cv, float64(4.294967296e+09)) == 0 {
		goto el
	}
	aZ = base.I32_trunc_sat_f64_u(cv)
nI:
	if 2147483646 < uint32(aZ) {
		goto em
	}
	if base.F64_ne(cv, base.F64_convert_i32_u(aZ)) != 0 {
		goto em
	}
	apv = *(*float64)(unsafe.Add(a, uint32(l5)))
	lv = base.I32_trunc_sat_f64_u(apv)
	fZ = h + lv
	H7 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if uint32(H7) <= uint32(aZ) {
		goto cx
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	if uint32(H8) <= uint32(aZ) {
		goto cx
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	by = *(*int64)(unsafe.Add(a, uint32(h+H9+aZ<<3)))
	if by == 0 {
		goto cx
	}
	if 18444492273895866367 < uint64(by) {
		goto nJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = by
	goto aA
nv:
	lt = ay << 3
	aii = int64(*(*uint8)(unsafe.Add(a, uint32(fY+ay+lt&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aii
	apu = *(*float64)(unsafe.Add(a, uint32(fY+lt+ay&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = apu
	goto eg
nw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = uK
	goto eg
el:
	if base.F64_gt(cv, float64(0)) != 0 {
		goto nK
	}
	lu = 0
nL:
	aZ = lu
	goto nI
nK:
	lu = -1
	goto nL
em:
	aim = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aim
	ain = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ain
	aio = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aio
	aip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aip
	Fn2472(m, b+13136, b+1616, b+1600)
	a = m.M
	Ia = m.ExcPending
	if Ia != 0 {
		goto a
	}
	aiq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aiq
	air = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = air
	goto az
nJ:
	if by&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(by)), float64(2.251799813685248e+15))
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(by)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(by))
	goto aA
cr:
	rg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = rg
	goto cs
cq:
	ai3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ai3
	ai4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ai4
	ai5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ai5
	ai6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ai6
	Fn2472(m, b+13136, b+1456, b+1440)
	a = m.M
	Ij = m.ExcPending
	if Ij != 0 {
		goto a
	}
	ai7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ai7
	ai8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ai8
	goto ct
ny:
	if lw&-129 != 67 {
		goto cq
	}
	aiW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if aiW != 1 {
		goto cq
	}
	aiX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aiX
	aiY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aiY
	aiZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aiZ
	ai0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ai0
	Fn1680(m, b+13136, b+1488, b+1472)
	a = m.M
	Ii = m.ExcPending
	if Ii != 0 {
		goto a
	}
	ai1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ai1
	ai2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ai2
	goto ct
eh:
	if base.F64_gt(cw, float64(0)) != 0 {
		goto nM
	}
	lx = 0
nN:
	a0 = lx
	goto nz
nM:
	lx = -1
	goto nN
ei:
	aiQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aiQ
	aiR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aiR
	aiS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aiS
	aiT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aiT
	Fn2472(m, b+13136, b+1424, b+1408)
	a = m.M
	Ih = m.ExcPending
	if Ih != 0 {
		goto a
	}
	aiU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aiU
	aiV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aiV
	goto ct
nA:
	if bz&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bz)), float64(2.251799813685248e+15))
		goto cs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bz)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bz))
	goto cs
nC:
	if base.B2i32(hd == 0) != 0 {
		f1 = 1
		goto ej
	}
	ajq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ajq
	ajr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ajr
	In = Fn3682(m, b+1312)
	a = m.M
	f1 = base.B2i32(In == 0)
	goto ej
nE:
	lz = base.I32_wrap_i64(rl)
	lA = base.I32_wrap_i64(rm)
	if lA&-129 != 67 {
		goto nO
	}
	if lz&-129 == 67 {
		ajs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ajs
		ajt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ajt
		aju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aju
		ajv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ajv
		Io = Fn3789(m, b+1296, b+1280)
		a = m.M
		dm = Io
		goto cu
	}
nO:
	if lA != lz {
		dm = 0
		goto cu
	}
	dm = base.B2i32(base.I32_trunc_sat_f64_u(uO) == base.I32_trunc_sat_f64_u(uP))
	goto cu
cv:
	Iq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if Iq == 0 {
		goto nP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 0
en:
	ajz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ajz
	ajA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ajA
	goto ek
nF:
	if he == 0 {
		goto cv
	}
	ajx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ajx
	ajy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ajy
	Ip = Fn3682(m, b+1264)
	a = m.M
	if Ip != 0 {
		goto ek
	}
	goto cv
nP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	apx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	lB = base.I32_trunc_sat_f64_u(apx)
	if lB != 0 {
		goto nQ
	}
	uS = float64(1)
nR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = uS
	if lB != 0 {
		goto en
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	apy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if Ir|base.I32_trunc_sat_f64_u(apy) != 0 {
		goto nS
	}
	uT = float64(1)
nT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = uT
	goto en
nQ:
	uS = float64(0)
	goto nR
nS:
	uT = float64(0)
	goto nT
cw:
	ajE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ajE
	ajF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ajF
	ajG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ajH = *(*int64)(unsafe.Add(a, uint32(l3)))
	ajI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ajI
	ajJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ajJ
	ajK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ajK
	ajL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ajL
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ajH
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ajG
	ajM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ajM
	ajN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ajN
	ajO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ajO
	ajP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ajP
	Fn84(m, b+13136, l1, b+1232, b+1216, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	It = m.ExcPending
	if It != 0 {
		goto a
	}
	ajQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ajQ
	ajR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ajR
	goto I
nG:
	if hf == 0 {
		goto cw
	}
	ajC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ajC
	ajD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ajD
	Is = Fn3682(m, b+1248)
	a = m.M
	if Is != 0 {
		goto I
	}
	goto cw
eK:
	IC = int32(*(*uint16)(unsafe.Add(a, uint32(lE))))
	ID = 0
	IE = *(*int32)(unsafe.Add(a, _consts[0]))
	IF = *(*int32)(unsafe.Add(a, _consts[68]))
	IG = *(*int32)(unsafe.Add(a, uint32(IE+IF+dn*24)+8))
	lG = 0
	f2 = IG + 8
	f3 = bX
	dp = dn
	f4 = IC
	goto eL
eM:
	f5 = e + lG
	lH = e + f3
	lI = 0
	II = *(*int32)(unsafe.Add(a, _consts[72]))
	az = lI
	dq = f2
	f6 = lI
	aa = 0
nU:
	if dp != 65536 {
		goto nV
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	if uint32(IJ) <= uint32(az) {
		goto cy
	}
	IK = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	if uint32(IK) <= uint32(az) {
		goto cy
	}
	IL = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	bA = *(*int64)(unsafe.Add(a, uint32(e+(f6+IL))))
	if bA == 0 {
		goto cy
	}
	if 18444492273895866367 < uint64(bA) {
		goto nW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bA
cz:
	ajZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ajZ
	aj0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aj0
nX:
	IO = int32(*(*uint16)(unsafe.Add(a, uint32(lH)+6)))
	if dp == IO {
		goto aB
	}
	IP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if IP != 7 {
		goto nY
	}
	IQ = *(*int32)(unsafe.Add(a, _consts[71]))
	if IQ == IH {
		goto aB
	}
nY:
	aj1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aj1
	aj2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aj2
	aj3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aj3
	aj4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aj4
	Fn1878(m, b+11248, b+1104, b+1088)
	a = m.M
	IR = m.ExcPending
	if IR != 0 {
		goto a
	}
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1185])))
	if 1 < uint64(rq+-1) {
		goto nZ
	}
	uW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1186])))
	uX = float64(0)
	if base.F64_gt(uW, uX)|base.F64_lt(uW, uX) == 1 {
		goto aB
	}
	ac = aa
E:
	lR = dq + 12
	lS = az + 1
	if f4 != lS {
		az = lS
		dq = lR
		f6 = f6 + 8
		aa = ac
		goto nU
	}
	lT = lR
	rC = ac
	goto eN
cy:
	rp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = rp
	goto cz
nV:
	f7 = e + dq
	IM = int32(*(*uint8)(unsafe.Add(a, uint32(f7+8))))
	if IM&4 == 0 {
		ac = aa
		goto E
	}
	ro = int64(*(*uint8)(unsafe.Add(a, uint32(f7+9))))
	if ro == 5 {
		ac = aa
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ro
	IN = *(*int32)(unsafe.Add(a, uint32(f7+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(IN)
	goto nX
nW:
	if bA&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bA)), float64(2.251799813685248e+15))
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bA))
	goto cz
aB:
	aj7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aj7
	aj8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aj8
	f8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f8 == 72 {
		goto n0
	}
	if f8 != 7 {
		goto n1
	}
	apB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if f3 != base.I32_trunc_sat_f64_u(apB) {
		goto F
	}
	IT = int32(*(*uint16)(unsafe.Add(a, uint32(lH)+6)))
	if dp != IT {
		goto F
	}
	f9 = e + dq
	IU = *(*int32)(unsafe.Add(a, uint32(f9+4)))
	apC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if IU != base.I32_trunc_sat_f64_u(apC) {
		goto F
	}
	IV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	IW = int32(*(*uint8)(unsafe.Add(a, uint32(f9+9))))
	if IV != IW {
		goto F
	}
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(f9+8))))
	if IX&1 != 0 {
		goto F
	}
	aj9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aj9
	aka = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aka
	IY = m.G0
	D = IY - 48
	m.G0 = D
	lJ = *(*int32)(unsafe.Add(a, _consts[0]))
	apD = *(*float64)(unsafe.Add(a, uint32(b+1008)))
	lK = lJ + base.I32_trunc_sat_f64_u(apD)
	IZ = *(*int32)(unsafe.Add(a, uint32(lK)+12))
	ga = lJ + IZ
	I0 = int32(*(*uint16)(unsafe.Add(a, uint32(lK)+6)))
	if I0 != 0 {
		goto n2
	}
	lL = ga + az*20
	uY = *(*float64)(unsafe.Add(a, uint32(lL)+8))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(lL)+17)))
	if cd != 58 {
		goto n3
	}
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cd
	*(*float64)(unsafe.Add(a, uint32(D)+16)) = uY
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = cd
	rr = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = rr
	*(*int64)(unsafe.Add(a, uint32(D))) = rr
	Fn3786(m, D+32, D)
	a = m.M
	akb = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = akb
	akc = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = akc
eo:
	m.G0 = D + 48
	ake = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ake
	akf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = akf
n4:
	akI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = akI
	akJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = akJ
	akK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = akK
	akL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = akL
	akM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = akM
	akN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = akN
	Fn3808(m, b+13136, b+928, 84000, 1683800)
	a = m.M
	I8 = m.ExcPending
	if I8 != 0 {
		goto a
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rw
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = rw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = rv
	akO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = akO
	akP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = akP
	akQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = akQ
	akR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = akR
	Fn2465(m, b+13136, b+912, b+896, b+880)
	a = m.M
	I9 = m.ExcPending
	if I9 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dL
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = rx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = rx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dL
	if 1 < uint64(dL+-1) {
		goto n5
	}
	uZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	u0 = float64(0)
	if base.F64_gt(uZ, u0)|base.F64_lt(uZ, u0) == 1 {
		goto ep
	}
cA:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hg
	akU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = akU
	if 1 < uint64(hg+-1) {
		goto n6
	}
	u2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	u3 = float64(0)
	if base.F64_gt(u2, u3)|base.F64_lt(u2, u3) == 1 {
		goto eq
	}
cB:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hi
	ak8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ak8
	if 1 < uint64(hi+-1) {
		goto n7
	}
	u6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	u7 = float64(0)
	if base.F64_gt(u6, u7)|base.F64_lt(u6, u7) == 1 {
		goto er
	}
	ac = aa
	goto E
nZ:
	if rq == 0 {
		ac = aa
		goto E
	}
	aj5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1185])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aj5
	aj6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aj6
	IS = Fn3682(m, b+1072)
	a = m.M
	if IS == 0 {
		ac = aa
		goto E
	}
	goto aB
aC:
	akG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = akG
	akH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = akH
	goto n4
aD:
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = rt
	akA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = akA
	if base.I32_wrap_i64(rt) != 0 {
		goto n8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1187]))) = base.F64_convert_i32_u(lO)
	ru = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1188]))) = ru
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ru
	akB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = akB
	Fn2158(m, b+13136, b+1024, a1)
	a = m.M
	I7 = m.ExcPending
	if I7 != 0 {
		goto a
	}
	akC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = akC
	akD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = akD
n8:
	akE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = akE
	akF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = akF
	goto aC
cC:
	rs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = rs
	goto aD
F:
	aku = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aku
	akv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = akv
	akw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = akw
	akx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = akx
	Fn2472(m, b+13136, b+992, b+976)
	a = m.M
	I6 = m.ExcPending
	if I6 != 0 {
		goto a
	}
	aky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aky
	akz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = akz
	goto aC
n1:
	if f8&-129 != 67 {
		goto F
	}
	akn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if akn != 1 {
		goto F
	}
	ako = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ako
	akp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = akp
	akq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = akq
	akr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = akr
	Fn1680(m, b+13136, b+960, b+944)
	a = m.M
	I5 = m.ExcPending
	if I5 != 0 {
		goto a
	}
	aks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aks
	akt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = akt
	goto aC
n0:
	akg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if akg != 1 {
		goto F
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if base.F64_gt(cx, float64(-1)) == 0 {
		goto es
	}
	if base.F64_lt(cx, float64(4.294967296e+09)) == 0 {
		goto es
	}
	a1 = base.I32_trunc_sat_f64_u(cx)
n9:
	if 2147483646 < uint32(a1) {
		goto et
	}
	if base.F64_ne(cx, base.F64_convert_i32_u(a1)) != 0 {
		goto et
	}
	apF = *(*float64)(unsafe.Add(a, uint32(l4)))
	lO = base.I32_trunc_sat_f64_u(apF)
	gb = e + lO
	I1 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if uint32(I1) <= uint32(a1) {
		goto cC
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	if uint32(I2) <= uint32(a1) {
		goto cC
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	bB = *(*int64)(unsafe.Add(a, uint32(e+I3+a1<<3)))
	if bB == 0 {
		goto cC
	}
	if 18444492273895866367 < uint64(bB) {
		goto oa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bB
	goto aD
n2:
	lM = az << 3
	akd = int64(*(*uint8)(unsafe.Add(a, uint32(ga+az+lM&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = akd
	apE = *(*float64)(unsafe.Add(a, uint32(ga+lM+az&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = apE
	goto eo
n3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = uY
	goto eo
es:
	if base.F64_gt(cx, float64(0)) != 0 {
		goto ob
	}
	lN = 0
oc:
	a1 = lN
	goto n9
ob:
	lN = -1
	goto oc
et:
	akh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = akh
	aki = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aki
	akj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = akj
	akk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = akk
	Fn2472(m, b+13136, b+1056, b+1040)
	a = m.M
	I4 = m.ExcPending
	if I4 != 0 {
		goto a
	}
	akl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = akl
	akm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = akm
	goto aC
oa:
	if bB&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bB)), float64(2.251799813685248e+15))
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bB))
	goto aD
ep:
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if base.B2i32(ry == 0) == 0 {
		goto od
	}
	u1 = float64(0)
oe:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = u1
	goto cA
n5:
	if dL == 0 {
		goto cA
	}
	akS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = akS
	akT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = akT
	Ja = Fn3682(m, b+864)
	a = m.M
	if Ja == 0 {
		goto cA
	}
	goto ep
od:
	apG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	u1 = base.F64_convert_i32_u(base.B2i32(ry != 7) | base.B2i32(base.I32_trunc_sat_f64_u(apG) != 0))
	goto oe
eq:
	akX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = akX
	akY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = akY
	akZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = akZ
	ak0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ak0
	Fn3808(m, b+13136, b+832, 84000, 1683872)
	a = m.M
	Jc = m.ExcPending
	if Jc != 0 {
		goto a
	}
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = rz
	ak1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ak1
	ak2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak2
	ak3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ak3
	ak4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak4
	Fn2465(m, b+13136, b+816, b+800, b+784)
	a = m.M
	Jd = m.ExcPending
	if Jd != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hh
	ak5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ak5
	if 1 < uint64(hh+-1) {
		goto of
	}
	u4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	u5 = float64(0)
	gc = base.F64_gt(u4, u5) | base.F64_lt(u4, u5) ^ 1
eu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(gc)
	goto cB
n6:
	if hg == 0 {
		goto cB
	}
	akV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = akV
	akW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = akW
	Jb = Fn3682(m, b+848)
	a = m.M
	if Jb == 0 {
		goto cB
	}
	goto eq
of:
	if base.B2i32(hh == 0) != 0 {
		gc = 1
		goto eu
	}
	ak6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak6
	ak7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak7
	Je = Fn3682(m, b+768)
	a = m.M
	gc = base.B2i32(Je == 0)
	goto eu
er:
	if aa == 6 {
		goto og
	}
	Jg = 0
	lP = Fn3676(m, Jg, 6)
	a = m.M
	Jh = *(*int32)(unsafe.Add(a, _consts[0]))
	lQ = lP + Jh
	*(*int32)(unsafe.Add(a, uint32(lQ)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = II + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(lP)
og:
	alb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = alb
	alc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = alc
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1189]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1190]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1191]))) = ab
	rB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ald = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ald
	ale = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ale
	alf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = alf
	alg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = alg
	alh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = alh
	ali = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ali
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rB
	alj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = alj
	alk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = alk
	all = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = all
	alm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = alm
	Fn1311(m, b+13136, b+736, l1, b+720, b+704, b+688, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	Ji = m.ExcPending
	if Ji != 0 {
		goto a
	}
	aln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aln
	alo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = alo
	ac = 6
	goto E
n7:
	if hi == 0 {
		ac = aa
		goto E
	}
	ak9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ak9
	ala = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ala
	Jf = Fn3682(m, b+752)
	a = m.M
	if Jf == 0 {
		ac = aa
		goto E
	}
	goto er
eO:
	Jr = int32(*(*uint16)(unsafe.Add(a, uint32(lU))))
	Js = 0
	Jt = *(*int32)(unsafe.Add(a, _consts[0]))
	Ju = *(*int32)(unsafe.Add(a, _consts[68]))
	Jv = *(*int32)(unsafe.Add(a, uint32(Jt+Ju+dr*24)+8))
	lV = Jv + 8
	gd = Jr
	dt = dr
	ge = bY
	goto eP
aJ:
	rF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = rF
	goto aK
eR:
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(aA+-1))))
	if JC&4 == 0 {
		aI = ae
		goto H
	}
	rE = int64(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if rE == 5 {
		aI = ae
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = rE
	JD = *(*int32)(unsafe.Add(a, uint32(aA+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(JD)
	goto eT
eS:
	if bC&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bC)), float64(2.251799813685248e+15))
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bC))
	goto aK
K:
	alE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = alE
	alF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = alF
	gh = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if gh == 72 {
		goto oh
	}
	if gh != 7 {
		goto oi
	}
	apK = *(*float64)(unsafe.Add(a, uint32(l5)))
	if ge != base.I32_trunc_sat_f64_u(apK) {
		goto G
	}
	JJ = int32(*(*uint16)(unsafe.Add(a, uint32(lW)+6)))
	if dt != JJ {
		goto G
	}
	JK = *(*int32)(unsafe.Add(a, uint32(aA+-5)))
	apL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if JK != base.I32_trunc_sat_f64_u(apL) {
		goto G
	}
	JL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	JM = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if JL != JM {
		goto G
	}
	JN = int32(*(*uint8)(unsafe.Add(a, uint32(aA+-1))))
	if JN&1 != 0 {
		goto G
	}
	alG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = alG
	alH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = alH
	JO = m.G0
	E = JO - 48
	m.G0 = E
	lX = *(*int32)(unsafe.Add(a, _consts[0]))
	apM = *(*float64)(unsafe.Add(a, uint32(b+464)))
	lY = lX + base.I32_trunc_sat_f64_u(apM)
	JP = *(*int32)(unsafe.Add(a, uint32(lY)+12))
	gi = lX + JP
	JQ = int32(*(*uint16)(unsafe.Add(a, uint32(lY)+6)))
	if JQ != 0 {
		goto oj
	}
	lZ = gi + aB*20
	va = *(*float64)(unsafe.Add(a, uint32(lZ)+8))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(lZ)+17)))
	if ce != 58 {
		goto ok
	}
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ce
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = va
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = ce
	rH = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = rH
	*(*int64)(unsafe.Add(a, uint32(E))) = rH
	Fn3786(m, E+32, E)
	a = m.M
	alI = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = alI
	alJ = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = alJ
ev:
	m.G0 = E + 48
	alL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = alL
	alM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = alM
ol:
	amf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = amf
	amg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = amg
	l9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l9 != 72 {
		goto om
	}
	amh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if amh != 1 {
		goto cD
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if base.F64_gt(cz, float64(-1)) == 0 {
		goto ew
	}
	if base.F64_lt(cz, float64(4.294967296e+09)) == 0 {
		goto ew
	}
	a3 = base.I32_trunc_sat_f64_u(cz)
on:
	if 2147483646 < uint32(a3) {
		goto ex
	}
	if base.F64_ne(cz, base.F64_convert_i32_u(a3)) != 0 {
		goto ex
	}
	apP = *(*float64)(unsafe.Add(a, uint32(l4)))
	mb = base.I32_trunc_sat_f64_u(apP)
	gk = e + mb
	JY = *(*int32)(unsafe.Add(a, uint32(gk)))
	if uint32(JY) <= uint32(a3) {
		goto cE
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	if uint32(JZ) <= uint32(a3) {
		goto cE
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	bE = *(*int64)(unsafe.Add(a, uint32(e+J0+a3<<3)))
	if bE == 0 {
		goto cE
	}
	if 18444492273895866367 < uint64(bE) {
		goto oo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bE
cF:
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = rM
	amB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = amB
	if base.I32_wrap_i64(rM) != 0 {
		goto op
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1192]))) = base.F64_convert_i32_u(mb)
	rN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1193]))) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = rN
	amC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1192])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = amC
	Fn2158(m, b+13136, b+288, a3)
	a = m.M
	J4 = m.ExcPending
	if J4 != 0 {
		goto a
	}
	amD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = amD
	amE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = amE
op:
	amF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = amF
	amG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = amG
cG:
	amH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = amH
	amI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = amI
	amJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = amJ
	amK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = amK
	amL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = amL
	amM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = amM
	Fn3808(m, b+13136, b+272, 84000, 1683944)
	a = m.M
	J5 = m.ExcPending
	if J5 != 0 {
		goto a
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = rO
	amN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = amN
	amO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = amO
	amP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = amP
	amQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = amQ
	Fn2465(m, b+13136, b+256, b+240, b+224)
	a = m.M
	J6 = m.ExcPending
	if J6 != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = hj
	amR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = amR
	if 1 < uint64(hj+-1) {
		goto oq
	}
	vb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	vc = float64(0)
	gl = base.F64_gt(vb, vc) | base.F64_lt(vb, vc) ^ 1
ey:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	hq = base.F64_convert_i32_u(gl)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = hq
	vd = float64(0)
	if base.F64_gt(hq, vd)|base.F64_lt(hq, vd) != 0 {
		goto or
	}
	ve = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	vf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if rR != 1 {
		goto os
	}
	du = base.B2i32(rQ == 1) & base.F64_eq(ve, vf)
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_s(du)
or:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hk
	amY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = amY
	if 1 < uint64(hk+-1) {
		goto ot
	}
	vg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	vh = float64(0)
	if base.F64_gt(vg, vh)|base.F64_lt(vg, vh) != 1 {
		goto cI
	}
ez:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hl
	am3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = am3
	if 1 < uint64(hl+-1) {
		goto ou
	}
	vj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	vk = float64(0)
	if base.F64_gt(vj, vk)|base.F64_lt(vj, vk) != 1 {
		goto aE
	}
	aI = ae
	goto H
eV:
	if rG == 0 {
		aI = ae
		goto H
	}
	alC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = alC
	alD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = alD
	JI = Fn3682(m, b+528)
	a = m.M
	if JI == 0 {
		aI = ae
		goto H
	}
	goto K
aF:
	amd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = amd
	ame = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ame
	goto ol
aG:
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = rJ
	al7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = al7
	if base.I32_wrap_i64(rJ) != 0 {
		goto ov
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1194]))) = base.F64_convert_i32_u(l8)
	rK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1195]))) = rK
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rK
	al8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1194])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al8
	Fn2158(m, b+13136, b+480, a2)
	a = m.M
	JX = m.ExcPending
	if JX != 0 {
		goto a
	}
	al9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = al9
	ama = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ama
ov:
	amb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = amb
	amc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = amc
	goto aF
cJ:
	rI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = rI
	goto aG
G:
	al1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al1
	al2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al2
	al3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al3
	al4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al4
	Fn2472(m, b+13136, b+448, b+432)
	a = m.M
	JW = m.ExcPending
	if JW != 0 {
		goto a
	}
	al5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = al5
	al6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = al6
	goto aF
oi:
	if gh&-129 != 67 {
		goto G
	}
	alU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if alU != 1 {
		goto G
	}
	alV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = alV
	alW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = alW
	alX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = alX
	alY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = alY
	Fn1680(m, b+13136, b+416, b+400)
	a = m.M
	JV = m.ExcPending
	if JV != 0 {
		goto a
	}
	alZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = alZ
	al0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = al0
	goto aF
oh:
	alN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if alN != 1 {
		goto G
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if base.F64_gt(cy, float64(-1)) == 0 {
		goto eA
	}
	if base.F64_lt(cy, float64(4.294967296e+09)) == 0 {
		goto eA
	}
	a2 = base.I32_trunc_sat_f64_u(cy)
ow:
	if 2147483646 < uint32(a2) {
		goto eB
	}
	if base.F64_ne(cy, base.F64_convert_i32_u(a2)) != 0 {
		goto eB
	}
	apO = *(*float64)(unsafe.Add(a, uint32(l5)))
	l8 = base.I32_trunc_sat_f64_u(apO)
	gj = e + l8
	JR = *(*int32)(unsafe.Add(a, uint32(gj)))
	if uint32(JR) <= uint32(a2) {
		goto cJ
	}
	JS = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	if uint32(JS) <= uint32(a2) {
		goto cJ
	}
	JT = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	bD = *(*int64)(unsafe.Add(a, uint32(e+JT+a2<<3)))
	if bD == 0 {
		goto cJ
	}
	if 18444492273895866367 < uint64(bD) {
		goto ox
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bD
	goto aG
oj:
	l6 = aB << 3
	alK = int64(*(*uint8)(unsafe.Add(a, uint32(gi+aB+l6&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = alK
	apN = *(*float64)(unsafe.Add(a, uint32(gi+l6+aB&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = apN
	goto ev
ok:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = va
	goto ev
eA:
	if base.F64_gt(cy, float64(0)) != 0 {
		goto oy
	}
	l7 = 0
oz:
	a2 = l7
	goto ow
oy:
	l7 = -1
	goto oz
eB:
	alO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = alO
	alP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = alP
	alQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = alQ
	alR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = alR
	Fn2472(m, b+13136, b+512, b+496)
	a = m.M
	JU = m.ExcPending
	if JU != 0 {
		goto a
	}
	alS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = alS
	alT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = alT
	goto aF
ox:
	if bD&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bD)), float64(2.251799813685248e+15))
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bD))
	goto aG
cE:
	rL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = rL
	goto cF
cD:
	amv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = amv
	amw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = amw
	amx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = amx
	amy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = amy
	Fn2472(m, b+13136, b+352, b+336)
	a = m.M
	J3 = m.ExcPending
	if J3 != 0 {
		goto a
	}
	amz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = amz
	amA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = amA
	goto cG
om:
	if l9&-129 != 67 {
		goto cD
	}
	amo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if amo != 1 {
		goto cD
	}
	amp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = amp
	amq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = amq
	amr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = amr
	ams = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ams
	Fn1680(m, b+13136, b+384, b+368)
	a = m.M
	J2 = m.ExcPending
	if J2 != 0 {
		goto a
	}
	amt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = amt
	amu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = amu
	goto cG
ew:
	if base.F64_gt(cz, float64(0)) != 0 {
		goto oA
	}
	ma = 0
oB:
	a3 = ma
	goto on
oA:
	ma = -1
	goto oB
ex:
	ami = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ami
	amj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = amj
	amk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = amk
	aml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aml
	Fn2472(m, b+13136, b+320, b+304)
	a = m.M
	J1 = m.ExcPending
	if J1 != 0 {
		goto a
	}
	amm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = amm
	amn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = amn
	goto cG
oo:
	if bE&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bE)), float64(2.251799813685248e+15))
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = int64(uint64(bE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bE))
	goto cF
oq:
	if base.B2i32(hj == 0) != 0 {
		gl = 1
		goto ey
	}
	amS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = amS
	amT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = amT
	J7 = Fn3682(m, b+208)
	a = m.M
	gl = base.B2i32(J7 == 0)
	goto ey
os:
	mc = base.I32_wrap_i64(rQ)
	md = base.I32_wrap_i64(rR)
	if md&-129 != 67 {
		goto oC
	}
	if mc&-129 == 67 {
		amU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = amU
		amV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = amV
		amW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = amW
		amX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = amX
		J8 = Fn3789(m, b+192, b+176)
		a = m.M
		du = J8
		goto cH
	}
oC:
	if md != mc {
		du = 0
		goto cH
	}
	du = base.B2i32(base.I32_trunc_sat_f64_u(ve) == base.I32_trunc_sat_f64_u(vf))
	goto cH
cI:
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if rS == 0 {
		goto oD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	apQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	me = base.B2i32(rS == 7) & base.B2i32(base.I32_trunc_sat_f64_u(apQ) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(me)
	if me != 1 {
		goto oE
	}
oD:
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.B2i32(rT == 0) == 0 {
		goto oF
	}
	vi = float64(1)
oG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = vi
oE:
	am1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = am1
	am2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = am2
	goto ez
ot:
	if hk == 0 {
		goto cI
	}
	amZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = amZ
	am0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am0
	J9 = Fn3682(m, b+160)
	a = m.M
	if J9 != 0 {
		goto ez
	}
	goto cI
oF:
	apR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	vi = base.F64_convert_i32_u(base.B2i32(rT == 7) & base.B2i32(base.I32_trunc_sat_f64_u(apR) == 0))
	goto oG
aE:
	if ae == 6 {
		goto oH
	}
	Kb = 0
	mf = Fn3676(m, Kb, 6)
	a = m.M
	Kc = *(*int32)(unsafe.Add(a, _consts[0]))
	mg = mf + Kc
	*(*int32)(unsafe.Add(a, uint32(mg)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(mg))) = Jy + 920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(mf)
oH:
	am6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am6
	am7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am7
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1196]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1197]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1198]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1199]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	am8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am8
	am9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am9
	ana = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ana
	anb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = anb
	anc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = anc
	and = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = and
	ane = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ane
	anf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = anf
	ang = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ang
	anh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = anh
	ani = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ani
	anj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b))) = anj
	Fn1311(m, b+13136, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	Kd = m.ExcPending
	if Kd != 0 {
		goto a
	}
	ank = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ank
	anl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = anl
	aI = 6
	goto H
ou:
	if hl == 0 {
		goto aE
	}
	am4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am4
	am5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am5
	Ka = Fn3682(m, b+144)
	a = m.M
	if Ka != 0 {
		aI = ae
		goto H
	}
	goto aE
	goto aE
}

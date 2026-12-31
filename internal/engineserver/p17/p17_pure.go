package p17

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p16"
	"math"
	"unsafe"
)

func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var eu, b, ev, ew, ex, ey, bu, bv, bw, d, f, e, c, ez, eA, eB int32
	var bx, eC, eD, by, eE, eF, eG, eH, eI, bz, eJ, eK, eL, eM, bA, bB int32
	var az, N, eN, eO, eP, eQ, O, eR, eS, P, bC, bD, bE, t, eT, bF int32
	var eU, eV, i, eW, C, aA, bG, aB, eX, eY, eZ, aC, aD, aE, e0, e1 int32
	var bH, bI, e2, e3, e4, bJ, e5, e6, e7, e8, bK, bL, aF, Q, e9, fa int32
	var fb, fc, R, fd, fe, S, bM, bN, bO, u, ff, bP, fg, fh, j, fi int32
	var D, aG, bQ, aH, fj, fk, fl, aI, aJ, aK, fm, fn, bR, bS, fo, fp int32
	var fq, bT, fr, fs, ft, E, A, fu, k, bU, bV, fv, T, fw, fx, fy int32
	var bW, fz, fA, fB, fC, bX, bY, aL, U, fD, fE, fF, fG, V, fH, fI int32
	var W, bZ, b0, b1, v, fJ, b2, fK, fL, l, fM, F, aM, b3, aN, fN int32
	var fO, fP, aO, aP, aQ, fQ, fR, b4, b5, fS, fT, fU, b6, fV, fW, fX int32
	var fY, fZ, f0, f1, b7, f2, f3, f4, f5, b8, b9, aR, X, f6, f7, f8 int32
	var f9, Y, ga, gb, Z, ca, cb, cc, w, gc, cd, gd, ge, n, gf, G int32
	var aS, ce, aT, gg, gh, gi, aU, aV, aW, gj, gk, cf, cg, gl, gm, gn int32
	var gp, gq, ch, ci, aX, aa, gr, gs, gt, gu, ab, gv, gw, ac, cj, ck int32
	var cl, g, gx, gy, gz, cm, gA, gB, o, gC, H, aY, cn, aZ, gD, gE int32
	var gF, a0, a1, a2, gG, gH, co, cp, gI, gJ, gK, gL, gM, cq, cr, a3 int32
	var ad, gN, gO, gP, gQ, ae, gR, gS, af, cs, ct, cu, x, gT, cv, gU int32
	var gV, p, gW, I, a4, cw, a5, gX, gY, gZ, a6, a7, a8, g0, g1, cx int32
	var cy, g2, g3, g4, g5, cz, cA, a9, ag, g6, g7, g8, g9, ah, ha, hb int32
	var ai, cB, cC, cD, y, hc, cE, hd, he, q, hf, J, ba, cF, bb, hg int32
	var hh, hi, bc, bd, be, hj, hk, cG, cH, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, cI, hB, cJ, cK, bf, aj, hC int32
	var hD, hE, hF, ak, hG, hH, al, cL, cM, cN, cO, z, hI, cP, hJ, hK int32
	var r, hL, K, bg, cQ, bh, hM, hN, hO, bi, bj, bk, hP, hQ, cR, cS int32
	var hR, hS, hT, hU, hV, hW, hX, hY, cT, hZ, cU, cV, bl, am, h0, h1 int32
	var h2, h3, an, h4, h5, ao, cW, cX, cY, cZ, h, h6, h7, c0, h8, h9 int32
	var s, ia, L, bm, c1, bn, ib, ic, id, bo, bp, bq, ie, ig, c2, c3 int32
	var ih, ii int32
	var ij, ik, il, c4, im, in, c5, c6, io, ip, iq, ir, br, is, it, iu int64
	var c7, c8, iv, iw, c9, da, db, ix, dc, iy, iz, iA, dd, de, iB, iC int64
	var df, dg, dh, iD, di, iE, iF, iG, dj, dk, iH, iI, dl, dm, iJ, iK int64
	var iL, iM, dn, do, dp, bs, dq, iN, iO, iP, iQ, iR, dr, ap, aq, ds int64
	var dt, du, iS, iT, dv, dw, dx, iU, dy, iV, iW, iX, dz, dA, iY, iZ int64
	var dB, dC, i0, i1, dD, dE, i2, i3, dF, dG, i4, i5, dH, ar, as, dI int64
	var dJ, dK, i6, i7, dL, dM, dN, i8, dO, i9, ja, jb, jc, jd, je, dP int64
	var dQ, jf, dR, jg, jh, ji, dS, dT, jj, jk, dU, dV, dW, jl, dX, jm int64
	var jn, jo, dY, dZ, d0, jp, d1, jq, jr, js, d2, d3, jt, ju, d4, at int64
	var au, d5, jv, jw, d6, jx, d7, jy, jz, jA, jB, d8, av, aw, d9, ea int64
	var eb, jC, jD, jE, jF, ec, jG, ed, jH, jI, jJ, jK, jL, jM, ee, jN int64
	var jO, jP, jQ, jR, ef, eg, eh, jS, ei, jT, jU, jV, jW, jX, jY, jZ int64
	var j0, j1, ej, j2, j3, j4, j5, j6, j7, ek, el, j8, em, j9, ka, kb int64
	var kc, kd, en, ke, kf, eo, ax, ay, ep int64
	var B, eq, bt, er, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr float64
	var ks, kt, ku, kv, kw, kx, ky, es, kz, kA, kB, kC, kD, et float64
	eu = m.G0
	b = eu - 5968
	m.G0 = b
	if 33030144 <= uint32(b+1840) {
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ev-(b+1840)) < 131073 {
		goto g
	}
	Fn390(m, b+1840)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
g:
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ik
	Fn1867(m, b+1824, b+1296, 94648, 1166880)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = il
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c4
	if c4 == 1 {
		bu = b + 1808
		goto w
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = in
	Fn489(m, b+3920, b+1280)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bu = b + 3920
w:
	B = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
y:
	d = bw & -25
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	kg = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = e + base.I32_trunc_sat_f64_u(kg)
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ez + -2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	default:
	case 11:
		goto G
	}
b:
	jE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jF
	Fn1867(m, b+3920, b+208, 85144, 1167312)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ec
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = 4618441417868443648
	ed = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ed
	if ec != ed {
		goto H
	}
	kv = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.F64_ge(kv, float64(6)) == 0 {
		goto h
	}
e:
	if 33030144 <= uint32(b+3920) {
		goto i
	}
	hz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hz-(b+3920)) < 131073 {
		goto i
	}
	Fn390(m, b+3920)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
i:
	cI = b + 1312
	hB = 4
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[3]))))
	bf = cJ * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	hC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[5])))
	if uint32(hC) <= uint32(aj) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4]))) = aj + cK
	hD = *(*int32)(unsafe.Add(a, _consts[6]))
	hE = 7
	*(*uint8)(unsafe.Add(a, uint32(hD+int32(uint32(aj)>>4)))) = uint8(hE)
	ak = aj
J:
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cI))) = base.F64_convert_i32_u(ak)
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[1]))
	al = hH + ak
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(hB)
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(hG)
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = 65536
	cL = ak + 16
	cM = 2147483647
	if uint32(cL) < uint32(cM) {
		goto K
	}
	cN = cM
L:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cN
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	kx = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	z = cO + base.I32_trunc_sat_f64_u(kx)
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 117507841
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = ef
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 4611686018427387904
	*(*float64)(unsafe.Add(a, uint32(z)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = ef
	hI = 4
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(hI)
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[7])))
	if cP != 0 {
		goto M
	}
	hJ = 0
	hK = m.G0
	r = hK - 32
	m.G0 = r
	hL = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[8])))
	bg = Fn1828(m, K, K)
	a = m.M
	cQ = K << 3
	if cQ == hJ {
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	hM = *(*int32)(unsafe.Add(a, uint32(bh+bg)+4))
	base.MemoryCopy(m, bh+hM, bh+94904, cQ)
N:
	if K < 1 {
		goto O
	}
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = 94904
	bj = hN
	bk = hO
P:
	eg = *(*int64)(unsafe.Add(a, uint32(bk+bi)))
	if eg&-8796093022208 != -1618481116086272 {
		cR = bk
		goto Q
	}
	hP = Fn1837(m, base.I32_wrap_i64(eg))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_convert_i32_u(hP)
	eh = 72
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = eh
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eh
	jS = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = jS
	Fn1834(m, bg, bj, r)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = hQ
Q:
	cS = bj + 1
	if K != cS {
		bi = bi + 8
		bj = cS
		bk = cR
		goto P
	}
O:
	m.G0 = r + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(bg)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ei
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b))) = jV
	Fn721(m, b+3888, b+16, 1058232, b)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
R:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = jX
S:
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kf
c:
	m.G0 = b + 5968
	return
a:
	return
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		bv = 0
		goto T
	}
	eq = float64(4.294967296e+09)
	bt = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), eq)), B)
	if base.F64_lt(bt, float64(0)) != 0 {
		goto U
	}
	er = bt
V:
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(er))
T:
	bw = bv
	goto y
U:
	er = base.F64_add(bt, eq)
	goto V
W:
	eo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eo
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ax
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ay
	ep = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	Fn182(m, l0, b+256, b+240, base.F64_convert_i32_s(d|1), b+224)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto c
X:
	ea = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ea
	eb = 4681241673756311552
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eb
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ea
	hs = Fn1850(m, b+288, b+272)
	a = m.M
	if hs != 0 {
		goto W
	}
	goto b
Y:
	jv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jw
	Fn1867(m, b+3920, b+896, 85144, 1167168)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d6
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = 4611686018427387904
	d7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = d7
	if d6 != d7 {
		goto Z
	}
	ku = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.F64_lt(ku, float64(2)) != 0 {
		goto j
	}
	goto b
aa:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(cd)
	goto c
ab:
	d2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d2
	d3 = 4681242773267939328
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d3
	jt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d2
	hm = Fn1850(m, b+368, b+352)
	a = m.M
	if hm == 0 {
		goto b
	}
	d4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d4
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = at
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = au
	d5 = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	Fn182(m, l0, b+336, b+320, base.F64_convert_i32_s(d), b+304)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto c
ac:
	if 33030144 <= uint32(b+3920) {
		goto k
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g3-(b+3920)) < 131073 {
		goto k
	}
	Fn390(m, b+3920)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
k:
	g5 = 4
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(cz<<1)+uint32(_consts[3]))))
	a9 = cz * 12
	ag = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	g6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[5])))
	if uint32(g6) <= uint32(ag) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4]))) = ag + cA
	g7 = *(*int32)(unsafe.Add(a, _consts[6]))
	g8 = 7
	*(*uint8)(unsafe.Add(a, uint32(g7+int32(uint32(ag)>>4)))) = uint8(g8)
	ah = ag
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ah)
	ha = 0
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = hb + ah
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(g5)
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(ha)
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = 65536
	cB = ah + 16
	cC = 2147483647
	if uint32(cB) < uint32(cC) {
		goto af
	}
	cD = cC
ag:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cD
	kt = *(*float64)(unsafe.Add(a, uint32(l0)))
	y = e + base.I32_trunc_sat_f64_u(kt)
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 117507841
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = dY
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 4618441417868443648
	*(*float64)(unsafe.Add(a, uint32(y)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = dY
	hc = 4
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(hc)
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if cE != 0 {
		goto ah
	}
	hd = 0
	he = m.G0
	q = he - 32
	m.G0 = q
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[8])))
	ba = Fn1828(m, J, J)
	a = m.M
	cF = J << 3
	if cF == hd {
		goto ai
	}
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	hg = *(*int32)(unsafe.Add(a, uint32(bb+ba)+4))
	base.MemoryCopy(m, bb+hg, bb+94904, cF)
ai:
	if J < 1 {
		goto aj
	}
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = 94904
	bd = hh
	be = hi
ak:
	dZ = *(*int64)(unsafe.Add(a, uint32(be+bc)))
	if dZ&-8796093022208 != -1618481116086272 {
		cG = be
		goto al
	}
	hj = Fn1837(m, base.I32_wrap_i64(dZ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_convert_i32_u(hj)
	d0 = 72
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = d0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = d0
	jp = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = jp
	Fn1834(m, ba, bd, q)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = hk
al:
	cH = bd + 1
	if J != cH {
		bc = bc + 8
		bd = cH
		be = cG
		goto ak
	}
aj:
	m.G0 = q + 32
	d1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = d1
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(ba)
	jq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d1
	Fn721(m, b+3888, b+1168, 1058232, b+1152)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto c
am:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(b2)
	goto c
an:
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dS
	dT = 4681246621558636544
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dT
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dS
	gJ = Fn1850(m, b+672, b+656)
	a = m.M
	if gJ == 0 {
		goto b
	}
	if 33030144 <= uint32(b+3920) {
		goto l
	}
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gK-(b+3920)) < 131073 {
		goto l
	}
	Fn390(m, b+3920)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
l:
	gM = 4
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(cq<<1)+uint32(_consts[3]))))
	a3 = cq * 12
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	gN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[5])))
	if uint32(gN) <= uint32(ad) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4]))) = ad + cr
	gO = *(*int32)(unsafe.Add(a, _consts[6]))
	gP = 7
	*(*uint8)(unsafe.Add(a, uint32(gO+int32(uint32(ad)>>4)))) = uint8(gP)
	ae = ad
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ae)
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[1]))
	af = gS + ae
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(gM)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(gR)
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 65536
	cs = ae + 16
	ct = 2147483647
	if uint32(cs) < uint32(ct) {
		goto aq
	}
	cu = ct
ar:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cu
	ks = *(*float64)(unsafe.Add(a, uint32(l0)))
	x = e + base.I32_trunc_sat_f64_u(ks)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 117507841
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = dU
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4617315517961601024
	*(*float64)(unsafe.Add(a, uint32(x)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = dU
	gT = 4
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(gT)
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if cv != 0 {
		goto as
	}
	gU = 0
	gV = m.G0
	p = gV - 32
	m.G0 = p
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[8])))
	a4 = Fn1828(m, I, I)
	a = m.M
	cw = I << 3
	if cw == gU {
		goto at
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	gX = *(*int32)(unsafe.Add(a, uint32(a5+a4)+4))
	base.MemoryCopy(m, a5+gX, a5+94904, cw)
at:
	if I < 1 {
		goto au
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = 94904
	a7 = gY
	a8 = gZ
av:
	dV = *(*int64)(unsafe.Add(a, uint32(a8+a6)))
	if dV&-8796093022208 != -1618481116086272 {
		cx = a8
		goto aw
	}
	g0 = Fn1837(m, base.I32_wrap_i64(dV))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_convert_i32_u(g0)
	dW = 72
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dW
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dW
	jl = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = jl
	Fn1834(m, a4, a7, p)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	cx = g1
aw:
	cy = a7 + 1
	if I != cy {
		a6 = a6 + 8
		a7 = cy
		a8 = cx
		goto av
	}
au:
	m.G0 = p + 32
	dX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dX
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(a4)
	jm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dX
	Fn721(m, b+3888, b+640, 1058232, b+624)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto c
ax:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(bP)
	goto c
ay:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(bF)
	goto c
m:
	je = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	kq = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	if 33030144 <= uint32(b+3920) {
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gn-(b+3920)) < 131073 {
		goto n
	}
	Fn390(m, b+3920)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
n:
	gq = 4
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ch<<1)+uint32(_consts[3]))))
	aX = ch * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	gr = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[5])))
	if uint32(gr) <= uint32(aa) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4]))) = aa + ci
	gs = *(*int32)(unsafe.Add(a, _consts[6]))
	gt = 7
	*(*uint8)(unsafe.Add(a, uint32(gs+int32(uint32(aa)>>4)))) = uint8(gt)
	ab = aa
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ab)
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = gw + ab
	*(*uint16)(unsafe.Add(a, uint32(ac)+2)) = uint16(gq)
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(gv)
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = 65536
	cj = ab + 16
	ck = 2147483647
	if uint32(cj) < uint32(ck) {
		goto aB
	}
	cl = ck
aC:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cl
	kr = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = e + base.I32_trunc_sat_f64_u(kr)
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(gx)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(je)
	gy = 1793
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(gy)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = kq
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4611686018427387904
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	gz = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(gz)
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if cm != 0 {
		goto aD
	}
	gA = 0
	gB = m.G0
	o = gB - 32
	m.G0 = o
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[8])))
	aY = Fn1828(m, H, H)
	a = m.M
	cn = H << 3
	if cn == gA {
		goto aE
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	gD = *(*int32)(unsafe.Add(a, uint32(aZ+aY)+4))
	base.MemoryCopy(m, aZ+gD, aZ+94904, cn)
aE:
	if H < 1 {
		goto aF
	}
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = 94904
	a1 = gE
	a2 = gF
aG:
	dP = *(*int64)(unsafe.Add(a, uint32(a2+a0)))
	if dP&-8796093022208 != -1618481116086272 {
		co = a2
		goto aH
	}
	gG = Fn1837(m, base.I32_wrap_i64(dP))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(gG)
	dQ = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dQ
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dQ
	jf = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = jf
	Fn1834(m, aY, a1, o)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, _consts[1]))
	co = gH
aH:
	cp = a1 + 1
	if H != cp {
		a0 = a0 + 8
		a1 = cp
		a2 = co
		goto aG
	}
aF:
	m.G0 = o + 32
	dR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dR
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(aY)
	jg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dR
	Fn721(m, b+3888, b+400, 1058232, b+384)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto c
o:
	jc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jd
	Fn1867(m, b+3920, b+416, 81272, 1167096)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto m
z:
	if f != 195 {
		goto aI
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	b7 = f0
aJ:
	if b7 != 116 {
		goto b
	}
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dJ
	dK = 4681253218628403200
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dK
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dJ
	f2 = Fn1850(m, b+1264, b+1248)
	a = m.M
	if f2 == 0 {
		goto b
	}
	if 33030144 <= uint32(b+3920) {
		goto p
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f3-(b+3920)) < 131073 {
		goto p
	}
	Fn390(m, b+3920)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
p:
	f5 = 4
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[3]))))
	aR = b8 * 12
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[5])))
	if uint32(f6) <= uint32(X) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4]))) = X + b9
	f7 = *(*int32)(unsafe.Add(a, _consts[6]))
	f8 = 7
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(X)>>4)))) = uint8(f8)
	Y = X
aL:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Y)
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = gb + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(f5)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ga)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	ca = Y + 16
	cb = 2147483647
	if uint32(ca) < uint32(cb) {
		goto aM
	}
	cc = cb
aN:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cc
	kp = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = e + base.I32_trunc_sat_f64_u(kp)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 117507841
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = dL
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4620693217682128896
	*(*float64)(unsafe.Add(a, uint32(w)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = dL
	gc = 4
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(gc)
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if cd != 0 {
		goto aa
	}
	gd = 0
	ge = m.G0
	n = ge - 32
	m.G0 = n
	gf = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[8])))
	aS = Fn1828(m, G, G)
	a = m.M
	ce = G << 3
	if ce == gd {
		goto aO
	}
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	gg = *(*int32)(unsafe.Add(a, uint32(aT+aS)+4))
	base.MemoryCopy(m, aT+gg, aT+94904, ce)
aO:
	if G < 1 {
		goto aP
	}
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = 94904
	aV = gh
	aW = gi
aQ:
	dM = *(*int64)(unsafe.Add(a, uint32(aW+aU)))
	if dM&-8796093022208 != -1618481116086272 {
		cf = aW
		goto aR
	}
	gj = Fn1837(m, base.I32_wrap_i64(dM))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(gj)
	dN = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dN
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dN
	i8 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = i8
	Fn1834(m, aS, aV, n)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = gk
aR:
	cg = aV + 1
	if G != cg {
		aU = aU + 8
		aV = cg
		aW = cf
		goto aQ
	}
aP:
	m.G0 = n + 32
	dO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dO
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(aS)
	i9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dO
	Fn721(m, b+3888, b+1232, 1058232, b+1216)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto c
C:
	if f != 195 {
		goto aS
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	b6 = fT
aT:
	if b6 != 116 {
		goto b
	}
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dz
	dA = 4681248820581892096
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dA
	iY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dz
	fV = Fn1850(m, b+1200, b+1184)
	a = m.M
	if fV != 0 {
		goto ac
	}
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dB
	dC = 4681249920093519872
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dC
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dB
	fW = Fn1850(m, b+1136, b+1120)
	a = m.M
	if fW != 0 {
		goto q
	}
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dD
	dE = 4681251019605147648
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dE
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dD
	fX = Fn1850(m, b+1104, b+1088)
	a = m.M
	if fX != 0 {
		goto q
	}
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dF
	dG = 4681252119116775424
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dG
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dF
	fY = Fn1850(m, b+1072, b+1056)
	a = m.M
	if fY == 0 {
		goto b
	}
q:
	dH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dH
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ar
	as = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = as
	dI = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = as
	Fn182(m, l0, b+1040, b+1024, base.F64_convert_i32_s(d), b+1008)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto c
G:
	if f != 195 {
		goto aU
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bW = fx
aV:
	if bW != 102 {
		goto b
	}
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dt
	du = 4681247171314450432
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = du
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dt
	fz = Fn1850(m, b+992, b+976)
	a = m.M
	if fz == 0 {
		goto b
	}
	if 33030144 <= uint32(b+3920) {
		goto r
	}
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fA-(b+3920)) < 131073 {
		goto r
	}
	Fn390(m, b+3920)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
r:
	fC = 4
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX<<1)+uint32(_consts[3]))))
	aL = bX * 12
	U = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4])))
	fD = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[5])))
	if uint32(fD) <= uint32(U) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4]))) = U + bY
	fE = *(*int32)(unsafe.Add(a, _consts[6]))
	fF = 7
	*(*uint8)(unsafe.Add(a, uint32(fE+int32(uint32(U)>>4)))) = uint8(fF)
	V = U
aX:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(V)
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[1]))
	W = fI + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(fC)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(fH)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bZ = V + 16
	b0 = 2147483647
	if uint32(bZ) < uint32(b0) {
		goto aY
	}
	b1 = b0
aZ:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b1
	ko = *(*float64)(unsafe.Add(a, uint32(l0)))
	v = e + base.I32_trunc_sat_f64_u(ko)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 117507841
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = dv
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4611686018427387904
	*(*float64)(unsafe.Add(a, uint32(v)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = dv
	fJ = 4
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(fJ)
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if b2 != 0 {
		goto am
	}
	fK = 0
	fL = m.G0
	l = fL - 32
	m.G0 = l
	fM = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[8])))
	aM = Fn1828(m, F, F)
	a = m.M
	b3 = F << 3
	if b3 == fK {
		goto a0
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	fN = *(*int32)(unsafe.Add(a, uint32(aN+aM)+4))
	base.MemoryCopy(m, aN+fN, aN+94904, b3)
a0:
	if F < 1 {
		goto a1
	}
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = 94904
	aP = fO
	aQ = fP
a2:
	dw = *(*int64)(unsafe.Add(a, uint32(aQ+aO)))
	if dw&-8796093022208 != -1618481116086272 {
		b4 = aQ
		goto a3
	}
	fQ = Fn1837(m, base.I32_wrap_i64(dw))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(fQ)
	dx = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dx
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dx
	iU = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = iU
	Fn1834(m, aM, aP, l)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = fR
a3:
	b5 = aP + 1
	if F != b5 {
		aO = aO + 8
		aP = b5
		aQ = b4
		goto a2
	}
a1:
	m.G0 = l + 32
	dy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(aM)
	iV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dy
	Fn721(m, b+3888, b+960, 1058232, b+944)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto c
B:
	if f != 195 {
		goto a4
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bT = fp
a5:
	switch bT&65535 + -104 {
	case 0:
		goto a6
	default:
		goto b
	case 5:
		goto an
	}
E:
	if f != 195 {
		goto a7
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bJ = e3
a8:
	if bJ != 112 {
		goto b
	}
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dd
	de = 4681245522047008768
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = de
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dd
	e5 = Fn1850(m, b+608, b+592)
	a = m.M
	if e5 == 0 {
		goto b
	}
	if 33030144 <= uint32(b+3920) {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e6-(b+3920)) < 131073 {
		goto s
	}
	Fn390(m, b+3920)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
s:
	e8 = 4
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[3]))))
	aF = bK * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[5])))
	if uint32(e9) <= uint32(Q) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4]))) = Q + bL
	fa = *(*int32)(unsafe.Add(a, _consts[6]))
	fb = 7
	*(*uint8)(unsafe.Add(a, uint32(fa+int32(uint32(Q)>>4)))) = uint8(fb)
	R = Q
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R)
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[1]))
	S = fe + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(e8)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(fd)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	bM = R + 16
	bN = 2147483647
	if uint32(bM) < uint32(bN) {
		goto bb
	}
	bO = bN
bc:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bO
	kj = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = e + base.I32_trunc_sat_f64_u(kj)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 117507841
	df = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = df
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4611686018427387904
	*(*float64)(unsafe.Add(a, uint32(u)+40)) = base.F64_convert_i32_s(d | 2)
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = df
	ff = 4
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ff)
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if bP != 0 {
		goto ax
	}
	fg = 0
	fh = m.G0
	j = fh - 32
	m.G0 = j
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[8])))
	aG = Fn1828(m, D, D)
	a = m.M
	bQ = D << 3
	if bQ == fg {
		goto bd
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	fj = *(*int32)(unsafe.Add(a, uint32(aH+aG)+4))
	base.MemoryCopy(m, aH+fj, aH+94904, bQ)
bd:
	if D < 1 {
		goto be
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = 94904
	aJ = fk
	aK = fl
bf:
	dg = *(*int64)(unsafe.Add(a, uint32(aK+aI)))
	if dg&-8796093022208 != -1618481116086272 {
		bR = aK
		goto bg
	}
	fm = Fn1837(m, base.I32_wrap_i64(dg))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(fm)
	dh = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dh
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dh
	iD = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = iD
	Fn1834(m, aG, aJ, j)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = fn
bg:
	bS = aJ + 1
	if D != bS {
		aI = aI + 8
		aJ = bS
		aK = bR
		goto bf
	}
be:
	m.G0 = j + 32
	di = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = di
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(aG)
	iE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = di
	Fn721(m, b+3888, b+576, 1058232, b+560)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto c
A:
	if f != 195 {
		goto bh
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bz = eH
bi:
	if bz != 115 {
		goto b
	}
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c7
	c8 = 4681244972291194880
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c8
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c7
	eJ = Fn1850(m, b+544, b+528)
	a = m.M
	if eJ == 0 {
		goto b
	}
	if 33030144 <= uint32(b+3920) {
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eK-(b+3920)) < 131073 {
		goto t
	}
	Fn390(m, b+3920)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
t:
	eM = 4
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[3]))))
	az = bA * 12
	N = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	eN = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
	if uint32(eN) <= uint32(N) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4]))) = N + bB
	eO = *(*int32)(unsafe.Add(a, _consts[6]))
	eP = 7
	*(*uint8)(unsafe.Add(a, uint32(eO+int32(uint32(N)>>4)))) = uint8(eP)
	O = N
bk:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(O)
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[1]))
	P = eS + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(eM)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(eR)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	bC = O + 16
	bD = 2147483647
	if uint32(bC) < uint32(bD) {
		goto bl
	}
	bE = bD
bm:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bE
	ki = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = e + base.I32_trunc_sat_f64_u(ki)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 117507841
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = c9
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4616189618054758400
	*(*float64)(unsafe.Add(a, uint32(t)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = c9
	eT = 4
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(eT)
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if bF != 0 {
		goto ay
	}
	eU = 0
	eV = m.G0
	i = eV - 32
	m.G0 = i
	eW = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[8])))
	aA = Fn1828(m, C, C)
	a = m.M
	bG = C << 3
	if bG == eU {
		goto bn
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	eX = *(*int32)(unsafe.Add(a, uint32(aB+aA)+4))
	base.MemoryCopy(m, aB+eX, aB+94904, bG)
bn:
	if C < 1 {
		goto bo
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = 94904
	aD = eY
	aE = eZ
bp:
	da = *(*int64)(unsafe.Add(a, uint32(aE+aC)))
	if da&-8796093022208 != -1618481116086272 {
		bH = aE
		goto bq
	}
	e0 = Fn1837(m, base.I32_wrap_i64(da))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(e0)
	db = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = db
	ix = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = ix
	Fn1834(m, aA, aD, i)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = e1
bq:
	bI = aD + 1
	if C != bI {
		aC = aC + 8
		aD = bI
		aE = bH
		goto bp
	}
bo:
	m.G0 = i + 32
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dc
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(aA)
	iy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dc
	Fn721(m, b+3888, b+512, 1058232, b+496)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto c
D:
	if f != 195 {
		goto br
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	by = eC
bs:
	if by != 115 {
		goto b
	}
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c5
	c6 = 4681243872779567104
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c6
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c5
	eE = Fn1850(m, b+480, b+464)
	a = m.M
	if eE == 0 {
		goto b
	}
	iq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ir
	Fn1867(m, b+3920, b+448, 4392, 1166952)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = br
	is = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = is
	if br == 0 {
		goto o
	}
	if br != 7 {
		goto bt
	}
	kh = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(kh) == 0 {
		goto o
	}
bt:
	it = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iu
	Fn1867(m, b+3920, b+432, 4392, 1167024)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto m
F:
	if f != 195 {
		goto bu
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bx = eA
bv:
	switch bx&65535 + -99 {
	case 0:
		goto ab
	default:
		goto b
	case 11:
		goto X
	}
bu:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bx = eB
	goto bv
br:
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	by = eD
	goto bs
bh:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bz = eI
	goto bi
bj:
	eQ = Fn1760(m, bB, 7)
	a = m.M
	O = eQ
	goto bk
bl:
	bE = bC
	goto bm
a7:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bJ = e4
	goto a8
a9:
	fc = Fn1760(m, bL, 7)
	a = m.M
	R = fc
	goto ba
bb:
	bO = bM
	goto bc
a4:
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bT = fq
	goto a5
a6:
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dj
	dk = 4680401646872690688
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dk
	iH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dj
	fr = Fn1850(m, b+928, b+912)
	a = m.M
	if fr != 0 {
		goto Y
	}
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dl
	dm = 4681000880709828608
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dm
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dl
	fs = Fn1850(m, b+800, b+784)
	a = m.M
	if fs == 0 {
		goto b
	}
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iM
	Fn1867(m, b+3920, b+768, 85144, 1167240)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = do
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dp
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dn
	E = b + 752
	A = b + 736
	fu = m.G0
	k = fu - 32
	m.G0 = k
	dq = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if dq != bs {
		goto bw
	}
	iN = *(*int64)(unsafe.Add(a, uint32(A)+8))
	kk = *(*float64)(unsafe.Add(a, uint32(E)))
	kl = *(*float64)(unsafe.Add(a, uint32(A)))
	T = base.B2i32(iN == 1) & base.F64_eq(kk, kl)
f:
	m.G0 = k + 32
	if T == 0 {
		goto b
	}
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dr
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ap
	aq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aq
	ds = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	Fn182(m, l0, b+720, b+704, base.F64_convert_i32_s(d), b+688)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto c
bw:
	bU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bV = base.I32_wrap_i64(dq)
	if bV&-129 != 67 {
		goto bx
	}
	if bU&-129 == 67 {
		iO = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = iO
		iP = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = iP
		iQ = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(k))) = iQ
		iR = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = iR
		fv = Fn1850(m, k+16, k)
		a = m.M
		T = fv
		goto f
	}
bx:
	if bV != bU {
		T = 0
		goto f
	}
	km = *(*float64)(unsafe.Add(a, uint32(E)))
	kn = *(*float64)(unsafe.Add(a, uint32(A)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(km) == base.I32_trunc_sat_f64_u(kn))
	goto f
aU:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bW = fy
	goto aV
aW:
	fG = Fn1760(m, bY, 7)
	a = m.M
	V = fG
	goto aX
aY:
	b1 = bZ
	goto aZ
aS:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	b6 = fU
	goto aT
aI:
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	b7 = f1
	goto aJ
aK:
	f9 = Fn1760(m, b9, 7)
	a = m.M
	Y = f9
	goto aL
aM:
	cc = ca
	goto aN
az:
	gu = Fn1760(m, ci, 7)
	a = m.M
	ab = gu
	goto aA
aB:
	cl = cj
	goto aC
aD:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(cm)
	goto c
ao:
	gQ = Fn1760(m, cr, 7)
	a = m.M
	ae = gQ
	goto ap
aq:
	cu = cs
	goto ar
as:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(cv)
	goto c
ad:
	g9 = Fn1760(m, cA, 7)
	a = m.M
	ah = g9
	goto ae
af:
	cD = cB
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(cE)
	goto c
j:
	d8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d8
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = av
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	d9 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	Fn182(m, l0, b+848, b+832, base.F64_convert_i32_s(d), b+816)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto c
Z:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jB
	hp = Fn1862(m, b+880, b+864)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if hp != 1 {
		goto b
	}
	goto j
u:
	jY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jZ
	Fn1867(m, b+3920, b+112, 94864, 1167456)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+3928))
	if hT != 7 {
		goto d
	}
	ky = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	if base.I32_trunc_sat_f64_u(ky) != 0 {
		goto d
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j1
	Fn1867(m, b+3920, b+96, 94648, 1167528)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	if ej != 1 {
		goto by
	}
	if base.F64_ne(es, base.F64_convert_i32_s(d)) != 0 {
		goto d
	}
bz:
	kd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kD = *(*float64)(unsafe.Add(a, uint32(l2)))
	en = kd
	et = kD
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = en
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = et
	goto S
h:
	jL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jM
	Fn1867(m, b+1808, b+160, 85144, 1167384)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = 4611686018427387904
	ee = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ee
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if jN != ee {
		goto bB
	}
	kw = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.F64_lt(kw, float64(2)) != 0 {
		goto e
	}
	goto u
H:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jK
	hu = Fn1862(m, b+192, b+176)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu < 1 {
		goto e
	}
	goto h
bB:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jR
	hx = Fn1862(m, b+144, b+128)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx != 1 {
		goto u
	}
	goto e
I:
	hF = Fn1760(m, cK, 7)
	a = m.M
	ak = hF
	goto J
K:
	cN = cL
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(cP)
	goto R
d:
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j3
	Fn1867(m, b+3920, b+80, 85144, 1167600)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	kz = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j6
	Fn1867(m, b+3920, b+64, 94840, 1167672)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	kA = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	if 33030144 <= uint32(b+3920) {
		goto v
	}
	hX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hX-(b+3920)) < 131073 {
		goto v
	}
	Fn390(m, b+3920)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
v:
	cT = b + 1312
	hZ = 4
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(cU<<1)+uint32(_consts[3]))))
	bl = cU * 12
	am = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[5])))
	if uint32(h0) <= uint32(am) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4]))) = am + cV
	h1 = *(*int32)(unsafe.Add(a, _consts[6]))
	h2 = 7
	*(*uint8)(unsafe.Add(a, uint32(h1+int32(uint32(am)>>4)))) = uint8(h2)
	an = am
bD:
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cT))) = base.F64_convert_i32_u(an)
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = h5 + an
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(hZ)
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(h4)
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = 65536
	cW = an + 16
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto bE
	}
	cY = cX
bF:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cY
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	kB = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	h = cZ + base.I32_trunc_sat_f64_u(kB)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(j4)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(j7)
	h6 = 1793
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(h6)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = kA
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = kz
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	h7 = 4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(h7)
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[7])))
	if c0 != 0 {
		goto bG
	}
	h8 = 0
	h9 = m.G0
	s = h9 - 32
	m.G0 = s
	ia = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[8])))
	bm = Fn1828(m, L, L)
	a = m.M
	c1 = L << 3
	if c1 == h8 {
		goto bH
	}
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	ib = *(*int32)(unsafe.Add(a, uint32(bn+bm)+4))
	base.MemoryCopy(m, bn+ib, bn+94904, c1)
bH:
	if L < 1 {
		goto bI
	}
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = 94904
	bp = ic
	bq = id
bJ:
	ek = *(*int64)(unsafe.Add(a, uint32(bq+bo)))
	if ek&-8796093022208 != -1618481116086272 {
		c2 = bq
		goto bK
	}
	ie = Fn1837(m, base.I32_wrap_i64(ek))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(ie)
	el = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = el
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = el
	j8 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = j8
	Fn1834(m, bm, bp, s)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, _consts[1]))
	c2 = ig
bK:
	c3 = bp + 1
	if L != c3 {
		bo = bo + 8
		bp = c3
		bq = c2
		goto bJ
	}
bI:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(bm)
	em = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = em
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kb
	Fn721(m, b+3888, b+48, 1058232, b+32)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
bL:
	kC = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	en = kc
	et = kC
	goto bA
by:
	if base.I32_wrap_i64(ej) != 1 {
		goto d
	}
	if d == base.I32_trunc_sat_f64_u(es) {
		goto bz
	}
	goto d
bC:
	h3 = Fn1760(m, cV, 7)
	a = m.M
	an = h3
	goto bD
bE:
	cY = cW
	goto bF
bG:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(c0)
	goto bL
}
func Fn229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dR, b, dS, dT, dU, j, o, dV, dW, c, aF, R, dX, dY, dZ, aG int32
	var aH, aI, aJ, S, d0, T, U, d1, d2, q, aK, aL, aM, V, d3, W int32
	var X, d4, d5, d6, d7, d8, d9, r, e, ea, d, eb, ec, ed, aN, ee int32
	var ef, aO, eg, eh, ei, aP, ej, ek, el, aQ, em, en, eo, aR, ep, eq int32
	var er, aS, es, et, eu, aT, ev, s, p, ew, k, aU, aV, ex, x, ey int32
	var ez, aW, eA, eB, eC, eD, eE, eF, Y, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, aX, aY, aZ, Z, eQ, a0, a1, eR, eS, aa, ab, ac, a2 int32
	var a3, a4, a5, ad, y, eT, a6, a7, a8, ae, eU, a9, ba, eV, eW, af int32
	var ag, ah, bb, bc, bd, be, ai, z, eX, bf, bg, bh, aj, eY, bi, bj int32
	var eZ, e0, ak, al, am, bk, bl, bm, bn, an, A, e1, bo, bp, bq, ao int32
	var e2, br, bs, e3, e4, ap, aq, ar, bt, bu, bv, bw, as, B, e5, at int32
	var e6, e7, e8, C, e9, fa, fb, fc, D, au, fd, fe, ff, bx, by, bz int32
	var av, E, fg, fh, fi, t, F, bA, fj, bB, fk, aw, bC, bD, fl, fm int32
	var bE, fn, fo, fp, fq, fr, bF, bG, bH, ax, G, fs, ft, fu, u, H int32
	var bI, fv, bJ, fw, ay, bK, bL, fx, fy, bM, fz, fA, fB, fC, bN, bO int32
	var bP, az, I, fD, fE, fF, v, J, bQ, fG, bR, fH, aA, bS, bT, fI int32
	var fJ, bU, fK, fL, fM, bV, fN, fO, fP, bW, bX, bY, aB, K, fQ, fR int32
	var fS, w, L, bZ, fT, b0, fU, aC, b1, b2, fV, fW, b3, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7 int32
	var l, f8, f9, ga, gb, b4, n, b5, b6, gc, gd, ge, gf, gg, b7, gh int64
	var gi, gj, gk, gl, gm, b8, b9, ca, gn, gp, cb, cc, gq, gr, cd, ce int64
	var gs, gt, cf, cg, gu, gv, ch, ci, gw, gx, cj, ck, gy, gz, cl, cm int64
	var gA, gB, cn, gC, gD, gE, gF, gG, co, cp, gH, gI, cq, cr, gJ, gK int64
	var cs, ct, gL, gM, gN, gO, gP, gQ, cu, cv, gR, gS, cw, cx, gT, gU int64
	var gV, gW, gX, gY, cy, cz, gZ, g0, g1, g2, g3, g4, cA, cB, g5, g6 int64
	var cC, cD, g7, g8, g9, ha, hb, hc, cE, hd, he, hf, hg, hh, cF, cG int64
	var hi, hj, hk, hl, cH, cI, cJ, hm, hn, ho, hp, cK, cL, cM, hq, hr int64
	var hs, ht, cN, cO, cP, hu, hv, hw, hx, cQ, hy, hz, cR, hA, hB, aD int64
	var cS, cT, hC, hD, hE, hF, hG, hH, cU, cV, hI, hJ, hK, hL, cW, cX int64
	var hM, hN, hO, hP, cY, cZ, c0, c1, c2, c3, c4, N, c5, c6, hQ, hR int64
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, c7, c8, h1, h2, h3, h4, h5 int64
	var h6, h7, h8, c9, da, db, dc, dd, O, de, df, h9, ia, ib, ic, id int64
	var ie, ig, ih, ii, dg, dh, di, dj, ij, ik, il, im, dk, dl, dm, dn int64
	var do, dp, dq, P, dr, ds, in, io, ip, iq, ir, is, it, iu, iv, iw int64
	var ix, iy, iz, dt, du, iA, iB, iC, iD, iE, iF, iG, iH, dv, dw, dx int64
	var dy, dz, Q, dA, dB, iI, iJ, iK, iL, iM, iN, iO, dC, dD, iP, iQ int64
	var iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, dE, dF, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, dG, dH, dI, dJ, i9, ja, jb, jc, jd, je, jf, jg int64
	var jh, ji, dK, dL, jj, jk, jl, jm, dM int64
	var jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC float64
	var jD, dN, dO, dP, dQ, aE, jE, jF, f, g, h, jG, i float64
	dR = m.G0
	b = dR - 4384
	m.G0 = b
	if 33030144 <= uint32(b+2320) {
		goto A
	}
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dS-(b+2320)) < 131073 {
		goto A
	}
	Fn390(m, b+2320)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
A:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = l
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f9
	Fn1178(m, b+2304, b+1648)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch j {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 33:
		goto U
	case 67:
		goto B
	default:
	}
	if j == 195 {
		goto B
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4665148671816368128
d:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gg
	aH = b + 1616
	aI = 7648
	aJ = 8
	b7 = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if b7&-129 == 67 {
		goto V
	}
	q = 0
e:
	if q != 0 {
		goto c
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gm
	aK = b + 1600
	aL = 67632
	aM = 6
	b8 = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	if b8&-129 == 67 {
		goto W
	}
	r = 0
f:
	if r != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e|128 != 195 {
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	jr = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = ea + base.I32_trunc_sat_f64_u(jr)
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	switch eb + -3 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	default:
	case 6:
		goto ab
	case 20:
		goto ac
	case 21:
		goto ad
	case 27:
		goto ae
	}
b:
	eJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eJ != 72 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	eK = *(*int32)(unsafe.Add(a, _consts[1]))
	jy = *(*float64)(unsafe.Add(a, uint32(l3)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+base.I32_trunc_sat_f64_u(jy))))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(eL)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4611686018427387904
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cE
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if hd != cE {
		goto ah
	}
	jz = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.F64_gt(jz, float64(2)) != 0 {
		goto C
	}
i:
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hz
	Fn215(m, b+1856, l1, b+848)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(cR+-1) {
		goto ai
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) == 1 {
		goto D
	}
c:
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dM
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
	m.G0 = b + 4384
	return
a:
	return
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4642648265865560064
	goto d
U:
	ga = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gb
	o = b + 2288
	dV = 0
	dW = m.G0
	c = dW - 48
	m.G0 = c
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	jn = *(*float64)(unsafe.Add(a, uint32(b+1632)))
	R = aF + base.I32_trunc_sat_f64_u(jn)
	dX = *(*int32)(unsafe.Add(a, uint32(R)))
	if dX == dV {
		goto aj
	}
	dY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if dY != 0 {
		goto ak
	}
aj:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b4
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b4
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b6
	gc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gc
	aG = base.I32_wrap_i64(b6)
	if aG == 33 {
		goto al
	}
	if aG != 6 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665131079630323712
E:
	m.G0 = c + 48
	goto d
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4679384048861184000
	goto d
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4665131079630323712
	goto d
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4657900691166068736
	goto d
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4679382949349556224
	goto d
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4658340495817179136
	goto d
ak:
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aF+dZ)))
	if n == 0 {
		b5 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = b5
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = b5
		goto g
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto g
	}
	if n&4398046511104 != 0 {
		Fn1739(m, c+32, n)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
am:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665148671816368128
	goto E
al:
	gd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ge
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	jo = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(jo))
	goto E
V:
	jp = *(*float64)(unsafe.Add(a, uint32(aH)))
	S = base.I32_trunc_sat_f64_u(jp)
	if aI == S {
		q = 1
		goto e
	}
	d0 = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = T + S
	d1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if d1 != aJ {
		goto an
	}
	if b7 == 195 {
		goto ao
	}
	d2 = Fn1848(m, aI, S, aJ)
	a = m.M
	q = d2
	goto e
an:
	q = d0
	goto e
ao:
	gh = *(*int64)(unsafe.Add(a, uint32(U+4)))
	gi = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	gj = *(*int64)(unsafe.Add(a, uint32(U+4)))
	gk = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	q = base.B2i32(gh == gi) & base.B2i32(gj == gk)
	goto e
W:
	jq = *(*float64)(unsafe.Add(a, uint32(aK)))
	V = base.I32_trunc_sat_f64_u(jq)
	if aL == V {
		r = 1
		goto f
	}
	d3 = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = W + V
	d4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if d4 != aM {
		goto ap
	}
	if b8 == 195 {
		goto aq
	}
	d5 = Fn1848(m, aL, V, aM)
	a = m.M
	r = d5
	goto f
ap:
	r = d3
	goto f
aq:
	d6 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	d8 = *(*int32)(unsafe.Add(a, uint32(X+6)))
	d9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	r = base.B2i32(d6 == d7) & base.B2i32(d8 == d9)
	goto f
h:
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fb != 72 {
		goto ar
	}
	fc = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	jF = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = D + base.I32_trunc_sat_f64_u(jF)
	fd = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if fd == fc {
		goto as
	}
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hL
	Fn1867(m, b+2256, b+464, 68168, 1133688)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cW
	cX = 4674799085373358080
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cX
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hO
	Fn1159(m, b+2272, b+448, b+432, b+416)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
at:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hW
	Fn227(m, b+4368, l1, b+352)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hY
	fp = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if fp == 0 {
		goto au
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h0
	Fn1867(m, b+4368, b+336, 68168, 1133760)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c7
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h1
	Fn1159(m, b+4368, b+320, b+304, b+288)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = h6
av:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ig
	fA = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if fA == 0 {
		goto aw
	}
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ii
	Fn1867(m, b+4368, b+224, 68168, 1133832)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dh
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = di
	dj = 4674799085373358080
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dg
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ij
	Fn1159(m, b+4368, b+208, b+192, b+176)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = im
ax:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iv
	Fn227(m, b+4368, l1, b+112)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ix
	fM = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	jG = *(*float64)(unsafe.Add(a, uint32(l2)))
	fN = *(*int32)(unsafe.Add(a, uint32(bV+base.I32_trunc_sat_f64_u(jG))+12))
	if fN == fM {
		goto ay
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iz
	Fn1867(m, b+4368, b+96, 68168, 1133904)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iB = *(*int64)(unsafe.Add(a, uint32(l2)))
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iA
	Fn1159(m, b+4368, b+80, b+64, b+48)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = iF
	goto c
az:
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cC
	cD = 4680273004012240896
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cD
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cC
	eI = Fn1850(m, b+1120, b+1104)
	a = m.M
	if eI != 0 {
		goto c
	}
	goto b
F:
	gV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gW
	Fn216(m, b+4368, l1, b+1456)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = gY
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if Y < 6 {
		goto j
	}
	jx = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jx) == 0) != 0 {
		goto j
	}
	if Y|128 == 195 {
		goto j
	}
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cy
	cz = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cz
	gZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gZ
	Fn795(m, b+4368, b+1440, b+1424)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = g2
aA:
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cA
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cA
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g6
	Fn740(m, l3, b+1408, b+1392)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto h
aB:
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cw
	cx = 4680296643512238080
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cx
	gT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cw
	eE = Fn1850(m, b+1488, b+1472)
	a = m.M
	if eE == 0 {
		goto b
	}
	goto F
aC:
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cq
	cr = 4680271904500613120
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cr
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cq
	eB = Fn1850(m, b+1216, b+1200)
	a = m.M
	if eB == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4680353818116882432
	if j < 6 {
		goto k
	}
	if j != 7 {
		goto aD
	}
	jw = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(jw) == 0 {
		goto k
	}
aD:
	if j|128 == 195 {
		goto k
	}
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cs
	ct = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ct
	gL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gL
	Fn795(m, b+4368, b+1184, b+1168)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gO
aE:
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cu
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cu
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gS
	Fn740(m, l3, b+1152, b+1136)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto h
Y:
	if e != 195 {
		goto aF
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aW = ey
aG:
	if aW != 104 {
		goto b
	}
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = co
	cp = 4680297743023865856
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cp
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = co
	eA = Fn1850(m, b+1584, b+1568)
	a = m.M
	if eA != 0 {
		goto F
	}
	goto b
aa:
	if e != 195 {
		goto aH
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aT = et
aI:
	if aT != 104 {
		goto b
	}
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cj
	ck = 4680314785454096384
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ck
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cj
	ev = Fn1850(m, b+1552, b+1536)
	a = m.M
	if ev == 0 {
		goto b
	}
	cl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cl
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cl
	gA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gB
	s = b + 1520
	p = b + 1504
	ew = m.G0
	k = ew - 32
	m.G0 = k
	cn = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if cn != 1 {
		goto aJ
	}
	gC = *(*int64)(unsafe.Add(a, uint32(p)+8))
	js = *(*float64)(unsafe.Add(a, uint32(s)))
	jt = *(*float64)(unsafe.Add(a, uint32(p)))
	x = base.B2i32(gC == 1) & base.F64_eq(js, jt)
l:
	m.G0 = k + 32
	if x != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto h
X:
	if e != 195 {
		goto aK
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aS = eq
aL:
	switch aS&65535 + -114 {
	case 0:
		goto aM
	case 1:
		goto aB
	default:
		goto b
	}
Z:
	if e != 195 {
		goto aN
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aR = en
aO:
	if aR != 115 {
		goto b
	}
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cf
	cg = 4679635837023944704
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cg
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cf
	ep = Fn1850(m, b+1344, b+1328)
	a = m.M
	if ep == 0 {
		goto b
	}
	goto c
ad:
	if e != 195 {
		goto aP
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aQ = ek
aQ:
	if aQ != 115 {
		goto b
	}
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cd
	ce = 4680332377640140800
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ce
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cd
	em = Fn1850(m, b+1312, b+1296)
	a = m.M
	if em == 0 {
		goto b
	}
	goto c
ae:
	if e != 195 {
		goto aR
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aP = eh
aS:
	if aP != 115 {
		goto b
	}
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cb
	cc = 4680329628861071360
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cc
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cb
	ej = Fn1850(m, b+1280, b+1264)
	a = m.M
	if ej == 0 {
		goto b
	}
	goto c
ac:
	if e != 195 {
		goto aT
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aO = ee
aU:
	if aO != 100 {
		goto b
	}
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = b9
	ca = 4680269705477357568
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ca
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b9
	eg = Fn1850(m, b+1248, b+1232)
	a = m.M
	if eg == 0 {
		goto b
	}
	goto c
ab:
	if e != 195 {
		goto aV
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aN = ec
aW:
	switch aN&65535 + -99 {
	case 0:
		goto aC
	default:
		goto b
	case 6:
		goto az
	}
aV:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aN = ed
	goto aW
aT:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aO = ef
	goto aU
aR:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aP = ei
	goto aS
aP:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aQ = el
	goto aQ
aN:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aR = eo
	goto aO
aK:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aS = er
	goto aL
aM:
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ch
	ci = 4679415934698389504
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ci
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ch
	es = Fn1850(m, b+1376, b+1360)
	a = m.M
	if es == 0 {
		goto b
	}
	goto c
aH:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aT = eu
	goto aI
aJ:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = base.I32_wrap_i64(cn)
	if aV&-129 != 67 {
		goto aX
	}
	if aU&-129 == 67 {
		gD = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = gD
		gE = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = gE
		gF = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(k))) = gF
		gG = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = gG
		ex = Fn1850(m, k+16, k)
		a = m.M
		x = ex
		goto l
	}
aX:
	if aV != aU {
		x = 0
		goto l
	}
	ju = *(*float64)(unsafe.Add(a, uint32(s)))
	jv = *(*float64)(unsafe.Add(a, uint32(p)))
	x = base.B2i32(base.I32_trunc_sat_f64_u(ju) == base.I32_trunc_sat_f64_u(jv))
	goto l
aF:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aW = ez
	goto aG
k:
	gP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gQ
	goto aE
j:
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = g4
	goto aA
af:
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ha
	Fn1167(m, b+4368, b+1088)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hc
	goto ag
C:
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cF
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cG
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cF
	Fn1160(m, b+1984, b+1040, b+1024)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hl
	aX = b + 1008
	aY = 82112
	aZ = 1
	cH = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if cH&-129 == 67 {
		goto aY
	}
	y = 0
m:
	if y != 0 {
		goto aZ
	}
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cI
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cJ
	hm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cI
	Fn1160(m, b+1952, b+992, b+976)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hp
	a6 = b + 960
	a7 = 82120
	a8 = 1
	cK = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if cK&-129 == 67 {
		goto a0
	}
	z = 0
n:
	if z == 0 {
		goto i
	}
aZ:
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cL
	cM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cM
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cL
	Fn1160(m, b+1920, b+944, b+928)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ht
	bf = b + 912
	bg = 82128
	bh = 1
	cN = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	if cN&-129 == 67 {
		goto a1
	}
	A = 0
o:
	if A != 0 {
		goto c
	}
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cO
	cP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cP
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cO
	Fn1160(m, b+1888, b+896, b+880)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hx
	bo = b + 864
	bp = 82136
	bq = 1
	cQ = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if cQ&-129 == 67 {
		goto a2
	}
	B = 0
p:
	if B != 0 {
		goto c
	}
	goto i
ah:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hh
	eN = Fn1862(m, b+1072, b+1056)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != -1 {
		goto i
	}
	goto C
aY:
	jA = *(*float64)(unsafe.Add(a, uint32(aX)))
	Z = base.I32_trunc_sat_f64_u(jA)
	if aY == Z {
		y = 1
		goto m
	}
	eQ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = a0 + Z
	eR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if eR != aZ {
		ad = eQ
		goto q
	}
	if cH == 195 {
		goto a3
	}
	eS = Fn1848(m, aY, Z, aZ)
	a = m.M
	y = eS
	goto m
q:
	y = ad
	goto m
a3:
	aa = a1 + 4
	ab = a0 + 82116
	ac = 0
a4:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a4 = base.B2i32(a2 == a3)
	if a2 != a3 {
		ad = a4
		goto q
	}
	a5 = 1
	if ac != 0 {
		aa = aa + a5
		ab = ab + a5
		ac = ac + -1
		goto a4
	}
	ad = a4
	goto q
a0:
	jB = *(*float64)(unsafe.Add(a, uint32(a6)))
	ae = base.I32_trunc_sat_f64_u(jB)
	if a7 == ae {
		z = 1
		goto n
	}
	eU = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = a9 + ae
	eV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if eV != a8 {
		ai = eU
		goto r
	}
	if cK == 195 {
		goto a5
	}
	eW = Fn1848(m, a7, ae, a8)
	a = m.M
	z = eW
	goto n
r:
	z = ai
	goto n
a5:
	af = ba + 4
	ag = a9 + 82124
	ah = 0
a6:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bd = base.B2i32(bb == bc)
	if bb != bc {
		ai = bd
		goto r
	}
	be = 1
	if ah != 0 {
		af = af + be
		ag = ag + be
		ah = ah + -1
		goto a6
	}
	ai = bd
	goto r
a1:
	jC = *(*float64)(unsafe.Add(a, uint32(bf)))
	aj = base.I32_trunc_sat_f64_u(jC)
	if bg == aj {
		A = 1
		goto o
	}
	eY = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = bi + aj
	eZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if eZ != bh {
		an = eY
		goto s
	}
	if cN == 195 {
		goto a7
	}
	e0 = Fn1848(m, bg, aj, bh)
	a = m.M
	A = e0
	goto o
s:
	A = an
	goto o
a7:
	ak = bj + 4
	al = bi + 82132
	am = 0
a8:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bm = base.B2i32(bk == bl)
	if bk != bl {
		an = bm
		goto s
	}
	bn = 1
	if am != 0 {
		ak = ak + bn
		al = al + bn
		am = am + -1
		goto a8
	}
	an = bm
	goto s
a2:
	jD = *(*float64)(unsafe.Add(a, uint32(bo)))
	ao = base.I32_trunc_sat_f64_u(jD)
	if bp == ao {
		B = 1
		goto p
	}
	e2 = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = br + ao
	e3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if e3 != bq {
		as = e2
		goto t
	}
	if cQ == 195 {
		goto a9
	}
	e4 = Fn1848(m, bp, ao, bq)
	a = m.M
	B = e4
	goto p
t:
	B = as
	goto p
a9:
	ap = bs + 4
	aq = br + 82140
	ar = 0
ba:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bv = base.B2i32(bt == bu)
	if bt != bu {
		as = bv
		goto t
	}
	bw = 1
	if ar != 0 {
		ap = ap + bw
		aq = aq + bw
		ar = ar + -1
		goto ba
	}
	as = bv
	goto t
D:
	if j < 6 {
		goto u
	}
	if j != 7 {
		goto bb
	}
	jE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(jE) == 0 {
		goto u
	}
bb:
	if j|128 == 195 {
		goto u
	}
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cS
	cT = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cT
	hC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hC
	Fn795(m, b+4368, b+816, b+800)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hF
bc:
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cU
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cU
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hJ
	Fn740(m, l3, b+784, b+768)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto h
ai:
	if cR == 0 {
		goto c
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hB
	at = b + 832
	aD = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if aD != 1 {
		goto bd
	}
	dP = *(*float64)(unsafe.Add(a, uint32(at)))
	dQ = float64(0)
	C = base.F64_gt(dP, dQ) | base.F64_lt(dP, dQ)
v:
	if C == 0 {
		goto c
	}
	goto D
bd:
	aE = *(*float64)(unsafe.Add(a, uint32(at)))
	if aD&-129 == 67 {
		e6 = 0
		e7 = *(*int32)(unsafe.Add(a, _consts[1]))
		e8 = *(*int32)(unsafe.Add(a, uint32(e7+base.I32_trunc_sat_f64_u(aE))))
		C = base.B2i32(e8 != e6)
		goto v
	}
	if aD == 4 {
		C = base.F64_ne(aE, float64(0))
		goto v
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto v
u:
	hG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hH
	goto bc
ar:
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iO
	Fn1867(m, b+2240, b+752, 68168, 1270488)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dC
	dD = 4674799085373358080
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dD
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iR
	Fn1159(m, b+4368, b+736, b+720, b+704)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iW
	Fn227(m, b+4368, l1, b+688)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i0
	Fn1867(m, b+4368, b+672, 68168, 1270560)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dE
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i1
	Fn1159(m, b+4368, b+656, b+640, b+624)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i8
	Fn1867(m, b+4368, b+608, 68168, 1270632)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dH
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dI
	dJ = 4674799085373358080
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dG
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ja = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i9
	Fn1159(m, b+4368, b+592, b+576, b+560)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = je
	Fn227(m, b+4368, l1, b+544)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ji
	Fn1867(m, b+4368, b+528, 68168, 1270704)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dK
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jj
	Fn1159(m, b+4368, b+512, b+496, b+480)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto c
as:
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	by = 72
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[3]))))
	av = bx * 12
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
	fg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5])))
	if uint32(fg) <= uint32(E) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4]))) = E + bz
	fh = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(E)>>4)))) = uint8(by)
	t = E
bf:
	F = D + t
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	cY = 4674799085373358080
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cY
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cY
	bA = b + 400
	f = *(*float64)(unsafe.Add(a, uint32(bA)))
	c0 = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	c1 = c0 + -1
	if 3 < uint64(c1) {
		goto w
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto bg
	}
	c2 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(c2) {
		goto bh
	}
	c3 = c2
bi:
	N = c3
G:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = fm + t
	*(*int32)(unsafe.Add(a, uint32(bE))) = 1
	if N == 0 {
		goto bj
	}
	c5 = N
bk:
	*(*int64)(unsafe.Add(a, uint32(bE+fl)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	c6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c6
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(t)
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hQ
	Fn804(m, b+2272, b+384, b+368)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto at
be:
	fi = Fn1760(m, bz, by)
	a = m.M
	t = fi
	goto bf
w:
	N = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto G
bg:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bl
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto w
	}
bl:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	bD = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bm:
	N = base.I64_extend_i32_u(bD) | -2212217395085312
	goto G
bh:
	c3 = 9221120237041090560
	goto bi
H:
	fj = 0
	bB = Fn1738(m, fj, 4)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = bB + fk
	c4 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(f, float64(0))
	if uint64(c4) < 4294967296 {
		goto bn
	}
	bC = 2
bo:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bC
	bD = bB
	goto bm
bn:
	bC = 1
	goto bo
bj:
	c5 = -2243003720663040
	goto bk
au:
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bG = 72
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[3]))))
	ax = bF * 12
	G = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4])))
	fs = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[5])))
	if uint32(fs) <= uint32(G) {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4]))) = G + bH
	ft = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ft+int32(uint32(G)>>4)))) = uint8(bG)
	u = G
bq:
	H = D + u
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h8
	bI = b + 272
	g = *(*float64)(unsafe.Add(a, uint32(bI)))
	c9 = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	da = c9 + -1
	if 3 < uint64(da) {
		goto x
	}
	switch base.I32_wrap_i64(da) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto br
	}
	db = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(db) {
		goto bs
	}
	dc = db
bt:
	O = dc
I:
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = fy + u
	*(*int32)(unsafe.Add(a, uint32(bM))) = 1
	if O == 0 {
		goto bu
	}
	de = O
bv:
	*(*int64)(unsafe.Add(a, uint32(bM+fx)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	df = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(u)
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h9
	Fn804(m, b+4368, b+256, b+240)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = id
	goto av
bp:
	fu = Fn1760(m, bH, bG)
	a = m.M
	u = fu
	goto bq
x:
	O = c9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto I
br:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bw
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto x
	}
bw:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	bL = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bx:
	O = base.I64_extend_i32_u(bL) | -2212217395085312
	goto I
bs:
	dc = 9221120237041090560
	goto bt
J:
	fv = 0
	bJ = Fn1738(m, fv, 4)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = bJ + fw
	dd = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.F64_lt(g, float64(0))
	if uint64(dd) < 4294967296 {
		goto by
	}
	bK = 2
bz:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bK
	bL = bJ
	goto bx
by:
	bK = 1
	goto bz
bu:
	de = -2243003720663040
	goto bv
aw:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bO = 72
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[3]))))
	az = bN * 12
	I = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	fD = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
	if uint32(fD) <= uint32(I) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4]))) = I + bP
	fE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fE+int32(uint32(I)>>4)))) = uint8(bO)
	v = I
bB:
	J = D + v
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	dk = 4674799085373358080
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dk
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dk
	bQ = b + 160
	h = *(*float64)(unsafe.Add(a, uint32(bQ)))
	dm = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	dn = dm + -1
	if 3 < uint64(dn) {
		goto y
	}
	switch base.I32_wrap_i64(dn) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto bC
	}
	do = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(do) {
		goto bD
	}
	dp = do
bE:
	P = dp
K:
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = fJ + v
	*(*int32)(unsafe.Add(a, uint32(bU))) = 1
	if P == 0 {
		goto bF
	}
	dr = P
bG:
	*(*int64)(unsafe.Add(a, uint32(bU+fI)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	ds = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(v)
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = in
	Fn804(m, b+4368, b+144, b+128)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ir
	goto ax
bA:
	fF = Fn1760(m, bP, bO)
	a = m.M
	v = fF
	goto bB
y:
	P = dm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto K
bC:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto y
	}
bH:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	bT = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bI:
	P = base.I64_extend_i32_u(bT) | -2212217395085312
	goto K
bD:
	dp = 9221120237041090560
	goto bE
L:
	fG = 0
	bR = Fn1738(m, fG, 4)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = bR + fH
	dq = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(h, float64(0))
	if uint64(dq) < 4294967296 {
		goto bJ
	}
	bS = 2
bK:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bS
	bT = bR
	goto bI
bJ:
	bS = 1
	goto bK
bF:
	dr = -2243003720663040
	goto bG
ay:
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bX = 72
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[3]))))
	aB = bW * 12
	K = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	if uint32(fQ) <= uint32(K) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4]))) = K + bY
	fR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fR+int32(uint32(K)>>4)))) = uint8(bX)
	w = K
bM:
	L = bV + w
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iH
	bZ = b + 32
	i = *(*float64)(unsafe.Add(a, uint32(bZ)))
	dv = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	dw = dv + -1
	if 3 < uint64(dw) {
		goto z
	}
	switch base.I32_wrap_i64(dw) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto bN
	}
	dx = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(dx) {
		goto bO
	}
	dy = dx
bP:
	Q = dy
M:
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = fW + w
	*(*int32)(unsafe.Add(a, uint32(b3))) = 1
	if Q == 0 {
		goto bQ
	}
	dA = Q
bR:
	*(*int64)(unsafe.Add(a, uint32(b3+fV)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	dB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dB
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(w)
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b))) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iI
	Fn804(m, b+4368, b+16, b)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = iM
	goto c
bL:
	fS = Fn1760(m, bY, bX)
	a = m.M
	w = fS
	goto bM
z:
	Q = dv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto M
bN:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto z
	}
bS:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	b2 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bT:
	Q = base.I64_extend_i32_u(b2) | -2212217395085312
	goto M
bO:
	dy = 9221120237041090560
	goto bP
N:
	fT = 0
	b0 = Fn1738(m, fT, 4)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = b0 + fU
	dz = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(i, float64(0))
	if uint64(dz) < 4294967296 {
		goto bU
	}
	b1 = 2
bV:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = b1
	b2 = b0
	goto bT
bU:
	b1 = 1
	goto bV
bQ:
	dA = -2243003720663040
	goto bR
}
func Fn245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c7, b, c8, c9, aJ, da, db, aa, dc, dd, de, aK, aL, aM, ab, C int32
	var df, dg, dh, u, D, aN, di, aO, dj, ac, aP, aQ, dk, dl, aR, dm int32
	var dn, do, dp, d, aS, v, aT, E, dq, dr, ds, dt, du, dv, F, dw int32
	var dx, dy, dz, dA, dB, dC, aU, ad, G, ae, dD, aV, aW, i, j, af int32
	var ag, dE, dF, dG, aX, dH, dI, dJ, dK, dL, ah, dM, dN, dO, H, ai int32
	var dP, dQ, dR, I, dS, dT, dU, dV, dW, aj, dX, dY, dZ, J, ak, d0 int32
	var d1, d2, d3, d4, r, d5, e, aY, aZ, d6, al, d7, a0, a1, a2, n int32
	var a3, am, d8, d9, ea, a4, eb, ec, ed, ee, a5, a6, a7, an, ef, ao int32
	var ap, eg, eh, w, a8, a9, ba, aq, ei, bb, bc, ej, ek, ar, as, at int32
	var bd, be, bf, bg, au, K, el, bh, em, en, eo, ep, bi, bj, bk, av int32
	var L, eq, er, es, N, O, et, eu, ev, ew, bl, ex, ey, P, ez, eA int32
	var eB, eC, bm, bn, bo, aw, Q, eD, eE, eF, x, R, bp, eG, bq, eH int32
	var ax, br, bs, eI, eJ, bt, eK, eL, eM, bu, eN, eO, eP, eQ, bv, bw int32
	var bx, ay, S, eR, eS, eT, y, T, by, eU, bz, eV, az, bA, bB, eW int32
	var eX, bC, eY, eZ, e0, e1, e2, e3 int32
	var c, U, e4, bD, bE, e5, e6, e7, e8, bF, bG, e9, fa, fb, fc, fd int64
	var fe, bH, bI, bJ, bK, bL, V, bM, bN, ff, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, bO, bP, fq, fr, fs, ft, aA, bQ, fu, bR, bS, fv int64
	var fw, fx, fy, fz, fA, fB, s, o, bT, bU, fC, fD, fE, fF, fG, fH int64
	var bV, fI, fJ, aB, fK, fL, bW, fM, fN, bX, fO, fP, aC, bY, bZ, fQ int64
	var b0, b1, fR, fS, fT, fU, fV, b2, b3, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, b4, b5, f6, f7, f8, f9, ga, gb, gc, gd, b6, b7, ge int64
	var gf, aD, gg, gh, z, b8, gi, gj, gk, gl, gm, gn, p, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var b9, ca, gI, cb, gJ, gK, gL, gM, gN, gO, gP, A, cc, gQ, gR, cd int64
	var gS, gT, gU, gV, gW, gX, ce, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, q, k, g8, g9, ha, hb, cf, cg, ch, ci, hc, hd, he, hf, cj int64
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, ck, cl, cm, cn, hr int64
	var hs, ht, hu, hv, hw, hx, hy, co, cp, W, hz, cq, cr, hA, hB, hC int64
	var hD, hE, hF, cs, ct, hG, hH, cu, cv, cw, cx, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, cy, cz, cA, cB, cC int64
	var X, cD, cE, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int64
	var ib, ic, Y, id, cF, cG, ie, ig, aE, aF, ih, ii, ij, ik, il, im int64
	var cH, cI, cJ, cK, cL, Z, cM, cN, in, io, ip, iq, ir, cO, cP, is int64
	var it, iu, iv int64
	var iw, f, ix, iy, cQ, cR, t, iz, cS, cT, cU, cV, aG, iA, cW, cX float64
	var cY, cZ, aH, c0, c1, c2, c3, aI, iB, iC, iD, c4, iE, B, iF, iG float64
	var iH, iI, l, c5, iJ, c6, iK, iL, iM, g, iN, h float64
	_, _ = ds, dz
	c7 = m.G0
	b = c7 - 3952
	m.G0 = b
	if 33030144 <= uint32(b+1904) {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c8-(b+1904)) < 131073 {
		goto u
	}
	Fn390(m, b+1904)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
u:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = U
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e4
	if U == c {
		goto v
	}
	iw = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aJ = base.I32_trunc_sat_f64_u(iw)
	if U != 7 {
		goto M
	}
	if aJ == 0 {
		goto v
	}
M:
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bD
	bE = 4679640784826269696
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bD
	Fn223(m, b+1872, l1, b+1408)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if base.I32_wrap_i64(U) != 72 {
		goto N
	}
	db = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	dc = *(*int32)(unsafe.Add(a, uint32(aa+aJ)+12))
	if dc == db {
		goto O
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e8
	Fn1867(m, b+1808, b+1328, 68168, 1144128)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bG
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e9
	Fn1159(m, b+1840, b+1312, b+1296, b+1280)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
P:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fl
	d = aa
Q:
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aA
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bQ
	fu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fu
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bR
	aS = 0
	bS = bR & 4294967295
	if bS != aA {
		F = aS
		goto i
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	v = base.I32_trunc_sat_f64_u(ix)
	aT = d + v
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+6)))
	if E == 0 {
		F = v
		goto i
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fw
	dq = Fn826(m, b+1216)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		F = v
		goto i
	}
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	du = *(*int32)(unsafe.Add(a, _consts[15]))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(dt+du+E*24)+22)))
	if dv == 0 {
		goto R
	}
	F = v
i:
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fy
	Fn846(m, b+1616, b+1200)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fA
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	dx = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iy))))
	aU = aS
	ad = F
	G = 65536
	ae = dx
S:
	dD = *(*int32)(unsafe.Add(a, _consts[16]))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if ae == 0 {
		c5 = cQ
		goto T
	}
	aV = d + l1
	aW = d + ad
	cR = base.F64_convert_i32_u(l1)
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	i = aU + d + 9
	s = fB
	j = 0
	t = cQ
	af = d
U:
	if G != 65536 {
		goto V
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	ag = d + base.I32_trunc_sat_f64_u(iz)
	dE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(dE) <= uint32(j) {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dF) <= uint32(j) {
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	o = *(*int64)(unsafe.Add(a, uint32(af+dG)))
	if o == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(o) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = o
k:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fD
X:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+6)))
	if G == dJ {
		goto e
	}
	if bS != 7 {
		goto Y
	}
	dK = *(*int32)(unsafe.Add(a, _consts[16]))
	if dK == dD {
		goto e
	}
Y:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fH
	Fn713(m, b+1584, b+1184, b+1168)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(bV+-1) {
		goto Z
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto e
	}
	k = s
	l = t
c:
	bh = j + 1
	if ae != bh {
		i = i + 12
		s = k
		j = bh
		t = l
		af = af + 8
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = k
	c5 = l
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = c5
	em = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if em != 72 {
		goto aa
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	en = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iJ))+12))
	if en == 0 {
		goto ab
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hb
	Fn1867(m, b+1616, b+608, 68168, 1144272)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cg
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ch
	ci = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hc
	Fn1159(m, b+1616, b+592, b+576, b+560)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hf
ac:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hm
ad:
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hy
	Fn125(m, b+1616, l1, b+512, b+496, b+480)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	co = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	cp = co & 4294967167
	if cp == 67 {
		goto ae
	}
	c6 = float64(0)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = c6
	if cp != 67 {
		goto w
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = W
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hz
	if W == 0 {
		goto x
	}
	iK = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	bl = base.I32_trunc_sat_f64_u(iK)
	if W != 7 {
		goto ag
	}
	if bl == 0 {
		goto x
	}
ag:
	if (base.I32_wrap_i64(co)|128)&255 == 195 {
		goto ah
	}
	cq = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cq
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cr
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cr
	Fn795(m, b+1616, b+464, b+448)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hD
ai:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cs
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ct
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hH
	Fn740(m, b+1616, b+432, b+416)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cv
	P = d + l1
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(P)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cw
	iL = *(*float64)(unsafe.Add(a, uint32(P)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = iL
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(l1)
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(P)+288)))
	iM = *(*float64)(unsafe.Add(a, uint32(P)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cu
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cx
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hJ
	Fn1171(m, b+1616, b+400, b+384, b+368)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hL
	if base.I32_wrap_i64(W) != 72 {
		goto aj
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d+bl)+12))
	if eA == 0 {
		goto ak
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hN
	Fn1867(m, b+1664, b+288, 68168, 1144488)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hQ
	Fn1159(m, b+1616, b+272, b+256, b+240)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hV
al:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = h4
w:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Y
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = id
	if Y == 0 {
		goto y
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bu = base.I32_trunc_sat_f64_u(iN)
	if Y != 7 {
		goto am
	}
	if bu == 0 {
		goto y
	}
am:
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cF
	cG = 4679640784826269696
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	Fn244(m, b+1872, l1, b+176)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if base.I32_wrap_i64(Y) != 72 {
		goto an
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d+bu)+12))
	if eO == 0 {
		goto ao
	}
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	Fn1867(m, b+1616, b+96, 68168, 1144560)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ik
	Fn1159(m, b+1616, b+80, b+64, b+48)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 3952
	return
a:
	return
v:
	Fn1758(m, 42, 68032)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fp
	Fn1867(m, b+1728, b+1392, 68168, 1272576)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bP
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fq
	Fn1159(m, b+1856, b+1376, b+1360, b+1344)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	d = dp
	goto Q
O:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aL = 72
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[3]))))
	ab = aK * 12
	C = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	df = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	if uint32(df) <= uint32(C) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4]))) = C + aM
	dg = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(C)>>4)))) = uint8(aL)
	u = C
aq:
	D = aa + u
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fe
	aN = b + 1264
	f = *(*float64)(unsafe.Add(a, uint32(aN)))
	bH = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	bI = bH + -1
	if 3 < uint64(bI) {
		goto l
	}
	switch base.I32_wrap_i64(bI) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ar
	}
	bJ = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bJ) {
		goto as
	}
	bK = bJ
at:
	V = bK
A:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = dl + u
	*(*int32)(unsafe.Add(a, uint32(aR))) = 1
	if V == 0 {
		goto au
	}
	bM = V
av:
	*(*int64)(unsafe.Add(a, uint32(aR+dk)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(u)
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ff
	Fn804(m, b+1616, b+1248, b+1232)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fj
	goto P
ap:
	dh = Fn1760(m, aM, aL)
	a = m.M
	u = dh
	goto aq
l:
	V = bH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto A
ar:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto l
	}
aw:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	aQ = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ax:
	V = base.I64_extend_i32_u(aQ) | -2212217395085312
	goto A
as:
	bK = 9221120237041090560
	goto at
B:
	di = 0
	aO = Fn1738(m, di, 4)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = aO + dj
	bL = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(f, float64(0))
	if uint64(bL) < 4294967296 {
		goto ay
	}
	aP = 2
az:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aP
	aQ = aO
	goto ax
ay:
	aP = 1
	goto az
au:
	bM = -2243003720663040
	goto av
R:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	dB = *(*int32)(unsafe.Add(a, _consts[15]))
	dC = *(*int32)(unsafe.Add(a, uint32(dA+dB+E*24)+8))
	aU = dC + 8
	ad = v
	G = E
	ae = dy
	goto S
j:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bU
	goto k
V:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if dH&4 == 0 {
		k = s
		l = t
		goto c
	}
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bT == 5 {
		k = s
		l = t
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bT
	dI = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(dI)
	goto X
W:
	if o&4398046511104 != 0 {
		aX = b + 1616
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
e:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fL
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bW
	iA = *(*float64)(unsafe.Add(a, uint32(aV)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = iA
	if bW != 6 {
		goto aA
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fN
	Fn993(m, b+1568, b+1056)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(bX+-1) {
		goto aB
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto C
	}
D:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b4
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f6
	Fn1159(m, b+1616, b+944, b+928, b+912)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gb
aC:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gd
aD:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(b6+-1) {
		goto aE
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) == 1 {
		goto E
	}
	q = 37
d:
	k = q
	l = cR
	goto c
Z:
	if bV == 0 {
		k = s
		l = t
		goto c
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fJ
	ah = b + 1152
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if aB != 1 {
		goto aF
	}
	cU = *(*float64)(unsafe.Add(a, uint32(ah)))
	cV = float64(0)
	H = base.F64_gt(cU, cV) | base.F64_lt(cU, cV)
m:
	if H == 0 {
		k = s
		l = t
		goto c
	}
	goto e
aF:
	aG = *(*float64)(unsafe.Add(a, uint32(ah)))
	if aB&-129 == 67 {
		dM = 0
		dN = *(*int32)(unsafe.Add(a, _consts[1]))
		dO = *(*int32)(unsafe.Add(a, uint32(dN+base.I32_trunc_sat_f64_u(aG))))
		H = base.B2i32(dO != dM)
		goto m
	}
	if aB == 4 {
		H = base.F64_ne(aG, float64(0))
		goto m
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0)
	goto m
aA:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b2
	Fn1867(m, b+1680, b+1136, 66696, 1272648)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f0
	Fn1166(m, b+1616, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f5
	goto aD
C:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bY
	Fn1867(m, b+1712, b+1024, 66696, 1144200)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fQ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b1
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fV
	Fn1166(m, b+1792, b+1008, b+992, b+976, b+960)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto aC
aB:
	if bX == 0 {
		goto D
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fP
	ai = b + 1040
	aC = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if aC != 1 {
		goto aG
	}
	cY = *(*float64)(unsafe.Add(a, uint32(ai)))
	cZ = float64(0)
	I = base.F64_gt(cY, cZ) | base.F64_lt(cY, cZ)
n:
	if I == 0 {
		goto D
	}
	goto C
aG:
	aH = *(*float64)(unsafe.Add(a, uint32(ai)))
	if aC&-129 == 67 {
		dP = 0
		dQ = *(*int32)(unsafe.Add(a, _consts[1]))
		dR = *(*int32)(unsafe.Add(a, uint32(dQ+base.I32_trunc_sat_f64_u(aH))))
		I = base.B2i32(dR != dP)
		goto n
	}
	if aC == 4 {
		I = base.F64_ne(aH, float64(0))
		goto n
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0)
	goto n
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak == 72 {
		goto aH
	}
	if ak != 7 {
		goto aI
	}
	iB = *(*float64)(unsafe.Add(a, uint32(l3)))
	if ad != base.I32_trunc_sat_f64_u(iB) {
		goto b
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+6)))
	if G != d0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	iC = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if d1 != base.I32_trunc_sat_f64_u(iC) {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d2 != d3 {
		goto b
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if d4&1 != 0 {
		goto b
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gh
	r = b + 1616
	d5 = m.G0
	e = d5 - 48
	m.G0 = e
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	iD = *(*float64)(unsafe.Add(a, uint32(b+832)))
	aZ = aY + base.I32_trunc_sat_f64_u(iD)
	d6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	al = aY + d6
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+6)))
	if d7 != 0 {
		goto aJ
	}
	a0 = al + j*20
	c4 = *(*float64)(unsafe.Add(a, uint32(a0)+8))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+17)))
	if z != 58 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = c4
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = z
	b8 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(e))) = b8
	Fn1847(m, e+32, e)
	a = m.M
	gi = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(r))) = gj
F:
	m.G0 = e + 48
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gm
aL:
	A = 37
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if cc == 0 {
		q = A
		goto d
	}
	if cc != 7 {
		goto aM
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.I32_trunc_sat_f64_u(iG) == 0 {
		q = A
		goto d
	}
aM:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gR
	a5 = b + 752
	a6 = 69144
	a7 = 8
	cd = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	if cd&-129 == 67 {
		goto aN
	}
	w = 0
f:
	if w != 0 {
		goto aO
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gX
	a8 = b + 736
	a9 = 80520
	ba = 23
	ce = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if ce&-129 == 67 {
		goto aP
	}
	K = 0
o:
	if K == 0 {
		goto aQ
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gZ
	q = A
	goto d
aE:
	b7 = 37
	if b6 == 0 {
		q = b7
		goto d
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gf
	aj = b + 896
	aD = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if aD != 1 {
		goto aR
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(aj)))
	c3 = float64(0)
	J = base.F64_gt(c2, c3) | base.F64_lt(c2, c3)
p:
	if J == 0 {
		k = b7
		l = cR
		goto c
	}
	goto E
aR:
	aI = *(*float64)(unsafe.Add(a, uint32(aj)))
	if aD&-129 == 67 {
		dX = 0
		dY = *(*int32)(unsafe.Add(a, _consts[1]))
		dZ = *(*int32)(unsafe.Add(a, uint32(dY+base.I32_trunc_sat_f64_u(aI))))
		J = base.B2i32(dZ != dX)
		goto p
	}
	if aD == 4 {
		J = base.F64_ne(aI, float64(0))
		goto p
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0)
	goto p
g:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gP
	goto aL
h:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ca
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gI
	if base.I32_wrap_i64(ca) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(a3)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cb
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gJ
	Fn1040(m, b+1616, b+848, n)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gL
aS:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gN
	goto g
q:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b9
	goto h
b:
	gC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gF
	Fn1160(m, b+1616, b+816, b+800)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gH
	goto g
aI:
	if ak&-129 != 67 {
		goto b
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if gv != 1 {
		goto b
	}
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gz
	Fn584(m, b+1616, b+784, b+768)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gB
	goto g
aH:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if gn != 1 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto G
	}
	n = base.I32_trunc_sat_f64_u(B)
aT:
	if 2147483646 < uint32(n) {
		goto H
	}
	if base.F64_ne(B, base.F64_convert_i32_u(n)) != 0 {
		goto H
	}
	iF = *(*float64)(unsafe.Add(a, uint32(l3)))
	a3 = base.I32_trunc_sat_f64_u(iF)
	am = d + a3
	d8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(d8) <= uint32(n) {
		goto q
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(d9) <= uint32(n) {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(am)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+ea+n<<3)))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = p
	goto h
aJ:
	a1 = j << 3
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(al+j+a1&-64))))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = gk
	iE = *(*float64)(unsafe.Add(a, uint32(al+a1+j&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(r))) = iE
	goto F
aK:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(r))) = c4
	goto F
G:
	if base.F64_gt(B, float64(0)) != 0 {
		goto aV
	}
	a2 = 0
aW:
	n = a2
	goto aT
aV:
	a2 = -1
	goto aW
H:
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gs
	Fn1160(m, b+1616, b+880, b+864)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gu
	goto g
aU:
	if p&4398046511104 != 0 {
		a4 = b + 1616
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto h
aO:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g7
	q = A
	goto d
aN:
	iH = *(*float64)(unsafe.Add(a, uint32(a5)))
	an = base.I32_trunc_sat_f64_u(iH)
	if a6 == an {
		w = 1
		goto f
	}
	ef = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = ao + an
	eg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if eg != a7 {
		goto aX
	}
	if cd == 195 {
		goto aY
	}
	eh = Fn1848(m, a6, an, a7)
	a = m.M
	w = eh
	goto f
aX:
	w = ef
	goto f
aY:
	gS = *(*int64)(unsafe.Add(a, uint32(ap+4)))
	gT = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[17])))
	gU = *(*int64)(unsafe.Add(a, uint32(ap+4)))
	gV = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[17])))
	w = base.B2i32(gS == gT) & base.B2i32(gU == gV)
	goto f
aQ:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g5
	Fn221(m, b+1616, l1, b+720, b+704, b+688)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	q = A
	goto d
aP:
	iI = *(*float64)(unsafe.Add(a, uint32(a8)))
	aq = base.I32_trunc_sat_f64_u(iI)
	if a9 == aq {
		K = 1
		goto o
	}
	ei = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = bb + aq
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ej != ba {
		au = ei
		goto r
	}
	if ce == 195 {
		goto aZ
	}
	ek = Fn1848(m, a9, aq, ba)
	a = m.M
	K = ek
	goto o
r:
	K = au
	goto o
aZ:
	ar = bc + 4
	as = bb + 80524
	at = 22
a0:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bf = base.B2i32(bd == be)
	if bd != be {
		au = bf
		goto r
	}
	bg = 1
	if at != 0 {
		ar = ar + bg
		as = as + bg
		at = at + -1
		goto a0
	}
	au = bf
	goto r
aa:
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hq
	Fn1867(m, b+1616, b+672, 68168, 1272720)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cm
	cn = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ck
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hr
	Fn1159(m, b+1888, b+656, b+640, b+624)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto ad
ab:
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bj = 72
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[3]))))
	av = bi * 12
	L = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
	eq = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5])))
	if uint32(eq) <= uint32(L) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4]))) = L + bk
	er = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(er+int32(uint32(L)>>4)))) = uint8(bj)
	N = L
a2:
	O = d + N
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = -536561674272240
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(N)
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hg
	Fn804(m, b+1616, b+544, b+528)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hk
	goto ac
a1:
	es = Fn1760(m, bk, bj)
	a = m.M
	N = es
	goto a2
ae:
	c6 = float64(1)
	goto af
y:
	Fn1758(m, 42, 68032)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1758(m, 42, 68032)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hF
	goto ai
aj:
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h6
	Fn1867(m, b+1648, b+352, 68168, 1272864)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h9
	Fn1159(m, b+1696, b+336, b+320, b+304)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto w
ak:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bn = 72
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[3]))))
	aw = bm * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4])))
	eD = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[5])))
	if uint32(eD) <= uint32(Q) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4]))) = Q + bo
	eE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eE+int32(uint32(Q)>>4)))) = uint8(bn)
	x = Q
a4:
	R = d + x
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hX
	bp = b + 224
	g = *(*float64)(unsafe.Add(a, uint32(bp)))
	cy = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	cz = cy + -1
	if 3 < uint64(cz) {
		goto s
	}
	switch base.I32_wrap_i64(cz) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto a5
	}
	cA = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cA) {
		goto a6
	}
	cB = cA
a7:
	X = cB
I:
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = eJ + x
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
	if X == 0 {
		goto a8
	}
	cD = X
a9:
	*(*int64)(unsafe.Add(a, uint32(bt+eI)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(x)
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hY
	Fn804(m, b+1616, b+208, b+192)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = h2
	goto al
a3:
	eF = Fn1760(m, bo, bn)
	a = m.M
	x = eF
	goto a4
s:
	X = cy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto I
a5:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto s
	}
ba:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	bs = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bb:
	X = base.I64_extend_i32_u(bs) | -2212217395085312
	goto I
a6:
	cB = 9221120237041090560
	goto a7
J:
	eG = 0
	bq = Fn1738(m, eG, 4)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = bq + eH
	cC = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(g, float64(0))
	if uint64(cC) < 4294967296 {
		goto bc
	}
	br = 2
bd:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = br
	bs = bq
	goto bb
bc:
	br = 1
	goto bd
a8:
	cD = -2243003720663040
	goto a9
an:
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ir
	Fn1867(m, b+1616, b+160, 68168, 1272936)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cO
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = is
	Fn1159(m, b+1616, b+144, b+128, b+112)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto z
ao:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bw = 72
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[3]))))
	ay = bv * 12
	S = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[4])))
	eR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[5])))
	if uint32(eR) <= uint32(S) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[4]))) = S + bx
	eS = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eS+int32(uint32(S)>>4)))) = uint8(bw)
	y = S
bf:
	T = d + y
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	il = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = im
	by = b + 32
	h = *(*float64)(unsafe.Add(a, uint32(by)))
	cH = *(*int64)(unsafe.Add(a, uint32(by)+8))
	cI = cH + -1
	if 3 < uint64(cI) {
		goto t
	}
	switch base.I32_wrap_i64(cI) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bg
	}
	cJ = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cJ) {
		goto bh
	}
	cK = cJ
bi:
	Z = cK
K:
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = eX + y
	*(*int32)(unsafe.Add(a, uint32(bC))) = 1
	if Z == 0 {
		goto bj
	}
	cM = Z
bk:
	*(*int64)(unsafe.Add(a, uint32(bC+eW)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	cN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cN
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(y)
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = in
	Fn804(m, b+1616, b+16, b)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto z
be:
	eT = Fn1760(m, bx, bw)
	a = m.M
	y = eT
	goto bf
t:
	Z = cH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto K
bg:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bl
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto t
	}
bl:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	bB = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bm:
	Z = base.I64_extend_i32_u(bB) | -2212217395085312
	goto K
bh:
	cK = 9221120237041090560
	goto bi
L:
	eU = 0
	bz = Fn1738(m, eU, 4)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	az = bz + eV
	cL = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(h, float64(0))
	if uint64(cL) < 4294967296 {
		goto bn
	}
	bA = 2
bo:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bA
	bB = bz
	goto bm
bn:
	bA = 1
	goto bo
bj:
	cM = -2243003720663040
	goto bk
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bT, b, bU, bV, D, bW, bX, f, d, bY, g, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, E, cf, cg, ch, F int32
	var ci, cj, G, ck, cl, h, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, H, cD, cE, ah, r, ai, v, cF, cG int32
	var cH, cI, cJ, cK, w, cL, cM, cN, cO, cP, cQ, cR, aj, I, x, J int32
	var cS, ak, i, j, K, L, cT, cU, cV, al, cW, cX, cY, cZ, c0, N int32
	var c1, c2, c3, y, O, c4, c5, c6, z, c7, c8, c9, da, db, P, dc int32
	var dd, de, A, Q, df, dg, dh, di, dj, q, dk, e, am, an, dl, R int32
	var dm, ao, ap, aq, n, ar, S, dn, do, dp, as, dq, dr, ds, dt, du int32
	var T, dv, dw, U, dx, dy, dz, dA, dB, dC, V, dD, dE, dF, k, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, at int32
	var l, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb int32
	var c, au, av, ec, ed, ee, ef, aw, ax, eg, eh, ay, az, aA, ei, ej int64
	var ek, el, W, aB, aC, em, en, eo, ep, eq, er, aD, aE, es, et, aF int64
	var aG, aH, eu, ev, ew, ex, aI, aJ, ey, ez, eA, eB, eC, eD, aK, aL int64
	var eE, eF, aM, eG, aN, aO, eH, eI, eJ, eK, eL, eM, aP, eN, eO, aQ int64
	var B, eP, eQ, eR, eS, eT, aR, eU, eV, aS, eW, eX, aT, aU, eY, eZ int64
	var e0, e1, aV, e2, aW, e3, e4, e5, e6, e7, e8, o, aX, aY, e9, fa int64
	var fb, fc, fd, fe, aZ, ff, fg, X, fh, fi, a0, fj, fk, a1, fl, fm int64
	var Y, a2, a3, a4, fn, fo, fp, fq, fr, fs, ft, fu, fv, a5, a6, a7 int64
	var a8, fw, fx, fy, fz, fA, fB, fC, fD, a9, ba, fE, fF, fG, fH, fI int64
	var fJ, fK, fL, Z, fM, fN, fO, aa, fP, fQ, s, bb, fR, fS, fT, fU int64
	var p, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, bc int64
	var ab, f9, bd, ga, gb, be, bf, ac, gc, gd, ge, gf, gg, bg, gh, bh int64
	var gi, gj, bi, gk, gl, bj, bk, gm, gn, bl, gp, gq, bm, gr, gs, bn int64
	var gt, gu, bo, bp, gv, gw, bq, gx, gy, br, bs, gz, gA, bt, bu, gB int64
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, bv, gL, gM, bw, gN, gO, bx int64
	var gP, gQ, by, bz, bA, gR, gS, gT, gU, gV, gW, gX, gY, bB, bC int64
	var gZ, t, g0, g1, ad, g2, g3, g4, g5, C, g6, g7, g8, g9, ha, bD float64
	var bE, bF, bG, ae, hb, bH, bI, bJ, bK, af, hc, bL, bM, bN, bO, ag float64
	var hd, he, hf, bP, hg, u, hh, hi, hj, bQ, hk, hl, hm, hn, ho, hp float64
	var hq, hr, hs, bR, bS float64
	_, _ = cH, cO
	bT = m.G0
	b = bT - 4096
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bU-(b+2048)) < 131073 {
		goto w
	}
	Fn390(m, b+2048)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
w:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D < 6 {
		goto g
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gZ) == 0) != 0 {
		goto g
	}
	if D|128 == 195 {
		goto g
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = au
	av = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = av
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = au
	Fn795(m, b+2032, b+1312, b+1296)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
I:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aw
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eh
	Fn740(m, b+2016, b+1280, b+1264)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ay = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ay
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = t
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l1
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = az
	g0 = *(*float64)(unsafe.Add(a, uint32(d)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = g0
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+640)))
	g1 = *(*float64)(unsafe.Add(a, uint32(d)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = az
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aA
	el = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = el
	Fn1171(m, l2, b+1248, b+1232, b+1216)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if W&-129 != 67 {
		goto x
	}
	g = base.I32_trunc_sat_f64_u(ad)
	bZ = *(*int32)(unsafe.Add(a, _consts[18]))
	if bZ != g {
		goto J
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = b0
J:
	b1 = *(*int32)(unsafe.Add(a, _consts[20]))
	if b1 != g {
		goto K
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = b2
K:
	b3 = *(*int32)(unsafe.Add(a, _consts[22]))
	if b3 != g {
		goto L
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = b4
L:
	b5 = *(*int32)(unsafe.Add(a, _consts[24]))
	if b5 != g {
		goto M
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = b6
M:
	b7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b7 != g {
		goto N
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = b8
N:
	b9 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b9 != g {
		goto O
	}
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = ca
O:
	cb = *(*int32)(unsafe.Add(a, _consts[30]))
	if cb != g {
		goto P
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = cc
P:
	cd = *(*int32)(unsafe.Add(a, _consts[32]))
	if cd != g {
		goto x
	}
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = ce
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = W
	E = base.I32_wrap_i64(W)
	if E < 6 {
		goto h
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0)&base.B2i32(E == 7) != 0 {
		goto h
	}
	if E|128 == 195 {
		goto h
	}
	aB = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aC
	em = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aC
	Fn795(m, b+1632, b+1200, b+1184)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ep
Q:
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aD
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aD
	es = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = et
	Fn740(m, b+2000, b+1168, b+1152)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = t
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aF
	g2 = *(*float64)(unsafe.Add(a, uint32(d)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = g2
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+688)))
	g3 = *(*float64)(unsafe.Add(a, uint32(d)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aG
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aH
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ex
	Fn1171(m, l3, b+1136, b+1120, b+1104)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F < 6 {
		goto i
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g4) == 0) != 0 {
		goto i
	}
	if F|128 == 195 {
		goto i
	}
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aI
	aJ = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aJ
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ey
	Fn795(m, b+1632, b+1088, b+1072)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eB
R:
	aK = 4680248265000615936
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aL
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eF
	Fn740(m, b+1632, b+1056, b+1040)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aM
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eG
	G = base.I32_wrap_i64(aM)
	if G < 6 {
		goto j
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g5) == 0) != 0 {
		goto j
	}
	if G|128 == 195 {
		goto j
	}
	aN = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aO
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aO
	Fn795(m, b+1632, b+1024, b+1008)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eK
S:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aP
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eO
	aQ = 4680475314151751680
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aP
	Fn740(m, b+1984, b+992, b+976)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B&-129 != 67 {
		goto T
	}
	h = base.I32_trunc_sat_f64_u(C)
	cm = *(*int32)(unsafe.Add(a, _consts[18]))
	if cm != h {
		goto U
	}
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = cn
U:
	co = *(*int32)(unsafe.Add(a, _consts[20]))
	if co != h {
		goto V
	}
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = cp
V:
	cq = *(*int32)(unsafe.Add(a, _consts[22]))
	if cq != h {
		goto W
	}
	cr = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cr
W:
	cs = *(*int32)(unsafe.Add(a, _consts[24]))
	if cs != h {
		goto X
	}
	ct = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = ct
X:
	cu = *(*int32)(unsafe.Add(a, _consts[26]))
	if cu != h {
		goto Y
	}
	cv = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = cv
Y:
	cw = *(*int32)(unsafe.Add(a, _consts[28]))
	if cw != h {
		goto Z
	}
	cx = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = cx
Z:
	cy = *(*int32)(unsafe.Add(a, _consts[30]))
	if cy != h {
		goto aa
	}
	cz = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = cz
aa:
	cA = *(*int32)(unsafe.Add(a, _consts[32]))
	if cA != h {
		goto ab
	}
	cB = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = cB
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = C
y:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eT
	Fn1037(m, b+1952, b+960, b+944)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if H < 6 {
		goto d
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g7) == 0) != 0 {
		goto d
	}
	if H|128 == 195 {
		goto d
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aR
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eV
	aS = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aR
	Fn795(m, b+1936, b+928, b+912)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
ac:
	aT = 4680353268361068544
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aU
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aU
	Fn740(m, b+1632, b+896, b+880)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l3))) = e1
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aV
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e2
	ah = 0
	aW = aV & 4294967295
	if aW != 7 {
		w = ah
		goto k
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	r = base.I32_trunc_sat_f64_u(g8)
	ai = f + r
	v = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+6)))
	if v == 0 {
		w = r
		goto k
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e4
	cF = Fn826(m, b+864)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		w = r
		goto k
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = *(*int32)(unsafe.Add(a, _consts[15]))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cI+cJ+v*24)+22)))
	if cK == 0 {
		goto ad
	}
	w = r
k:
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e6
	Fn846(m, b+1632, b+848)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e8
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	cM = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(g9))))
	aj = ah
	I = w
	x = 65536
	J = cM
ae:
	cS = *(*int32)(unsafe.Add(a, _consts[16]))
	if J == 0 {
		goto af
	}
	ak = f + I
	i = aj + f + 9
	j = 0
	K = f
ag:
	if x != 65536 {
		goto ah
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	L = f + base.I32_trunc_sat_f64_u(ha)
	cT = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(cT) <= uint32(j) {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(cU) <= uint32(j) {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o = *(*int64)(unsafe.Add(a, uint32(K+cV)))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = o
m:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fa
aj:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+6)))
	if x == cY {
		goto e
	}
	if aW != 7 {
		goto ak
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if cZ == cS {
		goto e
	}
ak:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fe
	Fn713(m, b+1488, b+832, b+816)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(aZ+-1) {
		goto al
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto e
	}
b:
	at = j + 1
	if J != at {
		i = i + 12
		j = at
		K = K + 8
		goto ag
	}
af:
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bC&-129 != 67 {
		goto z
	}
	l = base.I32_trunc_sat_f64_u(bS)
	dW = *(*int32)(unsafe.Add(a, _consts[18]))
	if dW != l {
		goto am
	}
	dX = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = dX
am:
	dY = *(*int32)(unsafe.Add(a, _consts[20]))
	if dY != l {
		goto an
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dZ
an:
	d0 = *(*int32)(unsafe.Add(a, _consts[22]))
	if d0 != l {
		goto ao
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = d1
ao:
	d2 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d2 != l {
		goto ap
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = d3
ap:
	d4 = *(*int32)(unsafe.Add(a, _consts[26]))
	if d4 != l {
		goto aq
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = d5
aq:
	d6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if d6 != l {
		goto ar
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = d7
ar:
	d8 = *(*int32)(unsafe.Add(a, _consts[30]))
	if d8 != l {
		goto as
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = d9
as:
	ea = *(*int32)(unsafe.Add(a, _consts[32]))
	if ea != l {
		goto z
	}
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = eb
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*float64)(unsafe.Add(a, uint32(l0))) = bS
	m.G0 = b + 4096
	return
a:
	return
g:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ef
	goto I
h:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = er
	goto Q
i:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eD
	goto R
j:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eM
	goto S
d:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eX
	goto ac
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = B
	if B != 1 {
		goto y
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if eP != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_add(C, g6)
	goto d
ad:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	cR = *(*int32)(unsafe.Add(a, uint32(cP+cQ+v*24)+8))
	aj = cR + 8
	I = r
	x = v
	J = cN
	goto ae
l:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aY
	goto m
ah:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if cW&4 == 0 {
		goto b
	}
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aX == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aX
	cX = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(cX)
	goto aj
ai:
	if o&4398046511104 != 0 {
		al = b + 1632
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = t
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fi
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a0
	hb = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = hb
	if a0 != 6 {
		goto at
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fk
	Fn993(m, b+1472, b+704)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(a1+-1) {
		goto au
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto A
	}
B:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fF = *(*int64)(unsafe.Add(a, uint32(l4)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fE
	Fn1159(m, b+1632, b+592, b+576, b+560)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fJ
av:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fL
aw:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Z
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fM
	if 1 < uint64(Z+-1) {
		goto ax
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto C
	}
	goto b
al:
	if aZ == 0 {
		goto b
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fg
	N = b + 800
	X = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if X != 1 {
		goto ay
	}
	bF = *(*float64)(unsafe.Add(a, uint32(N)))
	bG = float64(0)
	y = base.F64_gt(bF, bG) | base.F64_lt(bF, bG)
n:
	if y == 0 {
		goto b
	}
	goto e
ay:
	ae = *(*float64)(unsafe.Add(a, uint32(N)))
	if X&-129 == 67 {
		c1 = 0
		c2 = *(*int32)(unsafe.Add(a, _consts[1]))
		c3 = *(*int32)(unsafe.Add(a, uint32(c2+base.I32_trunc_sat_f64_u(ae))))
		y = base.B2i32(c3 != c1)
		goto n
	}
	if X == 4 {
		y = base.F64_ne(ae, float64(0))
		goto n
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0)
	goto n
at:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a5
	Fn1867(m, b+1872, b+784, 66696, 1259544)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = a8
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	fy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fB
	Fn1166(m, b+1632, b+768, b+752, b+736, b+720)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fD
	goto aw
A:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	Fn1867(m, b+1632, b+672, 66696, 1099416)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	hc = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = hc
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ft
	Fn1166(m, b+1632, b+656, b+640, b+624, b+608)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fv
	goto av
au:
	if a1 == 0 {
		goto B
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fm
	O = b + 688
	Y = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if Y != 1 {
		goto az
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(O)))
	bK = float64(0)
	z = base.F64_gt(bJ, bK) | base.F64_lt(bJ, bK)
o:
	if z == 0 {
		goto B
	}
	goto A
az:
	af = *(*float64)(unsafe.Add(a, uint32(O)))
	if Y&-129 == 67 {
		c4 = 0
		c5 = *(*int32)(unsafe.Add(a, _consts[1]))
		c6 = *(*int32)(unsafe.Add(a, uint32(c5+base.I32_trunc_sat_f64_u(af))))
		z = base.B2i32(c6 != c4)
		goto o
	}
	if Y == 4 {
		z = base.F64_ne(af, float64(0))
		goto o
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(af) != 0)
	goto o
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if Q == 72 {
		goto aA
	}
	if Q != 7 {
		goto aB
	}
	hd = *(*float64)(unsafe.Add(a, uint32(l4)))
	if I != base.I32_trunc_sat_f64_u(hd) {
		goto c
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+6)))
	if x != df {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	he = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if dg != base.I32_trunc_sat_f64_u(he) {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dh != di {
		goto c
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if dj&1 != 0 {
		goto c
	}
	fP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fQ
	q = b + 1904
	dk = m.G0
	e = dk - 48
	m.G0 = e
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	hf = *(*float64)(unsafe.Add(a, uint32(b+480)))
	an = am + base.I32_trunc_sat_f64_u(hf)
	dl = *(*int32)(unsafe.Add(a, uint32(an)+12))
	R = am + dl
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	if dm != 0 {
		goto aC
	}
	ao = R + j*20
	bP = *(*float64)(unsafe.Add(a, uint32(ao)+8))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+17)))
	if s != 58 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = s
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = bP
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = s
	bb = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(e))) = bb
	Fn1847(m, e+32, e)
	a = m.M
	fR = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(q))) = fS
D:
	m.G0 = e + 48
aE:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ac
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gc
	if ac&4294967167 != 67 {
		goto b
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gg
	Fn1178(m, b+1632, b+400)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gh
	T = base.I32_wrap_i64(bg)
	if T < 6 {
		goto p
	}
	hk = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.B2i32(T == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hk) == 0) != 0 {
		goto p
	}
	if T|128 == 195 {
		goto p
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gj
	bi = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	Fn795(m, b+1856, b+384, b+368)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
aF:
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bj
	bk = 4680476963419193344
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gn
	Fn740(m, b+1840, b+352, b+336)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if U < 6 {
		goto q
	}
	hl = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hl) == 0) != 0 {
		goto q
	}
	if U|128 == 195 {
		goto q
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bl
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gq
	bm = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	Fn795(m, b+1824, b+320, b+304)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
aG:
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bn
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gu
	bo = 4680348320558743552
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	Fn740(m, b+1808, b+288, b+272)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if (base.I32_wrap_i64(ac)|128)&255 == 195 {
		goto aH
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bp
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gw
	bq = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	Fn795(m, b+1792, b+256, b+240)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
aI:
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gA
	Fn740(m, b+1776, b+224, b+208)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hm = *(*float64)(unsafe.Add(a, uint32(d)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = hm
	hn = *(*float64)(unsafe.Add(a, uint32(d)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = hn
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(d)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bt
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(d)+688)))
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bu
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gE
	Fn1171(m, b+1728, b+192, b+176, b+160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if gF != 1 {
		goto E
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if gG != 1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	ho = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	hp = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_add(ho, hp)
r:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gO
aJ:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bx
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gQ
	by = 4680353268361068544
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	Fn740(m, b+1680, b+80, b+64)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if bA&4294967167 != 67 {
		goto aK
	}
	if bz&4294967167 != 67 {
		goto s
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b))) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gU
	Fn1843(m, b+1632, b+16, b)
	a = m.M
aL:
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bB
	*(*float64)(unsafe.Add(a, uint32(l3))) = bR
	if bB&-129 != 67 {
		goto b
	}
	k = base.I32_trunc_sat_f64_u(bR)
	dG = *(*int32)(unsafe.Add(a, _consts[18]))
	if dG != k {
		goto aM
	}
	dH = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = dH
aM:
	dI = *(*int32)(unsafe.Add(a, _consts[20]))
	if dI != k {
		goto aN
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dJ
aN:
	dK = *(*int32)(unsafe.Add(a, _consts[22]))
	if dK != k {
		goto aO
	}
	dL = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dL
aO:
	dM = *(*int32)(unsafe.Add(a, _consts[24]))
	if dM != k {
		goto aP
	}
	dN = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dN
aP:
	dO = *(*int32)(unsafe.Add(a, _consts[26]))
	if dO != k {
		goto aQ
	}
	dP = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = dP
aQ:
	dQ = *(*int32)(unsafe.Add(a, _consts[28]))
	if dQ != k {
		goto aR
	}
	dR = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = dR
aR:
	dS = *(*int32)(unsafe.Add(a, _consts[30]))
	if dS != k {
		goto aS
	}
	dT = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = dT
aS:
	dU = *(*int32)(unsafe.Add(a, _consts[32]))
	if dU != k {
		goto aT
	}
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = dV
aT:
	goto b
ax:
	if Z == 0 {
		goto b
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fO
	P = b + 544
	aa = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if aa != 1 {
		goto aU
	}
	bN = *(*float64)(unsafe.Add(a, uint32(P)))
	bO = float64(0)
	A = base.F64_gt(bN, bO) | base.F64_lt(bN, bO)
t:
	if A == 0 {
		goto b
	}
	goto C
aU:
	ag = *(*float64)(unsafe.Add(a, uint32(P)))
	if aa&-129 == 67 {
		dc = 0
		dd = *(*int32)(unsafe.Add(a, _consts[1]))
		de = *(*int32)(unsafe.Add(a, uint32(dd+base.I32_trunc_sat_f64_u(ag))))
		A = base.B2i32(de != dc)
		goto t
	}
	if aa == 4 {
		A = base.F64_ne(ag, float64(0))
		goto t
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto t
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bQ
	goto aE
f:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ab
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f9
	if base.I32_wrap_i64(ab) != 0 {
		be = ab
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(ar)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ga
	Fn1040(m, b+1888, b+496, n)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	be = gb
aV:
	hj = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bf = be
	bQ = hj
	goto F
u:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bc
	goto f
v:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	bf = f8
	bQ = hi
	goto F
c:
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f7
	Fn1160(m, b+1632, b+464, b+448)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto v
aB:
	if Q&-129 != 67 {
		goto c
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if fZ != 1 {
		goto c
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f3
	Fn584(m, b+1632, b+432, b+416)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto v
aA:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if fU != 1 {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto G
	}
	n = base.I32_trunc_sat_f64_u(u)
aW:
	if 2147483646 < uint32(n) {
		goto H
	}
	if base.F64_ne(u, base.F64_convert_i32_u(n)) != 0 {
		goto H
	}
	hh = *(*float64)(unsafe.Add(a, uint32(l4)))
	ar = base.I32_trunc_sat_f64_u(hh)
	S = f + ar
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(dn) <= uint32(n) {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(do) <= uint32(n) {
		goto u
	}
	dp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	p = *(*int64)(unsafe.Add(a, uint32(f+dp+n<<3)))
	if p == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(p) {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = p
	goto f
aC:
	ap = j << 3
	fT = int64(*(*uint8)(unsafe.Add(a, uint32(R+j+ap&-64))))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fT
	hg = *(*float64)(unsafe.Add(a, uint32(R+ap+j&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(q))) = hg
	goto D
aD:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(q))) = bP
	goto D
G:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aY
	}
	aq = 0
aZ:
	n = aq
	goto aW
aY:
	aq = -1
	goto aZ
H:
	fV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fY
	Fn1160(m, b+1632, b+528, b+512)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto v
aX:
	if p&4398046511104 != 0 {
		as = b + 1632
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
p:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gl
	goto aF
q:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gs
	goto aG
aH:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gy
	goto aI
E:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gK
	Fn1037(m, b+1712, b+144, b+128)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if V < 6 {
		goto r
	}
	hq = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hq) == 0) != 0 {
		goto r
	}
	if V|128 == 195 {
		goto r
	}
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bv
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gM
	bw = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	Fn795(m, b+1696, b+112, b+96)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aJ
s:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gY
	Fn845(m, b+1632, b+48, b+32)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aL
aK:
	if bA != 1 {
		goto s
	}
	if bz != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	hr = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	hs = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(hr, hs)
	goto b
}
func Fn272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cU, b, cV, cW, d, f, T, U, cX, cY, cZ, v, V, c0, c1, c2 int32
	var w, c3, c4, W, c5, c6, c7, x, X, c8, c9, da, y, db, dc, dd int32
	var de, df, Y, dg, dh, di, z, dj, dk, aV, dl, dm, Z, dn, do, dp int32
	var A, dq, aW, aX, aa, B, dr, ds, dt, du, o, dv, aY, C, aZ, a0 int32
	var a1, a2, ab, D, dw, dx, dy, dz, p, dA, a3, E, a4, dB, a5, dC int32
	var a6, a7, ac, F, dD, dE, dF, dG, G, dH, dI, H, a8, a9, ba, e int32
	var dJ, dK, bb, dL, dM, g, dN, q, ad, bc, ae, dO, dP, dQ, af, ag int32
	var ah, dR, dS, bd, be, dT, dU, dV, bf, dW, bg, bh, ai, I, dX, dY int32
	var dZ, d0, J, d1, d2, K, bi, bj, bk, h, d3, d4, bl, d5, d6, i int32
	var d7, r, aj, bm, ak, d8, d9, ea, al, am, an, eb, ec, bn, bo, ed int32
	var ee, bp, ef, bq, br, ao, L, eg, eh, ei, ej, N, ek, el, O, bs int32
	var bt, bu, k, em, en, bv, eo, ep, j, eq, s, ap, bw, aq, er, es int32
	var et, ar, as, at, eu, ev, bx, by, ew, au, ex, ey, ez, P, eA, eB int32
	var bz, eC, eD, eE, eF, eG, av, eH, eI, eJ, Q, eK, eL, eM, eN, eO int32
	var bA, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var c, eZ, e0, aw, e1, l, e2, e3, e4, ax, e5, e6, e7, e8, e9, fa int64
	var bB, bC, bD, fb, fc, ay, az, fd, fe, ff, aA, fg, fh, fi, fj, bE int64
	var bF, fk, fl, fm, fn, aB, aC, bG, bH, fo, fp, fq, fr, bI, fs, ft int64
	var aD, fu, fv, bJ, bK, fw, fx, bL, fy, t, bM, fz, fA, bN, bO, bP int64
	var bQ, fB, fC, fD, aE, fE, fF, aF, fG, fH, fI, fJ, bR, n, bS, bT int64
	var fK, fL, bU, bV, fM, bW, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int64
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, bX, bY, f7, bZ, f8, f9 int64
	var ga, gb, gc, R, gd, ge, gf, gg, gh, gi, gj, b0, b1, gk, b2, gl int64
	var gm, gn, gp, gq, gr, gs, aG, gt, gu, gv, gw, gx, gy, gz, gA, gB int64
	var gC, gD, b3, b4, gE, gF, gG, gH, b5, gI, gJ, aH, gK, gL, b6, b7 int64
	var gM, gN, gO, gP, b8, b9, gQ, gR, ca, cb, cc, cd, ce, gS, cf, cg int64
	var gT, gU, gV, gW, ch, ci, gX, gY, gZ, g0, g1, g2, cj, g3, aI, aJ int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, ck int64
	var S, aK, aL, cl, cm, aM, he, aN, cn, co, cp, cq, aO, cr, cs, ct float64
	var cu, aP, cv, cw, cx, cy, aQ, cz, cA, cB, cC, aR, u, cD, cE, cF float64
	var cG, cH, aS, cI, hf, hg, hh, hi, hj, hk, hl, hm, hn, cJ, cK, cL float64
	var aT, cM, ho, cN, cO, cP, cQ, cR, aU, hp, cS, cT, hq, hr float64
	cU = m.G0
	b = cU - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cV-(b+1616)) < 131073 {
		goto o
	}
	Fn390(m, b+1616)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	S = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+608)))
	aK = *(*float64)(unsafe.Add(a, uint32(f)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = base.I64_extend_i32_u(T) & 255
	if 1 < uint32((T+-1)&255) {
		goto C
	}
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto p
	}
	aN = aL
	l = 7
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = l
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e2
	if 1 < uint64(l+-1) {
		goto D
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = S
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(f)+656)))
	hr = *(*float64)(unsafe.Add(a, uint32(f)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g3
	Fn1867(m, b+3680, b+80, 67512, 1145496)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aI
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hb
	Fn1696(m, b+3680, b+64, b+48, b+32, b+16, b)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
b:
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eY == 0 {
		goto E
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hd
F:
	m.G0 = b + 3696
	return
a:
	return
t:
	aN = float64(0)
	l = 7
	goto q
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = S
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+608)))
	he = *(*float64)(unsafe.Add(a, uint32(f)+600))
	aN = he
	l = e1
	goto q
C:
	if T&255 == 0 {
		goto t
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e0
	U = b + 1136
	aw = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if aw != 1 {
		goto G
	}
	cl = *(*float64)(unsafe.Add(a, uint32(U)))
	cm = float64(0)
	v = base.F64_gt(cl, cm) | base.F64_lt(cl, cm)
e:
	if v == 0 {
		goto t
	}
	goto p
G:
	aM = *(*float64)(unsafe.Add(a, uint32(U)))
	if aw&-129 == 67 {
		cX = 0
		cY = *(*int32)(unsafe.Add(a, _consts[1]))
		cZ = *(*int32)(unsafe.Add(a, uint32(cY+base.I32_trunc_sat_f64_u(aM))))
		v = base.B2i32(cZ != cX)
		goto e
	}
	if aw == 4 {
		v = base.F64_ne(aM, float64(0))
		goto e
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(aM) != 0)
	goto e
r:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e6
	Fn1867(m, b+1584, b+1104, 80112, 1144704)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fa
	Fn1867(m, b+3680, b+1088, 80136, 1144776)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bB
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bD+-1) {
		goto H
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l4)))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto u
	}
	goto b
D:
	if l == 0 {
		goto s
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e4
	V = b + 1120
	ax = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if ax != 1 {
		goto I
	}
	cp = *(*float64)(unsafe.Add(a, uint32(V)))
	cq = float64(0)
	w = base.F64_gt(cp, cq) | base.F64_lt(cp, cq)
f:
	if w == 0 {
		goto s
	}
	goto r
I:
	aO = *(*float64)(unsafe.Add(a, uint32(V)))
	if ax&-129 == 67 {
		c0 = 0
		c1 = *(*int32)(unsafe.Add(a, _consts[1]))
		c2 = *(*int32)(unsafe.Add(a, uint32(c1+base.I32_trunc_sat_f64_u(aO))))
		w = base.B2i32(c2 != c0)
		goto f
	}
	if ax == 4 {
		w = base.F64_ne(aO, float64(0))
		goto f
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(aO) != 0)
	goto f
u:
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = az
	fd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fd
	if 1 < uint64(az+-1) {
		goto J
	}
	cv = *(*float64)(unsafe.Add(a, uint32(l5)))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) != 1 {
		goto g
	}
v:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l5))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fj
	Fn1867(m, b+3680, b+1040, 82544, 1144848)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bE
	fk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fl
	Fn1157(m, b+1504, b+1024, b+1008)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fn
	Fn1867(m, b+3680, b+992, 91528, 1144920)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aB
	Fn1867(m, b+1472, b+976, 66672, 1273008)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bH
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fr
	Fn1159(m, b+1568, b+960, b+944, b+928)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(bI+-1) {
		goto K
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) == 1 {
		goto w
	}
x:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bL
L:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fy
	t = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = t
	u = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bM = t & 4294967295
	if bM == 7 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = 4607182418800017408
N:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fA
	Fn1867(m, b+3680, b+848, 91528, 1145064)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bO
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bP
	bQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bN
	fB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fB
	Fn1162(m, b+3680, b+832, b+816, b+800)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aE
	if 1 < uint64(aE+-1) {
		goto O
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) != 1 {
		goto h
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = S
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f2
	hi = *(*float64)(unsafe.Add(a, uint32(f)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = hi
	hj = *(*float64)(unsafe.Add(a, uint32(l5)))
	hk = *(*float64)(unsafe.Add(a, uint32(l4)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bf = b + 3680
	dW = 3
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[3]))))
	ai = bg * 12
	I = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	dX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	if uint32(dX) <= uint32(I) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4]))) = I + bh
	dY = *(*int32)(unsafe.Add(a, _consts[6]))
	dZ = 7
	*(*uint8)(unsafe.Add(a, uint32(dY+int32(uint32(I)>>4)))) = uint8(dZ)
	J = I
Q:
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bf))) = base.F64_convert_i32_u(J)
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = d2 + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(dW)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(d1)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	bi = J + 16
	bj = 2147483647
	if uint32(bi) < uint32(bj) {
		goto R
	}
	bk = bj
S:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bk
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f6
	hl = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	h = d + base.I32_trunc_sat_f64_u(hl)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(f4)
	d3 = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(d3)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(f3)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681058605070286848
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = hk
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = hj
	d4 = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(d4)
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if bl != 0 {
		goto T
	}
	d5 = 0
	d6 = m.G0
	i = d6 - 32
	m.G0 = i
	d7 = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[36])))
	aj = Fn1828(m, r, r)
	a = m.M
	bm = r << 3
	if bm == d5 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = *(*int32)(unsafe.Add(a, uint32(ak+aj)+4))
	base.MemoryCopy(m, ak+d8, ak+92032, bm)
U:
	if r < 1 {
		goto V
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	al = 92032
	am = d9
	an = ea
W:
	bX = *(*int64)(unsafe.Add(a, uint32(an+al)))
	if bX&-8796093022208 != -1618481116086272 {
		bn = an
		goto X
	}
	eb = Fn1837(m, base.I32_wrap_i64(bX))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(eb)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bY
	f7 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = f7
	Fn1834(m, aj, am, i)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = ec
X:
	bo = am + 1
	if r != bo {
		al = al + 8
		am = bo
		an = bn
		goto W
	}
V:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aj)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bZ
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ga
	Fn721(m, b+3680, b+608, 1055928, b+592)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
Y:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gc
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = R
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	gf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gg
	Fn1166(m, b+3680, b+576, b+560, b+544, b+528)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gi
	bp = b + 1408
	ef = 2
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[3]))))
	ao = bq * 12
	L = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4])))
	eg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5])))
	if uint32(eg) <= uint32(L) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4]))) = L + br
	eh = *(*int32)(unsafe.Add(a, _consts[6]))
	ei = 7
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(L)>>4)))) = uint8(ei)
	N = L
aa:
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_convert_i32_u(N)
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[1]))
	O = el + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(ef)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ek)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	bs = N + 16
	bt = 2147483647
	if uint32(bs) < uint32(bt) {
		goto ab
	}
	bu = bt
ac:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bu
	hm = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	k = d + base.I32_trunc_sat_f64_u(hm)
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(em)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 0
	hn = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = hn
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(gj)
	en = 2
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(en)
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if bv != 0 {
		goto ad
	}
	eo = 0
	ep = m.G0
	j = ep - 32
	m.G0 = j
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[39])))
	ap = Fn1828(m, s, s)
	a = m.M
	bw = s << 3
	if bw == eo {
		goto ae
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	er = *(*int32)(unsafe.Add(a, uint32(aq+ap)+4))
	base.MemoryCopy(m, aq+er, aq+92072, bw)
ae:
	if s < 1 {
		goto af
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = 92072
	as = es
	at = et
ag:
	b0 = *(*int64)(unsafe.Add(a, uint32(at+ar)))
	if b0&-8796093022208 != -1618481116086272 {
		bx = at
		goto ah
	}
	eu = Fn1837(m, base.I32_wrap_i64(b0))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(eu)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = b1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b1
	gk = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = gk
	Fn1834(m, ap, as, j)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = ev
ah:
	by = as + 1
	if s != by {
		ar = ar + 8
		as = by
		at = bx
		goto ag
	}
af:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(ap)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b2
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gn
	Fn721(m, b+3680, b+512, 1056000, b+496)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
ai:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gq
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = t
	if 1 < uint64(t+-1) {
		goto aj
	}
	cJ = float64(0)
	if base.F64_gt(u, cJ)|base.F64_lt(u, cJ) == 1 {
		goto z
	}
c:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gW
	Fn1867(m, b+3680, b+160, 82560, 1145424)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ch
	gX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g0
	Fn1164(m, b+3680, b+144, b+128, b+112)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g2
	Fn267(m, b+3680, l1, b+96)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto b
H:
	if bD == 0 {
		goto b
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fc
	W = b + 1072
	ay = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if ay != 1 {
		goto ak
	}
	ct = *(*float64)(unsafe.Add(a, uint32(W)))
	cu = float64(0)
	x = base.F64_gt(ct, cu) | base.F64_lt(ct, cu)
i:
	if x == 0 {
		goto b
	}
	goto u
ak:
	aP = *(*float64)(unsafe.Add(a, uint32(W)))
	if ay&-129 == 67 {
		c5 = 0
		c6 = *(*int32)(unsafe.Add(a, _consts[1]))
		c7 = *(*int32)(unsafe.Add(a, uint32(c6+base.I32_trunc_sat_f64_u(aP))))
		x = base.B2i32(c7 != c5)
		goto i
	}
	if ay == 4 {
		x = base.F64_ne(aP, float64(0))
		goto i
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(aP) != 0)
	goto i
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = 4674136079861809152
	goto v
J:
	if az == 0 {
		goto g
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ff
	X = b + 1056
	aA = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if aA != 1 {
		goto al
	}
	cx = *(*float64)(unsafe.Add(a, uint32(X)))
	cy = float64(0)
	y = base.F64_gt(cx, cy) | base.F64_lt(cx, cy)
j:
	if y != 0 {
		goto v
	}
	goto g
al:
	aQ = *(*float64)(unsafe.Add(a, uint32(X)))
	if aA&-129 == 67 {
		c8 = 0
		c9 = *(*int32)(unsafe.Add(a, _consts[1]))
		da = *(*int32)(unsafe.Add(a, uint32(c9+base.I32_trunc_sat_f64_u(aQ))))
		y = base.B2i32(da != c8)
		goto j
	}
	if aA == 4 {
		y = base.F64_ne(aQ, float64(0))
		goto j
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aQ) != 0)
	goto j
w:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fv
	Fn1867(m, b+3680, b+896, 91528, 1144992)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bJ
	fw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fx
	Fn1160(m, b+1552, b+880, b+864)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto L
K:
	if bI == 0 {
		goto x
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ft
	Y = b + 912
	aD = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if aD != 1 {
		goto am
	}
	cB = *(*float64)(unsafe.Add(a, uint32(Y)))
	cC = float64(0)
	z = base.F64_gt(cB, cC) | base.F64_lt(cB, cC)
k:
	if z == 0 {
		goto x
	}
	goto w
am:
	aR = *(*float64)(unsafe.Add(a, uint32(Y)))
	if aD&-129 == 67 {
		dg = 0
		dh = *(*int32)(unsafe.Add(a, _consts[1]))
		di = *(*int32)(unsafe.Add(a, uint32(dh+base.I32_trunc_sat_f64_u(aR))))
		z = base.B2i32(di != dg)
		goto k
	}
	if aD == 4 {
		z = base.F64_ne(aR, float64(0))
		goto k
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aR) != 0)
	goto k
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	aV = base.I32_trunc_sat_f64_u(u)
	if aV != 0 {
		goto an
	}
	cD = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cD
	if aV == 0 {
		goto b
	}
	goto N
an:
	cD = float64(1)
	goto ao
h:
	fG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fH
	Fn252(m, b+3680, l1, b+768)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fJ
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[3]))))
	aa = aW * 12
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	dr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	if uint32(dr) <= uint32(B) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))) = B + aX
	ds = *(*int32)(unsafe.Add(a, _consts[6]))
	dt = 72
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(B)>>4)))) = uint8(dt)
	o = B
aq:
	dv = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aY + o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	aZ = o + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, aY+aZ, int32(0), int32(32))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d+o))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 72
	cI = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = cI
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[3]))))
	ab = a1 * 12
	D = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	dw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	if uint32(dw) <= uint32(D) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4]))) = D + a2
	dx = *(*int32)(unsafe.Add(a, _consts[6]))
	dy = 72
	*(*uint8)(unsafe.Add(a, uint32(dx+int32(uint32(D)>>4)))) = uint8(dy)
	p = D
as:
	dA = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	E = a3 + p
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	a4 = p + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	base.MemoryFill(m, a3+a4, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(d+p))) = 0
	bR = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bR
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = n
	bS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bS
	bT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	Fn474(m, b+3680, b+752, b+736, b+720)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hf = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	a5 = b + 1440
	dC = 4
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[3]))))
	ac = a6 * 12
	F = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	if uint32(dD) <= uint32(F) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))) = F + a7
	dE = *(*int32)(unsafe.Add(a, _consts[6]))
	dF = 7
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(F)>>4)))) = uint8(dF)
	G = F
au:
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_convert_i32_u(G)
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	H = dI + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(dC)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(dH)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	a8 = G + 16
	a9 = 2147483647
	if uint32(a8) < uint32(a9) {
		goto av
	}
	ba = a9
aw:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ba
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	e = d + base.I32_trunc_sat_f64_u(hg)
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = hh
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	dJ = 18504
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(dJ)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(fL)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(fK)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cI
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = hf
	dK = 4
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(dK)
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if bb != 0 {
		goto ax
	}
	dL = 0
	dM = m.G0
	g = dM - 32
	m.G0 = g
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[41])))
	ad = Fn1828(m, q, q)
	a = m.M
	bc = q << 3
	if bc == dL {
		goto ay
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	dO = *(*int32)(unsafe.Add(a, uint32(ae+ad)+4))
	base.MemoryCopy(m, ae+dO, ae+91968, bc)
ay:
	if q < 1 {
		goto az
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	af = 91968
	ag = dP
	ah = dQ
aA:
	bU = *(*int64)(unsafe.Add(a, uint32(ah+af)))
	if bU&-8796093022208 != -1618481116086272 {
		bd = ah
		goto aB
	}
	dR = Fn1837(m, base.I32_wrap_i64(bU))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(dR)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bV
	fM = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = fM
	Fn1834(m, ad, ag, g)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = dS
aB:
	be = ag + 1
	if q != be {
		af = af + 8
		ag = be
		ah = bd
		goto aA
	}
az:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(ad)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bW
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fP
	Fn721(m, b+3680, b+704, 1055856, b+688)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
aC:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fT
	Fn1867(m, b+1424, b+672, 82544, 1145136)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fX = *(*int64)(unsafe.Add(a, uint32(l5)))
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fW
	Fn1164(m, b+3680, b+656, b+640, b+624)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f1
	goto y
O:
	if aE == 0 {
		goto h
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fF
	Z = b + 784
	aF = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if aF != 1 {
		goto aD
	}
	cG = *(*float64)(unsafe.Add(a, uint32(Z)))
	cH = float64(0)
	A = base.F64_gt(cG, cH) | base.F64_lt(cG, cH)
l:
	if A != 0 {
		goto y
	}
	goto h
aD:
	aS = *(*float64)(unsafe.Add(a, uint32(Z)))
	if aF&-129 == 67 {
		dn = 0
		do = *(*int32)(unsafe.Add(a, _consts[1]))
		dp = *(*int32)(unsafe.Add(a, uint32(do+base.I32_trunc_sat_f64_u(aS))))
		A = base.B2i32(dp != dn)
		goto l
	}
	if aF == 4 {
		A = base.F64_ne(aS, float64(0))
		goto l
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(aS) != 0)
	goto l
ap:
	du = Fn1760(m, aX, 72)
	a = m.M
	o = du
	goto aq
ar:
	dz = Fn1760(m, a2, 72)
	a = m.M
	p = dz
	goto as
at:
	dG = Fn1760(m, a7, 7)
	a = m.M
	G = dG
	goto au
av:
	ba = a8
	goto aw
ax:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bb)
	goto aC
P:
	d0 = Fn1760(m, bh, 7)
	a = m.M
	J = d0
	goto Q
R:
	bk = bi
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bl)
	goto Y
Z:
	ej = Fn1760(m, br, 7)
	a = m.M
	N = ej
	goto aa
ab:
	bu = bs
	goto ac
ad:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bv)
	goto ai
z:
	if bM != 72 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	eA = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(u))))
	cM = base.F64_convert_i32_u(eA)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = cM
	bz = 1
	cN = cM
aF:
	if bz == 0 {
		goto A
	}
	if base.F64_ne(cN, float64(2)) != 0 {
		goto A
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gx
	Fn1867(m, b+1376, b+448, 67200, 1056072)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gB
	Fn273(m, b+3680, b+432, b+416)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
A:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gD
	Fn1867(m, b+3680, b+400, 91496, 1145208)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b3
	Fn1867(m, b+1360, b+384, 83064, 1145280)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gH
	Fn1157(m, b+1520, b+368, b+352)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(b5+-1) {
		goto aG
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto B
	}
d:
	cf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cf
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cg
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	Fn529(m, b+3680, b+192, 82576, b+176, 1056144, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto c
aj:
	if t == 0 {
		goto c
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gs
	au = b + 480
	aG = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if aG != 1 {
		goto aH
	}
	cK = *(*float64)(unsafe.Add(a, uint32(au)))
	cL = float64(0)
	P = base.F64_gt(cK, cL) | base.F64_lt(cK, cL)
m:
	if P == 0 {
		goto c
	}
	goto z
aH:
	aT = *(*float64)(unsafe.Add(a, uint32(au)))
	if aG&-129 == 67 {
		ex = 0
		ey = *(*int32)(unsafe.Add(a, _consts[1]))
		ez = *(*int32)(unsafe.Add(a, uint32(ey+base.I32_trunc_sat_f64_u(aT))))
		P = base.B2i32(ez != ex)
		goto m
	}
	if aG == 4 {
		P = base.F64_ne(aT, float64(0))
		goto m
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(aT) != 0)
	goto m
aE:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gu
	Fn1167(m, b+1392, b+464)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	ho = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bz = base.B2i32(gv == 1)
	cN = ho
	goto aF
B:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if eK != 72 {
		goto aI
	}
	hp = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	eL = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hp))))
	cT = base.F64_convert_i32_u(eL)
aJ:
	if base.F64_gt(cT, float64(0)) == 0 {
		goto d
	}
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if bA == 72 {
		goto aL
	}
	if bA == 0 {
		goto aM
	}
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b8
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b9
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	Fn529(m, b+3680, b+224, 304, b+208, 1145352, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto c
aG:
	if b5 == 0 {
		goto d
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gJ
	av = b + 336
	aH = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if aH != 1 {
		goto aN
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(av)))
	cR = float64(0)
	Q = base.F64_gt(cQ, cR) | base.F64_lt(cQ, cR)
n:
	if Q == 0 {
		goto d
	}
	goto B
aN:
	aU = *(*float64)(unsafe.Add(a, uint32(av)))
	if aH&-129 == 67 {
		eH = 0
		eI = *(*int32)(unsafe.Add(a, _consts[1]))
		eJ = *(*int32)(unsafe.Add(a, uint32(eI+base.I32_trunc_sat_f64_u(aU))))
		Q = base.B2i32(eJ != eH)
		goto n
	}
	if aH == 4 {
		Q = base.F64_ne(aU, float64(0))
		goto n
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(aU) != 0)
	goto n
aO:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gP
	eN = Fn1862(m, b+304, b+288)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != -1 {
		goto d
	}
	goto aK
aI:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gL
	Fn1167(m, b+3680, b+320)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = cS
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = b7
	if b6 != b7 {
		goto aO
	}
	cT = cS
	goto aJ
aM:
	Fn1758(m, 42, 67216)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	hq = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hq))
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ca
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cc
	cd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cd
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ce
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gS
	Fn610(m, b+3680, b+272, b+256, b+240)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto c
E:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
	goto F
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ce, b, cf, cg, ch, f, al, am, P, z, ci, cj, ck, cl, w, cm int32
	var an, A, ao, e, B, n, cn, co, cp, cq, cr, cs, ct, cu, ap, o int32
	var aq, Q, cv, cw, cx, ar, cy, cz, cA, as, p, at, R, cB, cC, cD int32
	var au, cE, cF, cG, cH, cI, av, aw, S, C, cJ, cK, cL, x, D, ax int32
	var cM, ay, cN, T, az, aA, cO, cP, aB, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, U, aC, c3, c4, aD, c5, V, aE, aF, c6 int32
	var c7, c8, c9, da, db, dc, aG, aH, W, E, dd, de, df, y, F, aI int32
	var dg, aJ, dh, X, aK, aL, di, dj, aM, dk, dl, dm, aN, dn, aO, aP int32
	var q, do, dp, dq, aQ, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, aR, aS, dK, G, dL, dM, dN, dO int32
	var dP, dQ, aT, aU, dR, H, aV, aW, dS, I, Y, dT, dU, dV, J, aX int32
	var dW, aY, dX, aZ, r, dY, dZ, d0, a0, d1, d2, d3, d4, Z, d5, d6 int32
	var d7, K, d8, d9, ea, aa, eb int32
	var c, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, a1, a2, em, en, s int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var t, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, a3, a4, eW, a5, eX, eY, eZ, e0, e1, e2, e3, a6, a7 int64
	var a8, a9, ba, L, bb, bc, e4, e5, e6, e7, e8, bd, be, e9, bf, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var bg, bh, bi, bj, bk, ab, fr, fs, bl, bm, bn, bo, bp, N, bq, l int64
	var br, ft, fu, fv, fw, u, fx, fy, fz, fA, fB, fC, bs, bt, fD, bu int64
	var fE, fF, fG, fH, fI, bv, bw, fJ, fK, bx, by, fL, fM, fN, fO, bz int64
	var bA, O, bB, bC, fP, fQ, bD, bE, fR, fS, fT, fU, bF, bG, bH, fV int64
	var bI, bJ, fW, fX, bK, bL, fY, fZ, f0, f1, bM, bN, f2, f3, f4, f5 int64
	var ac, f6, f7, f8, ad, bO, v, f9, ga, gb, gc, gd, ge, bP, bQ, gf int64
	var bR, gg, gh, gi, gj, gk, gl, gm, bS, gn, gp, ae, gq, gr, bT, bU int64
	var af, d, gs, gt, gu, gv, gw, gx, g, gy, ag, gz, h, i, j, gA float64
	var gB, ah, bV, gC, gD, bW, bX, gE, gF, bY, bZ, ai, b0, b1, b2, b3 float64
	var b4, b5, b6, aj, b7, k, b8, b9, ca, cb, cc, ak, cd, gG float64
	_, _, _, _, _, _, _, _ = cn, co, cW, c6, da, dy, dz, dB
	ce = m.G0
	b = ce - 5568
	m.G0 = b
	if 33030144 <= uint32(b+1472) {
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cf-(b+1472)) < 131073 {
		goto v
	}
	Fn390(m, b+1472)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
v:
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
	ch = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	al = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[3]))))
	P = al * 12
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	ci = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if uint32(ci) <= uint32(z) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = z + am
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	ck = 72
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(z)>>4)))) = uint8(ck)
	w = z
ac:
	cm = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	A = an + w
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	ao = w + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	base.MemoryFill(m, an+ao, int32(0), int32(32))
	e = f + w
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 72
	af = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = af
	B = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cn = base.B2i32(n != 72)
	co = base.B2i32(n&-129 != 67)
	d = float64(0)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = d
	if n != 72 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	gs = *(*float64)(unsafe.Add(a, uint32(l4)))
	cp = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(gs))))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(cp)
ae:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if ee != 1 {
		goto x
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if ef != 1 {
		goto x
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if base.F64_lt(gt, gu) != 0 {
		goto y
	}
af:
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fm
	Fn396(m, b+3520, b+944)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fo
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(cV) < 29 {
		goto ag
	}
	gy = *(*float64)(unsafe.Add(a, _consts[42]))
	cW = base.B2i32(33030144 <= uint32(b+3520))
	if 33030144 <= uint32(b+3520) {
		goto z
	}
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cX-(b+3520)) < 131073 {
		goto z
	}
	Fn390(m, b+3520)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
z:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(gy), int32(0))
	a = m.M
	if 33030144 <= uint32(b+3520) {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cZ-(b+3520)) < 131073 {
		goto A
	}
	Fn390(m, b+3520)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
A:
	ag = *(*float64)(unsafe.Add(a, _consts[43]))
	gz = *(*float64)(unsafe.Add(a, _consts[44]))
	if 33030144 <= uint32(b+3520) {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c1-(b+3520)) < 131073 {
		goto B
	}
	Fn390(m, b+3520)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
B:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fq
	U = base.I32_trunc_sat_f64_u(ag)
	aC = b + 720
	c3 = base.I32_trunc_sat_f64_u(gz)
	Fn1883(m, U)
	a = m.M
	h = *(*float64)(unsafe.Add(a, uint32(aC)))
	bg = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	bh = bg + -1
	if 3 < uint64(bh) {
		goto b
	}
	switch base.I32_wrap_i64(bh) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto ah
	}
	bi = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bi) {
		goto ai
	}
	bj = bi
aj:
	ab = bj
C:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(c7+U<<3))) = ab
	c8 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*uint8)(unsafe.Add(a, uint32(c8+U))) = uint8(c3)
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c9 != 0 {
		goto ak
	}
	bV = float64(0)
al:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = bV
	dy = 0
	fL = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fL
	dz = 8
	fM = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fM
	fN = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fN
	fO = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fO
	Fn1157(m, b+1440, b+528, b+512)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gC = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	dB = base.B2i32(33030144 <= uint32(b+3520))
	if 33030144 <= uint32(b+3520) {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dC-(b+3520)) < 131073 {
		goto D
	}
	Fn390(m, b+3520)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
D:
	*(*float64)(unsafe.Add(a, _consts[43])) = gC
	*(*int64)(unsafe.Add(a, _consts[51])) = 6
	bz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bA
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	Fn392(m, b+3520, b+496, b+480)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gD = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+3520) {
		goto E
	}
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dF-(b+3520)) < 131073 {
		goto E
	}
	Fn390(m, b+3520)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
E:
	*(*float64)(unsafe.Add(a, _consts[52])) = gD
	*(*int64)(unsafe.Add(a, _consts[53])) = 6
	bB = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bC
	fP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fQ
	Fn397(m, b+3520, b+464, b+448)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if 33030144 <= uint32(b+3520) {
		goto F
	}
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dI-(b+3520)) < 131073 {
		goto F
	}
	Fn390(m, b+3520)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
F:
	*(*float64)(unsafe.Add(a, _consts[54])) = ag
	*(*int64)(unsafe.Add(a, _consts[55])) = 6
	bD = *(*int64)(unsafe.Add(a, _consts[56]))
	bW = *(*float64)(unsafe.Add(a, _consts[57]))
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bE != 1 {
		goto am
	}
	G = base.B2i32(bD == 1) & base.F64_eq(bX, bW)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_s(G)
	bF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bF
	bG = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bG
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bF
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fV
	Fn392(m, b+3520, b+400, b+384)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gE = *(*float64)(unsafe.Add(a, _consts[58]))
	if 33030144 <= uint32(b+3520) {
		goto G
	}
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dM-(b+3520)) < 131073 {
		goto G
	}
	Fn390(m, b+3520)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
G:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(gE), int32(6))
	a = m.M
	aa = b + 1056
an:
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bT
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(aa))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	Fn398(m, l0, b+368)
	a = m.M
	eb = m.ExcPending
	if eb == 0 {
		m.G0 = b + 5568
		return
	}
a:
	return
ab:
	cl = Fn1760(m, am, 72)
	a = m.M
	w = cl
	goto ac
ad:
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ed
	Fn1167(m, b+1424, b+992)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ae
y:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = el
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	ct = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(gv))+12))
	if ct == 0 {
		goto ao
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	Fn1867(m, b+1360, b+352, 63720, 1051024)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = d
	em = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = en
	if n != 72 {
		goto ap
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto H
	}
	o = base.I32_trunc_sat_f64_u(d)
aq:
	if 2147483646 < uint32(o) {
		goto I
	}
	if base.F64_ne(d, base.F64_convert_i32_u(o)) != 0 {
		goto I
	}
	gw = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = base.I32_trunc_sat_f64_u(gw)
	Q = f + aq
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cv) <= uint32(o) {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cw) <= uint32(o) {
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	s = *(*int64)(unsafe.Add(a, uint32(f+cx+o<<3)))
	if s == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(s) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = s
e:
	be = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = be
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e9
	if base.I32_wrap_i64(be) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aq)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fa
	Fn1040(m, b+1296, b+240, o)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
as:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fc
f:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fe
	Fn396(m, b+1296, b+224)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fk
	Fn1159(m, b+1392, b+208, b+192, b+176)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto w
x:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ej
	cr = Fn1862(m, b+976, b+960)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != -1 {
		goto af
	}
	goto y
d:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bd
	goto e
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = d
	if n != 72 {
		goto at
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto J
	}
	p = base.I32_trunc_sat_f64_u(d)
au:
	if 2147483646 < uint32(p) {
		goto K
	}
	if base.F64_ne(d, base.F64_convert_i32_u(p)) != 0 {
		goto K
	}
	gx = *(*float64)(unsafe.Add(a, uint32(l4)))
	at = base.I32_trunc_sat_f64_u(gx)
	R = f + at
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cB) <= uint32(p) {
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cC) <= uint32(p) {
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	t = *(*int64)(unsafe.Add(a, uint32(f+cD+p<<3)))
	if t == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(t) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = t
h:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a4
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eW
	if base.I32_wrap_i64(a4) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(at)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eX
	Fn1040(m, b+1344, b+64, p)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
aw:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eZ
i:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e1
	Fn396(m, b+1344, b+48)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	av = 72
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	S = B * 12
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	if uint32(cJ) <= uint32(C) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = C + aw
	cK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(C)>>4)))) = uint8(av)
	x = C
ay:
	D = f + x
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e3
	ax = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(ax)))
	a6 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	a7 = a6 + -1
	if 3 < uint64(a7) {
		goto j
	}
	switch base.I32_wrap_i64(a7) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto az
	}
	a8 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a8) {
		goto aA
	}
	a9 = a8
aB:
	L = a9
L:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cP + x
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	if L == 0 {
		goto aC
	}
	bb = L
aD:
	*(*int64)(unsafe.Add(a, uint32(aB+cO)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(x)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = e6
	Fn804(m, b+3520, b+16, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e8
	d = base.F64_add(d, float64(1))
	goto w
ap:
	if n&-129 != 67 {
		goto aE
	}
	es = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ev
	Fn584(m, b+3520, b+304, b+288)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ex
	goto f
H:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aF
	}
	ap = 0
aG:
	o = ap
	goto aq
aF:
	ap = -1
	goto aG
I:
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = er
	Fn1160(m, b+1312, b+272, b+256)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto f
ar:
	if s&4398046511104 != 0 {
		ar = b + 3520
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto e
aE:
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eB
	Fn1160(m, b+3520, b+336, b+320)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eD
	goto f
g:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a3
	goto h
at:
	if n&-129 != 67 {
		goto aH
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eN
	Fn584(m, b+3520, b+128, b+112)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eP
	goto i
J:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aI
	}
	as = 0
aJ:
	p = as
	goto au
aI:
	as = -1
	goto aJ
K:
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	Fn1160(m, b+3520, b+96, b+80)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eJ
	goto i
av:
	if t&4398046511104 != 0 {
		au = b + 3520
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto h
aH:
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eT
	Fn1160(m, b+3520, b+160, b+144)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eV
	goto i
ax:
	cL = Fn1760(m, aw, av)
	a = m.M
	x = cL
	goto ay
j:
	L = a6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto L
az:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aK
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
aK:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	aA = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aL:
	L = base.I64_extend_i32_u(aA) | -2212217395085312
	goto L
aA:
	a9 = 9221120237041090560
	goto aB
M:
	cM = 0
	ay = Fn1738(m, cM, 4)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	T = ay + cN
	ba = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(T))) = base.F64_lt(g, float64(0))
	if uint64(ba) < 4294967296 {
		goto aM
	}
	az = 2
aN:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = az
	aA = ay
	goto aL
aM:
	az = 1
	goto aN
aC:
	bb = -2243003720663040
	goto aD
ag:
	gF = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+3520) {
		goto N
	}
	dO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dO-(b+3520)) < 131073 {
		goto N
	}
	Fn390(m, b+3520)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
N:
	*(*float64)(unsafe.Add(a, _consts[43])) = gF
	*(*int64)(unsafe.Add(a, _consts[51])) = 6
	bI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bI
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bJ
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fX
	Fn397(m, b+3520, b+928, b+912)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, _consts[59]))
	bY = *(*float64)(unsafe.Add(a, _consts[60]))
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL != 1 {
		goto aO
	}
	H = base.B2i32(bK == 1) & base.F64_eq(bZ, bY)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	ai = base.F64_convert_i32_s(H)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ai
	b0 = float64(0)
	if base.F64_gt(ai, b0)|base.F64_lt(ai, b0) != 0 {
		goto aP
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, _consts[61]))
	b2 = *(*float64)(unsafe.Add(a, _consts[62]))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bN != 1 {
		goto aQ
	}
	I = base.B2i32(bM == 1) & base.F64_eq(b1, b2)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_s(I)
aP:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ac
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f6
	if 1 < uint64(ac+-1) {
		goto aR
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto O
	}
m:
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if dX == 0 {
		goto aS
	}
	k = float64(0)
aT:
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_add(k, float64(2))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto P
	}
	r = base.I32_trunc_sat_f64_u(k)
aU:
	if 2147483646 < uint32(r) {
		goto Q
	}
	if base.F64_ne(k, base.F64_convert_i32_u(r)) != 0 {
		goto Q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dY) <= uint32(r) {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dZ) <= uint32(r) {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int64)(unsafe.Add(a, uint32(f+d0+r<<3)))
	if v == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(v) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = v
o:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bQ
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gf
	if base.I32_wrap_i64(bQ) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = af
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gg
	Fn1040(m, b+1376, b+784, r)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
aW:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gi
aX:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gm
	Fn397(m, b+3520, b+768, b+752)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	b8 = base.F64_add(k, float64(1))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(b8, base.F64_convert_i32_u(d4)) != 0 {
		k = b8
		goto aT
	}
aS:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(bS+-1) {
		goto aY
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto R
	}
p:
	gq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = base.F64_add(base.F64_convert_i32_u(d8), float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cd
	gG = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if 33030144 <= uint32(b+3520) {
		goto S
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d9-(b+3520)) < 131073 {
		goto S
	}
	Fn390(m, b+3520)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
S:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(gG), base.I32_trunc_sat_f64_u(cd))
	a = m.M
	aa = b + 1008
	goto an
b:
	ab = bg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto C
ah:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
aZ:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	aF = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a0:
	ab = base.I64_extend_i32_u(aF) | -2212217395085312
	goto C
ai:
	bj = 9221120237041090560
	goto aj
T:
	c4 = 0
	aD = Fn1738(m, c4, 4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	V = aD + c5
	bk = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(h, float64(0))
	if uint64(bk) < 4294967296 {
		goto a1
	}
	aE = 2
a2:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aE
	aF = aD
	goto a0
a1:
	aE = 1
	goto a2
ak:
	da = base.B2i32(33030144 <= uint32(b+3520))
	i = float64(0)
a3:
	if 33030144 <= uint32(b+3520) {
		goto U
	}
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(db-(b+3520)) < 131073 {
		goto U
	}
	Fn390(m, b+3520)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
U:
	*(*float64)(unsafe.Add(a, _consts[43])) = ag
	*(*int64)(unsafe.Add(a, _consts[51])) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = i
	aG = 72
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	W = B * 12
	E = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	dd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(dd) <= uint32(E) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = E + aH
	de = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(de+int32(uint32(E)>>4)))) = uint8(aG)
	y = E
a5:
	F = f + y
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fs
	aI = b + 704
	j = *(*float64)(unsafe.Add(a, uint32(aI)))
	bl = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	bm = bl + -1
	if 3 < uint64(bm) {
		goto q
	}
	switch base.I32_wrap_i64(bm) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto a6
	}
	bn = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bn) {
		goto a7
	}
	bo = bn
a8:
	N = bo
V:
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = dj + y
	*(*int32)(unsafe.Add(a, uint32(aM))) = 1
	if N == 0 {
		goto a9
	}
	bq = N
ba:
	*(*int64)(unsafe.Add(a, uint32(aM+di)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fv
	Fn579(m, b+1408, b+688, b+672, b+656, b+640)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1416)))
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if 33030144 <= uint32(b+3520) {
		goto W
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dl-(b+3520)) < 131073 {
		goto W
	}
	Fn390(m, b+3520)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
W:
	aN = f + base.I32_trunc_sat_f64_u(gA)
	dn = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, _consts[63])) = dn
	if fw == 195 {
		goto bb
	}
	aO = 5
bc:
	*(*int32)(unsafe.Add(a, _consts[64])) = aO
	*(*float64)(unsafe.Add(a, _consts[65])) = base.F64_convert_i32_u(aN + 4)
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = i
	if base.F64_gt(i, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto X
	}
	q = base.I32_trunc_sat_f64_u(i)
bd:
	if 2147483646 < uint32(q) {
		goto Y
	}
	if base.F64_ne(i, base.F64_convert_i32_u(q)) != 0 {
		goto Y
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(do) <= uint32(q) {
		goto r
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dp) <= uint32(q) {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int64)(unsafe.Add(a, uint32(f+dq+q<<3)))
	if u == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(u) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = u
s:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bt
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fD
	if base.I32_wrap_i64(bt) != 0 {
		goto bf
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = af
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fE
	Fn1040(m, b+3520, b+592, q)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fG
bf:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fI
bg:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bv
	bw = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fK
	Fn397(m, b+3520, b+576, b+560)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gB = *(*float64)(unsafe.Add(a, _consts[66]))
	if 33030144 <= uint32(b+3520) {
		goto Z
	}
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(du-(b+3520)) < 131073 {
		goto Z
	}
	Fn390(m, b+3520)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
Z:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(gB), int32(3))
	a = m.M
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bx
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	Fn398(m, b+3520, b+544)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ah = base.F64_add(i, float64(1))
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(ah, base.F64_convert_i32_u(dx)) != 0 {
		i = ah
		goto a3
	}
	bV = ah
	goto al
a4:
	df = Fn1760(m, aH, aG)
	a = m.M
	y = df
	goto a5
q:
	N = bl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto V
a6:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto q
	}
bh:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	aL = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bi:
	N = base.I64_extend_i32_u(aL) | -2212217395085312
	goto V
a7:
	bo = 9221120237041090560
	goto a8
aa:
	dg = 0
	aJ = Fn1738(m, dg, 4)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	X = aJ + dh
	bp = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(j, float64(0))
	if uint64(bp) < 4294967296 {
		goto bj
	}
	aK = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aK
	aL = aJ
	goto bi
bj:
	aK = 1
	goto bk
a9:
	bq = -2243003720663040
	goto ba
bb:
	aO = 4
	goto bc
X:
	if base.F64_gt(i, float64(0)) != 0 {
		goto bl
	}
	aP = 0
bm:
	q = aP
	goto bd
bl:
	aP = -1
	goto bm
r:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bs
	goto s
Y:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fA
	Fn789(m, b+3520, b+624, b+608)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fC
	goto bg
be:
	if u&4398046511104 != 0 {
		aQ = b + 3520
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto s
am:
	aR = base.I32_wrap_i64(bD)
	aS = base.I32_wrap_i64(bE)
	if aS&-129 != 67 {
		goto bn
	}
	if aR&-129 == 67 {
		fR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = fS
		fT = *(*int64)(unsafe.Add(a, _consts[57]))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = fT
		fU = *(*int64)(unsafe.Add(a, _consts[56]))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = fU
		dK = Fn1850(m, b+432, b+416)
		a = m.M
		G = dK
		goto c
	}
bn:
	if aS != aR {
		G = 0
		goto c
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(bX) == base.I32_trunc_sat_f64_u(bW))
	goto c
aO:
	aT = base.I32_wrap_i64(bK)
	aU = base.I32_wrap_i64(bL)
	if aU&-129 != 67 {
		goto bo
	}
	if aT&-129 == 67 {
		fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = fY
		fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = fZ
		f0 = *(*int64)(unsafe.Add(a, _consts[60]))
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = f0
		f1 = *(*int64)(unsafe.Add(a, _consts[59]))
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = f1
		dR = Fn1850(m, b+896, b+880)
		a = m.M
		H = dR
		goto k
	}
bo:
	if aU != aT {
		H = 0
		goto k
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(bZ) == base.I32_trunc_sat_f64_u(bY))
	goto k
aQ:
	aV = base.I32_wrap_i64(bM)
	aW = base.I32_wrap_i64(bN)
	if aW&-129 != 67 {
		goto bp
	}
	if aV&-129 == 67 {
		f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+872)) = f2
		f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+864)) = f3
		f4 = *(*int64)(unsafe.Add(a, _consts[62]))
		*(*int64)(unsafe.Add(a, uint32(b)+848)) = f4
		f5 = *(*int64)(unsafe.Add(a, _consts[61]))
		*(*int64)(unsafe.Add(a, uint32(b)+856)) = f5
		dS = Fn1850(m, b+864, b+848)
		a = m.M
		I = dS
		goto l
	}
bp:
	if aW != aV {
		I = 0
		goto l
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(b1) == base.I32_trunc_sat_f64_u(b2))
	goto l
O:
	b7 = *(*float64)(unsafe.Add(a, _consts[65]))
	if base.F64_ne(b7, float64(0)) != 0 {
		goto bq
	}
	aX = -1
br:
	dW = *(*int32)(unsafe.Add(a, _consts[64]))
	if dW == 6 {
		goto bs
	}
	aY = -1
bt:
	*(*int32)(unsafe.Add(a, _consts[67])) = aY
	goto m
aR:
	if ac == 0 {
		goto m
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f8
	Y = b + 832
	ad = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if ad != 1 {
		goto bu
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(Y)))
	b6 = float64(0)
	J = base.F64_gt(b5, b6) | base.F64_lt(b5, b6)
t:
	if J == 0 {
		goto m
	}
	goto O
bu:
	aj = *(*float64)(unsafe.Add(a, uint32(Y)))
	if ad&-129 == 67 {
		dT = 0
		dU = *(*int32)(unsafe.Add(a, _consts[1]))
		dV = *(*int32)(unsafe.Add(a, uint32(dU+base.I32_trunc_sat_f64_u(aj))))
		J = base.B2i32(dV != dT)
		goto t
	}
	if ad == 4 {
		J = base.F64_ne(aj, float64(0))
		goto t
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0)
	goto t
bq:
	aX = base.I32_trunc_sat_f64_s(b7)
	goto br
bs:
	aY = aX
	goto bt
P:
	if base.F64_gt(k, float64(0)) != 0 {
		goto bv
	}
	aZ = 0
bw:
	r = aZ
	goto aU
bv:
	aZ = -1
	goto bw
n:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bP
	goto o
Q:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gc
	Fn789(m, b+3520, b+816, b+800)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ge
	goto aX
aV:
	if v&4398046511104 != 0 {
		a0 = b + 3520
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto o
R:
	*(*int32)(unsafe.Add(a, _consts[67])) = -1
	goto p
aY:
	if bS == 0 {
		goto p
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gp
	Z = b + 736
	ae = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if ae != 1 {
		goto bx
	}
	cb = *(*float64)(unsafe.Add(a, uint32(Z)))
	cc = float64(0)
	K = base.F64_gt(cb, cc) | base.F64_lt(cb, cc)
u:
	if K == 0 {
		goto p
	}
	goto R
bx:
	ak = *(*float64)(unsafe.Add(a, uint32(Z)))
	if ae&-129 == 67 {
		d5 = 0
		d6 = *(*int32)(unsafe.Add(a, _consts[1]))
		d7 = *(*int32)(unsafe.Add(a, uint32(d6+base.I32_trunc_sat_f64_u(ak))))
		K = base.B2i32(d7 != d5)
		goto u
	}
	if ae == 4 {
		K = base.F64_ne(ak, float64(0))
		goto u
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0)
	goto u
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dd, b, l, de, df, dg, dh, a2, di, dj, dk, dl, dm, aj, a3, d int32
	var t, P, dn, ak, B, a4, a5, a6, a7, Q, a8, do, dp, a9, ba, C int32
	var al, dq, bb, dr, bc, bd, ds, be, R, dt, am, an, S, bf, bg, du int32
	var T, ao, U, dv, bh, D, bi, bj, dw, bk, bl, dx, bm, ap, dy, dz int32
	var bn, aq, bo, bp, E, bq, dA, dB, ar, as, at, dC, br, dD, u, dE int32
	var bs, dF, dG, dH, V, au, dI, dJ, bt, bu, bv, bw, bx, W, dK, av int32
	var aw, dL, by, bz, dM, X, bA, dN, bB, bC, dO, bD, bE, ax, bF, dP int32
	var dQ, dR, dS, bG, dT, dU, dV, dW, bH, dX, dY, dZ, d0, bI, d1, d2 int32
	var d3, n, bJ, bK, c, F, o, d4, ay, az, d5, d6, d7, bL, v, f int32
	var bM, aA, d8, d9, ea, eb, ec, ed, ee, bN, bO, aB, ef, eg, eh, ei int32
	var ej, ek, aC, g, Y, aD, aE, w, bP, Z, bQ, el, em, bR, bS, G int32
	var aF, en, bT, eo, bU, aG, aH, aa, bV, bW, bX, ab, aI, ac, ep, bY int32
	var H, bZ, b0, eq, b1, b2, er, b3, aJ, es, et, b4, aK, b5, b6, I int32
	var b7, eu, ev, aL, aM, aN, ew, b8, ex, x, ey, b9, ez, eA, eB, ad int32
	var aO, eC, eD, ca, cb, cc, cd, ce, ae, eE, aP, aQ, eF, cf, cg, eG int32
	var af, ch, eH, ci, cj, eI, ck, cl, aR, cm, eJ, eK, eL, cn, eM, eN int32
	var co, eO, eP, eQ, cp, h, e, p, ag, cq, cr, cs, aS, eR, eS, eT int32
	var eU, eV, eW, ct, cu, cv, eX, eY, cw, cx int32
	var J, eZ, K, i, e0, L, y, e1, e2, e3, cy, N, e4, q, aT, cz float64
	var cA, cB, e5, cC, r, z, e6, e7, e8, cD, aU, e9, cE, fa float64
	var ah, fb, fc, fd, fe, ff, fg, fh, cF, cG, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, A, ft, fu, fv, fw, ai, j, cH, fx, fy, fz int64
	var fA, cI, cJ, fB, fC, cK, fD, fE, cL, fF, fG, fH, fI, fJ, cM, fK int64
	var fL, cN, cO, fM, fN, fO, fP, fQ, fR, fS, aV, fT, fU, cP, fV, fW int64
	var fX, fY, fZ, f0, k, aW, aX, f1, f2, f3, cQ, s, cR, cS, f4, f5 int64
	var f6, f7, f8, cT, f9, ga, cU, aY, gb, cV, cW, gc, gd, cX, cY, ge int64
	var gf, cZ, gg, gh, c0, c1, c2, gi, gj, aZ, gk, c3, c4, gl, gm, c5 int64
	var gn, gp, c6, gq, gr, c7, gs, gt, gu, gv, gw, c8, gx, gy, a0, gz int64
	var gA, gB, a1, gC, gD, gE, gF, gG, gH, c9, da, gI, gJ, db, gK, gL int64
	var gM, gN, O, dc, gO, gP, gQ int64
	dd = m.G0
	b = dd - 928
	m.G0 = b
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_wrap_i64(ah)
	switch l {
	case 0:
		goto O
	default:
	case 7:
		goto P
	case 9:
		goto Q
	case 33:
		goto R
	}
	if 4294967283 < uint32(l+-92) {
		goto k
	}
	switch l + -67 {
	case 0, 5:
		goto k
	case 1, 2, 3, 4:
		goto q
	default:
	}
	if l == 195 {
		goto k
	}
	if l != 36 {
		goto q
	}
k:
	fk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fn
	Fn789(m, l0, b+704, b+688)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
d:
	m.G0 = b + 928
	return
r:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fw
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(A) != 7 {
		goto b
	}
	a3 = base.I32_trunc_sat_f64_u(K)
	if a3 == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+824))
	i = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	t = d + a3
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if P != 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = K
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = dn * 20
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a4 = ak + B
	if base.I32_wrap_i64(j) != 5 {
		goto T
	}
	if ak < 1 {
		goto b
	}
	a5 = base.I32_trunc_sat_f64_u(i)
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto U
	}
	a7 = a6
V:
	Q = B
W:
	a8 = d + Q
	do = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	if do != a7 {
		goto X
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(a8+18))))
	if dp&255 == 5 {
		u = Q
		goto g
	}
X:
	a9 = Q + 20
	if a9 < a4 {
		Q = a9
		goto W
	}
b:
	if aj != 7 {
		goto Y
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cL
	fF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fF
	bF = base.I32_wrap_i64(cL)
	if bF == 7 {
		goto s
	}
	if bF != 33 {
		goto Z
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fH
	Fn799(m, b+896, b+496)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
t:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fL
	cN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cN
	if base.I32_wrap_i64(cN) != 0 {
		goto l
	}
	dU = Fn663(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(dU)
l:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if base.I32_wrap_i64(cP) != 33 {
		goto aa
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f0
	Fn796(m, l0, b+32, b+16, b)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto d
u:
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	fs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	K = eZ
	A = fs
	goto r
ab:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fr
	Fn993(m, b+896, b+672)
	a = m.M
	goto u
m:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fp
	Fn797(m, b+896, b+656)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto u
n:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = J
	goto m
Q:
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = dh + base.I32_trunc_sat_f64_u(J)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+20)))
	if di != 0 {
		goto n
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fh&4294967167 != 67 {
		goto n
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cF
	cG = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cG
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	dj = Fn1850(m, b+784, b+768)
	a = m.M
	if dj == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	dk = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dk)
	goto d
O:
	Fn1758(m, 42, 256)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if base.I32_trunc_sat_f64_u(J) != 0 {
		K = J
		A = ah
		goto r
	}
	Fn1758(m, 42, 256)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fg
	Fn796(m, l0, b+752, b+736, b+720)
	a = m.M
	de = m.ExcPending
	if de == 0 {
		goto d
	}
a:
	return
q:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = J
	if uint32(l+-38) < 11 {
		goto m
	}
	switch l + -6 {
	case 0, 3:
		goto m
	default:
		goto ab
	}
e:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gJ
	p = h + -1
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ag = e + base.I32_trunc_sat_f64_u(e9)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+6)))
	if cq != 0 {
		goto ac
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cs = p * 20
	aS = e + cr + cs
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if eR&1 == 0 {
		goto ad
	}
	ct = cs + 8
	cu = cr
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 6
	cv = *(*int32)(unsafe.Add(a, uint32(e+ct+cu)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cv)
	if cv != 0 {
		goto af
	}
	db = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto d
ag:
	h = au + 1
	e = d
	goto e
v:
	if ax != 0 {
		h = ax
		e = d
		goto e
	}
	goto b
w:
	if base.F64_lt(y, float64(0)) != 0 {
		goto ah
	}
	bD = 2147483647
ai:
	if base.F64_ne(y, y) != 0 {
		goto aj
	}
	bE = bD
ak:
	ax = bE
	goto v
S:
	if base.I32_wrap_i64(j) != 5 {
		goto al
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bs == 0 {
		goto b
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[15]))
	dH = *(*int32)(unsafe.Add(a, uint32(d+dG+P*24)+8))
	V = dH + d + 17
	au = dF
am:
	dI = *(*int32)(unsafe.Add(a, uint32(V+-5)))
	if dI != base.I32_trunc_sat_f64_u(i) {
		goto an
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dJ&255 == 5 {
		goto ag
	}
an:
	bt = au + 1
	if bs != bt {
		V = V + 12
		au = bt
		goto am
	}
	goto b
g:
	if u == 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(u-dE), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ax = base.I32_trunc_sat_f64_s(y)
	goto v
T:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ba&8 != 0 {
		goto ao
	}
	if ak < 1 {
		goto b
	}
	C = B
ap:
	al = d + C
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	if dq != l3 {
		goto aq
	}
	bb = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if bb == base.I32_trunc_sat_f64_u(i) {
		u = C
		goto g
	}
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(al+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bb)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cH
	fx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fy
	dr = Fn1850(m, b+560, b+544)
	a = m.M
	if dr != 0 {
		u = C
		goto g
	}
aq:
	bc = C + 20
	if bc < a4 {
		C = bc
		goto ap
	}
	goto b
U:
	a7 = a5
	goto V
ao:
	if ba&32 == 0 {
		goto ar
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fA
	bd = b + 912
	ds = 0
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	e0 = *(*float64)(unsafe.Add(a, uint32(b+608)))
	R = be + base.I32_trunc_sat_f64_u(e0)
	dt = *(*int32)(unsafe.Add(a, uint32(R)+12))
	am = be + dt
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	S = an & 31
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	bg = int32(1) << (uint(an) % 32)
	if bg < 16 {
		T = ds
		goto x
	}
	if 15 < uint32(S) {
		goto as
	}
	L = base.F64_convert_i32_u(int32(5) << (uint(S) % 32))
at:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto y
	}
	T = base.I32_trunc_sat_f64_s(L)
x:
	ao = int32(int64(am) + int64(int32(20)<<(uint(an)%32)))
	if T == 0 {
		goto au
	}
	base.MemoryFill(m, ao, int32(0), T)
au:
	if bf < 1 {
		goto av
	}
	U = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(am+U*20)))
	bh = dv
ax:
	D = bh & int32(int64(int32(2)<<(uint(S)%32))+int64(int32(-1)))
	if bg < 32769 {
		goto ay
	}
	bi = 2
	bj = ao + int32(uint32(D)>>(uint(bi)%32))*20 + D<<(uint(bi)%32)&12
	dw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dw != 0 {
		goto z
	}
	bk = U + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	ap = bk
az:
	if ap != bf {
		U = ap
		goto aw
	}
av:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(bd))) = cI
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = cI
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	dz = dy & 223
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(dz)
ar:
	bn = d + B
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+19)))
	bo = int32(int64(bn) + int64(int32(20)<<(uint(aq)%32)))
	bp = l3
aA:
	E = bp & int32(int64(int32(2)<<(uint(aq)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aq)%32) < 32769 {
		goto aB
	}
	bq = 2
	dA = *(*int32)(unsafe.Add(a, uint32(bo+int32(uint32(E)>>(uint(bq)%32))*20+E<<(uint(bq)%32)&12)))
	ar = dA
aC:
	if ar == 0 {
		goto b
	}
	as = B + -20 + ar*20
	at = d + as
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if dC != l3 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if br == base.I32_trunc_sat_f64_u(i) {
		u = as
		goto g
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(at)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(br)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cJ
	fB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fC
	dD = Fn1850(m, b+592, b+576)
	a = m.M
	if dD != 0 {
		u = as
		goto g
	}
aD:
	bp = E + 1
	goto aA
y:
	du = Fn1747(m, L)
	a = m.M
	T = du
	goto x
as:
	L = base.F64_convert_i32_s(int32(10) << (uint(S) % 32))
	goto at
aE:
	bm = U + 1
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(bm)
	ap = bm
	goto az
z:
	bh = D + 1
	goto ax
ay:
	bl = ao + D>>3*20 + D<<1&14
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if dx == 0 {
		goto aE
	}
	goto z
aB:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bo+E>>3*20+E<<1&14))))
	ar = dB
	goto aC
al:
	if P == 1 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[15]))
	bv = P * 24
	bw = bu + bv
	bx = d + bw
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+6)))
	if 11 < uint32(W) {
		goto aF
	}
	if W == 0 {
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	av = d + dK + 8
	aw = 0
aG:
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if dL == l3 {
		goto aH
	}
	by = aw + 1
	if W != by {
		av = av + 12
		aw = by
		goto aG
	}
	goto b
A:
	dN = *(*int32)(unsafe.Add(a, uint32(d+bA+bv)+8))
	bB = d + dN + X*12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == base.I32_trunc_sat_f64_u(i) {
		h = X
		e = d
		goto e
	}
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(bB+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bC)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cK
	fD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fE
	dO = Fn1850(m, b+640, b+624)
	a = m.M
	if dO == 0 {
		goto b
	}
	h = X
	e = d
	goto e
aH:
	X = aw + 1
	bA = bu
	goto A
aF:
	bz = Fn942(m, bw, W, l3)
	a = m.M
	if bz == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, _consts[15]))
	X = bz
	bA = dM
	goto A
ah:
	bD = -2147483648
	goto ai
aj:
	bE = 0
	goto ak
Y:
	if A == 0 {
		goto aI
	}
	if A != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(K) != 0 {
		goto B
	}
aI:
	Fn714(m, b+864, aj)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto l
s:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bG = dS + base.I32_trunc_sat_f64_u(e1)
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(bG)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fK
	dT = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(dT)
	goto t
Z:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fJ
	Fn797(m, b+912, b+480)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dR == 7 {
		goto s
	}
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	goto t
B:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cO
	fM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fM
	bH = base.I32_wrap_i64(cO)
	if bH == 7 {
		goto C
	}
	if bH != 33 {
		goto aJ
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fO
	Fn799(m, b+896, b+528)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	cy = e2
	aV = fP
aK:
	if base.I32_wrap_i64(aV) == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cy
aL:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fU
	goto l
D:
	Fn714(m, b+912, aj)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto aL
C:
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bI = d0 + base.I32_trunc_sat_f64_u(e3)
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(bI)+5)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	cy = base.F64_convert_i32_s(d1)
	aV = fS
	goto aK
aJ:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fR
	Fn797(m, b+912, b+512)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dZ != 7 {
		goto D
	}
	goto C
aa:
	N = *(*float64)(unsafe.Add(a, uint32(b)+816))
	n = base.I32_trunc_sat_f64_u(N)
	bJ = 2147483647
	if uint32(n) < uint32(bJ) {
		goto aM
	}
	bK = bJ
aN:
	k = *(*int64)(unsafe.Add(a, uint32(b)+824))
	aW = k & 4294967295
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	q = e4
	aX = cP
aO:
	F = base.I32_wrap_i64(aX)
	if F == 7 {
		c3 = aX
		cC = q
		goto E
	}
	if F == 36 {
		goto aP
	}
	if F != 72 {
		goto f
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f2
	o = Fn609(m, b+352)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if o == -1 {
		goto aQ
	}
	ay = base.I32_trunc_sat_f64_u(q)
	az = c + ay
	d5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(d5) <= uint32(o) {
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(d6) <= uint32(o) {
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	f3 = *(*int64)(unsafe.Add(a, uint32(c+d7+o<<3)))
	if f3 == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ay)
	aT = base.F64_convert_i32_s(o)
	if -1 < o {
		v = o
		goto aR
	}
	if base.F64_gt(aT, float64(0)) != 0 {
		goto aS
	}
	bL = 0
aT:
	v = bL
aR:
	if 2147483646 < uint32(v) {
		goto F
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(v)) != 0 {
		goto F
	}
	f = b + 832
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = bM + ay
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(d8) <= uint32(v) {
		goto aU
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(v) < uint32(d9) {
		goto aV
	}
aU:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cQ
	*(*int64)(unsafe.Add(a, uint32(f))) = cQ
h:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f8
	goto d
aM:
	bK = n
	goto aN
aW:
	h = aO + 1
	e = c
	goto e
o:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(l0))) = da
	goto d
E:
	aC = base.I32_trunc_sat_f64_u(cC)
	if c3 != 7 {
		goto aX
	}
	if aC == 0 {
		goto o
	}
aX:
	if aC == 0 {
		goto c
	}
	g = c + aC
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if Y != 0 {
		goto aY
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = aD * 20
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = aE + w
	if aW != 5 {
		goto aZ
	}
	if aE < 1 {
		goto c
	}
	Z = w
a0:
	bQ = c + Z
	el = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	if el != bK {
		goto a1
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+18))))
	if em&255 == 5 {
		x = Z
		goto i
	}
a1:
	bR = Z + 20
	if bR < bP {
		Z = bR
		goto a0
	}
c:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c7
	gs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gs
	cm = base.I32_wrap_i64(c7)
	if cm == 7 {
		goto G
	}
	if cm != 33 {
		goto a2
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gu
	Fn799(m, b+896, b+112)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
H:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gy
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	if base.I32_wrap_i64(a0) != 0 {
		a1 = a0
		goto a3
	}
	Fn714(m, b+912, F)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gA
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	co = base.I32_trunc_sat_f64_u(q)
	if base.I32_trunc_sat_f64_u(e7) == co {
		goto a4
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	a1 = gB
a3:
	if base.I32_wrap_i64(a1) == 33 {
		goto a5
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cp = base.I32_trunc_sat_f64_u(q)
	aU = e8
	c9 = a1
a6:
	if cp != base.I32_trunc_sat_f64_u(aU) {
		q = aU
		aX = c9
		goto aO
	}
	goto o
f:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gj
	Fn797(m, b+912, b+272)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	gk = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gk
	if aZ == 0 {
		goto o
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	c3 = aZ
	cC = e5
	goto E
aP:
	cz = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 0
	bN = base.I32_trunc_sat_f64_u(q)
	bO = *(*int32)(unsafe.Add(a, uint32(c+bN)))
	gb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	aB = Fn609(m, b+464)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if aB == -1 {
		goto a7
	}
	if bO <= aB {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bN)
	cA = base.F64_convert_i32_s(aB)
	if F != 195 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cA
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cV
	cW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cW
	gc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cW
	gd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gd
	Fn584(m, b+896, b+416, b+400)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
p:
	cB = *(*float64)(unsafe.Add(a, uint32(b)+896))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(c2) != 0 {
		goto a9
	}
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto f
	}
a9:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cB
	goto d
aQ:
	if aW != 195 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	ec = *(*int32)(unsafe.Add(a, uint32(c+n)))
	if ec != 6 {
		goto f
	}
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ga
	cU = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	ed = Fn1850(m, b+304, b+288)
	a = m.M
	if ed == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	ee = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(q))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ee)
	goto d
aS:
	bL = -1
	goto aT
F:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aT
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cS
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cS
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f6
	Fn789(m, b+832, b+336, b+320)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto h
aV:
	ea = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bM+ea+v<<3)))
	if s == 0 {
		cR = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = cR
		*(*int64)(unsafe.Add(a, uint32(f))) = cR
		goto h
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = s
		goto h
	}
	if s&4398046511104 != 0 {
		Fn1739(m, f, s)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto h
j:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c1
	goto p
a7:
	if base.I32_wrap_i64(aY) != 195 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cz
	ei = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cz))))
	if ei != 6 {
		goto j
	}
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cZ
	gg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gh
	c0 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cZ
	ej = Fn1850(m, b+384, b+368)
	a = m.M
	if ej == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(bO)
	goto p
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cA
	cX = 67
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cX
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cY
	ge = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	gf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gf
	Fn584(m, b+896, b+448, b+432)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto p
I:
	if aR != 0 {
		h = aR
		e = c
		goto e
	}
	goto c
J:
	if base.F64_lt(z, float64(0)) != 0 {
		goto ba
	}
	ck = 2147483647
bb:
	if base.F64_ne(z, z) != 0 {
		goto bc
	}
	cl = ck
bd:
	aR = cl
	goto I
aY:
	if aW != 5 {
		goto be
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b9 == 0 {
		goto c
	}
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[15]))
	eB = *(*int32)(unsafe.Add(a, uint32(c+eA+Y*24)+8))
	ad = c + 17 + eB
	aO = ez
bf:
	eC = *(*int32)(unsafe.Add(a, uint32(ad+-5)))
	if eC != n {
		goto bg
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if eD&255 == 5 {
		goto aW
	}
bg:
	ca = aO + 1
	if b9 != ca {
		ad = ad + 12
		aO = ca
		goto bf
	}
	goto c
i:
	if x == 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-ey), float64(20)), float64(1))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aR = base.I32_trunc_sat_f64_s(z)
	goto I
aZ:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bS&8 != 0 {
		goto bh
	}
	if aE < 1 {
		goto c
	}
	G = w
bi:
	aF = c + G
	en = *(*int32)(unsafe.Add(a, uint32(aF)))
	if en != l3 {
		goto bj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if bT == n {
		x = G
		goto i
	}
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(aF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bT)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c4
	gl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gm
	eo = Fn1850(m, b+192, b+176)
	a = m.M
	if eo != 0 {
		x = G
		goto i
	}
bj:
	bU = G + 20
	if bU < bP {
		G = bU
		goto bi
	}
	goto c
bh:
	if bS&32 == 0 {
		goto bk
	}
	aG = c + w
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+19)))
	aa = aH & 31
	bV = int32(1) << (uint(aH) % 32)
	if bV < 16 {
		ab = 0
		goto K
	}
	if 15 < uint32(aa) {
		goto bl
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(aa) % 32))
bm:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto L
	}
	ab = base.I32_trunc_sat_f64_s(r)
K:
	aI = int32(int64(aG) + int64(int32(20)<<(uint(aH)%32)))
	if ab == 0 {
		goto bn
	}
	base.MemoryFill(m, aI, int32(0), ab)
bn:
	if aD < 1 {
		goto bo
	}
	ac = 0
bp:
	ep = *(*int32)(unsafe.Add(a, uint32(aG+ac*20)))
	bY = ep
bq:
	H = bY & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if bV < 32769 {
		goto br
	}
	bZ = 2
	b0 = aI + int32(uint32(H)>>(uint(bZ)%32))*20 + H<<(uint(bZ)%32)&12
	eq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if eq != 0 {
		goto M
	}
	b1 = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	aJ = b1
bs:
	if aJ != aD {
		ac = aJ
		goto bp
	}
bo:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	et = es & 223
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(et)
bk:
	b4 = c + w
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+19)))
	b5 = int32(int64(b4) + int64(int32(20)<<(uint(aK)%32)))
	b6 = l3
bt:
	I = b6 & int32(int64(int32(2)<<(uint(aK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aK)%32) < 32769 {
		goto bu
	}
	b7 = 2
	eu = *(*int32)(unsafe.Add(a, uint32(b5+int32(uint32(I)>>(uint(b7)%32))*20+I<<(uint(b7)%32)&12)))
	aL = eu
bv:
	if aL == 0 {
		goto c
	}
	aM = w + -20 + aL*20
	aN = c + aM
	ew = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ew != l3 {
		goto bw
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if b8 == n {
		x = aM
		goto i
	}
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c5
	gn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gp
	ex = Fn1850(m, b+224, b+208)
	a = m.M
	if ex != 0 {
		x = aM
		goto i
	}
bw:
	b6 = I + 1
	goto bt
L:
	if base.F64_lt(r, float64(0)) != 0 {
		goto bx
	}
	bW = 2147483647
by:
	if base.F64_ne(r, r) != 0 {
		goto bz
	}
	bX = bW
bA:
	ab = bX
	goto K
bl:
	r = base.F64_convert_i32_s(int32(10) << (uint(aa) % 32))
	goto bm
bx:
	bW = -2147483648
	goto by
bz:
	bX = 0
	goto bA
bB:
	b3 = ac + 1
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(b3)
	aJ = b3
	goto bs
M:
	bY = H + 1
	goto bq
br:
	b2 = aI + H>>3*20 + H<<1&14
	er = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	if er == 0 {
		goto bB
	}
	goto M
bu:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(b5+I>>3*20+I<<1&14))))
	aL = ev
	goto bv
be:
	if Y == 1 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, _consts[15]))
	cc = Y * 24
	cd = cb + cc
	ce = c + cd
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+6)))
	if 11 < uint32(ae) {
		goto bC
	}
	if ae == 0 {
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	aP = c + eE + 8
	aQ = 0
bD:
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eF == l3 {
		goto bE
	}
	cf = aQ + 1
	if ae != cf {
		aP = aP + 12
		aQ = cf
		goto bD
	}
	goto c
N:
	eH = *(*int32)(unsafe.Add(a, uint32(c+ch+cc)+8))
	ci = c + eH + af*12
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == n {
		h = af
		e = c
		goto e
	}
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(ci+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(cj)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c6
	gq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gr
	eI = Fn1850(m, b+256, b+240)
	a = m.M
	if eI == 0 {
		goto c
	}
	h = af
	e = c
	goto e
bE:
	af = aQ + 1
	ch = cb
	goto N
bC:
	cg = Fn942(m, cd, ae, l3)
	a = m.M
	if cg == 0 {
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, _consts[15]))
	af = cg
	ch = eG
	goto N
ba:
	ck = -2147483648
	goto bb
bc:
	cl = 0
	goto bd
G:
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cn = c + base.I32_trunc_sat_f64_u(e6)
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gx
	eM = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(eM)
	goto H
a2:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gw
	Fn797(m, b+912, b+96)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if eL == 7 {
		goto G
	}
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c8
	goto H
a4:
	eP = Fn663(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	cD = base.F64_convert_i32_u(eP)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cD
	cp = co
	aU = cD
	c9 = 7
	goto a6
a5:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gH
	Fn796(m, l0, b+80, b+64, b+48)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto d
bF:
	eY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cw = e + eY
	cx = p << 3
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(cw+p+cx&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gQ
	fa = *(*float64)(unsafe.Add(a, uint32(cw+cx+p&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = fa
	goto d
ad:
	cE = *(*float64)(unsafe.Add(a, uint32(aS)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+17)))
	if O != 58 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	dc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	Fn1847(m, b+912, b+128)
	a = m.M
	gO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gP
	goto d
ac:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[15]))
	eU = *(*int32)(unsafe.Add(a, uint32(e+eT+cq*24)+8))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(e+eU+p*12+16))))
	if eV&1 == eS {
		goto bF
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ct = p<<3 + p&-8 + 8
	cu = eW
	goto ae
af:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gN
	Fn1170(m, l0, b+160, b+144)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto d
bG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = cE
	goto d
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, S, f, bs, bt, bu, bv, bw, bx, h, al, r, am, by, bz, i int64
	var an, T, U, bA, bB, ao, bC, bD, ap, aq, bE, bF, V, ar, as, bG int64
	var bH, at, au, av, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, aw, z, cb, cc, cd, j, ax, ce, cf, cg, ch, ci, ay, cj, ck int64
	var az, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, k, aA, A int64
	var W, cN, cO, l, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, c8, aB, c9, da, db, dc, dd, de, aC int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var aD, dL, dM, dN, dO, s, aE, dP, dQ, dR, dS, dT, aF, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, b, X, en, d, B, aG, aH, t, eo, ep, aI, C, u, eq, D int32
	var aJ, E, aK, Y, er, es, aL, et, eu, ev, Z, ew, ex, ey, F, ez int32
	var eA, aM, eB, aN, G, eC, eD, eE, aO, aP, eF, n, aQ, e, eG, eH int32
	var eI, eJ, aR, o, eK, eL, eM, aS, eN, eO, aT, eP, aU, H, eQ, eR int32
	var eS, aV, aa, eT, I, aW, ab, J, aX, ac, eU, eV, aY, aZ, p, eW int32
	var eX, eY, a0, eZ, e0, e1, e2, e3, a1, e4, a2, K, e5, e6, e7, a3 int32
	var a4, e8, e9, fa, fb, g, fc, fd, fe, ad, L, N, ae, af, O, q int32
	var P, a5, ff, a6, fg, fh, fi, ag, fj, a7, a8, a9, ah, ba, ai, fk int32
	var bb, fl, fm, fn, fo, fp, bc, bd, be, fq, bf, bg, fr, bh, Q, fs int32
	var ft, fu, bi, bj, bk, bl, fv, fw int32
	var fx, fy, fz, fA, fB, bm, bn, bo, bp, aj, fC, v, bq, R, fD, w float64
	var fE, x, fF, y, fG, ak, br, fH, fI float64
	c = 0
	em = m.G0
	b = em - 1408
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
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == c {
		goto w
	}
	fx = *(*float64)(unsafe.Add(a, uint32(l2)))
	if S != 7 {
		goto Q
	}
	fy = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fy) == 0 {
		goto w
	}
Q:
	X = base.I32_wrap_i64(S)
	if uint32(X+-1) < 2 {
		goto x
	}
	if X == 195 {
		goto x
	}
	if X != 67 {
		goto R
	}
x:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bt
	Fn896(m, b+1168, b+1088, b+1072, b+1056)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
S:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bx
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	B = d + base.I32_trunc_sat_f64_u(fx)
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG < 1 {
		goto y
	}
	aH = aG
	t = 0
T:
	if uint32(aH) <= uint32(t) {
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(eo) <= uint32(t) {
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+ep+t<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = r
	am = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = r
	if r == 0 {
		goto b
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	C = base.I32_trunc_sat_f64_u(fz)
	if r != 7 {
		goto V
	}
	if C == 0 {
		goto b
	}
V:
	u = base.I32_wrap_i64(r)
	switch u + -33 {
	case 0:
		goto W
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto i
	case 3, 34:
		goto z
	case 39:
		goto X
	default:
	}
	if u != 195 {
		goto i
	}
z:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
	Fn814(m, b+1328, b+288, 7)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	I = d + base.I32_trunc_sat_f64_u(fE)
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if aW < 1 {
		goto b
	}
	ab = d + C
	J = 0
	aX = aW
	ac = d
Y:
	if uint32(aX) <= uint32(J) {
		goto j
	}
	eU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(eU) <= uint32(J) {
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k = *(*int64)(unsafe.Add(a, uint32(ac+eV)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k
k:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = A
	W = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = A
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cO
	if base.I32_wrap_i64(A) != 1 {
		goto aa
	}
	switch u + -67 {
	case 0:
		goto A
	case 1, 2, 3, 4:
		goto ab
	case 5:
		goto ac
	default:
	}
	if u == 195 {
		goto A
	}
ab:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cW
	Fn789(m, b+1392, b+176, b+160)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cY
l:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = de
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1272)))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if e3 != 1 {
		goto ad
	}
	a1 = base.I32_wrap_i64(aC)
	if a1 == 72 {
		goto ae
	}
	if a1 != 0 {
		goto af
	}
	Fn1758(m, 42, 42680)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1758(m, 42, 5200)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bv
	goto S
a:
	return
ag:
	Fn1758(m, 42, 42680)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = el
	m.G0 = b + 1408
	return
g:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = al
	goto h
U:
	if h&4398046511104 != 0 {
		aI = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
b:
	bk = t + 1
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if bk < bl {
		aH = bl
		t = bk
		goto T
	}
	goto y
B:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dG
	Fn797(m, b+1344, b+512)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if fb != 7 {
		goto b
	}
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	g = d + base.I32_trunc_sat_f64_u(fG)
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if fc != 0 {
		goto ah
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = fd
ai:
	if ad < 1 {
		goto b
	}
	L = 0
	N = L
	ae = 8
	af = L
	O = L
	q = L
aj:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if P != 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(d+(O+a5)+16))))
	if ff&4 == 0 {
		goto m
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dI
	a6 = d + a5 + q*20
	a7 = a6
	a8 = a6 + 18
al:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ak = base.F64_convert_i32_s(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = base.I64_extend_i32_u(a9) & 255
	if P != 0 {
		goto am
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = d + (O + ba)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if fk&1 == 0 {
		goto an
	}
	bc = ba
	bd = q*20 + 8
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 6
	be = *(*int32)(unsafe.Add(a, uint32(d+bd+bc)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(be)
	if be != 0 {
		goto ap
	}
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aD
d:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dT
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1336)))
	if a9&255 != 1 {
		goto aq
	}
	bg = base.I32_wrap_i64(aF)
	if bg == 72 {
		goto ar
	}
	if bg != 0 {
		goto as
	}
	Fn1758(m, 42, 42680)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn1758(m, 42, 42680)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if 11 < uint32(u+-80) {
		goto B
	}
	goto z
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 72
	bq = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bq
	n = d + C
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aQ < 1 {
		goto B
	}
	e = 0
au:
	eG = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(eG) <= uint32(e) {
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(eH) <= uint32(e) {
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ca = *(*int64)(unsafe.Add(a, uint32(d+eI+e<<3)))
	if ca == 0 {
		goto e
	}
	R = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = R
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aw
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = z
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = z
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cd
	Fn703(m, b+1312, b+1040, b+1024)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bq
	if -1 < e {
		o = e
		goto av
	}
	if base.F64_gt(R, float64(0)) != 0 {
		goto aw
	}
	aR = 0
ax:
	o = aR
av:
	if 2147483646 < uint32(o) {
		goto C
	}
	if base.F64_ne(R, base.F64_convert_i32_u(o)) != 0 {
		goto C
	}
	eK = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(eK) <= uint32(o) {
		goto n
	}
	eL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(eL) <= uint32(o) {
		goto n
	}
	eM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+eM+o<<3)))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j
o:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ck
az:
	az = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1336)))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if eO != 1 {
		goto aA
	}
	aT = base.I32_wrap_i64(az)
	if aT == 72 {
		goto aB
	}
	if aT != 0 {
		goto aC
	}
	Fn1758(m, 42, 42680)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bz
	Fn849(m, b+1328, b+816)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	D = d + base.I32_trunc_sat_f64_u(fA)
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ < 1 {
		goto b
	}
	E = 0
	aK = aJ
	Y = d
aD:
	if uint32(aK) <= uint32(E) {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(er) <= uint32(E) {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(Y+es)))
	if i == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(i) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
q:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = T
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	Fn533(m, b+1280, b+800, b+784)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if eu != 0 {
		goto aF
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.I32_trunc_sat_f64_u(fB) == 0 {
		goto c
	}
aF:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ao
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bD
	ap = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	Fn807(m, b+1264, b+768, b+752, -2091850227)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(aq+-1) {
		goto aG
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto D
	}
c:
	aO = E + 1
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aO < aP {
		E = aO
		aK = aP
		Y = Y + 8
		goto aD
	}
	goto b
aH:
	Fn1758(m, 42, 42680)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = an
	goto q
aE:
	if i&4398046511104 != 0 {
		aL = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto q
D:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = as
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bH
	at = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = au
	Fn796(m, b+1232, b+720, b+704, b+688)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	av = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1272)))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if eA != 1 {
		goto aI
	}
	aM = base.I32_wrap_i64(av)
	if aM == 72 {
		goto aJ
	}
	if aM != 0 {
		goto aK
	}
	Fn1758(m, 42, 42680)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if aq == 0 {
		goto c
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
	Z = b + 736
	V = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if V != 1 {
		goto aL
	}
	bo = *(*float64)(unsafe.Add(a, uint32(Z)))
	bp = float64(0)
	F = base.F64_gt(bo, bp) | base.F64_lt(bo, bp)
r:
	if F == 0 {
		goto c
	}
	goto D
aL:
	aj = *(*float64)(unsafe.Add(a, uint32(Z)))
	if V&-129 == 67 {
		ew = 0
		ex = *(*int32)(unsafe.Add(a, _consts[1]))
		ey = *(*int32)(unsafe.Add(a, uint32(ex+base.I32_trunc_sat_f64_u(aj))))
		F = base.B2i32(ey != ew)
		goto r
	}
	if V == 4 {
		F = base.F64_ne(aj, float64(0))
		goto r
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0)
	goto r
aI:
	if av == 0 {
		goto aH
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	Fn794(m, b+1200, b+672, b+656, b+640)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b9
	goto c
E:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b1
	goto c
aK:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bZ
	Fn794(m, b+1200, b+560, b+544, b+528)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto E
aJ:
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	v = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto F
	}
	G = base.I32_trunc_sat_f64_u(v)
aM:
	if 2147483646 < uint32(G) {
		goto G
	}
	if base.F64_ne(v, base.F64_convert_i32_u(G)) != 0 {
		goto G
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	Fn1834(m, base.I32_trunc_sat_f64_u(fC), G, b+576)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bL
aN:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bT
	goto E
F:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aO
	}
	aN = 0
aP:
	G = aN
	goto aM
aO:
	aN = -1
	goto aP
G:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	Fn794(m, b+1184, b+624, b+608, b+592)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto aN
e:
	aV = e + 1
	if aV < e {
		goto aQ
	}
	aa = aV
aR:
	if aa < aQ {
		e = aa
		goto au
	}
	goto i
aw:
	aR = -1
	goto ax
n:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ay
	goto o
C:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = R
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ax
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ax
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cg
	Fn789(m, b+1392, b+1008, b+992)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ci
	goto az
ay:
	if j&4398046511104 != 0 {
		aS = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
s:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cK
	goto e
aA:
	if az == 0 {
		goto at
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cI
	Fn794(m, b+1232, b+976, b+960, b+944)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto s
aC:
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cC
	Fn794(m, b+1232, b+864, b+848, b+832)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto s
aB:
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	w = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto H
	}
	H = base.I32_trunc_sat_f64_u(w)
aS:
	if 2147483646 < uint32(H) {
		goto I
	}
	if base.F64_ne(w, base.F64_convert_i32_u(H)) != 0 {
		goto I
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
	Fn1834(m, base.I32_trunc_sat_f64_u(fD), H, b+880)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = co
aT:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cw
	goto s
H:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aU
	}
	aU = 0
aV:
	H = aU
	goto aS
aU:
	aU = -1
	goto aV
I:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cu
	Fn794(m, b+1216, b+928, b+912, b+896)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto aT
aQ:
	aa = 2147483647
	goto aR
aW:
	Fn1758(m, 42, 42680)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aA
	goto k
Z:
	if k&4398046511104 != 0 {
		aY = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
J:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dc
	goto l
f:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = da
	goto J
t:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aB
	goto f
A:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c8
	Fn584(m, b+1216, b+240, b+224)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto l
aa:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c2
	Fn789(m, b+1392, b+272, b+256)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c4
	goto l
ac:
	x = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto K
	}
	p = base.I32_trunc_sat_f64_u(x)
aX:
	if 2147483646 < uint32(p) {
		goto L
	}
	if base.F64_ne(x, base.F64_convert_i32_u(p)) != 0 {
		goto L
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(eW) <= uint32(p) {
		goto t
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(eX) <= uint32(p) {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+eY+p<<3)))
	if l == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(l) {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = l
	goto f
K:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aZ
	}
	aZ = 0
a0:
	p = aZ
	goto aX
aZ:
	aZ = -1
	goto a0
L:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cS
	Fn789(m, b+1200, b+208, b+192)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto J
aY:
	if l&4398046511104 != 0 {
		a0 = b + 1392
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
u:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dE
	a3 = J + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a3 < a4 {
		J = a3
		aX = a4
		ac = ac + 8
		goto Y
	}
	goto b
ad:
	if aC == 0 {
		goto aW
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dC
	Fn794(m, b+1200, b+144, b+128, b+112)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto u
af:
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	Fn794(m, b+1200, b+32, b+16, b)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto u
ae:
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	y = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto M
	}
	K = base.I32_trunc_sat_f64_u(y)
a1:
	if 2147483646 < uint32(K) {
		goto N
	}
	if base.F64_ne(y, base.F64_convert_i32_u(K)) != 0 {
		goto N
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dg
	Fn1834(m, base.I32_trunc_sat_f64_u(fF), K, b+48)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = di
a2:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dq
	goto u
M:
	if base.F64_gt(y, float64(0)) != 0 {
		goto a3
	}
	a2 = 0
a4:
	K = a2
	goto a1
a3:
	a2 = -1
	goto a4
N:
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = do
	Fn794(m, b+1184, b+96, b+80, b+64)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto a2
ah:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ad = fe
	goto ai
m:
	bi = 8
	bj = q + 1
	if ad != bj {
		N = N + 12
		ae = ae + bi
		af = af + bi
		O = O + 20
		q = bj
		goto aj
	}
	goto b
ak:
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[15]))
	fi = *(*int32)(unsafe.Add(a, uint32(d+fh+P*24)+8))
	ag = d + (N + fi)
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if fj&4 == fg {
		goto m
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dK
	a7 = ag + 8
	a8 = ag + 17
	goto al
a5:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(d+(q+bf+af&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dR
	fH = *(*float64)(unsafe.Add(a, uint32(d+(bf+bb))))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = fH
	goto d
an:
	br = *(*float64)(unsafe.Add(a, uint32(ai+8)))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(ai+17))))
	if s != 58 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = s
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	Fn1847(m, b+1392, b+464)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dQ
	goto d
am:
	bb = ae + q&-8
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[15]))
	fn = *(*int32)(unsafe.Add(a, uint32(d+fm+P*24)+8))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(d+(N+fn)+16))))
	if fo&1 == fl {
		goto a5
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bc = fp
	bd = bb
	goto ao
ap:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dO
	Fn1170(m, b+1168, b+496, b+480)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto d
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = br
	goto d
v:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ej
	goto m
aq:
	if aF == 0 {
		goto ag
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eh
	Fn794(m, b+1248, b+448, b+432, b+416)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto v
as:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eb
	Fn794(m, b+1248, b+336, b+320, b+304)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto v
ar:
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if -1 < ah {
		Q = ah
		goto a7
	}
	if base.F64_gt(ak, float64(0)) != 0 {
		goto a8
	}
	bh = 0
a9:
	Q = bh
a7:
	if 2147483646 < uint32(Q) {
		goto O
	}
	if base.F64_ne(ak, base.F64_convert_i32_u(Q)) != 0 {
		goto O
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dV
	Fn1834(m, base.I32_trunc_sat_f64_u(fI), Q, b+352)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dX
P:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d5
	goto v
a8:
	bh = -1
	goto a9
O:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d3
	Fn794(m, b+1232, b+400, b+384, b+368)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto P
	goto P
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c9 = Fn1133(m, l1)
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
	df = Fn1133(m, l1)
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
	Fn1139(m, b+16, l1, z, ac, c, l3)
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
	*(*int32)(unsafe.Add(a, _consts[68])) = 28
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
	dk = Fn1133(m, l1)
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
	dp = Fn1133(m, l1)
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
	du = Fn1133(m, l1)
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
	dz = Fn1133(m, l1)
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
	dE = Fn1133(m, l1)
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
	dJ = Fn1133(m, l1)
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
	dO = Fn1133(m, l1)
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
	Fn1925(m, aL, base.I64_extend_i32_u(Q), 0, jR+89)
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
	dT = Fn1133(m, l1)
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
	dY = Fn1133(m, l1)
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
	d3 = Fn1133(m, l1)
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
	d8 = Fn1133(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[68])) = 28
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
	g3 = Fn1140(m, l1, l3)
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
	ek = Fn1133(m, l1)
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
	ed = Fn1133(m, l1)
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
	ep = Fn1133(m, l1)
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
	ew = Fn1133(m, l1)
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
	eC = Fn1133(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[68])) = 28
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
	tq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = tq | 1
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
	eN = Fn1133(m, l1)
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
	Fn1908(m, b+48, ph, pi, pj, pk)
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
	Fn1925(m, aZ, r, 0, k9+49)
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
	*(*int32)(unsafe.Add(a, _consts[68])) = 68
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
	Fn1908(m, b+112, pp, pq, hj, hk)
	a = m.M
	pr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ps = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Fn1908(m, b+96, pr, ps, hj, hk)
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
	Fn1925(m, a0, base.I64_extend_i32_u(ld), g7, 112-le)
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
	Fn1925(m, a1, base.I64_extend_i32_u(aY), 0, 112-lg)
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
	*(*int32)(unsafe.Add(a, _consts[68])) = 68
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
	Fn1908(m, b+160, px, py, hq, hr)
	a = m.M
	pz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	pA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn1908(m, b+144, pz, pA, hq, hr)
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
	Fn1925(m, a2, base.I64_extend_i32_u(lk), hf, 112-ll)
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
	Fn1908(m, b+192, pH, pI, pJ, pK)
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
	Fn1925(m, a3, base.I64_extend_i32_u(lp), hm, 112-lq)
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
	Fn1908(m, b+272, pR, pS, pT, pU)
	a = m.M
	lU = b + 256
	cl = *(*int32)(unsafe.Add(a, uint32((8-J)<<2)+uint32(_consts[70])))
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
	Fn1907(m, b+240, pX, pY, pZ, p0)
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
	Fn1925(m, a4, base.I64_extend_i32_u(lJ), ht, 112-lK)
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
	Fn1925(m, a5, base.I64_extend_i32_u(e5), 0, 112-lM)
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
	Fn1908(m, b+352, p7, p8, p9, qa)
	a = m.M
	mb = b + 336
	cn = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[71])))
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
	Fn1908(m, b+320, qd, qe, qf, qg)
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
	Fn1925(m, a6, base.I64_extend_i32_u(lQ), hB, 112-lR)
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
	Fn1925(m, a7, base.I64_extend_i32_u(e6), 0, 112-lT)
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
	Fn1925(m, a8, base.I64_extend_i32_u(lX), hJ, 112-lY)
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
	Fn1925(m, a9, base.I64_extend_i32_u(l7), hO, 112-l8)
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
	Fn1925(m, ba, base.I64_extend_i32_u(cm), 0, 112-ma)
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
	Fn1925(m, bb, base.I64_extend_i32_u(me), hW, 112-mf)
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
	fb = *(*int32)(unsafe.Add(a, uint32((8-fa)<<2)+uint32(_consts[70])))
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
	Fn1908(m, b+848, qn, qm, 0, 4619810130798575616)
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
	Fn1910(m, bk, qq, qr, qs, qt)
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
	Fn1908(m, b+800, qx, qw, 0, 4619810130798575616)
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
	Fn1910(m, bm, qA, qB, qC, qD)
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
	Fn1908(m, b+752, qH, qG, ie, 4619810130798575616)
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
	Fn1910(m, bo, qK, qL, qM, qN)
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
	Fn1908(m, b+704, qS, qT, qU, qV)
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
	Fn1910(m, bz, L, N, rf, rg)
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
	Fn1902(m, bG, D, E, 0, 4611404543450677248)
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
	Fn1910(m, bH, D, E, 0, 4611404543450677248)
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
		at = 33729488
		goto f
	}
	if base.B2i32(i|aa|(0|c3) == 0) == 0 {
		goto eR
	}
	at = 33729496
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
	Fn1910(m, bI, iu, it, G, p)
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
	Fn1910(m, bJ, rR, rS, iv, iw^int64(-9223372036854775807-1))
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
	Fn1908(m, b+416, y, ca, h, 4611123068473966592)
	a = m.M
	c4 = p & 9223372036854775807
	iL = 9223090561878065152
	if c4 == iL {
		goto e2
	}
	oj = base.B2i32(uint64(iL) < uint64(c4))
e3:
	if oj != 0 {
		au = 33729488
		goto g
	}
	if base.B2i32(h|G|(0|c4) == 0) == 0 {
		goto e4
	}
	au = 33729496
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
		av = 33729488
		goto h
	}
	if base.B2i32(ab|y|(4643211215818981376|c5) == 0) == 0 {
		goto e9
	}
	av = 33729496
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
	*(*int32)(unsafe.Add(a, _consts[68])) = 68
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
	Fn1908(m, g+32, ay, ax, 0, 9222809086901354496)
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
	Fn1908(m, g, az, aA, 0, base.I64_extend_i32_u(bL+16383)<<48)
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
	Fn1925(m, bi, base.I64_extend_i32_u(ar), 0, 112-m5)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bi)))
	h3 = ql
	h4 = base.I64_extend_i32_u(m5)<<48 + (qk ^ 281474976710656) + 4611404543450677248
	goto et
ev:
	na = base.I32_clz(ft) ^ 31
	Fn1925(m, bj, base.I64_extend_i32_u(ft), 0, 112-na)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	qp = *(*int64)(unsafe.Add(a, uint32(bj)))
	h6 = qp
	h7 = base.I64_extend_i32_u(na)<<48 + (qo ^ 281474976710656) + 4611404543450677248
	goto ew
ey:
	ng = base.I32_clz(fv) ^ 31
	Fn1925(m, bl, base.I64_extend_i32_u(fv), 0, 112-ng)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	qz = *(*int64)(unsafe.Add(a, uint32(bl)))
	h9 = qz
	ia = base.I64_extend_i32_u(ng)<<48 + (qy ^ 281474976710656) + 4611404543450677248
	goto ez
eB:
	nm = base.I32_clz(fw) ^ 31
	Fn1925(m, bn, base.I64_extend_i32_u(fw), 0, 112-nm)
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
	Fn1925(m, bp, base.I64_extend_i32_u(ns), ih, 112-nt)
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
	Fn1902(m, bv, c1, bX, q0, q1)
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
	Fn1910(m, bw, c1, bX, ip, iq^int64(-9223372036854775807-1))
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
	Fn1910(m, bx, ir, is, q7, q8)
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
	Fn1925(m, bs, s, 0, nC+49)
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
	Fn1925(m, bu, t, 0, nI+49)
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
	Fn1910(m, bB, L, N, rn, ro)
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
	Fn1925(m, by, u, 0, nR+49)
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
	Fn1910(m, bD, L, N, rv, rw)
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
	Fn1925(m, bA, v, 0, nV+49)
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
	Fn1910(m, bF, L, N, rD, rE)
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
	Fn1925(m, bC, w, 0, nZ+49)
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
	Fn1925(m, bE, x, 0, n3+49)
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
	at = 33729504
	goto f
fZ:
	if aa^i|(F^i) == 0 {
		goto f0
	}
	oe = 33729512
f1:
	at = oe
	goto f
fY:
	if aa^i|(F^i) == 0 {
		goto f2
	}
	od = 33729512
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
	at = 33729504
	goto f
fW:
	ob = base.B2i32(uint64(aa) < uint64(i))
	goto fX
f4:
	oc = base.B2i32(uint64(i) < uint64(aa))
	goto f5
f2:
	od = 33729496
	goto f3
f0:
	oe = 33729496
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
	au = 33729504
	goto g
ga:
	if G^h|(p^h) == 0 {
		goto gb
	}
	on = 33729512
gc:
	au = on
	goto g
f9:
	if G^h|(p^h) == 0 {
		goto gd
	}
	om = 33729512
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
	au = 33729504
	goto g
f7:
	ok = base.B2i32(uint64(G) < uint64(h))
	goto f8
gf:
	ol = base.B2i32(uint64(h) < uint64(G))
	goto gg
gd:
	om = 33729496
	goto ge
gb:
	on = 33729496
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
	av = 33729504
	goto h
gl:
	if y^ab|(H^O) == 0 {
		goto gm
	}
	ot = 33729512
gn:
	av = ot
	goto h
gk:
	if y^ab|(H^O) == 0 {
		goto gp
	}
	os = 33729512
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
	av = 33729504
	goto h
gi:
	oq = base.B2i32(uint64(y) < uint64(ab))
	goto gj
gr:
	or = base.B2i32(uint64(ab) < uint64(y))
	goto gs
gp:
	os = 33729496
	goto gq
gm:
	ot = 33729496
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
	Fn1908(m, g+64, ay, ax, 0, 32088147345014784)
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
	Fn1908(m, g+16, iR, iQ, 0, 9222809086901354496)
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
	Fn1908(m, g+48, iT, iS, 0, 32088147345014784)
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
func Fn1142(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 != 0 {
		a = *(*int32)(unsafe.Add(b, uint32(l0)))
		return base.B2i32(a == 0)
	}
	return 1
}
func Fn1155(m *base.Module, l0 int32) {
	a := m.M
	var v, w, e, i, x, f, n, y, b, z, c, A, B, C, D, E int32
	var F, G, H, o, j, p, I, k, l, q, r, J, g, s, K, L int32
	var N, h, O, t, d, P, u int64
	var Q, R, S, T, U, V, W, X float64
	if l0 == 0 {
		goto b
	}
	if 1 <= l0 {
		goto d
	}
	n = 0
e:
	if n == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	b = y + l0
	z = m.G0
	c = z - 16
	m.G0 = c
	Q = *(*float64)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1770(m, Q, A)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1770(m, R, B)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(b)+32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1770(m, S, C)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1770(m, T, D)
	a = m.M
	U = *(*float64)(unsafe.Add(a, uint32(b)+64))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1770(m, U, E)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1770(m, V, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G != 1 {
		goto f
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+96))
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1770(m, W, H)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(o) < 2 {
		goto g
	}
	Fn1770(m, base.F64_convert_i32_u(o), 72)
	a = m.M
g:
	j = b + 168
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p < 1 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	k = j + I
	l = p
	q = 0
i:
	d = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(d) < 18444492273895866368 {
		g = l
		goto c
	}
	if d&4398046511104 == 0 {
		goto j
	}
	Fn1739(m, c, d)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = P
k:
	r = base.I32_wrap_i64(u)
	if uint32(r) < 3 {
		g = l
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	Fn1770(m, X, r)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = J
c:
	s = q + 1
	if s < g {
		k = k + 8
		l = g
		q = s
		goto i
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K != 2 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn1824(m, j, j+L)
	a = m.M
l:
	m.G0 = c + 16
b:
	return
d:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[72]))
	e = w + int32(uint32(l0)>>5)&67108832
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	h = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if N&h == 0 {
		f = v
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[73]))
	if x == i {
		goto m
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if O&h == 0 {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
m:
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if t&h != 0 {
		f = i
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t | h
	f = 1
a:
	n = f
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	u = int64(uint64(d)>>43) & 255
	goto k
}
func Fn1156(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, c, r, s, t, u, v, w, x, y, i, f, j, z int32
	var g, h, k, l, A, e, n, B, C int32
	var D, E, F, G, H, I, J, K float64
	var d, L, o int64
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	b = p + l0
	q = m.G0
	c = q - 16
	m.G0 = c
	D = *(*float64)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1770(m, D, r)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1770(m, E, s)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(b)+32))
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1770(m, F, t)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(b)+48))
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1770(m, G, u)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(b)+64))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1770(m, H, v)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1770(m, I, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x != 1 {
	} else {
		J = *(*float64)(unsafe.Add(a, uint32(b)+96))
		y = *(*int32)(unsafe.Add(a, uint32(b)+104))
		Fn1770(m, J, y)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(i) < 2 {
	} else {
		Fn1770(m, base.F64_convert_i32_u(i), 72)
		a = m.M
	}
	f = b + 168
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j < 1 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(b)+128))
		g = f + z
		h = j
		k = 0
		for {
			d = *(*int64)(unsafe.Add(a, uint32(g)))
			if uint64(d) < 18444492273895866368 {
				e = h
			} else {
				if d&4398046511104 == 0 {
					*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
					o = int64(uint64(d)>>43) & 255
				} else {
					Fn1739(m, c, d)
					a = m.M
					L = *(*int64)(unsafe.Add(a, uint32(c)+8))
					o = L
				}
				l = base.I32_wrap_i64(o)
				if uint32(l) < 3 {
					e = h
				} else {
					K = *(*float64)(unsafe.Add(a, uint32(c)))
					Fn1770(m, K, l)
					a = m.M
					A = *(*int32)(unsafe.Add(a, uint32(b)+132))
					e = A
				}
			}
			n = k + 1
			if n < e {
				g = g + 8
				h = e
				k = n
				continue
			}
			break
			break
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B != 2 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(b)+128))
		Fn1824(m, f, f+C)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn1772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var do, c, dp, bZ, b0, aD, dq, aE, dr, ds, aF, aG, t, dt, du, dv int32
	var aH, dw, aI, b1, aJ, b2, aK, b3, i, dx, J, b4, dy, aL, aM, u int32
	var dz, dA, dB, aN, dC, b5, b6, b7, b8, j, b9, dD, K, ca, dE, aO int32
	var aP, v, dF, dG, dH, aQ, dI, cb, L, N, dJ, dK, h, b, dL, O int32
	var dM, dN, cc, dO, dP, dQ, aR, dR, dS, dT, aS, dU, dV, cd, dW, dX int32
	var dY, dZ, ce, d0, d1, aT, d2, d3, d4, d5, d6, cf, k, cg, d7, d8 int32
	var P, ch, d, ci, d9, Q, R, cj, aU, aV, ck, cl, aW, cm, cn, aX int32
	var co, aY, aZ, S, ea, eb, cp, cq, cr, cs, ct, cu, cv, T, cw, ec int32
	var a0, cx, cy, ed, cz, ee, a1, w, ef, cA, cB, cC, cD, cE, cF, cG int32
	var U, eg, V, eh, ei, ej, l, ek, W, cH, el, a2, a3, x, em, en int32
	var eo, a4, ep, e, a5, cI, eq, X, cJ, a6, er, cK, es, a7, cL, a8 int32
	var et, cM, eu, cN, cO, ev, ew, ex, cP, a9, ey, ba, ez, eA, bb, bc int32
	var y, eB, eC, eD, bd, eE, eF, be, bf, cQ, cR, bg, eG, bh, eH, eI int32
	var bi, bj, z, eJ, eK, eL, bk, bl, eM, bm, eN, eO, bn, bo, A, eP int32
	var eQ, eR, bp, eS, Y, eT, eU, eV, eW, bq, br, f, g, cS, Z, eX int32
	var bs, eY, bt, eZ, bu, cT, e0, e1, aa, cU, e2, e3, e4, e5, e6, bv int32
	var e7, e8, e9, bw, fa, fb, cV, fc, fd, fe, ff, fg, n, fh, fi, fj int32
	var bx, fk, fl, fm, by, fn, fo, cW, fp, fq, fr, fs, ft, ab, cX, fu int32
	var fv, fw, fx, fy, bz, fz, fA, fB, bA, fC, fD, cY, fE, fF, fG, fH int32
	var fI, o, fJ, fK, fL, bB, fM, fN, fO, bC, fP, fQ, cZ, fR, fS, fT int32
	var fU, fV, ac, fW, fX, fY, c0, ad, fZ, bD, f0, bE, f1, bF, c1, f2 int32
	var B, f3, ae, c2, f4, bG, bH, C, f5, f6, f7, bI, f8, D, f9, af int32
	var c3, ga, bJ, bK, E, gb, gc, gd, bL, ge, gf, gg, bM, gh, ag, c4 int32
	var gi, bN, bO, F, gj, gk, gl, bP, gm, c5, ah, gn, ai, gp, gq, gr int32
	var c6, c7, bQ, gs, bR, gt, gu, bS, bT, G, gv, gw, gx, bU, gy, gz int32
	var c8, c9, gA, bV, gB, aj, gC, gD, gE, gF, da, db, gG, bW, gH, ak int32
	var gI, gJ int32
	var al, gK, am, gL, an, gM, dc, gN, ao, gO, gP, gQ, ap, gR, aq, gS float64
	var ar, gT, gU, p, gV, gW, q, gX, as, gY, at, gZ float64
	var g0, au, g1, dd, g2, g3, av, g4, de, H, g5, df, I, g6, dg, g7 int64
	var aw, g8, dh, g9, ax, ha, di, hb, ay, hc, dj, hd, az, he, dk, r int64
	var hf, bX, s, hg, bY, hh, aA, hi, dl, hj, aB, hk, dm, hl, aC, hm int64
	var dn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ds, dy, dE, ec, el, eA, eI, eO, eV, fY, f4, ga, ge, gi, gu
	do = m.G0
	c = do - 16
	m.G0 = c
	switch l1 + -5 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	case 4:
		goto V
	case 6, 7:
		goto W
	case 10:
		goto X
	case 23:
		goto Y
	case 24:
		goto Z
	case 25, 26:
		goto aa
	case 27:
		goto ab
	case 32:
		goto ac
	case 33, 34:
		goto ad
	case 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45:
		goto ae
	case 53:
		goto af
	case 67:
		goto ag
	case 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto ah
	}
a:
	m.G0 = c + 16
	return
w:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
	da = gF + l0
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if db == gE {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(da)+8))
	bW = db - gG + -4
	if bW < 1 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, _consts[72]))
	ak = gH + int32(uint32(bW)>>5)&67108832
	hl = *(*int64)(unsafe.Add(a, uint32(ak)))
	aC = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bW)>>4))) % 64)
	if hl&aC == 0 {
		goto a
	}
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[73]))
	if gJ == gI {
		goto ai
	}
	hm = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if hm&aC == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
ai:
	dn = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if dn&aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = dn | aC
	goto a
X:
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[1]))
	c8 = gz + l0
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if c9 == gy {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	bV = c9 - gA + -4
	if 1 <= bV {
		goto aj
	}
ak:
	goto a
V:
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[1]))
	gg = *(*int32)(unsafe.Add(a, uint32(gf+l0)))
	as = base.F64_convert_i32_u(gg)
	bM = 195
	gh = *(*int32)(unsafe.Add(a, _consts[75]))
	if gh != 0 {
		goto al
	}
	Fn1773(m, as, bM)
	a = m.M
x:
	gm = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(c5+l0)+12))
	if ah == gm {
		c6 = c5
		goto am
	}
	if 1 <= ah {
		goto an
	}
ao:
	gr = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = gr
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+l0)+16))
	if c7 == 0 {
		goto a
	}
	at = base.F64_convert_i32_s(c7)
	bQ = 72
	gs = *(*int32)(unsafe.Add(a, _consts[75]))
	if gs != 0 {
		goto ap
	}
	Fn1773(m, at, bQ)
	a = m.M
y:
	goto a
ae:
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int64)(unsafe.Add(a, uint32(f8+l0)))
	if 18444492273895866367 < uint64(s) {
		goto aq
	}
	bY = 1
	q = base.F64_reinterpret_i64(s)
z:
	D = base.I32_wrap_i64(bY)
	f9 = *(*int32)(unsafe.Add(a, _consts[75]))
	if f9 != 0 {
		goto ar
	}
	Fn1773(m, q, D)
	a = m.M
A:
	goto a
S:
	f2 = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int64)(unsafe.Add(a, uint32(f2+l0)))
	if 18444492273895866367 < uint64(r) {
		goto as
	}
	bX = 1
	p = base.F64_reinterpret_i64(r)
B:
	B = base.I32_wrap_i64(bX)
	f3 = *(*int32)(unsafe.Add(a, _consts[75]))
	if f3 != 0 {
		goto at
	}
	Fn1773(m, p, B)
	a = m.M
C:
	goto a
Z:
	Fn1807(m, l0)
	a = m.M
	goto a
Y:
	fY = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[82]))
	ad = *(*int32)(unsafe.Add(a, _consts[83]))
	fZ = *(*int32)(unsafe.Add(a, _consts[84]))
	if ad != fZ {
		bF = ad
		c1 = c0
		goto au
	}
	if ad != 0 {
		goto av
	}
	bD = 64
aw:
	*(*int32)(unsafe.Add(a, _consts[84])) = bD
	f0 = 0
	bE = Fn386(m, c0, bD<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[82])) = bE
	if bE == f0 {
		goto w
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[83]))
	bF = f1
	c1 = bE
au:
	*(*int32)(unsafe.Add(a, _consts[83])) = bF + 1
	*(*int32)(unsafe.Add(a, uint32(c1+bF<<2))) = l0
	goto a
aa:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = eW + l0
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	f = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	cS = *(*int32)(unsafe.Add(a, _consts[85]))
	Z = *(*int32)(unsafe.Add(a, _consts[86]))
	eX = *(*int32)(unsafe.Add(a, _consts[87]))
	if Z != eX {
		bu = Z
		cT = cS
		goto ax
	}
	if Z != 0 {
		goto ay
	}
	bs = 64
az:
	*(*int32)(unsafe.Add(a, _consts[87])) = bs
	eY = 0
	bt = Fn386(m, cS, bs<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[85])) = bt
	if bt == eY {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[86]))
	bu = eZ
	cT = bt
ax:
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(cT+bu<<2))) = l0
	if g == e0 {
		goto b
	}
	if g < 1 {
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[72]))
	aa = e1 + int32(uint32(g)>>5)&67108832
	g9 = *(*int64)(unsafe.Add(a, uint32(aa)))
	cU = int32(uint32(g) >> 4)
	ax = int64(1) << (uint(base.I64_extend_i32_u(cU)) % 64)
	if g9&ax == 0 {
		goto j
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[73]))
	if e3 == e2 {
		goto aA
	}
	ha = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if ha&ax == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
aA:
	di = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if di&ax != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = di | ax
j:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[76]))
	if e5 == e4 {
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[88]))
	bv = int32(uint32(g) >> 13)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+bv))))
	switch e7 + -1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
d:
	fg = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(fg+g)+4))
	if n == g+16 {
		goto b
	}
	if n < 1 {
		goto b
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[76]))
	if fi == fh {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, _consts[88]))
	bx = int32(uint32(n) >> 13)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj+bx))))
	switch fk + -1 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
b:
	if f == 0 {
		goto c
	}
	if f < 1 {
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = ft + int32(uint32(f)>>5)&67108832
	hb = *(*int64)(unsafe.Add(a, uint32(ab)))
	cX = int32(uint32(f) >> 4)
	ay = int64(1) << (uint(base.I64_extend_i32_u(cX)) % 64)
	if hb&ay == 0 {
		goto k
	}
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[73]))
	if fv == fu {
		goto aF
	}
	hc = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if hc&ay == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
aF:
	dj = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if dj&ay != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = dj | ay
k:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[76]))
	if fx == fw {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, _consts[88]))
	bz = int32(uint32(f) >> 13)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy+bz))))
	switch fz + -1 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
e:
	fI = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(fI+f)+4))
	if o == f+16 {
		goto c
	}
	if o < 1 {
		goto c
	}
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, _consts[76]))
	if fK == fJ {
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, _consts[88]))
	bB = int32(uint32(o) >> 13)
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+bB))))
	switch fM + -1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
c:
	if br < 1 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, _consts[72]))
	ac = fV + int32(uint32(br)>>5)&67108832
	hd = *(*int64)(unsafe.Add(a, uint32(ac)))
	az = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(br)>>4))) % 64)
	if hd&az == 0 {
		goto a
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[73]))
	if fX == fW {
		goto aK
	}
	he = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if he&az == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
aK:
	dk = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if dk&az != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = dk | az
	goto a
W:
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	be = eF + l0
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(be)))
	if cR == eE {
		goto l
	}
	aq = base.F64_convert_i32_s(cR)
	bg = 72
	eG = *(*int32)(unsafe.Add(a, _consts[75]))
	if eG != 0 {
		goto aL
	}
	Fn1773(m, aq, bg)
	a = m.M
l:
	if cQ == 0 {
		goto m
	}
	ar = base.F64_convert_i32_s(cQ)
	bl = 72
	eM = *(*int32)(unsafe.Add(a, _consts[75]))
	if eM != 0 {
		goto aM
	}
	Fn1773(m, ar, bl)
	a = m.M
m:
	if bf < 1 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, _consts[72]))
	Y = eS + int32(uint32(bf)>>5)&67108832
	g7 = *(*int64)(unsafe.Add(a, uint32(Y)))
	aw = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bf)>>4))) % 64)
	if g7&aw == 0 {
		goto a
	}
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[73]))
	if eU == eT {
		goto aN
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if g8&aw == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
aN:
	dh = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if dh&aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dh | aw
	goto a
T:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	cP = *(*int32)(unsafe.Add(a, uint32(ex+l0)+4))
	if cP == ew {
		goto a
	}
	ap = base.F64_convert_i32_s(cP)
	a9 = 37
	ey = *(*int32)(unsafe.Add(a, _consts[75]))
	if ey != 0 {
		goto aO
	}
	Fn1773(m, ap, a9)
	a = m.M
D:
	goto a
ad:
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn1876(m, ev+l0)
	a = m.M
	goto a
ab:
	ep = m.G0
	e = ep - 16
	m.G0 = e
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int64)(unsafe.Add(a, uint32(a5+l0)))
	if uint64(H) < 18444492273895866368 {
		X = a5
		goto E
	}
	if H&4398046511104 == 0 {
		goto aP
	}
	Fn1739(m, e, H)
	a = m.M
	g5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	df = g5
aQ:
	cI = base.I32_wrap_i64(df)
	if uint32(cI) < 3 {
		X = a5
		goto E
	}
	gP = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn1770(m, gP, cI)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	X = eq
E:
	cJ = *(*int32)(unsafe.Add(a, uint32(X+l0)+8))
	if cJ == 0 {
		a7 = X
		goto aR
	}
	a6 = cJ
aS:
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = *(*int32)(unsafe.Add(a, uint32(er+a6)+24))
	Fn1799(m, a6)
	a = m.M
	if cK != 0 {
		a6 = cK
		goto aS
	}
	es = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = es
aR:
	cL = *(*int32)(unsafe.Add(a, uint32(a7+l0)+16))
	if cL == 0 {
		cN = a7
		goto aT
	}
	a8 = cL
aU:
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = *(*int32)(unsafe.Add(a, uint32(et+a8)+24))
	Fn1799(m, a8)
	a = m.M
	if cM != 0 {
		a8 = cM
		goto aU
	}
	eu = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = eu
aT:
	I = *(*int64)(unsafe.Add(a, uint32(cN+l0)+24))
	if uint64(I) < 18444492273895866368 {
		goto F
	}
	if I&4398046511104 == 0 {
		goto aV
	}
	Fn1739(m, e, I)
	a = m.M
	g6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dg = g6
aW:
	cO = base.I32_wrap_i64(dg)
	if uint32(cO) < 3 {
		goto F
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn1770(m, gQ, cO)
	a = m.M
F:
	m.G0 = e + 16
	goto a
af:
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = cE + l0
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	U = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if U < 1 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, _consts[72]))
	V = eg + int32(uint32(U)>>5)&67108832
	g3 = *(*int64)(unsafe.Add(a, uint32(V)))
	av = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(U)>>4))) % 64)
	if g3&av == 0 {
		goto g
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[73]))
	if ei == eh {
		goto aX
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if g4&av == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
aX:
	de = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if de&av != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = de | av
g:
	if cG == 0 {
		goto a
	}
	ao = base.F64_convert_i32_u(cG)
	ej = *(*int32)(unsafe.Add(a, uint32(cE+U)+8))
	if ej != 0 {
		goto aY
	}
	l = 195
aZ:
	ek = *(*int32)(unsafe.Add(a, _consts[75]))
	if ek != 0 {
		goto a0
	}
	Fn1773(m, ao, l)
	a = m.M
G:
	goto a
ag:
	Fn1797(m, l0)
	a = m.M
	goto a
U:
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = b7 + l0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+5)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if b9 != 0 {
		goto a1
	}
	if j == 0 {
		cb = b7
		goto a2
	}
a1:
	an = base.F64_convert_i32_s(b9)
	dD = *(*int32)(unsafe.Add(a, _consts[75]))
	if dD != 0 {
		goto a3
	}
	Fn1773(m, an, j)
	a = m.M
H:
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = dI
a2:
	L = cb + l0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if N == 0 {
		goto a4
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	h = dJ
a5:
	b = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b == 0 {
		d = h
		goto h
	}
	if b == l0+16 {
		d = h
		goto h
	}
	if 1 <= b {
		goto a6
	}
a7:
	if N != 0 {
		goto a8
	}
	cc = 249
a9:
	if b < 1 {
		goto f
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[76]))
	if dP == dO {
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[88]))
	aR = int32(uint32(b) >> 13)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aR))))
	switch dR + -1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
f:
	if b < 1 {
		d = h
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[72]))
	ce = int32(uint32(b) >> 5)
	g2 = *(*int64)(unsafe.Add(a, uint32(dZ+ce&67108608+ce&224)))
	if int64(uint64(g2)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		d = h
		goto h
	}
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[88]))
	aT = int32(uint32(b) >> 13)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1+aT))))
	switch d2 + -1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
		cf = d0
	}
be:
	k = cf
bf:
	if N == 0 {
		goto bg
	}
	if 71 < uint32(k) {
		goto bh
	}
	if uint32(k) < 8 {
		goto bi
	}
	cg = int32(uint32(k+-8) >> 3)
bj:
	P = cg
I:
	if uint32(h) < uint32(P) {
		goto bk
	}
	ch = P
bl:
	d = ch
h:
	if N == 0 {
		goto bm
	}
	ci = 0
	if uint32(d) <= uint32(ci) {
		goto bn
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[76]))
	Q = ci
bo:
	R = Q & 7
	cj = Q & -8
	aU = cj + 8
	if uint32(d) < uint32(aU) {
		goto bp
	}
	aV = aU
bq:
	ck = aV - cj
	if uint32(ck) <= uint32(R) {
		goto br
	}
	cl = 3
	aW = int32(uint32(Q)>>(uint(cl)%32)) * 72
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = R << (uint(cl) % 32)
	aX = cm + b + R
	co = R
	aY = cm + (b + 8) + cn
	aZ = b + cn
bs:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aX+aW))))
	if uint32(S) < 3 {
		goto i
	}
	if S != 255 {
		goto bt
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	cp = eb + aW + aZ
	cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	cr = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if cr == ea {
		goto bu
	}
	Fn1770(m, base.F64_convert_i32_u(cr), 6)
	a = m.M
bu:
	if cq == 0 {
		goto i
	}
	Fn1770(m, base.F64_convert_i32_u(cq), 6)
	a = m.M
i:
	cs = 1
	ct = 8
	cu = co + cs
	if uint32(cu) < uint32(ck) {
		aX = aX + cs
		co = cu
		aY = aY + ct
		aZ = aZ + ct
		goto bs
	}
br:
	if uint32(aU) < uint32(d) {
		Q = aV
		goto bo
	}
bn:
	goto a
ac:
	dp = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+l0)))
	if b0 == dp {
		aI = bZ
		goto bv
	}
	al = base.F64_convert_i32_u(b0)
	aD = 37
	dq = *(*int32)(unsafe.Add(a, _consts[75]))
	if dq != 0 {
		goto bw
	}
	Fn1773(m, al, aD)
	a = m.M
J:
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = dw
bv:
	b1 = *(*int32)(unsafe.Add(a, uint32(aI+l0)+4))
	if b1 == 0 {
		goto a
	}
	aJ = l0 + 16
	b2 = b1
	aK = aI
bx:
	b3 = aK + aJ
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32(i) < 3 {
		b5 = aK
		goto by
	}
	am = *(*float64)(unsafe.Add(a, uint32(b3+-8)))
	dx = *(*int32)(unsafe.Add(a, _consts[75]))
	if dx != 0 {
		goto bz
	}
	Fn1773(m, am, i)
	a = m.M
K:
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = dC
by:
	b6 = b2 + -1
	if b6 != 0 {
		aJ = aJ + 16
		b2 = b6
		aK = b5
		goto bx
	}
	goto a
bw:
	aE = base.I32_trunc_sat_f64_s(al)
	if aE != 0 {
		goto bA
	}
bB:
	goto J
bA:
	dr = *(*int32)(unsafe.Add(a, _consts[76]))
	if aE < 1 {
		goto bC
	}
	if !(uint32(aE) < uint32(dr)) {
	}
bC:
	ds = 0
	aF = *(*int32)(unsafe.Add(a, _consts[77]))
	aG = *(*int32)(unsafe.Add(a, _consts[78]))
	if aG == 16 {
		t = aF << 4
		dt = 0
		*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79]))) = dt
		du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
		*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80]))) = aD
		gK = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
		*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[81]))) = al
		*(*int32)(unsafe.Add(a, _consts[77])) = (aF + 1) & 15
		Fn1773(m, gK, du)
		a = m.M
		goto J
	}
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = aG + 1
	aH = (aF + aG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[79]))) = dv
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[80]))) = aD
	*(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[81]))) = al
	goto bB
bz:
	J = base.I32_trunc_sat_f64_s(am)
	if J != 0 {
		goto bD
	}
	if i != 4 {
		goto n
	}
bD:
	b4 = *(*int32)(unsafe.Add(a, _consts[76]))
	if i&-129 != 67 {
		goto bE
	}
	if uint32(J) < uint32(b4) {
		goto n
	}
bE:
	if J < 1 {
		goto bF
	}
	if !(uint32(J) < uint32(b4)) {
	}
bF:
	dy = 0
	aL = *(*int32)(unsafe.Add(a, _consts[77]))
	aM = *(*int32)(unsafe.Add(a, _consts[78]))
	if aM != 16 {
		goto bG
	}
	u = aL << 4
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79]))) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80]))) = i
	gL = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[81]))) = am
	*(*int32)(unsafe.Add(a, _consts[77])) = (aL + 1) & 15
	Fn1773(m, gL, dA)
	a = m.M
	goto K
n:
	goto K
bG:
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = aM + 1
	aN = (aL + aM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[79]))) = dB
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[80]))) = i
	*(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[81]))) = am
	goto n
a3:
	K = base.I32_trunc_sat_f64_s(an)
	if K != 0 {
		goto bH
	}
	if j != 4 {
		goto o
	}
bH:
	ca = *(*int32)(unsafe.Add(a, _consts[76]))
	if j&-129 != 67 {
		goto bI
	}
	if uint32(K) < uint32(ca) {
		goto o
	}
bI:
	if K < 1 {
		goto bJ
	}
	if !(uint32(K) < uint32(ca)) {
	}
bJ:
	dE = 0
	aO = *(*int32)(unsafe.Add(a, _consts[77]))
	aP = *(*int32)(unsafe.Add(a, _consts[78]))
	if aP != 16 {
		goto bK
	}
	v = aO << 4
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79]))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80]))) = j
	gM = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[81]))) = an
	*(*int32)(unsafe.Add(a, _consts[77])) = (aO + 1) & 15
	Fn1773(m, gM, dG)
	a = m.M
	goto H
o:
	goto H
bK:
	dH = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = aP + 1
	aQ = (aO + aP) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[79]))) = dH
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[80]))) = j
	*(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[81]))) = an
	goto o
a4:
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	h = dK
	goto a5
a6:
	dL = *(*int32)(unsafe.Add(a, _consts[72]))
	O = dL + int32(uint32(b)>>5)&67108832
	g0 = *(*int64)(unsafe.Add(a, uint32(O)))
	au = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if g0&au == 0 {
		goto p
	}
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[73]))
	if dN == dM {
		goto bL
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if g1&au == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
bL:
	dd = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if dd&au != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = dd | au
p:
	goto a7
a8:
	cc = 245
	goto a9
L:
	dY = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dY+int32(uint32(b)>>4)))) = uint8(cc)
	goto f
bb:
	if b&8191 != 0 {
		goto f
	}
	goto L
ba:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[89]))
	aS = dT + aR*12
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+2)))
	if dU&8 == dS {
		cd = aR
		goto bM
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	cd = dV
bM:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	dX = base.I32_rem_u_s(b-cd<<13, dW)
	if dX == 0 {
		goto L
	}
	goto f
bd:
	d5 = *(*int32)(unsafe.Add(a, _consts[89]))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+aT*12)+8))
	cf = d6 << 13
	goto be
bc:
	d3 = *(*int32)(unsafe.Add(a, _consts[89]))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d3+aT*12))))
	k = d4
	goto bf
bg:
	d8 = base.I32_div_u_s(k, int32(20))
	P = d8
	goto I
bh:
	d7 = base.I32_div_u_s(k, int32(72))
	P = d7 << 3
	goto I
bi:
	cg = 0
	goto bj
bk:
	ch = h
	goto bl
bm:
	cv = 0
	if uint32(d) <= uint32(cv) {
		goto bN
	}
	T = b + 0
	cw = d - cv
bO:
	ec = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	cx = a0 + T
	cy = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	ed = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(cy) < uint32(ed) {
		a1 = a0
		goto M
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cx+18))))
	if uint32(cz) < 3 {
		a1 = a0
		goto M
	}
	Fn1770(m, base.F64_convert_i32_u(cy), cz)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = ee
M:
	w = a1 + T
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if ef&1 == 0 {
		goto bP
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w+12)))
	cB = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cB == 0 {
		goto bQ
	}
	Fn1770(m, base.F64_convert_i32_u(cB), 6)
	a = m.M
bQ:
	if cA == 0 {
		goto q
	}
	Fn1770(m, base.F64_convert_i32_u(cA), 6)
	a = m.M
q:
	cD = cw + -1
	if cD != 0 {
		T = T + 20
		cw = cD
		goto bO
	}
bN:
	goto a
bp:
	aV = d
	goto bq
bt:
	dc = *(*float64)(unsafe.Add(a, uint32(aY+aW)))
	if S&127 != 67 {
		goto bR
	}
	if uint32(base.I32_trunc_sat_f64_u(dc)) < uint32(d9) {
		goto i
	}
bR:
	Fn1770(m, dc, S)
	a = m.M
	goto i
bP:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(w+17))))
	if uint32(cC) < 3 {
		goto q
	}
	gN = *(*float64)(unsafe.Add(a, uint32(w+8)))
	Fn1770(m, gN, cC)
	a = m.M
	goto q
aY:
	l = 67
	goto aZ
a0:
	W = base.I32_trunc_sat_f64_s(ao)
	if W != 0 {
		goto bS
	}
	if l != 4 {
		goto r
	}
bS:
	cH = *(*int32)(unsafe.Add(a, _consts[76]))
	if l&-129 != 67 {
		goto bT
	}
	if uint32(W) < uint32(cH) {
		goto r
	}
bT:
	if W < 1 {
		goto bU
	}
	if !(uint32(W) < uint32(cH)) {
	}
bU:
	el = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[77]))
	a3 = *(*int32)(unsafe.Add(a, _consts[78]))
	if a3 != 16 {
		goto bV
	}
	x = a2 << 4
	em = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79]))) = em
	en = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80]))) = l
	gO = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[81]))) = ao
	*(*int32)(unsafe.Add(a, _consts[77])) = (a2 + 1) & 15
	Fn1773(m, gO, en)
	a = m.M
	goto G
r:
	goto G
bV:
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = a3 + 1
	a4 = (a2 + a3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[79]))) = eo
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[80]))) = l
	*(*float64)(unsafe.Add(a, uint32(a4)+uint32(_consts[81]))) = ao
	goto r
aP:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	df = int64(uint64(H)>>43) & 255
	goto aQ
aV:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	dg = int64(uint64(I)>>43) & 255
	goto aW
aO:
	ba = base.I32_trunc_sat_f64_s(ap)
	if ba != 0 {
		goto bW
	}
bX:
	goto D
bW:
	ez = *(*int32)(unsafe.Add(a, _consts[76]))
	if ba < 1 {
		goto bY
	}
	if !(uint32(ba) < uint32(ez)) {
	}
bY:
	eA = 0
	bb = *(*int32)(unsafe.Add(a, _consts[77]))
	bc = *(*int32)(unsafe.Add(a, _consts[78]))
	if bc == 16 {
		y = bb << 4
		eB = 0
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79]))) = eB
		eC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80]))) = a9
		gR = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
		*(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[81]))) = ap
		*(*int32)(unsafe.Add(a, _consts[77])) = (bb + 1) & 15
		Fn1773(m, gR, eC)
		a = m.M
		goto D
	}
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = bc + 1
	bd = (bb + bc) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[79]))) = eD
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[80]))) = a9
	*(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[81]))) = ap
	goto bX
aL:
	bh = base.I32_trunc_sat_f64_s(aq)
	if bh != 0 {
		goto bZ
	}
b0:
	goto l
bZ:
	eH = *(*int32)(unsafe.Add(a, _consts[76]))
	if bh < 1 {
		goto b1
	}
	if !(uint32(bh) < uint32(eH)) {
	}
b1:
	eI = 0
	bi = *(*int32)(unsafe.Add(a, _consts[77]))
	bj = *(*int32)(unsafe.Add(a, _consts[78]))
	if bj == 16 {
		z = bi << 4
		eJ = 0
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79]))) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80]))) = bg
		gS = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
		*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[81]))) = aq
		*(*int32)(unsafe.Add(a, _consts[77])) = (bi + 1) & 15
		Fn1773(m, gS, eK)
		a = m.M
		goto l
	}
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = bj + 1
	bk = (bi + bj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[79]))) = eL
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[80]))) = bg
	*(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[81]))) = aq
	goto b0
aM:
	bm = base.I32_trunc_sat_f64_s(ar)
	if bm != 0 {
		goto b2
	}
b3:
	goto m
b2:
	eN = *(*int32)(unsafe.Add(a, _consts[76]))
	if bm < 1 {
		goto b4
	}
	if !(uint32(bm) < uint32(eN)) {
	}
b4:
	eO = 0
	bn = *(*int32)(unsafe.Add(a, _consts[77]))
	bo = *(*int32)(unsafe.Add(a, _consts[78]))
	if bo == 16 {
		A = bn << 4
		eP = 0
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79]))) = eP
		eQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80]))) = bl
		gT = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
		*(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[81]))) = ar
		*(*int32)(unsafe.Add(a, _consts[77])) = (bn + 1) & 15
		Fn1773(m, gT, eQ)
		a = m.M
		goto m
	}
	eR = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = bo + 1
	bp = (bn + bo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[79]))) = eR
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[80]))) = bl
	*(*float64)(unsafe.Add(a, uint32(bp)+uint32(_consts[81]))) = ar
	goto b3
ay:
	bs = Z << 1
	goto az
N:
	fe = *(*int32)(unsafe.Add(a, _consts[6]))
	ff = 246
	*(*uint8)(unsafe.Add(a, uint32(fe+cU))) = uint8(ff)
	goto d
aC:
	if g&8191 != 0 {
		goto d
	}
	goto N
aB:
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[89]))
	bw = e9 + bv*12
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+2)))
	if fa&8 == e8 {
		cV = bv
		goto b5
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	cV = fb
b5:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	fd = base.I32_rem_u_s(g-cV<<13, fc)
	if fd == 0 {
		goto N
	}
	goto d
O:
	fr = *(*int32)(unsafe.Add(a, _consts[6]))
	fs = 246
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(n)>>4)))) = uint8(fs)
	goto b
aE:
	if n&8191 != 0 {
		goto b
	}
	goto O
aD:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[89]))
	by = fm + bx*12
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(by)+2)))
	if fn&8 == fl {
		cW = bx
		goto b6
	}
	fo = *(*int32)(unsafe.Add(a, uint32(by)+8))
	cW = fo
b6:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	fq = base.I32_rem_u_s(n-cW<<13, fp)
	if fq == 0 {
		goto O
	}
	goto b
P:
	fG = *(*int32)(unsafe.Add(a, _consts[6]))
	fH = 246
	*(*uint8)(unsafe.Add(a, uint32(fG+cX))) = uint8(fH)
	goto e
aH:
	if f&8191 != 0 {
		goto e
	}
	goto P
aG:
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[89]))
	bA = fB + bz*12
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+2)))
	if fC&8 == fA {
		cY = bz
		goto b7
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	cY = fD
b7:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	fF = base.I32_rem_u_s(f-cY<<13, fE)
	if fF == 0 {
		goto P
	}
	goto e
Q:
	fT = *(*int32)(unsafe.Add(a, _consts[6]))
	fU = 246
	*(*uint8)(unsafe.Add(a, uint32(fT+int32(uint32(o)>>4)))) = uint8(fU)
	goto c
aJ:
	if o&8191 != 0 {
		goto c
	}
	goto Q
aI:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[89]))
	bC = fO + bB*12
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+2)))
	if fP&8 == fN {
		cZ = bB
		goto b8
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	cZ = fQ
b8:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	fS = base.I32_rem_u_s(o-cZ<<13, fR)
	if fS == 0 {
		goto Q
	}
	goto c
av:
	bD = ad << 1
	goto aw
as:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		hf = *(*int64)(unsafe.Add(a, uint32(c)+8))
		gU = *(*float64)(unsafe.Add(a, uint32(c)))
		bX = hf
		p = gU
		goto B
	}
	bX = int64(uint64(r)>>43) & 255
	p = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto B
at:
	ae = base.I32_trunc_sat_f64_s(p)
	if ae != 0 {
		goto b9
	}
	if B != 4 {
		goto s
	}
b9:
	c2 = *(*int32)(unsafe.Add(a, _consts[76]))
	if B&-129 != 67 {
		goto ca
	}
	if uint32(ae) < uint32(c2) {
		goto s
	}
ca:
	if ae < 1 {
		goto cb
	}
	if !(uint32(ae) < uint32(c2)) {
	}
cb:
	f4 = 0
	bG = *(*int32)(unsafe.Add(a, _consts[77]))
	bH = *(*int32)(unsafe.Add(a, _consts[78]))
	if bH != 16 {
		goto cc
	}
	C = bG << 4
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79]))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80]))) = B
	gV = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[81]))) = p
	*(*int32)(unsafe.Add(a, _consts[77])) = (bG + 1) & 15
	Fn1773(m, gV, f6)
	a = m.M
	goto C
s:
	goto C
cc:
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = bH + 1
	bI = (bG + bH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[79]))) = f7
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[80]))) = B
	*(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[81]))) = p
	goto s
aq:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		hg = *(*int64)(unsafe.Add(a, uint32(c)+8))
		gW = *(*float64)(unsafe.Add(a, uint32(c)))
		bY = hg
		q = gW
		goto z
	}
	bY = int64(uint64(s)>>43) & 255
	q = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto z
ar:
	af = base.I32_trunc_sat_f64_s(q)
	if af != 0 {
		goto cd
	}
	if D != 4 {
		goto t
	}
cd:
	c3 = *(*int32)(unsafe.Add(a, _consts[76]))
	if D&-129 != 67 {
		goto ce
	}
	if uint32(af) < uint32(c3) {
		goto t
	}
ce:
	if af < 1 {
		goto cf
	}
	if !(uint32(af) < uint32(c3)) {
	}
cf:
	ga = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[77]))
	bK = *(*int32)(unsafe.Add(a, _consts[78]))
	if bK != 16 {
		goto cg
	}
	E = bJ << 4
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79]))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80]))) = D
	gX = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[81]))) = q
	*(*int32)(unsafe.Add(a, _consts[77])) = (bJ + 1) & 15
	Fn1773(m, gX, gc)
	a = m.M
	goto A
t:
	goto A
cg:
	gd = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = bK + 1
	bL = (bJ + bK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79]))) = gd
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[80]))) = D
	*(*float64)(unsafe.Add(a, uint32(bL)+uint32(_consts[81]))) = q
	goto t
al:
	ag = base.I32_trunc_sat_f64_s(as)
	if ag != 0 {
		goto ch
	}
R:
	goto x
ch:
	c4 = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(ag) < uint32(c4) {
		goto R
	}
	if ag < 1 {
		goto ci
	}
	if !(uint32(ag) < uint32(c4)) {
	}
ci:
	gi = 0
	bN = *(*int32)(unsafe.Add(a, _consts[77]))
	bO = *(*int32)(unsafe.Add(a, _consts[78]))
	if bO == 16 {
		F = bN << 4
		gj = 0
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[79]))) = gj
		gk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[80])))
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[80]))) = bM
		gY = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[81])))
		*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[81]))) = as
		*(*int32)(unsafe.Add(a, _consts[77])) = (bN + 1) & 15
		Fn1773(m, gY, gk)
		a = m.M
		goto x
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = bO + 1
	bP = (bN + bO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[79]))) = gl
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[80]))) = bM
	*(*float64)(unsafe.Add(a, uint32(bP)+uint32(_consts[81]))) = as
	goto R
an:
	gn = *(*int32)(unsafe.Add(a, _consts[72]))
	ai = gn + int32(uint32(ah)>>5)&67108832
	hh = *(*int64)(unsafe.Add(a, uint32(ai)))
	aA = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(ah)>>4))) % 64)
	if hh&aA == 0 {
		goto u
	}
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[73]))
	if gq == gp {
		goto cj
	}
	hi = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if hi&aA == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
cj:
	dl = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if dl&aA != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = dl | aA
u:
	goto ao
ap:
	bR = base.I32_trunc_sat_f64_s(at)
	if bR != 0 {
		goto ck
	}
cl:
	goto y
ck:
	gt = *(*int32)(unsafe.Add(a, _consts[76]))
	if bR < 1 {
		goto cm
	}
	if !(uint32(bR) < uint32(gt)) {
	}
cm:
	gu = 0
	bS = *(*int32)(unsafe.Add(a, _consts[77]))
	bT = *(*int32)(unsafe.Add(a, _consts[78]))
	if bT == 16 {
		G = bS << 4
		gv = 0
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[79]))) = gv
		gw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80]))) = bQ
		gZ = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
		*(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[81]))) = at
		*(*int32)(unsafe.Add(a, _consts[77])) = (bS + 1) & 15
		Fn1773(m, gZ, gw)
		a = m.M
		goto y
	}
	gx = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = bT + 1
	bU = (bS + bT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[79]))) = gx
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[80]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[81]))) = at
	goto cl
aj:
	gB = *(*int32)(unsafe.Add(a, _consts[72]))
	aj = gB + int32(uint32(bV)>>5)&67108832
	hj = *(*int64)(unsafe.Add(a, uint32(aj)))
	aB = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bV)>>4))) % 64)
	if hj&aB == 0 {
		goto v
	}
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[73]))
	if gD == gC {
		goto cn
	}
	hk = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	if hk&aB == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
cn:
	dm = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if dm&aB != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = dm | aB
v:
	goto ak
}
func Fn1799(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, c, k, l, n, o, p, q, r, e, s, t, u, f int32
	var v, w, i, x, y, z, A int32
	var B, b, C, D, j int64
	if l0 < 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[72]))
	h = int32(uint32(l0) >> 5)
	B = *(*int64)(unsafe.Add(a, uint32(g+h&67108608+h&224)))
	d = int32(uint32(l0) >> 4)
	b = int64(1) << (uint(base.I64_extend_i32_u(d)) % 64)
	if B&b == 0 {
		goto b
	}
	c = g + int32(uint32(l0)>>8)&8388604<<3
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	if C&b == 0 {
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	if l == k {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if D&b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
e:
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j&b != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j | b
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	if q == p {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[88]))
	e = int32(uint32(l0) >> 13)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+e))))
	switch s + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
a:
	Fn1800(m, l0)
	a = m.M
b:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	if o == 248 {
		goto b
	}
	goto f
d:
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = 248
	*(*uint8)(unsafe.Add(a, uint32(z+d))) = uint8(A)
	goto a
h:
	if l0&8191 != 0 {
		goto a
	}
	goto d
g:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	f = u + e*12
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if v&8 == t {
		i = e
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = w
i:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	y = base.I32_rem_u_s(l0-i<<13, x)
	if y == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn1800(m *base.Module, l0 int32) {
	a := m.M
	var X, b, Y, O, Z, y, aa, ab, c, ac, q, P, ad, z, A, h int32
	var ae, af, ag, B, C, d, ah, r, Q, ai, D, E, i, aj, ak, al int32
	var F, am, j, e, an, s, R, ao, G, H, k, ap, aq, ar, I, as int32
	var J, f, at, t, S, au, K, L, l, av, aw, ax, N int32
	var g, ay, T, n, az, U, o, aA, V, p, aB, W int64
	var u, aC, v, aD, w, aE, x, aF float64
	_, _, _, _ = ad, ai, ao, au
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	O = Y + l0
	g = *(*int64)(unsafe.Add(a, uint32(O)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(O)+32)))
	if Z != 11 {
		goto l
	}
	y = base.I32_wrap_i64(g)
	if y == 0 {
		goto a
	}
	aa = Fn1792(m, y)
	a = m.M
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn1876(m, ab+y)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int64)(unsafe.Add(a, uint32(C+l0)+8))
	if uint64(n) < 18444492273895866368 {
		j = C
		goto g
	}
	if n&4398046511104 == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	U = az
n:
	d = base.I32_wrap_i64(U)
	if uint32(d) < 3 {
		j = C
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, _consts[75]))
	if ah != 0 {
		goto o
	}
	Fn1773(m, v, d)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	j = am
g:
	o = *(*int64)(unsafe.Add(a, uint32(j+l0)+16))
	if uint64(o) < 18444492273895866368 {
		J = j
		goto i
	}
	if o&4398046511104 == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = aA
q:
	e = base.I32_wrap_i64(V)
	if uint32(e) < 3 {
		J = j
		goto i
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, _consts[75]))
	if an != 0 {
		goto r
	}
	Fn1773(m, w, e)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	J = as
i:
	p = *(*int64)(unsafe.Add(a, uint32(J+l0)+40))
	if uint64(p) < 18444492273895866368 {
		goto b
	}
	if p&4398046511104 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	W = aB
t:
	f = base.I32_wrap_i64(W)
	if uint32(f) < 3 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, _consts[75]))
	if at != 0 {
		goto u
	}
	Fn1773(m, x, f)
	a = m.M
b:
	m.G0 = b + 16
	return
l:
	if uint64(g) < 18444492273895866368 {
		goto a
	}
	if g&4398046511104 == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	T = ay
w:
	c = base.I32_wrap_i64(T)
	if uint32(c) < 3 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, _consts[75]))
	if ac != 0 {
		goto x
	}
	Fn1773(m, u, c)
	a = m.M
k:
	goto a
v:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	T = int64(uint64(g)>>43) & 255
	goto w
x:
	q = base.I32_trunc_sat_f64_s(u)
	if q != 0 {
		goto y
	}
	if c != 4 {
		goto c
	}
y:
	P = *(*int32)(unsafe.Add(a, _consts[76]))
	if c&-129 != 67 {
		goto z
	}
	if uint32(q) < uint32(P) {
		goto c
	}
z:
	if q < 1 {
		goto A
	}
	if !(uint32(q) < uint32(P)) {
	}
A:
	ad = 0
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	A = *(*int32)(unsafe.Add(a, _consts[78]))
	if A != 16 {
		goto B
	}
	h = z << 4
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = c
	aC = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = u
	*(*int32)(unsafe.Add(a, _consts[77])) = (z + 1) & 15
	Fn1773(m, aC, af)
	a = m.M
	goto k
c:
	goto k
B:
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79]))) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80]))) = c
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[81]))) = u
	goto c
m:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	U = int64(uint64(n)>>43) & 255
	goto n
o:
	r = base.I32_trunc_sat_f64_s(v)
	if r != 0 {
		goto C
	}
	if d != 4 {
		goto d
	}
C:
	Q = *(*int32)(unsafe.Add(a, _consts[76]))
	if d&-129 != 67 {
		goto D
	}
	if uint32(r) < uint32(Q) {
		goto d
	}
D:
	if r < 1 {
		goto E
	}
	if !(uint32(r) < uint32(Q)) {
	}
E:
	ai = 0
	D = *(*int32)(unsafe.Add(a, _consts[77]))
	E = *(*int32)(unsafe.Add(a, _consts[78]))
	if E != 16 {
		goto F
	}
	i = D << 4
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = d
	aD = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = v
	*(*int32)(unsafe.Add(a, _consts[77])) = (D + 1) & 15
	Fn1773(m, aD, ak)
	a = m.M
	goto h
d:
	goto h
F:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = E + 1
	F = (D + E) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[79]))) = al
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[80]))) = d
	*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[81]))) = v
	goto d
p:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	V = int64(uint64(o)>>43) & 255
	goto q
r:
	s = base.I32_trunc_sat_f64_s(w)
	if s != 0 {
		goto G
	}
	if e != 4 {
		goto e
	}
G:
	R = *(*int32)(unsafe.Add(a, _consts[76]))
	if e&-129 != 67 {
		goto H
	}
	if uint32(s) < uint32(R) {
		goto e
	}
H:
	if s < 1 {
		goto I
	}
	if !(uint32(s) < uint32(R)) {
	}
I:
	ao = 0
	G = *(*int32)(unsafe.Add(a, _consts[77]))
	H = *(*int32)(unsafe.Add(a, _consts[78]))
	if H != 16 {
		goto J
	}
	k = G << 4
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80]))) = e
	aE = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = w
	*(*int32)(unsafe.Add(a, _consts[77])) = (G + 1) & 15
	Fn1773(m, aE, aq)
	a = m.M
	goto j
e:
	goto j
J:
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = H + 1
	I = (G + H) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79]))) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80]))) = e
	*(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[81]))) = w
	goto e
s:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	W = int64(uint64(p)>>43) & 255
	goto t
u:
	t = base.I32_trunc_sat_f64_s(x)
	if t != 0 {
		goto K
	}
	if f != 4 {
		goto f
	}
K:
	S = *(*int32)(unsafe.Add(a, _consts[76]))
	if f&-129 != 67 {
		goto L
	}
	if uint32(t) < uint32(S) {
		goto f
	}
L:
	if t < 1 {
		goto M
	}
	if !(uint32(t) < uint32(S)) {
	}
M:
	au = 0
	K = *(*int32)(unsafe.Add(a, _consts[77]))
	L = *(*int32)(unsafe.Add(a, _consts[78]))
	if L != 16 {
		goto N
	}
	l = K << 4
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80]))) = f
	aF = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, _consts[77])) = (K + 1) & 15
	Fn1773(m, aF, aw)
	a = m.M
	goto b
f:
	goto b
N:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = L + 1
	N = (K + L) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79]))) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80]))) = f
	*(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[81]))) = x
	goto f
}
func Fn1802(m *base.Module, l0 int32) {
	a := m.M
	var aa, b, u, e, ab, n, I, ac, v, w, g, ad, ae, af, x, ag int32
	var o, J, c, ah, K, L, N, y, p, ai, aj, ak, al, am, an, ao int32
	var z, ap, aq, ar, A, as, at, O, au, av, aw, ax, ay, B, P, d int32
	var az, Q, R, S, C, q, aA, aB, aC, aD, aE, aF, aG, D, aH, aI int32
	var aJ, E, aK, aL, T, aM, aN, aO, aP, aQ, U, f, aR, r, V, aS int32
	var F, G, h, aT, aU, aV, H int32
	var i, aW, W, aX, j, aY, aZ, X, a0, k, a1, a2, Y, l, a3, Z int64
	var s, a4, t, a5 float64
	_, _ = ac, aS
	aa = m.G0
	b = aa - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int64)(unsafe.Add(a, uint32(u+l0)))
	if uint64(i) < 18444492273895866368 {
		o = u
		goto j
	}
	if i&4398046511104 == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	W = aW
o:
	e = base.I32_wrap_i64(W)
	if uint32(e) < 3 {
		o = u
		goto j
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, _consts[75]))
	if ab != 0 {
		goto p
	}
	Fn1773(m, s, e)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	o = ag
j:
	J = *(*int32)(unsafe.Add(a, uint32(o+l0)+8))
	if J == 0 {
		B = o
		goto q
	}
	c = J
r:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(ah+c)+24))
	if c < 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[72]))
	N = int32(uint32(c) >> 5)
	aX = *(*int64)(unsafe.Add(a, uint32(L+N&67108608+N&224)))
	y = int32(uint32(c) >> 4)
	j = int64(1) << (uint(base.I64_extend_i32_u(y)) % 64)
	if aX&j == 0 {
		goto d
	}
	p = L + int32(uint32(c)>>8)&8388604<<3
	aY = *(*int64)(unsafe.Add(a, uint32(p)))
	if aY&j == 0 {
		goto e
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[73]))
	if aj == ai {
		goto s
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if aZ&j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
s:
	X = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if X&j != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = X | j
t:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[76]))
	if an == am {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[88]))
	z = int32(uint32(c) >> 13)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+z))))
	switch ap + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
a:
	Fn1800(m, c)
	a = m.M
d:
	if K != 0 {
		c = K
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ay
q:
	P = *(*int32)(unsafe.Add(a, uint32(B+l0)+16))
	if P == 0 {
		U = B
		goto w
	}
	d = P
x:
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(az+d)+24))
	if d < 1 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[72]))
	S = int32(uint32(d) >> 5)
	a0 = *(*int64)(unsafe.Add(a, uint32(R+S&67108608+S&224)))
	C = int32(uint32(d) >> 4)
	k = int64(1) << (uint(base.I64_extend_i32_u(C)) % 64)
	if a0&k == 0 {
		goto f
	}
	q = R + int32(uint32(d)>>8)&8388604<<3
	a1 = *(*int64)(unsafe.Add(a, uint32(q)))
	if a1&k == 0 {
		goto g
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[73]))
	if aB == aA {
		goto y
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if a2&k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
y:
	Y = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if Y&k != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Y | k
z:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[76]))
	if aF == aE {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[88]))
	D = int32(uint32(d) >> 13)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+D))))
	switch aH + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
b:
	Fn1800(m, d)
	a = m.M
f:
	if Q != 0 {
		d = Q
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	U = aQ
w:
	l = *(*int64)(unsafe.Add(a, uint32(U+l0)+24))
	if uint64(l) < 18444492273895866368 {
		goto c
	}
	if l&4398046511104 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Z = a3
D:
	f = base.I32_wrap_i64(Z)
	if uint32(f) < 3 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, _consts[75]))
	if aR != 0 {
		goto E
	}
	Fn1773(m, t, f)
	a = m.M
c:
	m.G0 = b + 16
	return
n:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	W = int64(uint64(i)>>43) & 255
	goto o
p:
	n = base.I32_trunc_sat_f64_s(s)
	if n != 0 {
		goto F
	}
	if e != 4 {
		goto h
	}
F:
	I = *(*int32)(unsafe.Add(a, _consts[76]))
	if e&-129 != 67 {
		goto G
	}
	if uint32(n) < uint32(I) {
		goto h
	}
G:
	if n < 1 {
		goto H
	}
	if !(uint32(n) < uint32(I)) {
	}
H:
	ac = 0
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	w = *(*int32)(unsafe.Add(a, _consts[78]))
	if w != 16 {
		goto I
	}
	g = v << 4
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = e
	a4 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = s
	*(*int32)(unsafe.Add(a, _consts[77])) = (v + 1) & 15
	Fn1773(m, a4, ae)
	a = m.M
	goto k
h:
	goto k
I:
	af = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = w + 1
	x = (v + w) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79]))) = af
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80]))) = e
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[81]))) = s
	goto h
e:
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+y))))
	if al == 248 {
		goto d
	}
	goto t
l:
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = 248
	*(*uint8)(unsafe.Add(a, uint32(aw+y))) = uint8(ax)
	goto a
v:
	if c&8191 != 0 {
		goto a
	}
	goto l
u:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[89]))
	A = ar + z*12
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if as&8 == aq {
		O = z
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+8))
	O = at
J:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	av = base.I32_rem_u_s(c-O<<13, au)
	if av == 0 {
		goto l
	}
	goto a
g:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+C))))
	if aD == 248 {
		goto f
	}
	goto z
m:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = 248
	*(*uint8)(unsafe.Add(a, uint32(aO+C))) = uint8(aP)
	goto b
B:
	if d&8191 != 0 {
		goto b
	}
	goto m
A:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[89]))
	E = aJ + D*12
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if aK&8 == aI {
		T = D
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	T = aL
K:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aN = base.I32_rem_u_s(d-T<<13, aM)
	if aN == 0 {
		goto m
	}
	goto b
C:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	Z = int64(uint64(l)>>43) & 255
	goto D
E:
	r = base.I32_trunc_sat_f64_s(t)
	if r != 0 {
		goto L
	}
	if f != 4 {
		goto i
	}
L:
	V = *(*int32)(unsafe.Add(a, _consts[76]))
	if f&-129 != 67 {
		goto M
	}
	if uint32(r) < uint32(V) {
		goto i
	}
M:
	if r < 1 {
		goto N
	}
	if !(uint32(r) < uint32(V)) {
	}
N:
	aS = 0
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	G = *(*int32)(unsafe.Add(a, _consts[78]))
	if G != 16 {
		goto O
	}
	h = F << 4
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = f
	a5 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = t
	*(*int32)(unsafe.Add(a, _consts[77])) = (F + 1) & 15
	Fn1773(m, a5, aU)
	a = m.M
	goto c
i:
	goto c
O:
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[79]))) = aV
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[80]))) = f
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[81]))) = t
	goto i
}
func Fn1814(m *base.Module, l0 int32) {
	a := m.M
	var aP, Z, aa, aQ, w, aR, aS, x, aT, aU, aV, aW, aX, y, ab, ac int32
	var j, ad, aY, z, ae, af, aZ, ag, a0, A, e, a1, ah, ai, aj, ak int32
	var al, a2, B, a3, a4, a5, a6, a7, f, a8, b, am, a9, k, l, an int32
	var C, D, ao, ap, E, aq, ar, F, as, G, H, n, ba, bb, at, au int32
	var av, aw, ax, ay, bc, I, bd, be, bf, bg, bh, az, aA, bi, bj, bk int32
	var J, aB, aC, c, o, K, bl, L, bm, bn, N, O, g, bo, bp, bq int32
	var P, br, p, aD, bs, Q, R, h, bt, bu, bv, S, aE, bw, bx, aF int32
	var T, by, U, bz, bA, V, W, i, bB, bC, bD, X, d, bE, aG, bF int32
	var bG, bH, aH, bI, bJ, aI, aJ, Y, bK, q, bL, bM, aK, bN, aL, aM int32
	var bO int32
	var bP, r, bQ, bR, s, bS, aN int64
	var bT, aO, t, bU, u, bV, v, bW float64
	_, _, _, _, _, _ = aY, bi, bn, bs, bA, bF
	if l0 < 1 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[72]))
	Z = int32(uint32(l0) >> 5)
	bP = *(*int64)(unsafe.Add(a, uint32(aP+Z&67108608+Z&224)))
	aa = int32(uint32(l0) >> 4)
	if int64(uint64(bP)>>(uint(base.I64_extend_i32_u(aa))%64))&1 == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aa))))
	switch w + -245 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto a
	case 8:
		goto u
	}
	if 194 < uint32((w+-1)&255) {
		goto a
	}
	Fn1772(m, l0, w)
	a = m.M
a:
	return
p:
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn1876(m, bO+l0)
	a = m.M
	return
q:
	Fn1800(m, l0)
	a = m.M
	return
u:
	if l0 < 1 {
		goto h
	}
	d = l0
v:
	bE = *(*int32)(unsafe.Add(a, _consts[72]))
	aG = int32(uint32(d) >> 5)
	bQ = *(*int64)(unsafe.Add(a, uint32(bE+aG&67108608+aG&224)))
	if int64(uint64(bQ)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto h
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+d)+4))
	aH = 195
	Fn1770(m, base.F64_convert_i32_u(bH), aH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+d)+8))
	Fn1770(m, base.F64_convert_i32_u(bJ), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = aI + d
	Y = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if Y < 1 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, _consts[72]))
	q = bK + int32(uint32(Y)>>5)&67108832
	bR = *(*int64)(unsafe.Add(a, uint32(q)))
	s = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(Y)>>4))) % 64)
	if bR&s == 0 {
		goto c
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[73]))
	if bM == bL {
		goto w
	}
	bS = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if bS&s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
w:
	aN = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if aN&s != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN | s
c:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if aK == 0 {
		aL = aI
		goto x
	}
	Fn1770(m, base.F64_convert_i32_s(aK), 72)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = bN
x:
	aM = *(*int32)(unsafe.Add(a, uint32(aL+d)))
	if 0 < aM {
		d = aM
		goto v
	}
h:
	return
t:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*int32)(unsafe.Add(a, uint32(bx+l0)+4))
	if aF == bw {
		goto a
	}
	v = base.F64_convert_i32_s(aF)
	T = 37
	by = *(*int32)(unsafe.Add(a, _consts[75]))
	if by != 0 {
		goto y
	}
	Fn1773(m, v, T)
	a = m.M
i:
	return
s:
	bc = *(*int32)(unsafe.Add(a, _consts[88]))
	I = int32(uint32(l0) >> 13)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+I))))
	switch bd + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		goto a
	}
o:
	al = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[88]))
	B = int32(uint32(l0) >> 13)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+B))))
	switch a3 + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		b = al
	}
e:
	am = 0
	if uint32(b) <= uint32(am) {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[76]))
	k = am
E:
	l = k & 7
	an = k & -8
	C = an + 8
	if uint32(b) < uint32(C) {
		goto F
	}
	D = C
G:
	ao = D - an
	if uint32(ao) <= uint32(l) {
		goto H
	}
	ap = 3
	E = int32(uint32(k)>>(uint(ap)%32)) * 72
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = l << (uint(ap) % 32)
	F = aq + l0 + l
	as = l
	G = aq + (l0 + 8) + ar
	H = l0 + ar
I:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	if uint32(n) < 3 {
		goto d
	}
	if n != 255 {
		goto J
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	at = bb + E + H
	au = *(*int32)(unsafe.Add(a, uint32(at+12)))
	av = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if av == ba {
		goto K
	}
	Fn1770(m, base.F64_convert_i32_u(av), 6)
	a = m.M
K:
	if au == 0 {
		goto d
	}
	Fn1770(m, base.F64_convert_i32_u(au), 6)
	a = m.M
d:
	aw = 1
	ax = 8
	ay = as + aw
	if uint32(ay) < uint32(ao) {
		F = F + aw
		as = ay
		G = G + ax
		H = H + ax
		goto I
	}
H:
	if uint32(C) < uint32(b) {
		k = D
		goto E
	}
D:
	return
r:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[88]))
	x = int32(uint32(l0) >> 13)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+x))))
	switch aT + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		y = aR
	}
j:
	ab = 0
	ac = base.I32_div_u_s(y, int32(20))
	if uint32(ac) <= uint32(ab) {
		goto N
	}
	j = l0 + 0
	ad = ac - ab
O:
	aY = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = z + j
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aZ = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(af) < uint32(aZ) {
		A = z
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae+18))))
	if uint32(ag) < 3 {
		A = z
		goto k
	}
	Fn1770(m, base.F64_convert_i32_u(af), ag)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	A = a0
k:
	e = A + j
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if a1&1 == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ai == 0 {
		goto Q
	}
	Fn1770(m, base.F64_convert_i32_u(ai), 6)
	a = m.M
Q:
	if ah == 0 {
		goto f
	}
	Fn1770(m, base.F64_convert_i32_u(ah), 6)
	a = m.M
f:
	ak = ad + -1
	if ak != 0 {
		j = j + 20
		ad = ak
		goto O
	}
N:
	return
M:
	aW = *(*int32)(unsafe.Add(a, _consts[89]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+x*12)+8))
	y = aX << 13
	goto j
L:
	aU = *(*int32)(unsafe.Add(a, _consts[89]))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+x*12))))
	y = aV
	goto j
P:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if uint32(aj) < 3 {
		goto f
	}
	bT = *(*float64)(unsafe.Add(a, uint32(e+8)))
	Fn1770(m, bT, aj)
	a = m.M
	goto f
l:
	if 71 < uint32(f) {
		goto R
	}
	if uint32(f) <= 7 {
		b = al
		goto e
	}
	b = int32(uint32(f+-8) >> 3)
	goto e
C:
	a6 = *(*int32)(unsafe.Add(a, _consts[89]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+B*12)+8))
	f = a7 << 13
	goto l
B:
	a4 = *(*int32)(unsafe.Add(a, _consts[89]))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+B*12))))
	f = a5
	goto l
R:
	a8 = base.I32_div_u_s(f, int32(72))
	b = a8 << 3
	goto e
F:
	D = b
	goto G
J:
	aO = *(*float64)(unsafe.Add(a, uint32(G+E)))
	if n&127 != 67 {
		goto S
	}
	if uint32(base.I32_trunc_sat_f64_u(aO)) < uint32(a9) {
		goto d
	}
S:
	Fn1770(m, aO, n)
	a = m.M
	goto d
m:
	aA = int32(uint32(az) >> 3)
	if aA == 0 {
		goto a
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*int32)(unsafe.Add(a, _consts[76]))
	J = bj + l0
	aB = aA
T:
	r = *(*int64)(unsafe.Add(a, uint32(J)))
	if uint64(r) < 18444492273895866368 {
		goto b
	}
	aC = base.I32_wrap_i64(int64(uint64(r) >> 43))
	c = aC & 255
	if uint32(c) < 3 {
		goto b
	}
	o = base.I32_wrap_i64(r)
	if c != 4 {
		goto U
	}
	if r&4398046511104 == 0 {
		goto b
	}
	t = base.F64_add(base.F64_convert_i32_u(o), float64(2.251799813685248e+15))
	K = 4
	bl = *(*int32)(unsafe.Add(a, _consts[75]))
	if bl != 0 {
		goto V
	}
	Fn1773(m, t, K)
	a = m.M
b:
	aE = aB + -1
	if aE != 0 {
		J = J + 8
		aB = aE
		goto T
	}
	goto a
A:
	bg = *(*int32)(unsafe.Add(a, _consts[89]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+I*12)+8))
	az = bh << 13
	goto m
z:
	be = *(*int32)(unsafe.Add(a, _consts[89]))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be+I*12))))
	az = bf
	goto m
U:
	if o == 0 {
		goto b
	}
	if uint32(bk) <= uint32(o) {
		goto W
	}
	if aC&127 == 67 {
		goto b
	}
W:
	u = base.F64_convert_i32_u(o)
	br = *(*int32)(unsafe.Add(a, _consts[75]))
	if br != 0 {
		goto X
	}
	Fn1773(m, u, c)
	a = m.M
n:
	goto b
V:
	L = base.I32_trunc_sat_f64_s(t)
	if L == 0 {
	}
	bm = *(*int32)(unsafe.Add(a, _consts[76]))
	if L < 1 {
		goto Y
	}
	if !(uint32(L) < uint32(bm)) {
	}
Y:
	bn = 0
	N = *(*int32)(unsafe.Add(a, _consts[77]))
	O = *(*int32)(unsafe.Add(a, _consts[78]))
	if O == 16 {
		g = N << 4
		bo = 0
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = bo
		bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = K
		bU = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
		*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = t
		*(*int32)(unsafe.Add(a, _consts[77])) = (N + 1) & 15
		Fn1773(m, bU, bp)
		a = m.M
		goto b
	}
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = O + 1
	P = (N + O) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[79]))) = bq
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[80]))) = K
	*(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[81]))) = t
	goto b
X:
	p = base.I32_trunc_sat_f64_s(u)
	if p != 0 {
		goto Z
	}
	if c != 4 {
		goto g
	}
Z:
	aD = *(*int32)(unsafe.Add(a, _consts[76]))
	if c&-129 != 67 {
		goto aa
	}
	if uint32(p) < uint32(aD) {
		goto g
	}
aa:
	if p < 1 {
		goto ab
	}
	if !(uint32(p) < uint32(aD)) {
	}
ab:
	bs = 0
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	R = *(*int32)(unsafe.Add(a, _consts[78]))
	if R != 16 {
		goto ac
	}
	h = Q << 4
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = c
	bV = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = u
	*(*int32)(unsafe.Add(a, _consts[77])) = (Q + 1) & 15
	Fn1773(m, bV, bu)
	a = m.M
	goto n
g:
	goto n
ac:
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = R + 1
	S = (Q + R) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[79]))) = bv
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[80]))) = c
	*(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[81]))) = u
	goto g
y:
	U = base.I32_trunc_sat_f64_s(v)
	if U != 0 {
		goto ad
	}
ae:
	goto i
ad:
	bz = *(*int32)(unsafe.Add(a, _consts[76]))
	if U < 1 {
		goto af
	}
	if !(uint32(U) < uint32(bz)) {
	}
af:
	bA = 0
	V = *(*int32)(unsafe.Add(a, _consts[77]))
	W = *(*int32)(unsafe.Add(a, _consts[78]))
	if W == 16 {
		i = V << 4
		bB = 0
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = bB
		bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = T
		bW = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
		*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = v
		*(*int32)(unsafe.Add(a, _consts[77])) = (V + 1) & 15
		Fn1773(m, bW, bC)
		a = m.M
		goto i
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = W + 1
	X = (V + W) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[79]))) = bD
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[80]))) = T
	*(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[81]))) = v
	goto ae
}
func Fn1822(m *base.Module, l0 float64) {
	a := m.M
	var l, b, n, o, d, p, q, r, f, s, t, u, j, v, w, x int32
	var g, y, c, z, A, e, B, C, D, h, E, F, G, k, H, I int32
	var J, i int32
	if base.F64_gt(l0, float64(0)) == 0 {
		goto a
	}
	if base.F64_lt(l0, float64(4.294967296e+09)) == 0 {
		goto a
	}
	if base.F64_ne(l0, base.F64_trunc(l0)) != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[76]))
	b = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l0))
	if uint32(b) < uint32(l) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(n) <= uint32(b) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[88]))
	d = int32(uint32(b) >> 13)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	switch p + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
a:
	if base.F64_ge(l0, float64(2.251799813685248e+15)) == 0 {
		goto b
	}
	if base.F64_lt(l0, float64(2.251804108652544e+15)) == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	c = base.I32_trunc_sat_f64_u(base.F64_add(l0, float64(-2.251799813685248e+15)))
	if uint32(c) < uint32(y) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(z) <= uint32(c) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[88]))
	e = int32(uint32(c) >> 13)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+e))))
	switch B + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
b:
	return
c:
	Fn1823(m, g)
	a = m.M
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[89]))
	x = *(*int32)(unsafe.Add(a, uint32(w+d*12)+8))
	g = x << 13
	goto c
f:
	g = b & -8192
	goto c
e:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	f = r + d*12
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if t&8 == q {
		j = d
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = u
k:
	v = base.I32_rem_u_s(b-j<<13, s)
	g = b - v
	goto c
d:
	Fn1823(m, i)
	a = m.M
	goto b
j:
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	J = *(*int32)(unsafe.Add(a, uint32(I+e*12)+8))
	i = J << 13
	goto d
i:
	i = c & -8192
	goto d
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[89]))
	h = D + e*12
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if F&8 == C {
		k = e
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = G
l:
	H = base.I32_rem_u_s(c-k<<13, E)
	i = c - H
	goto d
}
func Fn1823(m *base.Module, l0 int32) {
	a := m.M
	var ar, k, R, as, at, au, av, aw, ax, ay, S, l, az, z, A, aA int32
	var aB, B, T, U, aC, V, W, aD, C, aE, aF, aG, aH, aI, X, aJ int32
	var Y, aK, D, Z, aa, ab, b, aL, ac, aM, aN, E, aO, aP, aQ, aR int32
	var aS, ad, ae, af, n, aT, ag, o, aU, F, G, aV, aW, H, ah, ai int32
	var aX, I, aY, aZ, a0, a1, a2, g, a3, a4, a5, a6, p, h, i, j int32
	var d, a7, q, a8, a9, ba, J, bb, bc, bd, aj, be, bf, bg, K, bh int32
	var bi, bj, bk, r, s, t, u, bl, bm, bn, e, bo, bp, v, bq, br int32
	var bs, L, bt, bu, bv, ak, bw, bx, by, N, bz, f, bA, bB, w, bC int32
	var bD, bE, O, bF, bG, bH, al, bI, bJ, bK, P int32
	var bL, x, bM, am, bN, y, an, bO, ao, ap, aq, Q int64
	var c float64
	_, _, _, _, _, _ = ay, aA, aL, aT, aV, bh
	if l0 < 1 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[72]))
	k = ar + int32(uint32(l0)>>5)&67108832
	bL = *(*int64)(unsafe.Add(a, uint32(k)))
	R = int32(uint32(l0) >> 4)
	x = int64(1) << (uint(base.I64_extend_i32_u(R)) % 64)
	if bL&x == 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[73]))
	if at == as {
		goto o
	}
	bM = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if bM&x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
o:
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if am&x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = am | x
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+R))))
	if aw == au {
		goto p
	}
	Fn1814(m, l0)
	a = m.M
	return
a:
	return
p:
	ax = Fn1789(m, l0)
	a = m.M
	if ax == 0 {
		goto q
	}
	ay = 0
	S = *(*int32)(unsafe.Add(a, _consts[91]))
	l = *(*int32)(unsafe.Add(a, _consts[92]))
	az = *(*int32)(unsafe.Add(a, _consts[93]))
	if l != az {
		B = l
		T = S
		goto r
	}
	if l != 0 {
		goto s
	}
	z = 4096
t:
	A = Fn386(m, S, z<<3)
	a = m.M
	if A == 0 {
		goto i
	}
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = z
	*(*int32)(unsafe.Add(a, _consts[91])) = A
	aB = *(*int32)(unsafe.Add(a, _consts[92]))
	B = aB
	T = A
r:
	*(*int32)(unsafe.Add(a, _consts[92])) = B + 1
	U = T + B<<3
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(U))) = l0
	return
u:
	if uint32(g) < 8 {
		goto a
	}
	u = 0
v:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*float64)(unsafe.Add(a, uint32(bm+l0+u)))
	if base.F64_gt(c, float64(0)) == bl {
		goto b
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto b
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[76]))
	e = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
	if uint32(e) < uint32(bn) {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(bo) <= uint32(e) {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, _consts[88]))
	v = int32(uint32(e) >> 13)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+v))))
	switch bq + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
b:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, _consts[76]))
	f = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
	if uint32(f) < uint32(bz) {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(bA) <= uint32(f) {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, _consts[88]))
	w = int32(uint32(f) >> 13)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+w))))
	switch bC + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
c:
	if uint32(u+16) <= uint32(g) {
		u = u + 8
		goto v
	}
	goto a
i:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if 1 <= l0 {
		goto C
	}
	n = 0
d:
	if n == 0 {
		goto D
	}
	aT = 0
	ag = *(*int32)(unsafe.Add(a, _consts[91]))
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	aU = *(*int32)(unsafe.Add(a, _consts[93]))
	if o != aU {
		H = o
		ah = ag
		goto E
	}
	if o != 0 {
		goto F
	}
	F = 4096
G:
	G = Fn386(m, ag, F<<3)
	a = m.M
	if G == 0 {
		goto i
	}
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = F
	*(*int32)(unsafe.Add(a, _consts[91])) = G
	aW = *(*int32)(unsafe.Add(a, _consts[92]))
	H = aW
	ah = G
E:
	*(*int32)(unsafe.Add(a, _consts[92])) = H + 1
	ai = ah + H<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 72
	*(*int32)(unsafe.Add(a, uint32(ai))) = l0
	return
s:
	z = l << 1
	goto t
D:
	aX = *(*int32)(unsafe.Add(a, _consts[88]))
	I = int32(uint32(l0) >> 13)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+I))))
	switch aY + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		goto a
	}
C:
	aC = 0
	V = *(*int32)(unsafe.Add(a, _consts[72]))
	W = int32(uint32(l0) >> 5)
	bN = *(*int64)(unsafe.Add(a, uint32(V+W&67108608+W&224)))
	if int64(uint64(bN)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, _consts[88]))
	C = int32(uint32(l0) >> 13)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+C))))
	switch aE + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		X = aC
	}
M:
	y = base.I64_extend_i32_u(X)
j:
	if 16 <= y {
		goto N
	}
	n = 0
	goto d
k:
	n = af
	goto d
J:
	aJ = 0
	Y = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(Y) <= uint32(l0) {
		af = aJ
		goto k
	}
	y = base.I64_extend_i32_u(Y) - base.I64_extend_i32_u(l0)
	goto j
L:
	aH = *(*int32)(unsafe.Add(a, _consts[89]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+C*12)+8))
	X = aI << 13
	goto M
K:
	aF = *(*int32)(unsafe.Add(a, _consts[89]))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+C*12))))
	y = base.I64_extend_i32_u(aG)
	goto j
N:
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	D = aK + l0
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(Z) < uint32(aa) {
		goto O
	}
	ab = aa
P:
	an = base.I64_extend_i32_u(ab) << 3
	b = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if b != l0+16 {
		goto Q
	}
	n = base.B2i32(uint64(an+16) <= uint64(y))
	goto d
O:
	ab = Z
	goto P
Q:
	aL = base.B2i32(b < 1)
	if b < 1 {
		goto l
	}
	ac = int32(uint32(b) >> 5)
	bO = *(*int64)(unsafe.Add(a, uint32(V+ac&67108608+ac&224)))
	if int64(uint64(bO)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto l
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[88]))
	E = int32(uint32(b) >> 13)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+E))))
	switch aO + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		ad = aM
	}
T:
	Q = base.I64_extend_i32_u(ad)
m:
	af = base.B2i32(an <= Q)
	goto k
l:
	ao = -1
	ae = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(ae) <= uint32(b) {
		goto U
	}
	ap = base.I64_extend_i32_u(ae) - base.I64_extend_i32_s(b)
V:
	if b < 1 {
		goto W
	}
	aq = ap
X:
	Q = aq
	goto m
S:
	aR = *(*int32)(unsafe.Add(a, _consts[89]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+E*12)+8))
	ad = aS << 13
	goto T
R:
	aP = *(*int32)(unsafe.Add(a, _consts[89]))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+E*12))))
	Q = base.I64_extend_i32_u(aQ)
	goto m
U:
	ap = ao
	goto V
W:
	aq = ao
	goto X
F:
	F = o << 1
	goto G
n:
	if uint32(g) < 4 {
		goto a
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[90]))
	a5 = *(*int32)(unsafe.Add(a, _consts[76]))
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	p = a3
	h = a4
	i = a5
	j = a6
Y:
	d = *(*int32)(unsafe.Add(a, uint32(j+l0+p)))
	if uint32(d) < uint32(i) {
		r = h
		s = i
		t = j
		goto e
	}
	if uint32(h) <= uint32(d) {
		r = h
		s = i
		t = j
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[88]))
	q = int32(uint32(d) >> 13)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+q))))
	switch a8 + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		r = h
		s = i
		t = j
	}
e:
	if uint32(g) < uint32(p+8) {
		goto u
	}
	p = p + 4
	h = r
	i = s
	j = t
	goto Y
I:
	a1 = *(*int32)(unsafe.Add(a, _consts[89]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+I*12)+8))
	g = a2 << 13
	goto n
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[89]))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+I*12))))
	g = a0
	goto n
f:
	Fn1823(m, K)
	a = m.M
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[90]))
	bj = *(*int32)(unsafe.Add(a, _consts[76]))
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	r = bi
	s = bj
	t = bk
	goto e
ab:
	bf = *(*int32)(unsafe.Add(a, _consts[89]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+q*12)+8))
	K = bg << 13
	goto f
aa:
	K = d & -8192
	goto f
Z:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[89]))
	J = ba + q*12
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if bc&8 == a9 {
		aj = q
		goto ac
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aj = bd
ac:
	be = base.I32_rem_u_s(d-aj<<13, bb)
	K = d - be
	goto f
g:
	Fn1823(m, N)
	a = m.M
	goto b
y:
	bx = *(*int32)(unsafe.Add(a, _consts[89]))
	by = *(*int32)(unsafe.Add(a, uint32(bx+v*12)+8))
	N = by << 13
	goto g
x:
	N = e & -8192
	goto g
w:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[89]))
	L = bs + v*12
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if bu&8 == br {
		ak = v
		goto ad
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ak = bv
ad:
	bw = base.I32_rem_u_s(e-ak<<13, bt)
	N = e - bw
	goto g
h:
	Fn1823(m, P)
	a = m.M
	goto c
B:
	bJ = *(*int32)(unsafe.Add(a, _consts[89]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+w*12)+8))
	P = bK << 13
	goto h
A:
	P = f & -8192
	goto h
z:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[89]))
	O = bE + w*12
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if bG&8 == bD {
		al = w
		goto ae
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	al = bH
ae:
	bI = base.I32_rem_u_s(f-al<<13, bF)
	P = f - bI
	goto h
}
func Fn1824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, K, i, j, c, L, k, N, O, P, t, Q, R, S, D, T int32
	var U, V, u, W, X, Y, l, n, d, Z, o, aa, ab, ac, v, ad int32
	var ae, af, E, ag, ah, ai, w, aj, e, ak, al, p, am, an, ao, x int32
	var ap, aq, ar, F, as, at, au, y, av, f, aw, ax, q, ay, az, aA int32
	var z, aB, aC, aD, G, aE, aF, aG, A, aH, g, aI, aJ, r, aK, aL int32
	var aM, B, aN, aO, aP, H, aQ, aR, aS, C, I int32
	var s, aT, J int64
	var b float64
	_, _ = K, W
	if uint32(l1) <= uint32(l0) {
		goto k
	}
	h = l0
l:
	s = *(*int64)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto a
	}
	K = 0
	i = *(*int32)(unsafe.Add(a, _consts[90]))
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	c = base.I32_wrap_i64(s)
	if uint32(c) < uint32(j) {
		l = i
		n = j
		goto d
	}
	if uint32(i) <= uint32(c) {
		l = i
		n = j
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[88]))
	k = int32(uint32(c) >> 13)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+k))))
	switch N + -1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		l = i
		n = j
	}
d:
	d = base.I32_wrap_i64(int64(uint64(s) >> 32))
	if uint32(d) < uint32(n) {
		goto e
	}
	if uint32(l) <= uint32(d) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[88]))
	o = int32(uint32(d) >> 13)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+o))))
	switch aa + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
e:
	aT = int64(*(*uint32)(unsafe.Add(a, _consts[1])))
	J = s - aT
	if 4294967295 < uint64(J) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[76]))
	e = base.I32_wrap_i64(J)
	if uint32(e) < uint32(aj) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(ak) <= uint32(e) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[88]))
	p = int32(uint32(e) >> 13)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+p))))
	switch am + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
c:
	b = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_gt(b, float64(0)) == 0 {
		goto b
	}
	if base.F64_lt(b, float64(4.294967296e+09)) == 0 {
		goto b
	}
	if base.F64_ne(b, base.F64_trunc(b)) != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[76]))
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b))
	if uint32(f) < uint32(av) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(aw) <= uint32(f) {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[88]))
	q = int32(uint32(f) >> 13)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+q))))
	switch ay + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
b:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto a
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[76]))
	g = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
	if uint32(g) < uint32(aH) {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(aI) <= uint32(g) {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[88]))
	r = int32(uint32(g) >> 13)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+r))))
	switch aK + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
a:
	I = h + 8
	if uint32(I) < uint32(l1) {
		h = I
		goto l
	}
k:
	return
f:
	Fn1823(m, u)
	a = m.M
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[90]))
	Y = *(*int32)(unsafe.Add(a, _consts[76]))
	l = X
	n = Y
	goto d
o:
	U = *(*int32)(unsafe.Add(a, _consts[89]))
	V = *(*int32)(unsafe.Add(a, uint32(U+k*12)+8))
	u = V << 13
	goto f
n:
	u = c & -8192
	goto f
m:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[89]))
	t = P + k*12
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if R&8 == O {
		D = k
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	D = S
B:
	T = base.I32_rem_u_s(c-D<<13, Q)
	u = c - T
	goto f
g:
	Fn1823(m, w)
	a = m.M
	goto e
r:
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+o*12)+8))
	w = ai << 13
	goto g
q:
	w = d & -8192
	goto g
p:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[89]))
	v = ac + o*12
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if ae&8 == ab {
		E = o
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+8))
	E = af
C:
	ag = base.I32_rem_u_s(d-E<<13, ad)
	w = d - ag
	goto g
h:
	Fn1823(m, y)
	a = m.M
	goto c
u:
	at = *(*int32)(unsafe.Add(a, _consts[89]))
	au = *(*int32)(unsafe.Add(a, uint32(at+p*12)+8))
	y = au << 13
	goto h
t:
	y = e & -8192
	goto h
s:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[89]))
	x = ao + p*12
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if aq&8 == an {
		F = p
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)+8))
	F = ar
D:
	as = base.I32_rem_u_s(e-F<<13, ap)
	y = e - as
	goto h
i:
	Fn1823(m, A)
	a = m.M
	goto b
x:
	aF = *(*int32)(unsafe.Add(a, _consts[89]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+q*12)+8))
	A = aG << 13
	goto i
w:
	A = f & -8192
	goto i
v:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[89]))
	z = aA + q*12
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if aC&8 == az {
		G = q
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	G = aD
E:
	aE = base.I32_rem_u_s(f-G<<13, aB)
	A = f - aE
	goto i
j:
	Fn1823(m, C)
	a = m.M
	goto a
A:
	aR = *(*int32)(unsafe.Add(a, _consts[89]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+r*12)+8))
	C = aS << 13
	goto j
z:
	C = g & -8192
	goto j
y:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[89]))
	B = aM + r*12
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if aO&8 == aL {
		H = r
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	H = aP
F:
	aQ = base.I32_rem_u_s(g-H<<13, aN)
	C = g - aQ
	goto j
}
func Fn1876(m *base.Module, l0 int32) {
	a := m.M
	var aH, b, d, aI, v, au, aJ, O, P, e, aK, aL, aM, Q, f, aN int32
	var w, av, aO, R, S, g, aP, aQ, aR, T, h, aS, x, aw, aT, U int32
	var V, i, aU, aV, aW, W, j, aX, y, ax, aY, X, Y, k, aZ, a0 int32
	var a1, Z, l, a2, z, ay, a3, aa, ab, n, a4, a5, a6, ac, o, a7 int32
	var A, az, a8, ad, ae, p, a9, ba, bb, af, bc, q, bd, B, aA, be int32
	var ag, ah, r, bf, bg, bh, ai, aB, aj, bi, ak, bj, bk, al, am, s int32
	var bl, bm, bn, an, ao, aC, bo, ap, aq, aD, c, bp, C, aE, bq, ar int32
	var as, t, br, bs, bt, at, bu, D, aF, bv, bw int32
	var E, bx, F, by, G, bz, H, bA, I, bB, J, bC, K, bD, L, bE float64
	var N, bF float64
	var u, bG, aG int64
	_, _, _, _, _, _, _, _, _ = aJ, aO, aT, aY, a3, a8, be, bk, bq
	aH = m.G0
	b = aH - 16
	m.G0 = b
	E = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, _consts[75]))
	if aI != 0 {
		goto s
	}
	Fn1773(m, E, d)
	a = m.M
k:
	F = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = *(*int32)(unsafe.Add(a, _consts[75]))
	if aN != 0 {
		goto t
	}
	Fn1773(m, F, f)
	a = m.M
l:
	G = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, _consts[75]))
	if aS != 0 {
		goto u
	}
	Fn1773(m, G, h)
	a = m.M
m:
	H = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, _consts[75]))
	if aX != 0 {
		goto v
	}
	Fn1773(m, H, j)
	a = m.M
n:
	I = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a2 = *(*int32)(unsafe.Add(a, _consts[75]))
	if a2 != 0 {
		goto w
	}
	Fn1773(m, I, l)
	a = m.M
o:
	J = *(*float64)(unsafe.Add(a, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, _consts[75]))
	if a7 != 0 {
		goto x
	}
	Fn1773(m, J, o)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bc != 1 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bd = *(*int32)(unsafe.Add(a, _consts[75]))
	if bd != 0 {
		goto y
	}
	Fn1773(m, K, q)
	a = m.M
a:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(aB) < 2 {
		goto b
	}
	L = base.F64_convert_i32_u(aB)
	aj = 72
	bi = *(*int32)(unsafe.Add(a, _consts[75]))
	if bi != 0 {
		goto z
	}
	Fn1773(m, L, aj)
	a = m.M
b:
	ao = l0 + 168
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aC < 1 {
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ap = ao + bo
	aq = aC
	aD = 0
B:
	u = *(*int64)(unsafe.Add(a, uint32(ap)))
	if uint64(u) < 18444492273895866368 {
		D = aq
		goto q
	}
	if u&4398046511104 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aG = bG
D:
	c = base.I32_wrap_i64(aG)
	if uint32(c) < 3 {
		D = aq
		goto q
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	bp = *(*int32)(unsafe.Add(a, _consts[75]))
	if bp != 0 {
		goto E
	}
	Fn1773(m, N, c)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	D = bu
q:
	aF = aD + 1
	if aF < D {
		ap = ap + 8
		aq = D
		aD = aF
		goto B
	}
A:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bv != 2 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn1824(m, ao, ao+bw)
	a = m.M
F:
	m.G0 = b + 16
	return
s:
	v = base.I32_trunc_sat_f64_s(E)
	if v != 0 {
		goto G
	}
	if d != 4 {
		goto c
	}
G:
	au = *(*int32)(unsafe.Add(a, _consts[76]))
	if d&-129 != 67 {
		goto H
	}
	if uint32(v) < uint32(au) {
		goto c
	}
H:
	if v < 1 {
		goto I
	}
	if !(uint32(v) < uint32(au)) {
	}
I:
	aJ = 0
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	P = *(*int32)(unsafe.Add(a, _consts[78]))
	if P != 16 {
		goto J
	}
	e = O << 4
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))) = d
	bx = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = E
	*(*int32)(unsafe.Add(a, _consts[77])) = (O + 1) & 15
	Fn1773(m, bx, aL)
	a = m.M
	goto k
c:
	goto k
J:
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = P + 1
	Q = (O + P) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[79]))) = aM
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[80]))) = d
	*(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[81]))) = E
	goto c
t:
	w = base.I32_trunc_sat_f64_s(F)
	if w != 0 {
		goto K
	}
	if f != 4 {
		goto d
	}
K:
	av = *(*int32)(unsafe.Add(a, _consts[76]))
	if f&-129 != 67 {
		goto L
	}
	if uint32(w) < uint32(av) {
		goto d
	}
L:
	if w < 1 {
		goto M
	}
	if !(uint32(w) < uint32(av)) {
	}
M:
	aO = 0
	R = *(*int32)(unsafe.Add(a, _consts[77]))
	S = *(*int32)(unsafe.Add(a, _consts[78]))
	if S != 16 {
		goto N
	}
	g = R << 4
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = f
	by = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = F
	*(*int32)(unsafe.Add(a, _consts[77])) = (R + 1) & 15
	Fn1773(m, by, aQ)
	a = m.M
	goto l
d:
	goto l
N:
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = S + 1
	T = (R + S) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[79]))) = aR
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80]))) = f
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[81]))) = F
	goto d
u:
	x = base.I32_trunc_sat_f64_s(G)
	if x != 0 {
		goto O
	}
	if h != 4 {
		goto e
	}
O:
	aw = *(*int32)(unsafe.Add(a, _consts[76]))
	if h&-129 != 67 {
		goto P
	}
	if uint32(x) < uint32(aw) {
		goto e
	}
P:
	if x < 1 {
		goto Q
	}
	if !(uint32(x) < uint32(aw)) {
	}
Q:
	aT = 0
	U = *(*int32)(unsafe.Add(a, _consts[77]))
	V = *(*int32)(unsafe.Add(a, _consts[78]))
	if V != 16 {
		goto R
	}
	i = U << 4
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = h
	bz = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = G
	*(*int32)(unsafe.Add(a, _consts[77])) = (U + 1) & 15
	Fn1773(m, bz, aV)
	a = m.M
	goto m
e:
	goto m
R:
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = V + 1
	W = (U + V) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[79]))) = aW
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[80]))) = h
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[81]))) = G
	goto e
v:
	y = base.I32_trunc_sat_f64_s(H)
	if y != 0 {
		goto S
	}
	if j != 4 {
		goto f
	}
S:
	ax = *(*int32)(unsafe.Add(a, _consts[76]))
	if j&-129 != 67 {
		goto T
	}
	if uint32(y) < uint32(ax) {
		goto f
	}
T:
	if y < 1 {
		goto U
	}
	if !(uint32(y) < uint32(ax)) {
	}
U:
	aY = 0
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	Y = *(*int32)(unsafe.Add(a, _consts[78]))
	if Y != 16 {
		goto V
	}
	k = X << 4
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80]))) = j
	bA = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = H
	*(*int32)(unsafe.Add(a, _consts[77])) = (X + 1) & 15
	Fn1773(m, bA, a0)
	a = m.M
	goto n
f:
	goto n
V:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = Y + 1
	Z = (X + Y) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[79]))) = a1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[80]))) = j
	*(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[81]))) = H
	goto f
w:
	z = base.I32_trunc_sat_f64_s(I)
	if z != 0 {
		goto W
	}
	if l != 4 {
		goto g
	}
W:
	ay = *(*int32)(unsafe.Add(a, _consts[76]))
	if l&-129 != 67 {
		goto X
	}
	if uint32(z) < uint32(ay) {
		goto g
	}
X:
	if z < 1 {
		goto Y
	}
	if !(uint32(z) < uint32(ay)) {
	}
Y:
	a3 = 0
	aa = *(*int32)(unsafe.Add(a, _consts[77]))
	ab = *(*int32)(unsafe.Add(a, _consts[78]))
	if ab != 16 {
		goto Z
	}
	n = aa << 4
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = l
	bB = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))) = I
	*(*int32)(unsafe.Add(a, _consts[77])) = (aa + 1) & 15
	Fn1773(m, bB, a5)
	a = m.M
	goto o
g:
	goto o
Z:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = ab + 1
	ac = (aa + ab) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[79]))) = a6
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[80]))) = l
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[81]))) = I
	goto g
x:
	A = base.I32_trunc_sat_f64_s(J)
	if A != 0 {
		goto aa
	}
	if o != 4 {
		goto h
	}
aa:
	az = *(*int32)(unsafe.Add(a, _consts[76]))
	if o&-129 != 67 {
		goto ab
	}
	if uint32(A) < uint32(az) {
		goto h
	}
ab:
	if A < 1 {
		goto ac
	}
	if !(uint32(A) < uint32(az)) {
	}
ac:
	a8 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[77]))
	ae = *(*int32)(unsafe.Add(a, _consts[78]))
	if ae != 16 {
		goto ad
	}
	p = ad << 4
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80]))) = o
	bC = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[81]))) = J
	*(*int32)(unsafe.Add(a, _consts[77])) = (ad + 1) & 15
	Fn1773(m, bC, ba)
	a = m.M
	goto p
h:
	goto p
ad:
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = ae + 1
	af = (ad + ae) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[79]))) = bb
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[80]))) = o
	*(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[81]))) = J
	goto h
y:
	B = base.I32_trunc_sat_f64_s(K)
	if B != 0 {
		goto ae
	}
	if q != 4 {
		goto i
	}
ae:
	aA = *(*int32)(unsafe.Add(a, _consts[76]))
	if q&-129 != 67 {
		goto af
	}
	if uint32(B) < uint32(aA) {
		goto i
	}
af:
	if B < 1 {
		goto ag
	}
	if !(uint32(B) < uint32(aA)) {
	}
ag:
	be = 0
	ag = *(*int32)(unsafe.Add(a, _consts[77]))
	ah = *(*int32)(unsafe.Add(a, _consts[78]))
	if ah != 16 {
		goto ah
	}
	r = ag << 4
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80]))) = q
	bD = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[81]))) = K
	*(*int32)(unsafe.Add(a, _consts[77])) = (ag + 1) & 15
	Fn1773(m, bD, bg)
	a = m.M
	goto a
i:
	goto a
ah:
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = ah + 1
	ai = (ag + ah) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[79]))) = bh
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[80]))) = q
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[81]))) = K
	goto i
z:
	ak = base.I32_trunc_sat_f64_s(L)
	if ak != 0 {
		goto ai
	}
aj:
	goto b
ai:
	bj = *(*int32)(unsafe.Add(a, _consts[76]))
	if ak < 1 {
		goto ak
	}
	if !(uint32(ak) < uint32(bj)) {
	}
ak:
	bk = 0
	al = *(*int32)(unsafe.Add(a, _consts[77]))
	am = *(*int32)(unsafe.Add(a, _consts[78]))
	if am == 16 {
		s = al << 4
		bl = 0
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79]))) = bl
		bm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80]))) = aj
		bE = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
		*(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[81]))) = L
		*(*int32)(unsafe.Add(a, _consts[77])) = (al + 1) & 15
		Fn1773(m, bE, bm)
		a = m.M
		goto b
	}
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = am + 1
	an = (al + am) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[79]))) = bn
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[80]))) = aj
	*(*float64)(unsafe.Add(a, uint32(an)+uint32(_consts[81]))) = L
	goto aj
C:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	aG = int64(uint64(u)>>43) & 255
	goto D
E:
	C = base.I32_trunc_sat_f64_s(N)
	if C != 0 {
		goto al
	}
	if c != 4 {
		goto j
	}
al:
	aE = *(*int32)(unsafe.Add(a, _consts[76]))
	if c&-129 != 67 {
		goto am
	}
	if uint32(C) < uint32(aE) {
		goto j
	}
am:
	if C < 1 {
		goto an
	}
	if !(uint32(C) < uint32(aE)) {
	}
an:
	bq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[77]))
	as = *(*int32)(unsafe.Add(a, _consts[78]))
	if as != 16 {
		goto ao
	}
	t = ar << 4
	br = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79]))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80]))) = c
	bF = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[81]))) = N
	*(*int32)(unsafe.Add(a, _consts[77])) = (ar + 1) & 15
	Fn1773(m, bF, bs)
	a = m.M
	goto r
j:
	goto r
ao:
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = as + 1
	at = (ar + as) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[79]))) = bt
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[80]))) = c
	*(*float64)(unsafe.Add(a, uint32(at)+uint32(_consts[81]))) = N
	goto j
}

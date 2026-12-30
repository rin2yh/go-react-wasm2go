package p29

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p28"
	"unsafe"
)

func Fn91(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var f5, a, f6, f7, bg, d, F, f8, G, ab, f9, bh, bi, bj, ga, gb int32
	var gc, gd, ge, gf, ac, ad, ae, bk, bl, bm, af, H, gg, gh, gi, gj int32
	var E, gk, bn, I, bo, J, bp, K, gl, L, ag, gm, bq, br, bs, gn int32
	var bt, gp, gq, gr, bu, gs, bv, gt, bw, gu, gv, gw, bx, N, gx, O int32
	var ah, gy, by, bz, bA, gz, gA, gB, bB, P, gC, Q, ai, gD, bC, bD int32
	var bE, gE, gF, aj, gG, gH, gI, gJ, gK, gL, gM, bF, bG, R, gN, S int32
	var ak, gO, bH, bI, bJ, gP, gQ, gR, bK, bL, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, T, g0, U, al, g1, bM, bN, bO, g2, g3, g4, g5, g6, g7 int32
	var g8, am, an, ao, g9, ha, hb, hc, hd, bP, bQ, bR, he, bS, bT, bU int32
	var hf, hg, hh, hi, hj, bV, bW, bX, hk, bY, bZ, b0, hl, hm, hn, ho int32
	var hp, hq, hr, b1, b2, b3, hs, b4, V, b5, b6, b7, ht, hu, hv, b8 int32
	var b9, ca, hw, cb, cc, cd, ap, hx, hy, hz, hA, ce, cf, cg, hB, ch int32
	var ci, cj, hC, hD, hE, hF, ck, cl, cm, hG, cn, co, cp, cq, cr, hH int32
	var cs, ct, hI, hJ, hK, hL, hM, hN, cu, hO, hP, hQ, W, aq, hR, hS int32
	var hT, cv, cw, cx, hU, cy, cz, cA, X, hV, hW, hX, cB, cC, cD, hY int32
	var cE, cF, cG, hZ, h0, h1, h2, h3, h4, h5, h6, h, h7, ar, as, at int32
	var h8, h9, ia, cH, cI, ib, cJ, cK, cL, cM, cN, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, cO, cP, cQ, ip, cR, cS, cT, iq, ir int32
	var is, it, au, Y, iu, iv, iw, cU, cV, cW, ix, cX, cY, cZ, iy, av int32
	var aw, ax int32
	var c, iz, iA, iB, iC, c0, c1, c2, c3, iD, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, Z, iU, iV, c4, e, c5 int64
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, ay, i9, ja int64
	var jb, jc, c6, c7, c8, jd, je, jf, jg, jh, ji, c9, da, db, jj, jk int64
	var jl, jm, jn, jo, dc, jp, jq, jr, dd, js, jt, ju, de, jv, jw, jx int64
	var jy, jz, jA, jB, df, dg, jC, az, dh, di, jD, jE, jF, jG, jH, jI int64
	var dj, dk, dl, dm, aA, aB, jJ, jK, jL, jM, aC, dn, do, jN, jO, jP int64
	var jQ, dp, dq, dr, ds, dt, du, dv, jR, jS, dw, jT, jU, jV, jW, aD int64
	var jX, jY, jZ, dx, dy, j0, j1, j2, j3, dz, dA, dB, j4, j5, j6, j7 int64
	var aE, dC, f, dD, dE, dF, dG, j8, j9, ka, kb, kc, kd, ke, kf, kg int64
	var kh, ki, aF, aG, kj, kk, kl, km, kn, ko, dH, dI, kp, kq, kr, ks int64
	var kt, ku, kv, kw, kx, ky, kz, aH, aI, kA, kB, kC, kD, kE, kF, dJ int64
	var dK, dL, dM, kG, kH, kI, kJ, kK, kL, kM, kN, dN, dO, aJ, aK, kO int64
	var kP, kQ, kR, dP, dQ, aL, aM, kS, kT, kU, kV, kW, kX, dR, dS, dT int64
	var dU, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, dV, dW, dX, dY, k8 int64
	var k9, la, lb, lc, ld, le, lf, aN, lg, lh, li, lj, lk, dZ, d0, d1 int64
	var d2, ll, lm, ln, lo, lp, lq, lr, ls, aO, lt, lu, lv, lw, lx, d3 int64
	var d4, d5, d6, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, d7, d8, lI int64
	var lJ, lK, lL, d9, ea, lM, lN, lO, lP, eb, lQ, lR, ec, lS, lT, ed int64
	var ee, ef, eg, lU, lV, lW, lX, lY, lZ, l5, l6, l7, l8, eh, ei, ej int64
	var ek, l9, ma, mb, mc, el, em, en, eo, ep, eq, md, me, mf, mg, mh int64
	var mi, mj, mk, ml, mm, er, es, et, eu, mn, mo, mp, mq, mr, ms, mt int64
	var mu, mv, mw, ev, ew, ex, ey, mx, my, mz, mA, aP, mB, mC, mD, mE int64
	var mF, mG, mH, mI, mJ, mK, mL, mM, mN, ez, mO, mP, eA, eB, eC, eD int64
	var mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, eE, eF, eG, eH int64
	var m2, m3, m4, m5, m6, m7, m8, m9, na, eI, eJ, nb, nc, eK, eL, nd int64
	var ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, eM, eN, nr int64
	var ns, eO, eP, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, eQ, eR, eS int64
	var eT, nD, nE, eU, eV, eW, eX, nF, nG, nH, nI, aQ, aR, eY, eZ, nJ int64
	var nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ int64
	var n0, n1, n2 int64
	var n3, n4, n5, n6, n7, n8, n9, aS, oa, ob, e0, e1, oc, od, oe, of float64
	var og, oh, oi, oj, e2, ok, ol, aT, e3, e4, e5, om, on, e6, e7, oo float64
	var aa, op, i, e8, aU, e9, j, fa, aV, fb, k, fc, aW, fd, l, fe float64
	var aX, ff, n, fg, aY, fh, o, fi, aZ, fj, p, fk, a0, fl, q, fm float64
	var a1, fn, fo, fp, r, fq, a2, fr, s, fs, a3, ft, fu, fv, t, fw float64
	var a4, fx, u, fy, a5, fz, fA, fB, fC, fD, fE, fF, fG, fH, v, fI float64
	var a6, fJ, w, fK, a7, fL, x, fM, a8, fN, y, fO, a9, fP, fQ, fR float64
	var fS, oq, or, g, fT, ba, fU, z, fV, bb, fW, os, A, fX, bc, fY float64
	var B, fZ, bd, f0, C, f1, be, f2, D, f3, bf, f4, ot float64
	f5 = m.G0
	a = f5 - 7536
	m.G0 = a
	if 33030144 <= uint32(a+3312) {
		goto o
	}
	f6 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f6-(a+3312)) < 131073 {
		goto o
	}
	Fn1427(m, a+3312)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = c
	bg = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	n3 = *(*float64)(unsafe.Add(b, uint32(l3)))
	iz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if iz == 7 {
		goto M
	}
	F = bg
N:
	if F == 0 {
		G = bg
		goto O
	}
	f8 = int32(*(*uint16)(unsafe.Add(b, uint32(d+F)+6)))
	G = f8
O:
	if G == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d+G<<2&28)+uint32(_consts[2])))
	if int32(uint32(ab)>>16) != G {
		goto p
	}
	f9 = *(*int32)(unsafe.Add(b, uint32(d+F)+12))
	bh = d + f9
	bi = ab & 65535
	bj = bi << 3
	iA = int64(*(*uint8)(unsafe.Add(b, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = iA
	n4 = *(*float64)(unsafe.Add(b, uint32(bh+bj+ab&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = n4
P:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c0
	Fn530(m, a+3296, a+2560)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(b, uint32(a)+3304))
	if gc != 7 {
		goto q
	}
	n5 = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	if base.I32_trunc_sat_f64_u(n5) != 0 {
		goto q
	}
	c2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = c2
	c3 = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c2
	Fn1978(m, a+3280, a+48, -1202919206)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = iE
	Fn3806(m, a+3264, a+32, 197504, 1437632)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if gf == 0 {
		goto Q
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = iI
	ac = a + 16
	ad = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if ad < 6 {
		goto r
	}
	if ad&2147483519 == 67 {
		goto r
	}
	n6 = *(*float64)(unsafe.Add(b, uint32(ac)))
	if base.B2i32(ad != 7)|base.B2i32(base.I32_trunc_sat_f64_u(n6) != 0) != 0 {
		ae = ac
		goto R
	}
r:
	ae = a
R:
	iJ = *(*int64)(unsafe.Add(b, uint32(ae)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(ae)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = iK
c:
	m.G0 = a + 7536
	return
a:
	return
M:
	F = base.I32_trunc_sat_f64_u(n3)
	goto N
p:
	iB = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = iC
	Fn1554(m, a+5488, a+2576, 172672, 1437560)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto P
q:
	bk = 0
	bl = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	bm = int32(*(*uint16)(unsafe.Add(b, uint32(bl<<1)+uint32(_consts[6]))))
	af = bl * 12
	H = *(*int32)(unsafe.Add(b, uint32(af)+uint32(_consts[7])))
	gg = *(*int32)(unsafe.Add(b, uint32(af)+uint32(_consts[8])))
	if uint32(gg) <= uint32(H) {
		goto S
	}
	*(*int32)(unsafe.Add(b, uint32(af)+uint32(_consts[7]))) = H + bm
	gh = *(*int32)(unsafe.Add(b, _consts[9]))
	gi = 72
	*(*uint8)(unsafe.Add(b, uint32(gh+int32(uint32(H)>>4)))) = uint8(gi)
	E = H
T:
	gk = 0
	bn = *(*int32)(unsafe.Add(b, _consts[1]))
	I = bn + E
	*(*int32)(unsafe.Add(b, uint32(I)+12)) = gk
	*(*int32)(unsafe.Add(b, uint32(I)+8)) = 4
	bo = E + 16
	*(*int32)(unsafe.Add(b, uint32(I)+4)) = bo
	*(*int32)(unsafe.Add(b, uint32(I))) = bk
	base.MemoryFill(m, bn+bo, int32(0), int32(32))
	J = d + E
	bp = 0
	*(*int32)(unsafe.Add(b, uint32(J))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = base.F64_convert_i32_u(E)
	n7 = *(*float64)(unsafe.Add(b, uint32(l3)))
	iN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if iN == 7 {
		goto U
	}
	K = bp
V:
	if K == 0 {
		L = bk
		goto W
	}
	gl = int32(*(*uint16)(unsafe.Add(b, uint32(d+K)+6)))
	L = gl
W:
	if L == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(b, uint32(d+L<<2&28)+uint32(_consts[10])))
	if int32(uint32(ag)>>16) != L {
		goto s
	}
	gm = *(*int32)(unsafe.Add(b, uint32(d+K)+12))
	bq = d + gm
	br = ag & 65535
	bs = br << 3
	iO = int64(*(*uint8)(unsafe.Add(b, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = iO
	n8 = *(*float64)(unsafe.Add(b, uint32(bq+bs+ag&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = n8
X:
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = iS
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(l1)
	bt = d + l1
	iT = int64(*(*uint8)(unsafe.Add(b, uint32(bt)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = iT
	n9 = *(*float64)(unsafe.Add(b, uint32(bt)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = n9
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = Z
	if 33030144 <= uint32(a+5488) {
		goto t
	}
	gp = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(gp-(a+5488)) < 131073 {
		goto t
	}
	Fn1427(m, a+5488)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
t:
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = iV
	Fn3806(m, a+5472, a+2528, 146088, 1307456)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	bu = 0
	gs = *(*int32)(unsafe.Add(b, _consts[17]))
	bv = Fn3674(m, bu, 6)
	b = m.M
	gt = *(*int32)(unsafe.Add(b, _consts[1]))
	bw = bv + gt
	*(*int32)(unsafe.Add(b, uint32(bw)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(bw))) = gs + 220
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = base.F64_convert_i32_u(bv)
	c4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c4
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = e
	c5 = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = e
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = iY
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = e
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = i6
	Fn529(m, a+5392, a+2512, l1, a+2496, a+2480, a+2464, a+2448, a+2432, a+2416, a+2400, a+2384)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = i8
	Fn533(m, a+5488, a+2368)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	aS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	gw = *(*int32)(unsafe.Add(b, uint32(J)))
	if gw != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+3296)) = aS
	bx = 0
	oa = *(*float64)(unsafe.Add(b, uint32(l3)))
	i9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if i9 == 7 {
		goto Z
	}
	N = bx
aa:
	if N == 0 {
		O = bx
		goto ab
	}
	gx = int32(*(*uint16)(unsafe.Add(b, uint32(d+N)+6)))
	O = gx
ab:
	if O == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(b, uint32(d+O<<2&28)+uint32(_consts[28])))
	if int32(uint32(ah)>>16) != O {
		goto u
	}
	gy = *(*int32)(unsafe.Add(b, uint32(d+N)+12))
	by = d + gy
	bz = ah & 65535
	bA = bz << 3
	ja = int64(*(*uint8)(unsafe.Add(b, uint32(by+bz+bA&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ja
	ob = *(*float64)(unsafe.Add(b, uint32(by+bA+ah&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = ob
ac:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c6
	Fn879(m, a+2992, a+848)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	if 1 < uint64(c8+-1) {
		goto ad
	}
	e0 = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) == 1 {
		goto v
	}
f:
	bG = 0
	ok = *(*float64)(unsafe.Add(b, uint32(l3)))
	jF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if jF == 7 {
		goto ae
	}
	R = bG
af:
	if R == 0 {
		S = bG
		goto ag
	}
	gN = int32(*(*uint16)(unsafe.Add(b, uint32(d+R)+6)))
	S = gN
ag:
	if S == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d+S<<2&28)+uint32(_consts[29])))
	if int32(uint32(ak)>>16) != S {
		goto w
	}
	gO = *(*int32)(unsafe.Add(b, uint32(d+R)+12))
	bH = d + gO
	bI = ak & 65535
	bJ = bI << 3
	jG = int64(*(*uint8)(unsafe.Add(b, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = jG
	ol = *(*float64)(unsafe.Add(b, uint32(bH+bJ+ak&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = ol
ah:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dm
	Fn3806(m, a+5488, a+656, 172816, 1439000)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aA
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = jK
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aA
	jL = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = jM
	Fn2464(m, a+5488, a+640, a+624, a+608)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aC
	aT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = aT
	dn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	e3 = *(*float64)(unsafe.Add(b, uint32(l4)))
	e4 = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	do = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	if do != 1 {
		goto ai
	}
	if dn != 1 {
		goto g
	}
	if base.F64_ne(e4, e3) != 0 {
		goto g
	}
x:
	dp = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = dp
	dq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dq
	Fn1978(m, a+5488, a+560, -1202919206)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dr
	Fn3806(m, a+5488, a+544, 197544, 1439072)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = dt
	Y = a + 3232
y:
	eY = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = eY
	eZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = eZ
	nJ = *(*int64)(unsafe.Add(b, uint32(Y)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = nJ
	nK = *(*int64)(unsafe.Add(b, uint32(Y)))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = nK
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eZ
	Fn1978(m, a+3280, a+144, -1202919206)
	b = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = nM
	Fn3806(m, a+5488, a+128, 197752, 1440296)
	b = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	if nP == 1 {
		cU = a + 3200
		goto aj
	}
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = nQ
	nR = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = nR
	Fn1523(m, a+5488, a+112)
	b = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	cU = a + 5488
aj:
	C = *(*float64)(unsafe.Add(b, uint32(cU)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	cW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
al:
	nS = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if nS == 1 {
		cX = a + 3264
		goto am
	}
	nT = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = nU
	Fn1523(m, a+5472, a+96)
	b = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	cX = a + 5472
am:
	D = *(*float64)(unsafe.Add(b, uint32(cX)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	cZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
ao:
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_s(cZ | cW)
	iy = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if iy == 0 {
		goto ap
	}
	nV = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = nV
	nW = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = nY
	av = a + 80
	aw = *(*int32)(unsafe.Add(b, uint32(av)+8))
	if aw < 6 {
		goto z
	}
	if aw&2147483519 == 67 {
		goto z
	}
	ot = *(*float64)(unsafe.Add(b, uint32(av)))
	if base.B2i32(aw != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ot) != 0) != 0 {
		ax = av
		goto aq
	}
z:
	ax = a + 64
aq:
	nZ = *(*int64)(unsafe.Add(b, uint32(ax)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(ax)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = n0
	goto c
Q:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(l0))) = iM
	goto c
S:
	gj = Fn3696(m, bm, 72)
	b = m.M
	E = gj
	goto T
U:
	K = base.I32_trunc_sat_f64_u(n7)
	goto V
s:
	iP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = iQ
	Fn1554(m, a+5488, a+2544, 172672, 1437704)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto X
g:
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = aT
	eE = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = eE
	eF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aC
	Fn1978(m, a+5488, a+528, -1202919206)
	b = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eG
	Fn3806(m, a+5488, a+512, 197576, 1439144)
	b = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = m3
	if aC == 1 {
		g = aT
		goto ar
	}
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = m5
	Fn1523(m, a+5488, a+496)
	b = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	or = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	g = or
ar:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	cI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
at:
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if m6 == 1 {
		cJ = a + 3216
		goto au
	}
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = m8
	Fn1523(m, a+5472, a+480)
	b = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	cJ = a + 5472
au:
	z = *(*float64)(unsafe.Add(b, uint32(cJ)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	cL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
aw:
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 1
	cM = cL & cI
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = base.F64_convert_i32_s(cM)
	cN = a + 3184
	if cM == 0 {
		Y = cN
		goto y
	}
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = na
	Fn531(m, a+3168, l1, a+464)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	eI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = eI
	eJ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eI
	nb = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = nc
	Fn2471(m, a+3248, a+448, a+432)
	b = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(b, uint32(a)+3256))
	if ie != 7 {
		goto A
	}
	os = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	if base.I32_trunc_sat_f64_u(os) != 0 {
		goto A
	}
	eK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = eK
	eL = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eK
	Fn1978(m, a+3136, a+176, -1202919206)
	b = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	nd = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ne
	Fn3806(m, a+3120, a+160, 197688, 1439936)
	b = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	au = a + 3120
ax:
	aQ = *(*int64)(unsafe.Add(b, uint32(au)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(au)))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = aQ
	Y = cN
	goto y
Y:
	dv = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = dv
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = jS
	dw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = dv
	Fn2471(m, a+3280, a+2352, a+2336)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = jU
	Fn533(m, a+5488, a+2320)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = jW
	gX = *(*int32)(unsafe.Add(b, uint32(J)))
	e5 = base.F64_convert_i32_u(gX)
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = e5
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_add(e5, float64(-1))
	aD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aD
	jX = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = jY
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aD
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = jZ
	Fn2471(m, a+5488, a+2304, a+2288)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = dx
	Fn533(m, a+3200, a+2272)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	om = *(*float64)(unsafe.Add(b, uint32(l3)))
	j0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if j0 == 7 {
		goto ay
	}
	T = 0
az:
	if T == 0 {
		U = bu
		goto aA
	}
	g0 = int32(*(*uint16)(unsafe.Add(b, uint32(d+T)+6)))
	U = g0
aA:
	if U == 0 {
		goto B
	}
	al = *(*int32)(unsafe.Add(b, uint32(d+U<<2&28)+uint32(_consts[30])))
	if int32(uint32(al)>>16) != U {
		goto B
	}
	g1 = *(*int32)(unsafe.Add(b, uint32(d+T)+12))
	bM = d + g1
	bN = al & 65535
	bO = bN << 3
	j1 = int64(*(*uint8)(unsafe.Add(b, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = j1
	on = *(*float64)(unsafe.Add(b, uint32(bM+bO+al&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = on
aB:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dz
	Fn879(m, a+2816, a+2240)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	if 1 < uint64(dB+-1) {
		goto aC
	}
	e6 = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	e7 = float64(0)
	if base.F64_gt(e6, e7)|base.F64_lt(e6, e7) == 1 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = aS
	f = ay
	aa = aS
aD:
	if f == 0 {
		goto aE
	}
	if f != 7 {
		goto E
	}
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		goto E
	}
aE:
	dD = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = dD
	dE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dE
	Fn1978(m, a+5488, a+928, -1202919206)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dF
	Fn3806(m, a+5488, a+912, 197504, 1440512)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = j9
	g8 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if g8 == 0 {
		goto aF
	}
	ka = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = kd
	am = a + 896
	an = *(*int32)(unsafe.Add(b, uint32(am)+8))
	if an < 6 {
		goto F
	}
	if an&2147483519 == 67 {
		goto F
	}
	op = *(*float64)(unsafe.Add(b, uint32(am)))
	if base.B2i32(an != 7)|base.B2i32(base.I32_trunc_sat_f64_u(op) != 0) != 0 {
		ao = am
		goto aG
	}
F:
	ao = a + 880
aG:
	ke = *(*int64)(unsafe.Add(b, uint32(ao)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(ao)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = kf
	goto c
Z:
	N = base.I32_trunc_sat_f64_u(oa)
	goto aa
u:
	jb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = jc
	Fn1554(m, a+5488, a+864, 172672, 1438208)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto ac
v:
	bB = 0
	oc = *(*float64)(unsafe.Add(b, uint32(l3)))
	jf = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if jf == 7 {
		goto aH
	}
	P = bB
aI:
	if P == 0 {
		Q = bB
		goto aJ
	}
	gC = int32(*(*uint16)(unsafe.Add(b, uint32(d+P)+6)))
	Q = gC
aJ:
	if Q == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(b, uint32(d+Q<<2&28)+uint32(_consts[31])))
	if int32(uint32(ai)>>16) != Q {
		goto G
	}
	gD = *(*int32)(unsafe.Add(b, uint32(d+P)+12))
	bC = d + gD
	bD = ai & 65535
	bE = bD << 3
	jg = int64(*(*uint8)(unsafe.Add(b, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = jg
	od = *(*float64)(unsafe.Add(b, uint32(bC+bE+ai&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = od
aK:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c9
	Fn3806(m, a+3232, a+800, 5712, 1438352)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	aj = a + 3232
aL:
	db = *(*int64)(unsafe.Add(b, uint32(aj)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = db
	jj = *(*int64)(unsafe.Add(b, uint32(aj)))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = jj
	if base.I32_wrap_i64(db) != 7 {
		goto aM
	}
	oe = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	if base.I32_trunc_sat_f64_u(oe) == 0 {
		goto h
	}
aM:
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = jl
	Fn3806(m, a+3264, a+784, 86328, 1438424)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if jm != 1 {
		goto aN
	}
	of = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	if base.F64_eq(of, float64(4)) != 0 {
		goto aO
	}
aN:
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = jo
	Fn3806(m, a+5488, a+736, 86328, 1438640)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = dc
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = jp
	if dc != 1 {
		goto aP
	}
	og = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	if base.F64_eq(og, float64(3)) != 0 {
		goto h
	}
aP:
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = jr
	Fn3806(m, a+5488, a+720, 86328, 1438712)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = dd
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = js
	if dd != 1 {
		goto aQ
	}
	oh = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	if base.F64_eq(oh, float64(5)) != 0 {
		goto h
	}
aQ:
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ju
	Fn3806(m, a+5488, a+704, 86328, 1438784)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = de
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = jv
	if de != 1 {
		goto aR
	}
	oi = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	if base.F64_eq(oi, float64(27)) != 0 {
		goto h
	}
aR:
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = jx
	Fn3806(m, a+5488, a+688, 5712, 1438856)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = jz
	aj = a + 3264
	goto aL
ad:
	if c8 == 0 {
		goto f
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = je
	gB = Fn3680(m, a+832)
	b = m.M
	if gB == 0 {
		goto f
	}
	goto v
aH:
	P = base.I32_trunc_sat_f64_u(oc)
	goto aI
G:
	jh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ji
	Fn1554(m, a+5488, a+816, 172672, 1438280)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto aK
H:
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 2
	bF = base.B2i32(di != 7) | base.B2i32(base.I32_trunc_sat_f64_u(e2) != 0)
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(bF)
	if bF != 1 {
		goto f
	}
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = jE
	goto f
h:
	dh = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = 0
	di = dh
	e2 = float64(0)
	goto H
aO:
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = jB
	Fn3806(m, a+5488, a+768, 147208, 1438496)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = df
	Fn3806(m, a+3216, a+752, 96992, 1438568)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = jC
	az = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = az
	if az != 0 {
		oj = *(*float64)(unsafe.Add(b, uint32(a)+3248))
		di = az
		e2 = oj
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = 0
	goto f
ae:
	R = base.I32_trunc_sat_f64_u(ok)
	goto af
w:
	jH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = jI
	Fn1554(m, a+5488, a+672, 172672, 1438928)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto ah
ai:
	bK = base.I32_wrap_i64(dn)
	bL = base.I32_wrap_i64(do)
	if bL&-129 != 67 {
		goto aS
	}
	if bK&-129 == 67 {
		goto aT
	}
aS:
	if bL != bK {
		goto g
	}
	if base.I32_trunc_sat_f64_u(e4) == base.I32_trunc_sat_f64_u(e3) {
		goto x
	}
	goto g
aT:
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = jQ
	gS = Fn3787(m, a+592, a+576)
	b = m.M
	if gS == 0 {
		goto g
	}
	goto x
ay:
	T = base.I32_trunc_sat_f64_u(om)
	goto az
B:
	j2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = j3
	Fn1554(m, a+5488, a+2256, 172672, 1440368)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto aB
C:
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = j7
	Fn3806(m, a+5488, a+2208, 197800, 1440440)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aE
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aE
	oo = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	f = aE
	aa = oo
	goto aD
aC:
	if dB == 0 {
		goto D
	}
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = j5
	g4 = Fn3680(m, a+2224)
	b = m.M
	if g4 == 0 {
		goto D
	}
	goto C
E:
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = f
	ki = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ki
	Fn3806(m, a+5488, a+2192, 172816, 1440584)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aF
	kj = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = km
	Fn2464(m, a+5488, a+2176, a+2160, a+2144)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ko
	dH = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = dH
	dI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dI
	Fn1978(m, a+3184, a+2128, -1202919206)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = kq
	Fn3806(m, a+5488, a+2112, 197576, 1440656)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if kt == 1 {
		bP = a + 3216
		goto aU
	}
	ku = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = kv
	Fn1523(m, a+5488, a+2096)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	bP = a + 5488
aU:
	i = *(*float64)(unsafe.Add(b, uint32(bP)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aV
	}
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aW:
	kw = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if kw == 1 {
		bS = a + 3168
		goto aX
	}
	kx = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ky
	Fn1523(m, a+5472, a+2080)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	bS = a + 5472
aX:
	j = *(*float64)(unsafe.Add(b, uint32(bS)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aY
	}
	bU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aZ:
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = f
	kz = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = kz
	Fn3806(m, a+5488, a+2064, 172816, 1440728)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aH
	kA = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = kD
	Fn2464(m, a+5488, a+2048, a+2032, a+2016)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = kF
	dJ = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = dJ
	dK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dK
	Fn1978(m, a+5488, a+2000, -1202919206)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = dL
	Fn3806(m, a+5488, a+1984, 197576, 1440800)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if kI == 1 {
		bV = a + 3216
		goto a0
	}
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = kK
	Fn1523(m, a+5488, a+1968)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	bV = a + 5488
a0:
	k = *(*float64)(unsafe.Add(b, uint32(bV)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto a1
	}
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
a2:
	kL = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if kL == 1 {
		bY = a + 3168
		goto a3
	}
	kM = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = kN
	Fn1523(m, a+5472, a+1952)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	bY = a + 5472
a3:
	l = *(*float64)(unsafe.Add(b, uint32(bY)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto a4
	}
	b0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
a5:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dO
	Fn3806(m, a+5488, a+1936, 172816, 1440872)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = aK
	kO = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = kP
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aJ
	kQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = kR
	Fn2464(m, a+3056, a+1920, a+1904, a+1888)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dP
	Fn3806(m, a+5488, a+1872, 172816, 1440944)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = aM
	kS = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = kT
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aL
	kU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = kV
	Fn2464(m, a+3040, a+1856, a+1840, a+1824)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = kX
	dR = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = dR
	dS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dS
	Fn1978(m, a+5488, a+1808, -1202919206)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dT
	Fn3806(m, a+5488, a+1792, 197576, 1441016)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	if k0 == 1 {
		b1 = a + 3280
		goto a6
	}
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = k2
	Fn1523(m, a+5488, a+1776)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	b1 = a + 5488
a6:
	n = *(*float64)(unsafe.Add(b, uint32(b1)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto a7
	}
	b3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
a8:
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if k3 == 1 {
		b4 = a + 3232
		goto a9
	}
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = k5
	Fn1523(m, a+5472, a+1760)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	b4 = a + 5472
a9:
	V = bU & bR
	o = *(*float64)(unsafe.Add(b, uint32(b4)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto ba
	}
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
bb:
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	b7 = b6 & b3
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_s(b7)
	if b7 != 0 {
		goto bc
	}
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = k7
	dV = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = dV
	dW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dW
	Fn1978(m, a+5488, a+1744, -1202919206)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dX
	Fn3806(m, a+3152, a+1728, 197576, 1441088)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if k8 == 1 {
		b8 = a + 3184
		goto bd
	}
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = la
	Fn1523(m, a+5488, a+1712)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	b8 = a + 5488
bd:
	p = *(*float64)(unsafe.Add(b, uint32(b8)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto be
	}
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
bf:
	lb = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if lb == 1 {
		cb = a + 3152
		goto bg
	}
	lc = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ld
	Fn1523(m, a+5472, a+1696)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	cb = a + 5472
bg:
	q = *(*float64)(unsafe.Add(b, uint32(cb)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto bh
	}
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bi:
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_s(cd & ca)
bc:
	ap = b0 & bX
	le = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = lf
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = base.F64_convert_i32_s(V)
	if V == 0 {
		goto bj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = base.F64_convert_i32_s(ap)
bj:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aN
	lg = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = lg
	if 1 < uint64(aN+-1) {
		goto bk
	}
	fo = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	fp = float64(0)
	if base.F64_gt(fo, fp)|base.F64_lt(fo, fp) == 1 {
		goto I
	}
j:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aO
	lt = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = lt
	if 1 < uint64(aO+-1) {
		goto bl
	}
	fu = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	fv = float64(0)
	if base.F64_gt(fu, fv)|base.F64_lt(fu, fv) == 1 {
		goto J
	}
k:
	lG = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = lH
	if V == 0 {
		goto d
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	fA = *(*float64)(unsafe.Add(b, uint32(l4)))
	fB = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	if d8 != 1 {
		goto bm
	}
	if d7 != 1 {
		goto d
	}
	if base.F64_ne(fB, fA) != 0 {
		goto d
	}
b:
	ed = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = ed
	ee = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ee
	Fn1978(m, a+5488, a+1424, -1202919206)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ef
	Fn3806(m, a+5488, a+1408, 197576, 1441304)
	b = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = lV
	aq = a + 3232
bn:
	el = *(*int64)(unsafe.Add(b, uint32(aq)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = el
	em = *(*int64)(unsafe.Add(b, uint32(aq)))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = el
	en = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = en
	eo = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eo
	Fn1978(m, a+5488, a+1296, -1202919206)
	b = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ep
	Fn3806(m, a+5488, a+1280, 197504, 1441448)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = me
	mf = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	if mf == 1 {
		cv = a + 3280
		goto bo
	}
	mg = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = mh
	Fn1523(m, a+5488, a+1264)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	cv = a + 5488
bo:
	v = *(*float64)(unsafe.Add(b, uint32(cv)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bp
	}
	cx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bq:
	mi = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if mi == 1 {
		cy = a + 3232
		goto br
	}
	mj = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = mk
	Fn1523(m, a+5472, a+1248)
	b = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	cy = a + 5472
br:
	w = *(*float64)(unsafe.Add(b, uint32(cy)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bs
	}
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bt:
	X = a + 3296
	if cA&cx != 0 {
		h = X
		goto i
	}
	ml = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = mm
	er = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = er
	es = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = es
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = er
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = es
	Fn1978(m, a+5488, a+1232, -1202919206)
	b = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = et
	Fn3806(m, a+5488, a+1216, 197752, 1441520)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if mp == 1 {
		cB = a + 3216
		goto bu
	}
	mq = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = mq
	mr = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = mr
	Fn1523(m, a+5488, a+1200)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	cB = a + 5488
bu:
	x = *(*float64)(unsafe.Add(b, uint32(cB)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto bv
	}
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bw:
	ms = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if ms == 1 {
		cE = a + 3168
		goto bx
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = mu
	Fn1523(m, a+5472, a+1184)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	cE = a + 5472
bx:
	y = *(*float64)(unsafe.Add(b, uint32(cE)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto by
	}
	cG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
bz:
	if cG&cD != 0 {
		h = X
		goto i
	}
	mv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = mw
	Fn3805(m, a+5488, a+1168, 172672, 1442960, 1)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ev
	ex = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ex
	ey = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ey
	mx = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = my
	Fn2471(m, a+5488, a+1152, a+1136)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = mA
	h1 = *(*int32)(unsafe.Add(b, uint32(J)))
	fQ = base.F64_convert_i32_u(h1)
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = fQ
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_add(fQ, float64(-1))
	aP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aP
	mB = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = mC
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aP
	mD = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = mD
	Fn2471(m, a+3120, a+1120, a+1104)
	b = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	mE = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = mG
	mH = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = mN
	Fn556(m, a+2608, l1, a+1088, a+1072, a+1056, a+1040, a+1024)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if 1 < uint64(ez+-1) {
		goto bA
	}
	fR = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) != 1 {
		goto l
	}
	h = X
i:
	mS = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = mT
	h7 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if h7 == 0 {
		goto bB
	}
	mU = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = mX
	ar = a + 960
	as = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	if as < 6 {
		goto K
	}
	if as&2147483519 == 67 {
		goto K
	}
	oq = *(*float64)(unsafe.Add(b, uint32(ar)))
	if base.B2i32(as != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oq) != 0) != 0 {
		at = ar
		goto bC
	}
K:
	at = a + 944
bC:
	mY = *(*int64)(unsafe.Add(b, uint32(at)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(at)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = mZ
	goto c
aF:
	kg = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(l0))) = kh
	goto c
aV:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bQ = 0
		goto bD
	}
	e8 = float64(4.294967296e+09)
	aU = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), e8)), i)
	if base.F64_lt(aU, float64(0)) != 0 {
		goto bE
	}
	e9 = aU
bF:
	bQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e9))
bD:
	bR = bQ
	goto aW
bE:
	e9 = base.F64_add(aU, e8)
	goto bF
aY:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		bT = 0
		goto bG
	}
	fa = float64(4.294967296e+09)
	aV = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), fa)), j)
	if base.F64_lt(aV, float64(0)) != 0 {
		goto bH
	}
	fb = aV
bI:
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fb))
bG:
	bU = bT
	goto aZ
bH:
	fb = base.F64_add(aV, fa)
	goto bI
a1:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bW = 0
		goto bJ
	}
	fc = float64(4.294967296e+09)
	aW = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), fc)), k)
	if base.F64_lt(aW, float64(0)) != 0 {
		goto bK
	}
	fd = aW
bL:
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fd))
bJ:
	bX = bW
	goto a2
bK:
	fd = base.F64_add(aW, fc)
	goto bL
a4:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bZ = 0
		goto bM
	}
	fe = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), fe)), l)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto bN
	}
	ff = aX
bO:
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ff))
bM:
	b0 = bZ
	goto a5
bN:
	ff = base.F64_add(aX, fe)
	goto bO
a7:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		b2 = 0
		goto bP
	}
	fg = float64(4.294967296e+09)
	aY = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), fg)), n)
	if base.F64_lt(aY, float64(0)) != 0 {
		goto bQ
	}
	fh = aY
bR:
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fh))
bP:
	b3 = b2
	goto a8
bQ:
	fh = base.F64_add(aY, fg)
	goto bR
ba:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		b5 = 0
		goto bS
	}
	fi = float64(4.294967296e+09)
	aZ = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), fi)), o)
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto bT
	}
	fj = aZ
bU:
	b5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fj))
bS:
	b6 = b5
	goto bb
bT:
	fj = base.F64_add(aZ, fi)
	goto bU
be:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		b9 = 0
		goto bV
	}
	fk = float64(4.294967296e+09)
	a0 = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), fk)), p)
	if base.F64_lt(a0, float64(0)) != 0 {
		goto bW
	}
	fl = a0
bX:
	b9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fl))
bV:
	ca = b9
	goto bf
bW:
	fl = base.F64_add(a0, fk)
	goto bX
bh:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		cc = 0
		goto bY
	}
	fm = float64(4.294967296e+09)
	a1 = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), fm)), q)
	if base.F64_lt(a1, float64(0)) != 0 {
		goto bZ
	}
	fn = a1
b0:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fn))
bY:
	cd = cc
	goto bi
bZ:
	fn = base.F64_add(a1, fm)
	goto b0
I:
	lj = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = lk
	dZ = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = dZ
	d0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = d0
	Fn1978(m, a+5488, a+1664, -1202919206)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = d1
	Fn3806(m, a+5488, a+1648, 197720, 1441160)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if ln == 1 {
		ce = a + 3232
		goto b1
	}
	lo = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = lp
	Fn1523(m, a+5488, a+1632)
	b = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	ce = a + 5488
b1:
	r = *(*float64)(unsafe.Add(b, uint32(ce)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto b2
	}
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
b3:
	lq = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if lq == 1 {
		ch = a + 3184
		goto b4
	}
	lr = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ls
	Fn1523(m, a+5472, a+1616)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	ch = a + 5472
b4:
	s = *(*float64)(unsafe.Add(b, uint32(ch)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto b5
	}
	cj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
b6:
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_s(cj & cg)
	goto j
bk:
	if aN == 0 {
		goto j
	}
	lh = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = li
	hx = Fn3680(m, a+1680)
	b = m.M
	if hx == 0 {
		goto j
	}
	goto I
b2:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		cf = 0
		goto b7
	}
	fq = float64(4.294967296e+09)
	a2 = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), fq)), r)
	if base.F64_lt(a2, float64(0)) != 0 {
		goto b8
	}
	fr = a2
b9:
	cf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fr))
b7:
	cg = cf
	goto b3
b8:
	fr = base.F64_add(a2, fq)
	goto b9
b5:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		ci = 0
		goto ca
	}
	fs = float64(4.294967296e+09)
	a3 = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), fs)), s)
	if base.F64_lt(a3, float64(0)) != 0 {
		goto cb
	}
	ft = a3
cc:
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ft))
ca:
	cj = ci
	goto b6
cb:
	ft = base.F64_add(a3, fs)
	goto cc
J:
	lw = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = lx
	d3 = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = d3
	d4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = d4
	Fn1978(m, a+5488, a+1584, -1202919206)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = d5
	Fn3806(m, a+5488, a+1568, 197688, 1441232)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = lz
	lA = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if lA == 1 {
		ck = a + 3216
		goto cd
	}
	lB = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = lC
	Fn1523(m, a+5488, a+1552)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	ck = a + 5488
cd:
	t = *(*float64)(unsafe.Add(b, uint32(ck)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto ce
	}
	cm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
cf:
	lD = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if lD == 1 {
		cn = a + 3168
		goto cg
	}
	lE = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = lF
	Fn1523(m, a+5472, a+1536)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	cn = a + 5472
cg:
	u = *(*float64)(unsafe.Add(b, uint32(cn)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto ch
	}
	cp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
ci:
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_s(cp & cm)
	goto k
bl:
	if aO == 0 {
		goto k
	}
	lu = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = lv
	hC = Fn3680(m, a+1600)
	b = m.M
	if hC == 0 {
		goto k
	}
	goto J
ce:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		cl = 0
		goto cj
	}
	fw = float64(4.294967296e+09)
	a4 = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), fw)), t)
	if base.F64_lt(a4, float64(0)) != 0 {
		goto ck
	}
	fx = a4
cl:
	cl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fx))
cj:
	cm = cl
	goto cf
ck:
	fx = base.F64_add(a4, fw)
	goto cl
ch:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		co = 0
		goto cm
	}
	fy = float64(4.294967296e+09)
	a5 = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), fy)), u)
	if base.F64_lt(a5, float64(0)) != 0 {
		goto cn
	}
	fz = a5
co:
	co = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fz))
cm:
	cp = co
	goto ci
cn:
	fz = base.F64_add(a5, fy)
	goto co
m:
	if V != 0 {
		goto cp
	}
	lW = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = lZ
	hN = Fn3804(m, a+1392, a+1376)
	b = m.M
	if hN != 0 {
		goto cq
	}
cp:
	cu = a + 3056
	if ap != 0 {
		W = cu
		goto L
	}
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = l5
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = l8
	hO = Fn3804(m, a+1360, a+1344)
	b = m.M
	if hO == 0 {
		W = cu
		goto L
	}
cq:
	eh = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = eh
	ei = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ei
	Fn1978(m, a+5488, a+1328, -1202919206)
	b = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ej
	Fn3806(m, a+5488, a+1312, 197752, 1441376)
	b = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ma
	W = a + 3216
L:
	mb = *(*int64)(unsafe.Add(b, uint32(W)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(W)))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = mc
	aq = a + 3264
	goto bn
d:
	if ap == 0 {
		goto e
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	fC = *(*float64)(unsafe.Add(b, uint32(l4)))
	fD = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	if ea != 1 {
		goto cr
	}
	if d9 != 1 {
		goto e
	}
	if base.F64_ne(fD, fC) != 0 {
		goto e
	}
	goto b
bm:
	cq = base.I32_wrap_i64(d7)
	cr = base.I32_wrap_i64(d8)
	if cr&-129 != 67 {
		goto cs
	}
	if cq&-129 == 67 {
		goto ct
	}
cs:
	if cr != cq {
		goto d
	}
	if base.I32_trunc_sat_f64_u(fB) != base.I32_trunc_sat_f64_u(fA) {
		goto d
	}
	goto b
ct:
	lI = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = lL
	hH = Fn3787(m, a+1520, a+1504)
	b = m.M
	if hH != 0 {
		goto b
	}
	goto d
e:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	if 1 < uint64(eb+-1) {
		goto cu
	}
	fE = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	fF = float64(0)
	if base.F64_gt(fE, fF)|base.F64_lt(fE, fF) != 1 {
		goto n
	}
	goto b
cr:
	cs = base.I32_wrap_i64(d9)
	ct = base.I32_wrap_i64(ea)
	if ct&-129 != 67 {
		goto cv
	}
	if cs&-129 == 67 {
		goto cw
	}
cv:
	if ct != cs {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fD) != base.I32_trunc_sat_f64_u(fC) {
		goto e
	}
	goto b
cw:
	lM = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = lP
	hI = Fn3787(m, a+1488, a+1472)
	b = m.M
	if hI != 0 {
		goto b
	}
	goto e
n:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if 1 < uint64(ec+-1) {
		goto cx
	}
	fG = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	fH = float64(0)
	if base.F64_gt(fG, fH)|base.F64_lt(fG, fH) == 1 {
		goto b
	}
	goto m
cu:
	if eb == 0 {
		goto n
	}
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = lR
	hJ = Fn3680(m, a+1456)
	b = m.M
	if hJ != 0 {
		goto b
	}
	goto n
cx:
	if ec == 0 {
		goto m
	}
	lS = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = lT
	hK = Fn3680(m, a+1440)
	b = m.M
	if hK == 0 {
		goto m
	}
	goto b
bp:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		cw = 0
		goto cy
	}
	fI = float64(4.294967296e+09)
	a6 = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), fI)), v)
	if base.F64_lt(a6, float64(0)) != 0 {
		goto cz
	}
	fJ = a6
cA:
	cw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fJ))
cy:
	cx = cw
	goto bq
cz:
	fJ = base.F64_add(a6, fI)
	goto cA
bs:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		cz = 0
		goto cB
	}
	fK = float64(4.294967296e+09)
	a7 = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), fK)), w)
	if base.F64_lt(a7, float64(0)) != 0 {
		goto cC
	}
	fL = a7
cD:
	cz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fL))
cB:
	cA = cz
	goto bt
cC:
	fL = base.F64_add(a7, fK)
	goto cD
bv:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		cC = 0
		goto cE
	}
	fM = float64(4.294967296e+09)
	a8 = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), fM)), x)
	if base.F64_lt(a8, float64(0)) != 0 {
		goto cF
	}
	fN = a8
cG:
	cC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fN))
cE:
	cD = cC
	goto bw
cF:
	fN = base.F64_add(a8, fM)
	goto cG
by:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		cF = 0
		goto cH
	}
	fO = float64(4.294967296e+09)
	a9 = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), fO)), y)
	if base.F64_lt(a9, float64(0)) != 0 {
		goto cI
	}
	fP = a9
cJ:
	cF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fP))
cH:
	cG = cF
	goto bz
cI:
	fP = base.F64_add(a9, fO)
	goto cJ
l:
	eA = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = eA
	eB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eB
	Fn1978(m, a+5488, a+992, -1202919206)
	b = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eC
	Fn3806(m, a+5488, a+976, 197752, 1443032)
	b = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = mR
	h = a + 3168
	goto i
bA:
	if ez == 0 {
		goto l
	}
	mO = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = mP
	h4 = Fn3680(m, a+1008)
	b = m.M
	if h4 != 0 {
		h = X
		goto i
	}
	goto l
bB:
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(l0))) = m1
	goto c
as:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		cH = 0
		goto cK
	}
	fT = float64(4.294967296e+09)
	ba = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), fT)), g)
	if base.F64_lt(ba, float64(0)) != 0 {
		goto cL
	}
	fU = ba
cM:
	cH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fU))
cK:
	cI = cH
	goto at
cL:
	fU = base.F64_add(ba, fT)
	goto cM
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		cK = 0
		goto cN
	}
	fV = float64(4.294967296e+09)
	bb = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), fV)), z)
	if base.F64_lt(bb, float64(0)) != 0 {
		goto cO
	}
	fW = bb
cP:
	cK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fW))
cN:
	cL = cK
	goto aw
cO:
	fW = base.F64_add(bb, fV)
	goto cP
A:
	nf = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ng
	Fn533(m, a+3136, a+416)
	b = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ni
	Fn3806(m, a+3120, a+400, 172816, 1440008)
	b = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = nk
	nl = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = nm
	nn = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = no
	Fn2464(m, a+5488, a+384, a+368, a+352)
	b = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(l4))) = nq
	eM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = eM
	eN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eM
	nr = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ns
	il = Fn3804(m, a+336, a+320)
	b = m.M
	if il != 0 {
		goto cQ
	}
	eO = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = eO
	eP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = eP
	nt = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = nu
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eP
	Fn1978(m, a+3088, a+304, -1202919206)
	b = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	nv = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = nv
	nw = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = nw
	Fn3806(m, a+3072, a+288, 197720, 1440080)
	b = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	if nx == 1 {
		cO = a + 3104
		goto cR
	}
	ny = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = nz
	Fn1523(m, a+5488, a+272)
	b = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	cO = a + 5488
cR:
	A = *(*float64)(unsafe.Add(b, uint32(cO)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto cS
	}
	cQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
cT:
	nA = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if nA == 1 {
		cR = a + 3072
		goto cU
	}
	nB = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = nC
	Fn1523(m, a+5472, a+256)
	b = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	cR = a + 5472
cU:
	B = *(*float64)(unsafe.Add(b, uint32(cR)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto cV
	}
	cT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
cW:
	if cT&cQ == 0 {
		goto cX
	}
cQ:
	eQ = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = eQ
	eR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eR
	Fn1978(m, a+5488, a+240, -1202919206)
	b = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eS
	Fn3806(m, a+5488, a+224, 197720, 1440152)
	b = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = nE
cY:
	nH = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = nI
	au = a + 3104
	goto ax
cX:
	eU = 4686025923726671872
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = eU
	eV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eV
	Fn1978(m, a+5488, a+208, -1202919206)
	b = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eW
	Fn3806(m, a+5488, a+192, 197688, 1440224)
	b = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = nG
	goto cY
cS:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		cP = 0
		goto cZ
	}
	fX = float64(4.294967296e+09)
	bc = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), fX)), A)
	if base.F64_lt(bc, float64(0)) != 0 {
		goto c0
	}
	fY = bc
c1:
	cP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fY))
cZ:
	cQ = cP
	goto cT
c0:
	fY = base.F64_add(bc, fX)
	goto c1
cV:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		cS = 0
		goto c2
	}
	fZ = float64(4.294967296e+09)
	bd = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), fZ)), B)
	if base.F64_lt(bd, float64(0)) != 0 {
		goto c3
	}
	f0 = bd
c4:
	cS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f0))
c2:
	cT = cS
	goto cW
c3:
	f0 = base.F64_add(bd, fZ)
	goto c4
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		cV = 0
		goto c5
	}
	f1 = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), f1)), C)
	if base.F64_lt(be, float64(0)) != 0 {
		goto c6
	}
	f2 = be
c7:
	cV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f2))
c5:
	cW = cV
	goto al
c6:
	f2 = base.F64_add(be, f1)
	goto c7
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		cY = 0
		goto c8
	}
	f3 = float64(4.294967296e+09)
	bf = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), f3)), D)
	if base.F64_lt(bf, float64(0)) != 0 {
		goto c9
	}
	f4 = bf
da:
	cY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f4))
c8:
	cZ = cY
	goto ao
c9:
	f4 = base.F64_add(bf, f3)
	goto da
ap:
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(l0))) = n2
	goto c
}
func Fn256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, cg, b, ai, aW, x, y, z, A, Q, S, T, R, W, aj, ak int32
	var al, am, an, ao, ap, aX, ch, ci, D, e, B, aY, E, F, G, H int32
	var cj, aq, J, aZ, ck, ar, a0, L, cl, N, O, cm, cn, Y, P, a1 int32
	var co, Z, a2, cp, as, cq, cr, cs, ct, cu, cv, a3, a4, cw, cx, cy int32
	var cz, cA, cB, a5, n, i, o, k, p, q, j, u, v, f, g, h int32
	var l, r, c, s, at, a6, cC, a7, a8, cD, cE, a9, au, av, X, ba int32
	var cF, cG, bb, cH, bc, cI, bd, be, aa, ab, cJ, cK, ac, bf, cL, ad int32
	var bg, cM, ae, bh, cN, af, bi, cO, cP, cQ, cR, aw, cS, cT, cU, ax int32
	var cV, bj, cW, cX, cY, cZ, bk, ay, c0, az, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, bl, dg, dh, di, dj, dk, dl int32
	var bm, dm, dn, do, dp, bn, bo, aA, bp, bq, dq, aB, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var br, aC, aD, C, w, bs, dI, U, bt, aE, bu, dJ, V, bv, aF, bw float64
	var bx, aG, by, aH, bz, aI, bA, dK, bB, bC, bD, dL, dM, bE, t, d float64
	var aJ, aK, dN, dO, dP, aL, aM, aN, bF, aO, bG, aP, bH, dQ, dR, dS float64
	var dT, dU, bI, bJ, bK, aQ, bL, bM, dV, dW, bN, aR, aS, bO, bP, ag float64
	var bQ, dX, dY, dZ, d0, bR, d1, d2, d3, d4 float64
	var I, bS, d5, d6, d7, d8, bT, d9, ea, eb, ec, bU, ed, ee, ef, eg int64
	var eh, ei, ej, ek, bV, bW, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, bX, ex, ey, ez, eA, eB, bY, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, bZ, b0, b1, eP, eQ, eR, eS, eT, b2, eU int64
	var aT, eV, eW, eX, eY, b3, eZ, e0, e1, e2, b4, e3, e4, e5, e6, b5 int64
	var e7, e8, e9, fa, b6, fb, fc, fd, fe, ff, fg, b7, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, b8, fq, fr, fs, ft, b9, aU, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, ca, fD, cb, fE, fF, fG, fH, cc, ah, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, aV, cd, fW, fX int64
	var fY, fZ, f0, f1, ce, f2, f3, f4, f5, f6, f7, cf, f8, f9, ga int64
	_, _, _, _, _ = cC, cE, cF, c1, c5
	K = 0
	br = float64(0)
	cg = m.G0
	b = cg - 7872
	m.G0 = b
	ai = 33030144
	aW = -1
	x = K
	y = K
	z = K
	A = K
	Q = K
	S = K
	T = K
	R = K
	W = K
	aj = K
	ak = K
	al = K
	am = K
	aC = br
	an = K
	ao = K
	ap = K
	aD = br
	aX = K
G:
	if aW == 1 {
		goto H
	}
	if uint32(ai) <= uint32(b+1408) {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ch-(b+1408)) < 131073 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aD
	Fn1427(m, b+1408)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
p:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = I
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	e = D + l1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4064)))
	C = *(*float64)(unsafe.Add(a, uint32(e)+4056))
	w = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = w
	bS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = base.I64_extend_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bS
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4080)))
	bs = *(*float64)(unsafe.Add(a, uint32(e)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = base.I64_extend_i32_u(aY) & 255
	E = e + 4056
	F = b + 1352
	G = b + 1368
	H = b + 1384
	if B == 1 {
		U = C
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d6
	Fn1523(m, b+1184, b+872)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	U = dI
I:
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	J = W
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
K:
	if aY&255 == 1 {
		V = bs
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d8
	Fn1523(m, b+1168, b+856)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	V = dJ
L:
	if base.F64_lt(base.F64_abs(V), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
	L = R
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	bx = base.F64_convert_i32_s(a0 | aZ)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bx
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+4064)) = uint8(cl)
	*(*float64)(unsafe.Add(a, uint32(e)+4056)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	N = b + 1336
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	O = e + 4064
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	Fn254(m, b+1312, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	Fn255(m, b+1296, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 37
	aG = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = base.I64_extend_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = aG
	P = e + 4568
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	if Y != 1 {
		goto O
	}
	if bT != 1 {
		goto c
	}
	if base.F64_eq(aG, by) != 0 {
		goto j
	}
c:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	aI = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = base.I64_extend_i32_u(as) & 255
	if 1 < uint32((as+-1)&255) {
		goto P
	}
	bA = float64(0)
	if base.F64_gt(aI, bA)|base.F64_lt(aI, bA) == 1 {
		goto q
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = w
	cA = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))) = uint8(cA)
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	Fn3723(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eO
	Fn226(m, b+1040, l1, b+584, b+568)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = 0
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(l3))) = dM
	bZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bZ
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 37
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))))
	bE = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b0
	a5 = 0
	n = e + 6304
	i = b + 1288
	o = e + 6296
	k = l3 + 8
	p = P
	q = O
	j = N
	u = L
	v = J
	f = F
	g = G
	h = H
	l = B
	t = C
	r = E
	c = e
	s = D
	d = w
Q:
	at = a5
	a6 = aX
r:
	switch at {
	case 0:
		goto R
	default:
	}
	if a6 != 0 {
		goto S
	}
	b1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b1
	*(*int64)(unsafe.Add(a, uint32(h))) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = d
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	aK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = base.I64_extend_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = base.I64_extend_i32_u(aa) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = aJ
	if ab != 1 {
		goto T
	}
	if aa&255 != 1 {
		goto e
	}
	if base.F64_ne(aK, aJ) != 0 {
		goto e
	}
b:
	if uint32(ai) <= uint32(b+3664) {
		goto s
	}
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cY-(b+3664)) < 131073 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn1427(m, b+3664)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
s:
	bN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	if bk != 7 {
		goto U
	}
	if base.I32_trunc_sat_f64_u(bN) == 0 {
		goto V
	}
U:
	ay = bk
	aR = bN
t:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = aR
	ca = base.I64_extend_i32_u(ay) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ca
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fD
	Fn258(m, b+3632, l1, b+152)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	if az != 7 {
		ay = az
		aR = aS
		goto t
	}
	if base.I32_trunc_sat_f64_u(aS) != 0 {
		ay = az
		aR = aS
		goto t
	}
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 37
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	bO = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bO
	*(*int64)(unsafe.Add(a, uint32(i))) = cb
u:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = c6 + -1
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ag
	if 1 < uint64(ah+-1) {
		goto W
	}
	bQ = float64(0)
	if base.F64_gt(ag, bQ)|base.F64_lt(ag, bQ) == 1 {
		goto v
	}
m:
	if uint32(ai) <= uint32(b+5728) {
		goto w
	}
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(de-(b+5728)) < 131073 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn1427(m, b+5728)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
w:
	bl = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3840)) = uint8(bl)
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+3832)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+3824)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(c)+3816)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn3723(m, l1)
	a = m.M
	dg = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3856)) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(c)+3848)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*float64)(unsafe.Add(a, uint32(r))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 37
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(l)
	if uint32(l&255) < 3 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn3723(m, l1)
	a = m.M
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 37
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = d
	dY = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dY
	if cd != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ga
	m.G0 = b + 7872
	return
n:
	goto Z
a:
	dp = int32(m.ExcTag)
	f8 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dp == 0 {
		goto aa
	}
	m.ExcPending = 1
ab:
	return
H:
	a5 = 1
	n = x
	i = y
	o = z
	k = A
	p = Q
	q = S
	j = T
	u = R
	v = W
	f = aj
	g = ak
	h = al
	l = am
	t = aC
	r = an
	c = ao
	s = ap
	d = aD
	goto Q
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		aq = 0
		goto ac
	}
	bt = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), bt)), U)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto ad
	}
	bu = aE
ae:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bu))
ac:
	J = aq
	aZ = aq
	goto K
ad:
	bu = base.F64_add(aE, bt)
	goto ae
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	if 9218868437227405311 < base.I64_reinterpret_f64(V)&9223372036854775807 {
		ar = 0
		goto af
	}
	bv = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(V, base.F64_mul(base.F64_trunc(base.F64_mul(V, float64(2.3283064365386963e-10))), bv)), V)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto ag
	}
	bw = aF
ah:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bw))
af:
	a0 = ar
	L = ar
	goto N
ag:
	bw = base.F64_add(aF, bv)
	goto ah
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	aH = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = base.I64_extend_i32_u(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = aH
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	if Z != 1 {
		goto ai
	}
	if bU != 1 {
		goto c
	}
	if base.F64_ne(aH, bz) != 0 {
		goto c
	}
	goto l
O:
	a1 = base.I32_wrap_i64(bT)
	if Y&127 != 67 {
		goto aj
	}
	if a1&-129 == 67 {
		goto ak
	}
aj:
	if Y != a1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aG) == base.I32_trunc_sat_f64_u(by) {
		goto j
	}
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ec
	co = Fn3787(m, b+840, b+824)
	a = m.M
	if co == 0 {
		goto c
	}
	goto j
ai:
	a2 = base.I32_wrap_i64(bU)
	if Z&127 != 67 {
		goto al
	}
	if a2&-129 == 67 {
		goto am
	}
al:
	if Z != a2 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aH) != base.I32_trunc_sat_f64_u(bz) {
		goto c
	}
	goto l
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eg
	cp = Fn3787(m, b+808, b+792)
	a = m.M
	if cp != 0 {
		goto l
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ek
	Fn3806(m, b+1152, b+760, 172368, 1666592)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bW
	cs = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	switch cs + -11 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	et = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eu
	Fn3806(m, b+1104, b+712, 90144, 1666664)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ew
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = 0
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bX
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if ex != bX {
		goto ap
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	bB = float64(0)
	a3 = base.F64_gt(dK, bB)
	if a3 != 0 {
		goto aq
	}
	bC = bB
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bC
	if a3 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eK
	Fn652(m, b+1056, l1, b+616, b+600)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto k
P:
	if as&255 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ei
	cq = Fn3680(m, b+776)
	a = m.M
	if cq == 0 {
		goto k
	}
	goto q
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eq
	Fn2205(m, b+1120, b+744)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = es
	goto y
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	el = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = em
	Fn2129(m, b+1136, b+728)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eo
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = w
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bY
	dL = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	Fn251(m, b+1088, l1, b+664, b+648)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eG
	Fn2488(m, b+1072, b+632)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto A
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eB
	a4 = Fn3800(m, b+696, b+680)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	if a4 == -1 {
		goto as
	}
	bD = float64(0)
at:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bD
	if a4 != -1 {
		goto A
	}
	goto z
aq:
	bC = float64(1)
	goto ar
as:
	bD = float64(1)
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn252(m, b+1008, l1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d
	bP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = bP
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bP
	*(*int64)(unsafe.Add(a, uint32(i))) = cc
	goto u
R:
	cC = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[62]))
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, _consts[62])) = a8
	cD = *(*int32)(unsafe.Add(a, _consts[69]))
	if a7 < cD {
		bc = a8
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	cE = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[62]))
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	if a9 <= au {
		ba = au
		goto av
	}
	av = au
aw:
	if av != 0 {
		goto ax
	}
	X = 8
ay:
	if X < a9 {
		av = X
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = X
	ba = X
av:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[70]))
	bb = Fn1423(m, cG, ba*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = bb
	if bb != 0 {
		goto az
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cI = *(*int32)(unsafe.Add(a, _consts[70]))
	bd = cI + bc*164 + -164
	be = b + 892
	if be == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	at = 1
	a6 = 0
	goto r
az:
	cH = *(*int32)(unsafe.Add(a, _consts[62]))
	bc = cH
	goto B
ax:
	X = av << 1
	goto ay
aA:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto au
S:
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fF
	fG = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fG
	fH = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fH
	Fn253(m, b+960, l1, b+552, b+536)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	at = 0
	goto r
e:
	*(*int64)(unsafe.Add(a, uint32(g))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = d
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	if cK != 7 {
		goto aB
	}
	dN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if base.I32_trunc_sat_f64_u(dN) == 0 {
		goto b
	}
aB:
	eT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eT
	b2 = 37
	*(*int64)(unsafe.Add(a, uint32(g))) = b2
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eU
	*(*int64)(unsafe.Add(a, uint32(g))) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = d
	dO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dO
	dP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dP
	aL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aL
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aT
	aM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = base.I64_extend_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = aM
	if aT != 1 {
		goto aC
	}
	if ac != 1 {
		goto i
	}
	if base.F64_eq(aL, aM) != 0 {
		goto o
	}
i:
	aN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = base.I64_extend_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = aN
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if b3 != 1 {
		goto aD
	}
	if ad != 1 {
		goto f
	}
	if base.F64_ne(bF, aN) != 0 {
		goto f
	}
d:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(j))) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	dR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fg
	Fn3806(m, b+1264, b+328, 91560, 1666736)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if cR != 7 {
		goto C
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.I32_trunc_sat_f64_u(dS) != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = 4607182418800017408
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(l3))) = dT
	b7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = b7
	*(*int64)(unsafe.Add(a, uint32(k))) = b7
C:
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fh
	*(*int64)(unsafe.Add(a, uint32(j))) = 37
	dU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	bI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = bI
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = dU
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = base.I64_extend_i32_u(aw)
	if uint32(aw) < 3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn3723(m, l1)
	a = m.M
aE:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = 0
	cS = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(cS)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fp
	Fn257(m, b+992, l1, b+312, b+296, b+280, b+264)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(b8+-1) {
		goto aF
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto D
	}
	goto b
T:
	if ab&127 != 67 {
		goto aG
	}
	if aa&127 == 67 {
		goto aH
	}
aG:
	if ab != aa&255 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aK) != base.I32_trunc_sat_f64_u(aJ) {
		goto e
	}
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eS
	cJ = Fn3787(m, b+520, b+504)
	a = m.M
	if cJ != 0 {
		goto b
	}
	goto e
aC:
	bf = base.I32_wrap_i64(aT)
	if bf&127 != 67 {
		goto aI
	}
	if ac&127 == 67 {
		goto aJ
	}
aI:
	if bf != ac {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aL) != base.I32_trunc_sat_f64_u(aM) {
		goto i
	}
	goto o
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eY
	cL = Fn3787(m, b+488, b+472)
	a = m.M
	if cL != 0 {
		goto o
	}
	goto i
aK:
	aU = 37
	*(*int64)(unsafe.Add(a, uint32(f))) = aU
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fu
	*(*int64)(unsafe.Add(a, uint32(j))) = aU
	dV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	dW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = dW
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aU
	if uint32(bj) < 3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn3723(m, l1)
	a = m.M
aL:
	cW = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fC
	Fn257(m, b+976, l1, b+216, b+200, b+184, b+168)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = d
	aO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = base.I64_extend_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = aO
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if b4 != 1 {
		goto aM
	}
	if ae != 1 {
		goto g
	}
	if base.F64_ne(bG, aO) != 0 {
		goto g
	}
	goto d
aD:
	bg = base.I32_wrap_i64(b3)
	if bg&-129 != 67 {
		goto aN
	}
	if ad&127 == 67 {
		goto aO
	}
aN:
	if bg != ad {
		goto f
	}
	if base.I32_trunc_sat_f64_u(bF) != base.I32_trunc_sat_f64_u(aN) {
		goto f
	}
	goto d
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e2
	cM = Fn3787(m, b+456, b+440)
	a = m.M
	if cM != 0 {
		goto d
	}
	goto f
g:
	aP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = base.I64_extend_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = aP
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if b5 != 1 {
		goto aP
	}
	if af != 1 {
		goto h
	}
	if base.F64_ne(bH, aP) != 0 {
		goto h
	}
	goto d
aM:
	bh = base.I32_wrap_i64(b4)
	if bh&-129 != 67 {
		goto aQ
	}
	if ae&127 == 67 {
		goto aR
	}
aQ:
	if bh != ae {
		goto g
	}
	if base.I32_trunc_sat_f64_u(bG) != base.I32_trunc_sat_f64_u(aO) {
		goto g
	}
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e6
	cN = Fn3787(m, b+424, b+408)
	a = m.M
	if cN != 0 {
		goto d
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b6
	dQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	cP = Fn3804(m, b+360, b+344)
	a = m.M
	if cP == 0 {
		goto aK
	}
	goto d
aP:
	bi = base.I32_wrap_i64(b5)
	if bi&-129 != 67 {
		goto aS
	}
	if af&127 == 67 {
		goto aT
	}
aS:
	if bi != af {
		goto h
	}
	if base.I32_trunc_sat_f64_u(bH) != base.I32_trunc_sat_f64_u(aP) {
		goto h
	}
	goto d
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fa
	cO = Fn3787(m, b+392, b+376)
	a = m.M
	if cO != 0 {
		goto d
	}
	goto h
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = base.I64_extend_i32_u(ax) & 255
	if 1 < uint32((ax+-1)&255) {
		goto aU
	}
	bL = float64(0)
	if base.F64_gt(aQ, bL)|base.F64_lt(aQ, bL) == 1 {
		goto E
	}
	goto b
aF:
	if b8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fr
	cU = Fn3680(m, b+248)
	a = m.M
	if cU == 0 {
		goto b
	}
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d
	bM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = bM
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bM
	*(*int64)(unsafe.Add(a, uint32(i))) = b9
	goto u
aU:
	if ax&255 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ft
	cV = Fn3680(m, b+232)
	a = m.M
	if cV == 0 {
		goto b
	}
	goto E
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fL
	Fn3806(m, b+1376, b+120, 184432, 1666808)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	if c9 != 1 {
		goto aV
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fN
aW:
	dX = *(*float64)(unsafe.Add(a, uint32(b)+944))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fR
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_add(dX, float64(1))
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if db != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto x
W:
	if ah == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fJ
	c7 = Fn3680(m, b+136)
	a = m.M
	if c7 == 0 {
		goto m
	}
	goto v
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fP
	Fn1514(m, b+944, b+104)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fV
	Fn1559(m, b+1328, b+88, 184432, b+72, 1666880, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto m
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fZ
	Fn1559(m, b+928, b+56, 85736, b+40, 1666952, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 37
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = d
	dZ = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dZ
	if ce != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto x
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f5
	Fn1559(m, b+912, b+24, 85744, b+8, 1667024, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f7
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 37
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	if dl != 7 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 2
	d0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	bm = base.I32_trunc_sat_f64_u(d0)
	if bm != 0 {
		goto aZ
	}
	bR = float64(1)
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = bR
	if bm != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = d
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = cf
	*(*int64)(unsafe.Add(a, uint32(g))) = 37
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	dm = 7
	*(*uint8)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(d1))+uint32(_consts[51]))) = uint8(dm)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	Fn3723(m, base.I32_trunc_sat_f64_u(d2))
	a = m.M
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = uint8(dn)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	Fn972(m, b+896, l1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto n
aZ:
	bR = float64(0)
	goto a0
aa:
	bn = int32(f8)
	m.G0 = b
	bo = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = b + 892
	bq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bq == 0 {
		goto F
	}
	if bp == 0 {
		goto F
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dq == bp {
		goto a1
	}
	aB = 0
a2:
	if aB != 0 {
		d3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
		dr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
		ds = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
		dt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
		d4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
		du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))))
		dv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
		dw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
		dx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
		dy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
		dz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
		dA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
		dB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		dC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		dD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		dE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		dF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		aW = aB
		x = dF
		y = dG
		z = dE
		A = dD
		Q = dC
		S = dB
		T = dA
		R = dz
		W = dy
		aj = dx
		ak = dw
		al = dv
		am = du
		aC = d4
		an = dt
		ao = ds
		ap = dr
		aD = d3
		aX = bo
		goto G
	}
	Fn21(m, aA, bo)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	aB = bq
	goto a2
}
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bN, b, bO, bP, K, L, p, k, bQ, bR, bS, bT, f, bU, l, N int32
	var O, bV, P, bW, Q, R, bX, q, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, r, S, T, b8, b9, ca, cb, U, cc, V, s, e, cd, ce int32
	var cf, W, X, cg, ch, Y, Z, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, t, cs, ct, u, cu, cv, v, cw, cx, w, cy, cz, x, cA, cB int32
	var cC, aa, ab, ac, cD, n, cE, cF, cG, cH, cI, ad, cJ, o, cK, y int32
	var cL, cM, z, cN, cO, cP, cQ, ae, cR, af, cS, cT, cU, cV, cW, cX int32
	var c, ag, ah, cY, cZ, c0, c1, c2, c3, ai, c4, c5, c6, c7, aj, ak int64
	var al, c8, c9, da, db, am, dc, dd, an, ao, de, df, dg, ap, dh, di int64
	var dj, dk, dl, dm, dn, aq, do, ar, as, dp, dq, dr, ds, at, h, dt int64
	var du, dv, A, dw, dx, dy, au, av, aw, dz, ax, dA, dB, ay, az, aA int64
	var dC, dD, dE, dF, dG, aB, aC, dH, dI, aD, aE, aF, dJ, dK, dL, dM int64
	var aG, dN, B, dO, dP, dQ, i, dR, dS, dT, dU, dV, dW, C, dX, dY int64
	var dZ, aH, d0, d1, aI, d2, d3, aJ, aK, d4, d5, aL, d6, d7, aM, d8 int64
	var d9, aN, ea, eb, aO, aP, ec, ed, D, ee, ef, eg, aQ, eh, ei, aR int64
	var ej, ek, aS, aT, el, em, aU, en, aV, aW, eo, ep, eq, er, es, et int64
	var aX, aY, eu, ev, ew, ex, aZ, a0, a1, a2, a3, ey, ez, eA, eB, E int64
	var eC, eD, eE, eF, eG, a4, eH, j, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var a5, eQ, a6, eR, eS, F, G, eT, H, eU, eV, eW, eX, a7, a8, eY int64
	var eZ, e0, e1, e2, e3, a9, ba, e4, e5, bb, e6, bc, e7, e8, bd, e9 int64
	var fa, be, bf, fb, fc, I, fd, fe, bg, d, ff, fg, fh, fi, fj, bh int64
	var g, bi, bj, fk, fl int64
	var fm, J, bk, bl, bm, bn, fn, fo, bo, bp, bq, fp, br, bs, fq, bt float64
	var bu, bv, bw, bx, by, bz, fr, fs, ft, fu, bA, bB, bC, bD, fv, fw float64
	var fx, fy, bE, bF, bG, bH, bI, bJ, bK, bL, fz, fA, bM float64
	bN = m.G0
	b = bN - 4176
	m.G0 = b
	if 33030144 <= uint32(b+2128) {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bO-(b+2128)) < 131073 {
		goto t
	}
	Fn1427(m, b+2128)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[6]))))
	p = K * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	if uint32(bQ) <= uint32(k) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7]))) = k + L
	bR = *(*int32)(unsafe.Add(a, _consts[9]))
	bS = 37
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(k)>>4)))) = uint8(bS)
	f = k
H:
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bU+f))) = l1
	l = f + 32
	N = 0
I:
	O = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	P = bV + l
	*(*uint8)(unsafe.Add(a, uint32(P+-16))) = uint8(O)
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(P+-24))) = ag
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = bW + l
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(Q+-8))) = ag
	R = N + 2
	if 2 != R {
		l = l + 32
		N = R
		goto I
	}
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bX+f)+4)) = 2
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if ah != 7 {
		goto J
	}
	fm = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(fm) == 0 {
		goto b
	}
J:
	q = base.I32_wrap_i64(ah)
	if q != 33 {
		goto K
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cZ
	Fn1896(m, b+1904, b+1360)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c1
	bY = Fn3786(m, b+1344, 26712, 6)
	a = m.M
	J = base.F64_convert_i32_s(bY)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = J
	if base.F64_eq(J, float64(0)) != 0 {
		goto b
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c3
	Fn3806(m, b+2112, b+1328, 88288, 1359440)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(ai+-1) {
		goto M
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto u
	}
b:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cU == 0 {
		goto N
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fj
O:
	m.G0 = b + 4176
	return
a:
	return
G:
	bT = Fn3696(m, L, 37)
	a = m.M
	f = bT
	goto H
v:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = g
	bi = 4685413220872093696
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1509(m, b+1856, b+64, b+48, b+32, b+16)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b))) = fl
	Fn3692(m, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn3694(m, 42, 85048)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	J = base.F64_convert_i32_u(base.B2i32(2 < uint32(q&-5)) & base.B2i32(q&-129 != 67))
	goto L
u:
	c6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c7
	Fn3806(m, b+1888, b+1296, 88288, 1359512)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aj
	Fn3806(m, b+2096, b+1280, 88304, 1359584)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(al+-1) {
		goto Q
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto f
	}
g:
	dc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dd
	Fn3806(m, b+1888, b+1232, 88288, 1359728)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = an
	Fn3806(m, b+2064, b+1216, 88304, 1359800)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if de != 1 {
		goto b
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_ne(fo, float64(2)) != 0 {
		goto b
	}
w:
	df = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dg
	Fn3806(m, b+1888, b+1200, 88288, 1359872)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ap
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dh
	r = base.I32_wrap_i64(ap)
	if r != 33 {
		goto R
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dj
	Fn1896(m, b+1872, b+1184)
	a = m.M
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dl
	S = Fn3786(m, b+1168, 26712, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	if S != 0 {
		goto S
	}
	bo = float64(1)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = bo
	if S != 0 {
		goto x
	}
	goto v
M:
	if ai == 0 {
		goto b
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c5
	b0 = Fn3680(m, b+1312)
	a = m.M
	if b0 == 0 {
		goto b
	}
	goto u
f:
	da = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = db
	Fn3806(m, b+2080, b+1248, 87736, 1359656)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if am == 0 {
		goto w
	}
	if am != 7 {
		goto g
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if base.I32_trunc_sat_f64_u(fn) == 0 {
		goto w
	}
	goto g
Q:
	if al == 0 {
		goto f
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c9
	b3 = Fn3680(m, b+1264)
	a = m.M
	if b3 != 0 {
		goto g
	}
	goto f
x:
	dm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dn
	Fn3806(m, b+1888, b+1152, 88288, 1359944)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aq
	do = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = do
	if base.I32_wrap_i64(aq) == 0 {
		goto P
	}
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = as
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = as
	Fn1559(m, b+1888, b+1136, 88304, b+1120, 1360016, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ds
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[17]))
	U = Fn3674(m, ca, 6)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	V = U + cc
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 233
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(U)
	at = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = at
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = h
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	e = s + f
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dv
	Fn36(m, b+2048, b+1104, cd, b+1088, b+1072, b+1056)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = A
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dw
	if 1 < uint64(A+-1) {
		goto U
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		goto h
	}
y:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(W)
	X = s + W
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[92]))))
	fp = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[93])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = au
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dz
	Fn2471(m, b+1728, b+1024, b+1008)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(ax+-1) {
		goto V
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto i
	}
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	T = base.B2i32(uint32(r&-5) < 3) | base.B2i32(r&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(T)
	if T != 0 {
		goto v
	}
	goto x
S:
	bo = float64(0)
	goto T
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4648066659167240192
	goto y
U:
	if A == 0 {
		goto h
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dy
	cf = Fn3680(m, b+1040)
	a = m.M
	if cf != 0 {
		goto y
	}
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(Y)
	Z = s + Y
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[92]))))
	fq = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[93])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = fq
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = az
	aA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ay
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aA
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dE
	Fn2466(m, b+1888, b+976, b+960, b+944)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dG
	Fn3806(m, b+1888, b+928, 88008, 1360088)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aC
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l6))) = aC
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dI
	Fn3806(m, b+1888, b+912, 145496, 1360160)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aE
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l4))) = aE
	cl = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cl)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	Fn3723(m, f)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(aF+-1) {
		goto W
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto z
	}
j:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = B
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dO
	if 1 < uint64(B+-1) {
		goto X
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto A
	}
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = C
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dX
	if 1 < uint64(C+-1) {
		goto Y
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto B
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	fu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = base.I64_extend_i32_u(v) & 255
	if 1 < uint32((v+-1)&255) {
		goto Z
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto l
	}
c:
	cC = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(cC)
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a0
	Fn3723(m, f)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.B2i32(a1 == a0) == 0 {
		goto aa
	}
	bG = float64(0)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = bG
ac:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = E
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eC
	if 1 < uint64(E+-1) {
		goto ad
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto C
	}
d:
	fd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fe
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[17]))
	ae = Fn3674(m, cP, 6)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	af = ae + cR
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ + 1179
	bg = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bg
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(ae)
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	ff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	Fn488(m, b+1888, cS, b+176, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
V:
	if ax == 0 {
		goto i
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dB
	ch = Fn3680(m, b+992)
	a = m.M
	if ch != 0 {
		goto b
	}
	goto i
z:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dM
	Fn3806(m, b+1888, b+880, 86328, 1360232)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aG
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	if base.I32_wrap_i64(aG) == 1 {
		goto ae
	}
	bv = float64(0)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = bv
	goto j
W:
	if aF == 0 {
		goto j
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dK
	cm = Fn3680(m, b+896)
	a = m.M
	if cm == 0 {
		goto j
	}
	goto z
ae:
	bv = float64(1)
	goto af
A:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = i
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dU
	Fn36(m, b+2016, b+848, cp, b+832, b+816, b+800)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dW
	goto k
X:
	if B == 0 {
		goto k
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dQ
	co = Fn3680(m, b+864)
	a = m.M
	if co == 0 {
		goto k
	}
	goto A
B:
	t = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if t < 6 {
		goto m
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fr) == 0) != 0 {
		goto m
	}
	if t|128 == 195 {
		goto m
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aH
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d1
	aI = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aH
	Fn1765(m, b+1984, b+768, b+752)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
ag:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aJ
	aK = 4685058353494228992
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aJ
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d5
	Fn1710(m, b+1968, b+736, b+720)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if u < 6 {
		goto n
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fs) == 0) != 0 {
		goto n
	}
	if u|128 == 195 {
		goto n
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aL
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d7
	aM = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
	Fn1765(m, b+1952, b+704, b+688)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
ah:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aN
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eb
	aO = 4685059727883763712
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aN
	Fn1710(m, b+1936, b+672, b+656)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ft
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aP)
	if uint32(base.I32_wrap_i64(aP)) < 3 {
		goto e
	}
	Fn3723(m, f)
	a = m.M
	goto e
Y:
	if C == 0 {
		goto e
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dZ
	cr = Fn3680(m, b+784)
	a = m.M
	if cr == 0 {
		goto e
	}
	goto B
m:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d3
	goto ag
n:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d9
	goto ah
l:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = D
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ee
	if 1 < uint64(D+-1) {
		goto ai
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto D
	}
	goto c
Z:
	if v&255 == 0 {
		goto l
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ed
	cw = Fn3680(m, b+640)
	a = m.M
	if cw != 0 {
		goto c
	}
	goto l
D:
	w = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if w < 6 {
		goto o
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fv) == 0) != 0 {
		goto o
	}
	if w|128 == 195 {
		goto o
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aQ
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	aR = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	Fn1765(m, b+2000, b+608, b+592)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
aj:
	aS = 4685417893796511744
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	el = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = em
	Fn1710(m, b+1888, b+576, b+560)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aU
	en = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = en
	x = base.I32_wrap_i64(aU)
	if x < 6 {
		goto p
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fw) == 0) != 0 {
		goto p
	}
	if x|128 == 195 {
		goto p
	}
	aV = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aW
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	Fn1765(m, b+1888, b+544, b+528)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = er
ak:
	aX = 4685419543063953408
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aY
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aY
	Fn1710(m, b+1888, b+512, b+496)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ex
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = fx
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aZ)
	if uint32(base.I32_wrap_i64(aZ)) < 3 {
		goto c
	}
	Fn3723(m, f)
	a = m.M
	goto c
ai:
	if D == 0 {
		goto c
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eg
	cx = Fn3680(m, b+624)
	a = m.M
	if cx == 0 {
		goto c
	}
	goto D
o:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ek
	goto aj
p:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = et
	goto ak
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	fy = *(*float64)(unsafe.Add(a, uint32(l6)))
	aa = base.B2i32(a1 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(fy) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aa)
	if aa != 1 {
		goto ac
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l4)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bF = *(*float64)(unsafe.Add(a, uint32(l6)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a3 != 1 {
		goto al
	}
	n = base.B2i32(a2 != 1) | base.F64_ne(bE, bF)
q:
	bG = base.F64_convert_i32_u(n)
	goto ab
al:
	ab = base.I32_wrap_i64(a2)
	ac = base.I32_wrap_i64(a3)
	if ac&-129 != 67 {
		goto am
	}
	if ab&-129 == 67 {
		ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = ey
		ez = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = ez
		eA = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = eA
		eB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = eB
		cD = Fn3787(m, b+480, b+464)
		a = m.M
		n = base.B2i32(cD == 0)
		goto q
	}
am:
	if ac != ab {
		n = 1
		goto q
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(bE) != base.I32_trunc_sat_f64_u(bF))
	goto q
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	eF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eG
	Fn3806(m, b+1888, b+432, 86328, 1360304)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a4
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eH
	if base.I32_wrap_i64(a4) != 1 {
		goto an
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	eK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eL
	Fn36(m, b+1888, b+384, cG, b+368, b+352, b+336)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eN
	o = b + 2048
E:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eT
	H = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = H
	eU = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eV
	if 1 < uint64(H+-1) {
		goto ao
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto F
	}
	goto d
ad:
	if E == 0 {
		goto d
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eE
	cE = Fn3680(m, b+448)
	a = m.M
	if cE == 0 {
		goto d
	}
	goto C
an:
	eO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eP
	Fn3806(m, b+1888, b+416, 368, 1360376)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a5
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	a6 = a5 & 4294967167
	if a6 == 67 {
		goto ap
	}
	bJ = float64(0)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = bJ
	ad = b + 1952
	if a6 != 67 {
		o = ad
		goto E
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eS
	Fn3806(m, b+1888, b+400, 368, 1360448)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = F
	o = ad
	goto E
ap:
	bJ = float64(1)
	goto aq
F:
	y = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if y < 6 {
		goto r
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fz) == 0) != 0 {
		goto r
	}
	if y|128 == 195 {
		goto r
	}
	a7 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a8
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn1765(m, b+1888, b+304, b+288)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e1
ar:
	a9 = 4685419817941860352
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn1710(m, b+1888, b+272, b+256)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bb
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e6
	z = base.I32_wrap_i64(bb)
	if z < 6 {
		goto s
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fA) == 0) != 0 {
		goto s
	}
	if z|128 == 195 {
		goto s
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bc
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e8
	bd = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	Fn1765(m, b+1920, b+240, b+224)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
as:
	be = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bf
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	Fn1710(m, b+1888, b+208, b+192)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	I = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bM
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto at
	}
	Fn3723(m, f)
	a = m.M
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bM
	goto d
ao:
	if H == 0 {
		goto d
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eX
	cK = Fn3680(m, b+320)
	a = m.M
	if cK == 0 {
		goto d
	}
	goto F
r:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e3
	goto ar
s:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fa
	goto as
N:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto O
}
func Fn1378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var dp, b, dq, dr, ds, B, dt, du, dv, dw, dx, R, dy, aE, dz, dA int32
	var dB, dC, g, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, w, c, F, aF, dV, G, aG, dW, H, aH, dX int32
	var dY, dZ, d0, d1, d2, aI, d3, aJ, h, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, aK, i, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, j, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, aL, aM, e2, aN, aO, k, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, aP, r, aQ, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, S, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, aR, fO, fP, fQ, aS, fR, aT, fS, fT, T, fU, fV, U, fW, fX int32
	var V, W, X, fY, fZ, f0, Y, f1, f2, Z, f3, f4, f5, aa, f6, f7 int32
	var l, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, ab, gq, gr, gs, gt, aU, gu, aV, aW, aX, gv, aY, aZ, gw int32
	var gx, gy, gz, a0, C, gA, a1, gB, gC, gD, gE, gF, a2, gG, a3, a4 int32
	var a5, gH, a6, a7, a8, a9, ba, bb, gI, bc, bd, n, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, o, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, p, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ int32
	var d, hR, hS, hT, hU, hV, hW, be, hX, hY, ac, hZ, h0, h1, h2, bf int64
	var h3, h4, bg, h5, bh, I, h6, h7, h8, h9, bi, bj, ia, ib, ic, id int64
	var ad, ie, ig, ih, ii, ij, bk, ik, il, ae, im, in, io, ip, iq, bl int64
	var ir, is, it, iu, bm, iv, iw, ix, iy, bn, iz, iA, iB, bo, iC, iD int64
	var iE, bp, iF, iG, iH, bq, iI, iJ, iK, br, iL, iM, iN, iO, iP, iQ int64
	var af, iR, iS, iT, iU, bs, iV, iW, bt, bu, iX, iY, iZ, i0, i1, i2 int64
	var ag, bv, bw, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf int64
	var jg, jh, ji, jj, jk, ah, bx, by, jl, jm, jn, jo, jp, jq, jr, js int64
	var jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, ai, bz, bA, jF int64
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV int64
	var jW, J, bB, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int64
	var bC, bD, ka, kb, kc, kd, bE, ke, kf, kg, bF, kh, ki, kj, bG, kk int64
	var kl, km, bH, kn, ko, kp, bI, kq, kr, ks, D, kt, ku, kv, kw, kx int64
	var ky, bJ, bK, kz, kA, kB, kC, kD, kE, bL, bM, kF, kG, kH, kI, bN int64
	var bO, kJ, kK, bP, K, kL, kM, kN, bQ, kO, kP, L, kQ, kR, kS, kT int64
	var bR, kU, kV, kW, kX, kY, bS, q, kZ, k0, k1, bT, k2, k3, k4, k5 int64
	var k6, k7, k8, k9, bU, la, lb, bV, lc, ld, bW, bX, le, lf, bY, lg int64
	var lh, bZ, li, lj, b0, lk, ll, b1, lm, ln, lo, lp, lq, lr, b2, ls int64
	var lt, lu, lv, N, b3, lw, lx, ly, lz, b4, lA, lB, b5, lC, lD, b6 int64
	var b7, lE, lF, b8, lG, b9, ca, lH, lI, lJ, lK, lL, lM, cb, cc, lN int64
	var lO, aj, lP, cd, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l8, l9 int64
	var ma, mb, ce, cf, mc, md, me, mf, mg, mh, cg, ch, mi, mj, mk, ml int64
	var O, mm, mn, mo, mp, mq, ci, mr, cj, ck, ms, mt, mu, mv, mw, mx int64
	var cl, cm, my, mz, cn, co, f, cp, mA, mB, mC, mD, cq, mE, mF, mG int64
	var mH, mI, mJ, mK, mL, mM, mN, mO, P, cr, mP, mQ, mR, mS, mT, mU int64
	var mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, cs, ct, m6, m7, m8 int64
	var m9, na, nb, nc, nd, ne, cu, nf, ng, nh, ni, nj, nk, nl, ak, nm int64
	var nn, no, cv, cw, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA int64
	var al, cx, cy, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN int64
	var nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, cz, nZ, n0, n1, am int64
	var n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh int64
	var oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow int64
	var cA, an, ao, ap, cB, cC, cD, x, cE, ox, cF, cG, cH, cI, e, aq float64
	var cJ, ar, cK, as, cL, oy, oz, oA, oB, oC, cM, y, cN, cO, cP, oD float64
	var cQ, oE, cR, at, cS, oF, s, cT, au, cU, cV, oG, oH, cW, av, oI float64
	var oJ, oK, oL, oM, aw, oN, oO, cX, cY, oP, cZ, c0, oQ, oR, c1, c2 float64
	var c3, c4, oS, oT, oU, oV, oW, Q, oX, oY, c5, z, c6, ax, c7, oZ float64
	var t, c8, ay, c9, o0, o1, da, A, db, az, dc, o2, u, dd, aA, de float64
	var df, E, dg, aB, dh, o3, v, di, aC, dj, dk, dl, o4, dm, dn, aD float64
	var do float64
	dp = m.G0
	b = dp - 8352
	m.G0 = b
	if 33030144 <= uint32(b+4192) {
		goto x
	}
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dq-(b+4192)) < 131073 {
		goto x
	}
	Fn1427(m, b+4192)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
x:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = d
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hS
	Fn1377(m, b+4160, l1, b+3152)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if B != 33 {
		goto aa
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hU
	Fn1896(m, b+3920, b+3136)
	a = m.M
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hW
	dt = Fn3786(m, b+3120, 26696, 8)
	a = m.M
	an = base.F64_convert_i32_s(dt)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = an
	if base.F64_eq(an, float64(0)) != 0 {
		goto ac
	}
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = be
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hY
	Fn3806(m, b+6288, b+240, 376, 1361096)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ac
	ao = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ao
	if 1 < uint64(ac+-1) {
		goto ad
	}
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto y
	}
	x = ap
k:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = x
	cE = float64(0)
	if base.F64_gt(x, cE)|base.F64_lt(x, cE) != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4607182418800017408
b:
	do = *(*float64)(unsafe.Add(a, uint32(l4)))
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if am&-129 != 67 {
		goto z
	}
	p = base.I32_trunc_sat_f64_u(do)
	hu = *(*int32)(unsafe.Add(a, _consts[106]))
	if hu != p {
		goto ae
	}
	hv = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = hv
ae:
	hw = *(*int32)(unsafe.Add(a, _consts[108]))
	if hw != p {
		goto af
	}
	hx = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = hx
af:
	hy = *(*int32)(unsafe.Add(a, _consts[110]))
	if hy != p {
		goto ag
	}
	hz = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = hz
ag:
	hA = *(*int32)(unsafe.Add(a, _consts[112]))
	if hA != p {
		goto ah
	}
	hB = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = hB
ah:
	hC = *(*int32)(unsafe.Add(a, _consts[114]))
	if hC != p {
		goto ai
	}
	hD = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = hD
ai:
	hE = *(*int32)(unsafe.Add(a, _consts[116]))
	if hE != p {
		goto aj
	}
	hF = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = hF
aj:
	hG = *(*int32)(unsafe.Add(a, _consts[118]))
	if hG != p {
		goto ak
	}
	hH = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = hH
ak:
	hI = *(*int32)(unsafe.Add(a, _consts[120]))
	if hI != p {
		goto z
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = hJ
z:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = am
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n8
	Fn1151(m, b+6304, l1, b+176, b+160, b+144, b+128)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = oa
	hL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hL == 0 {
		goto al
	}
	ob = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oe
	Fn1559(m, b+4144, b+112, 157384, b+96, 1369448, 1)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oi
	Fn1559(m, b+6304, b+80, 86568, b+64, 1369520, 1)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oo
	Fn1559(m, b+6304, b+48, 148216, b+32, 1369592, 1)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ou
	Fn1559(m, b+6304, b+16, 145496, b, 1369664, 1)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ow
e:
	m.G0 = b + 8352
	return
a:
	return
aa:
	if B == 6 {
		goto am
	}
	cA = float64(0)
an:
	an = cA
	goto ab
am:
	cA = float64(1)
	goto an
al:
	Fn3694(m, 42, 85048)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if B&-129 != 67 {
		goto ao
	}
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = dy + l1
	ox = *(*float64)(unsafe.Add(a, uint32(aE)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = ox
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h5
	Fn3806(m, b+6304, b+448, 91560, 1361384)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = I
	if base.I32_wrap_i64(bh) != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(cF) != 0 {
		goto A
	}
	h6 = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h6
	h7 = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h7
	Fn3806(m, b+6304, b+432, 84560, 1361240)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h9
	Fn3806(m, b+6288, b+416, 84576, 1361312)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = bi
	bj = 4685425315499999232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bi
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = id
	Fn2464(m, b+6256, b+400, b+384, b+368)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = cF
	cG = *(*float64)(unsafe.Add(a, uint32(l4)))
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ad&-129 != 67 {
		goto B
	}
	g = base.I32_trunc_sat_f64_u(cG)
	dD = *(*int32)(unsafe.Add(a, _consts[106]))
	if dD != g {
		goto ap
	}
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = dE
ap:
	dF = *(*int32)(unsafe.Add(a, _consts[108]))
	if dF != g {
		goto aq
	}
	dG = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = dG
aq:
	dH = *(*int32)(unsafe.Add(a, _consts[110]))
	if dH != g {
		goto ar
	}
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = dI
ar:
	dJ = *(*int32)(unsafe.Add(a, _consts[112]))
	if dJ != g {
		goto as
	}
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = dK
as:
	dL = *(*int32)(unsafe.Add(a, _consts[114]))
	if dL != g {
		goto at
	}
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = dM
at:
	dN = *(*int32)(unsafe.Add(a, _consts[116]))
	if dN != g {
		goto au
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = dO
au:
	dP = *(*int32)(unsafe.Add(a, _consts[118]))
	if dP != g {
		goto av
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = dQ
av:
	dR = *(*int32)(unsafe.Add(a, _consts[120]))
	if dR != g {
		goto B
	}
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = dS
B:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = cG
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ij
	Fn1144(m, b+3904, l1, b+352, b+336, b+320)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if 1 < uint64(bk+-1) {
		goto aw
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) == 1 {
		goto C
	}
D:
	nT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nU
	dm = float64(27)
	hr = Fn3786(m, b+288, 149728, 4)
	a = m.M
	if hr != 0 {
		aD = dm
		goto E
	}
	nV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nW
	hs = Fn3786(m, b+272, 148928, 4)
	a = m.M
	if hs != 0 {
		aD = dm
		goto E
	}
	nX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nY
	ht = Fn3786(m, b+256, 149896, 4)
	a = m.M
	if ht != 0 {
		goto ax
	}
	dn = float64(5)
ay:
	aD = dn
E:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = aD
	cz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = cz
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = nZ
az:
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = n1
	goto b
y:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h2
	Fn3806(m, b+6304, b+208, 85128, 1361168)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	if 1 < uint64(bf+-1) {
		goto aA
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	cD = float64(0)
	R = base.F64_gt(cC, cD) | base.F64_lt(cC, cD) ^ 1
F:
	x = base.F64_convert_i32_u(R ^ 1)
	goto k
ad:
	cB = float64(0)
	if ac == 0 {
		x = cB
		goto k
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h0
	dv = Fn3680(m, b+224)
	a = m.M
	if dv == 0 {
		x = cB
		goto k
	}
	goto y
aA:
	if base.B2i32(bf == 0) != 0 {
		R = 1
		goto F
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h4
	dx = Fn3680(m, b+192)
	a = m.M
	R = base.B2i32(dx == 0)
	goto F
ao:
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 37
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ae
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = im
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	c = w + l1
	aq = *(*float64)(unsafe.Add(a, uint32(c)+344))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aq
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	if ae != 1 {
		goto aB
	}
	if F != 1 {
		goto f
	}
	if base.F64_eq(cJ, aq) != 0 {
		goto l
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 37
	ar = *(*float64)(unsafe.Add(a, uint32(c)+264))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.I64_extend_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ar
	cK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if bl != 1 {
		goto aC
	}
	if G != 1 {
		goto g
	}
	if base.F64_eq(cK, ar) != 0 {
		goto m
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 37
	as = *(*float64)(unsafe.Add(a, uint32(c)+296))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.I64_extend_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = as
	cL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if bm != 1 {
		goto aD
	}
	if H != 1 {
		goto h
	}
	if base.F64_eq(cL, as) != 0 {
		goto n
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	oy = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = oy
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bn
	iz = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bn
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iB
	dY = Fn3804(m, b+2720, b+2704)
	a = m.M
	if dY != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	oz = *(*float64)(unsafe.Add(a, uint32(c)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = oz
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bo
	iC = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bo
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iE
	dZ = Fn3804(m, b+2320, b+2304)
	a = m.M
	if dZ != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	oA = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = oA
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bp
	iF = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bp
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iH
	d0 = Fn3804(m, b+2160, b+2144)
	a = m.M
	if d0 != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 37
	oB = *(*float64)(unsafe.Add(a, uint32(c)+3384))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = oB
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3392)))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = bq
	iI = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bq
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iK
	d1 = Fn3804(m, b+2000, b+1984)
	a = m.M
	if d1 != 0 {
		goto aH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 37
	oC = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = oC
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = br
	iL = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = br
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iN
	d2 = Fn3804(m, b+1968, b+1952)
	a = m.M
	if d2 == 0 {
		goto aI
	}
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = e
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = base.I64_extend_i32_u(aI) & 255
	iO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if iO == 1 {
		aJ = l6
		goto aJ
	}
	iP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iQ
	Fn1523(m, b+6304, b+1936)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aJ = b + 6304
aJ:
	y = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto aK
	}
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
aL:
	if aI&255 == 1 {
		s = cM
		goto aM
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = jE
	Fn1523(m, b+6288, b+1920)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	oF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	s = oF
aM:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aN
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aO:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_s(aO | aM)
	cV = *(*float64)(unsafe.Add(a, uint32(l4)))
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ai&-129 != 67 {
		goto G
	}
	k = base.I32_trunc_sat_f64_u(cV)
	e3 = *(*int32)(unsafe.Add(a, _consts[106]))
	if e3 != k {
		goto aP
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = e4
aP:
	e5 = *(*int32)(unsafe.Add(a, _consts[108]))
	if e5 != k {
		goto aQ
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = e6
aQ:
	e7 = *(*int32)(unsafe.Add(a, _consts[110]))
	if e7 != k {
		goto aR
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = e8
aR:
	e9 = *(*int32)(unsafe.Add(a, _consts[112]))
	if e9 != k {
		goto aS
	}
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = fa
aS:
	fb = *(*int32)(unsafe.Add(a, _consts[114]))
	if fb != k {
		goto aT
	}
	fc = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = fc
aT:
	fd = *(*int32)(unsafe.Add(a, _consts[116]))
	if fd != k {
		goto aU
	}
	fe = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = fe
aU:
	ff = *(*int32)(unsafe.Add(a, _consts[118]))
	if ff != k {
		goto aV
	}
	fg = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = fg
aV:
	fh = *(*int32)(unsafe.Add(a, _consts[120]))
	if fh != k {
		goto G
	}
	fi = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = fi
G:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ai
	bz = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ai
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = jJ
	Fn1151(m, b+6304, l1, b+1904, b+1888, b+1872, b+1856)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = e
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = jM
	oG = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = oG
	fk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fk == 0 {
		goto aW
	}
	jN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jQ
	Fn1559(m, b+4032, b+1840, 157384, b+1824, 1369016, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jU
	Fn1559(m, b+4016, b+1808, 148216, b+1792, 1369088, 1)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = jW
	aP = 4
	Fn1511(m, b+3984, aP)
	a = m.M
	oH = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	r = w + base.I32_trunc_sat_f64_u(oH)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 117901063
	J = 0
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = J
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	if aQ != 0 {
		goto aX
	}
	fn = Fn3774(m, 183032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(fn)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bB
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jZ
	Fn2020(m, b+6304, b+1776, 1071440, b+1760)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
aY:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+4008))
	if fp == 0 {
		goto aZ
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = j3
	Fn1559(m, b+3968, b+1744, 147208, b+1728, 1369160, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j5
	goto e
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 4628011567076605952
	goto az
aw:
	if bk == 0 {
		goto D
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = il
	dU = Fn3680(m, b+304)
	a = m.M
	if dU == 0 {
		goto D
	}
	goto C
l:
	dl = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if al&-129 != 67 {
		goto H
	}
	o = base.I32_trunc_sat_f64_u(dl)
	g6 = *(*int32)(unsafe.Add(a, _consts[106]))
	if g6 != o {
		goto a0
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = g7
a0:
	g8 = *(*int32)(unsafe.Add(a, _consts[108]))
	if g8 != o {
		goto a1
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = g9
a1:
	ha = *(*int32)(unsafe.Add(a, _consts[110]))
	if ha != o {
		goto a2
	}
	hb = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = hb
a2:
	hc = *(*int32)(unsafe.Add(a, _consts[112]))
	if hc != o {
		goto a3
	}
	hd = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = hd
a3:
	he = *(*int32)(unsafe.Add(a, _consts[114]))
	if he != o {
		goto a4
	}
	hf = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = hf
a4:
	hg = *(*int32)(unsafe.Add(a, _consts[116]))
	if hg != o {
		goto a5
	}
	hh = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = hh
a5:
	hi = *(*int32)(unsafe.Add(a, _consts[118]))
	if hi != o {
		goto a6
	}
	hj = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = hj
a6:
	hk = *(*int32)(unsafe.Add(a, _consts[120]))
	if hk != o {
		goto H
	}
	hl = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = hl
H:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = al
	cx = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cx
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = al
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = nF
	Fn1151(m, b+6304, l1, b+3072, b+3056, b+3040, b+3024)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = e
	nI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = nI
	o4 = *(*float64)(unsafe.Add(a, uint32(c)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o4
	hn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hn == 0 {
		goto a7
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = nM
	Fn1559(m, b+4064, b+3008, 157384, b+2992, 1367936, 1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = nQ
	Fn1559(m, b+4048, b+2976, 148216, b+2960, 1368008, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nS
	goto e
aB:
	aF = base.I32_wrap_i64(ae)
	if aF&-129 != 67 {
		goto a8
	}
	if F&127 == 67 {
		goto a9
	}
a8:
	if aF != F {
		goto f
	}
	if base.I32_trunc_sat_f64_u(cJ) != base.I32_trunc_sat_f64_u(aq) {
		goto f
	}
	goto l
a9:
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iq
	dV = Fn3787(m, b+3104, b+3088)
	a = m.M
	if dV != 0 {
		goto l
	}
	goto f
m:
	dk = *(*float64)(unsafe.Add(a, uint32(l4)))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ak&-129 != 67 {
		goto I
	}
	n = base.I32_trunc_sat_f64_u(dk)
	gJ = *(*int32)(unsafe.Add(a, _consts[106]))
	if gJ != n {
		goto ba
	}
	gK = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = gK
ba:
	gL = *(*int32)(unsafe.Add(a, _consts[108]))
	if gL != n {
		goto bb
	}
	gM = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = gM
bb:
	gN = *(*int32)(unsafe.Add(a, _consts[110]))
	if gN != n {
		goto bc
	}
	gO = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = gO
bc:
	gP = *(*int32)(unsafe.Add(a, _consts[112]))
	if gP != n {
		goto bd
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = gQ
bd:
	gR = *(*int32)(unsafe.Add(a, _consts[114]))
	if gR != n {
		goto be
	}
	gS = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = gS
be:
	gT = *(*int32)(unsafe.Add(a, _consts[116]))
	if gT != n {
		goto bf
	}
	gU = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = gU
bf:
	gV = *(*int32)(unsafe.Add(a, _consts[118]))
	if gV != n {
		goto bg
	}
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = gW
bg:
	gX = *(*int32)(unsafe.Add(a, _consts[120]))
	if gX != n {
		goto I
	}
	gY = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = gY
I:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ak
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = nm
	Fn3806(m, b+4112, b+2912, 90728, 1368152)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = no
	if 33030144 <= uint32(b+6304) {
		goto J
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g0-(b+6304)) < 131073 {
		goto J
	}
	Fn1427(m, b+6304)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
J:
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = cv
	cw = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cv
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = nu
	Fn1151(m, b+6256, l1, b+2896, b+2880, b+2864, b+2848)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	if g3 == 0 {
		goto bh
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ny
	Fn1559(m, b+6272, b+2832, 148216, b+2816, 1368080, 1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nA
	goto e
aC:
	aG = base.I32_wrap_i64(bl)
	if aG&-129 != 67 {
		goto bi
	}
	if G&127 == 67 {
		goto bj
	}
bi:
	if aG != G {
		goto g
	}
	if base.I32_trunc_sat_f64_u(cK) != base.I32_trunc_sat_f64_u(ar) {
		goto g
	}
	goto m
bj:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iu
	dW = Fn3787(m, b+2944, b+2928)
	a = m.M
	if dW != 0 {
		goto m
	}
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4620693217682128896
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3344)))
	da = *(*float64)(unsafe.Add(a, uint32(c)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = base.I64_extend_i32_u(a2) & 255
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = cu
	nf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if nf == cu {
		a3 = l6
		goto bk
	}
	ng = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = nh
	Fn1523(m, b+6304, b+2768)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	a3 = b + 6304
bk:
	A = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto bl
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
bm:
	if a2&255 == 1 {
		u = da
		goto bn
	}
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = nj
	Fn1523(m, b+6288, b+2752)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	u = o2
bn:
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bo
	}
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = e
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3360)))
	df = *(*float64)(unsafe.Add(a, uint32(c)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = base.I64_extend_i32_u(a8) & 255
	a9 = a7 | a5
	E = base.F64_convert_i32_s(a9)
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) != 0 {
		bb = a9
		goto bq
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		ba = 0
		goto br
	}
	dg = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), dg)), E)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto bs
	}
	dh = aB
bt:
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dh))
br:
	bb = ba
bq:
	if a8&255 == 1 {
		v = df
		goto bu
	}
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = nl
	Fn1523(m, b+6304, b+2736)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	v = o3
bu:
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bv
	}
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bw:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_convert_i32_s(bd | bb)
	goto b
aD:
	aH = base.I32_wrap_i64(bm)
	if aH&-129 != 67 {
		goto bx
	}
	if H&127 == 67 {
		goto by
	}
bx:
	if aH != H {
		goto h
	}
	if base.I32_trunc_sat_f64_u(cL) != base.I32_trunc_sat_f64_u(as) {
		goto h
	}
	goto n
by:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iy
	dX = Fn3787(m, b+2800, b+2784)
	a = m.M
	if dX != 0 {
		goto n
	}
	goto h
K:
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = e
	mG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = mJ
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	c5 = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = base.I64_extend_i32_u(aU) & 255
	mK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if mK == 1 {
		aV = l5
		goto bz
	}
	mL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = mM
	Fn1523(m, b+6304, b+2544)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	aV = b + 6304
bz:
	z = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto bA
	}
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
bB:
	if aU&255 == 1 {
		t = c5
		goto bC
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = mO
	Fn1523(m, b+6288, b+2528)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	oZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	t = oZ
bC:
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bD
	}
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bE:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_s(aZ | aX)
	cr = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cr
	mP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = P
	Fn1151(m, b+6304, l1, b+2512, b+2496, b+2480, b+2464)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = e
	mW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = mW
	o0 = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = o0
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gx == 0 {
		goto bF
	}
	mX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = m0
	Fn1559(m, b+3968, b+2448, 157384, b+2432, 1368512, 1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = m4
	Fn1559(m, b+6304, b+2416, 148216, b+2400, 1368584, 1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	m5 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	a0 = 2
	Fn1511(m, b+3952, a0)
	a = m.M
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	C = w + base.I32_trunc_sat_f64_u(o1)
	gA = 257
	*(*uint16)(unsafe.Add(a, uint32(C)+16)) = uint16(gA)
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = cs
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cs
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[132])))
	if a1 != 0 {
		goto bG
	}
	gB = Fn3774(m, 182984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(gB)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ct
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = m8
	Fn2020(m, b+6304, b+2384, 1071368, b+2368)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
bH:
	if m5 == 0 {
		goto bI
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = nc
	Fn1559(m, b+6304, b+2352, 147208, b+2336, 1368656, 1)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	nd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ne
	goto e
c:
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = cp
	mA = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = mD
	cq = 4685523996668592128
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cp
	mE = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = mF
	Fn2469(m, b+4112, b+2608, b+2592, b+2576, b+2560)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = 4658498825491578880
	goto c
M:
	lq = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = lr
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(b2+-1) {
		goto bJ
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l5)))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = 0
bK:
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = N
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = N
	if 1 < uint64(N+-1) {
		goto bL
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto P
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4628855992006737920
	aa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if aa < 6 {
		goto p
	}
	oW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	if base.B2i32(aa == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oW) == 0) != 0 {
		goto p
	}
	if aa|128 == 195 {
		goto p
	}
	ce = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cf
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cf
	Fn1765(m, b+6304, b+672, b+656)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = mf
bM:
	cg = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cg
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ch
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ch
	Fn1710(m, b+6304, b+640, b+624)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ml
	Q = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if O&-129 != 67 {
		goto bN
	}
	l = base.I32_trunc_sat_f64_u(Q)
	f8 = *(*int32)(unsafe.Add(a, _consts[106]))
	if f8 != l {
		goto bO
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = f9
bO:
	ga = *(*int32)(unsafe.Add(a, _consts[108]))
	if ga != l {
		goto bP
	}
	gb = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = gb
bP:
	gc = *(*int32)(unsafe.Add(a, _consts[110]))
	if gc != l {
		goto bQ
	}
	gd = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = gd
bQ:
	ge = *(*int32)(unsafe.Add(a, _consts[112]))
	if ge != l {
		goto bR
	}
	gf = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = gf
bR:
	gg = *(*int32)(unsafe.Add(a, _consts[114]))
	if gg != l {
		goto bS
	}
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = gh
bS:
	gi = *(*int32)(unsafe.Add(a, _consts[116]))
	if gi != l {
		goto bT
	}
	gj = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = gj
bT:
	gk = *(*int32)(unsafe.Add(a, _consts[118]))
	if gk != l {
		goto bU
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = gl
bU:
	gm = *(*int32)(unsafe.Add(a, _consts[120]))
	if gm != l {
		goto bV
	}
	gn = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = gn
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Q
Q:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mq
	Fn1974(m, b+6304, b+608, b+592)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ci
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = mr
	ab = base.I32_wrap_i64(ci)
	if ab < 6 {
		goto i
	}
	oY = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oY) == 0) != 0 {
		goto i
	}
	if ab|128 == 195 {
		goto i
	}
	cj = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ck
	ms = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ck
	Fn1765(m, b+6304, b+576, b+560)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = mv
bW:
	cl = 4685538290319753216
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cm
	my = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mz
	Fn1710(m, b+6304, b+544, b+528)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = co
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	Fn1509(m, l4, b+512, b+496, b+480, b+464)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 0
	goto b
R:
	lo = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = lp
	X = b + 4064
	goto M
q:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = L
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kR
	fL = Fn3804(m, b+1232, b+1216)
	a = m.M
	if fL != 0 {
		goto bX
	}
	kS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kT
	Fn3806(m, b+4048, b+1200, 86176, 1369304)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	oP = *(*float64)(unsafe.Add(a, uint32(c)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = oP
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bR
	kU = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bR
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kW
	fN = Fn3804(m, b+1184, b+1168)
	a = m.M
	if fN != 0 {
		goto bY
	}
bX:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch aR {
	case 0:
		goto bZ
	case 1:
		goto b0
	case 2:
		goto b1
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto b2
	case 5:
		goto b3
	case 6:
		goto b4
	case 33:
		goto b5
	case 67:
		goto S
	default:
	}
	if aR == 195 {
		goto S
	}
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 4673071752606121984
d:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = k9
	V = b + 4032
b6:
	lm = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ln
	W = b + 4048
	goto R
aZ:
	Fn3694(m, 42, 85048)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn3694(m, 42, 85048)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn3694(m, 42, 85048)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn3694(m, 42, 85048)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if B != 33 {
		goto b9
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = j7
	Fn1896(m, b+3680, b+1712)
	a = m.M
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = j9
	fr = Fn3786(m, b+1696, 26712, 6)
	a = m.M
	av = base.F64_convert_i32_s(fr)
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = av
	if base.F64_eq(av, float64(0)) != 0 {
		goto r
	}
	bC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bC
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bC
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = kb
	fs = Fn3804(m, b+1680, b+1664)
	a = m.M
	if fs != 0 {
		goto r
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kd
	Fn3806(m, b+4112, b+1648, 86176, 1369232)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 37
	oI = *(*float64)(unsafe.Add(a, uint32(c)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = oI
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bE
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bE
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kg
	fu = Fn3804(m, b+1632, b+1616)
	a = m.M
	if fu != 0 {
		goto cb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	oJ = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = oJ
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bF
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bF
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = kj
	fv = Fn3804(m, b+1600, b+1584)
	a = m.M
	if fv != 0 {
		goto cc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	oK = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = oK
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bG
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bG
	km = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = km
	fw = Fn3804(m, b+1568, b+1552)
	a = m.M
	if fw != 0 {
		goto cd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	oL = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = oL
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bH
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bH
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kp
	fx = Fn3804(m, b+1536, b+1520)
	a = m.M
	if fx != 0 {
		goto ce
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 37
	oM = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = oM
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bI
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bI
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ks
	fy = Fn3804(m, b+1504, b+1488)
	a = m.M
	if fy == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 0
	goto b
aK:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		aL = 0
		goto cf
	}
	cR = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), cR)), y)
	if base.F64_lt(at, float64(0)) != 0 {
		goto cg
	}
	cS = at
ch:
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cS))
cf:
	aM = aL
	goto aL
aG:
	cQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ah&-129 != 67 {
		goto T
	}
	j = base.I32_trunc_sat_f64_u(cQ)
	eI = *(*int32)(unsafe.Add(a, _consts[106]))
	if eI != j {
		goto ci
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = eJ
ci:
	eK = *(*int32)(unsafe.Add(a, _consts[108]))
	if eK != j {
		goto cj
	}
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = eL
cj:
	eM = *(*int32)(unsafe.Add(a, _consts[110]))
	if eM != j {
		goto ck
	}
	eN = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = eN
ck:
	eO = *(*int32)(unsafe.Add(a, _consts[112]))
	if eO != j {
		goto cl
	}
	eP = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = eP
cl:
	eQ = *(*int32)(unsafe.Add(a, _consts[114]))
	if eQ != j {
		goto cm
	}
	eR = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = eR
cm:
	eS = *(*int32)(unsafe.Add(a, _consts[116]))
	if eS != j {
		goto cn
	}
	eT = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = eT
cn:
	eU = *(*int32)(unsafe.Add(a, _consts[118]))
	if eU != j {
		goto co
	}
	eV = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = eV
co:
	eW = *(*int32)(unsafe.Add(a, _consts[120]))
	if eW != j {
		goto T
	}
	eX = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = eX
T:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ah
	bx = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = bx
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ah
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jp
	Fn1151(m, b+6304, l1, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = e
	js = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = js
	oE = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = oE
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eZ == 0 {
		goto b7
	}
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jw
	Fn1559(m, b+4064, b+2064, 157384, b+2048, 1368872, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jA
	Fn1559(m, b+4048, b+2032, 148216, b+2016, 1368944, 1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jC
	goto e
aF:
	cP = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ag&-129 != 67 {
		goto U
	}
	i = base.I32_trunc_sat_f64_u(cP)
	eo = *(*int32)(unsafe.Add(a, _consts[106]))
	if eo != i {
		goto cp
	}
	ep = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = ep
cp:
	eq = *(*int32)(unsafe.Add(a, _consts[108]))
	if eq != i {
		goto cq
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = er
cq:
	es = *(*int32)(unsafe.Add(a, _consts[110]))
	if es != i {
		goto cr
	}
	et = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = et
cr:
	eu = *(*int32)(unsafe.Add(a, _consts[112]))
	if eu != i {
		goto cs
	}
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = ev
cs:
	ew = *(*int32)(unsafe.Add(a, _consts[114]))
	if ew != i {
		goto ct
	}
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = ex
ct:
	ey = *(*int32)(unsafe.Add(a, _consts[116]))
	if ey != i {
		goto cu
	}
	ez = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = ez
cu:
	eA = *(*int32)(unsafe.Add(a, _consts[118]))
	if eA != i {
		goto cv
	}
	eB = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = eB
cv:
	eC = *(*int32)(unsafe.Add(a, _consts[120]))
	if eC != i {
		goto U
	}
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = eD
U:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ag
	bv = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = bv
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ag
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = i7
	Fn1151(m, b+6304, l1, b+2288, b+2272, b+2256, b+2240)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = e
	ja = int64(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ja
	oD = *(*float64)(unsafe.Add(a, uint32(c)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = oD
	eF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eF == 0 {
		goto b8
	}
	jb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = je
	Fn1559(m, b+4064, b+2224, 157384, b+2208, 1368728, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ji
	Fn1559(m, b+4048, b+2192, 148216, b+2176, 1368800, 1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jk
	goto e
aE:
	cN = *(*float64)(unsafe.Add(a, uint32(l4)))
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if af&-129 != 67 {
		goto V
	}
	h = base.I32_trunc_sat_f64_u(cN)
	d4 = *(*int32)(unsafe.Add(a, _consts[106]))
	if d4 != h {
		goto cw
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = d5
cw:
	d6 = *(*int32)(unsafe.Add(a, _consts[108]))
	if d6 != h {
		goto cx
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = d7
cx:
	d8 = *(*int32)(unsafe.Add(a, _consts[110]))
	if d8 != h {
		goto cy
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = d9
cy:
	ea = *(*int32)(unsafe.Add(a, _consts[112]))
	if ea != h {
		goto cz
	}
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = eb
cz:
	ec = *(*int32)(unsafe.Add(a, _consts[114]))
	if ec != h {
		goto cA
	}
	ed = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = ed
cA:
	ee = *(*int32)(unsafe.Add(a, _consts[116]))
	if ee != h {
		goto cB
	}
	ef = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = ef
cB:
	eg = *(*int32)(unsafe.Add(a, _consts[118]))
	if eg != h {
		goto cC
	}
	eh = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = eh
cC:
	ei = *(*int32)(unsafe.Add(a, _consts[120]))
	if ei != h {
		goto V
	}
	ej = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = ej
V:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = af
	*(*float64)(unsafe.Add(a, uint32(l2))) = cN
	iR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = af
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iT
	Fn3806(m, b+4128, b+2688, 95392, 1368224)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 2
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	bs = iU & 4294967167
	if bs != 67 {
		goto cD
	}
	cO = float64(0)
cE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = cO
	if bs == 67 {
		goto K
	}
	iV = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iV
	iW = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iW
	Fn3806(m, b+4096, b+2672, 84560, 1368296)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bt
	Fn3806(m, b+4048, b+2656, 84576, 1368368)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = i0
	Fn3806(m, b+4016, b+2640, 95392, 1368440)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4024))
	switch aK {
	case 0:
		goto cF
	case 1:
		goto cG
	case 2:
		goto cH
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto cI
	case 5:
		goto cJ
	case 6:
		goto cK
	case 33:
		goto cL
	case 67:
		goto L
	default:
	}
	if aK == 195 {
		goto L
	}
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = 4673071752606121984
	goto c
cD:
	cO = float64(1)
	goto cE
cL:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = i2
	Fn1896(m, b+4000, b+2624)
	a = m.M
	goto c
cJ:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = 4680518744861048832
	goto c
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = 4673067354559610880
	goto c
cF:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = 4647925921678884864
	goto c
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = 4680517645349421056
	goto c
cG:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = 4641803840935428096
	goto c
cg:
	cS = base.F64_add(at, cR)
	goto ch
aN:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aN = 0
		goto cM
	}
	cT = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cT)), s)
	if base.F64_lt(au, float64(0)) != 0 {
		goto cN
	}
	cU = au
cO:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
cM:
	aO = aN
	goto aO
cN:
	cU = base.F64_add(au, cT)
	goto cO
aX:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(aQ)
	goto aY
b9:
	if 2 < uint32(B&-5) {
		goto cP
	}
	cW = float64(0)
cQ:
	av = cW
	goto ca
cP:
	cW = float64(1)
	goto cQ
r:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 195
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = D
	kt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ku
	fz = Fn3804(m, b+1472, b+1456)
	a = m.M
	if fz != 0 {
		goto cR
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S != 33 {
		goto cS
	}
	kv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kw
	Fn1896(m, b+3552, b+1440)
	a = m.M
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ky
	fA = Fn3786(m, b+1424, 26712, 6)
	a = m.M
	aw = base.F64_convert_i32_s(fA)
cT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aw
	if base.F64_eq(aw, float64(0)) != 0 {
		goto s
	}
	bJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bJ
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bJ
	kz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = kA
	fB = Fn3804(m, b+1408, b+1392)
	a = m.M
	if fB != 0 {
		goto s
	}
	kB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = kC
	Fn2040(m, b+6304, b+1376)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = kE
	oN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	fD = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(oN))))
	if fD != 0 {
		goto s
	}
cR:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bL
	bM = 4685530593738358784
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bM
	kF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = kF
	Fn3780(m, b+6304, b+1360, b+1344)
	a = m.M
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = kI
s:
	bN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bN
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bN
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kK
	fE = Fn3804(m, b+1328, b+1312)
	a = m.M
	if fE == 0 {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 4648066659167240192
	X = b + 4160
	goto M
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4624070917402656768
	goto b
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4622382067542392832
	goto b
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4621256167635550208
	goto b
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4621819117588971520
	goto b
cS:
	aw = base.F64_convert_i32_u(base.B2i32(2 < uint32(S&-5)) & base.B2i32(S&-129 != 67))
	goto cT
cU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = e
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	oO = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = oO
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = K
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kN
	Fn2464(m, b+3488, b+1296, b+1280, b+1264)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if 1 < uint64(bQ+-1) {
		goto cV
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) != 1 {
		goto q
	}
cW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 4685535266662776832
	W = b + 4160
	goto R
cV:
	if bQ == 0 {
		goto q
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kP
	fG = Fn3680(m, b+1248)
	a = m.M
	if fG == 0 {
		goto q
	}
	goto cW
W:
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bW
	bX = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bW
	le = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = lf
	Fn1710(m, b+3984, b+1024, b+1008)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+3992))
	if U < 6 {
		goto t
	}
	oR = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oR) == 0) != 0 {
		goto t
	}
	if U|128 == 195 {
		goto t
	}
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bY
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lh
	bZ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bY
	Fn1765(m, b+3968, b+992, b+976)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
cX:
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = b0
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ll
	b1 = 4684814261912862720
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b0
	Fn1710(m, b+4160, b+960, b+944)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4685535816418590720
	V = l4
	goto b6
j:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = ld
	goto W
X:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4024))
	if T < 6 {
		goto j
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	if base.B2i32(T == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oQ) == 0) != 0 {
		goto j
	}
	if T|128 == 195 {
		goto j
	}
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bU
	la = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lb
	bV = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bU
	Fn1765(m, b+4000, b+1056, b+1040)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto W
S:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 4658498825491578880
	goto d
b5:
	k4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k5
	Fn1896(m, b+6304, b+928)
	a = m.M
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = k7
	goto d
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 4680518744861048832
	goto d
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 4673067354559610880
	goto d
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 4647925921678884864
	goto d
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 4680517645349421056
	goto d
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 4641803840935428096
	goto d
bY:
	kX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kY
	Fn3806(m, b+4032, b+1152, 86568, 1369376)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[17]))
	aS = Fn3674(m, fP, 6)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = aS + fR
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fQ + 231
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(aS)
	bS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bS
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = q
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = k1
	Fn355(m, b+4016, b+1136, l1, b+1120, b+1104, b+1088)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	if 1 < uint64(bT+-1) {
		goto cY
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) == 1 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = 4681024520209825792
	goto j
cY:
	if bT == 0 {
		goto Y
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k3
	fT = Fn3680(m, b+1072)
	a = m.M
	if fT != 0 {
		goto X
	}
	goto Y
t:
	li = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = lj
	goto cX
N:
	lu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lv
	Fn35(m, b+4128, l1, b+896)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto bK
bJ:
	if b2 == 0 {
		goto O
	}
	ls = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lt
	fY = Fn3680(m, b+912)
	a = m.M
	if fY == 0 {
		goto O
	}
	goto N
P:
	ly = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = lz
	Y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	if Y < 6 {
		goto u
	}
	oS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oS) == 0) != 0 {
		goto u
	}
	if Y|128 == 195 {
		goto u
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = b4
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lB
	b5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	Fn1765(m, b+4064, b+864, b+848)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
cZ:
	b6 = 4685058353494228992
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b7
	lE = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lF
	Fn1710(m, b+6304, b+832, b+816)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = b8
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = lG
	Z = base.I32_wrap_i64(b8)
	if Z < 6 {
		goto v
	}
	oT = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	if base.B2i32(Z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oT) == 0) != 0 {
		goto v
	}
	if Z|128 == 195 {
		goto v
	}
	b9 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = b9
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ca
	lH = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ca
	Fn1765(m, b+6304, b+800, b+784)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = lK
c0:
	cb = 4685059727883763712
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = cb
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = cc
	lN = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cc
	Fn1710(m, b+6304, b+768, b+752)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = aj
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = lP
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	if cd&4294967167 != 67 {
		goto c1
	}
	if aj&4294967167 != 67 {
		goto w
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lT
	Fn3780(m, b+6304, b+704, b+688)
	a = m.M
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = lV
Z:
	ma = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(l4))) = mb
	goto o
bL:
	if N == 0 {
		goto o
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = lx
	f0 = Fn3680(m, b+880)
	a = m.M
	if f0 == 0 {
		goto o
	}
	goto P
u:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = lD
	goto cZ
v:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = lM
	goto c0
w:
	lW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lZ
	Fn1593(m, b+6304, b+736, b+720)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = l9
	goto Z
c1:
	if cd != 1 {
		goto w
	}
	if aj != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	oU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	oV = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_add(oU, oV)
	goto Z
p:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = mh
	goto bM
i:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = mx
	goto bW
bN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = O
	if O != 1 {
		goto Q
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if mm != 1 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 1
	oX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_add(Q, oX)
	goto i
bA:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		aW = 0
		goto c2
	}
	c6 = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), c6)), z)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto c3
	}
	c7 = ax
c4:
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c7))
c2:
	aX = aW
	goto bB
c3:
	c7 = base.F64_add(ax, c6)
	goto c4
bD:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aY = 0
		goto c5
	}
	c8 = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), c8)), t)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto c6
	}
	c9 = ay
c7:
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c9))
c5:
	aZ = aY
	goto bE
c6:
	c9 = base.F64_add(ay, c8)
	goto c7
bI:
	Fn3694(m, 42, 85048)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn3694(m, 42, 85048)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(a1)
	goto bH
bl:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		a4 = 0
		goto c8
	}
	db = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), db)), A)
	if base.F64_lt(az, float64(0)) != 0 {
		goto c9
	}
	dc = az
da:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dc))
c8:
	a5 = a4
	goto bm
c9:
	dc = base.F64_add(az, db)
	goto da
bo:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		a6 = 0
		goto db
	}
	dd = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), dd)), u)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto dc
	}
	de = aA
dd:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(de))
db:
	a7 = a6
	goto bp
dc:
	de = base.F64_add(aA, dd)
	goto dd
bs:
	dh = base.F64_add(aB, dg)
	goto bt
bv:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		bc = 0
		goto de
	}
	di = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), di)), v)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto df
	}
	dj = aC
dg:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dj))
de:
	bd = bc
	goto bw
df:
	dj = base.F64_add(aC, di)
	goto dg
bh:
	Fn3694(m, 42, 85048)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn3694(m, 42, 85048)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dn = float64(27)
	goto ay
}
func Fn2334(m *base.Module, l0 int32) {
	b := m.M
	var cF, a, cG, cH, cI, cJ, f, U, cK, cL, cM, cN, cO, am, u, an int32
	var ac, cP, cQ, cR, ao, cS, cT, cU, cV, cW, h, cX, ap, ad, cY, cZ int32
	var c0, aq, c1, c2, c3, c4, c5, ar, ae, c6, c7, c8, as, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, at, v, au, af, dl, dm, dn int32
	var av, do, dp, dq, dr, ds, aw, w, ax, ag, dt, du, dv, ay, dw, dx int32
	var dy, dz, dA, az, x, aA, ah, dB, dC, dD, aB, dE, dF, dG, dH, dI int32
	var dJ, dK, aC, dL, aD, V, dM, dN, dO, dP, dQ, aE, ai, dR, dS, dT int32
	var aF, dU, dV, dW, dX, aG, dY, aH, W, dZ, d0, d1, d2, d3, d4, j int32
	var d5, d6, d7, d8, d9, ea, aI, y, aJ, aj, eb, ec, ed, aK, ee, ef int32
	var eg, eh, ei, aL, z, aM, ak, ej, ek, el, aN, em, en, eo, ep, eq int32
	var aO, A, aP, al, er, es, et, aQ, eu, ev, ew, ex, ey, ez, eA, eB int32
	var aR, eC, aS, X, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, aT, Y, L, aU, eT, eU, aV, g, aW, eV, eW, eX int32
	var c, eY, eZ, aX, Z, aY, aZ, e0, e1, e2, e3, e4, e5, e6, e7, B int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var a0, a1, fo, a2, fp, fq, fr, a3, fs, ft, a4, C, a5, fu, fv, a6 int64
	var a7, a8, fw, fx, fy, fz, a9, ba, fA, bb, fB, fC, fD, fE, fF, bc int64
	var fG, fH, bd, N, be, bf, bg, fI, fJ, D, bh, bi, fK, fL, fM, fN int64
	var bj, bk, fO, fP, fQ, fR, bl, bm, fS, bn, fT, fU, fV, fW, fX, fY int64
	var bo, bp, fZ, f0, f1, f2, f3, f4, f5, f6, bq, f7, f8, br, f9, ga int64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, E, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, bs, bt, gE int64
	var bu, gF, gG, gH, gI, gJ, bv, gK, gL, bw, gM, gN, F, gO, gP, gQ int64
	var gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, bx int64
	var by, g6, bz, g7, g8, g9, bA, bB, ha, hb, hc, hd, he, hf, G, hg int64
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, bC int64
	var bD, hw, bE, hx, hy, hz, hA, bF, bG, hB, hC, hD, hE, hF, hG, hH int64
	var hI, bH, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, bI, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, H, bJ, bK, h5, h6, h7, h8 int64
	var bL, bM, h9, ia, ib, ic, bN, bO, id, bP, ie, ig, ih, ii, ij, bQ int64
	var bR, ik, il, im, in, bS, io, bT, ip, iq, ir, is, it, iu, iv, iw int64
	var ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int64
	var iN, iO, iP, iQ, iR, iS, iT, O, bU, iU, iV, aa, bV, bW, iW, P int64
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, I, i6, i7, i8, i9, ja, jb int64
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, bX, bY, jo, bZ int64
	var jp, jq, jr, js, jt, b0, ju, jv, b1, jw, jx, J, jy, jz, jA, jB int64
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, b2, b3 int64
	var jQ, b4, jR, jS, jT, jU, jV, b5, b6, jW, jX, jY, jZ, j0, j1, K int64
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh int64
	var ki, kj, b7, b8, kk, b9, kl, km, kn, ko, ca, cb, kp, kq, kr, ks int64
	var kt, ku, kv, kw, cc, cd, ce, ab, cf, cg, kx, ky, kz, kA, kB, kC int64
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int64
	var kT, kU, kV, kW, ch, ci, kX, kY, kZ, k0, k1, k2, k3, k4, cj, ck int64
	var k, cl, l, cm, cn, n, co, cp, cq, o, k5, k6, cr, p, cs, ct int64
	var q, cu, cv, r, cw, cx, cy, s, k7, k8, cz, t, cA, k9, la, lb int64
	var lc, cB, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq int64
	var lr, cC, ls, lt, lu int64
	var i, lv, lw, lx, ly, lz, lA, lB, d, lC, lD, lE, lF, lG, lH, lI float64
	var lJ, Q, lK, lL, cD, lM, lN, R, lO, lP, e, S, lQ, lR, lS, lT float64
	var lU, lV, lW, T, lX, lY, cE, lZ, l1, l2, l3, l4, l5, l6, l7, l8 float64
	var l9, ma, mb float64
	_, _, _, _, _ = cK, cX, dg, d5, d6
	cF = m.G0
	a = cF - 6448
	m.G0 = a
	if 33030144 <= uint32(a+4400) {
		goto D
	}
	cG = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cG-(a+4400)) < 131073 {
		goto D
	}
	Fn1427(m, a+4400)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
D:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = c
	eY = *(*int64)(unsafe.Add(b, _consts[153]))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = eY
	eZ = *(*int64)(unsafe.Add(b, _consts[154]))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = eZ
	aX = 7
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
	Fn2464(m, a+4384, a+2944, a+2928, a+2912)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = Z
	aY = 4689989250827943936
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = Z
	aZ = 4689969047301783552
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = Z
	Fn2240(m, a+4352, a+2896, a+2880)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	U = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[155])))
	cK = base.B2i32(U != 72)
	i = float64(0)
E:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = i
	if U != 72 {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 1
	lv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	cL = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(lv))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = base.F64_convert_i32_u(cL)
al:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	if e2 != 1 {
		goto F
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if e3 != 1 {
		goto F
	}
	lw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	lx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	if base.F64_lt(lw, lx) != 0 {
		goto G
	}
am:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = O
	bU = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bU
	iU = *(*int64)(unsafe.Add(b, _consts[153]))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = iU
	iV = *(*int64)(unsafe.Add(b, _consts[154]))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = iV
	Fn2464(m, a+4096, a+2816, a+2800, a+2784)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aa
	bV = 4689989250827943936
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aa
	bW = 4689990487778525184
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aa
	Fn2240(m, a+4080, a+2768, a+2752)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	lP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	j = *(*int32)(unsafe.Add(b, uint32(a)+4088))
	d5 = base.B2i32(j != 72)
	d6 = base.B2i32(j&-129 != 67)
	e = float64(0)
	S = lP
	P = iW
H:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = e
	if j != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = 1
	lQ = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	d7 = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(lQ))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = base.F64_convert_i32_u(d7)
ao:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if i1 != 1 {
		goto ap
	}
	lR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	if base.F64_lt(e, lR) != 0 {
		goto I
	}
aq:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = P
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = ci
	Fn3806(m, a+3984, a+2688, 365360, 1702808)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = kY
	eI = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	if eI == 0 {
		goto ar
	}
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = k2
	Fn1559(m, a+3984, a+2672, 365352, a+2656, 1702880, 1)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = k4
	cj = 4690020586909335552
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = cj
	ck = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ck
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = k
	Fn2327(m, a+4368, a+2640, a+2624, a+2608)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = cl
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = l
	cm = 4690064979691307008
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = l
	Fn2327(m, a+4336, a+2592, a+2576, a+2560)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = cn
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = n
	co = 4690066491519795200
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = n
	Fn2327(m, a+4304, a+2544, a+2528, a+2512)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cp = 4690105111865720832
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = cp
	cq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = cq
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = o
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = k6
	Fn2327(m, a+4272, a+2496, a+2480, a+2464)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = cr
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = p
	cs = 4690107036011069440
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = p
	Fn2327(m, a+4224, a+2448, a+2432, a+2416)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ct = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ct
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = q
	cu = 4690110746862813184
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = q
	Fn2327(m, a+4208, a+2400, a+2384, a+2368)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = cv
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = r
	cw = 4690112121252347904
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = r
	Fn2327(m, a+4176, a+2352, a+2336, a+2320)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cx = 4690112396130254848
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = cx
	cy = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cy
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = s
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = k8
	Fn2327(m, a+4144, a+2304, a+2288, a+2272)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = cz
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = t
	cA = 4690112808447115264
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = t
	Fn2327(m, a+4128, a+2256, a+2240, a+2224)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	aT = 2
	Fn1511(m, a+3984, aT)
	b = m.M
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = la
	Y = *(*int32)(unsafe.Add(b, _consts[1]))
	cE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	L = Y + base.I32_trunc_sat_f64_u(cE)
	lZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(b, uint32(L)+24)) = lZ
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*uint8)(unsafe.Add(b, uint32(L)+16)) = uint8(lb)
	l1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*float64)(unsafe.Add(b, uint32(L)+32)) = l1
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*uint8)(unsafe.Add(b, uint32(L)+17)) = uint8(lc)
	*(*uint16)(unsafe.Add(b, uint32(L))) = uint16(aT)
	aU = *(*int32)(unsafe.Add(b, uint32(Y)+uint32(_consts[161])))
	if aU != 0 {
		goto as
	}
	eT = Fn3774(m, 370776)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = base.F64_convert_i32_u(eT)
	cB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cB
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = lf
	Fn2020(m, a+3984, a+2208, 1698920, a+2192)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
at:
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	aV = 10
	Fn1511(m, a+3984, aV)
	b = m.M
	lh = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(l0))) = li
	l2 = *(*float64)(unsafe.Add(b, uint32(l0)))
	g = Y + base.I32_trunc_sat_f64_u(l2)
	l3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*float64)(unsafe.Add(b, uint32(g)+24)) = l3
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(lj)
	l4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = l4
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(lk)
	l5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*float64)(unsafe.Add(b, uint32(g)+40)) = l5
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*uint8)(unsafe.Add(b, uint32(g)+18)) = uint8(ll)
	l6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*float64)(unsafe.Add(b, uint32(g)+48)) = l6
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*uint8)(unsafe.Add(b, uint32(g)+19)) = uint8(lm)
	l7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*float64)(unsafe.Add(b, uint32(g)+56)) = l7
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*uint8)(unsafe.Add(b, uint32(g)+20)) = uint8(ln)
	l8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*float64)(unsafe.Add(b, uint32(g)+64)) = l8
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*uint8)(unsafe.Add(b, uint32(g)+21)) = uint8(lo)
	l9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*float64)(unsafe.Add(b, uint32(g)+72)) = l9
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*uint8)(unsafe.Add(b, uint32(g)+22)) = uint8(lp)
	ma = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*float64)(unsafe.Add(b, uint32(g)+80)) = ma
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*uint8)(unsafe.Add(b, uint32(g)+23)) = uint8(lq)
	mb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*float64)(unsafe.Add(b, uint32(g)+96)) = mb
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*uint8)(unsafe.Add(b, uint32(g)+88)) = uint8(lr)
	*(*uint8)(unsafe.Add(b, uint32(g)+89)) = uint8(lg)
	*(*float64)(unsafe.Add(b, uint32(g)+104)) = cE
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(aV)
	aW = *(*int32)(unsafe.Add(b, uint32(Y)+uint32(_consts[162])))
	if aW != 0 {
		goto au
	}
	eV = Fn3774(m, 370944)
	b = m.M
	cC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = cC
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = base.F64_convert_i32_u(eV)
	ls = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = lu
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = cC
	Fn2020(m, a+3984, a+2176, 1698992, a+2160)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
av:
	m.G0 = a + 6448
	return
a:
	return
aw:
	Fn3694(m, 42, 363568)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = e1
	Fn2465(m, a+4336, a+2864)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto al
G:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = i
	if U != 72 {
		goto ax
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto J
	}
	u = base.I32_trunc_sat_f64_u(i)
ay:
	if 2147483646 < uint32(u) {
		goto K
	}
	if base.F64_ne(i, base.F64_convert_i32_u(u)) != 0 {
		goto K
	}
	ly = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	an = base.I32_trunc_sat_f64_u(ly)
	ac = f + an
	cP = *(*int32)(unsafe.Add(b, uint32(ac)))
	if uint32(cP) <= uint32(u) {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if uint32(cQ) <= uint32(u) {
		goto b
	}
	cR = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	B = *(*int64)(unsafe.Add(b, uint32(f+cR+u<<3)))
	if B == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(B) {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = B
c:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = a1
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = fo
	if base.I32_wrap_i64(a1) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3968)) = base.F64_convert_i32_u(an)
	a2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a2
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fp
	Fn2157(m, a+4272, a+1360, u)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
aA:
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = fr
d:
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = a3
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ft
	a4 = 4689989388266897408
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a3
	Fn2240(m, a+4320, a+1344, a+1328)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	cX = base.B2i32(h != 72)
	if h != 72 {
		goto aB
	}
	lz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	ap = base.I32_trunc_sat_f64_u(lz)
	ad = f + ap
	cY = *(*int32)(unsafe.Add(b, uint32(ad)))
	if cY == 0 {
		goto e
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(ad)+8))
	if cZ == 0 {
		goto e
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	C = *(*int64)(unsafe.Add(b, uint32(f+c0)))
	if C == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(C) {
		goto aC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = C
f:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = ba
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = fA
	if base.I32_wrap_i64(ba) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = base.F64_convert_i32_u(ap)
	bb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bb
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fB
	Fn2157(m, a+3984, a+1248, 0)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = fD
aD:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = fF
L:
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = bc
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fH
	bd = 4689989525705850880
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bc
	Fn2472(m, a+4256, a+1232, a+1216)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = N
	be = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = N
	bf = *(*int64)(unsafe.Add(b, _consts[154]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = bf
	bg = *(*int64)(unsafe.Add(b, _consts[153]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bf
	Fn2464(m, a+4240, a+1200, a+1184, a+1168)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = fJ
	if h != 72 {
		goto aE
	}
	lA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	ar = base.I32_trunc_sat_f64_u(lA)
	ae = f + ar
	c6 = *(*int32)(unsafe.Add(b, uint32(ae)))
	if c6 == 0 {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	if c7 == 0 {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	D = *(*int64)(unsafe.Add(b, uint32(f+c8)))
	if D == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(D) {
		goto aF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = D
h:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = bm
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = fS
	if base.I32_wrap_i64(bm) != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = base.F64_convert_i32_u(ar)
	bn = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bn
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fT
	Fn2157(m, a+3984, a+1088, 0)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = fV
aG:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = fX
M:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	if fY != 1 {
		goto aH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	lB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_add(lB, float64(1))
aI:
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = f6
	Fn2470(m, a+4224, a+1040, a+1024)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	if de == 0 {
		goto aJ
	}
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = bq
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = f8
	br = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bq
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ga
	Fn1764(m, a+4208, a+1008, a+992, a+976)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = base.B2i32(h&-129 != 67)
	d = float64(1)
i:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = d
	if h != 72 {
		goto aK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = 1
	lC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	dh = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(lC))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = base.F64_convert_i32_u(dh)
aL:
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	if gf != 1 {
		goto N
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	if gg != 1 {
		goto N
	}
	lD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	lE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	if base.F64_lt(lD, lE) != 0 {
		goto O
	}
aM:
	if h != 72 {
		goto aN
	}
	lM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	aE = base.I32_trunc_sat_f64_u(lM)
	ai = f + aE
	dR = *(*int32)(unsafe.Add(b, uint32(ai)))
	if dR == 0 {
		goto j
	}
	dS = *(*int32)(unsafe.Add(b, uint32(ai)+8))
	if dS == 0 {
		goto j
	}
	dT = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	H = *(*int64)(unsafe.Add(b, uint32(f+dT)))
	if H == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(H) {
		goto aO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = H
k:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = bO
	id = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = id
	if base.I32_wrap_i64(bO) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(aE)
	bP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bP
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ie
	Fn2157(m, a+3984, a+848, 0)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = ih
aP:
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = ij
P:
	bQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = bR
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = il
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bR
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = in
	Fn2467(m, a+3984, a+832, a+816, a+800)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = bS
	io = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = io
	bT = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))))
	if base.I32_wrap_i64(bS) != 1 {
		goto aQ
	}
	aG = base.I32_wrap_i64(bT)
	if aG == 72 {
		goto aR
	}
	if aG != 0 {
		goto aS
	}
	Fn3694(m, 42, 363568)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = e7
	cN = Fn3800(m, a+2848, a+2832)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != -1 {
		goto am
	}
	goto G
b:
	a0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = a0
	goto c
ax:
	if U&-129 != 67 {
		goto aT
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ff
	Fn1679(m, a+3984, a+1424, a+1408)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = fh
	goto d
J:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aU
	}
	am = 0
aV:
	u = am
	goto ay
aU:
	am = -1
	goto aV
K:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fb
	Fn2471(m, a+4288, a+1392, a+1376)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto d
az:
	if B&4398046511104 != 0 {
		ao = a + 3984
		*(*int64)(unsafe.Add(b, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto c
aT:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fl
	Fn2471(m, a+3984, a+1456, a+1440)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = fn
	goto d
e:
	a9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = a9
	goto f
aB:
	if h&-129 != 67 {
		goto aW
	}
	a5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = a5
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fv
	a6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = a5
	Fn1679(m, a+4304, a+1280, a+1264)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto L
aC:
	if C&4398046511104 != 0 {
		aq = a + 3984
		*(*int64)(unsafe.Add(b, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto f
aW:
	a7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = a8
	fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = a8
	Fn2471(m, a+3984, a+1312, a+1296)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = fz
	goto L
g:
	bl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bl
	goto h
aE:
	if h&-129 != 67 {
		goto aX
	}
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = bh
	bi = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bi
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fL
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bi
	Fn1679(m, a+3984, a+1120, a+1104)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = fN
	goto M
aF:
	if D&4398046511104 != 0 {
		as = a + 3984
		*(*int64)(unsafe.Add(b, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto h
aX:
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = bj
	bk = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bk
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fP
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bk
	Fn2471(m, a+3984, a+1152, a+1136)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = fR
	goto M
aH:
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = bo
	bp = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bp
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bp
	Fn1974(m, a+3984, a+1072, a+1056)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = f2
	goto aI
aJ:
	Fn3694(m, 42, 363568)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn3694(m, 42, 363568)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gc
	Fn2465(m, a+3984, a+960)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = ge
	goto aL
O:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = d
	if h != 72 {
		goto aZ
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	v = base.I32_trunc_sat_f64_u(d)
a0:
	if 2147483646 < uint32(v) {
		goto R
	}
	if base.F64_ne(d, base.F64_convert_i32_u(v)) != 0 {
		goto R
	}
	lF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	au = base.I32_trunc_sat_f64_u(lF)
	af = f + au
	dl = *(*int32)(unsafe.Add(b, uint32(af)))
	if uint32(dl) <= uint32(v) {
		goto l
	}
	dm = *(*int32)(unsafe.Add(b, uint32(af)+8))
	if uint32(dm) <= uint32(v) {
		goto l
	}
	dn = *(*int32)(unsafe.Add(b, uint32(af)+4))
	E = *(*int64)(unsafe.Add(b, uint32(f+dn+v<<3)))
	if E == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(E) {
		goto a1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = E
m:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = bt
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = gE
	if base.I32_wrap_i64(bt) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3760)) = base.F64_convert_i32_u(au)
	bu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bu
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gF
	Fn2157(m, a+3984, a+528, v)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = gH
a2:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = gJ
n:
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = bv
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gL
	bw = 4689990350339571712
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bv
	Fn2472(m, a+4192, a+512, a+496)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = d
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = gN
	if h != 72 {
		goto a3
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto S
	}
	w = base.I32_trunc_sat_f64_u(d)
a4:
	if 2147483646 < uint32(w) {
		goto T
	}
	if base.F64_ne(d, base.F64_convert_i32_u(w)) != 0 {
		goto T
	}
	lG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	ax = base.I32_trunc_sat_f64_u(lG)
	ag = f + ax
	dt = *(*int32)(unsafe.Add(b, uint32(ag)))
	if uint32(dt) <= uint32(w) {
		goto o
	}
	du = *(*int32)(unsafe.Add(b, uint32(ag)+8))
	if uint32(du) <= uint32(w) {
		goto o
	}
	dv = *(*int32)(unsafe.Add(b, uint32(ag)+4))
	F = *(*int64)(unsafe.Add(b, uint32(f+dv+w<<3)))
	if F == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(F) {
		goto a5
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = F
p:
	by = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = by
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = g6
	if base.I32_wrap_i64(by) != 0 {
		goto a6
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = base.F64_convert_i32_u(ax)
	bz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bz
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = g7
	Fn2157(m, a+4176, a+384, w)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
a6:
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = g9
q:
	bA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bA
	bB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bB
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bB
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = hd
	Fn2467(m, a+3984, a+368, a+352, a+336)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = d
	if h != 72 {
		goto a7
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto U
	}
	x = base.I32_trunc_sat_f64_u(d)
a8:
	if 2147483646 < uint32(x) {
		goto V
	}
	if base.F64_ne(d, base.F64_convert_i32_u(x)) != 0 {
		goto V
	}
	lH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	aA = base.I32_trunc_sat_f64_u(lH)
	ah = f + aA
	dB = *(*int32)(unsafe.Add(b, uint32(ah)))
	if uint32(dB) <= uint32(x) {
		goto r
	}
	dC = *(*int32)(unsafe.Add(b, uint32(ah)+8))
	if uint32(dC) <= uint32(x) {
		goto r
	}
	dD = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	G = *(*int64)(unsafe.Add(b, uint32(f+dD+x<<3)))
	if G == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(G) {
		goto a9
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = G
s:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = bD
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = hw
	if base.I32_wrap_i64(bD) != 0 {
		goto ba
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_convert_i32_u(aA)
	bE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bE
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hx
	Fn2157(m, a+4128, a+224, x)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
ba:
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = hz
t:
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	if hA != 1 {
		goto bb
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = 1
	lI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = base.F64_add(lI, float64(1))
bc:
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hI
	Fn2470(m, a+4112, a+176, a+160)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bH = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))))
	dK = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	if dK != 1 {
		goto bd
	}
	aC = base.I32_wrap_i64(bH)
	if aC == 72 {
		goto be
	}
	if aC != 0 {
		goto bf
	}
	Fn3694(m, 42, 363568)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = gk
	dj = Fn3800(m, a+944, a+928)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != -1 {
		goto aM
	}
	goto O
l:
	bs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bs
	goto m
aZ:
	if h&-129 != 67 {
		goto bg
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gv
	Fn1679(m, a+3984, a+592, a+576)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = gx
	goto n
Q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bh
	}
	at = 0
bi:
	v = at
	goto a0
bh:
	at = -1
	goto bi
R:
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gp
	Fn2471(m, a+3984, a+560, a+544)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = gr
	goto n
a1:
	if E&4398046511104 != 0 {
		av = a + 3984
		*(*int64)(unsafe.Add(b, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto m
bg:
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gB
	Fn2471(m, a+3984, a+624, a+608)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = gD
	goto n
o:
	bx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bx
	goto p
a3:
	if h&-129 != 67 {
		goto bj
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gX
	Fn1679(m, a+3984, a+448, a+432)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = gZ
	goto q
S:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bk
	}
	aw = 0
bl:
	w = aw
	goto a4
bk:
	aw = -1
	goto bl
T:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gR
	Fn2471(m, a+3984, a+416, a+400)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = gT
	goto q
a5:
	if F&4398046511104 != 0 {
		ay = a + 3984
		*(*int64)(unsafe.Add(b, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto p
bj:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = g3
	Fn2471(m, a+3984, a+480, a+464)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = g5
	goto q
r:
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bC
	goto s
a7:
	if h&-129 != 67 {
		goto bm
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = hn
	Fn1679(m, a+3984, a+288, a+272)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = hp
	goto t
U:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bn
	}
	az = 0
bo:
	x = az
	goto a8
bn:
	az = -1
	goto bo
V:
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = hj
	Fn2471(m, a+4144, a+256, a+240)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto t
a9:
	if G&4398046511104 != 0 {
		aB = a + 3984
		*(*int64)(unsafe.Add(b, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto s
bm:
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ht
	Fn2471(m, a+3984, a+320, a+304)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = hv
	goto t
bb:
	bF = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = bF
	bG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = bG
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bG
	Fn1974(m, a+3984, a+208, a+192)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = hE
	goto bc
bd:
	if bH == 0 {
		goto aY
	}
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h4
	Fn1764(m, a+3984, a+144, a+128, a+112)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto i
bf:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a))) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hY
	Fn1764(m, l0, a+32, a+16, a)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto i
be:
	lJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	Q = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto W
	}
	V = base.I32_trunc_sat_f64_u(Q)
bp:
	if 2147483646 < uint32(V) {
		goto X
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(V)) != 0 {
		goto X
	}
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hK
	Fn3771(m, base.I32_trunc_sat_f64_u(lJ), V, a+48)
	b = m.M
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	lK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	bI = hL
	cD = lK
bq:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bI
	*(*float64)(unsafe.Add(b, uint32(l0))) = cD
	d = base.F64_add(d, float64(1))
	goto i
W:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto br
	}
	aD = 0
bs:
	V = aD
	goto bp
br:
	aD = -1
	goto bs
X:
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hR
	Fn1764(m, a+3984, a+96, a+80, a+64)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	lL = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	bI = hS
	cD = lL
	goto bq
j:
	bN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bN
	goto k
aN:
	if h&-129 != 67 {
		goto bt
	}
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bK
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h6
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bK
	Fn1679(m, a+3984, a+880, a+864)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = h8
	goto P
aO:
	if H&4398046511104 != 0 {
		aF = a + 3984
		*(*int64)(unsafe.Add(b, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto k
bt:
	bL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = bL
	bM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = bM
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ia
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bM
	Fn2471(m, a+3984, a+912, a+896)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = ic
	goto P
aQ:
	if bT == 0 {
		goto aw
	}
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = iS
	Fn1764(m, a+3984, a+784, a+768, a+752)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = iT
	lO = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = lO
	i = base.F64_add(i, float64(1))
	goto E
Y:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = iM
	i = base.F64_add(i, float64(1))
	goto E
aS:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = iI
	Fn1764(m, a+3984, a+672, a+656, a+640)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = iK
	goto Y
aR:
	lN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	R = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	if base.F64_gt(R, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(R, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	W = base.I32_trunc_sat_f64_u(R)
bu:
	if 2147483646 < uint32(W) {
		goto aa
	}
	if base.F64_ne(R, base.F64_convert_i32_u(W)) != 0 {
		goto aa
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = iq
	Fn3771(m, base.I32_trunc_sat_f64_u(lN), W, a+688)
	b = m.M
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = is
bv:
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = iC
	goto Y
Z:
	if base.F64_gt(R, float64(0)) != 0 {
		goto bw
	}
	aH = 0
bx:
	W = aH
	goto bu
bw:
	aH = -1
	goto bx
aa:
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = iy
	Fn1764(m, a+3984, a+736, a+720, a+704)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = iA
	goto bv
by:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = P
	Fn3694(m, 42, 363568)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	iX = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = iY
	Fn2465(m, a+3984, a+2736)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = i0
	goto ao
I:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = e
	if j != 72 {
		goto bz
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	y = base.I32_trunc_sat_f64_u(e)
bA:
	if 2147483646 < uint32(y) {
		goto ac
	}
	if base.F64_ne(e, base.F64_convert_i32_u(y)) != 0 {
		goto ac
	}
	lS = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	aJ = base.I32_trunc_sat_f64_u(lS)
	aj = f + aJ
	eb = *(*int32)(unsafe.Add(b, uint32(aj)))
	if uint32(eb) <= uint32(y) {
		goto u
	}
	ec = *(*int32)(unsafe.Add(b, uint32(aj)+8))
	if uint32(ec) <= uint32(y) {
		goto u
	}
	ed = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	I = *(*int64)(unsafe.Add(b, uint32(f+ed+y<<3)))
	if I == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(I) {
		goto bB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = I
v:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = bY
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = jo
	if base.I32_wrap_i64(bY) != 0 {
		goto bC
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = base.F64_convert_i32_u(aJ)
	bZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bZ
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = jp
	Fn2157(m, a+3984, a+2048, y)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = jr
bC:
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = jt
w:
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = b0
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = jv
	b1 = 4689989525705850880
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = b0
	Fn2472(m, a+4064, a+2032, a+2016)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = e
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = jx
	if j != 72 {
		goto bD
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	z = base.I32_trunc_sat_f64_u(e)
bE:
	if 2147483646 < uint32(z) {
		goto ae
	}
	if base.F64_ne(e, base.F64_convert_i32_u(z)) != 0 {
		goto ae
	}
	lT = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	aM = base.I32_trunc_sat_f64_u(lT)
	ak = f + aM
	ej = *(*int32)(unsafe.Add(b, uint32(ak)))
	if uint32(ej) <= uint32(z) {
		goto x
	}
	ek = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	if uint32(ek) <= uint32(z) {
		goto x
	}
	el = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	J = *(*int64)(unsafe.Add(b, uint32(f+el+z<<3)))
	if J == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(J) {
		goto bF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = J
y:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = b3
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = jQ
	if base.I32_wrap_i64(b3) != 0 {
		goto bG
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = base.F64_convert_i32_u(aM)
	b4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = b4
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = jR
	Fn2157(m, a+3984, a+1904, z)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = jT
bG:
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = jV
z:
	b5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = b6
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = jX
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = b6
	jY = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = jZ
	Fn2467(m, a+3984, a+1888, a+1872, a+1856)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = j1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = e
	if j != 72 {
		goto bH
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto af
	}
	A = base.I32_trunc_sat_f64_u(e)
bI:
	if 2147483646 < uint32(A) {
		goto ag
	}
	if base.F64_ne(e, base.F64_convert_i32_u(A)) != 0 {
		goto ag
	}
	lU = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	aP = base.I32_trunc_sat_f64_u(lU)
	al = f + aP
	er = *(*int32)(unsafe.Add(b, uint32(al)))
	if uint32(er) <= uint32(A) {
		goto A
	}
	es = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if uint32(es) <= uint32(A) {
		goto A
	}
	et = *(*int32)(unsafe.Add(b, uint32(al)+4))
	K = *(*int64)(unsafe.Add(b, uint32(f+et+A<<3)))
	if K == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(K) {
		goto bJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = K
B:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = b8
	kk = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = kk
	if base.I32_wrap_i64(b8) != 0 {
		goto bK
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3472)) = base.F64_convert_i32_u(aP)
	b9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = b9
	kl = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = kl
	Fn2157(m, a+4160, a+1744, A)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
bK:
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = kn
C:
	ko = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	if ko != 1 {
		goto bL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = 1
	lV = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = base.F64_add(lV, float64(1))
bM:
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = kw
	Fn2470(m, a+3984, a+1696, a+1680)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = cd
	ce = 4689989388266897408
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ce
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ab
	cf = 4689990350339571712
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cc
	Fn2327(m, a+4128, a+1664, a+1648, a+1632)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cg = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))))
	eB = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	if eB != 1 {
		goto bN
	}
	aR = base.I32_wrap_i64(cg)
	if aR == 72 {
		goto bO
	}
	if aR != 0 {
		goto bP
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = P
	Fn3694(m, 42, 363568)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = i5
	d9 = Fn3800(m, a+2720, a+2704)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 != -1 {
		goto aq
	}
	goto I
u:
	bX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bX
	goto v
bz:
	if j&-129 != 67 {
		goto bQ
	}
	jc = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = jf
	Fn1679(m, a+3984, a+2112, a+2096)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = jh
	goto w
ab:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bR
	}
	aI = 0
bS:
	y = aI
	goto bA
bR:
	aI = -1
	goto bS
ac:
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = i9
	Fn2471(m, a+3984, a+2080, a+2064)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = jb
	goto w
bB:
	if I&4398046511104 != 0 {
		aK = a + 3984
		*(*int64)(unsafe.Add(b, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto v
bQ:
	ji = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = jl
	Fn2471(m, a+3984, a+2144, a+2128)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = jn
	goto w
x:
	b2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = b2
	goto y
bD:
	if j&-129 != 67 {
		goto bT
	}
	jE = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = jH
	Fn1679(m, a+3984, a+1968, a+1952)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = jJ
	goto z
ad:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bU
	}
	aL = 0
bV:
	z = aL
	goto bE
bU:
	aL = -1
	goto bV
ae:
	jy = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = jB
	Fn2471(m, a+3984, a+1936, a+1920)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = jD
	goto z
bF:
	if J&4398046511104 != 0 {
		aN = a + 3984
		*(*int64)(unsafe.Add(b, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto y
bT:
	jK = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = jN
	Fn2471(m, a+3984, a+2000, a+1984)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = jP
	goto z
A:
	b7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = b7
	goto B
bH:
	if j&-129 != 67 {
		goto bW
	}
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = kb
	Fn1679(m, a+3984, a+1808, a+1792)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = kd
	goto C
af:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bX
	}
	aO = 0
bY:
	A = aO
	goto bI
bX:
	aO = -1
	goto bY
ag:
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = j5
	Fn2471(m, a+3984, a+1776, a+1760)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = j7
	goto C
bJ:
	if K&4398046511104 != 0 {
		aQ = a + 3984
		*(*int64)(unsafe.Add(b, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto B
bW:
	ke = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = kh
	Fn2471(m, a+3984, a+1840, a+1824)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = kj
	goto C
bL:
	ca = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = ca
	cb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = cb
	kp = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = kq
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = cb
	Fn1974(m, a+3984, a+1728, a+1712)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = ks
	goto bM
ah:
	kW = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	lY = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	e = base.F64_add(e, float64(1))
	S = lY
	P = kW
	goto H
bN:
	if cg == 0 {
		goto by
	}
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = kV
	Fn1764(m, a+3984, a+1616, a+1600, a+1584)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto ah
bP:
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = kP
	Fn1764(m, a+3984, a+1504, a+1488, a+1472)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto ah
bO:
	lW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	T = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	if base.F64_gt(T, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(T, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	X = base.I32_trunc_sat_f64_u(T)
bZ:
	if 2147483646 < uint32(X) {
		goto aj
	}
	if base.F64_ne(T, base.F64_convert_i32_u(X)) != 0 {
		goto aj
	}
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ky
	Fn3771(m, base.I32_trunc_sat_f64_u(lW), X, a+1520)
	b = m.M
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = kA
b0:
	kJ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	lX = *(*float64)(unsafe.Add(b, uint32(l0)))
	e = base.F64_add(e, float64(1))
	S = lX
	P = kJ
	goto H
ai:
	if base.F64_gt(T, float64(0)) != 0 {
		goto b1
	}
	aS = 0
b2:
	X = aS
	goto bZ
b1:
	aS = -1
	goto b2
aj:
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = kG
	Fn1764(m, a+3984, a+1568, a+1552, a+1536)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(l0))) = kI
	goto b0
ar:
	Fn3694(m, 42, 363568)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*uint16)(unsafe.Add(b, uint32(L)+6)) = uint16(aU)
	goto at
au:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(aW)
	goto av
}
func Fn3814(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 3
	return
}
